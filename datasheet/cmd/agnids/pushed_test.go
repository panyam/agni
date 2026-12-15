package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/oneauth/core"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/datasheet/docparts"
	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	"github.com/panyam/agni/datasheet/dsservice"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
)

// pushedServer is agnids serve over a store, an answers store and uploads in temp folders, with a
// mount "m" holding the synthetic PDF at ti/TXB0104.pdf.
type pushedServer struct {
	url, uploads string
	store        *dsservice.DatasheetStore
	pdf          []byte
	pages        []docparts.Part
	cat          []byte
	name         string
}

func newPushedServer(t *testing.T, gated bool) (*pushedServer, string) {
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
	s := &pushedServer{uploads: uploads, store: ds, pdf: docpartstest.PDF("TXB0104", 3)}
	writePDF(t, filepath.Join(pdfs, "ti", "TXB0104.pdf"), string(s.pdf))
	pages, cat, catPart, err := docparts.Split(docpartstest.Doc(s.pdf, "TXB0104", 3))
	if err != nil {
		t.Fatal(err)
	}
	s.pages, s.cat, s.name = pages, catPart.Bytes, "datasheets/"+strings.TrimPrefix(cat.GetContentHash(), "sha256:")
	mux := newWorkbenchMuxFor(tableOf([]mounts.Mount{mountset.Folder("m", pdfs)}), workbenchAccess{}, "", nil, "", nil, nil, nil, ds)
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

// push sends the datasheet the way agnids push does: ask, send what is missing, ask again.
func (s *pushedServer) push(t *testing.T, c dsapiconnect.DatasheetStoreServiceClient, withPDF bool) (*dsapi.StoredDatasheet, []string) {
	t.Helper()
	ctx := context.Background()
	req := &dsapi.UpdateDatasheetRequest{Datasheet: &dsapi.StoredDatasheet{Name: s.name, Variants: []string{"TXB0104PWR"}}, Catalog: s.cat, WithPdf: withPDF, AllowMissing: true}
	rec, err := c.UpdateDatasheet(ctx, req)
	if err == nil {
		return rec, nil
	}
	var missing []string
	var ce *connect.Error
	if errors.As(err, &ce) && ce.Code() == connect.CodeFailedPrecondition {
		for _, d := range ce.Details() {
			if v, derr := d.Value(); derr == nil {
				if bm, ok := v.(*webapi.BlobsMissing); ok {
					missing = append(missing, bm.GetSha256()...)
				}
			}
		}
	}
	if len(missing) == 0 {
		t.Fatalf("the push answered %v, want the missing blobs named", err)
	}
	up := &dsapi.UploadDatasheetBlobsRequest{}
	for _, p := range s.pages {
		if contains(missing, p.Ref.GetHash()) {
			up.Parts = append(up.Parts, p.Bytes)
		}
	}
	if withPDF {
		up.Pdf, up.ContentHash = s.pdf, "sha256:"+strings.TrimPrefix(s.name, "datasheets/")
	}
	if _, err := c.UploadDatasheetBlobs(ctx, up); err != nil {
		t.Fatal(err)
	}
	if rec, err = c.UpdateDatasheet(ctx, req); err != nil {
		t.Fatal(err)
	}
	return rec, missing
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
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

// A datasheet pushed to agnids serves its pages by hash and by name, and its PDF. With the PDF's
// blob gone the pages are still served, and the workbench reads the mounted PDF's pages from the
// parts (agni issue 2577).
func TestAPushedDatasheetsPagesAreServedWithoutItsPDF(t *testing.T) {
	s, _ := newPushedServer(t, false)
	c := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, s.url+APIPrefix)
	rec, missing := s.push(t, c, true)
	if len(missing) != 4 || !rec.GetPdfStored() {
		t.Fatalf("the push sent %d blobs and stored the PDF: %v, want the 3 pages and the PDF", len(missing), rec.GetPdfStored())
	}
	if _, again := s.push(t, c, true); len(again) != 0 {
		t.Errorf("pushing the same datasheet again sent %v, want nothing", again)
	}

	id := strings.TrimPrefix(s.name, "datasheets/")
	resp := get(t, s.url+dsservice.PushedPath+id+"/pages/2/raw")
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Cache-Control") != "no-cache" || resp.Header.Get("Location") != dsservice.PartsPath+s.pages[1].Ref.GetHash() {
		t.Errorf("page 2's raw path answered %d to %q with Cache-Control %q, want 302 to its part with no-cache", resp.StatusCode, resp.Header.Get("Location"), resp.Header.Get("Cache-Control"))
	}
	resp = get(t, s.url+dsservice.PartsPath+s.pages[1].Ref.GetHash())
	if b, _ := io.ReadAll(resp.Body); resp.StatusCode != http.StatusOK || string(b) != string(s.pages[1].Bytes) {
		t.Errorf("page 2's part answered %d with %d bytes, want its %d bytes", resp.StatusCode, len(b), len(s.pages[1].Bytes))
	}
	resp = get(t, s.url+dsservice.PushedPath+id+"/pdf")
	if b, _ := io.ReadAll(resp.Body); resp.StatusCode != http.StatusOK || string(b) != string(s.pdf) {
		t.Errorf("the PDF answered %d with %d bytes, want the pushed PDF", resp.StatusCode, len(b))
	}

	// The PDF goes, as a team that may not keep it removes it, and the pages stay.
	if err := os.RemoveAll(filepath.Join(s.uploads, "blobs")); err != nil {
		t.Fatal(err)
	}
	if resp := get(t, s.url+dsservice.PushedPath+id+"/pdf"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("the PDF answered %d after its blob went, want 404", resp.StatusCode)
	}
	if resp := get(t, s.url+dsservice.PartsPath+s.pages[2].Ref.GetHash()); resp.StatusCode != http.StatusOK {
		t.Errorf("page 3's part answered %d after the PDF went, want 200", resp.StatusCode)
	}

	ws := dsapiconnect.NewDatasheetServiceClient(http.DefaultClient, s.url+APIPrefix)
	lazy, err := ws.GetDocument(context.Background(), &dsapi.GetDocumentRequest{Uri: "mount://m/ti/TXB0104.pdf", PagesFromParts: true})
	if err != nil {
		t.Fatal(err)
	}
	if !lazy.GetExtracted() || lazy.GetDatasheet() != s.name || len(lazy.GetDocument().GetPages()) != 0 || lazy.GetDocument().GetPageCount() != 3 {
		t.Errorf("GetDocument with pages from parts answered %v, want %s's header with no pages", lazy, s.name)
	}
	whole, err := ws.GetDocument(context.Background(), &dsapi.GetDocumentRequest{Uri: "mount://m/ti/TXB0104.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	if whole.GetDatasheet() != "" || !proto.Equal(whole.GetDocument(), docpartstest.Doc(s.pdf, "TXB0104", 3)) {
		t.Errorf("GetDocument answered %v, want the pushed doc-IR joined from its parts", whole.GetDocument())
	}
}

// agnids --auth refuses a push with no token, as it refuses publishing a spec, and records the
// token's subject as the pusher.
func TestAPushNeedsWhatPublishingNeeds(t *testing.T) {
	s, key := newPushedServer(t, true)
	anon := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, s.url+APIPrefix)
	_, err := anon.UploadDatasheetBlobs(context.Background(), &dsapi.UploadDatasheetBlobsRequest{Parts: [][]byte{s.pages[0].Bytes}})
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("an upload with no token answered %v, want unauthenticated", err)
	}
	if resp := get(t, s.url+dsservice.PartsPath+s.pages[0].Ref.GetHash()); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("a part with no token answered %d, want 401", resp.StatusCode)
	}
	alice := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, s.url+APIPrefix, bearer(key))
	rec, _ := s.push(t, alice, false)
	if !strings.HasSuffix(rec.GetProducer(), "via agnids push, by alice") {
		t.Errorf("the record's producer is %q, want alice named as the pusher", rec.GetProducer())
	}
}
