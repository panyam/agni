package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"sync"
	"sync/atomic"

	"google.golang.org/protobuf/types/known/timestamppb"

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
}

// prepareJob is one design waiting for the slot or being prepared.
type prepareJob struct {
	running bool
	again   bool
	// done closes once the design is prepared and nothing more is queued for it.
	done chan struct{}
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
		}
		return
	}
	p.jobs[name] = &prepareJob{done: make(chan struct{})}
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
			close(p.jobs[name].done)
			delete(p.jobs, name)
			p.mu.Unlock()
			return
		}
		p.mu.Lock()
		j := p.jobs[name]
		j.running, j.again = true, false
		p.mu.Unlock()
		err := p.Prepare(p.life, name)
		<-p.slot
		p.settled.Add(1)
		if err != nil && p.life.Err() == nil {
			p.log("note: preparing %s in the background: %v", name, err)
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
// A design whose manifest is current is left alone, so a server whose every manifest is current reads
// one manifest per design and prepares nothing. It reads no design file, and it does nothing without
// WithManifests. A failed entry is queued again, so each start retries it once. A producer the
// manifest has no entry for is not noticed, since only the design's files say whether it has, say, a
// board. A manifest the store cannot read stops the pass, and answers the names queued so far.
func (p *Preparer) Backfill(ctx context.Context, names func(context.Context) ([]string, error)) ([]string, error) {
	if p == nil || p.manifests == nil {
		return nil, nil
	}
	all, err := names(ctx)
	if err != nil {
		return nil, err
	}
	var queued []string
	for _, name := range all {
		m, _, err := p.manifests.Get(ctx, name)
		if err != nil {
			return queued, err
		}
		if manifestCurrent(m) {
			continue
		}
		p.Arrived(name)
		queued = append(queued, name)
	}
	return queued, nil
}

// manifestCurrent reports whether m records each of its parts done by this build's producers. An
// entry for a producer this build no longer runs is passed over, since the next prepare drops it.
func manifestCurrent(m *webapi.PartsManifest) bool {
	if m == nil {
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
// manifests, packs its board), and drops the design's reads from the cache, now, unless a request opened the design here meanwhile. A design with no artifact a reader opens yet, or with no board,
// has nothing to prepare and answers nil. It reads as the server itself, past the access guard, since
// no caller asked.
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
	if p.manifests != nil {
		if err := p.prepareParts(ctx, name, snap.GetName()); errors.Is(err, ErrConflict) {
			// Another server wrote the manifest while this one prepared, so it holds the design's
			// parts, and this one leaves them to it.
			p.log("prepare %s: another server prepared it meanwhile: %v", name, err)
		} else if err != nil {
			return err
		}
	} else if _, err := p.view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()}); err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	t := snap.GetTiers()
	p.cache.Drop(map[string]bool{t.GetNetlistUri(): true, t.GetBoardUri(): true, t.GetGeometryUri(): true}, since)
	return nil
}

// partProducers are the producers the Preparer runs, in the order it runs them.
var partProducers = []partProducer{sheetParts{}, boardParts{}}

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
	for _, pr := range partProducers {
		for _, v := range pr.prepare(snap) {
			keep[[2]string{pr.name(), v}] = true
			in := partInputs(p.view, snap, pr, v, rec, arts)
			e := manifestEntry(m, pr.name(), v)
			if e.GetState() == webapi.PartsState_PARTS_STATE_DONE && e.GetInputs() == in && e.GetVersion() == pr.version() && e.GetBuilding() == nil {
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
				continue
			}
			e.Inputs, e.Version, e.State, e.Catalog, e.Parts = in, pr.version(), webapi.PartsState_PARTS_STATE_DONE, ref, int64(len(items))
			e.Built, e.TookMs, e.Building = timestamppb.Now(), time.Since(start).Milliseconds(), nil
			nameParts(m, pr.name(), v, items, e.Built)
			if err := put(); err != nil {
				return err
			}
		}
	}
	// A kind the design no longer has, such as a board it dropped, leaves the manifest, so the sweep
	// may remove its parts.
	m.Entries = slices.DeleteFunc(m.Entries, func(e *webapi.PartsEntry) bool { return !keep[[2]string{e.GetProducer(), e.GetVariant()}] })
	dropPartNames(m, keep)
	return errors.Join(append(errs, put())...)
}
