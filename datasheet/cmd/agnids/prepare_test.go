package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	"github.com/panyam/agni/datasheet/dsservice"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/datasheet/prepare"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/storeurl"
)

// pagesOf is an Extractor answering pages of a fixed doc-IR, as pdf2doc reads them.
type pagesOf struct{ doc *docpb.Document }

func (p pagesOf) Extract(_ context.Context, _ string, first, last int) (*docpb.Document, error) {
	out := &docpb.Document{ContentHash: p.doc.GetContentHash(), SourceFormat: "pdf", Title: p.doc.GetTitle(), Producer: p.doc.GetProducer(), PageCount: p.doc.GetPageCount()}
	out.Pages = p.doc.GetPages()[first-1 : last]
	return out, nil
}

// A PDF attached in the browser asks to be prepared. The workbench queues the operation where agni
// keeps its own and answers it over OperationService under /datasheets/api, and a preparer holding
// the store's lease reads the pages and finishes it (agni issue 2577).
func TestAnAttachedPDFIsQueuedAndAPreparerReadsIt(t *testing.T) {
	ctx := context.Background()
	storeDir, uploads, answers := t.TempDir(), t.TempDir(), t.TempDir()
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
	ops, err := openOperations(st, true)
	if err != nil {
		t.Fatal(err)
	}
	pdf := docpartstest.PDF("TXB0104", serverPages)
	d := docpartstest.Doc(pdf, "TXB0104", serverPages)
	prep := &prepare.Preparer{Store: ds, Ops: ops, Extract: pagesOf{d}}
	ds.WithPrepareQueue(func(ctx context.Context, name string) (string, error) {
		op, err := prep.Queue(ctx, name)
		return op.GetName(), err
	})
	mux := newWorkbenchMuxFor(nil, workbenchAccess{}, "", nil, "", nil, nil, nil, nil, ds, docCaches{})
	handleOperations(mux, ops)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	store := dsapiconnect.NewDatasheetStoreServiceClient(http.DefaultClient, srv.URL+APIPrefix)
	rec, err := store.CreateDatasheet(ctx, &dsapi.CreateDatasheetRequest{Datasheet: &dsapi.Datasheet{ContentHash: d.GetContentHash(), PageCount: serverPages}})
	if err != nil {
		t.Fatal(err)
	}
	up, err := store.UploadDatasheetBlobs(ctx, &dsapi.UploadDatasheetBlobsRequest{Pdf: pdf, ContentHash: d.GetContentHash(), Prepare: true})
	if err != nil || !strings.HasPrefix(up.GetOperation(), "operations/") {
		t.Fatalf("Attach PDF = %v, %v; want an operation named", up, err)
	}
	opsClient := webapiconnect.NewOperationServiceClient(http.DefaultClient, srv.URL+APIPrefix)
	list, err := opsClient.ListOperations(ctx, &webapi.ListOperationsRequest{Filter: `datasheet = "` + rec.GetName() + `"`})
	if err != nil || len(list.GetOperations()) != 1 || list.GetOperations()[0].GetState() != webapi.OperationState_OPERATION_STATE_QUEUED {
		t.Fatalf("the datasheet's operations = %v, %v; want one QUEUED", list, err)
	}

	// Another preparer holds the lease, so this one's sweep waits its turn.
	lease, err := openLease(st)
	if err != nil {
		t.Fatal(err)
	}
	leases, err := storeRecords(st, leasesDir)
	if err != nil {
		t.Fatal(err)
	}
	other := records.NewLease(leases, prepareLeaseKey, "another-pod", time.Hour)
	if held, err := other.Hold(ctx); err != nil || !held {
		t.Fatalf("the other preparer's lease = %v, %v", held, err)
	}
	var notes bytes.Buffer
	sweepOnce(ctx, prep, lease, &notes)
	if got, _ := store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: rec.GetName()}); got.GetPagesPresent() != 0 {
		t.Fatalf("a preparer without the lease read %d pages", got.GetPagesPresent())
	}
	if err := other.Release(ctx); err != nil {
		t.Fatal(err)
	}
	sweepOnce(ctx, prep, lease, &notes)
	if got, _ := store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: rec.GetName()}); got.GetPagesPresent() != serverPages {
		t.Errorf("after the sweep %s has %d of %d pages; notes %q", rec.GetName(), got.GetPagesPresent(), serverPages, notes.String())
	}
	op, err := opsClient.GetOperation(ctx, &webapi.GetOperationRequest{Name: up.GetOperation()})
	if err != nil || op.GetState() != webapi.OperationState_OPERATION_STATE_DONE || op.GetPagesDone() != serverPages {
		t.Errorf("the operation = %v, %v; want DONE with %d pages", op, err, serverPages)
	}
	if !strings.Contains(notes.String(), "read the pages of "+rec.GetName()) {
		t.Errorf("notes = %q; want the datasheet named", notes.String())
	}
	// The lease is free again for the next preparer.
	if held, err := other.Hold(ctx); err != nil || !held {
		t.Errorf("after the sweep the lease = %v, %v; want it released", held, err)
	}
}

// A preparing role refuses to start without what it reads with.
func TestCheckRole(t *testing.T) {
	ds := dsservice.NewDatasheetStore(nil, nil, nil, nil)
	for _, c := range []struct {
		role, pdf2doc string
		store         bool
		want          string
	}{
		{roleServe, "", false, ""},
		{rolePrepare, "pdf2doc", true, ""},
		{roleBoth, "pdf2doc", true, ""},
		{"ingest", "pdf2doc", true, "not \"ingest\""},
		{rolePrepare, "", true, "needs --pdf2doc"},
		{roleBoth, "pdf2doc", false, "needs --store, --uploads and --answers-store"},
	} {
		store := ds
		if !c.store {
			store = nil
		}
		err := checkRole(c.role, c.pdf2doc, store)
		if (c.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("checkRole(%q, %q, store %v) = %v; want %q", c.role, c.pdf2doc, c.store, err, c.want)
		}
	}
}

// A serve role given a file store it cannot write, as the image's /var/lib/agni with nothing mounted,
// starts with no operations to read rather than failing to make their folder. A preparing role, which
// writes them, still needs the folder (agni issue 2701).
func TestAServeRoleReadsOperationsFromAStoreItCannotWrite(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })
	recs, err := records.NewDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st := &storeurl.Store{Dir: filepath.Join(root, "meta"), Records: recs}
	ops, err := openOperations(st, false)
	if err != nil || ops == nil {
		t.Fatalf("a serve role's operations = %v, %v; want an empty store", ops, err)
	}
	if _, err := openOperations(st, true); err == nil && runtime.GOOS != "windows" {
		t.Error("a preparing role opened operations it cannot write, want an error")
	}
}
