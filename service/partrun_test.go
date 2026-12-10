package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"google.golang.org/protobuf/proto"
)

// layerOf is a part that holds about kib KiB once decoded, by the cache's estimate.
func layerOf(name string, kib int) proto.Message {
	return &geom.BoardLayerCopper{Layer: name + strings.Repeat("x", kib<<10/protoHeapFactor)}
}

// keepPart reads a part into c by its content, as analysisPart does.
func keepPart(t *testing.T, c *DesignCache, key string, m proto.Message) {
	t.Helper()
	if _, err := c.getByContent(context.Background(), key, func(context.Context) (any, error) { return m, nil }); err != nil {
		t.Fatal(err)
	}
}

// held reports whether c keeps key, without counting a use of it as peek would.
func held(c *DesignCache, key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.entries[key]
	return ok
}

// A part a run pins stays past the budget, and goes as soon as the run lets it go.
func TestAPinnedPartOutlivesTheBudget(t *testing.T) {
	c := NewDesignCache(100).WithBudget(1000 << 10)
	keepPart(t, c, "a", layerOf("a", 400))
	unpin := c.pin("a", boardPinKind)
	keepPart(t, c, "b", layerOf("b", 400))
	keepPart(t, c, "c", layerOf("c", 400))
	if !held(c, "a") {
		t.Fatal("the pinned part was evicted")
	}
	if held(c, "b") {
		t.Error("the least recently used unpinned part was kept past the budget")
	}
	if got := c.Pinned(boardPinKind); got < 400<<10 {
		t.Errorf("pinned %d bytes, want the part's", got)
	}
	unpin()
	unpin() // a second unpin changes nothing
	if got := c.Pinned(boardPinKind); got != 0 {
		t.Errorf("pinned %d bytes after the unpin, want 0", got)
	}
	if held(c, "a") {
		t.Error("the part was kept after the last run holding it let it go")
	}
	if !held(c, "c") {
		t.Error("dropping the unpinned part dropped another")
	}
}

// A kind's pins hold at most half the budget. A part that would take them past it is refused before
// it is read, and a part some run already pins needs no more room.
func TestAPinPastItsKindsShareIsRefused(t *testing.T) {
	c := NewDesignCache(100).WithBudget(1000 << 10)
	release, err := c.reservePin("a", boardPinKind, 300<<10, "a")
	if err != nil {
		t.Fatal(err)
	}
	keepPart(t, c, "a", layerOf("a", 300))
	unpin := c.pin("a", boardPinKind)
	release()
	if _, err := c.reservePin("b", boardPinKind, 300<<10, "b"); !errors.Is(err, ErrResourceExhausted) {
		t.Errorf("a second 300 KiB pin against a 500 KiB share: %v, want ErrResourceExhausted", err)
	}
	if rel, err := c.reservePin("a", boardPinKind, 300<<10, "a"); err != nil {
		t.Errorf("pinning a part already pinned: %v", err)
	} else {
		rel()
	}
	if rel, err := c.reservePin("s", "sheet", 300<<10, "s"); err != nil {
		t.Errorf("another kind's pin: %v, want its own share", err)
	} else {
		rel()
	}
	unpin()
	if rel, err := c.reservePin("b", boardPinKind, 300<<10, "b"); err != nil {
		t.Errorf("after the unpin: %v", err)
	} else {
		rel()
	}
	if unbounded, err := NewDesignCache(100).reservePin("a", boardPinKind, 1<<40, "a"); err != nil {
		t.Errorf("a cache with no budget refused a pin: %v", err)
	} else {
		unbounded()
	}
}

// A schematic's sheets pin within a quarter of the budget, apart from the board's half, and a refusal
// names the share it went past (agni issue 2334).
func TestSheetsPinWithinAQuarter(t *testing.T) {
	c := NewDesignCache(100).WithBudget(1000 << 10)
	rel, err := c.reservePin("s1", sheetPinKind, 200<<10, "sheet 1's part")
	if err != nil {
		t.Fatalf("a 200 KiB sheet against a 250 KiB share: %v", err)
	}
	defer rel()
	_, err = c.reservePin("s2", sheetPinKind, 100<<10, "sheet 2's part")
	if !errors.Is(err, ErrResourceExhausted) || !strings.Contains(err.Error(), "a quarter of --cache-design-bytes") {
		t.Errorf("a second sheet past the quarter: %v; want ErrResourceExhausted naming a quarter", err)
	}
	if rb, err := c.reservePin("b", boardPinKind, 400<<10, "a layer"); err != nil {
		t.Errorf("a 400 KiB board layer beside the sheets: %v; want room in the board's half", err)
	} else {
		rb()
	}
}

// A share set on the cache replaces its kind's default, and leaves the other kinds' (agni issue 2334).
func TestASetShareBoundsItsKind(t *testing.T) {
	c := NewDesignCache(100).WithBudget(1000 << 10).WithPinShares(map[string]float64{sheetPinKind: 0.1})
	if _, err := c.reservePin("s", sheetPinKind, 200<<10, "a sheet"); !errors.Is(err, ErrResourceExhausted) || !strings.Contains(err.Error(), "10% of") {
		t.Errorf("a 200 KiB sheet against a 100 KiB share: %v; want a refusal naming 10%%", err)
	}
	if rel, err := c.reservePin("b", boardPinKind, 400<<10, "a layer"); err != nil {
		t.Errorf("the board kept its default half: %v", err)
	} else {
		rel()
	}
}

// A run's end releases every part it pinned and reports the first refusal its reads met.
func TestARunsEndReleasesItsPins(t *testing.T) {
	c := NewDesignCache(100).WithBudget(1000 << 10)
	ctx, done := beginPartRun(context.Background())
	run := partRunOf(ctx)
	for _, k := range []string{"a", "b"} {
		keepPart(t, c, k, layerOf(k, 100))
		run.keep(k, c.pin(k, boardPinKind))
	}
	run.keep("a", c.pin("a", boardPinKind)) // a raced second pin is let go at once
	run.fail(errors.New("a store that did not answer"))
	run.fail(ErrResourceExhausted)
	run.fail(fmt.Errorf("%w: later", ErrResourceExhausted))
	if !run.readFailed() {
		t.Error("a run with failed reads says none failed")
	}
	if err := done(); !errors.Is(err, ErrResourceExhausted) {
		t.Errorf("done = %v, want the first refusal", err)
	}
	if got := c.Pinned(boardPinKind); got != 0 {
		t.Errorf("%d bytes still pinned after the run ended", got)
	}
	if held(c, "a") || held(c, "b") {
		t.Error("the run's parts were kept after it ended")
	}
}
