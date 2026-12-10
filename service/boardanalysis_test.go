package service

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
	"google.golang.org/protobuf/proto"
)

// partsCheckHost is the Jetson cut's board behind a persisted cache, so writing the parts drops the
// parsed board, with a check service and a design service sharing one resolver.
func partsCheckHost(t *testing.T, parts bool) (*CheckService, *DesignViewService, *DesignCache, *atomic.Int64, string) {
	t.Helper()
	b, err := (&formats.Loader{}).BoardGeometry("../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}}
	host := countedBoardHost{keptBoardHost: keptBoardHost{
		fake: fakeLoader{
			design: &ir.Design{Components: []*ir.Component{{RefDes: b.GetPlacements()[0].GetRefDes()}}},
			geom:   &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "graph"}}},
		},
		files: files,
		board: b,
	}, parses: &atomic.Int64{}}
	cache := NewDesignCache(100)
	cache.Persist(&mapStore{m: map[string][]byte{}}, func(fp []byte) (*formats.Touched, bool) {
		return formats.CheckFingerprint(files, fp)
	}, "test")
	l := NewCachingLoader(host, cache)
	pr := &ProjectResolver{}
	view := NewDesignViewService(l, noNative{}, render.DefaultStyle, pr).ServeFromParts(parts)
	checks := NewCheckService(l, check.DefaultCatalog(), nil, "", nil, pr)
	if parts {
		checks.WithBoardParts(view)
	}
	return checks, view, cache, host.parses, schematicWithBoard(t, view)
}

// On a server that serves the board from parts, a check builds its model over the board's analysis
// parts, badges its findings from the board index read from parts, and never parses or restores the
// board (agni issue 2302). It answers what a check of the parsed board answers.
func TestACheckOverPartsReadsTheAnalysisParts(t *testing.T) {
	ctx := context.Background()
	checks, view, cache, parses, snap := partsCheckHost(t, true)
	if _, err := view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap}); err != nil {
		t.Fatal(err)
	}
	_, restored := cache.Tally("board")
	got, err := checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if _, again := cache.Tally("board"); again != restored {
		t.Errorf("the check restored the board %d times; want none, the index read from parts too", again-restored)
	}
	if n := parses.Load(); n != 1 {
		t.Errorf("%d board parses, want the one that wrote the parts", n)
	}
	if built, _ := cache.Tally("analysispart"); built == 0 {
		t.Error("the check decoded no analysis part, so it read the board some other way")
	}

	plain, _, _, _, psnap := partsCheckHost(t, false)
	want, err := plain.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: psnap})
	if err != nil {
		t.Fatal(err)
	}
	if len(want.GetVerdicts()) == 0 {
		t.Fatal("the parsed board's check answered no verdicts; the comparison proves nothing")
	}
	if !proto.Equal(&webapi.CheckDesignResponse{Findings: got.GetFindings(), Verdicts: got.GetVerdicts()}, &webapi.CheckDesignResponse{Findings: want.GetFindings(), Verdicts: want.GetVerdicts()}) {
		t.Errorf("a check over parts answered %d findings and %d verdicts; the parsed board's %d and %d", len(got.GetFindings()), len(got.GetVerdicts()), len(want.GetFindings()), len(want.GetVerdicts()))
	}
}

// A part is named by its hash, so it never goes stale: a check decodes each analysis part once, and
// a second check decodes none again (agni issue 2302).
func TestACheckDecodesEachAnalysisPartOnce(t *testing.T) {
	ctx := context.Background()
	checks, view, cache, _, snap := partsCheckHost(t, true)
	if _, err := view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap}); err != nil {
		t.Fatal(err)
	}
	sctx, sn, err := view.projects.Snapshot(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := view.boardPartCatalog(sctx, sn)
	if err != nil {
		t.Fatal(err)
	}
	parts := 3 // the net index, the drills and the placements
	for _, lp := range cat.GetLayers() {
		if lp.GetCopper() != nil {
			parts++
		}
		if lp.GetFeatures() != nil {
			parts++
		}
	}
	if _, err := checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap}); err != nil {
		t.Fatal(err)
	}
	once, _ := cache.Tally("analysispart")
	if once == 0 || once > int64(parts) {
		t.Errorf("one check decoded %d analysis parts; the board has %d", once, parts)
	}
	if _, err := checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap, Rules: []string{"copper-clearance"}}); err != nil {
		t.Fatal(err)
	}
	if again, _ := cache.Tally("analysispart"); again != once {
		t.Errorf("a second check decoded %d analysis parts again", again-once)
	}
}

// boardPartBytes is what the parts a check reads hold once decoded, by the cache's estimate, and how
// many there are: the net index, the drills, the placements and each layer's copper. A check's rules
// read no feature set.
func boardPartBytes(t *testing.T, view *DesignViewService, snap string) (int64, int) {
	t.Helper()
	ctx := context.Background()
	sctx, sn, err := view.projects.Snapshot(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := view.boardPartCatalog(sctx, sn)
	if err != nil {
		t.Fatal(err)
	}
	refs := []*webapi.PartRef{cat.GetNetIndex(), cat.GetDrills(), cat.GetPlacements()}
	for _, lp := range cat.GetLayers() {
		refs = append(refs, lp.GetCopper())
	}
	var bytes int64
	n := 0
	for _, r := range refs {
		if r != nil {
			bytes += protoHeapFactor * r.GetSize()
			n++
		}
	}
	return bytes, n
}

// With a budget that fits every part, a check of every rule decodes each part once (agni issue
// 2302), a second answers from the first's kept results, and the server holds none of the parts once
// a check answers.
func TestTwoChecksWithRoomDecodeEachPartOnce(t *testing.T) {
	ctx := context.Background()
	checks, view, cache, _, snap := partsCheckHost(t, true)
	if _, err := view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap}); err != nil {
		t.Fatal(err)
	}
	bytes, parts := boardPartBytes(t, view, snap)
	cache.WithBudget(64 * bytes)
	for i := 0; i < 2; i++ {
		if _, err := checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap}); err != nil {
			t.Fatal(err)
		}
	}
	if built, _ := cache.Tally("analysispart"); built == 0 || built > int64(parts) {
		t.Errorf("two checks decoded %d analysis parts; the board has %d", built, parts)
	}
	if got := cache.Pinned(boardPinKind); got != 0 {
		t.Errorf("%d bytes still pinned after the checks answered", got)
	}
	for _, h := range cache.HeldByKind() {
		if h.Kind == "analysispart" {
			t.Errorf("the cache holds %d analysis parts after the checks answered", h.Entries)
		}
	}
}

// A check whose parts cannot fit in the board's share of the budget is refused once with
// ErrResourceExhausted. It stops at the part that does not fit, keeps no rule's answer, and leaves
// nothing pinned, so the next check is refused too rather than answered from a partial run.
func TestACheckWhosePartsCannotFitIsRefused(t *testing.T) {
	ctx := context.Background()
	checks, view, cache, _, snap := partsCheckHost(t, true)
	if _, err := view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap}); err != nil {
		t.Fatal(err)
	}
	bytes, parts := boardPartBytes(t, view, snap)
	cache.WithBudget(bytes) // a share of half the parts
	for i := 0; i < 2; i++ {
		_, err := checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap})
		if !errors.Is(err, ErrResourceExhausted) {
			t.Fatalf("check %d: %v, want ErrResourceExhausted", i+1, err)
		}
	}
	if built, _ := cache.Tally("analysispart"); built > int64(2*parts) {
		t.Errorf("two refused checks decoded %d analysis parts; the board has %d", built, parts)
	}
	if got := cache.Pinned(boardPinKind); got != 0 {
		t.Errorf("%d bytes still pinned after the refusals", got)
	}
}

// The board index read from a board's parts is the index the parsed board gives.
func TestTheBoardIndexFromPartsIsTheParsedBoards(t *testing.T) {
	ctx := context.Background()
	_, view, _, _, snap := partsCheckHost(t, true)
	sctx, s, err := view.projects.Snapshot(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	b, err := view.rawBoardFor(sctx, s)
	if err != nil {
		t.Fatal(err)
	}
	want := newBoardIndexOf(b)
	got, ok, err := view.boardIndex(sctx, s)
	if err != nil || !ok {
		t.Fatalf("boardIndex = %v, %v", ok, err)
	}
	if len(want.comps) == 0 || len(want.netLayers) == 0 {
		t.Fatal("the parsed board's index is empty; the comparison proves nothing")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the index from parts differs from the parsed board's: %d parts, %d nets, %d net layers, %d rows against %d, %d, %d, %d",
			len(got.comps), len(got.nets), len(got.netLayers), len(got.rows), len(want.comps), len(want.nets), len(want.netLayers), len(want.rows))
	}
}
