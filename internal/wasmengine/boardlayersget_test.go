package wasmengine

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/goapplib/wasmhost"
	"google.golang.org/protobuf/proto"
)

// The tests here cover a board's geometry and keys asked for by their content keys over a GET (agni
// issues 2044 and 2048).

func catalog(t *testing.T, c webapiconnect.DesignViewServiceClient, snap string) *webapi.GetBoardCatalogResponse {
	t.Helper()
	resp, err := c.GetBoardCatalog(context.Background(), &webapi.GetBoardCatalogRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// renameCANH renames the CAN-high net in the gateway's netlist alone. The board still names it
// CAN1_CANH, so the board's net takes the schematic's new name through viewRenames.
func renameCANH(f map[string][]byte) {
	f["gateway.edn"] = []byte(strings.ReplaceAll(string(f["gateway.edn"]), "CAN1_CANH", "CAN1_HIGH"))
}

// The keys name content: the same files give the same keys under another engine and another
// snapshot, and an edited board gives another geometry key.
func TestABoardsKeysNameItsContent(t *testing.T) {
	first := serving(t, gatewayEngine(t, &wasmhost.MemCache{}, "v1", nil))
	c1 := webapiconnect.NewDesignViewServiceClient(first.Client(), first.URL)
	a := catalog(t, c1, snapAt(t, first))
	if len(a.GetGeometryKey()) != 64 || len(a.GetKeysKey()) != 64 || len(a.GetBoardLayers()) == 0 {
		t.Fatalf("the catalog answered keys %q and %q and %d rows, want two SHA-256s and rows", a.GetGeometryKey(), a.GetKeysKey(), len(a.GetBoardLayers()))
	}
	if b := catalog(t, c1, snapAt(t, first)); b.GetGeometryKey() != a.GetGeometryKey() || b.GetKeysKey() != a.GetKeysKey() {
		t.Errorf("a second snapshot of the same board has keys %s and %s, want %s and %s", b.GetGeometryKey(), b.GetKeysKey(), a.GetGeometryKey(), a.GetKeysKey())
	}
	same := serving(t, gatewayEngine(t, nil, "", nil))
	if b := catalog(t, webapiconnect.NewDesignViewServiceClient(same.Client(), same.URL), snapAt(t, same)); b.GetGeometryKey() != a.GetGeometryKey() || b.GetKeysKey() != a.GetKeysKey() {
		t.Errorf("another engine over the same files has other keys")
	}
	edited := serving(t, gatewayEngine(t, nil, "", func(f map[string][]byte) {
		b := string(f[gatewayBoard])
		end := strings.LastIndex(b, ")")
		f[gatewayBoard] = []byte(b[:end] + "(gr_line (start 1 1) (end 9 9) (layer \"F.SilkS\") (width 0.2))\n" + b[end:])
	}))
	if b := catalog(t, webapiconnect.NewDesignViewServiceClient(edited.Client(), edited.URL), snapAt(t, edited)); b.GetGeometryKey() == a.GetGeometryKey() {
		t.Errorf("a board with another silk line has the same geometry key %s", b.GetGeometryKey())
	}
}

// A schematic-only edit keeps the board's geometry and changes its keys (agni issue 2048). A worker
// over the same store restores the geometry rather than packing the board again, builds only the
// keys, and hands out the same geometry key, so a browser's cached geometry still answers.
func TestASchematicEditKeepsTheBoardsGeometry(t *testing.T) {
	store := &wasmhost.MemCache{}
	first := serving(t, gatewayEngine(t, store, "v1", withSums))
	before := catalog(t, webapiconnect.NewDesignViewServiceClient(first.Client(), first.URL), snapAt(t, first))
	edited := serving(t, gatewayEngine(t, store, "v1", func(f map[string][]byte) {
		renameCANH(f)
		withSums(f)
	}))
	c := webapiconnect.NewDesignViewServiceClient(edited.Client(), edited.URL)
	after, rt := timed(t, c.GetBoardCatalog, &webapi.GetBoardCatalogRequest{Snapshot: snapAt(t, edited)})
	if got := sources(rt, "packedboardread"); got["store"] != 1 || got["built"] != 0 {
		t.Errorf("after a schematic edit the board's geometry came from %v, want the store", got)
	}
	if got := sources(rt, "packedboardkeys"); got["built"] != 1 {
		t.Errorf("after a schematic edit the board's keys came from %v, want them built", got)
	}
	if after.GetGeometryKey() != before.GetGeometryKey() {
		t.Errorf("a schematic edit changed the geometry key from %s to %s", before.GetGeometryKey(), after.GetGeometryKey())
	}
	if after.GetKeysKey() == before.GetKeysKey() {
		t.Fatalf("a renamed net left the keys key at %s, so this proves nothing", after.GetKeysKey())
	}
	var every []string
	for _, r := range after.GetBoardLayers() {
		every = append(every, r.GetName())
	}
	keys, err := c.GetBoardKeys(context.Background(), &webapi.GetBoardKeysRequest{KeysKey: after.GetKeysKey(), Layers: append([]string{"(other)"}, every...)})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, lk := range keys.GetLayerKeys() {
		names = append(names, lk.GetKeys().GetStrings()...)
	}
	if !slices.Contains(names, "CAN1_HIGH") || slices.Contains(names, "CAN1_CANH") {
		t.Errorf("the keys after the edit hold CAN1_HIGH %v and CAN1_CANH %v, want the schematic's name alone", slices.Contains(names, "CAN1_HIGH"), slices.Contains(names, "CAN1_CANH"))
	}
}

// GetBoardLayers and GetBoardKeys go as GETs naming a key alone, and mark the answer immutable. The
// layers carry no keys, and the keys answer them layer for layer. A key the host never handed out is
// not found, with nothing for a cache to keep.
func TestBoardLayersAndKeysAnswerByKeyOverAGet(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	snap := snapAt(t, srv)
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL, connect.WithHTTPGet())
	cat := catalog(t, c, snap)
	names := []string{"(other)", cat.GetBoardLayers()[0].GetName()}
	layersCtx, layersCall := connect.NewClientContext(context.Background())
	layers, err := c.GetBoardLayers(layersCtx, &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: names, StackData: true})
	if err != nil {
		t.Fatal(err)
	}
	keysCtx, keysCall := connect.NewClientContext(context.Background())
	keys, err := c.GetBoardKeys(keysCtx, &webapi.GetBoardKeysRequest{KeysKey: cat.GetKeysKey(), Layers: names, Stack: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(layers.GetLayerSheets()) == 0 || len(keys.GetLayerKeys()) != len(layers.GetLayerSheets()) {
		t.Fatalf("answered %d chunks and %d keys, want a key for each chunk", len(layers.GetLayerSheets()), len(keys.GetLayerKeys()))
	}
	for i, ch := range layers.GetLayerSheets() {
		if ch.GetKeyColumns() != nil {
			t.Errorf("chunk %s carries keys", ch.GetLayer())
		}
		if lk := keys.GetLayerKeys()[i]; lk.GetLayer() != ch.GetLayer() || len(lk.GetKeys().GetRecords()) == 0 {
			t.Errorf("keys %d are %q with %d bytes, want %q's", i, lk.GetLayer(), len(lk.GetKeys().GetRecords()), ch.GetLayer())
		}
	}
	rows, err := c.GetSheet(context.Background(), &webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", LayersOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if (layers.GetStackData() != nil) != (rows.GetBoardStack() != nil) || keys.GetBoardStack() != nil {
		t.Errorf("the layers answered stack data %v and the keys a stack %v, want the stack layers_only answers (%v) in the layers alone (agni issue 2051)",
			layers.GetStackData() != nil, keys.GetBoardStack() != nil, rows.GetBoardStack() != nil)
	}
	for name, h := range map[string]string{"layers": layersCall.ResponseHeader().Get("Cache-Control"), "keys": keysCall.ResponseHeader().Get("Cache-Control")} {
		if h != "private, max-age=31536000, immutable" {
			t.Errorf("the %s answer's Cache-Control is %q, want private and immutable", name, h)
		}
	}
	_, err = c.GetBoardKeys(context.Background(), &webapi.GetBoardKeysRequest{KeysKey: "0000", Layers: names})
	var ce *connect.Error
	if !errors.As(err, &ce) || ce.Code() != connect.CodeNotFound {
		t.Fatalf("a key never handed out answered %v, want NOT_FOUND", err)
	}
	if got := ce.Meta().Get("Cache-Control"); got != "" {
		t.Errorf("a refusal carried Cache-Control %q", got)
	}
}

// A host that never handed out a key does not hold it, so a second engine over the same files answers
// NOT_FOUND until its own catalog hands the key out, and then answers it.
func TestBoardLayersKeyIsHeldOnlyWhereItWasHandedOut(t *testing.T) {
	first := serving(t, gatewayEngine(t, nil, "", nil))
	key := catalog(t, webapiconnect.NewDesignViewServiceClient(first.Client(), first.URL), snapAt(t, first)).GetGeometryKey()
	second := serving(t, gatewayEngine(t, nil, "", nil))
	c := webapiconnect.NewDesignViewServiceClient(second.Client(), second.URL, connect.WithHTTPGet())
	req := func() error {
		_, err := c.GetBoardLayers(context.Background(), &webapi.GetBoardLayersRequest{GeometryKey: key, Layers: []string{"(other)"}})
		return err
	}
	if err := req(); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("a key the second engine never handed out answered %v, want NOT_FOUND", err)
	}
	if again := catalog(t, webapiconnect.NewDesignViewServiceClient(second.Client(), second.URL), snapAt(t, second)).GetGeometryKey(); again != key {
		t.Fatalf("the second engine's catalog named %s, want the same key %s", again, key)
	}
	if err := req(); err != nil {
		t.Errorf("after its catalog the second engine answered %v", err)
	}
}

// GetBoardFeatures answers a board's copper features and its outline by the geometry's key, over a
// cacheable GET, for the measuring tool (agni issue 2027).
func TestBoardFeaturesAnswerByTheGeometrysKey(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL, connect.WithHTTPGet())
	cat := catalog(t, c, snapAt(t, srv))
	ctx, call := connect.NewClientContext(context.Background())
	resp, err := c.GetBoardFeatures(ctx, &webapi.GetBoardFeaturesRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{"F.Cu", "Through"}})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, f := range resp.GetFeatures() {
		if f.GetLayer() != "F.Cu" && f.GetLayer() != "Through" {
			t.Errorf("a feature on %q, which the request did not name", f.GetLayer())
		}
		kinds[f.GetKind().String()]++
	}
	if kinds["KIND_TRACK"] == 0 || kinds["KIND_PAD"] == 0 {
		t.Errorf("features by kind %v, want tracks and pads", kinds)
	}
	if len(resp.GetOutline()) == 0 || resp.GetUnitsPerMm() != 1e6 {
		t.Errorf("outline %d paths at %g units per mm, want the outline in KiCad's nanometres", len(resp.GetOutline()), resp.GetUnitsPerMm())
	}
	if got := call.ResponseHeader().Get("Cache-Control"); got != "private, max-age=31536000, immutable" {
		t.Errorf("Cache-Control %q, want private and immutable", got)
	}
}

// The catalog counts each chunk as GetBoardLayers answers it, so a reader sees which layer makes a
// board's answer large before asking for it (agni issue 2038).
func TestTheCatalogCountsEachLayersChunk(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL, connect.WithHTTPGet())
	cat := catalog(t, c, snapAt(t, srv))
	stats := cat.GetLayerStats()
	var names []string
	for name := range stats {
		names = append(names, name)
	}
	slices.Sort(names)
	if len(names) < 2 {
		t.Fatalf("the catalog counted chunks %v, want each row's chunk", names)
	}
	layers, err := c.GetBoardLayers(context.Background(), &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: names})
	if err != nil {
		t.Fatal(err)
	}
	if len(layers.GetLayerSheets()) != len(names) {
		t.Fatalf("GetBoardLayers answered %d chunks for %d counted", len(layers.GetLayerSheets()), len(names))
	}
	for _, ch := range layers.GetLayerSheets() {
		st := stats[ch.GetLayer()]
		if want := int64(proto.Size(ch)); st.GetBytes() != want || want == 0 {
			t.Errorf("%s: counted %d bytes, GetBoardLayers sent %d", ch.GetLayer(), st.GetBytes(), want)
		}
		if want := int64(len(ch.GetVertices()) / 8); st.GetVertices() != want {
			t.Errorf("%s: counted %d vertices, want %d", ch.GetLayer(), st.GetVertices(), want)
		}
	}
	for _, r := range cat.GetBoardLayers() {
		if (r.GetKind() == "pours" || r.GetKind() == "zones") && stats[r.GetName()] != nil {
			t.Errorf("row %s has no chunk of its own, but the catalog counts one", r.GetName())
		}
	}
}
