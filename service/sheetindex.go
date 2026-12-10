package service

import (
	"context"
	"maps"
	"slices"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// sheetIndexPart cuts a drawing's index into the part the sheets' producer writes beside the sheet
// parts (agni issue 2334): where indexDrawing says each ref-des, pin, net and bus is drawn, with
// the drawn net names drawnEntities reads. Every list is in key order, so one drawing writes the
// same bytes, and the part keeps its hash.
func sheetIndexPart(g *geom.SchematicGeometry, names netNames) *geom.SheetIndex {
	ix := indexDrawing(g, names)
	out := &geom.SheetIndex{Root: ix.root, WireIds: ix.wireIDs}
	at := map[string]uint32{}
	for i, sh := range g.GetSheets() {
		out.SheetIds = append(out.SheetIds, sh.GetId())
		at[sh.GetId()] = uint32(i) // #nosec G115 -- a drawing has far fewer sheets than a uint32 counts
	}
	idx := func(ids []string) []uint32 {
		out := make([]uint32, len(ids))
		for i, id := range ids {
			out[i] = at[id]
		}
		return out
	}
	entries := func(m map[string][]string) []*geom.SheetIndexEntry {
		var out []*geom.SheetIndexEntry
		for _, k := range slices.Sorted(maps.Keys(m)) {
			out = append(out, &geom.SheetIndexEntry{Key: k, Sheets: idx(m[k])})
		}
		return out
	}
	out.Components, out.Nets, out.Buses = entries(ix.comps), entries(ix.nets), entries(ix.buses)
	for _, k := range slices.Sorted(maps.Keys(ix.pins)) {
		ref, pin, _ := strings.Cut(k, "\x00")
		out.Pins = append(out.Pins, &geom.SheetIndexPin{RefDes: ref, Pin: pin, Sheets: idx(ix.pins[k])})
	}
	_, nets := drawnEntities(g)
	out.DrawnNets = slices.Sorted(maps.Keys(nets))
	placed := firstPlacements(g)
	for _, ref := range slices.Sorted(maps.Keys(placed)) {
		pl := placed[ref]
		out.Placements = append(out.Placements, &geom.SheetIndexPlacement{RefDes: ref, Sheet: at[pl.GetSheet()], X: int64(pl.GetX()), Y: int64(pl.GetY())})
	}
	return out
}

// indexFromPart is the sheetIndex a SheetIndex part holds, before the netlist's own sheet membership
// applies, and the components and nets it draws, as drawnEntities answers them.
func indexFromPart(p *geom.SheetIndex) (ix sheetIndex, drawnComps, drawnNets map[string]bool) {
	ids := p.GetSheetIds()
	sheets := func(at []uint32) []string {
		out := make([]string, 0, len(at))
		for _, i := range at {
			if int(i) < len(ids) {
				out = append(out, ids[i])
			}
		}
		return out
	}
	ix = sheetIndex{comps: map[string][]string{}, pins: map[string][]string{}, nets: map[string][]string{}, buses: map[string][]string{}, sheets: map[string]bool{}, root: p.GetRoot(), wireIDs: p.GetWireIds()}
	for _, id := range ids {
		ix.sheets[id] = true
	}
	drawnComps, drawnNets = map[string]bool{}, map[string]bool{}
	for _, e := range p.GetComponents() {
		ix.comps[e.GetKey()] = sheets(e.GetSheets())
		drawnComps[e.GetKey()] = true
	}
	for _, e := range p.GetPins() {
		ix.pins[pinKey(e.GetRefDes(), e.GetPin())] = sheets(e.GetSheets())
	}
	for _, e := range p.GetNets() {
		ix.nets[e.GetKey()] = sheets(e.GetSheets())
	}
	for _, e := range p.GetBuses() {
		ix.buses[e.GetKey()] = sheets(e.GetSheets())
	}
	for _, n := range p.GetDrawnNets() {
		drawnNets[n] = true
	}
	return ix, drawnComps, drawnNets
}

// sheetLocate is an index part as a request reads it: the index before the netlist's sheet
// membership applies, the components and nets the drawing draws, and each ref-des's first placement.
// The cache keeps one per index part and hands it to every request, so a request never changes it.
type sheetLocate struct {
	ix                    sheetIndex
	drawnComps, drawnNets map[string]bool
	placed                map[string]*webapi.DiffDesignsResponse_Placement
	bytes                 int64
}

func (l *sheetLocate) heapBytes() int64 { return l.bytes }

// newSheetLocate reads p into a sheetLocate.
func newSheetLocate(p *geom.SheetIndex) *sheetLocate {
	ix, comps, nets := indexFromPart(p)
	placed := map[string]*webapi.DiffDesignsResponse_Placement{}
	ids := p.GetSheetIds()
	for _, pl := range p.GetPlacements() {
		if int(pl.GetSheet()) < len(ids) {
			placed[pl.GetRefDes()] = &webapi.DiffDesignsResponse_Placement{Sheet: ids[pl.GetSheet()], X: float64(pl.GetX()), Y: float64(pl.GetY())}
		}
	}
	return &sheetLocate{ix: ix, drawnComps: comps, drawnNets: nets, placed: placed, bytes: protoHeapFactor * sizeOf(p)}
}

// A SheetPartsReader gives a snapshot's sheet index part (agni issue 2334), so a check, query,
// review, report, diff, trace or walk places its answers on sheets and reads no drawing. ok is false
// for a server without parts, a board-only design, or a catalog it could not read, and the caller
// reads the drawing then, as before.
type SheetPartsReader interface {
	sheetIndexPart(ctx context.Context, snap Snap) (l *sheetLocate, ok bool)
}

// sheetIndexPart implements SheetPartsReader over the default layout's sheet catalog, the drawing
// locating has always read. The decoded part is kept by its hash, so a later request decodes nothing.
func (s *DesignViewService) sheetIndexPart(ctx context.Context, snap Snap) (*sheetLocate, bool) {
	if !s.fromParts || snap.BoardOnly() || snap.Geometry.IsZero() {
		return nil, false
	}
	variant := defaultSheetVariant(snap)
	cat, err := s.sheetPartCatalog(ctx, snap, variant)
	if err != nil || cat.GetIndex() == nil {
		return nil, false
	}
	build := func(ctx context.Context) (any, error) {
		var p geom.SheetIndex
		if err := s.readPart(ctx, snap, sheetParts{}, variant, cat.GetIndex(), &p); err != nil {
			return nil, err
		}
		return newSheetLocate(&p), nil
	}
	var v any
	if c := cacheOf(LoaderOr(snap, s.loader)); c != nil {
		v, err = c.getByContent(ctx, cacheKey("sheetindexpart", cat.GetIndex().GetHash()), build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, false
	}
	return v.(*sheetLocate), true
}

// sheetSource is what a request places its answers on sheets from: the drawing, as read before
// parts, or a snapshot's index part. Neither, as for a netlist-only or board-only design, places
// nothing but the netlist's own sheet membership.
type sheetSource struct {
	g          *geom.SchematicGeometry
	part       *sheetLocate
	unreadable bool
}

// drawingSource is a sheetSource over a drawing.
func drawingSource(g *geom.SchematicGeometry, unreadable bool) sheetSource {
	return sheetSource{g: g, unreadable: unreadable}
}

// sheetsOf is the index part parts gives for snap, or the drawing drawing reads when it gives none.
func sheetsOf(ctx context.Context, parts SheetPartsReader, snap Snap, drawing func() (*geom.SchematicGeometry, bool)) sheetSource {
	if parts != nil {
		if l, ok := parts.sheetIndexPart(ctx, snap); ok {
			return sheetSource{part: l}
		}
	}
	g, unreadable := drawing()
	return drawingSource(g, unreadable)
}

// drawn reports a source that draws the schematic.
func (s sheetSource) drawn() bool { return s.g != nil || s.part != nil }

// index is the sheet index with m's own sheet membership applied, as indexSheets answers it.
func (s sheetSource) index(m NetSource) sheetIndex {
	if s.part == nil {
		ix := indexSheets(s.g, m)
		ix.unreadable = s.unreadable
		return ix
	}
	ix := s.part.ix
	ix.nets = maps.Clone(ix.nets)
	ix.applyNetSheets(m)
	ix.unreadable = s.unreadable
	return ix
}

// drawnEntities is drawnEntities over the source, and nil maps when it draws nothing.
func (s sheetSource) drawnEntities() (comps, nets map[string]bool) {
	switch {
	case s.part != nil:
		return s.part.drawnComps, s.part.drawnNets
	case s.g != nil:
		return drawnEntities(s.g)
	}
	return nil, nil
}

// firstPlacements is each ref-des's first placement, and nil when the source draws nothing.
func (s sheetSource) firstPlacements() map[string]*webapi.DiffDesignsResponse_Placement {
	switch {
	case s.part != nil:
		return s.part.placed
	case s.g != nil:
		return firstPlacements(s.g)
	}
	return nil
}
