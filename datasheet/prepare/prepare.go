// Package prepare reads a datasheet's PDF into page parts on the server, for a PDF that was uploaded
// alone, such as one a person attached in the browser (agni issue 2577). It runs the Uploader that
// `agnids push` runs on a laptop, with sinks over the server's own store, so a page prepared here is
// the part a push would have made.
//
// Each datasheet's reading is an operation of kind "prepare-datasheet", kept where agni keeps its
// operations, so `agni operations list` and the datasheet's page both follow its pages. A
// datasheet's page queues one when its PDF arrives. A Preparer takes every datasheet with a stored
// PDF and missing pages, whether its operation is queued, was left running by a preparer that
// stopped, or was never made. So one that a stopped preparer left half read is read again, from the
// pages it still lacks.
//
// pdf2doc is heavy, and a large PDF can take a process down, so it runs in `agnids serve --role
// prepare` and not in the workbench that serves pages.
package prepare

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/datasheet/upload"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// DefaultGrace is a Preparer's Grace unless it says otherwise.
const DefaultGrace = 10 * time.Minute

// Kind is the kind of a datasheet's preparing operation.
const Kind = "prepare-datasheet"

// Caller is who a prepared page's record names as its writer.
const Caller = "agnids-prepare"

// Store is what a Preparer reads datasheets from and writes their pages to: a DatasheetStore's
// service methods, which the Uploader's sinks call in this process, and its stored PDFs.
type Store interface {
	dsapiconnect.DatasheetStoreServiceClient
	// PDF opens the stored PDF of the datasheet whose id is the PDF's hex SHA-256.
	PDF(ctx context.Context, id string) (io.ReadCloser, error)
}

// Preparer reads the pages datasheets lack from their stored PDFs.
type Preparer struct {
	Store   Store
	Ops     service.OperationStore
	Extract upload.Extractor
	// RunPages is how many pages to read at a time, upload.DefaultRunPages when 0.
	RunPages int
	// Now is the clock operations are stamped with, time.Now when nil.
	Now func() time.Time
	// Grace is how long a Sweep leaves a datasheet with no queued or running operation alone after
	// its record last changed, DefaultGrace when 0. `agnids datasheets create` stores a PDF, and
	// `agnids push` reads its pages on the laptop next, so a datasheet that changed within Grace is
	// likely being pushed, and a sweep reading it too would only race the push.
	Grace time.Duration
	// Renew, when set, is called after each datasheet a Sweep prepares, so a lease the sweep runs
	// under covers one datasheet's reading rather than the whole pass. An error stops the sweep.
	Renew func(context.Context) error
}

func (p *Preparer) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Queue records a queued operation for the datasheet name, "datasheets/{sha256}", unless one is
// already queued or running, and answers the operation either way. A host calls it when a PDF
// arrives, so the datasheet's page shows the reading waiting for a preparer.
func (p *Preparer) Queue(ctx context.Context, name string) (*webapi.Operation, error) {
	if op, err := p.open(ctx, name); err != nil || op != nil {
		return op, err
	}
	now := timestamppb.New(p.now())
	op := &webapi.Operation{Name: service.NewOperationName(p.now()), Kind: Kind, Datasheet: name, State: webapi.OperationState_OPERATION_STATE_QUEUED,
		CreateTime: now, UpdateTime: now}
	return op, p.Ops.Put(ctx, op)
}

// open answers the datasheet's newest queued or running operation, or nil.
func (p *Preparer) open(ctx context.Context, name string) (*webapi.Operation, error) {
	ops, err := p.Ops.List(ctx)
	if err != nil {
		return nil, err
	}
	var out *webapi.Operation
	for _, op := range ops {
		if op.GetKind() != Kind || op.GetDatasheet() != name {
			continue
		}
		if s := op.GetState(); s != webapi.OperationState_OPERATION_STATE_QUEUED && s != webapi.OperationState_OPERATION_STATE_RUNNING {
			continue
		}
		if out == nil || op.GetName() > out.GetName() {
			out = op
		}
	}
	return out, nil
}

// Pending answers the datasheets a Sweep reads, in name order: each one that keeps its PDF and lacks
// some of its pages.
func (p *Preparer) Pending(ctx context.Context) ([]*dsapi.Datasheet, error) {
	var out []*dsapi.Datasheet
	token := ""
	for {
		resp, err := p.Store.ListDatasheets(ctx, &dsapi.ListDatasheetsRequest{PageToken: token})
		if err != nil {
			return nil, err
		}
		for _, d := range resp.GetDatasheets() {
			if d.GetPdfStored() && d.GetPagesPresent() < d.GetPageCount() {
				out = append(out, d)
			}
		}
		if token = resp.GetNextPageToken(); token == "" {
			break
		}
	}
	slices.SortFunc(out, func(a, b *dsapi.Datasheet) int { return strings.Compare(a.GetName(), b.GetName()) })
	return out, nil
}

// Sweep prepares every pending datasheet once and answers the names of those it read. One that fails
// is left FAILED with its reason, and the sweep goes on to the next. A datasheet whose last operation
// failed is not taken again until something queues it, such as its PDF uploaded again, so a PDF
// pdf2doc can't read is not read on every sweep. A datasheet with no queued or running operation
// waits out Grace after its record last changed.
func (p *Preparer) Sweep(ctx context.Context) ([]string, error) {
	pending, err := p.Pending(ctx)
	if err != nil {
		return nil, err
	}
	var done []string
	for _, d := range pending {
		if ctx.Err() != nil {
			return done, ctx.Err()
		}
		newest, err := p.newest(ctx, d.GetName())
		if err != nil {
			return done, err
		}
		switch newest.GetState() {
		case webapi.OperationState_OPERATION_STATE_FAILED:
			continue
		case webapi.OperationState_OPERATION_STATE_QUEUED, webapi.OperationState_OPERATION_STATE_RUNNING:
		default:
			if p.now().Sub(d.GetUpdateTime().AsTime()) < p.grace() {
				continue
			}
		}
		if op, _ := p.Prepare(ctx, d.GetName()); op.GetState() == webapi.OperationState_OPERATION_STATE_DONE {
			done = append(done, d.GetName())
		}
		if p.Renew != nil {
			if err := p.Renew(ctx); err != nil {
				return done, err
			}
		}
	}
	return done, nil
}

func (p *Preparer) grace() time.Duration {
	if p.Grace > 0 {
		return p.Grace
	}
	return DefaultGrace
}

// newest answers the datasheet's newest prepare-datasheet operation, or nil.
func (p *Preparer) newest(ctx context.Context, name string) (*webapi.Operation, error) {
	ops, err := p.Ops.List(ctx)
	if err != nil {
		return nil, err
	}
	var newest *webapi.Operation
	for _, op := range ops {
		if op.GetKind() == Kind && op.GetDatasheet() == name && (newest == nil || op.GetName() > newest.GetName()) {
			newest = op
		}
	}
	return newest, nil
}

// Prepare reads the pages the datasheet name lacks from its stored PDF, as its queued or orphaned
// operation, or a new one when it has none. It answers the operation as it ended, DONE or FAILED, and
// the error that failed it. The operation's pages count the pages it set out to read, and pages_done
// rises after each run of them.
func (p *Preparer) Prepare(ctx context.Context, name string) (*webapi.Operation, error) {
	op, err := p.Queue(ctx, name)
	if err != nil {
		return nil, err
	}
	err = p.run(service.WithCaller(ctx, service.Caller{Subject: Caller}), name, op)
	if err != nil {
		op.State, op.Error = webapi.OperationState_OPERATION_STATE_FAILED, err.Error()
	} else {
		op.State = webapi.OperationState_OPERATION_STATE_DONE
	}
	now := timestamppb.New(p.now())
	op.UpdateTime, op.DoneTime = now, now
	if perr := p.Ops.Put(context.WithoutCancel(ctx), op); perr != nil && err == nil {
		err = perr
	}
	return op, err
}

// run reads each run of pages the datasheet lacks, updating op as it goes.
func (p *Preparer) run(ctx context.Context, name string, op *webapi.Operation) error {
	id := strings.TrimPrefix(name, "datasheets/")
	gaps, missing, err := p.gaps(ctx, name)
	if err != nil {
		return err
	}
	op.State, op.Pages, op.PagesDone, op.Error = webapi.OperationState_OPERATION_STATE_RUNNING, int32(missing), 0, "" // #nosec G115 -- at most a datasheet's page_count, an int32
	op.UpdateTime = timestamppb.New(p.now())
	if err := p.Ops.Put(ctx, op); err != nil {
		return err
	}
	if missing == 0 {
		return nil
	}
	pdf, err := p.stage(ctx, id)
	if err != nil {
		return err
	}
	defer os.Remove(pdf)
	done := 0
	for _, g := range gaps {
		u := &upload.Uploader{Extract: p.Extract, Parts: upload.Remote{Client: p.Store}, Records: upload.Remote{Client: p.Store}, RunPages: p.RunPages,
			Progress: func(st upload.Progress) {
				op.PagesDone = int32(done + st.PagesRead) // #nosec G115 -- at most a datasheet's page_count
				op.UpdateTime = timestamppb.New(p.now())
				_ = p.Ops.Put(ctx, op)
			}}
		if _, err := u.Push(ctx, upload.PushRequest{Name: name, PDF: pdf, First: g[0], Last: g[1]}); err != nil {
			return err
		}
		done += g[1] - g[0] + 1
	}
	return nil
}

// gaps answers the runs of pages, first and last, the datasheet lacks, and how many pages they hold.
func (p *Preparer) gaps(ctx context.Context, name string) ([][2]int, int, error) {
	rec, err := p.Store.GetDatasheet(ctx, &dsapi.GetDatasheetRequest{Name: name})
	if err != nil {
		return nil, 0, err
	}
	resp, err := p.Store.ListDatasheetPages(ctx, &dsapi.ListDatasheetPagesRequest{Parent: name})
	if err != nil {
		return nil, 0, err
	}
	have := map[int]bool{}
	for _, pg := range resp.GetPages() {
		have[int(pg.GetNumber())] = true
	}
	var out [][2]int
	n := 0
	for pg := 1; pg <= int(rec.GetPageCount()); pg++ {
		if have[pg] {
			continue
		}
		n++
		if k := len(out); k > 0 && out[k-1][1] == pg-1 {
			out[k-1][1] = pg
			continue
		}
		out = append(out, [2]int{pg, pg})
	}
	return out, n, nil
}

// stage copies the datasheet's stored PDF to a temp file, since pdf2doc reads a path, and answers its
// path. The caller removes it.
func (p *Preparer) stage(ctx context.Context, id string) (string, error) {
	rc, err := p.Store.PDF(ctx, id)
	if err != nil {
		return "", err
	}
	defer rc.Close()
	f, err := os.CreateTemp("", "agnids-prepare-*.pdf")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, rc); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("copying the stored PDF: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
