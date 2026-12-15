package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/oneauth/core"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/datasheet/docparts"
	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	"github.com/panyam/agni/datasheet/dsservice"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
)

// pushedServer is agnids serve over a store, an answers store and uploads in temp folders, with a
// mount "m" holding the synthetic PDF at ti/TXB0104.pdf.
type pushedServer struct {
	url, uploads string
	pdf          []byte
	pages        []docparts.Part
	refs         []*dsapi.DocumentPage
	name, hash   string
}

const serverPages = 3

func newPushedServer(t *testing.T, gated bool, webDir ...string) (*pushedServer, string) {
	t.Helper()
	ctx := context.Background()
	storeDir, uploads, answers, pdfs := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	st, _, err := storeurl.Open(recordstest.StoreURL(t, storeDir), "file:///"+filepath.ToSlash(uploads))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ds, closeParts, err := openDatasheetStore(ctx, st, "file:///"+filepath.ToSlash(answers), gated)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closeParts() })
	s := &pushedServer{uploads: uploads, pdf: docpartstest.PDF("TXB0104", serverPages)}
	writePDF(t, filepath.Join(pdfs, "ti", "TXB0104.pdf"), string(s.pdf))
	d := docpartstest.Doc(s.pdf, "TXB0104", serverPages)
	if s.pages, s.refs, err = docparts.Pages(d); err != nil {
		t.Fatal(err)
	}
	s.hash = d.GetContentHash()
	s.name = "datasheets/" + strings.TrimPrefix(s.hash, "sha256:")
	mux := newWorkbenchMuxFor(tableOf([]mounts.Mount{mountset.Folder("m", pdfs)}), workbenchAccess{}, strings.Join(webDir, ""), nil, "", nil, nil, nil, nil, ds, docCaches{})
	key := ""
	var h http.Handler = mux
	if gated {
		tokens, err := st.Tokens()
		if err != nil {
			t.Fatal(err)
		}
		made, err := tokens.CreateAPIKey(ctx, &core.CreateAPIKeyRequest{Subject: "alice", Name: "alice"})
		if err != nil {
			t.Fatal(err)
		}
		key, h = made.FullKey, guard(mux, tokens, nil)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	s.url = srv.URL
	return s, key
}

func bearer(token string) connect.ClientOption {
	return connect.WithInterceptors(connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if token != "" {
				req.Header().Set("Authorization", "Bearer "+token)
			}
			return next(ctx, req)
		}
	}))
}

// createAndPush creates the datasheet over c, sends its PDF, and pushes pages first to last.
func (s *pushedServer) createAndPush(t *testing.T, c dsapiconnect.DatasheetStoreServiceClient, first, last int) *dsapi.Datasheet {
	t.Helper()
	ctx := context.Background()
	if _, err := c.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: s.hash, PageCount: serverPages, Variants: []string{"TXB0104PWR"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: s.pdf, ContentHash: s.hash}); err != nil {
		t.Fatal(err)
	}
	up := &dsapi.UploadDatasheetBlobsRequest{}
	for _, p := range s.pages[first-1 : last] {
		up.Parts = append(up.Parts, p.Bytes)
	}
	if _, err := c.UploadDatasheetBlobs(ctx, up); err != nil {
		t.Fatal(err)
	}
	resp, err := c.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: s.name, ContentHash: s.hash, Producer: "docpartstest/1", Pages: s.refs[first-1 : last]})
	if err != nil {
		t.Fatal(err)
	}
	return resp.GetDatasheet()
}

func get(t *testing.T, url string) *http.Response {
	t.Helper()
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

// A datasheet on agnids serves its pages by hash and by name, its PDF and its record at its URL.
// With the PDF's blob gone the pages are still served. The workbench reads the mounted PDF's pages
// from the parts, and a datasheet with some pages read says how many (agni issue 2577).
func TestADatasheetsPagesAreServedWithoutItsPDF(t *testing.T) {
	s, _ := newPushedServer(t, false)
	c := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, s.url+APIPrefix)
	rec := s.createAndPush(t, c, 1, 2)
	if rec.GetPagesPresent() != 2 || !rec.GetPdfStored() {
		t.Fatalf("after pages 1 and 2 the datasheet is %v, want 2 pages read and its PDF", rec)
	}

	id := strings.TrimPrefix(s.name, "datasheets/")
	resp := get(t, s.url+"/datasheets/"+id)
	var got map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil || resp.StatusCode != http.StatusOK || got["name"] != s.name || got["pagesPresent"] != float64(2) {
		t.Errorf("the datasheet's URL answered %d with %v (%v), want its record with 2 pages present", resp.StatusCode, got, err)
	}
	resp = get(t, s.url+dsservice.PushedPath+id+"/pages/2/raw")
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Cache-Control") != "no-cache" || resp.Header.Get("Location") != dsservice.PartsPath+s.pages[1].Ref.GetHash() {
		t.Errorf("page 2's raw path answered %d to %q with Cache-Control %q, want 302 to its part with no-cache", resp.StatusCode, resp.Header.Get("Location"), resp.Header.Get("Cache-Control"))
	}
	if resp := get(t, s.url+dsservice.PushedPath+id+"/pages/3/raw"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("page 3, not read yet, answered %d, want 404", resp.StatusCode)
	}
	resp = get(t, s.url+dsservice.PartsPath+s.pages[1].Ref.GetHash())
	if b, _ := io.ReadAll(resp.Body); resp.StatusCode != http.StatusOK || !bytes.Equal(b, s.pages[1].Bytes) {
		t.Errorf("page 2's part answered %d with %d bytes, want its %d bytes", resp.StatusCode, len(b), len(s.pages[1].Bytes))
	}
	resp = get(t, s.url+dsservice.PushedPath+id+"/pdf")
	if b, _ := io.ReadAll(resp.Body); resp.StatusCode != http.StatusOK || !bytes.Equal(b, s.pdf) {
		t.Errorf("the PDF answered %d with %d bytes, want the PDF", resp.StatusCode, len(b))
	}

	// The PDF goes, as a team that may not keep it removes it, and the pages stay.
	if err := os.RemoveAll(filepath.Join(s.uploads, "blobs")); err != nil {
		t.Fatal(err)
	}
	if resp := get(t, s.url+dsservice.PushedPath+id+"/pdf"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("the PDF answered %d after its blob went, want 404", resp.StatusCode)
	}
	if resp := get(t, s.url+dsservice.PartsPath+s.pages[0].Ref.GetHash()); resp.StatusCode != http.StatusOK {
		t.Errorf("page 1's part answered %d after the PDF went, want 200", resp.StatusCode)
	}

	ws := dsapiconnect.NewDatasheetServiceClient(http.DefaultClient, s.url+APIPrefix)
	lazy, err := ws.GetDocument(context.Background(), &dsapi.GetDocumentRequest{Uri: "mount://m/ti/TXB0104.pdf", PagesFromParts: true})
	if err != nil {
		t.Fatal(err)
	}
	if lazy.GetDatasheet() != s.name || lazy.GetPagesPresent() != 2 || len(lazy.GetDocument().GetPages()) != 0 || lazy.GetDocument().GetPageCount() != serverPages {
		t.Errorf("GetDocument with pages from parts answered %v, want %s's header with no pages and 2 of 3 present", lazy, s.name)
	}
	whole, err := ws.GetDocument(context.Background(), &dsapi.GetDocumentRequest{Uri: "mount://m/ti/TXB0104.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	if whole.GetDatasheet() != "" || whole.GetPagesPresent() != 2 || len(whole.GetDocument().GetPages()) != 2 {
		t.Errorf("GetDocument answered %d pages, %d present, want the 2 read joined from their parts", len(whole.GetDocument().GetPages()), whole.GetPagesPresent())
	}
}

// agnids --auth refuses a write with no token, as it refuses publishing a spec, and records the
// token's subject.
func TestAWriteNeedsWhatPublishingNeeds(t *testing.T) {
	s, key := newPushedServer(t, true)
	anon := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, s.url+APIPrefix)
	_, err := anon.CreateDatasheet(context.Background(), &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: s.hash, PageCount: serverPages}})
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("a create with no token answered %v, want unauthenticated", err)
	}
	if resp := get(t, s.url+dsservice.PartsPath+s.pages[0].Ref.GetHash()); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("a part with no token answered %d, want 401", resp.StatusCode)
	}
	alice := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, s.url+APIPrefix, bearer(key))
	s.createAndPush(t, alice, 1, 1)
	p, err := alice.GetDatasheetPage(context.Background(), &dsapi.GetDatasheetPageRequest{Name: s.name + "/pages/1"})
	if err != nil || p.GetPushedBy() != "alice" {
		t.Errorf("page 1 is %v (%v), want alice named as its pusher", p, err)
	}
}

// fakePdf2Doc writes a pdf2doc stand-in into a temp folder: a shell script that copies the doc-IR of
// the range --pages names, which the test wrote beside it, to -o. It answers the command to pass
// as --pdf2doc.
func fakePdf2Doc(t *testing.T, pdf []byte, pages int, ranges ...string) string {
	t.Helper()
	dir := t.TempDir()
	whole := docpartstest.Doc(pdf, "TXB0104", pages)
	for _, r := range ranges {
		var first, last int32
		if _, err := fmt.Sscanf(r, "%d-%d", &first, &last); err != nil {
			t.Fatal(err)
		}
		d := proto.Clone(whole).(*docpb.Document)
		d.Pages = d.Pages[first-1 : min(last, int32(pages))] // #nosec G115 -- a test's few pages
		b, err := prototext.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, r+".txtpb"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(dir, "pdf2doc.sh")
	body := `#!/bin/sh
# args: <pdf> --pages F-L -o OUT
cp "$(dirname "$0")/$3.txtpb" "$5"
`
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil { // #nosec G306 -- a test's own script
		t.Fatal(err)
	}
	return "sh " + script
}

// runCmd runs agnids with args and answers its output, its errors and how it ended.
func runCmd(args ...string) (string, string, error) {
	var out, errs bytes.Buffer
	cmd := rootCmd()
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&errs)
	err := cmd.Execute()
	return out.String(), errs.String(), err
}

// agnids datasheets create prints the datasheet's URL, and creating again prints the same one. agnids
// push refuses a datasheet not created and a PDF not its own. Two pushes of disjoint ranges run at
// once, both land, and a push of every page then sends nothing (agni issue 2577).
func TestAgnidsCreateThenPushRangesAtOnce(t *testing.T) {
	s, _ := newPushedServer(t, false)
	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "TXB0104.pdf")
	if err := os.WriteFile(pdfPath, s.pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	pdf2doc := fakePdf2Doc(t, s.pdf, serverPages, "1-1", "2-3", "1-2", "3-3")
	url := s.url + "/" + s.name
	push := func(extra ...string) (string, string, error) {
		return runCmd(append([]string{"push", url, pdfPath, "--remote", s.url, "--pdf2doc", pdf2doc}, extra...)...)
	}
	if _, _, err := push(); err == nil || !strings.Contains(err.Error(), "not_found") {
		t.Errorf("a push before the create answered %v, want not found", err)
	}

	out, _, err := runCmd("datasheets", "create", pdfPath, "--remote", s.url, "--mpn", "TXB0104PWR", "--maker", "Texas Instruments", "--no-pdf")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, url+"\n") || !strings.Contains(out, "0 of 3 pages read, PDF stored: false") {
		t.Errorf("create printed %q, want the URL %s and no pages read", out, url)
	}
	again, _, err := runCmd("datasheets", "create", pdfPath, "--remote", s.url)
	if err != nil || !strings.HasPrefix(again, url+"\n") || !strings.Contains(again, "PDF stored: true") {
		t.Errorf("creating again printed %q (%v), want the same URL, with the PDF sent this time", again, err)
	}

	other := filepath.Join(dir, "TXB0108.pdf")
	if err := os.WriteFile(other, docpartstest.PDF("TXB0108", serverPages), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runCmd("push", url, other, "--remote", s.url, "--pdf2doc", pdf2doc); err == nil || !strings.Contains(err.Error(), "not the datasheet's") {
		t.Errorf("a push of another PDF answered %v, want it refused", err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	reports := make([]string, 2)
	for i, pages := range []string{"1-1", "2-3"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, reports[i], errs[i] = push("--pages", pages)
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("the two pushes answered %v and %v", errs[0], errs[1])
	}
	if !strings.Contains(reports[0], "pushed 1 pages: 1 parts sent") || !strings.Contains(reports[1], "pushed 2 pages: 2 parts sent") {
		t.Errorf("the two pushes reported %q and %q, want 1 and 2 pages sent", reports[0], reports[1])
	}
	out, report, err := push("--pages-per-run", "2")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report, "pushed 3 pages: 0 parts sent, 3 the server held; 0 pages recorded, 3 unchanged") || !strings.Contains(out, "3 of 3 pages read") {
		t.Errorf("a push of every page reported %q and printed %q, want nothing sent and all 3 pages read", report, out)
	}
}

// fetch GETs url with an Accept header.
func fetch(t *testing.T, url, accept string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", accept)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// A datasheet's URL opens its page in the workbench for a browser, and answers its record as JSON to
// an API client, by Accept or by ?format=json (agni issue 2578).
func TestADatasheetsURLOpensItsPageInABrowser(t *testing.T) {
	s, _ := newPushedServer(t, false, "../../web")
	c := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, s.url+APIPrefix)
	s.createAndPush(t, c, 1, 2)
	url := s.url + "/" + s.name
	const browser = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"

	resp, body := fetch(t, url, browser)
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") || !strings.Contains(body, `id="ds-landing"`) {
		t.Errorf("a browser at the datasheet's URL got %d %q, want the workbench's page", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	for name, at := range map[string][2]string{
		"Accept: application/json": {url, "application/json"},
		"Accept: */*":              {url, "*/*"},
		"?format=json":             {url + "?format=json", browser},
	} {
		resp, body := fetch(t, at[0], at[1])
		var got map[string]any
		if err := json.Unmarshal([]byte(body), &got); err != nil || resp.StatusCode != http.StatusOK || got["name"] != s.name {
			t.Errorf("%s answered %d %q, want the record as JSON", name, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
	}
}
