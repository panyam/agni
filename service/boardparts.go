package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/andybalholm/brotli"
	"github.com/panyam/goapplib/storage/blobs"
	"golang.org/x/sync/errgroup"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/proto"
)

// WithParts keeps the service's board parts in store rather than in a MemoryPartStore.
func (s *DesignViewService) WithParts(store PartStore) *DesignViewService {
	s.parts = store
	return s
}

// Parts is the store the service keeps its board parts in, which a host serves /parts/{hash} from.
func (s *DesignViewService) Parts() PartStore {
	s.partsOnce.Do(func() {
		if s.parts == nil {
			s.parts = NewMemoryPartStore()
		}
	})
	return s.parts
}

// WithPartTokens makes GetBoardParts hand out a token for each part, signed with key and good for
// between half of ttl and all of it, as blobs.MintToken mints them. The host serves /parts/{hash} with blobs.AllowToken(key), so
// only a caller GetBoardParts answered can fetch a part. key needs at least 16 bytes. With no key,
// GetBoardParts hands out none.
func (s *DesignViewService) WithPartTokens(key []byte, ttl time.Duration) *DesignViewService {
	s.partTokenKey, s.partTokenTTL = key, ttl
	return s
}

// partKey is a part's hash, as PartRef.hash and goapplib's blobs.HashOf give it.
func partKey(b []byte) string {
	return string(blobs.HashOf(b))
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
// so the same board makes the same keys on any server. It hands each part to emit as it makes it and
// keeps only the ref, so the parts are never all in memory at once.
func (s *DesignViewService) boardPartsOf(ctx context.Context, snap Snap, emit func(boardPart) error) (*webapi.BoardPartCatalog, error) {
	read, err := s.packedBoardRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	keys, err := s.packedBoardKeys(ctx, snap)
	if err != nil {
		return nil, err
	}
	rows, err := s.packedBoardRowsRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	stackKeys, err := s.packedBoardStackKeys(ctx, snap)
	if err != nil {
		return nil, err
	}
	b, err := s.rawBoardFor(ctx, snap)
	if err != nil {
		return nil, err
	}
	add := func(m proto.Message) (*webapi.PartRef, error) {
		bs, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			return nil, err
		}
		ref := &webapi.PartRef{Hash: partKey(bs), Size: int64(len(bs)), Type: partTypePrefix + string(m.ProtoReflect().Descriptor().FullName())}
		if len(bs) >= partEncodeMin {
			ref.Encodings = []string{partEncoding}
		}
		return ref, emit(boardPart{ref: ref, bytes: bs})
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
			return nil, err
		}
		lp.Stats = render.PayloadStatsOf(bare)
		if i < len(keys.GetLayerSheets()) {
			if lp.Keys, err = add(&webapi.LayerKeys{Layer: c.GetLayer(), Keys: keys.GetLayerSheets()[i].GetKeyColumns()}); err != nil {
				return nil, err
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
			return nil, err
		}
	}
	if st := rows.GetBoardStack(); st != nil {
		if cat.Stack, err = add(st); err != nil {
			return nil, err
		}
		if cat.StackKeys, err = add(stackKeys); err != nil {
			return nil, err
		}
	}
	if cat.Outline, err = add(&webapi.BoardOutline{Paths: b.GetOutline().GetPaths()}); err != nil {
		return nil, err
	}
	if cat.Footprints, err = add(&webapi.BoardFootprints{Parts: featureParts(b, features)}); err != nil {
		return nil, err
	}
	return cat, nil
}

var partCatalogCodec = &protoCodec{empty: func() proto.Message { return &webapi.BoardPartCatalog{} }}

// partEncoding is the copy putParts writes beside a part, for a browser that accepts it. A part
// under partEncodeMin goes without one, since brotli saves less there than the copy costs to keep.
const (
	partEncoding  = "br"
	partEncodeMin = 1 << 10
)

// packedLayers are the cache's entries for a board's packed read. Once the board's parts are in the
// store, a service that serves from parts answers from them, so it drops these (agni issue 2237).
// The persistent tier keeps them, so a client that asks for the packed board after all restores them.
var packedLayers = []string{"packedboard", "packedboardread", "packedboardkeys", "packedboardrows", "packedboardstackkeys"}

// boardPartCatalog keeps the board's catalog, on the board, the netlist and the read options as the
// keys are, and writes its parts to the store when it builds it. The persistent tier keeps the
// catalog too, so a restart answers it without reading the board. A restored catalog may name a part
// the store no longer holds, as when the store was a folder that has gone. GetBoardParts puts any
// such part back (see ensureParts) before it hands the catalog out.
//
// When the service serves from parts, a catalog it built drops the board's packed entries from the
// cache, since every board rpc then reads the parts.
func (s *DesignViewService) boardPartCatalog(ctx context.Context, snap Snap) (*webapi.BoardPartCatalog, error) {
	built := false
	build := func(ctx context.Context) (any, error) {
		w := s.writeParts(ctx, nil)
		cat, err := s.boardPartsOf(ctx, snap, w.put)
		if err := errors.Join(err, w.wait()); err != nil {
			return nil, err
		}
		built = true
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
		v, err = l.cache.getPersisted(ctx, key, partCatalogCodec, build)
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
	if built && ok && s.fromParts {
		l.cache.dropLayers(snap.BoardRead().String(), packedLayers...)
	}
	return cat, nil
}

// partCopyLevel is the brotli quality of a part's copy. On the full pour board's 49 MB of parts,
// level 5 writes the same 6.2 MB as level 6 in three quarters of the time, about a second on one
// core.
const partCopyLevel = 5

// partCopiers bounds the brotli copies written at once. Each holds its own window, a few MB.
const partCopiers = 4

// partWriter writes parts to the store as boardPartsOf makes them, and their brotli copies several
// at once, a part to a core. A part waits in memory only until its copy is written, and put blocks
// while partCopiers copies are being written, so at most that many parts are held. The copies are
// written before wait returns, so the first fetch of a part gets its copy. A client on a slow link
// waits on the bytes more than on the quarter second the copies take the full pour board.
type partWriter struct {
	ctx   context.Context
	store PartStore
	g     *errgroup.Group
	// keep, when set, picks the parts to write by hash, and the rest are passed over.
	keep func(hash string) bool
	// wrote names the parts written.
	wrote map[string]bool
}

// writeParts starts a partWriter over the service's store. A nil keep writes every part.
func (s *DesignViewService) writeParts(ctx context.Context, keep func(hash string) bool) *partWriter {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(min(partCopiers, runtime.GOMAXPROCS(0)))
	return &partWriter{ctx: gctx, store: s.Parts(), g: g, keep: keep, wrote: map[string]bool{}}
}

// put writes p, and starts its copy when its ref lists one.
func (w *partWriter) put(p boardPart) error {
	if w.keep != nil && !w.keep(p.ref.GetHash()) {
		return nil
	}
	h, err := w.store.Put(w.ctx, bytes.NewReader(p.bytes))
	if err != nil {
		return err
	}
	if string(h) != p.ref.GetHash() {
		return fmt.Errorf("the part store keyed a %s part %s, want %s", partMessage(p.ref), h, p.ref.GetHash())
	}
	w.wrote[p.ref.GetHash()] = true
	if len(p.ref.GetEncodings()) > 0 {
		w.g.Go(func() error { return putCopy(w.ctx, w.store, p) })
	}
	return nil
}

// wait waits for the copies, and answers the first error any of them met.
func (w *partWriter) wait() error { return w.g.Wait() }

// copiers keeps brotli encoders between copies. A fresh encoder sets up about 40 MB for a large
// part, and one reset for the next part keeps it: on the full pour board's parts, fresh encoders
// allocated 1.3 GB and reused ones 0.2 GB for the same 6.2 MB of copies. The pool lets the encoders
// go at a collection.
var copiers = sync.Pool{New: func() any { return brotli.NewWriterLevel(nil, partCopyLevel) }}

// putCopy writes p's brotli copy beside it.
func putCopy(ctx context.Context, store PartStore, p boardPart) error {
	var buf bytes.Buffer
	w := copiers.Get().(*brotli.Writer)
	defer copiers.Put(w)
	w.Reset(&buf)
	if _, err := w.Write(p.bytes); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return store.PutEncoded(ctx, blobs.Hash(p.ref.GetHash()), partEncoding, &buf)
}

// ensureParts puts back any part of cat the store lacks, built again from snap. A part snap's board
// no longer makes means the board changed under a catalog the cache still held, and is refused as
// stale.
func (s *DesignViewService) ensureParts(ctx context.Context, snap Snap, cat *webapi.BoardPartCatalog) error {
	store := s.Parts()
	missing := map[string]bool{}
	for _, ref := range catalogRefs(cat) {
		ok, err := store.Has(ctx, blobs.Hash(ref.GetHash()))
		if err != nil {
			return err
		}
		if !ok {
			missing[ref.GetHash()] = true
		}
	}
	if len(missing) == 0 {
		return nil
	}
	w := s.writeParts(ctx, func(h string) bool { return missing[h] })
	_, err := s.boardPartsOf(ctx, snap, w.put)
	if err := errors.Join(err, w.wait()); err != nil {
		return err
	}
	for h := range w.wrote {
		delete(missing, h)
	}
	if len(missing) > 0 {
		return s.stale("part", slices.Sorted(maps.Keys(missing))[0], "gone from the board's parts")
	}
	return nil
}

// GetBoardParts answers the board's catalog of parts (agni issue 2196), with every part in the store
// and, under WithPartTokens, a token to fetch each. It also hands out GetBoardCatalog's keys, so they
// open GetBoardLayers, GetBoardKeys and GetBoardFeatures as GetBoardCatalog's would.
func (s *DesignViewService) GetBoardParts(ctx context.Context, req *webapi.GetBoardPartsRequest) (*webapi.GetBoardPartsResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	cat, err := s.boardPartCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	if err := s.ensureParts(ctx, snap, cat); err != nil {
		return nil, err
	}
	s.layerKeys.put("geometry:"+cat.GetGeometryKey(), req.GetSnapshot())
	s.layerKeys.put("keys:"+cat.GetKeysKey(), req.GetSnapshot())
	resp := &webapi.GetBoardPartsResponse{Catalog: cat}
	if len(s.partTokenKey) > 0 {
		// The expiry is rounded to half the TTL, so every call in one window mints the same token,
		// a part's URL stays the same, and the browser's cache answers a reload. A token lives
		// between half the TTL and the whole of it.
		exp := time.Now().Truncate(s.partTokenTTL / 2).Add(s.partTokenTTL)
		resp.Tokens = map[string]string{}
		for _, ref := range catalogRefs(cat) {
			t, err := blobs.MintToken(s.partTokenKey, blobs.Hash(ref.GetHash()), "", exp)
			if err != nil {
				return nil, err
			}
			resp.Tokens[ref.GetHash()] = t
		}
	}
	return resp, nil
}

// boardCatalogFromParts is GetBoardCatalog's answer read from the parts catalog, which holds the same
// keys, rows and stats.
func boardCatalogFromParts(cat *webapi.BoardPartCatalog) *webapi.GetBoardCatalogResponse {
	stats := map[string]*geom.PayloadStats{}
	for _, lp := range cat.GetLayers() {
		if lp.GetStats() != nil {
			stats[lp.GetLayer()] = lp.GetStats()
		}
	}
	return &webapi.GetBoardCatalogResponse{BoardLayers: cat.GetBoardLayers(), GeometryKey: cat.GetGeometryKey(), KeysKey: cat.GetKeysKey(), LayerStats: stats}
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

// openSnapPart opens a part of snap's board from the store, and builds it again from snap when the
// store lacks it.
func (s *DesignViewService) openSnapPart(ctx context.Context, snap Snap, key string) (io.ReadCloser, error) {
	store := s.Parts()
	rc, err := store.Open(ctx, blobs.Hash(key))
	if err == nil || !errors.Is(err, blobs.ErrNotFound) {
		return rc, err
	}
	w := s.writeParts(ctx, func(h string) bool { return h == key })
	_, err = s.boardPartsOf(ctx, snap, w.put)
	if err := errors.Join(err, w.wait()); err != nil {
		return nil, err
	}
	if !w.wrote[key] {
		return nil, s.stale("part", key, "gone from the board's parts")
	}
	return store.Open(ctx, blobs.Hash(key))
}

// readPart decodes one of snap's parts into m.
func (s *DesignViewService) readPart(ctx context.Context, snap Snap, ref *webapi.PartRef, m proto.Message) error {
	rc, err := s.openSnapPart(ctx, snap, ref.GetHash())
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
