package service

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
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

// defaultPinShares are the parts of the byte budget each kind's pinned parts may hold at most, so
// the rest keeps room for every other read. The board's layers take half (agni issue 2302), and a
// schematic's sheets a quarter, since a request holds one sheet at a time (agni issue 2334). A kind
// not named takes half.
var defaultPinShares = map[string]float64{boardPinKind: 0.5, sheetPinKind: 0.25}

// pinShare is the part of the budget kind's pinned parts may hold: the share WithPinShares set, else
// the default. b's mu is held.
func (b *byteBudget) pinShare(kind string) float64 {
	if f, ok := b.shares[kind]; ok {
		return f
	}
	if f, ok := defaultPinShares[kind]; ok {
		return f
	}
	return 0.5
}

// DefaultPinShare is kind's share of the byte budget when nothing sets one: "board" or "sheets".
func DefaultPinShare(kind string) float64 { return defaultPinShares[kind] }

// The kinds of part a run pins, for WithPinShares.
const (
	BoardPinKind  = boardPinKind
	SheetsPinKind = sheetPinKind
)

// shareWords names a share of --cache-design-bytes for an error, such as "a quarter of".
func shareWords(f float64) string {
	switch f {
	case 0.5:
		return "half of"
	case 0.25:
		return "a quarter of"
	}
	return fmt.Sprintf("%.0f%% of", f*100)
}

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
	frac := b.pinShare(kind)
	share := int64(float64(b.limit) * frac)
	if b.pinned == nil {
		b.pinned, b.pinReserved = map[string]int64{}, map[string]int64{}
	}
	if held := b.pinned[kind] + b.pinReserved[kind]; held+need > share {
		b.refusals.Add(1)
		return nil, fmt.Errorf("%w: %s needs about %d MB, and a run's %s parts already hold %d MB of the %d MB they may (%s --cache-design-bytes)",
			ErrResourceExhausted, what, mb(need), kind, mb(held), mb(share), shareWords(frac))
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

// runPart decodes the part ref names into m, one of p's parts under variant, and keeps it in the
// cache under layer by its hash, so it never goes stale. A failed read is not kept, so the next asks
// the store again. Inside a part run (beginPartRun) the part is pinned until the run ends, within
// kind's share of the budget, and a part that cannot fit is refused before it is decoded, with what
// naming it. The last unpin drops it, so a run's parts leave with the run (agni issues 2302, 2334).
func runPart[T proto.Message](ctx context.Context, s *DesignViewService, snap Snap, p partProducer, variant, layer, kind, what string, ref *webapi.PartRef, m T) (T, error) {
	var zero T
	read := func(ctx context.Context) (any, error) {
		if err := s.readPart(ctx, snap, p, variant, ref, m); err != nil {
			return nil, err
		}
		return m, nil
	}
	run := partRunOf(ctx)
	failed := func(err error) (T, error) {
		if run != nil {
			run.fail(err)
		}
		return zero, err
	}
	c := cacheOf(LoaderOr(snap, s.loader))
	if c == nil {
		v, err := read(ctx)
		if err != nil {
			return failed(err)
		}
		return v.(T), nil
	}
	key := cacheKey(layer, ref.GetHash())
	if run == nil || run.holds(key) {
		v, err := c.getByContent(ctx, key, read)
		if err != nil {
			return failed(err)
		}
		return v.(T), nil
	}
	release, err := c.reservePin(key, kind, protoHeapFactor*ref.GetSize(), what)
	if err != nil {
		return failed(err)
	}
	defer release()
	v, err := c.getByContent(ctx, key, read)
	if err != nil {
		return failed(err)
	}
	run.keep(key, c.pin(key, kind))
	return v.(T), nil
}
