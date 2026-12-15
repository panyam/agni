package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"sync"
	"sync/atomic"

	"google.golang.org/protobuf/types/known/timestamppb"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A Preparer builds a stored design's board answers in the background when the design arrives or
// changes, so the first person to open it finds them kept (agni issue 2045). Preparing a design
// ingests it with its board, packs the board's layers and joins their keys, as GetBoardCatalog does.
// Each answer goes into the design cache's persistent tier. The cache then drops the design, so the
// replica that took the write holds none of it, and the replica a router sends the design to restores
// it on its first open (agni issue 1827).
//
// It prepares one design at a time. A design that changes while it is queued is prepared once, and
// one that changes while it is being prepared is prepared once more afterwards. A failure is logged
// and changes nothing else, since the write that set it off has already answered.
type Preparer struct {
	snaps *SnapshotService
	view  *DesignViewService
	cache *DesignCache
	log   func(format string, args ...any)

	// manifests and artifacts are set by WithManifests. Without them the Preparer packs the board
	// alone, as before parts.
	manifests ManifestStore
	stored    func(ctx context.Context, name string) (*webapi.Design, []*webapi.Artifact, error)

	life   context.Context
	cancel context.CancelFunc
	// slot holds one token while a design is being prepared.
	slot chan struct{}

	mu      sync.Mutex
	jobs    map[string]*prepareJob
	closed  bool
	wg      sync.WaitGroup
	settled atomic.Int64

	// ops keeps each preparation as an operation (WithOperations, agni issue 2318), and last is each
	// design's latest, for a write that waited past its pass.
	ops  OperationStore
	last map[string]string

	// work keeps each design's datasheet work list, workOf computes one from a snapshot, and
	// workDesign answers the design's record (WithDatasheetWork, agni issue 2578).
	work       *DatasheetWorkStore
	workOf     func(ctx context.Context, snapshot string) ([]*checkspb.WorkItem, error)
	workDesign func(ctx context.Context, name string) (*webapi.Design, []*webapi.Artifact, error)
}

// prepareJob is one design waiting for the slot or being prepared.
type prepareJob struct {
	running bool
	again   bool
	// done closes once the design is prepared and nothing more is queued for it.
	done chan struct{}
	// op is the operation of the pass queued or running, and next the one a write queued while it
	// runs, which the following pass takes. Writes that arrive while a pass is queued join its op.
	op, next string
}

// WithOperations has the Preparer keep each preparation as an operation in ops: QUEUED when a write
// arrives, RUNNING while its pass runs, and DONE or FAILED after, with the producers it finished and
// the manifest generation it left (agni issue 2318). It returns p.
func (p *Preparer) WithOperations(ops OperationStore) *Preparer {
	p.ops = ops
	return p
}

// OperationOf answers the operation a write to the design named "designs/{design}" just joined: the
// queued pass's, or the next one's while a pass runs, or once its pass is over, as after
// wait_prepared, the design's latest. It answers "" for a design never prepared, or when the
// Preparer keeps no operations.
func (p *Preparer) OperationOf(name string) string {
	if p == nil {
		return ""
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	j := p.jobs[name]
	if j == nil {
		return p.last[name]
	}
	if j.next != "" {
		return j.next
	}
	return j.op
}

// newOp writes a QUEUED operation for the design and answers its name, or "" with no store or when
// the store refuses it, since an operation is a record of the work and the work goes on without it.
func (p *Preparer) newOp(name string) string {
	if p.ops == nil {
		return ""
	}
	now := time.Now()
	op := &webapi.Operation{Name: newOperationName(now), Design: name, Kind: "prepare", State: webapi.OperationState_OPERATION_STATE_QUEUED, CreateTime: timestamppb.New(now)}
	stamp(op, now)
	if err := p.ops.Put(context.WithoutCancel(p.life), op); err != nil {
		p.log("note: recording %s's preparation: %v", name, err)
		return ""
	}
	if p.last == nil {
		p.last = map[string]string{}
	}
	p.last[name] = op.GetName()
	return op.GetName()
}

// setOp moves the operation named to state, with change applied first, and stamps it.
func (p *Preparer) setOp(op string, state webapi.OperationState, change func(*webapi.Operation)) {
	if p.ops == nil || op == "" {
		return
	}
	ctx := context.WithoutCancel(p.life)
	o, err := p.ops.Get(ctx, op)
	if err != nil {
		p.log("note: updating %s: %v", op, err)
		return
	}
	o.State = state
	if change != nil {
		change(o)
	}
	stamp(o, time.Now())
	if err := p.ops.Put(ctx, o); err != nil {
		p.log("note: updating %s: %v", op, err)
	}
}

// runningOp is the operation of the pass running for the design named, or "".
func (p *Preparer) runningOp(name string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if j := p.jobs[name]; j != nil && j.running {
		return j.op
	}
	return ""
}

// NewPreparer returns a Preparer that ingests through snaps and packs through view, drops what it
// prepared from cache, and reports a failed preparation through log. A nil cache drops nothing. Its
// work stops when life ends or Close is called.
func NewPreparer(life context.Context, snaps *SnapshotService, view *DesignViewService, cache *DesignCache, log func(format string, args ...any)) *Preparer {
	ctx, cancel := context.WithCancel(life)
	if log == nil {
		log = func(string, ...any) {}
	}
	return &Preparer{snaps: snaps, view: view, cache: cache, log: log, life: ctx, cancel: cancel, slot: make(chan struct{}, 1), jobs: map[string]*prepareJob{}}
}

// Arrived queues the design named "designs/{design}" for preparing, and returns at once. It fits
// DesignService.OnChange.
func (p *Preparer) Arrived(name string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	if j, ok := p.jobs[name]; ok {
		if j.running {
			j.again = true
			if j.next == "" {
				j.next = p.newOp(name)
			}
		}
		return
	}
	p.jobs[name] = &prepareJob{done: make(chan struct{}), op: p.newOp(name)}
	p.wg.Add(1)
	go p.run(name)
}

// Settled is how many preparations have finished, failed ones included, for a test or a log line.
func (p *Preparer) Settled() int64 {
	if p == nil {
		return 0
	}
	return p.settled.Load()
}

// Close stops the preparing, drops what is queued, and waits for a preparation under way to stop.
func (p *Preparer) Close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	p.cancel()
	p.wg.Wait()
}

func (p *Preparer) run(name string) {
	defer p.wg.Done()
	for {
		select {
		case p.slot <- struct{}{}:
		case <-p.life.Done():
			p.mu.Lock()
			j := p.jobs[name]
			close(j.done)
			delete(p.jobs, name)
			p.mu.Unlock()
			p.setOp(j.op, webapi.OperationState_OPERATION_STATE_FAILED, func(o *webapi.Operation) { o.Error = "the server stopped before preparing it" })
			p.setOp(j.next, webapi.OperationState_OPERATION_STATE_FAILED, func(o *webapi.Operation) { o.Error = "the server stopped before preparing it" })
			return
		}
		p.mu.Lock()
		j := p.jobs[name]
		j.running, j.again = true, false
		if j.next != "" {
			j.op, j.next = j.next, ""
		}
		op := j.op
		p.mu.Unlock()
		p.setOp(op, webapi.OperationState_OPERATION_STATE_RUNNING, nil)
		err := p.Prepare(p.life, name)
		<-p.slot
		p.settled.Add(1)
		if err != nil && p.life.Err() == nil {
			p.log("note: preparing %s in the background: %v", name, err)
		}
		if err != nil {
			p.setOp(op, webapi.OperationState_OPERATION_STATE_FAILED, func(o *webapi.Operation) { o.Error = err.Error() })
		} else {
			p.setOp(op, webapi.OperationState_OPERATION_STATE_DONE, func(o *webapi.Operation) { o.Generation = p.generationOf(name) })
		}
		p.mu.Lock()
		if j.again && !p.closed {
			j.running = false
			p.mu.Unlock()
			continue
		}
		close(j.done)
		delete(p.jobs, name)
		p.mu.Unlock()
		return
	}
}

// Wait waits until the design named "designs/{design}" is prepared and nothing more is queued for it,
// or until ctx ends, and answers ctx's error then. A design with nothing queued answers at once.
func (p *Preparer) Wait(ctx context.Context, name string) error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	j := p.jobs[name]
	p.mu.Unlock()
	if j == nil {
		return nil
	}
	select {
	case <-j.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WithManifests has the Preparer make each design's parts with every producer and record them in
// manifests (agni issue 2240). stored answers a design's record and artifacts, whose config and file
// hashes decide which producers have new inputs. It returns p.
func (p *Preparer) WithManifests(manifests ManifestStore, stored func(ctx context.Context, name string) (*webapi.Design, []*webapi.Artifact, error)) *Preparer {
	p.manifests, p.stored = manifests, stored
	return p
}

// Backfill queues, with Arrived, each design names lists whose parts this build has not made (agni
// issue 2274), and answers the names it queued. That is a design with no manifest, such as one stored
// before parts existed, or one with an entry that is not done or that another producer version made.
// With WithDatasheetWork it also queues a design with no datasheet work list, such as one prepared
// before the lists existed (agni issue 2578). A design whose manifest is current and that has a work
// list is left alone, so a server whose every design is current reads one manifest and one work list
// per design and prepares nothing. It reads no design file, and it does nothing without WithManifests
// or WithDatasheetWork. A failed entry is queued again, so each start retries it once. A producer the
// manifest has no entry for is not noticed, since only the design's files say whether it has, say, a
// board. A record the store cannot read stops the pass, and answers the names queued so far.
func (p *Preparer) Backfill(ctx context.Context, names func(context.Context) ([]string, error)) ([]string, error) {
	if p == nil || (p.manifests == nil && p.work == nil) {
		return nil, nil
	}
	all, err := names(ctx)
	if err != nil {
		return nil, err
	}
	var queued []string
	for _, name := range all {
		stale := false
		if p.manifests != nil {
			m, _, err := p.manifests.Get(ctx, name)
			if err != nil {
				return queued, err
			}
			stale = !manifestCurrent(m)
		}
		if !stale {
			if stale, err = p.needsWork(ctx, name); err != nil {
				return queued, err
			}
		}
		if !stale {
			continue
		}
		p.Arrived(name)
		queued = append(queued, name)
	}
	return queued, nil
}

// Recheck queues each of names whose parts were made from other inputs than the design reads under
// now, and answers the names it queued. A design reads under its libraries and its project's rule
// sets, so attaching a rule set or changing a library leaves its manifest done but made from inputs a
// serve replica no longer matches (agni issue 2476). The ingest role runs it after such a write. A
// design whose inputs are unchanged is passed over and gets no operation, and one with no manifest
// is left to the write or the backfill that prepares it. It stops at the first error and answers the
// names queued so far.
func (p *Preparer) Recheck(ctx context.Context, names []string) ([]string, error) {
	if p == nil || p.manifests == nil {
		return nil, nil
	}
	var queued []string
	for _, name := range names {
		moved, err := p.inputsMoved(ctx, name)
		if err != nil {
			return queued, err
		}
		if moved {
			p.Arrived(name)
			queued = append(queued, name)
		}
	}
	return queued, nil
}

// inputsMoved reports whether a producer's entry in name's manifest was made from other inputs than
// the design reads under now, or a producer that has something to make has no entry.
func (p *Preparer) inputsMoved(ctx context.Context, name string) (bool, error) {
	m, _, err := p.manifests.Get(ctx, name)
	if err != nil || m == nil {
		return false, err
	}
	ctx = preparing(unguarded(ctx))
	ref, err := p.snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: name}, ReadBoard: true})
	if errors.Is(err, ErrFailedPrecondition) || errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() {
		_, _ = p.snaps.DeleteSnapshot(context.WithoutCancel(ctx), &webapi.DeleteSnapshotRequest{Name: ref.GetName()})
	}()
	_, snap, err := p.view.projects.Snapshot(ctx, ref.GetName())
	if err != nil {
		return false, err
	}
	rec, arts, err := p.stored(ctx, name)
	if err != nil {
		return false, err
	}
	for _, pr := range partProducers {
		for _, v := range pr.prepare(snap) {
			i := slices.IndexFunc(m.GetEntries(), func(e *webapi.PartsEntry) bool { return e.GetProducer() == pr.name() && e.GetVariant() == v })
			if i < 0 || m.GetEntries()[i].GetInputs() != partInputs(p.view, snap, pr, v, rec, arts) {
				return true, nil
			}
		}
	}
	return false, nil
}

// PartsSettled reports whether this build has nothing left to do for m's design: each entry is done
// by this build's producer, or its preparation failed, so waiting longer brings nothing. A serve
// role's /readyz waits for every stored design to settle (agni issue 2373). No manifest is not
// settled.
func PartsSettled(m *webapi.PartsManifest) bool {
	if m == nil {
		return false
	}
	for _, e := range m.GetEntries() {
		i := slices.IndexFunc(partProducers, func(pr partProducer) bool { return pr.name() == e.GetProducer() })
		if i < 0 {
			continue
		}
		done := e.GetState() == webapi.PartsState_PARTS_STATE_DONE && e.GetVersion() == partProducers[i].version()
		failed := e.GetState() == webapi.PartsState_PARTS_STATE_FAILED || e.GetBuilding().GetState() == webapi.PartsState_PARTS_STATE_FAILED
		if !done && !failed {
			return false
		}
	}
	return true
}

// manifestCurrent reports whether m records each of its parts done by this build's producers. An
// entry for a producer this build no longer runs is passed over, since the next prepare drops it.
func manifestCurrent(m *webapi.PartsManifest) bool {
	if m == nil {
		return false
	}
	// A board prepared before its class layer was a producer of its own has no entry for it (agni
	// issue 2501), and the backfill makes it.
	has := func(name string) bool {
		return slices.ContainsFunc(m.GetEntries(), func(e *webapi.PartsEntry) bool { return e.GetProducer() == name })
	}
	if has(boardParts{}.name()) && !has(boardClassParts{}.name()) {
		return false
	}
	for _, e := range m.GetEntries() {
		i := slices.IndexFunc(partProducers, func(pr partProducer) bool { return pr.name() == e.GetProducer() })
		if i < 0 {
			continue
		}
		if e.GetState() != webapi.PartsState_PARTS_STATE_DONE || e.GetVersion() != partProducers[i].version() {
			return false
		}
	}
	return true
}

// Prepare ingests the design named "designs/{design}" with its board, makes its parts (or, with no
// manifests, packs its board), records its datasheet work list with WithDatasheetWork, and drops the
// design's reads from the cache, now, unless a request opened the design here meanwhile. A design
// with no artifact a reader opens yet, or with no board, has nothing to prepare and answers nil. It
// reads as the server itself, past the access guard, since no caller asked.
func (p *Preparer) Prepare(ctx context.Context, name string) error {
	ctx = preparing(unguarded(ctx))
	since := p.cache.Tick()
	snap, err := p.snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: name}, ReadBoard: true})
	if errors.Is(err, ErrFailedPrecondition) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() {
		_, _ = p.snaps.DeleteSnapshot(context.WithoutCancel(ctx), &webapi.DeleteSnapshotRequest{Name: snap.GetName()})
	}()
	var partsErr error
	if p.manifests != nil {
		if err := p.prepareParts(ctx, name, snap.GetName()); errors.Is(err, ErrConflict) {
			// Another server wrote the manifest while this one prepared, so it holds the design's
			// parts, and this one leaves them to it.
			p.log("prepare %s: another server prepared it meanwhile: %v", name, err)
		} else if err != nil {
			partsErr = err
		}
	} else if _, err := p.view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()}); err != nil && !errors.Is(err, ErrNotFound) {
		partsErr = err
	}
	// The work list runs after the parts, so its rules read the board from them (agni issue 2578).
	if ctx.Err() == nil {
		p.recordWork(ctx, name, snap.GetName())
	}
	if partsErr != nil {
		return partsErr
	}
	t := snap.GetTiers()
	p.cache.Drop(map[string]bool{t.GetNetlistUri(): true, t.GetBoardUri(): true, t.GetGeometryUri(): true}, since)
	return nil
}

// partProducers are the producers the Preparer runs, in the order it runs them.
var partProducers = []partProducer{sheetParts{}, boardParts{}, boardClassParts{}}

// prepareParts runs each producer whose inputs changed since the design's manifest last recorded it,
// and records each one's state as it goes, so GetPartsManifest shows a build under way. A producer
// whose inputs and version match a done entry is passed over, so preparing a design twice does the
// work once. A failed producer leaves its last done catalog in place, and the others still run.
func (p *Preparer) prepareParts(ctx context.Context, name, snapName string) error {
	_, snap, err := p.view.projects.Snapshot(ctx, snapName)
	if err != nil {
		return err
	}
	rec, arts, err := p.stored(ctx, name)
	if err != nil {
		return err
	}
	m, version, err := p.manifests.Get(ctx, name)
	if err != nil {
		return err
	}
	if m == nil {
		m = &webapi.PartsManifest{}
	}
	m.Name = manifestName(name)
	// The manifest names the operation this pass runs under, so a page that reloads mid-upload finds
	// the work (agni issue 2318).
	op := p.runningOp(name)
	if op != "" {
		m.Operation = op
	}
	// Each write lands only on the version this Preparer last read or wrote, so another server that
	// wrote the manifest meanwhile, preparing the same design, wins and this one stops (agni issue
	// 2265). Its parts are already in the store under their hashes, so nothing is lost.
	put := func() error {
		m.UpdateTime = timestamppb.Now()
		m.Generation++
		v, err := p.manifests.Put(ctx, name, m, version)
		if err != nil {
			return err
		}
		version = v
		return nil
	}
	var errs []error
	keep := map[[2]string]bool{}
	total, finishedProducers := 0, 0
	for _, pr := range partProducers {
		total += len(pr.prepare(snap))
	}
	p.setOp(op, webapi.OperationState_OPERATION_STATE_RUNNING, func(o *webapi.Operation) { o.Producers = int32(min(total, math.MaxInt32)) }) // #nosec G115 -- clamped
	progress := func() {
		finishedProducers++
		p.setOp(op, webapi.OperationState_OPERATION_STATE_RUNNING, func(o *webapi.Operation) { o.ProducersDone = int32(min(finishedProducers, math.MaxInt32)) }) // #nosec G115 -- clamped
	}
	for _, pr := range partProducers {
		for _, v := range pr.prepare(snap) {
			keep[[2]string{pr.name(), v}] = true
			in := partInputs(p.view, snap, pr, v, rec, arts)
			e := manifestEntry(m, pr.name(), v)
			if e.GetState() == webapi.PartsState_PARTS_STATE_DONE && e.GetInputs() == in && e.GetVersion() == pr.version() && e.GetBuilding() == nil {
				progress()
				continue
			}
			e.Building = &webapi.PartsBuild{Inputs: in, Version: pr.version(), State: webapi.PartsState_PARTS_STATE_BUILDING, Started: timestamppb.Now()}
			if e.GetState() == webapi.PartsState_PARTS_STATE_UNSPECIFIED || e.GetState() == webapi.PartsState_PARTS_STATE_FAILED {
				e.State = webapi.PartsState_PARTS_STATE_BUILDING
			}
			if err := put(); err != nil {
				return err
			}
			start := time.Now()
			ref, items, err := p.view.preparedCatalog(ctx, snap, pr, v)
			if err != nil {
				e.Building.State, e.Building.Error = webapi.PartsState_PARTS_STATE_FAILED, err.Error()
				if e.GetCatalog() == nil {
					e.State = webapi.PartsState_PARTS_STATE_FAILED
				}
				errs = append(errs, fmt.Errorf("%s parts: %w", pr.name(), err))
				if err := put(); err != nil {
					return err
				}
				progress()
				continue
			}
			e.Inputs, e.Version, e.State, e.Catalog, e.Parts = in, pr.version(), webapi.PartsState_PARTS_STATE_DONE, ref, int64(len(items))
			e.Built, e.TookMs, e.Building = timestamppb.Now(), time.Since(start).Milliseconds(), nil
			nameParts(m, pr.name(), v, items, e.Built)
			if err := put(); err != nil {
				return err
			}
			progress()
		}
	}
	// A kind the design no longer has, such as a board it dropped, leaves the manifest, so the sweep
	// may remove its parts.
	m.Entries = slices.DeleteFunc(m.Entries, func(e *webapi.PartsEntry) bool { return !keep[[2]string{e.GetProducer(), e.GetVariant()}] })
	dropPartNames(m, keep)
	return errors.Join(append(errs, put())...)
}

// generationOf is the design's manifest's generation now, or 0 when the Preparer keeps no manifests.
func (p *Preparer) generationOf(name string) int64 {
	if p.manifests == nil {
		return 0
	}
	m, _, err := p.manifests.Get(context.WithoutCancel(p.life), name)
	if err != nil || m == nil {
		return 0
	}
	return m.GetGeneration()
}
