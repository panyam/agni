package main

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/internal/paramclient"
	"github.com/panyam/agni/internal/storeurl"
)

// The stub serves a project's params folder over PartSpecService, and the client agni serve
// --params-url uses reads it back: a seeded part answers, an unseeded one is absent, and a folder
// without an index is at generation 1 (agni issue 2474).
func TestParamsServeAnswersPartSpecService(t *testing.T) {
	h, _, err := partSpecHandler(context.Background(), "file://../../examples/properties-project/params")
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

// copyWithoutParams copies the properties project into a temp folder with its params folder and its
// params: line removed, so a datasheet claim can only come from the server's corpus.
func copyWithoutParams(t *testing.T) string {
	t.Helper()
	src := "../../examples/properties-project"
	dst := filepath.Join(t.TempDir(), "properties")
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if rel == "params" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if rel == "project.yaml" {
			data = []byte(strings.Replace(string(data), "\nparams: [params]\n", "\n", 1))
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// sortedLines is out's lines in order, for comparing two tables row by row.
func sortedLines(out string) []string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	slices.Sort(lines)
	return lines
}

// agni serve --params-url pointed at agni params serve over the properties project's params folder
// gives rev 1 the same counting claims as the project's own params: folder. The copy has no params
// folder, so its datasheet claims come through the stub (agni issue 2474).
func TestParamsURLOverTheStubMatchesTheProjectsParams(t *testing.T) {
	h, _, err := partSpecHandler(context.Background(), "../../examples/properties-project/params")
	if err != nil {
		t.Fatal(err)
	}
	stub := httptest.NewServer(h)
	defer stub.Close()
	bare := copyWithoutParams(t)
	args := []string{"--claims", "counts", "--format", "csv"}

	if own := runRoot(t, append([]string{"explain", filepath.Join(bare, "boards/rev-1")}, args...)...); strings.Contains(own, "datasheet:") {
		t.Fatalf("the copy without params lists a datasheet claim, so the stub would prove nothing:\n%s", own)
	}
	want := sortedLines(runRoot(t, append([]string{"explain", "../../examples/properties-project/boards/rev-1"}, args...)...))
	served := serveViewer(t, viewerOpts{paramsURL: stub.URL, uploadsDir: t.TempDir(), uploadMaxBytes: 1 << 26})
	got := sortedLines(runRoot(t, append([]string{"explain", filepath.Join(bare, "boards/rev-1"), "--remote", served}, args...)...))

	datasheet := 0
	for _, l := range want {
		if strings.Contains(l, "datasheet:") {
			datasheet++
		}
	}
	if datasheet < 10 {
		t.Fatalf("the project's own params gave %d datasheet claims, want at least 10", datasheet)
	}
	if !slices.Equal(got, want) {
		t.Errorf("claims through --params-url differ from the project's params\n got: %v\nwant: %v", got, want)
	}
}
