package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// A part run holds the parts one rule run reads, from its first read of each until the run ends
// (agni issue 2302, docsite architecture/reading-parts.md). The cache never evicts a part a run
// holds, so a run that reads a layer from several rules decodes it once, and drops it when the last
// run holding it ends, so a server holds no decoded layer between checks. Each kind of part may pin
// at most its share of the cache's byte budget, so a check on a large board cannot evict every
// open sheet. A run whose parts cannot fit is refused once, before it decodes the part that does not
// fit, and never loads and drops in a loop.
type partRun struct {
	mu      sync.Mutex
	held    map[string]func()
	refused error
	// failed says a read in the run failed, refused or not, so what the run concluded is not kept.
	failed bool
}

type partRunKey struct{}

// beginPartRun starts a part run under ctx. done releases every part the run holds and returns the
// first refusal any read in the run met, which the caller returns in place of the run's answer.
func beginPartRun(ctx context.Context) (context.Context, func() error) {
	r := &partRun{held: map[string]func(){}}
	return context.WithValue(ctx, partRunKey{}, r), func() error {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, unpin := range r.held {
			unpin()
		}
		r.held = map[string]func(){}
		return r.refused
	}
}

func partRunOf(ctx context.Context) *partRun {
	r, _ := ctx.Value(partRunKey{}).(*partRun)
	return r
}

func (r *partRun) holds(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.held[key]
	return ok
}

// keep records the run's pin on key. A second pin of the same key, from two reads that raced, is
// released at once.
func (r *partRun) keep(key string, unpin func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.held[key]; ok {
		unpin()
		return
	}
	r.held[key] = unpin
}

// fail records a read in the run that failed with err. A refusal for room is the run's answer.
func (r *partRun) fail(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failed = true
	if r.refused == nil && errors.Is(err, ErrResourceExhausted) {
		r.refused = err
	}
}

// readFailed reports whether any read in the run failed.
func (r *partRun) readFailed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failed
}

// refusal is the first refusal for room any read in the run met, or nil.
func (r *partRun) refusal() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.refused
}

// withPartRun answers f inside a part run, and the run's refusal in place of f's answer, so a request
// whose parts could not fit says so rather than answering "could not read the board".
func withPartRun[T any](ctx context.Context, f func(context.Context) (T, error)) (T, error) {
	ctx, done := beginPartRun(ctx)
	v, err := f(ctx)
	if refused := done(); refused != nil {
		var zero T
		return zero, refused
	}
	return v, err
}

// pinShareDiv divides the byte budget into each kind's share: a kind's pinned parts may hold at most
// half of it, so the rest keeps room for every other read.
const pinShareDiv = 2

// reservePin reserves room in kind's share for a part expected to hold need bytes once decoded, and
// returns the release to call once the part is pinned or its read failed. An entry some run already
// pins needs no room. A part that does not fit beside the parts of its kind already pinned is refused
// with ErrResourceExhausted. With no budget, every pin fits.
func (c *DesignCache) reservePin(key, kind string, need int64, what string) (func(), error) {
	if c == nil {
		return func() {}, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	b := c.bud
	if b == nil || need <= 0 {
		return func() {}, nil
	}
	if e := c.entries[key]; e != nil && e.pins > 0 {
		return func() {}, nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	share := b.limit / pinShareDiv
	if b.pinned == nil {
		b.pinned, b.pinReserved = map[string]int64{}, map[string]int64{}
	}
	if held := b.pinned[kind] + b.pinReserved[kind]; held+need > share {
		b.refusals.Add(1)
		return nil, fmt.Errorf("%w: %s needs about %d MB, and a run's %s parts already hold %d MB of the %d MB they may (half of --design-cache-bytes)",
			ErrResourceExhausted, what, mb(need), kind, mb(held), mb(share))
	}
	b.pinReserved[kind] += need
	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			b.pinReserved[kind] -= need
			b.mu.Unlock()
		})
	}, nil
}

// pin holds key's entry against eviction, counting its bytes toward kind's pins when it is the first
// pin, and returns the unpin. The last unpin drops the entry. A key the cache does not hold, such as
// a read it served its caller alone, pins nothing.
func (c *DesignCache) pin(key, kind string) func() {
	if c == nil {
		return func() {}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[key]
	if e == nil {
		return func() {}
	}
	e.pins++
	if e.pins == 1 && c.bud != nil {
		e.pinned = e.bytes
		c.bud.mu.Lock()
		if c.bud.pinned == nil {
			c.bud.pinned, c.bud.pinReserved = map[string]int64{}, map[string]int64{}
		}
		c.bud.pinned[kind] += e.pinned
		c.bud.mu.Unlock()
	}
	bud := c.bud
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			e.pins--
			if e.pins > 0 {
				return
			}
			if bud != nil {
				bud.mu.Lock()
				bud.pinned[kind] -= e.pinned
				bud.mu.Unlock()
				e.pinned = 0
			}
			c.removeLocked(key, e)
		})
	}
}

// Pinned reports the bytes each kind's pinned entries hold under the cache's budget, for a test or a
// log line.
func (c *DesignCache) Pinned(kind string) int64 {
	b := c.budget()
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.pinned[kind]
}
