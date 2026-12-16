package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/panyam/agni/datasheet/dsservice"
	"github.com/panyam/agni/datasheet/prepare"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// The roles agnids serve runs, as agni serve's --role splits ingest from serve (agni issue 2577).
// serve answers the workbench and its API and reads no PDF into pages. prepare reads the pages of
// each PDF uploaded alone, and answers only /healthz. both does the two in one process, for one
// machine.
const (
	roleServe   = "serve"
	rolePrepare = "prepare"
	roleBoth    = "both"
)

// The records agnids shares with agni serve under --store, so `agni operations list` shows a
// datasheet's preparing beside a design's, and the lease is held across every agnids that prepares.
const (
	operationsDir = "operations"
	leasesDir     = "leases"
	// prepareLeaseKey names the lease that lets one preparer sweep at a time. The holder renews it
	// after each datasheet, so prepareLeaseTTL bounds one datasheet's reading.
	prepareLeaseKey = "datasheet-prepare"
	prepareLeaseTTL = 30 * time.Minute
)

// checkRole refuses a role agnids doesn't run, and a preparing role missing what it needs.
func checkRole(role, pdf2doc string, datasheets *dsservice.DatasheetStore) error {
	switch role {
	case roleServe:
		return nil
	case rolePrepare, roleBoth:
	default:
		return fmt.Errorf("--role is %s, %s or %s, not %q", roleServe, rolePrepare, roleBoth, role)
	}
	if pdf2doc == "" {
		return fmt.Errorf("--role %s reads PDFs into pages with pdf2doc, so it needs --pdf2doc", role)
	}
	if datasheets == nil {
		return fmt.Errorf("--role %s reads the PDFs pushed datasheets keep, so it needs --store, --uploads and --answers-store", role)
	}
	return nil
}

// storeRecords is the records of one kind under --store, in the same place agni serve keeps them: a
// folder under a file:// store, and rows under the name otherwise.
func storeRecords(st *storeurl.Store, name string) (records.Store, error) {
	if st.Dir == "" {
		return st.Sub(name), nil
	}
	d, err := records.NewDir(filepath.Join(st.Dir, name))
	if err != nil {
		return nil, fmt.Errorf("--store: %w", err)
	}
	return d, nil
}

// openOperations is where agnids keeps operations: agni serve's, under --store, or in memory with no
// store. writes says whether this process records operations, as a preparing role does. A serve role
// only reads them, and a file:// store whose operations folder does not exist holds none to read. It
// is not made, so a serve pod given a store it cannot write, such as the image's /var/lib/agni with
// nothing mounted, still starts (agni issue 2701).
func openOperations(st *storeurl.Store, writes bool) (service.OperationStore, error) {
	if st == nil || st.Records == nil {
		return service.NewMemoryOperations(), nil
	}
	if !writes && st.Dir != "" {
		if _, err := os.Stat(filepath.Join(st.Dir, operationsDir)); errors.Is(err, fs.ErrNotExist) {
			return service.NewMemoryOperations(), nil
		}
	}
	recs, err := storeRecords(st, operationsDir)
	if err != nil {
		return nil, err
	}
	return service.OperationsIn(storeurl.ServiceRecords{Store: recs}), nil
}

// openLease is the lease preparers share under --store, or nil with no store, where this process
// is the only preparer.
func openLease(st *storeurl.Store) (*records.Lease, error) {
	if st == nil || st.Records == nil {
		return nil, nil
	}
	recs, err := storeRecords(st, leasesDir)
	if err != nil {
		return nil, err
	}
	return records.NewLease(recs, prepareLeaseKey, records.Holder(), prepareLeaseTTL), nil
}

// handleOperations answers OperationService at the API's root and under APIPrefix, where the
// workbench's page follows a datasheet's preparing.
func handleOperations(mux *http.ServeMux, ops service.OperationStore) {
	path, h := webapiconnect.NewOperationServiceHandler(service.NewOperationService(ops), server.CodedErrors())
	mux.Handle(path, h)
	mux.Handle(APIPrefix+path, http.StripPrefix(APIPrefix, h))
}

// runPreparer sweeps every interval until ctx ends, holding lease for each sweep when there is one,
// and writes one line per datasheet it read and per error. A sweep runs at once on start.
func runPreparer(ctx context.Context, p *prepare.Preparer, lease *records.Lease, every time.Duration, notes io.Writer) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		sweepOnce(ctx, p, lease, notes)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// sweepOnce runs one sweep under lease, and skips it when another preparer holds the lease.
func sweepOnce(ctx context.Context, p *prepare.Preparer, lease *records.Lease, notes io.Writer) {
	if lease != nil {
		held, err := lease.Hold(ctx)
		if err != nil {
			fmt.Fprintf(notes, "note: preparing datasheets: %v\n", err)
			return
		}
		if !held {
			return
		}
		defer func() { _ = lease.Release(context.WithoutCancel(ctx)) }()
		p.Renew = func(ctx context.Context) error { _, err := lease.Hold(ctx); return err }
	}
	done, err := p.Sweep(ctx)
	for _, name := range done {
		fmt.Fprintf(notes, "read the pages of %s\n", name)
	}
	if err != nil && ctx.Err() == nil {
		fmt.Fprintf(notes, "note: preparing datasheets: %v\n", err)
	}
}
