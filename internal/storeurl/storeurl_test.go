package storeurl

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/oneauth/core"
)

func TestStoreAndUploadsTakeFileURLs(t *testing.T) {
	for _, tc := range []struct {
		store, uploads string
		wantStore      string
		wantUploads    string
		wantErr        string
	}{
		{store: "", uploads: ""},
		{store: "file:///srv/agni/meta", wantStore: "/srv/agni/meta"},
		{store: "file:///srv/agni/meta", uploads: "file:///srv/agni/files", wantStore: "/srv/agni/meta", wantUploads: "/srv/agni/files"},
		{store: "file://localhost/srv/agni/meta", wantStore: "/srv/agni/meta"},
		{store: "/srv/agni/meta", wantErr: "names a path with no scheme; write it as file:///"},
		{store: "mysql://db/agni", wantErr: "this build knows datastore://, file://, postgres://, postgresql://, sqlite://"},
		{store: "file://server/srv/agni", wantErr: "names the host"},
		{store: "file://relative", wantErr: "names the host"},
		{store: "file:///srv/agni/meta", uploads: "ftp://bucket/agni", wantErr: "this build knows azblob://, file://, gs://, s3://"},
		{uploads: "file:///srv/agni/files", wantErr: "needs --store"},
	} {
		store, uploads, err := folders(tc.store, tc.uploads)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("--store %q --uploads %q = %v, want an error naming %q", tc.store, tc.uploads, err, tc.wantErr)
			}
			continue
		}
		if err != nil || store != filepath.FromSlash(tc.wantStore) || uploads != filepath.FromSlash(tc.wantUploads) {
			t.Errorf("--store %q --uploads %q = %q, %q, %v; want %q, %q", tc.store, tc.uploads, store, uploads, err, tc.wantStore, tc.wantUploads)
		}
	}
	if runtime.GOOS == "windows" {
		if got, err := folderOf("store", "file:///C:/agni/meta", storeSchemes); err != nil || got != `C:\agni\meta` {
			t.Errorf("--store file:///C:/agni/meta = %q, %v; want C:\\agni\\meta", got, err)
		}
	}
}

func TestOpenTakesASqliteFile(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "sub", "agni.db")
	st, up, err := Open("sqlite://"+"/"+strings.TrimPrefix(filepath.ToSlash(db), "/"), "file://"+"/"+strings.TrimPrefix(filepath.ToSlash(dir), "/")+"/uploads")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if st.DB == nil || st.Dir != "" || up != filepath.Join(dir, "uploads") {
		t.Fatalf("Open = DB %v, Dir %q, uploads %q; want a database, no folder, and the uploads folder", st.DB, st.Dir, up)
	}
	if err := st.Sub("projects").Put(t.Context(), "p.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(db); err != nil {
		t.Fatalf("the database file: %v", err)
	}
	stores, err := st.TableStores()
	if err != nil || stores == nil || stores.Mounts == nil || stores.Connections == nil || stores.UserTokens == nil {
		t.Fatalf("TableStores = %+v, %v; want all three", stores, err)
	}
	if _, err := st.Tokens(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenRefusesABadSqliteURL(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ store, want string }{
		{"sqlite://agni.db", "names no absolute file"},
		{"sqlite:///srv/agni.db?cache=shared", "takes no options"},
		{"sqlite://" + "/" + strings.TrimPrefix(filepath.ToSlash(dir), "/"), "names a folder"},
	} {
		if _, _, err := Open(tc.store, ""); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Open(%q) = %v, want an error naming %q", tc.store, err, tc.want)
		}
	}
	if _, _, err := Open("", "file:///srv/files"); err == nil || !strings.Contains(err.Error(), "needs --store") {
		t.Errorf("--uploads alone = %v, want it refused", err)
	}
	if st, _, err := Open("", ""); err != nil || st != nil {
		t.Errorf("no --store = %v, %v; want nil and no error", st, err)
	}
}

func TestOpenKeepsAFileStoreAsFolders(t *testing.T) {
	dir := t.TempDir()
	st, _, err := Open("file://"+"/"+strings.TrimPrefix(filepath.ToSlash(dir), "/"), "")
	if err != nil {
		t.Fatal(err)
	}
	if st.Dir != dir || st.DB != nil {
		t.Fatalf("Open = Dir %q, DB %v; want the folder and no database", st.Dir, st.DB)
	}
	if stores, err := st.TableStores(); err != nil || stores != nil {
		t.Fatalf("a file store's TableStores = %v, %v; want nil, so the table keeps its folders", stores, err)
	}
	if err := st.Sub("projects").Put(t.Context(), "p.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "projects", "p.json")); err != nil {
		t.Fatalf("a file store keeps projects/p.json as a file: %v", err)
	}
}

// agnids only reads agni serve's store, and its image runs as a user that can't create
// /var/lib/agni. So a read-only Open of a folder that isn't there yet makes nothing, and reads it as
// empty until agni serve makes it (agni issue 1847).
func TestAReadOnlyOpenMakesNoFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "meta")
	st, _, err := Open(fileurl.FromPath(dir), "", ReadOnly())
	if err != nil {
		t.Fatalf("a read-only Open of a missing folder: %v", err)
	}
	defer st.Close()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("a read-only Open made %s (stat: %v); want no folder", dir, err)
	}
	if ents, err := st.Records.List(t.Context(), "designs"); err != nil || len(ents) != 0 {
		t.Errorf("listing designs in the missing folder = %v, %v; want nothing and no error", ents, err)
	}

	// The control: a server that writes the store makes the folder.
	st2, _, err := Open(fileurl.FromPath(dir), "")
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Errorf("Open without ReadOnly left %s as %v, %v; want a folder", dir, fi, err)
	}
}

func TestOpenRefusesABadPostgresOrDatastoreURL(t *testing.T) {
	for _, tc := range []struct{ store, want string }{
		{"postgres://agni:hunter2@db/agni", "names a password; put it in PGPASSWORD"},
		{"postgres://db", "names no host or database"},
		{"postgres:///agni", "names no host or database"},
		{"datastore://proj/extra", "datastore://<project>?namespace=<ns>"},
		{"datastore://proj?database=x", "takes namespace and nothing else"},
	} {
		_, _, err := Open(tc.store, "")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Open(%q) = %v, want an error naming %q", tc.store, err, tc.want)
		}
		if err != nil && strings.Contains(err.Error(), "hunter2") {
			t.Errorf("Open(%q) put the password in its error: %v", tc.store, err)
		}
	}
}

// Open over a live postgres or Datastore emulator, when make test-stores starts one, keeps records
// and hands out the table's stores and the tokens.
func TestOpenALiveDatabaseOrDatastore(t *testing.T) {
	for name, u := range map[string]func(t *testing.T) string{
		"postgres": func(t *testing.T) string {
			if os.Getenv(recordstest.PostgresEnv) == "" {
				t.Skip("no postgres; make test-stores runs this")
			}
			t.Setenv(recordstest.BackendEnv, "postgres")
			return recordstest.StoreURL(t, t.TempDir())
		},
		"datastore": func(t *testing.T) string {
			if os.Getenv("DATASTORE_EMULATOR_HOST") == "" {
				t.Skip("no Datastore emulator; make test-stores runs this")
			}
			t.Setenv(recordstest.BackendEnv, "datastore")
			return recordstest.StoreURL(t, t.TempDir())
		},
	} {
		t.Run(name, func(t *testing.T) {
			url := u(t)
			st, _, err := Open(url, "")
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			if err := st.Sub("projects").Put(t.Context(), "p.json", []byte("{}")); err != nil {
				t.Fatal(err)
			}
			if b, err := st.Records.Get(t.Context(), "projects/p.json"); err != nil || string(b) != "{}" {
				t.Fatalf("Get = %q, %v", b, err)
			}
			stores, err := st.TableStores()
			if err != nil || stores == nil || stores.Mounts == nil || stores.Connections == nil || stores.UserTokens == nil {
				t.Fatalf("TableStores = %+v, %v; want all three", stores, err)
			}
			if _, err := stores.Mounts.ListMounts(t.Context()); err != nil {
				t.Fatalf("ListMounts on a fresh store: %v", err)
			}
			keys, err := st.Tokens()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := keys.ListSubjectAPIKeys(t.Context(), &core.ListSubjectAPIKeysRequest{Subject: "nobody"}); err != nil {
				t.Fatalf("tokens on a fresh store: %v", err)
			}
			mcpAuthRoundTrip(t, url)
		})
	}
}

// A client registered and a token revoked through one Open's MCPAuth are there through another over
// the same store, as on a second replica (agni issue 2272).
func TestMCPAuthKeepsClientsAndRevocationsInTheStore(t *testing.T) {
	for _, backend := range []string{"file", "sqlite"} {
		t.Run(backend, func(t *testing.T) {
			// file:///C:/... on Windows, file:///tmp/... elsewhere.
			path := func(p string) string { return "/" + strings.TrimPrefix(filepath.ToSlash(p), "/") }
			dir := t.TempDir()
			u := "file://" + path(dir)
			if backend == "sqlite" {
				u = "sqlite://" + path(filepath.Join(dir, "agni.db"))
			}
			mcpAuthRoundTrip(t, u)
		})
	}
}

func mcpAuthRoundTrip(t *testing.T, u string) {
	t.Helper()
	open := func() *Store {
		st, _, err := Open(u, "")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		return st
	}
	one, err := open().MCPAuth()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := one.Apps.SaveApp(t.Context(), &core.SaveAppRequest{App: &core.AppRegistration{ClientID: "claude-code", ClientDomain: "claude.ai"}}); err != nil {
		t.Fatal(err)
	}
	if err := one.Revoked().Revoke("jti-1", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	other, err := open().MCPAuth()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := other.Apps.GetApp(t.Context(), &core.GetAppRequest{ClientID: "claude-code"}); err != nil || got.App == nil || got.App.ClientDomain != "claude.ai" {
		t.Errorf("the registered client through a second Open: %+v, %v", got, err)
	}
	if !other.Revoked().IsRevoked("jti-1") {
		t.Error("a token revoked through one Open passes through another")
	}
}

// Six servers starting together on one fresh postgres database each open the store and make every
// table a server makes, and none fails (agni issue 2369). Before the schema lock, most of them
// exited with SQLSTATE 23505 and Kubernetes restarted them.
func TestServersStartingTogetherOnAFreshPostgres(t *testing.T) {
	if os.Getenv(recordstest.PostgresEnv) == "" {
		t.Skip("no postgres; make test-stores runs this")
	}
	t.Setenv(recordstest.BackendEnv, "postgres")
	url := recordstest.StoreURL(t, t.TempDir())
	const servers = 6
	start := make(chan struct{})
	errs := make(chan error, servers)
	for range servers {
		go func() {
			<-start
			errs <- startServer(url)
		}()
	}
	close(start)
	for range servers {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}

// startServer makes the tables agni serve makes at start: the records, the table's stores, the
// tokens, the accounts and the MCP auth stores.
func startServer(url string) error {
	st, _, err := Open(url, "")
	if err != nil {
		return err
	}
	defer st.Close()
	if _, err := st.TableStores(); err != nil {
		return err
	}
	if _, err := st.Tokens(); err != nil {
		return err
	}
	if _, err := st.Accounts(); err != nil {
		return err
	}
	_, err = st.MCPAuth()
	return err
}
