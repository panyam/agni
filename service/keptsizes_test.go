package service

import (
	"context"
	"testing"
	"testing/fstest"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/goapplib/storage/mounts"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
)

// A cache sizes each entry once. Its values never change once they are ready, so a diagnostics line
// that asks what the cache keeps every interval reads the sizes it stored, rather than walking every
// point of a parsed board each time (agni issue 2259). On the pour board that walk took 1.58 s of a
// 6.6 s open at one line a second.
func TestTheCacheSizesEachEntryOnce(t *testing.T) {
	b, err := (&formats.Loader{}).BoardGeometry("../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	host := keptBoardHost{
		fake: fakeLoader{
			design: &ir.Design{Components: []*ir.Component{{RefDes: b.GetPlacements()[0].GetRefDes()}}},
			geom:   &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "graph"}}},
		},
		files: fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}},
		board: b,
	}
	cache := NewDesignCache(100)
	l := NewCachingLoader(host, cache)
	ctx := context.Background()
	if _, _, err := l.KeptBoard(ctx, mounts.URI{Mount: "m", Path: "x.kicad_pcb"}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Design(ctx, mounts.URI{Mount: "m", Path: "x.kicad_sch"}); err != nil {
		t.Fatal(err)
	}

	calls := 0
	was := sizeOf
	sizeOf = func(m proto.Message) int64 { calls++; return was(m) }
	t.Cleanup(func() { sizeOf = was })

	first := cache.Kept(nil).Bytes
	firstKinds := cache.HeldByKind()
	if first <= 0 || calls == 0 {
		t.Fatalf("the first Kept sized %d bytes in %d calls; want the board and the design sized", first, calls)
	}
	calls = 0
	for range 3 {
		if got := cache.Kept(nil).Bytes; got != first {
			t.Fatalf("Kept says %d bytes, then %d, for the same entries", first, got)
		}
		if got := cache.HeldByKind(); len(got) != len(firstKinds) {
			t.Fatalf("HeldByKind gave %d kinds, then %d", len(firstKinds), len(got))
		}
	}
	if calls != 0 {
		t.Errorf("asking again what the cache keeps sized its entries %d more times; want none", calls)
	}
}
