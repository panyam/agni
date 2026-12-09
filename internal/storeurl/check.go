package storeurl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"golang.org/x/oauth2/google"

	azdrv "github.com/panyam/goapplib/storage/drivers/azblob"
	gcsdrv "github.com/panyam/goapplib/storage/drivers/gcs"
	s3drv "github.com/panyam/goapplib/storage/drivers/s3"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goapplib/storage/mounts/bucket"

	"github.com/panyam/agni/internal/records/sqlrecords"
)

// ErrNotChecked means a check has nothing to reach for its URL, such as a store in a local folder.
// agni serve --check reports it as skipped rather than failed.
var ErrNotChecked = errors.New("nothing to reach")

// NotChecked is an error that says why a check was skipped, and that errors.Is reports as
// ErrNotChecked.
func NotChecked(why string) error { return notChecked(why) }

type notChecked string

func (e notChecked) Error() string        { return string(e) }
func (e notChecked) Is(target error) bool { return target == ErrNotChecked }

// probeBlob is what ProbeBucket writes. A blob store names a blob by its hash, so every check writes
// the same blob and the bucket holds one probe however often it runs.
var probeBlob = []byte("agni serve --check wrote this to test that the server can write here.\n")

// ProbeBucket writes a small blob to the s3://, gs:// or azblob:// URL that flag names, signed as the
// server signs, and reads it back (agni issue 2269). It reports the role the server needs to write
// there. A file:// or empty URL returns ErrNotChecked.
func ProbeBucket(ctx context.Context, flag, url string, opts ...Option) error {
	if scheme, _, _ := strings.Cut(url, "://"); scheme != "s3" && scheme != "gs" && scheme != "azblob" {
		return ErrNotChecked
	}
	var o options
	for _, f := range opts {
		f(&o)
	}
	remote, err := remoteBlobs(ctx, flag, strings.TrimSuffix(url, "/"), o)
	if err != nil {
		return err
	}
	h, err := remote.Put(ctx, bytes.NewReader(probeBlob))
	if err != nil {
		return fmt.Errorf("writing a probe: %w", err)
	}
	r, err := remote.Open(ctx, h)
	if err != nil {
		return fmt.Errorf("reading the probe back: %w", err)
	}
	defer r.Close()
	got, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("reading the probe back: %w", err)
	}
	if !bytes.Equal(got, probeBlob) {
		return fmt.Errorf("the probe read back as %d bytes, not the %d written", len(got), len(probeBlob))
	}
	return nil
}

// CheckSource asks whether an s3://, gs:// or azblob:// mount source is there and readable, signed as
// the server signs --uploads, through the bucket driver's Check (agni issue 2293). It lists one level
// under the source, so it needs only a reader role and reads no file. An empty Azure container
// passes, and a missing bucket or container, or a prefix with nothing under it, is not found.
// Another scheme returns ErrNotChecked.
func CheckSource(ctx context.Context, source string, opts ...Option) error {
	var o options
	for _, f := range opts {
		f(&o)
	}
	scheme, rest, _ := strings.Cut(source, "://")
	var d *bucket.Driver
	var creds mounts.Credentials
	switch scheme {
	case "s3":
		var so []s3drv.Option
		if o.s3Endpoint != "" {
			so = append(so, s3drv.WithEndpoint(o.s3Endpoint))
		}
		d, creds = s3drv.New(nil, so...), mounts.AWSCredentials{DefaultChain: true}
	case "gs":
		var gopts []gcsdrv.Option
		if o.gcsEndpoint != "" {
			gopts = append(gopts, gcsdrv.WithEndpoint(o.gcsEndpoint))
		}
		d = gcsdrv.New(nil, gopts...)
		if ts, err := google.DefaultTokenSource(ctx, gcsReadOnly); err == nil {
			creds = mounts.Bearer(ts)
		} else if o.gcsEndpoint == "" {
			return fmt.Errorf("no Application Default Credentials: %w", err)
		}
	case "azblob":
		var aopts []azdrv.Option
		if o.azblobEndpoint != "" {
			aopts = append(aopts, azdrv.WithEndpoint(o.azblobEndpoint))
		}
		account, _, _ := strings.Cut(rest, "/")
		var err error
		if creds, err = azdrv.DefaultCredentials(account); err != nil {
			return err
		}
		d = azdrv.New(nil, aopts...)
	default:
		return ErrNotChecked
	}
	return d.Check(ctx, source, creds)
}

// gcsReadOnly is the OAuth scope CheckSource signs a gs:// source with, since it only lists.
const gcsReadOnly = "https://www.googleapis.com/auth/devstorage.read_only"

// PingStore opens a connection to a postgres:// --store and pings it, signing in with an Entra
// token when the URL names azure_auth=entra. It runs no migration and reads no record. Another
// scheme returns ErrNotChecked.
func PingStore(ctx context.Context, store string, opts ...Option) error {
	if !strings.HasPrefix(store, "postgres://") && !strings.HasPrefix(store, "postgresql://") {
		return ErrNotChecked
	}
	var o options
	for _, f := range opts {
		f(&o)
	}
	dsn, entra, err := postgresDSN(store)
	if err != nil {
		return err
	}
	var popts []sqlrecords.PostgresOption
	if entra {
		cred := o.azureCredential
		if cred == nil {
			if cred, err = azidentity.NewDefaultAzureCredential(nil); err != nil {
				return fmt.Errorf("azure_auth=entra and no Azure credential: %w", err)
			}
		}
		popts = append(popts, sqlrecords.WithPassword(entraToken(cred)))
	}
	db, err := sqlrecords.OpenPostgres(dsn, popts...)
	if err != nil {
		return err
	}
	defer closeDB(db)
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// UploadsCacheUse reports a bucket --uploads' local cache: its folder, the bytes its copies hold,
// the bound the sweep trims it to, and the bytes free on its volume, -1 where the system doesn't say
// (agni issue 2305). A file:// or empty --uploads returns ErrNotChecked.
func UploadsCacheUse(uploads string, opts ...Option) (dir string, held, max, free int64, err error) {
	var o options
	for _, f := range opts {
		f(&o)
	}
	local, remote, err := uploadsLocal(uploads, o)
	if err != nil {
		return "", 0, 0, 0, err
	}
	if remote == "" {
		return "", 0, 0, 0, ErrNotChecked
	}
	if dir, err = folderOf("uploads-cache", local, map[string]string{"file": ""}); err != nil {
		return "", 0, 0, 0, err
	}
	held = bytesUnder(filepath.Join(dir, "blobs"))
	free = -1
	if f, ok := volumeFree(dir); ok {
		free = f
	}
	return dir, held, cacheMax(dir, o), free, nil
}
