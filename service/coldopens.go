package service

import (
	"context"
	"sync"
)

// coldGate bounds how many designs a DesignCache reads at once on a miss (agni issue 1827). A read
// that misses the cache, restored from the store or built, takes its design's slot first. Reads of
// one design share its slot, so five viewers opening one cold design still share one parse, and its
// schematic and drawing read side by side. A read made inside another read's build holds that slot
// already and takes none, so a model building its design never waits on itself.
type coldGate struct {
	mu    sync.Mutex
	slots int
	// held counts the reads holding each design's slot, by the URI a cache key names.
	held map[string]int
	// changed is closed and replaced whenever a design takes or frees a slot, waking the reads that
	// wait for one.
	changed chan struct{}
}

// coldKey marks a context whose read holds a slot.
type coldKey struct{}

// enter waits for uri's slot and returns the context its read runs under and a release. A read that
// holds a slot already, or a cache with no gate, waits for nothing.
func (g *coldGate) enter(ctx context.Context, uri string) (context.Context, func(), error) {
	if g == nil || ctx.Value(coldKey{}) != nil {
		return ctx, func() {}, nil
	}
	for {
		g.mu.Lock()
		if g.held[uri] > 0 || len(g.held) < g.slots {
			if g.held[uri] == 0 {
				g.wake()
			}
			g.held[uri]++
			g.mu.Unlock()
			break
		}
		wait := g.changed
		g.mu.Unlock()
		select {
		case <-wait:
		case <-ctx.Done():
			return ctx, nil, ctx.Err()
		}
	}
	var once sync.Once
	return context.WithValue(ctx, coldKey{}, true), func() { once.Do(func() { g.leave(uri) }) }, nil
}

// leave ends one read of uri, and frees its design's slot after the last.
func (g *coldGate) leave(uri string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.held[uri]--
	if g.held[uri] == 0 {
		delete(g.held, uri)
		g.wake()
	}
}

// wake tells every waiting read the slots changed. Call it holding mu.
func (g *coldGate) wake() {
	close(g.changed)
	g.changed = make(chan struct{})
}

// WithColdOpens has the cache read at most n designs at once on a miss, and returns c (agni issue
// 1827, `agni serve --cold-opens`). A read past the n-th waits for a slot, so a burst of first opens
// is read a few at a time rather than all at once in memory. n <= 0 reads any number at once.
func (c *DesignCache) WithColdOpens(n int) *DesignCache {
	if n <= 0 {
		c.cold = nil
		return c
	}
	c.cold = &coldGate{slots: n, held: map[string]int{}, changed: make(chan struct{})}
	return c
}
