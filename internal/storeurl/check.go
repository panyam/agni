package storeurl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	sdk "github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"

	azdrv "github.com/panyam/goapplib/storage/drivers/azblob"

	"github.com/panyam/agni/internal/records/sqlrecords"
)

// ErrNotChecked means a check has nothing to reach for its URL, such as a store in a local folder.
// agni serve --check reports it as skipped rather than failed.
var ErrNotChecked = errors.New("nothing to reach")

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

// ListContainer lists one name under an azblob://<account>/<container>/<prefix> mount source,
// signed as the server signs, so it needs only a reader role and reads no file. An empty container
// passes. Another scheme returns ErrNotChecked.
func ListContainer(ctx context.Context, source string, opts ...Option) error {
	rest, ok := strings.CutPrefix(source, "azblob://")
	if !ok {
		return ErrNotChecked
	}
	var o options
	for _, f := range opts {
		f(&o)
	}
	parts := strings.SplitN(strings.Trim(rest, "/"), "/", 3)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("%s names no container; write it as azblob://<account>/<container>/<prefix>", source)
	}
	account, cont, prefix := parts[0], parts[1], ""
	if len(parts) == 3 {
		prefix = strings.TrimSuffix(parts[2], "/") + "/"
	}
	creds, err := azdrv.DefaultCredentials(account)
	if err != nil {
		return err
	}
	var aopts []azdrv.Option
	if o.azblobEndpoint != "" {
		aopts = append(aopts, azdrv.WithEndpoint(o.azblobEndpoint))
	}
	client, err := azdrv.NewClient(account, creds, aopts...)
	if err != nil {
		return err
	}
	one := int32(1)
	pager := client.NewListBlobsFlatPager(cont, &sdk.ListBlobsFlatOptions{Prefix: &prefix, MaxResults: &one})
	if _, err := pager.NextPage(ctx); err != nil {
		var re *azcore.ResponseError
		if errors.As(err, &re) {
			return fmt.Errorf("listing %s: %d %s", cont, re.StatusCode, re.ErrorCode)
		}
		return fmt.Errorf("listing %s: %w", cont, err)
	}
	return nil
}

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
