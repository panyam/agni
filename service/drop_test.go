package service

import (
	"context"
	"testing"
)

// A prepare drops the reads it made, unless a request used one of them while it ran: someone has
// the design open on this replica, and dropping its board would make the open's next call answer
// NOT_FOUND (agni issue 2155).
func TestAPrepareKeepsADesignARequestOpenedMeanwhile(t *testing.T) {
	ctx := context.Background()
	const board = "board\x00mount://d/d.kicad_pcb"
	uris := map[string]bool{"mount://d/d.kicad_pcb": true}
	read := func(ctx context.Context, c *DesignCache) {
		t.Helper()
		if _, err := c.get(ctx, board, readThrough(sizedDesign(10))); err != nil {
			t.Fatal(err)
		}
	}
	held := func(c *DesignCache) bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		_, ok := c.entries[board]
		return ok
	}

	alone := NewDesignCache(10)
	since := alone.Tick()
	read(preparing(ctx), alone)
	if n := alone.Drop(uris, since); n != 1 || held(alone) {
		t.Errorf("a prepare no request raced dropped %d reads, board still held %v; want it dropped", n, held(alone))
	}

	raced := NewDesignCache(10)
	since = raced.Tick()
	read(preparing(ctx), raced)
	read(ctx, raced)
	if n := raced.Drop(uris, since); n != 0 || !held(raced) {
		t.Errorf("a prepare a request raced dropped %d reads, board held %v; want the open to keep it", n, held(raced))
	}

	before := NewDesignCache(10)
	read(ctx, before)
	since = before.Tick()
	read(preparing(ctx), before)
	if n := before.Drop(uris, since); n != 1 {
		t.Errorf("a request before the prepare kept the design from dropping (%d dropped); want only one during it to count", n)
	}
}
