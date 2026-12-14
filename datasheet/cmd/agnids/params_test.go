package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/internal/paramclient"
	"github.com/panyam/agni/internal/storeurl"
)

// agnids params serve serves a project's params folder over PartSpecService, and the client agni serve
// --params-url uses reads it back: a seeded part answers, an unseeded one is absent, and a folder
// without an index is at generation 1 (agni issue 2474).
func TestParamsServeAnswersPartSpecService(t *testing.T) {
	h, _, err := partSpecHandler(context.Background(), "file://../../../examples/properties-project/params")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := paramclient.New(srv.URL, "")
	specs, gen, err := c.BatchGet(context.Background(), []string{"syn-buck-3v3", "NOT-SEEDED"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || specs[0].GetMpn() != "SYN-BUCK-3V3" || gen != 1 {
		t.Errorf("BatchGet = %d specs at generation %d, want SYN-BUCK-3V3 alone at 1", len(specs), gen)
	}
	if g, err := c.Generation(context.Background()); err != nil || g != 1 {
		t.Errorf("Generation = %d, %v, want 1", g, err)
	}
}

// A corpus in a bucket serves as the same corpus in a folder does, and a spec published into the
// bucket, with the index's generation moved, reaches the next fetch (agni issue 2481).
func TestParamsServeReadsACorpusInABucket(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "us-east-1")
	endpoint, s3c := fakeS3(t)
	spec := func(mpn, class string) []byte {
		return []byte(fmt.Sprintf("mpn: %q\nmanufacturer: \"Example\"\ndevice_class: %q\n", mpn, class))
	}
	index := func(gen int) []byte {
		return []byte(fmt.Sprintf(`{"generation": %d, "entries": []}`, gen))
	}
	putS3(t, s3c, "corpus/xq7731.textproto", spec("XQ7731", "tvs"))
	putS3(t, s3c, "corpus/corpus.index.json", index(1))
	h, where, err := partSpecHandler(context.Background(), "s3://designs/corpus", storeurl.WithEndpoints(endpoint, ""))
	if err != nil {
		t.Fatal(err)
	}
	if where != "s3://designs/corpus" {
		t.Errorf("the handler names its corpus %q; want the URL", where)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := paramclient.New(srv.URL, "")
	got, gen, err := client.BatchGet(context.Background(), []string{"XQ7731", "YB2"})
	if err != nil || gen != 1 || len(got) != 1 || got[0].GetDeviceClass() != "tvs" {
		t.Fatalf("BatchGet = %v at %d, %v; want XQ7731 a tvs at generation 1", got, gen, err)
	}
	putS3(t, s3c, "corpus/yb2.textproto", spec("YB2", "regulator"))
	putS3(t, s3c, "corpus/corpus.index.json", index(2))
	got, gen, err = client.BatchGet(context.Background(), []string{"XQ7731", "YB2"})
	if err != nil || gen != 2 || len(got) != 2 {
		t.Errorf("after a publish BatchGet = %v at %d, %v; want both at generation 2", got, gen, err)
	}
}

// A team's read pods name the datasheet for a part the corpus has no spec for, from the corpus's
// index.yaml in its bucket (agni issue 2516). Before the index is written the same part is unresolved.
func TestParamsServeNamesAListedDatasheetForAPartWithNoSpec(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "us-east-1")
	endpoint, s3c := fakeS3(t)
	putS3(t, s3c, "corpus/xq7731.textproto", []byte("mpn: \"XQ7731\"\nmanufacturer: \"Example\"\ndevice_class: \"tvs\"\n"))
	h, _, err := partSpecHandler(context.Background(), "s3://designs/corpus", storeurl.WithEndpoints(endpoint, ""))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	ctx := context.Background()
	client := paramclient.New(srv.URL, "")
	sourceOf := func() (parampb.ResolutionSource, string) {
		t.Helper()
		_, _, res, err := client.Resolve(ctx, []string{"MAX20403AFLA/VY"}, []string{"VIN"})
		if err != nil || len(res) != 1 {
			t.Fatalf("Resolve = %v, %v; want one resolution", res, err)
		}
		return res[0].GetSource(), res[0].GetDocument()
	}
	if got, _ := sourceOf(); got != parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED {
		t.Fatalf("before the index MAX20403AFLA/VY = %v; want UNRESOLVED (the control)", got)
	}

	putS3(t, s3c, "corpus/index.yaml", []byte(`documents:
  - pdf: adi/MAX20403/MAX20403.pdf
    kind: datasheet
    source_url: https://example.com/max20403.pdf
    covers: [MAX20403]
    variants: [MAX20403AFLA/VY]
`))
	if got, doc := sourceOf(); got != parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON || doc != "https://example.com/max20403.pdf" {
		t.Errorf("after the index MAX20403AFLA/VY = %v naming %q; want NEEDS_PERSON naming the source_url", got, doc)
	}
	listing := paramconnect.NewDatasheetListingServiceClient(http.DefaultClient, srv.URL)
	rows, err := listing.ListDatasheets(ctx, &parampb.ListDatasheetsRequest{Variant: "max20403afla/vy"})
	if err != nil || len(rows.GetDatasheets()) != 1 || rows.GetDatasheets()[0].GetPdf() != "adi/MAX20403/MAX20403.pdf" {
		t.Errorf("ListDatasheets(MAX20403AFLA/VY) = %v, %v; want the one row", rows, err)
	}
	if rows, err := listing.ListDatasheets(ctx, &parampb.ListDatasheetsRequest{Variant: "MAX20403"}); err != nil || len(rows.GetDatasheets()) != 0 {
		t.Errorf("ListDatasheets by a designation the sheet covers = %v, %v; want no rows", rows, err)
	}
	if _, err := listing.GetDatasheet(ctx, &parampb.GetDatasheetRequest{Pdf: "nope.pdf"}); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("GetDatasheet(nope.pdf) = %v; want NotFound", err)
	}
}

// fakeS3 serves an in-memory S3 with a designs bucket, and returns its URL and the backend a test
// writes objects through.
func fakeS3(t *testing.T) (string, *s3mem.Backend) {
	t.Helper()
	b := s3mem.New()
	if err := b.CreateBucket("designs"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(gofakes3.New(b).Server())
	t.Cleanup(srv.Close)
	return srv.URL, b
}

func putS3(t *testing.T, b *s3mem.Backend, key string, body []byte) {
	t.Helper()
	if _, err := b.PutObject("designs", key, map[string]string{}, bytes.NewReader(body), int64(len(body)), nil); err != nil {
		t.Fatal(err)
	}
}
