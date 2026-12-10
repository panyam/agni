package service

import (
	"context"

	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/geomath"
)

// netNames joins a drawing that names its nets to the design's net ids. A board file and an EDIF
// schematic export both name a net and carry no id, while a finding names its net by id. So a
// drawn net takes the id of the design's one net with its name. A name that two nets share is
// joined by the pins the wire ends on (idsByPin, agni issue 1208), and a wire whose pins don't
// settle it joins neither net.
type netNames struct {
	idByName map[string]string
	nameByID map[string]string
	shared   map[string]bool
	// idsByPin maps a {ref_des, pin} to the ids of the nets that join it.
	idsByPin map[[2]string][]string
}

// readNetNames reads the snapshot's netlist through its loader with its options, so the ids match
// the ones the design's findings carry. A design that fails to read joins nothing, since the
// drawing still draws and only the id join is lost.
func (s *DesignViewService) readNetNames(ctx context.Context, snap Snap) netNames {
	d, err := LoaderOr(snap, s.loader).Design(ctx, snap.Netlist, snap.Overlay.ReadOptions()...)
	if err != nil {
		return netNames{}
	}
	return netNamesOf(d.GetNets())
}

// netNamesOf indexes nets by name, by id and by the pins they join.
func netNamesOf(nets []*ir.Net) netNames {
	n := netNames{idByName: map[string]string{}, nameByID: map[string]string{}, shared: map[string]bool{}, idsByPin: map[[2]string][]string{}}
	for _, net := range nets {
		name, id := net.GetName(), net.GetId()
		if name == "" || id == "" {
			continue
		}
		if prev, ok := n.idByName[name]; ok && prev != id {
			n.shared[name] = true
		}
		n.idByName[name] = id
		n.nameByID[id] = name
		for _, c := range net.GetConnections() {
			k := [2]string{c.GetComponentRef(), c.GetPinRef()}
			n.idsByPin[k] = append(n.idsByPin[k], id)
		}
	}
	return n
}

// id answers the design's net id for a drawn net name, or "" for a name two nets share or no net
// has.
func (n netNames) id(name string) string {
	if n.shared[name] {
		return ""
	}
	return n.idByName[name]
}

// withWireNetIDs returns the sheet with each named wire keyed by its net's id (agni issue 1443).
// Only a name-only canvas is stamped, such as a companion .eds, whose wires name their nets and
// carry no id. A KiCad sheet's wires carry ids already, and the sheet comes back unchanged. The
// stamped sheet is a copy, because the geometry is a cached read shared by every request.
//
// So a packed wire key carries the id, and the WebGL canvas, which matches a highlight against
// the packed keys in the page, lights a finding's net as the SVG overlay does.
func (s *DesignViewService) withWireNetIDs(ctx context.Context, snap Snap, g *geom.SchematicGeometry, sheet *geom.SheetGeometry) *geom.SheetGeometry {
	if !nameOnlyCanvas(g) {
		return sheet
	}
	return stampWireNetIDs(g, sheet, s.readNetNames(ctx, snap))
}

// stampWireNetIDs keys each named wire of sheet by its net's id. A name the design gives one net
// takes that net's id. A name two nets share takes the id of the one net of that name that joins
// a pin the wire touches, so one of two same-named nets lights alone (agni issue 1208). A wire
// touching no such pin, or pins of both nets, keeps no id.
func stampWireNetIDs(g *geom.SchematicGeometry, sheet *geom.SheetGeometry, names netNames) *geom.SheetGeometry {
	if len(names.idByName) == 0 {
		return sheet
	}
	out := proto.Clone(sheet).(*geom.SheetGeometry)
	var pins map[[2]int64][][2]string
	for _, w := range out.GetWires() {
		if isBusWire(w) || w.GetNetId() != "" {
			continue
		}
		if !names.shared[w.GetNet()] {
			w.NetId = names.id(w.GetNet())
			continue
		}
		if pins == nil {
			pins = placedPins(g, out)
		}
		w.NetId = names.idByPins(w, pins)
	}
	return out
}

// placedPins maps each point of sheet where a placed symbol's pin connects to the {ref_des, pin}
// pairs there.
func placedPins(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) map[[2]int64][][2]string {
	syms := geomath.IndexSymbols(g)
	out := map[[2]int64][][2]string{}
	for _, pl := range sheet.GetPlacements() {
		if pl.GetRefDes() == "" {
			continue
		}
		sym := syms.SymbolFor(pl)
		for _, pin := range sym.GetPins() {
			if p := geomath.PlacePin(pl.GetTransform(), pin); p != nil {
				k := [2]int64{p.GetX(), p.GetY()}
				out[k] = append(out[k], [2]string{pl.GetRefDes(), pin.GetPortRef()})
			}
		}
	}
	return out
}

// idByPins answers the id of the one net named as w is that joins a pin at one of w's points, or ""
// when no such net or several do.
func (n netNames) idByPins(w *geom.WireGeometry, pins map[[2]int64][][2]string) string {
	found := ""
	for _, pl := range w.GetPolylines() {
		for _, p := range pl.GetPoints() {
			for _, pin := range pins[[2]int64{p.GetX(), p.GetY()}] {
				for _, id := range n.idsByPin[pin] {
					if n.nameByID[id] != w.GetNet() {
						continue
					}
					if found != "" && found != id {
						return ""
					}
					found = id
				}
			}
		}
	}
	return found
}

func isBusWire(w *geom.WireGeometry) bool {
	k := w.GetKind()
	return k == geom.WireGeometry_KIND_BUS || k == geom.WireGeometry_KIND_BUS_ENTRY
}

// sharedNameSpecs keeps a highlight lighting a net whose name another net shares, when a wire of
// that name on sheet kept no id after stampWireNetIDs. A spec naming the net by id alone would match
// nothing there. It adds the net's name to the spec, as the page's resolveHighlights joins an id-less
// wire through the finding's own name. Every wire of that name then lights. A name whose wires all
// took ids from their pins adds nothing, so one of two same-named nets lights alone (agni issue
// 1208). A spec with no such id, and every spec on a canvas whose wires carry ids, pass unchanged.
func sharedNameSpecs(names netNames, sheet *geom.SheetGeometry, specs []*geom.HighlightSpec) []*geom.HighlightSpec {
	if len(names.shared) == 0 {
		return specs
	}
	idless := map[string]bool{}
	for _, w := range sheet.GetWires() {
		if w.GetNetId() == "" && names.shared[w.GetNet()] {
			idless[w.GetNet()] = true
		}
	}
	return specsForSharedNames(names, idless, specs)
}

// specsForSharedNames is sharedNameSpecs over the shared names a sheet's wires carry with no id,
// idless, read from the drawing or from a packed sheet's keys (agni issue 2334).
func specsForSharedNames(names netNames, idless map[string]bool, specs []*geom.HighlightSpec) []*geom.HighlightSpec {
	if len(names.shared) == 0 {
		return specs
	}
	out := make([]*geom.HighlightSpec, len(specs))
	for i, sp := range specs {
		out[i] = sp
		var add []string
		seen := map[string]bool{}
		for _, nm := range sp.GetNets() {
			seen[nm] = true
		}
		for _, id := range sp.GetNetIds() {
			if nm := names.nameByID[id]; nm != "" && idless[nm] && !seen[nm] {
				add = append(add, nm)
				seen[nm] = true
			}
		}
		if len(add) > 0 {
			cp := proto.Clone(sp).(*geom.HighlightSpec) // don't mutate the request's specs
			cp.Nets = append(cp.Nets, add...)
			out[i] = cp
		}
	}
	return out
}
