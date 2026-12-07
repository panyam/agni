package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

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
	p.jobs[name] = &prepareJob{}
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
		delete(p.jobs, name)
		p.mu.Unlock()
		return
	}
}

// Prepare ingests the design named "designs/{design}" with its board, packs the board, and drops the
// design's reads from the cache, now, unless a request opened the design here meanwhile. A design with no artifact a reader opens yet, or with no board,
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
	if _, err := p.view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()}); err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	t := snap.GetTiers()
	p.cache.Drop(map[string]bool{t.GetNetlistUri(): true, t.GetBoardUri(): true, t.GetGeometryUri(): true}, since)
	return nil
}
