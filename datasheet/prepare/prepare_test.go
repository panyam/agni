package prepare

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	"github.com/panyam/agni/datasheet/dsservice"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

const pages = 7

// fixture is a datasheet store with one datasheet of seven pages, made with no pages and its PDF
// stored, as the browser's Attach PDF leaves one.
type fixture struct {
	store *dsservice.DatasheetStore
	ops   *service.MemoryOperations
	ext   *fakeExtractor
	pdf   []byte
	name  string
	p     *Preparer
}

// fakeExtractor answers pages of docpartstest's doc-IR, as pdf2doc would read them from the PDF at
// path, and records each range it was asked for. failFrom fails any run reaching that page.
type fakeExtractor struct {
	mu       sync.Mutex
	doc      *docpb.Document
	runs     []string
	failFrom int
	read     func(path string)
}

func (f *fakeExtractor) Extract(_ context.Context, path string, first, last int) (*docpb.Document, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs = append(f.runs, fmt.Sprintf("%d-%d", first, last))
	if f.read != nil {
		f.read(path)
	}
	if f.failFrom > 0 && last >= f.failFrom {
		return nil, errors.New("pdf2doc: this page is a scanned image")
	}
	out := &docpb.Document{ContentHash: f.doc.GetContentHash(), SourceFormat: "pdf", Title: f.doc.GetTitle(), Producer: f.doc.GetProducer(), PageCount: f.doc.GetPageCount()}
	out.Pages = f.doc.GetPages()[first-1 : last]
	return out, nil
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	recs, err := records.NewDir(filepath.Join(t.TempDir(), "store"))
	if err != nil {
		t.Fatal(err)
	}
	refs := service.BlobRefsIn(storeurl.ServiceRecords{Store: records.Sub(recs, service.BlobRefsKind)})
	store := dsservice.NewDatasheetStore(blobs.NewMemory(), blobs.NewMemory(), storeurl.ServiceRecords{Store: records.Sub(recs, dsservice.DatasheetsKind)}, refs).RequireCaller()
	pdf := docpartstest.PDF("TXB0104", pages)
	f := &fixture{store: store, ops: service.NewMemoryOperations(), pdf: pdf, ext: &fakeExtractor{doc: docpartstest.Doc(pdf, "TXB0104", pages)}}
	ctx := service.WithCaller(context.Background(), service.Caller{Subject: "alice"})
	hash := string(blobs.HashOf(pdf))
	rec, err := store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: hash, PageCount: pages, Title: "TXB0104"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: pdf, ContentHash: hash}); err != nil {
		t.Fatal(err)
	}
	f.name = rec.GetName()
	clock := time.Unix(1000, 0)
	f.p = &Preparer{Store: store, Ops: f.ops, Extract: f.ext, RunPages: 3, Now: func() time.Time { clock = clock.Add(time.Second); return clock }}
	return f
}

func (f *fixture) datasheet(t *testing.T) *dsapi.Datasheet {
	t.Helper()
	d, err := f.store.GetDatasheet(context.Background(), &dsapi.GetDatasheetRequest{Name: f.name})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func (f *fixture) operations(t *testing.T) []*webapi.Operation {
	t.Helper()
	ops, err := f.ops.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return ops
}

// A PDF attached alone is read into pages by a sweep, as one operation whose pages count up to the
// pages the datasheet lacked, from a copy of the PDF the preparer removes afterwards.
func TestASweepReadsAnAttachedPDFIntoPages(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	queued, err := f.p.Queue(ctx, f.name)
	if err != nil || queued.GetState() != webapi.OperationState_OPERATION_STATE_QUEUED || queued.GetKind() != Kind || queued.GetDatasheet() != f.name {
		t.Fatalf("Queue = %v, %v; want a queued %s operation for %s", queued, err, Kind, f.name)
	}
	var staged string
	f.ext.read = func(path string) {
		staged = path
		if b, err := os.ReadFile(path); err != nil || string(b) != string(f.pdf) {
			t.Errorf("pdf2doc read %s (%v), not the stored PDF", path, err)
		}
	}
	done, err := f.p.Sweep(ctx)
	if err != nil || len(done) != 1 || done[0] != f.name {
		t.Fatalf("Sweep = %v, %v; want %s read", done, err, f.name)
	}
	if d := f.datasheet(t); d.GetPagesPresent() != pages {
		t.Errorf("after the sweep %s has %d of %d pages", f.name, d.GetPagesPresent(), pages)
	}
	if got := strings.Join(f.ext.runs, " "); got != "1-3 4-6 7-7" {
		t.Errorf("pdf2doc runs = %s; want 1-3 4-6 7-7", got)
	}
	if _, err := os.Stat(staged); !os.IsNotExist(err) {
		t.Errorf("the staged PDF %s is still there: %v", staged, err)
	}
	ops := f.operations(t)
	if len(ops) != 1 {
		t.Fatalf("%d operations; want the queued one, carried to its end", len(ops))
	}
	op := ops[0]
	if op.GetName() != queued.GetName() || op.GetState() != webapi.OperationState_OPERATION_STATE_DONE || op.GetPages() != pages || op.GetPagesDone() != pages || op.GetDoneTime() == nil {
		t.Errorf("operation = %v; want %s DONE with %d of %d pages and a done time", op, queued.GetName(), pages, pages)
	}
	// A second sweep finds nothing to read.
	if again, err := f.p.Sweep(ctx); err != nil || len(again) != 0 {
		t.Errorf("a second sweep = %v, %v; want nothing read", again, err)
	}
}

// A preparer that stopped part way leaves its operation RUNNING and some pages read. The next sweep
// takes that operation over and reads only the pages still missing.
func TestASweepFinishesWhatAStoppedPreparerLeft(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.ext.failFrom = 4
	op, err := f.p.Prepare(ctx, f.name)
	if err == nil || op.GetState() != webapi.OperationState_OPERATION_STATE_FAILED || !strings.Contains(op.GetError(), "scanned image") {
		t.Fatalf("a failing pdf2doc left %v, %v; want FAILED naming pdf2doc's reason", op, err)
	}
	if d := f.datasheet(t); d.GetPagesPresent() != 3 {
		t.Fatalf("the first run's pages were lost: %d present", d.GetPagesPresent())
	}
	// A failed datasheet is not read on every sweep.
	f.ext.runs = nil
	if done, err := f.p.Sweep(ctx); err != nil || len(done) != 0 || len(f.ext.runs) != 0 {
		t.Errorf("a sweep after a failure = %v, %v, runs %v; want the datasheet left alone", done, err, f.ext.runs)
	}
	// A preparer that died mid-run left this operation RUNNING.
	orphan := &webapi.Operation{Name: service.NewOperationName(time.Unix(5000, 0)), Kind: Kind, Datasheet: f.name, State: webapi.OperationState_OPERATION_STATE_RUNNING, Pages: 4, PagesDone: 1}
	if err := f.ops.Put(ctx, orphan); err != nil {
		t.Fatal(err)
	}
	f.ext.failFrom = 0
	done, err := f.p.Sweep(ctx)
	if err != nil || len(done) != 1 {
		t.Fatalf("Sweep = %v, %v; want the orphaned datasheet read", done, err)
	}
	if got := strings.Join(f.ext.runs, " "); got != "4-6 7-7" {
		t.Errorf("pdf2doc runs = %s; want only the missing pages, 4-6 7-7", got)
	}
	got, err := f.ops.Get(ctx, orphan.GetName())
	if err != nil || got.GetState() != webapi.OperationState_OPERATION_STATE_DONE || got.GetPages() != 4 || got.GetPagesDone() != 4 {
		t.Errorf("the orphaned operation = %v, %v; want it DONE with 4 of 4 pages", got, err)
	}
	if d := f.datasheet(t); d.GetPagesPresent() != pages {
		t.Errorf("%d of %d pages after the sweep", d.GetPagesPresent(), pages)
	}
}

// Queuing twice answers the one operation, so a PDF attached twice is read once.
func TestQueueKeepsOneOperationPerDatasheet(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, err := f.p.Queue(ctx, f.name)
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.p.Queue(ctx, f.name)
	if err != nil || b.GetName() != a.GetName() || len(f.operations(t)) != 1 {
		t.Errorf("a second Queue = %v, %v with %d operations; want %s again", b, err, len(f.operations(t)), a.GetName())
	}
}

// A datasheet whose PDF isn't stored, or that has every page, isn't pending.
func TestPendingIsAStoredPDFMissingPages(t *testing.T) {
	f := newFixture(t)
	ctx := service.WithCaller(context.Background(), service.Caller{Subject: "alice"})
	other := docpartstest.PDF("NOPDF", 2)
	if _, err := f.store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: string(blobs.HashOf(other)), PageCount: 2}}); err != nil {
		t.Fatal(err)
	}
	got, err := f.p.Pending(context.Background())
	if err != nil || len(got) != 1 || got[0].GetName() != f.name {
		t.Fatalf("Pending = %v, %v; want only %s", got, err, f.name)
	}
	if _, err := f.p.Prepare(context.Background(), f.name); err != nil {
		t.Fatal(err)
	}
	if got, err := f.p.Pending(context.Background()); err != nil || len(got) != 0 {
		t.Errorf("Pending after preparing = %v, %v; want none", got, err)
	}
}

// A datasheet nobody queued, whose PDF was stored with `agnids datasheets create`, is likely being
// pushed from a laptop, so a sweep leaves it for Grace. Past Grace with pages still missing, the
// push was abandoned, and the sweep reads them.
func TestASweepWaitsOutGraceForADatasheetNobodyQueued(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	changed := f.datasheet(t).GetUpdateTime().AsTime()
	now := changed.Add(time.Minute)
	f.p.Now = func() time.Time { return now }
	if done, err := f.p.Sweep(ctx); err != nil || len(done) != 0 || len(f.ext.runs) != 0 {
		t.Fatalf("a sweep a minute after the PDF was stored = %v, %v, runs %v; want it left alone", done, err, f.ext.runs)
	}
	now = changed.Add(DefaultGrace + time.Second)
	if done, err := f.p.Sweep(ctx); err != nil || len(done) != 1 {
		t.Errorf("a sweep past Grace = %v, %v; want %s read", done, err, f.name)
	}
}
