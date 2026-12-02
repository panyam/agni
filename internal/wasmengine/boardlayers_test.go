package wasmengine

import (
	"context"
	"net/http/httptest"
	"slices"
	"testing"

	"connectrpc.com/connect"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/goapplib/wasmhost"
	"google.golang.org/protobuf/encoding/protojson"
)

// The tests here cover a board asked for one layer at a time (agni issue 2010), and a packed board
// highlight resolved against the kept pack.

func timed[Q, R any](t *testing.T, call func(context.Context, *connect.Request[Q]) (*connect.Response[R], error), msg *Q) (*R, *webapi.RequestTiming) {
	t.Helper()
	req := connect.NewRequest(msg)
	req.Header().Set("Agni-Timing", "1")
	resp, err := call(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	var rt webapi.RequestTiming
	if err := protojson.Unmarshal([]byte(resp.Header().Get("Agni-Timing")), &rt); err != nil {
		t.Fatalf("the Agni-Timing header is not a RequestTiming: %v", err)
	}
	return resp.Msg, &rt
}

// sources counts which tier served each lookup of layer.
func sources(rt *webapi.RequestTiming, layer string) map[string]int {
	out := map[string]int{}
	for _, l := range rt.GetLookups() {
		if l.GetLayer() == layer {
			out[l.GetSource()]++
		}
	}
	return out
}

func boardLayers(t *testing.T, srv *httptest.Server, snap string, layers ...string) (*webapi.GetSheetResponse, *webapi.RequestTiming) {
	t.Helper()
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL)
	return timed(t, c.GetSheet, &webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", Format: webapi.SheetFormat_SHEET_FORMAT_PACKED, Layers: layers})
}

// layers_only answers the rows and stack with no geometry. A request naming layers answers one
// chunk per layer and no rows. The first packs every layer at once and keeps them together (agni
// issue 2016), so a later request for a layer never asked for packs nothing.
func TestABoardsLayersAreKeptTogether(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	snap := snapAt(t, srv)
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL)
	rows, _ := timed(t, c.GetSheet, &webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", LayersOnly: true})
	if len(rows.GetBoardLayers()) == 0 || rows.GetPacked() != nil || len(rows.GetLayerSheets()) != 0 {
		t.Fatalf("layers_only answered %d rows, packed %v and %d chunks, want rows alone", len(rows.GetBoardLayers()), rows.GetPacked() != nil, len(rows.GetLayerSheets()))
	}
	// copper lists the rows that hold their own chunk, the copper first.
	var copper []string
	for _, r := range rows.GetBoardLayers() {
		switch r.GetKind() {
		case "pours", "zones", "edge":
		default:
			copper = append(copper, r.GetName())
		}
	}
	if len(copper) < 2 {
		t.Fatalf("the board has %d rows of its own, want two to ask for apart", len(copper))
	}
	first, rt := boardLayers(t, srv, snap, copper[0], "Edge")
	if got := sources(rt, "packedboardread"); got["built"] != 1 {
		t.Fatalf("the first two layers came from %v, want the board's layers built once", got)
	}
	if len(first.GetLayerSheets()) != 2 || first.GetPacked() != nil || len(first.GetBoardLayers()) != 0 {
		t.Fatalf("asked for two layers, got %d chunks, packed %v and %d rows", len(first.GetLayerSheets()), first.GetPacked() != nil, len(first.GetBoardLayers()))
	}
	for i, want := range []string{copper[0], "Edge"} {
		if got := first.GetLayerSheets()[i].GetLayer(); got != want || len(first.GetLayerSheets()[i].GetRuns()) == 0 {
			t.Errorf("chunk %d is %q with %d runs, want %q with runs", i, got, len(first.GetLayerSheets()[i].GetRuns()), want)
		}
	}
	second, rt := boardLayers(t, srv, snap, copper[0], copper[1])
	if got := sources(rt, "packedboardread"); got["memory"] != 1 || got["built"] != 0 {
		t.Errorf("a kept layer and a new one came from %v, want the kept layers from memory", got)
	}
	if got := sources(rt, "packedboardkeys"); got["memory"] != 1 || got["built"] != 0 {
		t.Errorf("a kept layer's keys and a new one's came from %v, want the kept keys from memory", got)
	}
	if len(second.GetLayerSheets()) != 2 || second.GetLayerSheets()[1].GetLayer() != copper[1] {
		t.Errorf("the second request answered %d chunks, want %s's among two", len(second.GetLayerSheets()), copper[1])
	}
}

// A second packed highlight on the board resolves against the kept packed board, and does not pack
// the board again.
func TestASecondBoardHighlightDoesNotPackAgain(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	snap := snapAt(t, srv)
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL)
	whole, _ := boardLayers(t, srv, snap)
	keys := whole.GetPacked().GetKeyColumns()
	if keys == nil || len(keys.GetStrings()) < 2 {
		t.Fatal("the packed board has no keys to highlight")
	}
	spec := &webapi.HighlightSheetRequest{Snapshot: snap, Sheet: "board", Format: webapi.SheetFormat_SHEET_FORMAT_PACKED,
		Specs: []*geom.HighlightSpec{{Nets: []string{keys.GetStrings()[1]}, Components: []string{keys.GetStrings()[1]}}}}
	hl, rt := timed(t, c.HighlightSheet, spec)
	if got := sources(rt, "packedboard"); got["memory"] != 1 {
		t.Errorf("the first highlight's packed board came from %v, want memory", got)
	}
	if len(hl.GetPacked().GetGroups()) != 1 || len(hl.GetPacked().GetGroups()[0].GetPrimitives()) == 0 {
		t.Fatalf("the highlight lit nothing, so it proves nothing")
	}
	_, rt = timed(t, c.HighlightSheet, spec)
	if got := sources(rt, "packedboard"); got["memory"] != 1 {
		t.Errorf("the second highlight's packed board came from %v, want memory", got)
	}
	if got := sources(rt, "board"); len(got) != 0 {
		t.Errorf("the second highlight looked up the board (%v), so it packed the board again", got)
	}
}

// The kept layers go stale with their board. A worker over the same store restores them, and with
// the board's file edited it packs them again.
func TestAnEditedBoardPacksItsLayersAgain(t *testing.T) {
	store := &wasmhost.MemCache{}
	first := serving(t, gatewayEngine(t, store, "v1", withSums))
	c := webapiconnect.NewDesignViewServiceClient(first.Client(), first.URL)
	snap := snapAt(t, first)
	rows, _ := timed(t, c.GetSheet, &webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", LayersOnly: true})
	layers := []string{"(other)"}
	for _, r := range rows.GetBoardLayers() {
		layers = append(layers, r.GetName())
	}
	if len(layers) < 3 {
		t.Fatalf("the board has %d layers to ask for, want several", len(layers))
	}
	if _, rt := boardLayers(t, first, snap, layers...); sources(rt, "packedboardread")["built"] != 1 {
		t.Fatalf("the first layers came from %v, want them built", sources(rt, "packedboardread"))
	}
	same := serving(t, gatewayEngine(t, store, "v1", withSums))
	if _, rt := boardLayers(t, same, snapAt(t, same), layers...); sources(rt, "packedboardread")["store"] != 1 {
		t.Errorf("an unchanged board's layers came from %v, want the store", sources(rt, "packedboardread"))
	}
	edited := serving(t, gatewayEngine(t, store, "v1", func(f map[string][]byte) {
		f[gatewayBoard] = append(append([]byte{}, f[gatewayBoard]...), '\n')
		withSums(f)
	}))
	if _, rt := boardLayers(t, edited, snapAt(t, edited), layers...); sources(rt, "packedboardread")["built"] != 1 {
		t.Errorf("an edited board's layers came from %v, want them built", sources(rt, "packedboardread"))
	}
}

// first_layers answers the rows, the stack and the shown chunks in one answer (agni issue 2016), so
// a viewer opening a board makes one request. A layer the choice hides is not packed.
func TestFirstLayersAnswerRowsAndShownChunksAtOnce(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	snap := snapAt(t, srv)
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL)
	first := func(f *webapi.FirstLayers) (*webapi.GetSheetResponse, *webapi.RequestTiming) {
		return timed(t, c.GetSheet, &webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", Format: webapi.SheetFormat_SHEET_FORMAT_PACKED, FirstLayers: f})
	}
	resp, _ := first(&webapi.FirstLayers{})
	if len(resp.GetBoardLayers()) == 0 || resp.GetPacked() != nil || len(resp.GetLayerSheets()) == 0 {
		t.Fatalf("first_layers answered %d rows, packed %v and %d chunks, want rows and chunks", len(resp.GetBoardLayers()), resp.GetPacked() != nil, len(resp.GetLayerSheets()))
	}
	// own lists the rows that hold their own chunk and draw something.
	var own []string
	for _, r := range resp.GetBoardLayers() {
		switch r.GetKind() {
		case "pours", "zones", "edge":
		default:
			own = append(own, r.GetName())
		}
	}
	if len(own) < 2 {
		t.Fatalf("the board has %d rows of its own, want two", len(own))
	}
	got := map[string]bool{}
	for _, s := range resp.GetLayerSheets() {
		got[s.GetLayer()] = true
	}
	byDefault := 0
	for _, r := range resp.GetBoardLayers() {
		if r.GetHiddenByDefault() {
			byDefault++
		}
	}
	if byDefault == 0 {
		t.Fatal("no row is hidden by default, so the default answer proves nothing")
	}
	for _, r := range resp.GetBoardLayers() {
		if l := r.GetName(); slices.Contains(own, l) && !r.GetHiddenByDefault() && !got[l] {
			t.Errorf("the default answer has no %s chunk, from %v", l, got)
		}
		if r.GetHiddenByDefault() && got[r.GetName()] {
			t.Errorf("the default answer sent %s, which opens hidden", r.GetName())
		}
	}
	// A choice that hides a row the default showed, and shows the rows the default hid, packs nothing,
	// since the first answer packed every layer.
	var shown, hiddenFirst []string
	for _, r := range resp.GetBoardLayers() {
		if !slices.Contains(own, r.GetName()) {
			continue
		}
		if r.GetHiddenByDefault() {
			hiddenFirst = append(hiddenFirst, r.GetName())
		} else {
			shown = append(shown, r.GetName())
		}
	}
	drop := shown[len(shown)-1]
	resp, rt := first(&webapi.FirstLayers{Chosen: true, Hidden: []string{drop}})
	for _, s := range resp.GetLayerSheets() {
		if s.GetLayer() == drop {
			t.Errorf("a choice hiding %s still sent its chunk", drop)
		}
	}
	if got := sources(rt, "packedboardread"); got["memory"] != 1 || got["built"] != 0 {
		t.Errorf("the second open's chunks came from %v, want memory", got)
	}
	for _, l := range hiddenFirst {
		if !slices.ContainsFunc(resp.GetLayerSheets(), func(c *geom.PackedSheet) bool { return c.GetLayer() == l }) {
			t.Errorf("the second open shows %s and sent no chunk for it", l)
		}
	}
}

// A board's chunks take one place in the design cache, whatever the number of layers (agni issue
// 2016). The cache keeps a count of entries, and an entry per layer pushed the drawing out of it, so a
// reload read the schematic's geometry again.
func TestABoardsLayersLeaveTheDrawingInTheCache(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	snap := snapAt(t, srv)
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL)
	timed(t, c.GetSummary, &webapi.GetSummaryRequest{Snapshot: snap})
	resp, _ := timed(t, c.GetSheet, &webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", Format: webapi.SheetFormat_SHEET_FORMAT_PACKED, FirstLayers: &webapi.FirstLayers{}})
	var every []string
	for _, r := range resp.GetBoardLayers() {
		every = append(every, r.GetName())
	}
	boardLayers(t, srv, snap, every...)
	_, rt := timed(t, c.GetSummary, &webapi.GetSummaryRequest{Snapshot: snap})
	if got := sources(rt, "geometry"); got["memory"] == 0 || got["built"] != 0 {
		t.Errorf("the drawing came from %v after the board's layers, want memory", got)
	}
}
