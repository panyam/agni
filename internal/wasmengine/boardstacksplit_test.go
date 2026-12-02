package wasmengine

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/fshost"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/goapplib/wasmhost"
	"google.golang.org/protobuf/proto"
)

// The tests here cover a board's rows and stack split into what the board file reads and what the
// schematic adds (agni issue 2051). The gateway's board states no stack, so they read the Jetson cut,
// which states one and drills vias on the nets its schematic labels.

// jetsonCutEngine is an engine over the Jetson cut alone, with edit applied to its files.
func jetsonCutEngine(t *testing.T, store *wasmhost.MemCache, edit func(map[string][]byte)) *Engine {
	t.Helper()
	files := readTree(t, filepath.Join("..", "..", "examples", "cross-probe-project", "boards", "jetson-cut"))
	var kept []string
	for _, line := range strings.Split(string(files["design.yaml"]), "\n") {
		if !strings.HasPrefix(line, "extends:") {
			kept = append(kept, line)
		}
	}
	files["design.yaml"] = []byte(strings.Join(kept, "\n"))
	if edit != nil {
		edit(files)
	}
	withSums(files)
	eng, err := NewWith(Options{Store: store, Version: "v1"}, fshost.Mount{Name: "m", FS: fshost.MemFS(files)})
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

// renameFTDI renames the FTDI_3V3 label in the cut's schematic alone. The board still names the net
// "/USB Debug, PD/FTDI_3V3", and five of its vias drill on it.
func renameFTDI(f map[string][]byte) {
	const sheet = "usb_debug_pd.kicad_sch"
	f[sheet] = []byte(strings.ReplaceAll(string(f[sheet]), `(label "FTDI_3V3"`, `(label "FTDI_3V3_RENAMED"`))
}

// A schematic-only edit keeps the board's rows and its stack as the file reads, and rebuilds only what
// the schematic adds to the stack (agni issue 2051). A worker over the same store restores the rows
// and the stack rather than building them, and GetBoardKeys answers the stack's keys alone, small
// next to the stack. Put back together, the two halves are the stack the joined board draws, as the
// whole packed board answers it.
func TestASchematicEditKeepsTheBoardsRowsAndStack(t *testing.T) {
	store := &wasmhost.MemCache{}
	first := serving(t, jetsonCutEngine(t, store, nil))
	before := catalog(t, webapiconnect.NewDesignViewServiceClient(first.Client(), first.URL), snapAt(t, first))
	edited := serving(t, jetsonCutEngine(t, store, renameFTDI))
	snap := snapAt(t, edited)
	c := webapiconnect.NewDesignViewServiceClient(edited.Client(), edited.URL)
	after, rt := timed(t, c.GetBoardCatalog, &webapi.GetBoardCatalogRequest{Snapshot: snap})
	if got := sources(rt, "packedboardrows"); got["store"] != 1 || got["built"] != 0 {
		t.Errorf("after a schematic edit the board's rows and stack came from %v, want the store", got)
	}
	if got := sources(rt, "packedboardstackkeys"); got["built"] != 1 {
		t.Errorf("after a schematic edit the stack's keys came from %v, want them built", got)
	}
	if after.GetGeometryKey() != before.GetGeometryKey() {
		t.Errorf("a schematic edit changed the geometry key from %s to %s", before.GetGeometryKey(), after.GetGeometryKey())
	}
	if after.GetKeysKey() == before.GetKeysKey() {
		t.Fatalf("a renamed label left the keys key at %s, so this proves nothing", after.GetKeysKey())
	}

	layers := []string{"(other)"}
	for _, r := range after.GetBoardLayers() {
		layers = append(layers, r.GetName())
	}
	geometry, err := c.GetBoardLayers(context.Background(), connect.NewRequest(&webapi.GetBoardLayersRequest{GeometryKey: after.GetGeometryKey(), Layers: layers, StackData: true}))
	if err != nil {
		t.Fatal(err)
	}
	keys, err := c.GetBoardKeys(context.Background(), connect.NewRequest(&webapi.GetBoardKeysRequest{KeysKey: after.GetKeysKey(), Layers: layers, Stack: true}))
	if err != nil {
		t.Fatal(err)
	}
	data, stackKeys := geometry.Msg.GetStackData(), keys.Msg.GetStackKeys()
	if data == nil || stackKeys == nil {
		t.Fatalf("the layers answered stack data %v and the keys stack keys %v, want both", data != nil, stackKeys != nil)
	}
	if keys.Msg.GetBoardStack() != nil {
		t.Errorf("the keys answer carries the stack's board data, %d bytes", proto.Size(keys.Msg.GetBoardStack()))
	}
	if len(stackKeys.GetBodies()) != len(data.GetBodies()) || len(stackKeys.GetDrills()) != len(data.GetDrills()) {
		t.Errorf("the stack keys hold %d bodies and %d spans, want the stack's %d and %d", len(stackKeys.GetBodies()), len(stackKeys.GetDrills()), len(data.GetBodies()), len(data.GetDrills()))
	}
	if ks, ds := proto.Size(stackKeys), proto.Size(data); ks*4 > ds {
		t.Errorf("the stack keys are %d bytes against the stack's %d, want under a quarter", ks, ds)
	}
	t.Logf("stack data %d bytes, stack keys %d bytes", proto.Size(data), proto.Size(stackKeys))
	var renamed, asRead []string
	for i, sp := range data.GetDrills() {
		asRead = append(asRead, sp.GetNet()...)
		if i < len(stackKeys.GetDrills()) {
			renamed = append(renamed, stackKeys.GetDrills()[i].GetNet()...)
		}
	}
	if !slices.Contains(asRead, "/USB Debug, PD/FTDI_3V3") || !slices.ContainsFunc(renamed, func(n string) bool { return strings.HasSuffix(n, "FTDI_3V3_RENAMED") }) {
		t.Errorf("the stack data drills FTDI_3V3 %v and the keys rename it %v, want the board's name in the data and the schematic's in the keys",
			slices.Contains(asRead, "/USB Debug, PD/FTDI_3V3"), slices.ContainsFunc(renamed, func(n string) bool { return strings.HasSuffix(n, "FTDI_3V3_RENAMED") }))
	}
	classed := 0
	for i, b := range data.GetBodies() {
		if b.GetPartClass() != "" {
			t.Errorf("body %s carries class %q in the stack data", b.GetRefDes(), b.GetPartClass())
			break
		}
		if i < len(stackKeys.GetBodies()) && stackKeys.GetBodies()[i].GetPartClass() != "" {
			classed++
		}
	}
	if classed == 0 {
		t.Fatal("no body takes a class from the design, so the join proves nothing")
	}

	joined := render.JoinStack(data, stackKeys)
	whole, err := c.GetSheet(context.Background(), connect.NewRequest(&webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", Format: webapi.SheetFormat_SHEET_FORMAT_PACKED}))
	if err != nil {
		t.Fatal(err)
	}
	firstLayers, err := c.GetSheet(context.Background(), connect.NewRequest(&webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", Format: webapi.SheetFormat_SHEET_FORMAT_PACKED, FirstLayers: &webapi.FirstLayers{Chosen: true}}))
	if err != nil {
		t.Fatal(err)
	}
	rowsOnly, err := c.GetSheet(context.Background(), connect.NewRequest(&webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", LayersOnly: true}))
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(joined, whole.Msg.GetBoardStack()) {
		t.Errorf("the stack put together from its halves differs from the whole packed board's")
	}
	for name, resp := range map[string]*webapi.GetSheetResponse{"first_layers": firstLayers.Msg, "layers_only": rowsOnly.Msg} {
		if !proto.Equal(resp.GetBoardStack(), whole.Msg.GetBoardStack()) {
			t.Errorf("%s answered a stack that differs from the whole packed board's", name)
		}
		if !rowsEqual(resp.GetBoardLayers(), whole.Msg.GetBoardLayers()) || !rowsEqual(after.GetBoardLayers(), whole.Msg.GetBoardLayers()) {
			t.Errorf("%s or the catalog answered rows that differ from the whole packed board's", name)
		}
	}
	keyed := map[string]*geom.PackedKeys{}
	for _, lk := range keys.Msg.GetLayerKeys() {
		keyed[lk.GetLayer()] = lk.GetKeys()
	}
	byLayer := map[string]*geom.PackedSheet{}
	for _, ch := range geometry.Msg.GetLayerSheets() {
		merged := proto.Clone(ch).(*geom.PackedSheet)
		merged.KeyColumns = keyed[ch.GetLayer()]
		byLayer[ch.GetLayer()] = merged
	}
	if len(firstLayers.Msg.GetLayerSheets()) == 0 {
		t.Fatal("first_layers answered no chunks")
	}
	for _, ch := range firstLayers.Msg.GetLayerSheets() {
		if !proto.Equal(ch, byLayer[ch.GetLayer()]) {
			t.Errorf("first_layers' chunk %s differs from its two halves put together", ch.GetLayer())
		}
	}
}

func rowsEqual(a, b []*geom.BoardLayerRow) bool {
	return slices.EqualFunc(a, b, func(x, y *geom.BoardLayerRow) bool { return proto.Equal(x, y) })
}
