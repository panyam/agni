package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"
)

// boardPartsOf splits the board into parts and lists them in a catalog. The parts are the bytes
// GetBoardLayers, GetBoardKeys and GetBoardFeatures answer, marshalled deterministically, so the same
// board makes the same keys on any server. It packs one chunk at a time, hands its geometry and keys
// on, and drops it before packing the next (agni issue 2246), so it never holds the whole packed
// board. geometry_key and keys_key hash the chunks as they go by, in the order packedBoardRead and
// packedBoardKeys hash them, so they name what those answer.
func (s *DesignViewService) boardPartsOf(ctx context.Context, snap Snap, emit func(designPart) error) (*webapi.BoardPartCatalog, error) {
	rows, err := s.packedBoardRowsRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	b, err := s.rawBoardFor(ctx, snap)
	if err != nil {
		return nil, err
	}
	style := render.WithStyle(s.styleOrDefault())
	join := render.NewKeyJoin(b, viewRenames(ctx, LoaderOr(snap, s.loader), snap, b), style, s.boardNetIDs(ctx, snap))
	add := partEmitter(emit)
	cat := &webapi.BoardPartCatalog{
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
	geomKey, keysKey := newContentHash(), newContentHash()
	for _, name := range render.FirstChunks(render.BoardLayers(b, style), true, nil) {
		for _, c := range render.PackBoardLayers(b, []string{name}, style, tiledInto(ctx)) {
			lp := layer(c.GetLayer())
			bare := withoutKeys(c)
			if lp.Geometry, err = add(bare); err != nil {
				return nil, err
			}
			lp.Stats = render.PayloadStatsOf(bare)
			if err := geomKey.add(bare); err != nil {
				return nil, err
			}
			joined := join.Keys(c.GetKeyColumns())
			if lp.Keys, err = add(&webapi.LayerKeys{Layer: c.GetLayer(), Keys: joined}); err != nil {
				return nil, err
			}
			if err := keysKey.add(&geom.PackedSheet{Layer: c.GetLayer(), KeyColumns: joined}); err != nil {
				return nil, err
			}
		}
	}
	if st := rows.GetBoardStack(); st != nil {
		if err := geomKey.add(st); err != nil {
			return nil, err
		}
	}
	cat.GeometryKey, cat.KeysKey = geomKey.sum(), keysKey.sum()
	// Each layer's features are built, written and dropped before the next layer's (agni issue 2480).
	for _, name := range render.BoardFeatureLayers(b) {
		set := &webapi.BoardFeatureSet{Layer: name, Features: render.BoardFeaturesWhere(b, onLayer(name))}
		if layer(name).Features, err = add(set); err != nil {
			return nil, err
		}
	}
	// The stack's keys are written with no part classes: the drills' nets, which the files decide.
	// boardClassParts reads them and joins each body's class, which follows the datasheet corpus, so a
	// corpus move makes that small layer again and never this one (agni issue 2501).
	if st := rows.GetBoardStack(); st != nil {
		if cat.Stack, err = add(st); err != nil {
			return nil, err
		}
		base := render.StackKeys(st, viewRenames(ctx, LoaderOr(snap, s.loader), snap, b), style, render.WithPartClasses(nil))
		if cat.StackKeys, err = add(base); err != nil {
			return nil, err
		}
	}
	if cat.Outline, err = add(&webapi.BoardOutline{Paths: b.GetOutline().GetPaths()}); err != nil {
		return nil, err
	}
	if cat.Footprints, err = add(&webapi.BoardFootprints{Parts: featureParts(b, render.BoardFeaturesWhere(b, padsAndCourtyards))}); err != nil {
		return nil, err
	}
	// The analysis parts are the board as a check reads it (agni issue 2302), so a check on a server
	// with parts reads these and never restores the parsed board.
	// Each layer's copper is cut and written before the next layer's (agni issue 2480).
	pieces := check.BoardPiecesWithoutCopper(b)
	if err := check.EachBoardLayerCopper(b, func(l *geom.BoardLayerCopper) error {
		var err error
		layer(l.GetLayer()).Copper, err = add(l)
		return err
	}); err != nil {
		return nil, err
	}
	if cat.NetIndex, err = add(pieces.Index); err != nil {
		return nil, err
	}
	if cat.Drills, err = add(pieces.Drills); err != nil {
		return nil, err
	}
	if cat.Placements, err = add(pieces.Placements); err != nil {
		return nil, err
	}
	return cat, nil
}

// onLayer keeps the features on one layer.
func onLayer(name string) render.FeatureFilter {
	return func(_ geom.BoardFeature_Kind, layer string) bool { return layer == name }
}

// padsAndCourtyards keeps the features featureParts reads: geomath.PartsOf measures a part from its
// pads and courtyards alone.
func padsAndCourtyards(kind geom.BoardFeature_Kind, _ string) bool {
	return kind == geom.BoardFeature_KIND_PAD || kind == geom.BoardFeature_KIND_COURTYARD
}

// packedLayers are the cache's entries for a board's packed read. Once the board's parts are in the
// store, a service that serves from parts answers from them, so it drops these (agni issue 2237).
// The persistent tier keeps them, so a client that asks for the packed board after all restores them.
var packedLayers = []string{"packedboard", "packedboardread", "packedboardkeys", "packedboardrows", "packedboardstackkeys"}

// boardParts is the board's producer: each layer's geometry, keys and features, the stack and its
// keys, the outline and the footprints, as GetBoardLayers, GetBoardKeys and GetBoardFeatures answer
// them.
type boardParts struct{}

func (boardParts) name() string { return "board" }

func (boardParts) version() string { return packedBoardVersion }

func (boardParts) tiers(snap Snap) []mounts.URI { return []mounts.URI{snap.BoardRead(), snap.Netlist} }

// prepare makes the board's parts when the board tier names a file a board reader opens. A design
// with no board companion reads its board from its entry, and an entry whose format draws no board,
// such as an OrCAD Capture .dsn, has nothing to make, so preparing it fails no operation (agni issue
// 2476).
func (boardParts) prepare(snap Snap) []string {
	if b := snap.BoardRead(); b.IsZero() || !formats.HasBoard(b.Path) {
		return nil
	}
	return []string{""}
}

func (boardParts) key(s *DesignViewService, snap Snap, _ string) string {
	return cacheKey(snap.BoardRead().String(), snap.Netlist.String(), styleKey(s.styleOrDefault()), packedBoardVersion)
}

func (boardParts) newCatalog() proto.Message { return &webapi.BoardPartCatalog{} }

func (boardParts) produce(ctx context.Context, s *DesignViewService, snap Snap, _ string, emit func(designPart) error) (proto.Message, error) {
	cat, err := s.boardPartsOf(ctx, snap, emit)
	if cat == nil {
		return nil, err
	}
	return cat, err
}

func (boardParts) refs(cat proto.Message) []*webapi.PartRef {
	return catalogRefs(cat.(*webapi.BoardPartCatalog))
}

func (boardParts) sources(snap Snap, _ string) (string, []string) {
	return snap.BoardRead().String(), packedLayers
}

// restorable names the parsed board. Once its parts are written, only checks, queries and picks
// read it, and they restore it from the persistent tier.
func (boardParts) restorable(snap Snap) (string, mounts.URI) { return "board", snap.BoardRead() }

// boardPartCatalog is the board's catalog of parts, built and kept by partCatalog, joined with its
// class layer (joinBoardCatalogs).
func (s *DesignViewService) boardPartCatalog(ctx context.Context, snap Snap) (*webapi.BoardPartCatalog, error) {
	board, err := s.boardGeometryCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	classes, err := s.boardClassCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	return joinBoardCatalogs(board, classes), nil
}

// boardGeometryCatalog is the board producer's own catalog, without the class layer.
func (s *DesignViewService) boardGeometryCatalog(ctx context.Context, snap Snap) (*webapi.BoardPartCatalog, error) {
	cat, err := s.partCatalog(ctx, snap, boardParts{}, "")
	if err != nil {
		if errors.Is(err, errNoCatalog) {
			return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
		}
		return nil, err
	}
	return cat.(*webapi.BoardPartCatalog), nil
}

// boardPartsAnswer is GetParts for the board, with every part in the store. It also hands out
// GetBoardCatalog's keys, so they open GetBoardLayers, GetBoardKeys and GetBoardFeatures as
// GetBoardCatalog's would.
func (s *DesignViewService) boardPartsAnswer(ctx context.Context, snap Snap, name string) (*webapi.GetPartsResponse, error) {
	board, err := s.boardGeometryCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	if err := s.ensureParts(ctx, snap, boardParts{}, "", board); err != nil {
		return nil, err
	}
	classes, err := s.boardClassCatalog(ctx, snap)
	if err != nil {
		return nil, err
	}
	if classes != nil {
		if err := s.ensureParts(ctx, snap, boardClassParts{}, "", classes); err != nil {
			return nil, err
		}
	}
	cat := joinBoardCatalogs(board, classes)
	s.rememberKey(ctx, "geometry", cat.GetGeometryKey(), name)
	s.rememberKey(ctx, "keys", cat.GetKeysKey(), name)
	tokens, err := s.partTokens(catalogRefs(cat))
	if err != nil {
		return nil, err
	}
	return &webapi.GetPartsResponse{Catalog: &webapi.GetPartsResponse_Board{Board: cat}, Tokens: tokens}, nil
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
		for _, r := range []*webapi.PartRef{lp.GetGeometry(), lp.GetKeys(), lp.GetFeatures(), lp.GetCopper()} {
			if r != nil {
				out = append(out, r)
			}
		}
	}
	for _, r := range []*webapi.PartRef{cat.GetStack(), cat.GetStackKeys(), cat.GetOutline(), cat.GetFootprints(), cat.GetNetIndex(), cat.GetDrills(), cat.GetPlacements()} {
		if r != nil {
			out = append(out, r)
		}
	}
	return out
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
		if err := s.readPart(ctx, snap, boardParts{}, "", lp.GetGeometry(), sheet); err != nil {
			return nil, err
		}
		out.LayerSheets = append(out.LayerSheets, sheet)
	}
	if req.GetStackData() && cat.GetStack() != nil {
		out.StackData = &geom.BoardStackView{}
		if err := s.readPart(ctx, snap, boardParts{}, "", cat.GetStack(), out.StackData); err != nil {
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
		if err := s.readPart(ctx, snap, boardParts{}, "", lp.GetKeys(), k); err != nil {
			return nil, err
		}
		out.LayerKeys = append(out.LayerKeys, k)
	}
	if req.GetStack() && cat.GetStackKeys() != nil {
		stack := &geom.BoardStackKeys{}
		if err := s.readPart(ctx, snap, boardClassParts{}, "", cat.GetStackKeys(), stack); err != nil {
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
	if err := s.readPart(ctx, snap, boardParts{}, "", cat.GetOutline(), outline); err != nil {
		return nil, err
	}
	out := &webapi.GetBoardFeaturesResponse{Outline: outline.GetPaths(), UnitsPerMm: cat.GetUnitsPerMm()}
	for _, lp := range partsFor(cat, req.GetLayers()) {
		if lp.GetFeatures() == nil {
			continue
		}
		set := &webapi.BoardFeatureSet{}
		if err := s.readPart(ctx, snap, boardParts{}, "", lp.GetFeatures(), set); err != nil {
			return nil, err
		}
		out.Features = append(out.Features, set.GetFeatures()...)
	}
	if req.GetParts() {
		fp := &webapi.BoardFootprints{}
		if err := s.readPart(ctx, snap, boardParts{}, "", cat.GetFootprints(), fp); err != nil {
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
