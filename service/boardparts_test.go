package service

import (
	"bytes"
	"context"
	"errors"
	"github.com/panyam/agni/core/check"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/andybalholm/brotli"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	goapplibpb "github.com/panyam/goapplib/gen/go/goapplib/v1"
	"github.com/panyam/goapplib/storage/blobs"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
)

// boardKind asks GetParts for the board's catalog.
var boardKind = &webapi.GetPartsRequest_Board{Board: &webapi.BoardPartsKind{}}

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

// openPart reads a part from the service's store, checks its bytes against its ref, and decodes it
// as the type the ref names.
func openPart(t *testing.T, svc *DesignViewService, ref *webapi.PartRef) proto.Message {
	t.Helper()
	ctx := context.Background()
	n, err := svc.Parts().Stat(ctx, blobs.Hash(ref.GetHash()))
	if err != nil {
		t.Fatalf("stat %s part %s: %v", ref.GetType(), ref.GetHash(), err)
	}
	rc, err := svc.Parts().Open(ctx, blobs.Hash(ref.GetHash()))
	if err != nil {
		t.Fatalf("open %s part %s: %v", ref.GetType(), ref.GetHash(), err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(b)) != n || n != ref.GetSize() {
		t.Errorf("%s part: read %d bytes, Stat said %d, the ref says %d", ref.GetType(), len(b), n, ref.GetSize())
	}
	if len(ref.GetEncodings()) > 0 {
		br, _, err := svc.Parts().OpenEncoded(ctx, blobs.Hash(ref.GetHash()), "br")
		if err != nil {
			t.Fatalf("%s part lists br, but its copy won't open: %v", ref.GetType(), err)
		}
		plain, err := io.ReadAll(brotli.NewReader(br))
		br.Close()
		if err != nil || !bytes.Equal(plain, b) {
			t.Errorf("%s part: its br copy decodes to %d bytes (%v), want its %d bytes", ref.GetType(), len(plain), err, len(b))
		}
	} else if len(b) >= partEncodeMin {
		t.Errorf("%s part of %d bytes lists no br copy", ref.GetType(), len(b))
	}
	if partKey(b) != ref.GetHash() {
		t.Errorf("%s part: bytes hash to %s, want its key %s", ref.GetType(), partKey(b), ref.GetHash())
	}
	mt, err := protoregistry.GlobalTypes.FindMessageByName(protoreflect.FullName(partMessage(ref)))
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
	// GetParts goes first, so the keys it hands out must open the other reads on their own.
	resp, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: resp.GetBoard().GetGeometryKey()}); err != nil {
		t.Fatalf("GetBoardLayers by the parts catalog's geometry_key: %v", err)
	}
	if _, err := svc.GetBoardKeys(ctx, &webapi.GetBoardKeysRequest{KeysKey: resp.GetBoard().GetKeysKey()}); err != nil {
		t.Fatalf("GetBoardKeys by the parts catalog's keys_key: %v", err)
	}
	old, err := svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	cat := resp.GetBoard()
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

// A part the store lost is put back from the snapshot that listed it: by GetParts before it
// hands the catalog out, and by a board rpc that reads it (agni issue 2237). So a catalog the
// persistent tier restored still serves after its store's folder has gone.
func TestABoardPartTheStoreLostIsPutBack(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	store := blobs.NewMemory()
	svc.WithParts(store).ServeFromParts(true)
	ctx := context.Background()
	lose := func() {
		t.Helper()
		store.Later(time.Hour)
		if n, err := store.Sweep(ctx, 0); err != nil || n == 0 || store.Count() != 0 {
			t.Fatalf("sweeping the store removed %d parts (%v) and left %d; want it emptied", n, err, store.Count())
		}
	}
	resp, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	refs := catalogRefs(resp.GetBoard())
	lose()
	if _, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind}); err != nil {
		t.Fatal(err)
	}
	for _, ref := range refs {
		if ok, _ := store.Has(ctx, blobs.Hash(ref.GetHash())); !ok {
			t.Errorf("GetParts left the lost %s part %s out of the store", partMessage(ref), ref.GetHash())
		}
	}
	lose()
	first := resp.GetBoard().GetLayers()[0]
	layers, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: resp.GetBoard().GetGeometryKey(), Layers: []string{first.GetLayer()}})
	if err != nil {
		t.Fatal(err)
	}
	if len(layers.GetLayerSheets()) != 1 || layers.GetLayerSheets()[0].GetLayer() != first.GetLayer() {
		t.Errorf("GetBoardLayers over a lost part answered %d chunks, want %s", len(layers.GetLayerSheets()), first.GetLayer())
	}
}

// Under WithPartTokens, GetParts hands out a token for each part that blobs.CheckToken takes
// for that part alone, so the host's blobs.AllowToken lets only a caller it answered fetch a part
// (agni issue 2237). With no key it hands out none.
func TestGetPartsHandsOutATokenForEachPart(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	ctx := context.Background()
	resp, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetTokens()) != 0 {
		t.Fatalf("with no key, GetParts handed out %d tokens, want none", len(resp.GetTokens()))
	}
	key := []byte("a key of sixteen bytes or more")
	svc.WithPartTokens(key, time.Hour)
	resp, err = svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	refs := catalogRefs(resp.GetBoard())
	if len(refs) < 10 || len(resp.GetTokens()) != len(refs) {
		t.Fatalf("GetParts handed out %d tokens for %d parts, want one each, and at least ten parts", len(resp.GetTokens()), len(refs))
	}
	again, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(again.GetTokens(), resp.GetTokens()) {
		t.Error("a second GetParts in the same window minted other tokens, so a part's URL changes and the browser's cache misses")
	}
	// A token is subject.expiry.mac, and the expiry falls on a half-hour, so every call in one
	// half-hour mints the same token.
	for _, tok := range resp.GetTokens() {
		parts := strings.Split(tok, ".")
		exp, err := strconv.ParseInt(parts[len(parts)-2], 10, 64)
		if err != nil || exp%1800 != 0 {
			t.Fatalf("a token expires at %d (%v); want a multiple of half the hour TTL", exp, err)
		}
	}
	now := time.Now()
	for i, ref := range refs {
		h := blobs.Hash(ref.GetHash())
		if _, err := blobs.CheckToken(key, h, resp.GetTokens()[ref.GetHash()], now); err != nil {
			t.Errorf("the token for %s part %s: %v", partMessage(ref), h, err)
		}
		other := refs[(i+1)%len(refs)].GetHash()
		if _, err := blobs.CheckToken(key, blobs.Hash(other), resp.GetTokens()[ref.GetHash()], now); err == nil && other != ref.GetHash() {
			t.Errorf("the token for %s also opens %s", h, other)
		}
		if _, err := blobs.CheckToken(key, h, resp.GetTokens()[ref.GetHash()], now.Add(2*time.Hour)); err == nil {
			t.Errorf("the token for %s still opens it past its hour", h)
		}
	}
}

// A service that serves from parts drops the board's packed entries from the cache once it has
// written the parts, and one that does not keeps them (agni issue 2237). The packed board is what
// held a large board's memory.
func TestServingFromPartsDropsThePackedBoard(t *testing.T) {
	for _, on := range []bool{false, true} {
		svc, snap := jetsonPartsService(t)
		svc.ServeFromParts(on)
		ctx := context.Background()
		cat, err := svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{"F.Cu"}}); err != nil {
			t.Fatal(err)
		}
		packed := 0
		for _, h := range svc.loader.(*CachingLoader).Cache().HeldByKind() {
			if slices.Contains(packedLayers, h.Kind) {
				packed += h.Entries
			}
		}
		if on && packed != 0 {
			t.Errorf("serving from parts, the cache still holds %d packed board entries after the first draw; want none", packed)
		}
		if !on && packed == 0 {
			t.Error("serving from the packed board, the cache holds none of it; the check above would pass for nothing")
		}
	}
}

// With ServeFromParts, GetBoardLayers, GetBoardKeys and GetBoardFeatures answer what they answer from
// the kept packed board, for the same requests (agni issue 2237). So `agni serve --board-parts` can be
// measured against the old path in one build with nothing else changed.
func TestTheBoardRpcsAnswerTheSameFromParts(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	ctx := context.Background()
	cat, err := svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, r := range cat.GetBoardLayers() {
		all = append(all, r.GetName())
	}
	if len(all) < 10 {
		t.Fatalf("the Jetson cut has %d rows, want its copper, silk and more", len(all))
	}
	sets := [][]string{all, {"F.Cu"}, {"B.Cu", "F.Cu", "B.Cu"}, {"no such layer", "Edge"}, {"Through"}, nil}
	type answers struct{ layers, keys, features []proto.Message }
	ask := func() answers {
		var a answers
		for _, layers := range sets {
			l, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: layers, StackData: true})
			if err != nil {
				t.Fatal(err)
			}
			k, err := svc.GetBoardKeys(ctx, &webapi.GetBoardKeysRequest{KeysKey: cat.GetKeysKey(), Layers: layers, Stack: true})
			if err != nil {
				t.Fatal(err)
			}
			f, err := svc.GetBoardFeatures(ctx, &webapi.GetBoardFeaturesRequest{GeometryKey: cat.GetGeometryKey(), Layers: layers, Parts: true})
			if err != nil {
				t.Fatal(err)
			}
			a.layers, a.keys, a.features = append(a.layers, l), append(a.keys, k), append(a.features, f)
		}
		return a
	}
	direct := ask()
	svc.ServeFromParts(true)
	fromParts, err := svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(cat, fromParts) {
		t.Error("GetBoardCatalog from parts differs from the kept packed board's answer")
	}
	parts := ask()
	for i, layers := range sets {
		for _, c := range []struct {
			rpc       string
			want, got proto.Message
		}{
			{"GetBoardLayers", direct.layers[i], parts.layers[i]},
			{"GetBoardKeys", direct.keys[i], parts.keys[i]},
			{"GetBoardFeatures", direct.features[i], parts.features[i]},
		} {
			if !proto.Equal(c.want, c.got) {
				t.Errorf("%s(%v) from parts differs from the kept packed board's answer", c.rpc, layers)
			}
		}
	}
	if len(direct.layers[0].(*webapi.GetBoardLayersResponse).GetLayerSheets()) < 10 || direct.layers[0].(*webapi.GetBoardLayersResponse).GetStackData() == nil {
		t.Error("the whole board's answer holds too little to compare: want ten chunks and the stack")
	}
	if len(direct.features[0].(*webapi.GetBoardFeaturesResponse).GetFeatures()) == 0 || len(direct.features[0].(*webapi.GetBoardFeaturesResponse).GetParts()) == 0 {
		t.Error("the whole board's features answer holds no features or parts to compare")
	}
}

// PartRef has goapplib's BlobRef's fields, numbers, names and kinds, and its hash is the one
// goapplib's blobs.HashOf gives (agni issue 2237). So a catalog's PartRef decodes as a BlobRef byte
// for byte, tsappkit's fetchBlob takes one as it is, and moving to BlobRef later changes no byte on
// the wire.
func TestAPartRefIsShapedAsGoapplibsBlobRef(t *testing.T) {
	part := (&webapi.PartRef{}).ProtoReflect().Descriptor().Fields()
	blob := (&goapplibpb.BlobRef{}).ProtoReflect().Descriptor().Fields()
	if part.Len() != blob.Len() || blob.Len() < 4 {
		t.Fatalf("PartRef has %d fields and BlobRef %d, want the same, at least 4", part.Len(), blob.Len())
	}
	for i := range blob.Len() {
		b := blob.Get(i)
		p := part.ByNumber(b.Number())
		if p == nil || p.Name() != b.Name() || p.Kind() != b.Kind() || p.Cardinality() != b.Cardinality() {
			t.Errorf("BlobRef field %d is %s %s %s; PartRef's is %v", b.Number(), b.Cardinality(), b.Kind(), b.Name(), p)
		}
	}
	bs := []byte("a part's bytes")
	if got, want := partKey(bs), string(blobs.HashOf(bs)); got != want {
		t.Errorf("a part's hash is %s, want blobs.HashOf's %s", got, want)
	}
	ref := &webapi.PartRef{Hash: partKey(bs), Size: int64(len(bs)), Type: partTypePrefix + "agni.v1.geom.PackedSheet", Encodings: []string{"br"}}
	wire, err := proto.Marshal(ref)
	if err != nil {
		t.Fatal(err)
	}
	var as goapplibpb.BlobRef
	if err := proto.Unmarshal(wire, &as); err != nil {
		t.Fatal(err)
	}
	if as.GetHash() != ref.GetHash() || as.GetSize() != ref.GetSize() || as.GetType() != ref.GetType() || len(as.GetEncodings()) != 1 {
		t.Errorf("a PartRef read as a BlobRef is %v, want %v", &as, ref)
	}
}

// The board's parts are packed a chunk at a time, so building them never packs the whole board into
// the cache's packedboardread or packedboardkeys entry (agni issue 2246). A GetBoardLayers without
// parts still packs it whole.
func TestBoardPartsPackNoWholeBoard(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	cache := svc.loader.(*CachingLoader).cache
	ctx := context.Background()
	if _, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind}); err != nil {
		t.Fatal(err)
	}
	for _, layer := range []string{"packedboardread", "packedboardkeys"} {
		if built, restored := cache.Tally(layer); built+restored != 0 {
			t.Errorf("building the board's parts built %s %d times and restored it %d, want neither", layer, built, restored)
		}
	}
	cat, err := svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{"F.Cu"}}); err != nil {
		t.Fatal(err)
	}
	if built, _ := cache.Tally("packedboardread"); built != 1 {
		t.Errorf("GetBoardLayers without parts built packedboardread %d times, want once, so this test checks nothing", built)
	}
}

// On a host that serves the board from its parts, an open's read_board builds no model and reads no
// board, and still says the design has one (agni issue 2297). A host that does not keeps building
// the model a check would, board included, which is the positive control.
func TestReadBoardBuildsNoModelWhenTheBoardIsServedAsParts(t *testing.T) {
	for _, asParts := range []bool{false, true} {
		svc, _ := jetsonPartsService(t)
		snaps := svc.Snapshots().ReadsBoardAsParts(asParts)
		snap, err := snaps.Ingest(context.Background(), &webapi.IngestRequest{
			Snapshot:  &webapi.Snapshot{Uri: "mount://m/x.kicad_sch", BoardUri: "mount://m/x.kicad_pcb"},
			ReadBoard: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		if !snap.GetTiers().GetBoardRead() {
			t.Errorf("as parts %v: board_read is false for a design with a board", asParts)
		}
		held := map[string]int{}
		for _, h := range svc.loader.(*CachingLoader).Cache().HeldByKind() {
			held[h.Kind] = h.Entries
		}
		for _, kind := range []string{"board", "model"} {
			if asParts && held[kind] != 0 {
				t.Errorf("as parts: read_board left %d %s entries in the cache; want none", held[kind], kind)
			}
			if !asParts && held[kind] == 0 {
				t.Errorf("not as parts: read_board left no %s entry; the check above would pass for nothing", kind)
			}
		}
	}
}

// mapStore is a persistent tier in a test.
type mapStore struct {
	mu sync.Mutex
	m  map[string][]byte
}

func (s *mapStore) Get(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := s.m[key]; ok {
		return b, nil
	}
	return nil, errors.New("absent")
}

func (s *mapStore) Put(_ context.Context, key string, b []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = b
	return nil
}

// countedBoardHost counts the host's board parses.
type countedBoardHost struct {
	keptBoardHost
	parses *atomic.Int64
}

func (h countedBoardHost) Board(ctx context.Context, u mounts.URI) (*geom.BoardGeometry, error) {
	h.parses.Add(1)
	return h.keptBoardHost.Board(ctx, u)
}

// Serving from parts with a persistent tier, the cache drops the parsed board once the board's parts
// are written, and the next reader of the board restores it with no parse (agni issue 2297). With no
// persistent tier the board stays, since a drop would cost the next check a parse.
func TestServingFromPartsDropsAPersistedBoard(t *testing.T) {
	b, err := (&formats.Loader{}).BoardGeometry("../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	for _, persist := range []bool{false, true} {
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
		if persist {
			cache.Persist(&mapStore{m: map[string][]byte{}}, func(fp []byte) (*formats.Touched, bool) {
				return formats.CheckFingerprint(files, fp)
			}, "test")
		}
		l := NewCachingLoader(host, cache)
		svc := NewDesignViewService(l, noNative{}, render.DefaultStyle, nil).ServeFromParts(true)
		snap := schematicWithBoard(t, svc)
		ctx := context.Background()
		if _, err := svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap}); err != nil {
			t.Fatal(err)
		}
		boards := 0
		for _, h := range cache.HeldByKind() {
			if h.Kind == "board" {
				boards = h.Entries
			}
		}
		if persist && boards != 0 {
			t.Errorf("persisted: the cache holds %d boards once the parts are written; want none", boards)
		}
		if !persist && boards == 0 {
			t.Error("not persisted: the cache dropped the board, so the next check parses it again")
		}
		if got := host.parses.Load(); got != 1 {
			t.Fatalf("persist %v: %d board parses to write the parts; want 1", persist, got)
		}
		// The next reader of the board, as a check is, restores it rather than parsing it.
		if bg, _, err := readOnlyBoard(ctx, l, mounts.URI{Mount: "m", Path: "x.kicad_pcb"}); err != nil || bg == nil {
			t.Fatalf("persist %v: the board reads again as %v, %v", persist, bg, err)
		}
		if got := host.parses.Load(); got != 1 {
			t.Errorf("persist %v: %d board parses after the next read; want 1, a restore or the kept board", persist, got)
		}
	}
}

// The board's parts hold the analysis parts a check reads (agni issue 2302), each what SplitBoard
// cuts from the same board.
func TestBoardPartsHoldTheAnalysisParts(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	ctx := context.Background()
	resp, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	cat := resp.GetBoard()
	// The service's own board, as its producer read it.
	sctx, s, err := svc.projects.Snapshot(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.rawBoardFor(sctx, s)
	if err != nil {
		t.Fatal(err)
	}
	want := check.SplitBoard(b)
	for _, c := range []struct {
		name string
		ref  *webapi.PartRef
		want proto.Message
	}{
		{"net index", cat.GetNetIndex(), want.Index},
		{"drills", cat.GetDrills(), want.Drills},
		{"placements", cat.GetPlacements(), want.Placements},
	} {
		if c.ref == nil {
			t.Errorf("the catalog names no %s part", c.name)
			continue
		}
		if got := openPart(t, svc, c.ref); !proto.Equal(got, onWire(t, c.want)) {
			t.Errorf("the %s part differs from SplitBoard's", c.name)
		}
	}
	copper := map[string]*webapi.PartRef{}
	for _, lp := range cat.GetLayers() {
		if lp.GetCopper() != nil {
			copper[lp.GetLayer()] = lp.GetCopper()
		}
	}
	if len(copper) != len(want.Layers) || len(want.Layers) < 2 {
		t.Fatalf("%d layers carry copper parts, want SplitBoard's %d", len(copper), len(want.Layers))
	}
	for _, l := range want.Layers {
		ref := copper[l.GetLayer()]
		if ref == nil {
			t.Errorf("no copper part for %s", l.GetLayer())
			continue
		}
		if got := openPart(t, svc, ref); !proto.Equal(got, onWire(t, l)) {
			t.Errorf("%s's copper part differs from SplitBoard's", l.GetLayer())
		}
	}
}

// onWire is m as a part store hands it back, marshalled and read again. The wire drops what a proto3
// scalar cannot carry, such as a pad's rotation of negative zero.
func onWire(t *testing.T, m proto.Message) proto.Message {
	t.Helper()
	b, err := proto.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	out := m.ProtoReflect().New().Interface()
	if err := proto.Unmarshal(b, out); err != nil {
		t.Fatal(err)
	}
	return out
}

// A design with no board companion reads its board from its entry. An entry whose format draws no
// board, such as Parallella-I's OrCAD Capture .dsn, has no board parts to make, and preparing it
// queued a board pass that failed every time (agni issue 2476).
func TestBoardPartsArePreparedOnlyFromAFileABoardReaderOpens(t *testing.T) {
	uri := func(p string) mounts.URI { return mounts.URI{Mount: "m", Path: p} }
	cases := []struct {
		name string
		snap Snap
		want int
	}{
		{"a Capture schematic alone", Snap{Netlist: uri("parallella_schematic.dsn")}, 0},
		{"an EDIF netlist alone", Snap{Netlist: uri("gateway.edn")}, 0},
		{"a KiCad board as the entry", Snap{Netlist: uri("gateway.kicad_pcb")}, 1},
		{"a netlist with a board companion", Snap{Netlist: uri("gateway.edn"), Board: uri("gateway.kicad_pcb")}, 1},
		{"a Capture schematic with an Allegro board", Snap{Netlist: uri("clay.dsn"), Board: uri("clay.brd")}, 1},
	}
	for _, c := range cases {
		if got := (boardParts{}).prepare(c.snap); len(got) != c.want {
			t.Errorf("%s: board parts to prepare = %v; want %d", c.name, got, c.want)
		}
	}
}
