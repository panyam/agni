package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
)

// jetsonPartsService serves the Jetson cut's board through a caching loader, as boardreads_test does.
func jetsonPartsService(t *testing.T) (*DesignViewService, string) {
	t.Helper()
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
	svc := NewDesignViewService(NewCachingLoader(host, NewDesignCache(100)), noNative{}, render.DefaultStyle, nil)
	return svc, schematicWithBoard(t, svc)
}

// openPart reads a part through OpenBoardPart, checks its bytes against its ref, and decodes it as the
// type the ref names.
func openPart(t *testing.T, svc *DesignViewService, ref *webapi.PartRef) proto.Message {
	t.Helper()
	rc, n, err := svc.OpenBoardPart(context.Background(), ref.GetKey())
	if err != nil {
		t.Fatalf("open %s part %s: %v", ref.GetType(), ref.GetKey(), err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(b)) != n || n != ref.GetSize() {
		t.Errorf("%s part: read %d bytes, Open said %d, the ref says %d", ref.GetType(), len(b), n, ref.GetSize())
	}
	if partKey(b) != ref.GetKey() {
		t.Errorf("%s part: bytes hash to %s, want its key %s", ref.GetType(), partKey(b), ref.GetKey())
	}
	mt, err := protoregistry.GlobalTypes.FindMessageByName(protoreflect.FullName(ref.GetType()))
	if err != nil {
		t.Fatalf("part type %q: %v", ref.GetType(), err)
	}
	m := mt.New().Interface()
	if err := proto.Unmarshal(b, m); err != nil {
		t.Fatalf("decode %s part: %v", ref.GetType(), err)
	}
	return m
}

// A board's parts hold what GetBoardLayers, GetBoardKeys and GetBoardFeatures answer for the same
// board, part for part (agni issue 2196), so a client can move to the parts with no change in what it
// draws or measures.
func TestBoardPartsHoldWhatTheBoardRpcsAnswer(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	ctx := context.Background()
	// GetBoardParts goes first, so the keys it hands out must open the other reads on their own.
	resp, err := svc.GetBoardParts(ctx, &webapi.GetBoardPartsRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: resp.GetCatalog().GetGeometryKey()}); err != nil {
		t.Fatalf("GetBoardLayers by the parts catalog's geometry_key: %v", err)
	}
	if _, err := svc.GetBoardKeys(ctx, &webapi.GetBoardKeysRequest{KeysKey: resp.GetCatalog().GetKeysKey()}); err != nil {
		t.Fatalf("GetBoardKeys by the parts catalog's keys_key: %v", err)
	}
	old, err := svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	cat := resp.GetCatalog()
	if cat.GetGeometryKey() != old.GetGeometryKey() || cat.GetKeysKey() != old.GetKeysKey() {
		t.Errorf("catalog keys = %s, %s; want GetBoardCatalog's %s, %s", cat.GetGeometryKey(), cat.GetKeysKey(), old.GetGeometryKey(), old.GetKeysKey())
	}
	if !proto.Equal(&webapi.GetBoardCatalogResponse{BoardLayers: cat.GetBoardLayers()}, &webapi.GetBoardCatalogResponse{BoardLayers: old.GetBoardLayers()}) {
		t.Error("the catalog's rows differ from GetBoardCatalog's")
	}

	chunks, features := 0, 0
	for _, lp := range cat.GetLayers() {
		name := lp.GetLayer()
		if lp.GetGeometry() != nil {
			chunks++
			layers, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{name}})
			if err != nil {
				t.Fatal(err)
			}
			if got := openPart(t, svc, lp.GetGeometry()); len(layers.GetLayerSheets()) != 1 || !proto.Equal(got, layers.GetLayerSheets()[0]) {
				t.Errorf("%s: the geometry part differs from GetBoardLayers' chunk", name)
			}
			if !proto.Equal(lp.GetStats(), old.GetLayerStats()[name]) {
				t.Errorf("%s: stats = %v, want GetBoardCatalog's %v", name, lp.GetStats(), old.GetLayerStats()[name])
			}
			keys, err := svc.GetBoardKeys(ctx, &webapi.GetBoardKeysRequest{KeysKey: cat.GetKeysKey(), Layers: []string{name}})
			if err != nil {
				t.Fatal(err)
			}
			if got := openPart(t, svc, lp.GetKeys()); len(keys.GetLayerKeys()) != 1 || !proto.Equal(got, keys.GetLayerKeys()[0]) {
				t.Errorf("%s: the keys part differs from GetBoardKeys' answer", name)
			}
		}
		if lp.GetFeatures() != nil {
			features++
			f, err := svc.GetBoardFeatures(ctx, &webapi.GetBoardFeaturesRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{name}})
			if err != nil {
				t.Fatal(err)
			}
			got := openPart(t, svc, lp.GetFeatures()).(*webapi.BoardFeatureSet)
			if got.GetLayer() != name || !proto.Equal(&webapi.GetBoardFeaturesResponse{Features: got.GetFeatures()}, &webapi.GetBoardFeaturesResponse{Features: f.GetFeatures()}) {
				t.Errorf("%s: the features part differs from GetBoardFeatures' %d features", name, len(f.GetFeatures()))
			}
		}
	}
	if chunks != len(old.GetLayerStats()) || chunks < 10 {
		t.Errorf("the catalog has %d geometry parts, want one per GetBoardCatalog chunk (%d)", chunks, len(old.GetLayerStats()))
	}
	if features < 2 {
		t.Errorf("the catalog has %d features parts, want one per copper layer", features)
	}

	all, err := svc.GetBoardFeatures(ctx, &webapi.GetBoardFeaturesRequest{GeometryKey: cat.GetGeometryKey(), Parts: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := openPart(t, svc, cat.GetOutline()).(*webapi.BoardOutline); len(got.GetPaths()) == 0 || !proto.Equal(&webapi.GetBoardFeaturesResponse{Outline: got.GetPaths()}, &webapi.GetBoardFeaturesResponse{Outline: all.GetOutline()}) {
		t.Errorf("the outline part has %d paths and differs from GetBoardFeatures' %d", len(got.GetPaths()), len(all.GetOutline()))
	}
	if got := openPart(t, svc, cat.GetFootprints()).(*webapi.BoardFootprints); len(got.GetParts()) < 10 || !proto.Equal(&webapi.GetBoardFeaturesResponse{Parts: got.GetParts()}, &webapi.GetBoardFeaturesResponse{Parts: all.GetParts()}) {
		t.Errorf("the footprints part has %d parts and differs from GetBoardFeatures' %d", len(got.GetParts()), len(all.GetParts()))
	}
	if cat.GetUnitsPerMm() != all.GetUnitsPerMm() || cat.GetUnitsPerMm() <= 0 {
		t.Errorf("units_per_mm = %v, want GetBoardFeatures' %v", cat.GetUnitsPerMm(), all.GetUnitsPerMm())
	}

	stack, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), StackData: true})
	if err != nil {
		t.Fatal(err)
	}
	if stack.GetStackData() == nil || cat.GetStack() == nil {
		t.Fatalf("the Jetson cut states a stack: GetBoardLayers' stack is %v and the catalog's part %v", stack.GetStackData() != nil, cat.GetStack())
	}
	if !proto.Equal(openPart(t, svc, cat.GetStack()), stack.GetStackData()) {
		t.Error("the stack part differs from GetBoardLayers' stack_data")
	}
	stackKeys, err := svc.GetBoardKeys(ctx, &webapi.GetBoardKeysRequest{KeysKey: cat.GetKeysKey(), Stack: true})
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(openPart(t, svc, cat.GetStackKeys()), stackKeys.GetStackKeys()) {
		t.Error("the stack keys part differs from GetBoardKeys' stack_keys")
	}
}

// A part the store dropped is built again from the snapshot that listed it, so a store may drop any
// part at any time (agni issue 2196).
func TestABoardPartTheStoreDroppedIsBuiltAgain(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	store := NewMemoryPartStore(1)
	svc.WithParts(store)
	ctx := context.Background()
	resp, err := svc.GetBoardParts(ctx, &webapi.GetBoardPartsRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	first := resp.GetCatalog().GetLayers()[0].GetGeometry()
	if _, _, err := store.Open(ctx, first.GetKey()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a one-byte store still holds the first part (err %v), so nothing was dropped", err)
	}
	if got := openPart(t, svc, first).(*geom.PackedSheet); got.GetLayer() != resp.GetCatalog().GetLayers()[0].GetLayer() {
		t.Errorf("the rebuilt part draws %q, want %q", got.GetLayer(), resp.GetCatalog().GetLayers()[0].GetLayer())
	}
}

// Only a key GetBoardParts handed out opens, as only a geometry_key GetBoardCatalog handed out opens
// GetBoardLayers.
func TestABoardPartKeyNeverHandedOutIsNotFound(t *testing.T) {
	svc, _ := jetsonPartsService(t)
	_, _, err := svc.OpenBoardPart(context.Background(), strings.Repeat("ab", 32))
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("OpenBoardPart(unknown key) = %v, want ErrNotFound", err)
	}
}

// The memory store drops its oldest parts past its bound, and keeps one copy of a part put twice.
func TestTheMemoryPartStoreDropsItsOldestPartsPastItsBound(t *testing.T) {
	ctx := context.Background()
	m := NewMemoryPartStore(10)
	put := func(s string) string {
		k, err := m.Put(ctx, strings.NewReader(s))
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	a := put("aaaa")
	if again := put("aaaa"); again != a || m.Held() != 4 {
		t.Fatalf("putting a part twice: key %s then %s, held %d; want one key and 4 bytes", a, again, m.Held())
	}
	b := put("bbbb")
	c := put("cccc")
	if _, _, err := m.Open(ctx, a); !errors.Is(err, ErrNotFound) {
		t.Errorf("the oldest part is still held past the bound (err %v)", err)
	}
	for _, k := range []string{b, c} {
		if _, _, err := m.Open(ctx, k); err != nil {
			t.Errorf("a newer part %s was dropped: %v", k, err)
		}
	}
	if m.Held() != 8 {
		t.Errorf("held = %d, want 8", m.Held())
	}
}
