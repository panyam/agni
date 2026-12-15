package dsservice

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/panyam/agni/datasheet/doc"
	"github.com/panyam/agni/datasheet/doccache"
	"github.com/panyam/agni/datasheet/docparts"
	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// pushFixture is a store over a folder --store and in-memory blobs, and a synthetic datasheet of
// five pages split into parts.
type pushFixture struct {
	store          *DatasheetStore
	parts, uploads *blobs.Memory
	refs           *service.BlobRefStore
	pdf            []byte
	doc            *docpb.Document
	pages          []docparts.Part
	refsOf         []*dsapi.DocumentPage
	name, hash     string
}

const fixturePages = 5

func newPushFixture(t *testing.T) *pushFixture {
	t.Helper()
	recs, err := records.NewDir(filepath.Join(t.TempDir(), "store"))
	if err != nil {
		t.Fatal(err)
	}
	f := &pushFixture{parts: blobs.NewMemory(), uploads: blobs.NewMemory()}
	f.refs = service.BlobRefsIn(storeurl.ServiceRecords{Store: records.Sub(recs, service.BlobRefsKind)})
	f.store = NewDatasheetStore(f.parts, f.uploads, storeurl.ServiceRecords{Store: records.Sub(recs, DatasheetsKind)}, f.refs)
	f.pdf = docpartstest.PDF("TXB0104", fixturePages)
	f.doc = docpartstest.Doc(f.pdf, "TXB0104", fixturePages)
	if err := doc.Validate(f.doc); err != nil {
		t.Fatal(err)
	}
	if f.pages, f.refsOf, err = docparts.Pages(f.doc); err != nil {
		t.Fatal(err)
	}
	f.hash = f.doc.GetContentHash()
	f.name = "datasheets/" + strings.TrimPrefix(f.hash, "sha256:")
	return f
}

func (f *pushFixture) create(ctx context.Context) (*dsapi.Datasheet, error) {
	return f.store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{
		ContentHash: f.hash, PageCount: fixturePages, Title: "TXB0104", Maker: "Texas Instruments", Covers: []string{"TXB0104"},
		Variants: []string{"TXB0104PWR", "TXB0104RGYR"}, SourceUrl: "https://www.ti.com/lit/ds/symlink/txb0104.pdf",
	}})
}

// push sends pages first to last as agnids push does: their parts, then their records.
func (f *pushFixture) push(ctx context.Context, first, last int) (*dsapi.BatchCreateDatasheetPagesResponse, error) {
	up := &dsapi.UploadDatasheetBlobsRequest{}
	for _, p := range f.pages[first-1 : last] {
		up.Parts = append(up.Parts, p.Bytes)
	}
	if _, err := f.store.UploadDatasheetBlobs(ctx, up); err != nil {
		return nil, err
	}
	return f.store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{
		Parent: f.name, ContentHash: f.hash, Producer: "docpartstest/1", Pages: f.refsOf[first-1 : last]})
}

func signedIn(who string) context.Context {
	return service.WithCaller(context.Background(), service.Caller{Subject: who})
}

// A datasheet is created from its PDF's hash and page count, with no bytes. Creating it again answers
// the one there, unchanged, and UpdateDatasheet changes its metadata (agni issue 2577).
func TestCreateNeedsNoPDFAndIsIdempotent(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	rec, err := f.create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rec.GetName() != f.name || rec.GetPageCount() != fixturePages || rec.GetPagesPresent() != 0 || rec.GetPdfStored() || rec.GetCreatedBy() != "alice" {
		t.Errorf("the created datasheet is %v, want %s of 5 pages, none read, no PDF, made by alice", rec, f.name)
	}
	again, err := f.store.CreateDatasheet(signedIn("bob"), &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: f.hash, PageCount: fixturePages, Maker: "Someone else"}})
	if err != nil || again.GetMaker() != "Texas Instruments" || again.GetCreatedBy() != "alice" {
		t.Errorf("creating it again answered %v (%v), want the datasheet already there, unchanged", again, err)
	}
	if _, err := f.store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: f.hash, PageCount: 9}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("creating it with another page count answered %v, want an invalid argument", err)
	}
	if _, err := f.store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: "sha256:TXB", PageCount: 1}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a create with no hash answered %v, want an invalid argument", err)
	}
	upd, err := f.store.UpdateDatasheet(ctx, &dsapi.UpdateDatasheetRequest{Datasheet: &dsapi.Datasheet{Name: f.name, Maker: "TI", Title: "ignored"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"maker"}}})
	if err != nil || upd.GetMaker() != "TI" || upd.GetTitle() != "TXB0104" || len(upd.GetVariants()) != 2 {
		t.Errorf("updating the maker answered %v (%v), want only the maker changed", upd, err)
	}
	if _, err := f.store.UpdateDatasheet(ctx, &dsapi.UpdateDatasheetRequest{Datasheet: &dsapi.Datasheet{Name: f.name},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"page_count"}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("updating page_count answered %v, want an invalid argument", err)
	}
}

// A datasheet keeps the PDF's file name its creator picked, its base alone, so a page can print the
// push command that sends its missing pages.
func TestCreateKeepsThePDFsFileName(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	rec, err := f.store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{
		ContentHash: f.hash, PageCount: fixturePages, FileName: "downloads/../txb0104.pdf"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: rec.GetName()})
	if err != nil || got.GetFileName() != "txb0104.pdf" {
		t.Errorf("the datasheet's file name is %q (%v), want txb0104.pdf", got.GetFileName(), err)
	}
}

// Pages need their datasheet, and only its PDF's pages are taken.
func TestPagesNeedTheirDatasheetAndItsPDF(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if _, err := f.push(ctx, 1, 2); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("pushing pages before the datasheet exists answered %v, want not found", err)
	}
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	other := docpartstest.Doc([]byte("%PDF- another"), "TXB0104", fixturePages)
	_, otherRefs, err := docparts.Pages(other)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: f.name, ContentHash: f.hash, Pages: f.refsOf[:1]})
	if !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("pages with no producer answered %v, want an invalid argument", err)
	}
	_, err = f.store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: f.name, ContentHash: other.GetContentHash(), Producer: "docpartstest/1", Pages: otherRefs})
	if !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("pages of another PDF answered %v, want an invalid argument", err)
	}
	_, err = f.store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: f.name, ContentHash: f.hash, Producer: "docpartstest/1", Pages: f.refsOf[4:5]})
	var missing *MissingError
	if !errors.As(err, &missing) || len(missing.Hashes) != 1 {
		t.Errorf("a page whose part wasn't sent answered %v, want it named missing", err)
	}
	if _, err := f.push(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	invalid := func(what string, pages ...*dsapi.DocumentPage) {
		t.Helper()
		_, err := f.store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: f.name, ContentHash: f.hash, Producer: "docpartstest/1", Pages: pages})
		if !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("%s answered %v, want an invalid argument", what, err)
		}
	}
	swapped := proto.Clone(f.refsOf[1]).(*dsapi.DocumentPage)
	swapped.Number = 1
	invalid("page 2's part named page 1", swapped)
	bigger := proto.Clone(f.refsOf[0]).(*dsapi.DocumentPage)
	bigger.Part.Size++
	invalid("a part of the wrong size", bigger)
	past := proto.Clone(f.refsOf[0]).(*dsapi.DocumentPage)
	past.Number = fixturePages + 1
	invalid("a page past page_count", past)
	invalid("one page twice", f.refsOf[0], f.refsOf[0])
	if _, err := f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Parts: [][]byte{[]byte("not a page at all")}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("uploading bytes that are not a page answered %v, want an invalid argument", err)
	}
}

// Two pushes of disjoint ranges run at once and both land, since each page is a record of its own.
// The datasheet then has every page, and the doc-IR joined from them is the one read.
func TestDisjointPushesRunAtOnce(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make([]*dsapi.BatchCreateDatasheetPagesResponse, 2)
	errs := make([]error, 2)
	for i, r := range [][2]int{{1, 2}, {3, 5}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = f.push(signedIn([]string{"alice", "bob"}[i]), r[0], r[1])
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("the pushes answered %v and %v", errs[0], errs[1])
	}
	if !slices.Equal(results[0].GetCreated(), []int32{1, 2}) || !slices.Equal(results[1].GetCreated(), []int32{3, 4, 5}) {
		t.Errorf("the pushes recorded pages %v and %v, want 1-2 and 3-5", results[0].GetCreated(), results[1].GetCreated())
	}
	rec, err := f.store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: f.name})
	if err != nil || rec.GetPagesPresent() != fixturePages {
		t.Errorf("the datasheet has %d pages read (%v), want all 5", rec.GetPagesPresent(), err)
	}
	got, err := f.store.Document(ctx, strings.TrimPrefix(f.name, "datasheets/"))
	if err != nil {
		t.Fatal(err)
	}
	want := proto.Clone(f.doc).(*docpb.Document)
	want.Producer = "docpartstest/1"
	if !proto.Equal(got, want) {
		t.Errorf("the doc-IR joined from the pages is %v, want the one read", got)
	}
	page5, err := f.store.GetDatasheetPage(ctx, &dsapi.GetDatasheetPageRequest{Name: f.name + "/pages/5"})
	if err != nil || page5.GetPushedBy() != "bob" || page5.GetProducer() != "docpartstest/1" || page5.GetRawUri() != PartsPath+f.pages[4].Ref.GetHash() {
		t.Errorf("page 5 is %v (%v), want bob's, its producer and its part's raw URI", page5, err)
	}
}

// Pushing a range again changes nothing. A page an earlier push named with other bytes keeps the
// first, and the push reports it.
func TestOverlappingPushesKeepTheFirstPage(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.push(ctx, 1, 3); err != nil {
		t.Fatal(err)
	}
	again, err := f.push(ctx, 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(again.GetCreated(), []int32{4}) || !slices.Equal(again.GetUnchanged(), []int32{2, 3}) || len(again.GetKept()) != 0 {
		t.Errorf("an overlapping push recorded %v, left %v and kept %v, want 4 recorded and 2, 3 unchanged", again.GetCreated(), again.GetUnchanged(), again.GetKept())
	}
	reread := docpartstest.Page(2, "a second read of page 2")
	parts, refs, err := docparts.Pages(&docpb.Document{Pages: []*docpb.Page{reread}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Parts: [][]byte{parts[0].Bytes}}); err != nil {
		t.Fatal(err)
	}
	other, err := f.store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: f.name, ContentHash: f.hash, Producer: "another/2", Pages: refs})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(other.GetKept(), []int32{2}) {
		t.Errorf("another read of page 2 answered %v, want page 2 kept", other)
	}
	p2, err := f.store.GetDatasheetPage(ctx, &dsapi.GetDatasheetPageRequest{Name: f.name + "/pages/2"})
	if err != nil || p2.GetPart().GetHash() != f.pages[1].Ref.GetHash() {
		t.Errorf("page 2 names %v (%v), want the first read's part", p2.GetPart(), err)
	}
	refsOf2, err := f.refs.Get(ctx, f.name+"/pages/2")
	if err != nil || !slices.Equal(refsOf2.GetParts(), []string{f.pages[1].Ref.GetHash()}) {
		t.Errorf("page 2's blob reference names %v (%v), want the first read's part", refsOf2.GetParts(), err)
	}
}

// A datasheet with some pages read reports how many, and reads as a doc-IR of those pages.
func TestAPartialDatasheetReportsItsPages(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	if d, err := f.store.Document(ctx, strings.TrimPrefix(f.name, "datasheets/")); d != nil || err != nil {
		t.Errorf("a datasheet with no page read reads as %v (%v), want no doc-IR", d, err)
	}
	resp, err := f.push(ctx, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetDatasheet().GetPagesPresent() != 2 || resp.GetDatasheet().GetPageCount() != fixturePages {
		t.Errorf("after pages 2 and 3 the datasheet reports %d of %d, want 2 of 5", resp.GetDatasheet().GetPagesPresent(), resp.GetDatasheet().GetPageCount())
	}
	d, err := f.store.Document(ctx, strings.TrimPrefix(f.name, "datasheets/"))
	if err != nil || d.GetPageCount() != fixturePages || len(d.GetPages()) != 2 || d.GetPages()[0].GetNumber() != 2 {
		t.Fatalf("the partial doc-IR is %v (%v), want pages 2 and 3 of 5", d, err)
	}
	if err := doc.Validate(d); err != nil {
		t.Errorf("the partial doc-IR fails validation: %v", err)
	}
	pages, err := f.store.ListDatasheetPages(ctx, &dsapi.ListDatasheetPagesRequest{Parent: f.name})
	if err != nil || len(pages.GetPages()) != 2 {
		t.Errorf("the pages list %d (%v), want 2", len(pages.GetPages()), err)
	}
	if _, err := f.store.GetDatasheetPage(ctx, &dsapi.GetDatasheetPageRequest{Name: f.name + "/pages/1"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a page not read answered %v, want not found", err)
	}
}

// The PDF follows the create. It must be the datasheet's, with its page count.
func TestThePDFFollowsItsDatasheet(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	upload := func() error {
		_, err := f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: f.pdf, ContentHash: f.hash})
		return err
	}
	if err := upload(); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a PDF before its datasheet answered %v, want not found", err)
	}
	if _, err := f.store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: f.hash, PageCount: 3}}); err != nil {
		t.Fatal(err)
	}
	if err := upload(); !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "has 5 pages") {
		t.Errorf("a 5-page PDF for a datasheet of 3 answered %v, want its page count refused", err)
	}
	if _, err := f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: f.pdf, ContentHash: "sha256:" + strings.Repeat("0", 64)}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a PDF under another hash answered %v, want an invalid argument", err)
	}

	g := newPushFixture(t)
	if _, err := g.create(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := g.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: g.pdf, ContentHash: g.hash}); err != nil {
		t.Fatal(err)
	}
	rec, err := g.store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: g.name})
	if err != nil || !rec.GetPdfStored() || !strings.HasSuffix(rec.GetPdfUri(), "/pdf") {
		t.Errorf("after its PDF the datasheet is %v (%v), want the PDF stored", rec, err)
	}
	refs, err := g.refs.Get(ctx, g.name+"/pdf")
	if err != nil || !slices.Equal(refs.GetUploads(), []string{g.hash}) {
		t.Errorf("the PDF's blob reference names %v (%v), want the PDF", refs.GetUploads(), err)
	}
}

// The parts sweep keeps every page a push named, by each page's blob reference, and a delete lets
// them go.
func TestTheSweepKeepsEveryPushedPage(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.push(ctx, 1, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := f.push(ctx, 4, 5); err != nil {
		t.Fatal(err)
	}
	ref, b, err := service.MakePart(docpartstest.Page(9, "a page no record names"))
	if err != nil {
		t.Fatal(err)
	}
	if err := service.PutPart(ctx, f.parts, nil, "", ref, b); err != nil {
		t.Fatal(err)
	}
	f.parts.Later(48 * time.Hour)
	if _, err := f.parts.Sweep(ctx, 24*time.Hour, f.refs.PartsReferrer()); err != nil {
		t.Fatal(err)
	}
	for i, p := range f.pages {
		if ok, _ := f.parts.Has(ctx, blobs.Hash(p.Ref.GetHash())); !ok {
			t.Errorf("the sweep removed page %d", i+1)
		}
	}
	if ok, _ := f.parts.Has(ctx, blobs.Hash(ref.GetHash())); ok {
		t.Error("the sweep kept a part no page names")
	}
	if _, err := f.store.DeleteDatasheet(ctx, &dsapi.DeleteDatasheetRequest{Name: f.name}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.parts.Sweep(ctx, 24*time.Hour, f.refs.PartsReferrer()); err != nil {
		t.Fatal(err)
	}
	if ok, _ := f.parts.Has(ctx, blobs.Hash(f.pages[0].Ref.GetHash())); ok {
		t.Error("after the delete the sweep kept page 1")
	}
}

// A server that asks who calls refuses a write from no one, as a publish needs a signed-in caller.
func TestAWriteNeedsACallerWhenTheServerAsks(t *testing.T) {
	f := newPushFixture(t)
	f.store.RequireCaller()
	anon := context.Background()
	if _, err := f.create(anon); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("a create from no one answered %v, want permission denied", err)
	}
	if _, err := f.store.UploadDatasheetBlobs(anon, &dsapi.UploadDatasheetBlobsRequest{Parts: [][]byte{f.pages[0].Bytes}}); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("an upload from no one answered %v, want permission denied", err)
	}
	if _, err := f.store.BatchCreateDatasheetPages(anon, &dsapi.BatchCreateDatasheetPagesRequest{Parent: f.name}); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("pages from no one answered %v, want permission denied", err)
	}
	if _, err := f.store.DeleteDatasheet(anon, &dsapi.DeleteDatasheetRequest{Name: f.name}); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("a delete from no one answered %v, want permission denied", err)
	}
	if _, err := f.create(signedIn("alice")); err != nil {
		t.Errorf("a create from alice answered %v", err)
	}
}

// A family datasheet is found by any ordering code or designation it names, ignoring case.
func TestListFindsADatasheetByAnyPartItNames(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	for part, n := range map[string]int{"txb0104rgyr": 1, " TXB0104PWR ": 1, "TXB0104": 1, "TXB0108": 0, "": 1} {
		filter := ""
		if part != "" {
			filter = `part = "` + part + `"`
		}
		got, err := f.store.ListDatasheets(ctx, &dsapi.ListDatasheetsRequest{Filter: filter})
		if err != nil || len(got.GetDatasheets()) != n {
			t.Errorf("filter %q listed %d datasheets (%v), want %d", filter, len(got.GetDatasheets()), err, n)
		}
	}
	if _, err := f.store.ListDatasheets(ctx, &dsapi.ListDatasheetsRequest{Filter: "maker = x"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("an unknown filter answered %v, want an invalid argument", err)
	}
}

// A server with no stores tells the caller so.
func TestAStorelessServerSaysSo(t *testing.T) {
	var none *DatasheetStore
	if _, err := none.ListDatasheets(context.Background(), &dsapi.ListDatasheetsRequest{}); !errors.Is(err, ErrNoDatasheetStore) {
		t.Errorf("a server with no store answered %v, want ErrNoDatasheetStore", err)
	}
	if d, err := none.Document(context.Background(), strings.Repeat("a", 64)); d != nil || err != nil {
		t.Errorf("a server with no store read a document %v (%v), want none", d, err)
	}
}

// Two pushes leave a gap, and that is fine: one pushes pages 1-20 and another 30-50 of a 50-page PDF.
// The datasheet reports 41 of 50 pages, lists them in page order, and has no record for 21 to 29. A
// folder store lists its records by name, "10" before "2", so the order is the store's own.
func TestPushesWithAGapListInPageOrder(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	pdf := docpartstest.PDF("TXB0104", 50)
	d := docpartstest.Doc(pdf, "TXB0104", 50)
	pages, refs, err := docparts.Pages(d)
	if err != nil {
		t.Fatal(err)
	}
	name := "datasheets/" + strings.TrimPrefix(d.GetContentHash(), "sha256:")
	if _, err := f.store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: d.GetContentHash(), PageCount: 50}}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, r := range [][2]int{{30, 50}, {1, 20}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			up := &dsapi.UploadDatasheetBlobsRequest{}
			for _, p := range pages[r[0]-1 : r[1]] {
				up.Parts = append(up.Parts, p.Bytes)
			}
			if _, errs[i] = f.store.UploadDatasheetBlobs(ctx, up); errs[i] != nil {
				return
			}
			_, errs[i] = f.store.BatchCreateDatasheetPages(ctx, &dsapi.BatchCreateDatasheetPagesRequest{Parent: name, ContentHash: d.GetContentHash(), Producer: "docpartstest/1", Pages: refs[r[0]-1 : r[1]]})
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("the pushes answered %v and %v", errs[0], errs[1])
	}
	rec, err := f.store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: name})
	if err != nil || rec.GetPagesPresent() != 41 || rec.GetPageCount() != 50 {
		t.Errorf("the datasheet reports %d of %d pages (%v), want 41 of 50", rec.GetPagesPresent(), rec.GetPageCount(), err)
	}
	list, err := f.store.ListDatasheetPages(ctx, &dsapi.ListDatasheetPagesRequest{Parent: name})
	if err != nil {
		t.Fatal(err)
	}
	var got []int32
	for _, p := range list.GetPages() {
		got = append(got, p.GetNumber())
	}
	var want []int32
	for n := int32(1); n <= 50; n++ {
		if n <= 20 || n >= 30 {
			want = append(want, n)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("the pages list as %v, want 1 to 20 then 30 to 50", got)
	}
	joined, err := f.store.Document(ctx, strings.TrimPrefix(name, "datasheets/"))
	if err != nil || len(joined.GetPages()) != 41 || joined.GetPages()[20].GetNumber() != 30 {
		t.Errorf("the doc-IR holds %d pages (%v), want 41 with page 30 after page 20", len(joined.GetPages()), err)
	}
	if err := doc.Validate(joined); err != nil {
		t.Errorf("the doc-IR with a gap fails validation: %v", err)
	}
}

// Editors of one pushed datasheet read one join of its pages, and a page pushed after it is in the
// next Document, never hidden by the kept join (agni issue 2617).
func TestDocumentSharesOneJoinUntilAPageArrives(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	docs := doccache.New(doccache.DefaultBytes)
	f.store.WithDocCache(docs)
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.push(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	id := strings.TrimPrefix(f.hash, "sha256:")
	a, err := f.store.Document(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.store.Document(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if a != b || len(a.GetPages()) != 2 {
		t.Fatalf("two reads: same copy %v, %d pages; want one join of 2 pages", a == b, len(a.GetPages()))
	}
	if _, err := f.push(ctx, 3, 5); err != nil {
		t.Fatal(err)
	}
	c, err := f.store.Document(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.GetPages()) != fixturePages {
		t.Errorf("after pushing pages 3-5 Document has %d pages; want %d", len(c.GetPages()), fixturePages)
	}
	if h, m, _ := docs.Stats(); h != 1 || m != 2 {
		t.Errorf("cache: %d hits, %d joins; want 1 hit and 2 joins", h, m)
	}
}

// An upload that asks for its pages to be read queues one operation through the host's queue and
// names it. One that doesn't, as agnids datasheets create sends, queues nothing (agni issue 2577).
func TestAPDFUploadAskingToPrepareQueuesItsPages(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	var queued []string
	f.store.WithPrepareQueue(func(_ context.Context, name string) (string, error) {
		queued = append(queued, name)
		return "operations/1", nil
	})
	if _, err := f.create(ctx); err != nil {
		t.Fatal(err)
	}
	resp, err := f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: f.pdf, ContentHash: f.hash})
	if err != nil || resp.GetOperation() != "" || len(queued) != 0 {
		t.Fatalf("a plain PDF upload = %v, %v, queued %v; want nothing queued", resp, err, queued)
	}
	resp, err = f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: f.pdf, ContentHash: f.hash, Prepare: true})
	if err != nil || resp.GetOperation() != "operations/1" || len(queued) != 1 || queued[0] != f.name {
		t.Errorf("an upload asking to prepare = %v, %v, queued %v; want operations/1 for %s", resp, err, queued, f.name)
	}
	// Once every page is there, nothing is left to read.
	if _, err := f.push(ctx, 1, fixturePages); err != nil {
		t.Fatal(err)
	}
	resp, err = f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: f.pdf, ContentHash: f.hash, Prepare: true})
	if err != nil || resp.GetOperation() != "" || len(queued) != 1 {
		t.Errorf("asking to prepare a whole datasheet = %v, %v, queued %v; want nothing queued", resp, err, queued)
	}
	if _, err := f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Prepare: true}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("asking to prepare with no PDF = %v; want an invalid argument", err)
	}
}
