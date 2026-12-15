package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/datasheet/docparts"
	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
)

// A pushed datasheet no folder mounts is transcribed by its name, datasheets/{sha256}: its doc-IR,
// its proposals, its overlays and the drafts citing it. A mounted copy of the same PDF reads the same
// overlays and drafts, since all are keyed by the PDF's hash (agni issue 2595).
func TestAPushedDatasheetIsTranscribedByItsName(t *testing.T) {
	ctx := context.Background()
	storeDir, uploads, answers, corpus, pdfs := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	st, _, err := storeurl.Open(recordstest.StoreURL(t, storeDir), "file:///"+filepath.ToSlash(uploads))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ds, closeParts, err := openDatasheetStore(ctx, st, "file:///"+filepath.ToSlash(answers), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = closeParts() })
	pdf := docpartstest.PDF("TXB0104", serverPages)
	d := docpartstest.Doc(pdf, "TXB0104", serverPages)
	pages, refs, err := docparts.Pages(d)
	if err != nil {
		t.Fatal(err)
	}
	writePDF(t, filepath.Join(pdfs, "ti", "TXB0104.pdf"), string(pdf))
	mux := newWorkbenchMuxFor(tableOf([]mounts.Mount{mountset.Folder("m", pdfs)}), workbenchAccess{}, "", nil, "", newOSDraftStore(corpus).c, nil, nil, nil, ds, docCaches{})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	store := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, srv.URL+APIPrefix)
	rec, err := store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: d.GetContentHash(), PageCount: serverPages}})
	if err != nil {
		t.Fatal(err)
	}
	up := &dsapi.UploadDatasheetBlobsRequest{}
	for _, p := range pages {
		up.Parts = append(up.Parts, p.Bytes)
	}
	if _, err := store.UploadDatasheetBlobs(ctx, up); err != nil {
		t.Fatal(err)
	}
	if _, err := store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: rec.GetName(), ContentHash: d.GetContentHash(), Producer: "test", Pages: refs}); err != nil {
		t.Fatal(err)
	}
	svc := dsapiconnect.NewDatasheetServiceClient(http.DefaultClient, srv.URL+APIPrefix)
	byName := rec.GetName()
	mounted := mustURI("m", "ti/TXB0104.pdf").String()

	// Its doc-IR comes as a header naming the datasheet, whose pages the page reads from parts, or
	// whole. Extract reads a mounted PDF, so it is never offered here.
	head, err := svc.GetDocument(ctx, &dsapi.GetDocumentRequest{Datasheet: byName, PagesFromParts: true})
	if err != nil || head.GetDatasheet() != byName || head.GetPagesPresent() != serverPages || len(head.GetDocument().GetPages()) != 0 || head.GetExtractAvailable() {
		t.Errorf("GetDocument from parts = %v, %v; want %s's header with %d pages present and no Extract", head, err, byName, serverPages)
	}
	whole, err := svc.GetDocument(ctx, &dsapi.GetDocumentRequest{Datasheet: byName})
	if err != nil || !whole.GetExtracted() || len(whole.GetDocument().GetPages()) != serverPages {
		t.Errorf("GetDocument whole = %d pages, %v; want %d", len(whole.GetDocument().GetPages()), err, serverPages)
	}
	prop, err := svc.ProposeCandidates(ctx, &dsapi.ProposeCandidatesRequest{Datasheet: byName, Mpn: "TXB0104", Symbol: "VCCA"})
	if err != nil || !prop.GetExtracted() {
		t.Errorf("ProposeCandidates = %v, %v; want it to read the pushed doc-IR", prop, err)
	}

	// An overlay saved on the pushed page is the mounted copy's too.
	set := &dsapi.AnnotationSet{Author: "alice", DocId: "TXB0104", Annotations: []*dsapi.RegionAnnotation{{RegionId: "p1.t1", Type: "electrical", Page: 1}}}
	if _, err := svc.SaveAnnotations(ctx, &dsapi.SaveAnnotationsRequest{Datasheet: byName, Set: set}); err != nil {
		t.Fatal(err)
	}
	for _, req := range []*dsapi.GetAnnotationsRequest{{Datasheet: byName}, {Uri: mounted}} {
		got, err := svc.GetAnnotations(ctx, req)
		if err != nil || len(got.GetSets()) != 1 || got.GetSets()[0].GetAnnotations()[0].GetRegionId() != "p1.t1" {
			t.Errorf("GetAnnotations(%v) = %v, %v; want alice's overlay", req, got, err)
		}
	}

	// A draft cites the PDF by its hash, from the mounted view or the pushed page, and the pushed page
	// lists it by that hash.
	cite := func(mpn string, uris ...string) {
		t.Helper()
		spec := &parampb.PartSpec{Mpn: mpn, Manufacturer: "Texas Instruments", Docs: []*parampb.SourceDoc{{Id: "src", ContentHash: d.GetContentHash()}}}
		if _, err := svc.SaveDraft(ctx, &dsapi.SaveDraftRequest{Draft: &dsapi.Draft{Mpn: mpn, Spec: spec, DocumentUris: uris}}); err != nil {
			t.Fatal(err)
		}
	}
	cite("TXB0104PWR", mounted)
	cite("TXB0104RUTR")
	other := &parampb.PartSpec{Mpn: "LM1117", Manufacturer: "Texas Instruments", Docs: []*parampb.SourceDoc{{Id: "src", ContentHash: "sha256:" + strings.Repeat("0", 64)}}}
	if _, err := svc.SaveDraft(ctx, &dsapi.SaveDraftRequest{Draft: &dsapi.Draft{Mpn: "LM1117", Spec: other}}); err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListDrafts(ctx, &dsapi.ListDraftsRequest{ContentHash: d.GetContentHash()})
	var got []string
	for _, dr := range list.GetDrafts() {
		got = append(got, dr.GetMpn())
	}
	if err != nil || strings.Join(got, " ") != "TXB0104PWR TXB0104RUTR" {
		t.Errorf("ListDrafts by hash = %v, %v; want the two drafts citing the PDF, not LM1117", got, err)
	}

	// A request names its document one way.
	if _, err := svc.GetDocument(ctx, &dsapi.GetDocumentRequest{Datasheet: byName, Uri: mounted}); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("GetDocument by uri and datasheet = %v; want InvalidArgument", err)
	}
	if _, err := svc.ListDrafts(ctx, &dsapi.ListDraftsRequest{ContentHash: d.GetContentHash(), DocumentUri: mounted}); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("ListDrafts by uri and hash = %v; want InvalidArgument", err)
	}
	if _, err := svc.GetDocument(ctx, &dsapi.GetDocumentRequest{Datasheet: "datasheets/nope"}); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("GetDocument of a malformed name = %v; want InvalidArgument", err)
	}
}
