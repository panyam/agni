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
