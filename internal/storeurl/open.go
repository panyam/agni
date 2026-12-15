package storeurl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/panyam/goapplib/storage/blobs"
	azdrv "github.com/panyam/goapplib/storage/drivers/azblob"
	"github.com/panyam/goapplib/storage/drivers/azblob/azblobblobs"
	gcsdrv "github.com/panyam/goapplib/storage/drivers/gcs"
	"github.com/panyam/goapplib/storage/drivers/gcs/gcsblobs"
	s3drv "github.com/panyam/goapplib/storage/drivers/s3"
	"github.com/panyam/goapplib/storage/drivers/s3/s3blobs"
	"github.com/panyam/goapplib/storage/mounts"
	"golang.org/x/oauth2/google"

	"cloud.google.com/go/datastore"

	gaestore "github.com/panyam/goapplib/storage/backends/gae"
	gormstore "github.com/panyam/goapplib/storage/backends/gorm"
	oafs "github.com/panyam/oneauth/stores/fs"
	oagae "github.com/panyam/oneauth/stores/gae"
	oagorm "github.com/panyam/oneauth/stores/gorm"
	"gorm.io/gorm"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/internal/mcpauth"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/records/gaerecords"
	"github.com/panyam/agni/internal/records/sqlrecords"
	"github.com/panyam/agni/internal/sqlschema"
	"github.com/panyam/agni/mountset"
)

// Store is an opened --store. A file:// store keeps each record as a file under Dir, in the layout
// every earlier agni wrote. A sqlite:// or postgres:// store keeps every record in DB through GORM:
// agni's own records in the agni_records table, runtime mounts and connections in goapplib's
// tables, and tokens in oneauth's. A datastore:// store keeps the same records as Datastore
// entities, in goapplib's, oneauth's and agni's own kinds, under Namespace. None holds file bytes,
// which live in mounts and --uploads.
type Store struct {
	// URL is the --store value it was opened from.
	URL string
	// Dir is a file:// store's folder, "" for the others.
	Dir string
	// DB is a sqlite:// or postgres:// store's database, nil for the others.
	DB *gorm.DB
	// Datastore is a datastore:// store's client, nil for the others, and Namespace the namespace
	// its entities sit in, "" for the default one.
	Datastore *datastore.Client
	Namespace string
	// Records holds agni's own records, each kind under a folder of its own, such as "designs" or
	// "reviews" (Sub).
	Records records.Store
	// UploadsRemote is an s3:// or gs:// --uploads, which holds every uploaded and snapshotted file,
	// and "" for a file:// one (agni issue 1730). The uploads folder Open returns is then the local
	// cache in front of it, which also holds the views.
	UploadsRemote string
	// UploadsCacheMax is the most bytes the local copies of a bucket --uploads may hold, and 0 for no
	// bound or a file:// --uploads (agni issue 2305). The sweep trims the copies past it.
	UploadsCacheMax int64
	uploadsDir      string
	opts            options
}

// options are Open's optional settings.
type options struct {
	uploadsCache            string
	uploadsCacheMax         int64
	uploadsCacheMaxSet      bool
	partsCache              string
	s3Endpoint, gcsEndpoint string
	azblobEndpoint          string
	readOnly                bool
	azureCredential         azcore.TokenCredential
}

// Option sets one of Open's optional settings.
type Option func(*options)

// WithUploadsCache names the local folder in front of an s3:// or gs:// --uploads, which keeps
// copies of the files and every view (--uploads-cache). Empty takes a folder named for the URL under
// the user's cache folder.
func WithUploadsCache(dir string) Option { return func(o *options) { o.uploadsCache = dir } }

// WithUploadsCacheMax bounds the copies --uploads-cache keeps, in bytes (--uploads-cache-max-bytes,
// agni issue 2305). A negative n, or no option, takes half the space the cache can use at start:
// what its copies hold plus the volume's free space. 0 bounds nothing.
func WithUploadsCacheMax(n int64) Option {
	return func(o *options) { o.uploadsCacheMax, o.uploadsCacheMaxSet = n, true }
}

// WithPartsCache names the local folder in front of a bucket --answers-store's parts, as a path or
// file:// URL (--parts-cache, agni issue 2277). OpenParts keeps its copies there past the process,
// so a restart serves a part it fetched before from disk. Empty takes a temp folder, removed on
// close.
func WithPartsCache(dir string) Option { return func(o *options) { o.partsCache = dir } }

// ReadOnly opens a file:// store without making its folder, for a server that only reads another's
// store, such as agnids (agni issue 1847). A folder that isn't there yet reads as empty.
func ReadOnly() Option { return func(o *options) { o.readOnly = true } }

// WithEndpoints points an s3:// or gs:// --uploads at another S3 or Cloud Storage API, as
// --s3-endpoint and --gcs-endpoint do for mounts. Empty takes each service's own.
func WithEndpoints(s3Endpoint, gcsEndpoint string) Option {
	return func(o *options) { o.s3Endpoint, o.gcsEndpoint = s3Endpoint, gcsEndpoint }
}

// WithAzBlobEndpoint points an azblob:// --uploads at another Blob service, as --azblob-endpoint
// does for mounts. Empty takes Azure's public cloud.
func WithAzBlobEndpoint(endpoint string) Option {
	return func(o *options) { o.azblobEndpoint = endpoint }
}

// WithAzureCredential signs a postgres:// store that names azure_auth=entra in with cred's tokens,
// in place of the default chain (workload identity, managed identity, then the Azure CLI). A test
// passes a fake here.
func WithAzureCredential(cred azcore.TokenCredential) Option {
	return func(o *options) { o.azureCredential = cred }
}

// uploadsLocal turns an s3://, gs:// or azblob:// --uploads into the file:// URL of its local cache, and
// returns the remote. A file:// or empty value comes back as it is, with no remote.
func uploadsLocal(uploads string, o options) (local, remote string, err error) {
	scheme, rest, _ := strings.Cut(uploads, "://")
	if scheme != "s3" && scheme != "gs" && scheme != "azblob" {
		return uploads, "", nil
	}
	if bucket, _, _ := strings.Cut(rest, "/"); bucket == "" || strings.ContainsAny(rest, "?#") {
		return "", "", fmt.Errorf("--uploads %q names no bucket; write it as %s://<bucket>/<prefix>", uploads, scheme)
	}
	if _, after, _ := strings.Cut(rest, "/"); scheme == "azblob" {
		if cont, _, _ := strings.Cut(after, "/"); cont == "" {
			return "", "", fmt.Errorf("--uploads %q names no container; write it as azblob://<account>/<container>/<prefix>", uploads)
		}
	}
	dir := o.uploadsCache
	if dir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			return "", "", fmt.Errorf("--uploads %q: no cache folder to keep its copies in; name one with --uploads-cache: %w", uploads, err)
		}
		sum := sha256.Sum256([]byte(uploads))
		dir = filepath.Join(base, "agni", "uploads", hex.EncodeToString(sum[:6]))
	} else if strings.Contains(dir, "://") {
		if dir, err = folderOf("uploads-cache", dir, map[string]string{"file": ""}); err != nil {
			return "", "", err
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	return fileurl.FromPath(abs), strings.TrimSuffix(uploads, "/"), nil
}

// Open opens --store and reads --uploads. An empty store returns nil, and --uploads alone is
// refused, since uploads need a store to record what they hold. An s3:// or gs:// --uploads returns
// its local cache as the uploads folder, and UploadBlobs reaches the bucket (agni issue 1730). A file:// folder and a sqlite://
// file are created if absent. A postgres:// database and a Datastore project must exist, and Open
// creates the tables it needs in them. ReadOnly leaves a missing file:// folder alone.
func Open(store, uploads string, opts ...Option) (*Store, string, error) {
	var o options
	for _, f := range opts {
		f(&o)
	}
	uploads, remote, err := uploadsLocal(uploads, o)
	if err != nil {
		return nil, "", err
	}
	st, up, err := open(store, uploads, o)
	if st != nil {
		st.UploadsRemote, st.uploadsDir, st.opts = remote, up, o
		if remote != "" {
			st.UploadsCacheMax = cacheMax(up, o)
		}
	}
	return st, up, err
}

func open(store, uploads string, o options) (*Store, string, error) {
	scheme, _, _ := strings.Cut(store, "://")
	switch scheme {
	case "sqlite", "postgres", "postgresql", "datastore":
	default:
		dir, up, err := folders(store, uploads)
		if err != nil || dir == "" {
			return nil, up, err
		}
		newDir := records.NewDir
		if o.readOnly {
			newDir = records.OpenDir
		}
		recs, err := newDir(dir)
		if err != nil {
			return nil, "", fmt.Errorf("--store %q: %w", store, err)
		}
		return &Store{URL: store, Dir: dir, Records: recs}, up, nil
	}
	up, err := folderOf("uploads", uploads, uploadsSchemes)
	if err != nil {
		return nil, "", err
	}
	if scheme == "datastore" {
		project, ns, err := datastoreURL(store)
		if err != nil {
			return nil, "", err
		}
		client, err := datastore.NewClient(context.Background(), project)
		if err != nil {
			return nil, "", fmt.Errorf("--store %q: %w", store, err)
		}
		return &Store{URL: store, Datastore: client, Namespace: ns, Records: gaerecords.New(client, ns)}, up, nil
	}
	var db *gorm.DB
	if scheme == "sqlite" {
		path, err := sqlitePath(store)
		if err != nil {
			return nil, "", err
		}
		if db, err = sqlrecords.OpenSQLite(path); err != nil {
			return nil, "", fmt.Errorf("--store %q: %w", store, err)
		}
	} else {
		dsn, entra, err := postgresDSN(store)
		if err != nil {
			return nil, "", err
		}
		var popts []sqlrecords.PostgresOption
		if entra {
			cred := o.azureCredential
			if cred == nil {
				if cred, err = azidentity.NewDefaultAzureCredential(nil); err != nil {
					return nil, "", fmt.Errorf("--store %s asks for azure_auth=entra and finds no Azure credential (a workload identity, a managed identity, or `az login`): %w", redact(store), err)
				}
			}
			popts = append(popts, sqlrecords.WithPassword(entraToken(cred)))
		}
		if db, err = sqlrecords.OpenPostgres(dsn, popts...); err != nil {
			return nil, "", fmt.Errorf("--store %s: %w", redact(store), err)
		}
	}
	recs, err := sqlrecords.NewSQL(db)
	if err != nil {
		closeDB(db)
		return nil, "", fmt.Errorf("--store %q: %w", store, err)
	}
	return &Store{URL: store, DB: db, Records: recs}, up, nil
}

// postgresDSN reads a postgres:// URL into the DSN pgx opens. It refuses a URL with no host or with
// a password in it. A password on the command line shows in ps and in shell history, so it comes from
// PGPASSWORD or a passfile (PGPASSFILE, or ~/.pgpass), which pgx reads as libpq does. azure_auth=entra
// instead signs in with an Entra ID access token as the password (agni issue 2031), and postgresDSN
// takes that option out, since pgx would send it to the server as a setting. Other query options,
// such as sslmode and search_path, pass through to pgx.
func postgresDSN(store string) (dsn string, entra bool, err error) {
	u, err := url.Parse(store)
	if err != nil {
		return "", false, fmt.Errorf("--store %s: %w", redact(store), err)
	}
	if _, has := u.User.Password(); has {
		return "", false, fmt.Errorf("--store %s names a password; put it in PGPASSWORD or a passfile (PGPASSFILE), so it doesn't show in ps or shell history", redact(store))
	}
	if u.Host == "" || strings.Trim(u.Path, "/") == "" {
		return "", false, fmt.Errorf("--store %q names no host or database; write it as postgres://agni@db.internal:5432/agni", store)
	}
	q := u.Query()
	if !q.Has(azureAuthParam) {
		return store, false, nil
	}
	if v := q.Get(azureAuthParam); v != "entra" {
		return "", false, fmt.Errorf("--store %q: %s takes entra, not %q", store, azureAuthParam, v)
	}
	if u.User == nil || u.User.Username() == "" {
		return "", false, fmt.Errorf("--store %q names no user; with %s=entra the user is the Postgres role the identity signs in as, such as the Entra group's name", store, azureAuthParam)
	}
	q.Del(azureAuthParam)
	u.RawQuery = q.Encode()
	return u.String(), true, nil
}

// azureAuthParam is the postgres:// query option that picks Entra ID sign-in.
const azureAuthParam = "azure_auth"

// entraScope is the OAuth scope of an access token Azure Database for PostgreSQL takes as a password.
const entraScope = "https://ossrdbms-aad.database.windows.net/.default"

// entraToken fetches a current Entra ID access token from cred for each new connection. The Azure
// credentials cache a token until it nears expiry, so a burst of connections asks once.
func entraToken(cred azcore.TokenCredential) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		tok, err := cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{entraScope}})
		if err != nil {
			return "", fmt.Errorf("entra ID token: %w", err)
		}
		return tok.Token, nil
	}
}

// redact is store with any password in it replaced, for an error message.
func redact(store string) string {
	if u, err := url.Parse(store); err == nil {
		return u.Redacted()
	}
	return "(an unreadable postgres URL)"
}

// datastoreURL reads datastore://<project>?namespace=<ns>. With no project it takes the one the
// environment names (DATASTORE_PROJECT_ID, or the credentials' project), as the Datastore client
// does. namespace is the only option, and "" keeps the default namespace.
func datastoreURL(store string) (project, namespace string, err error) {
	u, err := url.Parse(store)
	if err != nil {
		return "", "", fmt.Errorf("--store %q: %w", store, err)
	}
	if u.User != nil || (u.Path != "" && u.Path != "/") {
		return "", "", fmt.Errorf("--store %q: write a Datastore store as datastore://<project>?namespace=<ns>", store)
	}
	for k := range u.Query() {
		if k != "namespace" {
			return "", "", fmt.Errorf("--store %q: a datastore:// URL takes namespace and nothing else", store)
		}
	}
	project = u.Host
	if project == "" {
		project = datastore.DetectProjectID
	}
	return project, u.Query().Get("namespace"), nil
}

// sqlitePath reads a sqlite:// URL, which names a database file by its absolute path:
// sqlite:///srv/agni.db. A relative path, a host, or a query is refused, since the server picks its
// own connection settings (sqlrecords.OpenSQLite).
func sqlitePath(store string) (string, error) {
	rest := strings.TrimPrefix(store, "sqlite://")
	if strings.ContainsAny(rest, "?#") {
		return "", fmt.Errorf("--store %q: a sqlite:// URL names a database file and takes no options; write it as sqlite:///srv/agni.db", store)
	}
	if !strings.HasPrefix(rest, "/") {
		return "", fmt.Errorf("--store %q names no absolute file; write it as sqlite:///srv/agni.db", store)
	}
	p := rest
	// A Windows path names its drive after the slash, sqlite:///C:/agni.db.
	if len(p) >= 3 && p[2] == ':' && filepath.VolumeName(p[1:]) != "" {
		p = p[1:]
	}
	p = filepath.Clean(filepath.FromSlash(p))
	if info, err := os.Stat(p); err == nil && info.IsDir() {
		return "", fmt.Errorf("--store %q names a folder; a sqlite:// URL names the database file in it, such as sqlite:///srv/agni/agni.db", store)
	}
	return p, nil
}

// Sub is the records of one kind, under the folder name.
func (s *Store) Sub(name string) records.Store { return records.Sub(s.Records, name) }

// Tokens is the store of the tokens `agni serve --auth tokens` checks.
func (s *Store) Tokens() (authgate.Keys, error) {
	if s.Datastore != nil {
		return authgate.GAEStore(s.Datastore, s.Namespace), nil
	}
	if s.DB != nil {
		return authgate.SQLStore(s.DB)
	}
	return authgate.Store(s.Dir), nil
}

// Accounts is the store of the local accounts `agni serve --local-accounts` signs people in with
// (agni issue 1815). It sits beside Tokens in the same --store.
func (s *Store) Accounts() (authgate.Accounts, error) {
	if s.Datastore != nil {
		return authgate.GAEAccounts(s.Datastore, s.Namespace), nil
	}
	if s.DB != nil {
		return authgate.SQLAccounts(s.DB)
	}
	return authgate.AccountsStore(s.Dir), nil
}

// MCPAuth is where the MCP authorization server keeps its registered clients, codes, refresh
// tokens, consents and revocations (agni issue 2272). It sits beside Tokens in the same --store, so
// every replica over one store signs a client in alike.
func (s *Store) MCPAuth() (*mcpauth.Stores, error) {
	rec := records.Sub(s.Records, "mcpauth")
	if s.Dir != "" {
		d, err := records.NewDir(filepath.Join(s.Dir, "mcpauth", "records"))
		if err != nil {
			return nil, fmt.Errorf("--store: %w", err)
		}
		rec = d
	}
	switch {
	case s.Datastore != nil:
		c, ns := s.Datastore, s.Namespace
		return &mcpauth.Stores{Apps: oagae.NewAppStore(c, ns), Keys: oagae.NewKeyStore(c, ns), Codes: oagae.NewAuthorizationCodeStore(c, ns),
			Refresh: oagae.NewRefreshTokenStore(c, ns), Consent: oagae.NewConsentStore(c, ns), Records: rec}, nil
	case s.DB != nil:
		if err := sqlschema.Migrate(s.DB, &oagorm.AppRegistrationModel{}, &oagorm.SigningKeyModel{}, &oagorm.AuthorizationCodeModel{}, &oagorm.RefreshTokenModel{}, &oagorm.ConsentModel{}); err != nil {
			return nil, fmt.Errorf("mcp auth: %w", err)
		}
		return &mcpauth.Stores{Apps: oagorm.NewAppStore(s.DB), Keys: oagorm.NewKeyStore(s.DB), Codes: oagorm.NewAuthorizationCodeStore(s.DB),
			Refresh: oagorm.NewRefreshTokenStore(s.DB), Consent: oagorm.NewConsentStore(s.DB), Records: rec}, nil
	}
	d := filepath.Join(s.Dir, "mcpauth")
	return &mcpauth.Stores{Apps: oafs.NewFSAppStore(filepath.Join(d, "apps")), Keys: oafs.NewFSKeyStore(filepath.Join(d, "keys")),
		Codes: oafs.NewFSAuthorizationCodeStore(filepath.Join(d, "codes")), Refresh: oafs.NewFSRefreshTokenStore(filepath.Join(d, "refresh")),
		Consent: oafs.NewFSConsentStore(filepath.Join(d, "consent")), Records: rec}, nil
}

// TableStores returns the stores a mountset.Table keeps runtime mounts, connections and people's
// tokens in: goapplib's and oneauth's GORM stores for a database, and their Datastore stores for
// Datastore. A file:// store returns nil, and the table keeps them in folders under Dir as it
// always has.
func (s *Store) TableStores() (*mountset.Stores, error) {
	if s.Datastore != nil {
		return &mountset.Stores{
			Mounts:      gaestore.NewMountStore(s.Datastore, s.Namespace),
			Connections: gaestore.NewConnectionStore(s.Datastore, s.Namespace),
			UserTokens:  oagae.NewUserTokenStore(s.Datastore, s.Namespace),
		}, nil
	}
	if s.DB == nil {
		return nil, nil
	}
	// goapplib's two constructors create their tables as they open, so they run under the schema
	// lock too (panyam/goapplib#354).
	var ms *gormstore.MountStore
	var cs *gormstore.ConnectionStore
	err := sqlschema.Lock(s.DB, func() (err error) {
		if ms, err = gormstore.NewMountStore(s.DB); err != nil {
			return err
		}
		if cs, err = gormstore.NewConnectionStore(s.DB); err != nil {
			return err
		}
		return s.DB.AutoMigrate(&oagorm.UserTokenModel{})
	})
	if err != nil {
		return nil, fmt.Errorf("--store %q: %w", s.URL, err)
	}
	return &mountset.Stores{Mounts: ms, Connections: cs, UserTokens: oagorm.NewUserTokenStore(s.DB)}, nil
}

// Close closes a database store's connections or a Datastore client. A file:// store holds nothing
// open.
func (s *Store) Close() error {
	switch {
	case s == nil:
		return nil
	case s.Datastore != nil:
		return s.Datastore.Close()
	case s.DB != nil:
		return closeDB(s.DB)
	}
	return nil
}

func closeDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// UploadBlobs opens the blob store under the uploads: the folder's own blobs for a file:// --uploads,
// or the bucket behind a local copy for an s3:// or gs:// one (agni issue 1730). The bucket store
// signs in with the server's own credentials: the AWS default chain, or Application Default
// Credentials for Cloud Storage. Every Put reaches the bucket before it returns, and a file the
// local folder lacks is fetched on demand, so a server that lost its cache refills it. It returns nil
// for a store with no uploads.
func (s *Store) UploadBlobs(ctx context.Context) (blobs.Linker, error) {
	if s == nil || s.uploadsDir == "" {
		return nil, nil
	}
	local, err := blobs.NewDir(filepath.Join(s.uploadsDir, "blobs"))
	if err != nil {
		return nil, fmt.Errorf("--uploads: %w", err)
	}
	if s.UploadsRemote == "" {
		return local, nil
	}
	remote, err := remoteBlobs(ctx, "--uploads", s.UploadsRemote, s.opts)
	if err != nil {
		return nil, err
	}
	return blobs.NewCached(remote, local), nil
}

// remoteBlobs opens the blob store in a bucket, s3://, gs:// or azblob://<account>/<container>, and
// a prefix, signed in as the server: the AWS default chain, Application Default Credentials for
// Cloud Storage, or AZURE_STORAGE_KEY or a workload identity for Azure. flag names the flag the URL
// came from, for its errors.
func remoteBlobs(ctx context.Context, flag, url string, o options) (blobs.Store, error) {
	var remote blobs.Store
	var err error
	switch scheme, _, _ := strings.Cut(url, "://"); scheme {
	case "s3":
		var so []s3blobs.Option
		if o.s3Endpoint != "" {
			so = append(so, s3blobs.WithS3Options(s3drv.WithEndpoint(o.s3Endpoint)))
		}
		remote, err = s3blobs.New(ctx, url, mounts.AWSCredentials{DefaultChain: true}, so...)
	case "gs":
		var gopts []gcsblobs.Option
		if o.gcsEndpoint != "" {
			gopts = append(gopts, gcsblobs.WithGCSOptions(gcsdrv.WithEndpoint(o.gcsEndpoint)))
		}
		// Application Default Credentials sign the requests, with write access, since the server
		// puts files. A fake at --gcs-endpoint, as a test runs, takes no token.
		var creds mounts.Credentials
		if ts, tsErr := google.DefaultTokenSource(ctx, gcsReadWrite); tsErr == nil {
			creds = mounts.Bearer(ts)
		} else if o.gcsEndpoint == "" {
			return nil, fmt.Errorf("%s %q: no Application Default Credentials: %w", flag, url, tsErr)
		}
		remote, err = gcsblobs.New(ctx, url, creds, gopts...)
	case "azblob":
		var aopts []azblobblobs.Option
		if o.azblobEndpoint != "" {
			aopts = append(aopts, azblobblobs.WithAzBlobOptions(azdrv.WithEndpoint(o.azblobEndpoint)))
		}
		// The server signs as itself, with write access: AZURE_STORAGE_KEY for Azurite, else a
		// workload or managed identity (agni issue 1910).
		account, _, _ := strings.Cut(strings.TrimPrefix(url, "azblob://"), "/")
		var creds mounts.Credentials
		if creds, err = azdrv.DefaultCredentials(account); err == nil {
			remote, err = azblobblobs.New(ctx, url, creds, aopts...)
		}
	default:
		return nil, fmt.Errorf("%s %q: not a bucket URL", flag, url)
	}
	if err != nil {
		return nil, fmt.Errorf("%s %q: %w", flag, url, err)
	}
	return remote, nil
}

// gcsReadWrite is the OAuth scope a gs:// --uploads signs with, since it writes objects.
const gcsReadWrite = "https://www.googleapis.com/auth/devstorage.read_write"

// cacheMax is the bound on the uploads cache at dir: the option when it is 0 or more, and otherwise
// half the space the cache can use, which is what its copies hold now plus the volume's free space.
// Half the volume would promise space another tenant of a shared volume already took. Where the
// system doesn't report free space there is no bound.
func cacheMax(dir string, o options) int64 {
	if o.uploadsCacheMaxSet && o.uploadsCacheMax >= 0 {
		return o.uploadsCacheMax
	}
	free, ok := volumeFree(dir)
	if !ok {
		return 0
	}
	return (free + bytesUnder(filepath.Join(dir, "blobs"))) / 2
}

// bytesUnder is what the files under dir hold, 0 when it doesn't exist.
func bytesUnder(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, de fs.DirEntry, err error) error {
		if err != nil || de.IsDir() {
			return nil
		}
		if fi, err := de.Info(); err == nil {
			n += fi.Size()
		}
		return nil
	})
	return n
}
