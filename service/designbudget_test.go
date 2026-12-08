package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/facts"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
)

// sizedDesign is a design whose proto.Size is about n bytes.
func sizedDesign(n int) *ir.Design {
	return &ir.Design{Name: strings.Repeat("x", n)}
}

// readThrough builds v after reading one file through the request's recorder, so the cache keeps v
// and can tell when it goes stale.
func readThrough(v any) func(context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		l := LoaderIn(ctx, &formats.Loader{FS: fstest.MapFS{"f": {Data: []byte("f")}}})
		if _, err := l.ReadFile("f"); err != nil {
			return nil, err
		}
		return v, nil
	}
}

// A cache with a byte budget drops the least recently used reads past it, though its count is far
// from full (agni issue 1972). Each design here holds about 5 times 40 KB by the cache's estimate,
// so a 500 KB budget keeps two of three.
func TestTheCacheEvictsPastItsByteBudget(t *testing.T) {
	c := NewDesignCache(100).WithBudget(500 << 10)
	ctx := context.Background()
	for _, k := range []string{"a", "b", "c"} {
		if _, err := c.get(ctx, "parse\x00"+k, readThrough(sizedDesign(40<<10))); err != nil {
			t.Fatal(err)
		}
	}
	held, budget := c.Held()
	if held > budget || held == 0 {
		t.Errorf("the cache holds %d bytes against a %d budget", held, budget)
	}
	c.mu.Lock()
	_, a := c.entries["parse\x00a"]
	_, cc := c.entries["parse\x00c"]
	n := len(c.entries)
	c.mu.Unlock()
	if a || !cc || n != 2 {
		t.Errorf("the cache keeps %d reads, a %v and c %v; want b and c", n, a, cc)
	}
	if got := c.Evictions(); got != 1 {
		t.Errorf("Evictions() = %d, want the one read dropped (agni issue 2123)", got)
	}
}

// sizedLoader reads one design of a given size and says how large its input is.
type sizedLoader struct {
	CacheableLoader
	input  int64
	design *ir.Design
	reads  int
}

func (l *sizedLoader) InputBytes(context.Context, mounts.URI) (int64, error) { return l.input, nil }

func (l *sizedLoader) Design(ctx context.Context, _ mounts.URI, opts ...ReadOption) (*ir.Design, error) {
	l.reads++
	if _, err := LoaderIn(ctx, &formats.Loader{FS: fstest.MapFS{"d": {Data: []byte("d")}}}, opts...).ReadFile("d"); err != nil {
		return nil, err
	}
	return proto.Clone(l.design).(*ir.Design), nil
}

// A read whose input alone is past the budget is refused with ErrResourceExhausted, and the host's
// loader never runs it (agni issue 1972).
func TestAReadPastTheBudgetIsRefusedBeforeItRuns(t *testing.T) {
	host := &sizedLoader{input: 2 << 20, design: sizedDesign(10)}
	l := NewCachingLoader(host, NewDesignCache(10).WithBudget(1<<20))
	_, err := l.Design(context.Background(), mounts.URI{Mount: "m", Path: "big.kicad_sch"})
	if !errors.Is(err, ErrResourceExhausted) {
		t.Fatalf("a 2 MB read against a 1 MB budget gave %v; want ErrResourceExhausted", err)
	}
	if host.reads != 0 {
		t.Errorf("the refused read ran %d times", host.reads)
	}
	host.input = 1 << 10
	if _, err := l.Design(context.Background(), mounts.URI{Mount: "m", Path: "small.kicad_sch"}); err != nil {
		t.Errorf("control: a 1 KB read was refused: %v", err)
	}
	if got := l.Cache().Refusals(); got != 1 {
		t.Errorf("Refusals() = %d, want the one refused read (agni issue 2123)", got)
	}
}

// A model is refused before it is built when its estimate, six times its design's size, is past the
// budget. The design itself still reads (agni issue 1972).
func TestAModelPastTheBudgetIsRefusedBeforeItIsBuilt(t *testing.T) {
	host := &sizedLoader{input: 1, design: sizedDesign(100 << 10)}
	size := int64(proto.Size(host.design))
	l := NewCachingLoader(host, NewDesignCache(10).WithBudget(5*size+size/2))
	uri := mounts.URI{Mount: "m", Path: "d.kicad_sch"}
	if _, err := l.Design(context.Background(), uri); err != nil {
		t.Fatalf("the design itself was refused: %v", err)
	}
	_, _, err := BuildModelCachedTier(context.Background(), l, uri, mounts.URI{}, Overlay{}, nil, SkipBoard)
	if !errors.Is(err, ErrResourceExhausted) {
		t.Errorf("a model of about %d bytes against a %d budget gave %v; want ErrResourceExhausted", modelHeapFactor*size, 5*size+size/2, err)
	}
	l.Cache().WithBudget(10 * modelHeapFactor * size)
	if _, _, err := BuildModelCachedTier(context.Background(), l, uri, mounts.URI{}, Overlay{}, nil, SkipBoard); err != nil {
		t.Errorf("control: within the budget the model was refused: %v", err)
	}
}

// Reads that are still running hold their reservations, so two large reads at once cannot both
// be admitted, and a released reservation admits the next (agni issue 1972).
func TestRunningReadsHoldTheirRoom(t *testing.T) {
	c := NewDesignCache(10).WithBudget(1 << 20)
	release, err := c.Admit(700<<10, "the first read")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Admit(700<<10, "the second read"); !errors.Is(err, ErrResourceExhausted) {
		t.Errorf("a second 700 KB read beside the first gave %v; want ErrResourceExhausted", err)
	}
	release()
	release()
	if r, err := c.Admit(700<<10, "the third read"); err != nil {
		t.Errorf("after the first was released a 700 KB read gave %v", err)
	} else {
		r()
	}
	if _, err := NewDesignCache(10).Admit(1<<40, "a read with no budget"); err != nil {
		t.Errorf("a cache with no budget refused a read: %v", err)
	}
}

// A cache that shares another's budget counts against it, so a design a client sent as files is
// refused when the server's own reads hold the room, and its kept reads count in the server's total
// (agni issue 1972).
func TestASentDesignsCacheSharesTheServersBudget(t *testing.T) {
	main := NewDesignCache(10).WithBudget(1 << 20)
	sent := NewDesignCache(10).ShareBudget(main)
	release, err := main.Admit(700<<10, "a read from a mount")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sent.Admit(700<<10, "a sent design"); !errors.Is(err, ErrResourceExhausted) {
		t.Errorf("a 700 KB sent design beside a 700 KB mount read gave %v; want ErrResourceExhausted", err)
	}
	release()
	if _, err := sent.get(context.Background(), "parse\x00s", readThrough(sizedDesign(40<<10))); err != nil {
		t.Fatal(err)
	}
	if held, _ := main.Held(); held == 0 {
		t.Error("the sent design's kept read does not count in the server's budget")
	}
	if _, err := NewDesignCache(10).ShareBudget(NewDesignCache(10)).Admit(1<<40, "unbounded"); err != nil {
		t.Errorf("sharing a cache with no budget bounded the read: %v", err)
	}
}

// A refusal keeps its kind through the load path, so a client hears resource_exhausted rather than
// a complaint about its request.
func TestARefusedReadStaysResourceExhausted(t *testing.T) {
	err := ClassifyLoadErr(fmt.Errorf("%w: reading big.kicad_pcb needs about 81 MB", ErrResourceExhausted))
	if !errors.Is(err, ErrResourceExhausted) || errors.Is(err, ErrInvalidArgument) {
		t.Errorf("ClassifyLoadErr(refusal) = %v; want it kept as ErrResourceExhausted", err)
	}
}

// A fact base built on a kept model counts toward the model's entry, at three times the design the
// model was built from, so a server that answers queries holds what its budget says (agni issue 1988).
func TestAFactBaseCountsTowardItsModel(t *testing.T) {
	host := &sizedLoader{input: 1, design: sizedDesign(100 << 10)}
	size := int64(proto.Size(host.design))
	l := NewCachingLoader(host, NewDesignCache(10).WithBudget(1<<30))
	uri := mounts.URI{Mount: "m", Path: "d.kicad_sch"}
	_, base, err := BuildModelCachedTier(context.Background(), l, uri, mounts.URI{}, Overlay{}, nil, SkipBoard)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := l.Cache().Held()
	base(facts.DefaultRegistry())
	after, _ := l.Cache().Held()
	if got := after - before; got != factbaseHeapFactor*size {
		t.Errorf("a fact base grew the budget by %d; want %d", got, factbaseHeapFactor*size)
	}
	base(facts.DefaultRegistry())
	if again, _ := l.Cache().Held(); again != after {
		t.Errorf("asking for the same base again grew the budget from %d to %d", after, again)
	}
}

// Kept reports one design's kept reads, by the URIs they name, and leaves another design's out. With
// no budget it still estimates their bytes (agni issue 2123).
func TestKeptReportsOneDesignsReads(t *testing.T) {
	for _, budget := range []int64{0, 10 << 20} {
		c := NewDesignCache(100).WithBudget(budget)
		ctx := context.Background()
		for _, k := range []string{"design\x00mount://m/a\x00-", "design\x00mount://m/b\x00-"} {
			if _, err := c.get(ctx, k, readThrough(sizedDesign(40<<10))); err != nil {
				t.Fatal(err)
			}
		}
		k := c.Kept(map[string]bool{"mount://m/a": true})
		if k.Design == nil || k.Bytes < 40<<10 || k.DesignFiles != 1 || k.DesignBytes != 1 {
			t.Errorf("budget %d: Kept(a) has design %v, %d bytes, %d files of %d bytes; want a's design, sized, from its one file", budget, k.Design != nil, k.Bytes, k.DesignFiles, k.DesignBytes)
		}
		if all := c.Kept(nil); all.Bytes < 2*k.Bytes {
			t.Errorf("budget %d: Kept(nil) holds %d, want both designs' %d", budget, all.Bytes, 2*k.Bytes)
		}
		// A model sized nothing as it was built, so Kept sizes it from the design as the budget would.
		if _, err := c.get(ctx, "model\x00mount://m/a\x00\x00-", readThrough(&builtModel{})); err != nil {
			t.Fatal(err)
		}
		withModel := c.Kept(map[string]bool{"mount://m/a": true})
		if grew, want := withModel.Bytes-k.Bytes, modelHeapFactor*int64(proto.Size(k.Design)); grew != want {
			t.Errorf("budget %d: the model added %d bytes, want %d", budget, grew, want)
		}
	}
}

// A cache with a byte budget keeps every read the budget fits, however many there are, and a cache
// with no budget evicts past its count (agni issue 2155). A board with a dozen sheets holds more
// reads than the old count of 15, so the count evicted designs the budget had room for.
func TestTheByteBudgetGovernsAndTheCountOnlyWithoutOne(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name  string
		cache *DesignCache
		want  int
	}{
		{"with a budget", NewDesignCache(15).WithBudget(1 << 30), 30},
		{"with none", NewDesignCache(15), 15},
	} {
		for i := range 30 {
			if _, err := tc.cache.get(ctx, fmt.Sprintf("geometry\x00mount://d/s%d", i), readThrough(sizedDesign(100))); err != nil {
				t.Fatal(err)
			}
		}
		tc.cache.mu.Lock()
		n := len(tc.cache.entries)
		_, last := tc.cache.entries["geometry\x00mount://d/s29"]
		tc.cache.mu.Unlock()
		if n != tc.want || !last {
			t.Errorf("%s: the cache keeps %d of 30 reads (the newest kept: %v), want %d", tc.name, n, last, tc.want)
		}
	}
}

// HeldByKind gives a line per kind of entry, and a line of its own for a model's copy of its board
// (agni issue 2198). A model the budget sized with its own copy shows the copy, and its lines add up
// to Held. A model with no budget is sized as the budget would, over the board the cache keeps, so it
// shows no copy (agni issue 2195).
func TestHeldByKindSplitsOutTheModelsBoardCopy(t *testing.T) {
	const uri = "mount://m/a"
	board := &geom.BoardGeometry{DesignRef: strings.Repeat("b", 30<<10)}
	design := sizedDesign(10 << 10)
	own := modelSize{design: int64(proto.Size(design)), board: int64(proto.Size(board))}
	shared := own
	shared.shared = true
	for _, tc := range []struct {
		name   string
		budget int64
		size   modelSize
	}{
		{"sized, with its own copy", 10 << 20, own},
		{"unsized, over the kept board", 0, shared},
	} {
		total, boardCopy := tc.size.heap()
		c := NewDesignCache(100).WithBudget(tc.budget)
		ctx := context.Background()
		model := &builtModel{sharedBoard: tc.size.shared}
		if tc.budget > 0 {
			model.bytes, model.boardCopy = total, boardCopy
		}
		for key, v := range map[string]any{
			"design\x00" + uri + "\x00-":                    design,
			"board\x00" + uri + "\x00-":                     board,
			"model\x00" + uri + "\x00mount://\x00-":         model,
			"geometry\x00" + uri + "\x00faithful\x00x\x00-": sizedDesign(100),
		} {
			if _, err := c.get(ctx, key, readThrough(v)); err != nil {
				t.Fatal(err)
			}
		}
		got := map[string]KindHeld{}
		var sum int64
		for _, h := range c.HeldByKind() {
			got[h.Kind] = h
			sum += h.Bytes
		}
		if h := got[modelBoardCopy]; h.Bytes != boardCopy {
			t.Errorf("%s: the model's board copy = %+v, want %d bytes", tc.name, h, boardCopy)
		}
		if h := got["model"]; h.Entries != 1 || h.Bytes != total-boardCopy || h.Bytes <= 0 {
			t.Errorf("%s: the model = %+v, want %d bytes", tc.name, h, total-boardCopy)
		}
		for _, kind := range []string{"design", "board", "geometry"} {
			if got[kind].Entries != 1 {
				t.Errorf("%s: HeldByKind = %+v, want a line for %s", tc.name, got, kind)
			}
		}
		if held, _ := c.Held(); tc.budget > 0 && held != sum {
			t.Errorf("%s: the lines add up to %d, Held says %d", tc.name, sum, held)
		}
	}
	if _, boardCopy := own.heap(); boardCopy == 0 {
		t.Fatal("a model with its own board copy estimated none, so the first case checked nothing")
	}
}
