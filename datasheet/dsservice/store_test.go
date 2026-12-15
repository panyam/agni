package dsservice

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/datasheet/doc"
	"github.com/panyam/agni/datasheet/docparts"
	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// pushFixture is a store over a folder --store and in-memory blobs, and a synthetic datasheet of
// three pages split into parts.
type pushFixture struct {
	store          *DatasheetStore
	parts, uploads blobs.Store
	refs           *service.BlobRefStore
	pdf            []byte
	pages          []docparts.Part
	cat            []byte
	name           string
}

func newPushFixture(t *testing.T) *pushFixture {
	t.Helper()
	recs, err := records.NewDir(filepath.Join(t.TempDir(), "store"))
	if err != nil {
		t.Fatal(err)
	}
	f := &pushFixture{parts: blobs.NewMemory(), uploads: blobs.NewMemory()}
	f.refs = service.BlobRefsIn(storeurl.ServiceRecords{Store: records.Sub(recs, service.BlobRefsKind)})
	f.store = NewDatasheetStore(f.parts, f.uploads, storeurl.ServiceRecords{Store: records.Sub(recs, DatasheetsKind)}, f.refs)
	f.pdf = docpartstest.PDF("TXB0104", 3)
	d := docpartstest.Doc(f.pdf, "TXB0104", 3)
	if err := doc.Validate(d); err != nil {
		t.Fatal(err)
	}
	pages, _, catPart, err := docparts.Split(d)
	if err != nil {
		t.Fatal(err)
	}
	f.pages, f.cat = pages, catPart.Bytes
	f.name = "datasheets/" + strings.TrimPrefix(d.GetContentHash(), "sha256:")
	return f
}

func (f *pushFixture) update(ctx context.Context, withPDF bool) (*dsapi.StoredDatasheet, error) {
	return f.store.UpdateDatasheet(ctx, &dsapi.UpdateDatasheetRequest{
		Datasheet: &dsapi.StoredDatasheet{Name: f.name, Maker: "Texas Instruments", Covers: []string{"TXB0104"},
			Variants: []string{"TXB0104PWR", "TXB0104RGYR"}, SourceUrl: "https://www.ti.com/lit/ds/symlink/txb0104.pdf"},
		Catalog: f.cat, WithPdf: withPDF, AllowMissing: true,
	})
}

func (f *pushFixture) upload(ctx context.Context, hashes []string, withPDF bool) error {
	req := &dsapi.UploadDatasheetBlobsRequest{}
	for _, p := range f.pages {
		if slices.Contains(hashes, p.Ref.GetHash()) {
			req.Parts = append(req.Parts, p.Bytes)
		}
	}
	if withPDF {
		req.Pdf, req.ContentHash = f.pdf, string(blobs.HashOf(f.pdf))
	}
	_, err := f.store.UploadDatasheetBlobs(ctx, req)
	return err
}

func signedIn(who string) context.Context {
	return service.WithCaller(context.Background(), service.Caller{Subject: who})
}

// A push asks for what the server lacks, sends it, and writes a record naming the catalog, the
// producer and its pusher. Pushing again sends nothing, and the doc-IR joined from the parts is the
// one pushed (agni issue 2577).
func TestAPushSendsWhatIsMissingAndWritesTheRecord(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	_, err := f.update(ctx, true)
	var missing *MissingError
	if !errors.As(err, &missing) {
		t.Fatalf("the first push answered %v, want the missing blobs", err)
	}
	want := []string{string(blobs.HashOf(f.pdf))}
	for _, p := range f.pages {
		want = append(want, p.Ref.GetHash())
	}
	if !sameSet(missing.Hashes, want) {
		t.Fatalf("the first push asked for %v, want the 3 pages and the PDF %v", missing.Hashes, want)
	}
	if err := f.upload(ctx, missing.Hashes, true); err != nil {
		t.Fatal(err)
	}
	rec, err := f.update(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	if rec.GetName() != f.name || rec.GetPageCount() != 3 || !rec.GetPdfStored() || rec.GetTitle() != "TXB0104" || rec.GetMaker() != "Texas Instruments" {
		t.Errorf("the record is %v, want %s of 3 pages with its PDF, titled TXB0104 by Texas Instruments", rec, f.name)
	}
	if rec.GetProducer() != "docpartstest/1 via agnids push, by alice" {
		t.Errorf("the record's producer is %q, want the doc-IR's producer and its pusher", rec.GetProducer())
	}
	if rec.GetCatalog().GetType() != docparts.CatalogType || !strings.HasSuffix(rec.GetPdfUri(), "/pdf") {
		t.Errorf("the record names catalog %v and PDF %q, want a catalog part and a PDF URI", rec.GetCatalog(), rec.GetPdfUri())
	}
	again, err := f.update(ctx, true)
	if err != nil {
		t.Errorf("pushing the same datasheet again answered %v, want no blob asked for", err)
	} else if !again.GetCreateTime().AsTime().Equal(rec.GetCreateTime().AsTime()) {
		t.Errorf("pushing again moved the create time from %v to %v", rec.GetCreateTime(), again.GetCreateTime())
	}
	got, err := f.store.Document(ctx, strings.TrimPrefix(f.name, "datasheets/"))
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(got, docpartstest.Doc(f.pdf, "TXB0104", 3)) {
		t.Errorf("the doc-IR joined from the parts is %v, want the one pushed", got)
	}
	refs, err := f.refs.Get(ctx, f.name)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs.GetParts()) != 4 || !slices.Equal(refs.GetUploads(), []string{rec.GetContentHash()}) {
		t.Errorf("the blob references name parts %v and uploads %v, want the catalog and 3 pages, and the PDF", refs.GetParts(), refs.GetUploads())
	}
	pages, err := f.store.ListDatasheetPages(ctx, &dsapi.ListDatasheetPagesRequest{Parent: f.name})
	if err != nil || len(pages.GetPages()) != 3 || pages.GetPages()[2].GetName() != f.name+"/pages/3" || pages.GetPages()[2].GetRawUri() != PartsPath+f.pages[2].Ref.GetHash() {
		t.Errorf("the pages list as %v (%v), want 3 named by number with their part's raw URI", pages, err)
	}
}

// A push with --no-pdf keeps the pages and the source URL, and says the PDF isn't stored.
func TestAPushWithoutThePDFKeepsThePages(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	_, err := f.update(ctx, false)
	var missing *MissingError
	if !errors.As(err, &missing) || len(missing.Hashes) != 3 {
		t.Fatalf("a push with no PDF answered %v, want the 3 pages asked for and no PDF", err)
	}
	if err := f.upload(ctx, missing.Hashes, false); err != nil {
		t.Fatal(err)
	}
	rec, err := f.update(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if rec.GetPdfStored() || rec.GetPdfUri() != "" || rec.GetSourceUrl() == "" {
		t.Errorf("the record is %v, want no PDF stored and the source URL kept", rec)
	}
	if ok, _ := f.uploads.Has(ctx, blobs.HashOf(f.pdf)); ok {
		t.Error("a push with --no-pdf stored the PDF")
	}
	if _, err := f.store.PDF(ctx, strings.TrimPrefix(f.name, "datasheets/")); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("the PDF of a datasheet pushed without it answered %v, want not found", err)
	}
	if d, err := f.store.Document(ctx, strings.TrimPrefix(f.name, "datasheets/")); err != nil || len(d.GetPages()) != 3 {
		t.Errorf("the pages of a datasheet pushed without its PDF read as %d (%v), want 3", len(d.GetPages()), err)
	}
}

// The server checks what it can of a push: parts parse as pages, the PDF hashes to its name, the
// catalog names this datasheet and numbers its pages 1 to page_count, and each part is the page the
// catalog says.
func TestThePushChecksThePartsAndTheCatalog(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if err := f.upload(ctx, []string{f.pages[0].Ref.GetHash(), f.pages[1].Ref.GetHash(), f.pages[2].Ref.GetHash()}, true); err != nil {
		t.Fatal(err)
	}
	invalid := func(what string, err error) {
		t.Helper()
		if !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("%s answered %v, want an invalid argument", what, err)
		}
	}
	_, err := f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Parts: [][]byte{[]byte("not a page at all")}})
	invalid("uploading bytes that are not a page", err)
	_, err = f.store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: f.pdf, ContentHash: "sha256:" + strings.Repeat("0", 64)})
	invalid("uploading a PDF under another hash", err)

	edit := func(what string, change func(*dsapi.DocumentCatalog)) {
		t.Helper()
		cat, err := docparts.ParseCatalog(f.cat)
		if err != nil {
			t.Fatal(err)
		}
		change(cat)
		b, err := proto.Marshal(cat)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.store.UpdateDatasheet(ctx, &dsapi.UpdateDatasheetRequest{Datasheet: &dsapi.StoredDatasheet{Name: f.name}, Catalog: b, AllowMissing: true})
		invalid(what, err)
	}
	edit("a catalog of another document", func(c *dsapi.DocumentCatalog) { c.ContentHash = "sha256:" + strings.Repeat("1", 64) })
	edit("a catalog missing a page", func(c *dsapi.DocumentCatalog) { c.Pages = c.Pages[:2] })
	edit("a catalog naming a page twice", func(c *dsapi.DocumentCatalog) { c.Pages[2] = c.Pages[1] })
	edit("a catalog naming page 2's part as page 1", func(c *dsapi.DocumentCatalog) {
		c.Pages[0].Part, c.Pages[1].Part = c.Pages[1].Part, c.Pages[0].Part
	})
	edit("a catalog giving a part the wrong size", func(c *dsapi.DocumentCatalog) { c.Pages[0].Part.Size++ })
	_, err = f.store.UpdateDatasheet(ctx, &dsapi.UpdateDatasheetRequest{Datasheet: &dsapi.StoredDatasheet{Name: "datasheets/TXB0104"}, Catalog: f.cat, AllowMissing: true})
	invalid("a name that is not a PDF's hash", err)
	if _, err := f.store.UpdateDatasheet(ctx, &dsapi.UpdateDatasheetRequest{Datasheet: &dsapi.StoredDatasheet{Name: f.name}, Catalog: f.cat}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("an update of a datasheet the server lacks, without allow_missing, answered %v, want not found", err)
	}
}

// A server that asks who calls refuses a push from no one, as a publish needs a signed-in caller.
func TestAPushNeedsACallerWhenTheServerAsks(t *testing.T) {
	f := newPushFixture(t)
	f.store.RequireCaller()
	anon := context.Background()
	if err := f.upload(anon, []string{f.pages[0].Ref.GetHash()}, false); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("an upload from no one answered %v, want permission denied", err)
	}
	if _, err := f.update(anon, false); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("an update from no one answered %v, want permission denied", err)
	}
	if _, err := f.store.DeleteDatasheet(anon, &dsapi.DeleteDatasheetRequest{Name: f.name}); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("a delete from no one answered %v, want permission denied", err)
	}
	if err := f.upload(signedIn("alice"), []string{f.pages[0].Ref.GetHash()}, false); err != nil {
		t.Errorf("an upload from alice answered %v", err)
	}
}

// A family datasheet is found by any ordering code or designation it names, ignoring case, and a
// delete drops its blob references.
func TestListFindsADatasheetByAnyPartItNames(t *testing.T) {
	ctx := signedIn("alice")
	f := newPushFixture(t)
	if err := f.upload(ctx, []string{f.pages[0].Ref.GetHash(), f.pages[1].Ref.GetHash(), f.pages[2].Ref.GetHash()}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.update(ctx, true); err != nil {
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
	if _, err := f.store.DeleteDatasheet(ctx, &dsapi.DeleteDatasheetRequest{Name: f.name}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.refs.Get(ctx, f.name); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("after the delete the blob references answer %v, want none", err)
	}
	if _, err := f.store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: f.name}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("after the delete the datasheet answers %v, want not found", err)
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

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
