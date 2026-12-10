package service

import (
	"maps"
	"slices"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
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
