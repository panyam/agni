package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/proto"
)

// A PartStore keeps a board's parts by the SHA-256 of their bytes (agni issue 2196). Put stores the
// bytes it reads and returns their hash, "sha256:" and 64 lowercase hex digits, as goapplib's
// blobs.Hash names a blob. Open answers ErrNotFound for a key
// it does not hold, and the caller builds the part again. A part never changes, since its key is its
// content, so a store may keep or drop it at any time.
//
// It has the shape of goapplib's blobs.Store with a size on Open, so a host can hand in a folder or
// a bucket once panyam/goapplib#297 lets one be served without holding it.
type PartStore interface {
	Put(ctx context.Context, r io.Reader) (string, error)
	Open(ctx context.Context, key string) (io.ReadCloser, int64, error)
}

// MemoryPartStore is a PartStore in memory, bounded by bytes. Past its bound it drops the oldest
// parts first. It is the default store a DesignViewService keeps its parts in.
type MemoryPartStore struct {
	mu    sync.Mutex
	max   int64
	held  int64
	parts map[string][]byte
	order []string
}

// NewMemoryPartStore keeps at most max bytes of parts. A max of 0 or less bounds none.
func NewMemoryPartStore(max int64) *MemoryPartStore {
	return &MemoryPartStore{max: max, parts: map[string][]byte{}}
}

// Put reads r whole and keeps its bytes under their SHA-256. Putting a held part again keeps the one
// copy and leaves its place in the eviction order.
func (m *MemoryPartStore) Put(ctx context.Context, r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	key := partKey(b)
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.parts[key]; ok {
		return key, nil
	}
	m.parts[key] = b
	m.order = append(m.order, key)
	m.held += int64(len(b))
	for m.max > 0 && m.held > m.max && len(m.order) > 1 {
		old := m.order[0]
		m.order = m.order[1:]
		m.held -= int64(len(m.parts[old]))
		delete(m.parts, old)
	}
	return key, nil
}

// Open answers the part's bytes and their length. The reader shares the kept bytes, so it costs no
// copy.
func (m *MemoryPartStore) Open(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	m.mu.Lock()
	b, ok := m.parts[key]
	m.mu.Unlock()
	if !ok {
		return nil, 0, fmt.Errorf("%w: no board part %q", ErrNotFound, key)
	}
	return io.NopCloser(bytes.NewReader(b)), int64(len(b)), nil
}

// Count is how many parts the store holds.
func (m *MemoryPartStore) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.parts)
}

// Held is how many bytes of parts the store holds.
func (m *MemoryPartStore) Held() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.held
}

// MemoryPartsMax bounds the parts a DesignViewService keeps when its host names no store, as the
// server's answer cache is bounded. A host that makes its own MemoryPartStore starts from it.
const MemoryPartsMax = 256 << 20

// WithParts keeps the service's board parts in store rather than in memory.
func (s *DesignViewService) WithParts(store PartStore) *DesignViewService {
	s.parts = store
	return s
}

func (s *DesignViewService) partStore() PartStore {
	s.partsOnce.Do(func() {
		if s.parts == nil {
			s.parts = NewMemoryPartStore(MemoryPartsMax)
		}
	})
	return s.parts
}

// partKey is a part's hash, as PartRef.hash and goapplib's blobs.HashOf give it.
func partKey(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// partTypePrefix starts a part's media type. The full name of the message the bytes decode as
// follows it.
const partTypePrefix = "application/x-protobuf; messageType="

// partMessage is the full name of the message a part decodes as, from its media type.
func partMessage(ref *webapi.PartRef) string {
	return strings.TrimPrefix(ref.GetType(), partTypePrefix)
}

// boardPart is one part's bytes and the ref the catalog names it by.
type boardPart struct {
	ref   *webapi.PartRef
	bytes []byte
}

// boardPartsOf splits the board's kept answers into parts and lists them in a catalog. The parts are
// the bytes GetBoardLayers, GetBoardKeys and GetBoardFeatures answer, marshalled deterministically,
// so the same board makes the same keys on any server.
func (s *DesignViewService) boardPartsOf(ctx context.Context, snap Snap) (*webapi.BoardPartCatalog, []boardPart, error) {
	read, err := s.packedBoardRead(ctx, snap)
	if err != nil {
		return nil, nil, err
	}
	keys, err := s.packedBoardKeys(ctx, snap)
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.packedBoardRowsRead(ctx, snap)
	if err != nil {
		return nil, nil, err
	}
	stackKeys, err := s.packedBoardStackKeys(ctx, snap)
	if err != nil {
		return nil, nil, err
	}
	b, err := s.rawBoardFor(ctx, snap)
	if err != nil {
		return nil, nil, err
	}
	var parts []boardPart
	add := func(m proto.Message) (*webapi.PartRef, error) {
		bs, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			return nil, err
		}
		ref := &webapi.PartRef{Hash: partKey(bs), Size: int64(len(bs)), Type: partTypePrefix + string(m.ProtoReflect().Descriptor().FullName())}
		parts = append(parts, boardPart{ref: ref, bytes: bs})
		return ref, nil
	}
	cat := &webapi.BoardPartCatalog{
		GeometryKey: read.GetGeometryKey(),
		KeysKey:     keys.GetKeysKey(),
		BoardLayers: rows.GetBoardLayers(),
		UnitsPerMm:  render.BoardUnitsPerMm(b),
	}
	byLayer := map[string]*webapi.BoardLayerParts{}
	layer := func(name string) *webapi.BoardLayerParts {
		if lp := byLayer[name]; lp != nil {
			return lp
		}
		lp := &webapi.BoardLayerParts{Layer: name}
		byLayer[name] = lp
		cat.Layers = append(cat.Layers, lp)
		return lp
	}
	for i, c := range read.GetLayerSheets() {
		lp := layer(c.GetLayer())
		bare := withoutKeys(c)
		if lp.Geometry, err = add(bare); err != nil {
			return nil, nil, err
		}
		lp.Stats = render.PayloadStatsOf(bare)
		if i < len(keys.GetLayerSheets()) {
			if lp.Keys, err = add(&webapi.LayerKeys{Layer: c.GetLayer(), Keys: keys.GetLayerSheets()[i].GetKeyColumns()}); err != nil {
				return nil, nil, err
			}
		}
	}
	features := render.BoardFeatures(b)
	sets := map[string]*webapi.BoardFeatureSet{}
	var setOrder []string
	for _, f := range features {
		set := sets[f.GetLayer()]
		if set == nil {
			set = &webapi.BoardFeatureSet{Layer: f.GetLayer()}
			sets[f.GetLayer()] = set
			setOrder = append(setOrder, f.GetLayer())
		}
		set.Features = append(set.Features, f)
	}
	for _, name := range setOrder {
		if layer(name).Features, err = add(sets[name]); err != nil {
			return nil, nil, err
		}
	}
	if st := rows.GetBoardStack(); st != nil {
		if cat.Stack, err = add(st); err != nil {
			return nil, nil, err
		}
		if cat.StackKeys, err = add(stackKeys); err != nil {
			return nil, nil, err
		}
	}
	if cat.Outline, err = add(&webapi.BoardOutline{Paths: b.GetOutline().GetPaths()}); err != nil {
		return nil, nil, err
	}
	if cat.Footprints, err = add(&webapi.BoardFootprints{Parts: featureParts(b, features)}); err != nil {
		return nil, nil, err
	}
	return cat, parts, nil
}

// boardPartCatalog keeps the board's catalog, on the board, the netlist and the read options as the
// keys are, and writes its parts to the store when it is built. The catalog is not persisted, since
// the default store is memory and a restored catalog would name parts no store holds (agni issue
// 2237 persists both).
func (s *DesignViewService) boardPartCatalog(ctx context.Context, snap Snap) (*webapi.BoardPartCatalog, error) {
	build := func(ctx context.Context) (any, error) {
		cat, parts, err := s.boardPartsOf(ctx, snap)
		if err != nil {
			return nil, err
		}
		if err := s.putParts(ctx, parts); err != nil {
			return nil, err
		}
		return cat, nil
	}
	l, ok := LoaderOr(snap, s.loader).(*CachingLoader)
	var key string
	if ok {
		ok, key = l.key("boardparts", cacheKey(snap.BoardRead().String(), snap.Netlist.String(), styleKey(s.styleOrDefault()), packedBoardVersion), snap.Overlay.ReadOptions())
	}
	var v any
	var err error
	if ok {
		v, err = l.cache.get(ctx, key, build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, err
	}
	cat, _ := v.(*webapi.BoardPartCatalog)
	if cat == nil {
		return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
	}
	return cat, nil
}

func (s *DesignViewService) putParts(ctx context.Context, parts []boardPart) error {
	store := s.partStore()
	for _, p := range parts {
		key, err := store.Put(ctx, bytes.NewReader(p.bytes))
		if err != nil {
			return err
		}
		if key != p.ref.GetHash() {
			return fmt.Errorf("the part store keyed a %s part %s, want %s", partMessage(p.ref), key, p.ref.GetHash())
		}
	}
	return nil
}

// GetBoardParts answers the board's catalog of parts (agni issue 2196), and remembers the snapshot
// it worked from under each part's key, so OpenPart can build a part again that the store
// dropped.
func (s *DesignViewService) GetBoardParts(ctx context.Context, req *webapi.GetBoardPartsRequest) (*webapi.GetBoardPartsResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	cat, err := s.boardPartCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	// The catalog hands out GetBoardCatalog's keys too, so they open GetBoardLayers, GetBoardKeys and
	// GetBoardFeatures as GetBoardCatalog's would.
	s.layerKeys.put("geometry:"+cat.GetGeometryKey(), req.GetSnapshot())
	s.layerKeys.put("keys:"+cat.GetKeysKey(), req.GetSnapshot())
	for _, ref := range catalogRefs(cat) {
		s.layerKeys.put("part:"+ref.GetHash(), req.GetSnapshot())
	}
	return &webapi.GetBoardPartsResponse{Catalog: cat}, nil
}

// catalogRefs is every PartRef a catalog names.
func catalogRefs(cat *webapi.BoardPartCatalog) []*webapi.PartRef {
	var out []*webapi.PartRef
	for _, lp := range cat.GetLayers() {
		for _, r := range []*webapi.PartRef{lp.GetGeometry(), lp.GetKeys(), lp.GetFeatures()} {
			if r != nil {
				out = append(out, r)
			}
		}
	}
	for _, r := range []*webapi.PartRef{cat.GetStack(), cat.GetStackKeys(), cat.GetOutline(), cat.GetFootprints()} {
		if r != nil {
			out = append(out, r)
		}
	}
	return out
}

// OpenPart answers a part's bytes and their length by key, for the /parts/{key} fetch. Only a key
// a parts catalog handed out opens, as only a geometry_key GetBoardCatalog handed out does for
// GetBoardLayers. A part the store dropped is built again from the snapshot it came from. The caller
// closes the reader. Only GetBoardParts lists parts today, and schematic sheets join it under agni
// issue 2240, so the fetch names no surface.
//
// ErrNotFound means this host never handed out the key, or the snapshot behind it has gone, and the
// client asks GetBoardParts again. ErrFailedPrecondition means the board changed, so the snapshot's
// parts no longer hold the key.
func (s *DesignViewService) OpenPart(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	ctx, snap, err := s.heldSnapshot(ctx, "part", key)
	if err != nil {
		return nil, 0, err
	}
	return s.openSnapPart(ctx, snap, key)
}

// openSnapPart opens a part of snap's board from the store, and builds it again from snap when the
// store dropped it.
func (s *DesignViewService) openSnapPart(ctx context.Context, snap Snap, key string) (io.ReadCloser, int64, error) {
	store := s.partStore()
	rc, n, err := store.Open(ctx, key)
	if err == nil || !errors.Is(err, ErrNotFound) {
		return rc, n, err
	}
	_, parts, err := s.boardPartsOf(ctx, snap)
	if err != nil {
		return nil, 0, err
	}
	for _, p := range parts {
		if p.ref.GetHash() == key {
			if err := s.putParts(ctx, []boardPart{p}); err != nil {
				return nil, 0, err
			}
			return store.Open(ctx, key)
		}
	}
	return nil, 0, s.stale("part", key, "gone from the board's parts")
}

// readPart decodes one of snap's parts into m.
func (s *DesignViewService) readPart(ctx context.Context, snap Snap, ref *webapi.PartRef, m proto.Message) error {
	rc, _, err := s.openSnapPart(ctx, snap, ref.GetHash())
	if err != nil {
		return err
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return err
	}
	return proto.Unmarshal(b, m)
}

// ServeFromParts makes GetBoardLayers, GetBoardKeys and GetBoardFeatures answer from the board's
// parts rather than from the kept packed board (agni issue 2237). The answers are the same bytes
// either way, which TestTheBoardRpcsAnswerTheSameFromParts holds, so a host can measure the two
// paths against each other in one build. `agni serve --board-parts` sets it.
func (s *DesignViewService) ServeFromParts(on bool) *DesignViewService {
	s.fromParts = on
	return s
}

// boardLayersFromParts is GetBoardLayers read from the board's parts.
func (s *DesignViewService) boardLayersFromParts(ctx context.Context, snap Snap, req *webapi.GetBoardLayersRequest) (*webapi.GetBoardLayersResponse, error) {
	cat, err := s.boardPartCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	if cat.GetGeometryKey() != req.GetGeometryKey() {
		return nil, s.stale("geometry", req.GetGeometryKey(), cat.GetGeometryKey())
	}
	out := &webapi.GetBoardLayersResponse{}
	for _, lp := range partsFor(cat, req.GetLayers()) {
		if lp.GetGeometry() == nil {
			continue
		}
		sheet := &geom.PackedSheet{}
		if err := s.readPart(ctx, snap, lp.GetGeometry(), sheet); err != nil {
			return nil, err
		}
		out.LayerSheets = append(out.LayerSheets, sheet)
	}
	if req.GetStackData() && cat.GetStack() != nil {
		out.StackData = &geom.BoardStackView{}
		if err := s.readPart(ctx, snap, cat.GetStack(), out.StackData); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// boardKeysFromParts is GetBoardKeys read from the board's parts.
func (s *DesignViewService) boardKeysFromParts(ctx context.Context, snap Snap, req *webapi.GetBoardKeysRequest) (*webapi.GetBoardKeysResponse, error) {
	cat, err := s.boardPartCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	if cat.GetKeysKey() != req.GetKeysKey() {
		return nil, s.stale("keys", req.GetKeysKey(), cat.GetKeysKey())
	}
	out := &webapi.GetBoardKeysResponse{}
	for _, lp := range partsFor(cat, req.GetLayers()) {
		if lp.GetKeys() == nil {
			continue
		}
		k := &webapi.LayerKeys{}
		if err := s.readPart(ctx, snap, lp.GetKeys(), k); err != nil {
			return nil, err
		}
		out.LayerKeys = append(out.LayerKeys, k)
	}
	if req.GetStack() && cat.GetStackKeys() != nil {
		stack := &geom.BoardStackKeys{}
		if err := s.readPart(ctx, snap, cat.GetStackKeys(), stack); err != nil {
			return nil, err
		}
		if len(stack.GetBodies()) > 0 || len(stack.GetDrills()) > 0 {
			out.StackKeys = stack
		}
	}
	return out, nil
}

// boardFeaturesFromParts is GetBoardFeatures read from the board's parts.
func (s *DesignViewService) boardFeaturesFromParts(ctx context.Context, snap Snap, req *webapi.GetBoardFeaturesRequest) (*webapi.GetBoardFeaturesResponse, error) {
	cat, err := s.boardPartCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	if cat.GetGeometryKey() != req.GetGeometryKey() {
		return nil, s.stale("geometry", req.GetGeometryKey(), cat.GetGeometryKey())
	}
	outline := &webapi.BoardOutline{}
	if err := s.readPart(ctx, snap, cat.GetOutline(), outline); err != nil {
		return nil, err
	}
	out := &webapi.GetBoardFeaturesResponse{Outline: outline.GetPaths(), UnitsPerMm: cat.GetUnitsPerMm()}
	for _, lp := range partsFor(cat, req.GetLayers()) {
		if lp.GetFeatures() == nil {
			continue
		}
		set := &webapi.BoardFeatureSet{}
		if err := s.readPart(ctx, snap, lp.GetFeatures(), set); err != nil {
			return nil, err
		}
		out.Features = append(out.Features, set.GetFeatures()...)
	}
	if req.GetParts() {
		fp := &webapi.BoardFootprints{}
		if err := s.readPart(ctx, snap, cat.GetFootprints(), fp); err != nil {
			return nil, err
		}
		out.Parts = fp.GetParts()
	}
	return out, nil
}

// partsFor is the catalog's entries for the named layers, in the order named, each once, as
// pickLayers picks chunks. A layer the catalog lacks is left out.
func partsFor(cat *webapi.BoardPartCatalog, layers []string) []*webapi.BoardLayerParts {
	by := map[string]*webapi.BoardLayerParts{}
	for _, lp := range cat.GetLayers() {
		by[lp.GetLayer()] = lp
	}
	var out []*webapi.BoardLayerParts
	seen := map[string]bool{}
	for _, l := range layers {
		if lp := by[l]; lp != nil && !seen[l] {
			out = append(out, lp)
		}
		seen[l] = true
	}
	return out
}
