package kicad

import (
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/num"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/geomath"
	"github.com/panyam/agni/internal/netgraph"
)

// schNets extracts the nets from a schematic's geometry. A .kicad_sch stores connectivity
// implicitly (wires are segments, pins sit at symbol-relative coordinates, labels and power symbols
// name a point), so nets are computed by feeding wires, net-name anchors and absolute pin positions
// into the shared solver in internal/netgraph, as the xschem and gEDA readers do.
//
// Each lib pin is mapped to sheet coordinates with geomath.ApplyTransform, the transform that the
// renderer draws with (C17), so a pin ends up on the wire endpoint it connects to. Wires, labels and
// pins all go through the same coordinate conversion so coincident points compare equal.
//
// The last return is the nets holding a lone point, which a pin lost to an unresolved symbol may have
// joined (netgraph.LoneNets, agni issue 88).
func schNets(root *node, src string, syms *symLibCache) ([]*ir.Net, []*ir.DanglingEndpoint, []*ir.DanglingEndpoint, []*ir.JoinedTap, []string, []*ir.WireEndpoint) {
	var in netInputs
	collectSheetNets(root, sheetScope{src: src, syms: syms}, &in)
	built, dangles, _, pointNets := netgraph.BuildWithPoints(in.wires, in.anchors, in.pins, in.terminals, kicadNaming)
	lone := netgraph.UnionSorted(netgraph.LoneNets(in.wires, in.anchors, in.pins, in.terminals, pointNets),
		netgraph.StrandedJunctionNets(in.wires, in.anchors, in.pins, in.terminals, pointNets, in.lostBoxes))
	// KiCad omits a named-but-pinless net (a label on a dangling wire), so drop it before emission.
	kept := built[:0]
	for _, n := range built {
		if len(n.Conns) > 0 {
			kept = append(kept, n)
		}
	}
	place := func(ds []netgraph.Dangle) []*ir.DanglingEndpoint { return netgraph.IRDangles(ds, src, "kicad-uuid") }
	return netgraph.IRNets(kept, src), place(dangles), in.noJunction, in.joinedTaps, lone,
		netgraph.IRWireEndpoints(in.endpoints(), place)
}

// Anchor ranks for KiCad net naming, which netgraph resolves lowest first and, between equal
// ranks, alphabetically (netgraph.Options.AlphaTies). They follow KiCad's driver priority (agni
// issue 1019). A design-wide name (a global label or a power symbol) beats any sheet-scoped name, and
// among those a local label beats a hierarchical label, which beats a sheet pin. Global labels and
// power symbols share rank 0, because the alias rules read 0 as "design-wide" (netgraph.AttrAliases);
// KiCad also prefers a global label to a power symbol, which only matters when both name one net. A
// sheet-scoped rank adds the sheet's depth, because KiCad prefers the name nearer the root at equal
// priority. rankJoin names nothing and exists only to union a promoted bus member with its
// parent's. See docsite/content/architecture/net-solving.md#name-scoping.
//
// rankBusMember names a member of a bus that crosses an unlabelled parent bus, group or vector (agni
// issue 1954). KiCad names every net on such a bus after the bus's member, and the bus takes its
// name from the best label on its chain. A net tapped off the bus keeps its own label only when that
// label is global or a power symbol, so the rank sits between those and a local label.
const (
	rankGlobal    = 0   // global labels
	rankPower     = 0   // power-symbol rails, design-wide like a global label
	rankBusMember = 50  // a crossing bus's member, named after the bus's winning label
	rankLocal     = 100 // local labels, plus sheet depth
	rankHier      = 200 // hierarchical labels, plus sheet depth
	rankSheetPin  = 300 // a parent's sheet pin, plus sheet depth
	rankJoin      = 900
)

// kicadNaming is the netgraph naming every KiCad build uses, so a net's name is KiCad's own.
var kicadNaming = netgraph.Options{AlphaTies: true}

// netName spells a label the way KiCad spells the net it names. It resolves the label's escapes,
// then escapes a slash again and drops line breaks. So "FTDI_CBUS0{slash}SDA" is kept as written,
// and the "/" separating a sheet path from a name does not collide with one inside it.
func netName(raw string) string {
	return netNameEscapes.Replace(unescapeName(raw))
}

// netNameEscapes and kicadEscapes are built once. A Replacer builds its lookup table on first use,
// and building one per name cost about 130 MB per open step on Jetson (agni 2130).
var netNameEscapes = strings.NewReplacer("/", "{slash}", "\n", "", "\r", "")

// sheetScope places one sheet INSTANCE's geometry inside a design-wide net solve (WS1-018). The
// zero value is the plain single-sheet read, with no offset, bare local names and first-entry ref
// resolution. The hierarchy walk gives each instance a disjoint grid offset so wires only join
// within their own sheet, its sheet path as a prefix for sheet-scoped labels, and its KiCad
// instances path for per-instance ref-des resolution of reused sheet files.
type sheetScope struct {
	offset   netgraph.Point
	prefix   string // "" for the root sheet, whose locals are left bare to match KiCad net names
	instPath string
	src      string // this instance's source file, for collector-emitted diagnostics
	syms     *symLibCache
	wirePfx  string // per-instance wire-id namespace for the WS1-022 wire->net map; "" means bare uuid
	// promoted maps a sheet-scoped name to the name it takes INSTEAD of this instance's
	// qualification, for members of a bus vector that entered through a bus sheet pin. So `AN0`
	// inside a sub-sheet reached by `AN[0..7]` is the PARENT's `AN0` (agni issue 561). Nil on the
	// root and on any instance that no bus enters, which is the common case.
	promoted map[string]promotion
}

// promotion holds the parent's name that a promoted bus member unions with, and that name's rank as
// a candidate. The rank is a local label's when the parent draws a label for the bus. Otherwise it is
// rankJoin, a join that names nothing.
//
// driver is the member's KiCad name when the parent's bus is unlabelled, such as "/Alpha/X.SDA" (agni
// issue 1954). It names the net at rankBusMember beside the join, and it is empty otherwise.
type promotion struct {
	name   string
	rank   int
	driver string
}

func (sc sheetScope) at(p netgraph.Point) netgraph.Point {
	return netgraph.Point{X: p.X + sc.offset.X, Y: p.Y + sc.offset.Y}
}

// wireID namespaces a wire uuid to this sheet instance for the wire->net map, because a reused
// sub-sheet's wires share uuids across instances and the bare uuid would collapse them (WS1-022).
// An empty uuid is returned empty. A single-sheet read leaves wirePfx empty and gets the bare uuid.
func (sc sheetScope) wireID(uuid string) string {
	if uuid == "" || sc.wirePfx == "" {
		return uuid
	}
	return sc.wirePfx + "\x00" + uuid
}

// local qualifies a sheet-scoped name as KiCad does: "/X" on the root and "/<sheet path>/X" on a
// sub-sheet instance, the spelling that the board reader produces too, so schematic-vs-board joins
// agree. A bus member that entered through a bus sheet pin keeps this qualified name; join gives
// the parent's name that the member must union with.
func (sc sheetScope) local(name string) string {
	return sc.prefix + "/" + name
}

// join returns the parent's name that a promoted bus member unions with (agni issue 561), if name
// is one.
func (sc sheetScope) join(name string) (promotion, bool) {
	p, ok := sc.promoted[name]
	return p, ok
}

// depth is the instance's distance from the root sheet, which orders equal-priority names.
func (sc sheetScope) depth() int {
	return strings.Count(sc.prefix, "/")
}

// localAnchors returns a sheet-scoped label's anchor at the given rank, plus the join anchor that a
// promoted bus member needs to union with its parent's member.
func (sc sheetScope) localAnchors(at netgraph.Point, name string, rank int, external bool) []netgraph.Anchor {
	out := []netgraph.Anchor{{At: at, Label: sc.local(name), External: external, Rank: rank + sc.depth()}}
	if p, ok := sc.join(name); ok {
		out = append(out, netgraph.Anchor{At: at, Label: p.name, Rank: p.rank})
		if p.driver != "" {
			out = append(out, netgraph.Anchor{At: at, Label: p.driver, Rank: rankBusMember})
		}
	}
	return out
}

// netInputs accumulates the connectivity solver's inputs across one or more sheet
// instances; one netgraph.Build call solves whatever was collected.
type netInputs struct {
	wires     []netgraph.Wire
	anchors   []netgraph.Anchor
	pins      []netgraph.Pin
	terminals []netgraph.Point
	// terminalKinds names each terminal ("junction", "no_connect", ...) so a wire end that lands on
	// one can say which (agni issue 420).
	terminalKinds map[netgraph.Point]string
	// drawnEnds holds the wire ends as drawn, before splitting. A split point mid-span is an end of
	// both halves but no wire end anybody drew, so the examined endpoints leave it out.
	drawnEnds map[netgraph.Point]bool
	// noJunction holds the WS1-012 endpoint-on-body diagnostics in SHEET-frame coordinates,
	// collected before the walk's offset.
	noJunction []*ir.DanglingEndpoint
	// joinedTaps lists the WS1-012 taps that something DOES join. They are the other half of
	// noJunction, so the rule over them partitions rather than filters (agni issue 420).
	joinedTaps []*ir.JoinedTap
	// lostBoxes are the areas around placements whose symbol did not resolve, where a lost pin may
	// have sat on a junction dot (agni issue 1978).
	lostBoxes []netgraph.Box
}

// endpoints classifies every drawn wire end once the walk has collected all its sheets. A point
// that splitting made an end of two halves is left out, since nobody drew a wire end there. An end
// that landed on nothing is always kept, so the ends with no landing are exactly Build's dangles.
func (in *netInputs) endpoints() []netgraph.Endpoint {
	var out []netgraph.Endpoint
	for _, e := range netgraph.Endpoints(in.wires, in.anchors, in.pins, in.terminals, in.terminalKinds) {
		if e.Kind == "" || in.drawnEnds[e.At] {
			out = append(out, e)
		}
	}
	return out
}

// collectSheetNets gathers one sheet instance's wires, anchors, pins and terminals into in, placed
// by sc. Both the single-sheet read (schNets, zero scope) and the hierarchy walk go through it, so
// the two cannot drift. Everything is collected in SHEET-frame coordinates and offset on append,
// because wire splitting would overflow int64 in the walk's offset bands (see splitWiresAt).
func collectSheetNets(root *node, sc sheetScope, in *netInputs) {
	var wires []netgraph.Wire
	var anchors []netgraph.Anchor
	var pins []netgraph.Pin
	var terminals []netgraph.Point
	termKinds := map[netgraph.Point]string{}
	var lostBoxes []netgraph.Box
	var onWire []netgraph.Point // points that bind anywhere ALONG a wire, not only at its ends
	// joins records WHAT binds at each on-wire point, for the joined-tap half of the T-tap diagnostic
	// (agni issue 420). Junction dots are collected before labels and the label branches do not
	// overwrite, so a dot wins over a label at the same point. A reviewer checks for the dot.
	joins := map[netgraph.Point]tapJoin{}

	// Each (wire (pts (xy ..) (xy ..) ..)) becomes a segment per consecutive point pair, with the
	// wire's uuid, so a dangling endpoint can point back at it, and its key in the wire->net map,
	// qualified per instance by sc.wireID.
	for _, w := range root.Children("wire") {
		pts := xyPoints(w.Child("pts"), sheetPt)
		id := uuidOf(w)
		key := sc.wireID(id)
		for i := 0; i+1 < len(pts); i++ {
			wires = append(wires, netgraph.Wire{A: gp(pts[i]), B: gp(pts[i+1]), Id: id, Key: key})
		}
	}

	// A wire ending on a junction dot (connected) or a no-connect flag (intentionally open) is not
	// dangling, so both are terminals. The no-connect points are also kept in ncPts, because a marker
	// ON a pin's connect point declares that pin intentionally unconnected (WS1-019). The pin
	// collection below stamps that onto netgraph.Pin.NoConnect.
	ncPts := map[netgraph.Point]bool{}
	for _, tag := range []string{"junction", "no_connect"} {
		for _, t := range root.Children(tag) {
			if at := sheetPt(t.Child("at")); at != nil {
				p := gp(at)
				terminals = append(terminals, p)
				if _, named := termKinds[p]; !named {
					termKinds[p] = tag
				}
				if tag == "no_connect" {
					ncPts[p] = true
				} else {
					onWire = append(onWire, p) // a junction dot joins the wires it sits on
					joins[p] = tapJoin{kind: "junction"}
				}
			}
		}
	}
	// A bus entry joins a wire to a bus, so a wire ending on either of its two ends is connected rather
	// than dangling (agni issue 808). It contributes terminals only. The wire's own label says which
	// bus member the wire carries, and the entry does not, so the entry joins no net here. Without this
	// every wire drawn to a bus entry was a dangling endpoint, 428 of them on one 17-sheet board.
	for _, e := range root.Children("bus_entry") {
		for _, p := range busEntryPoints(e) {
			terminals = append(terminals, gp(p))
			if _, named := termKinds[gp(p)]; !named {
				termKinds[gp(p)] = "bus_entry"
			}
		}
	}
	// A hierarchical sheet's pins are ports to its sub-sheet, so a wire ending on one is not
	// dangling. The single-sheet read stops there, having no child file. The hierarchy walk ALSO
	// emits a port anchor at this point, joining the parent net to the child's hierarchical label.
	for _, sh := range root.Children("sheet") {
		for _, p := range sh.Children("pin") {
			if at := sheetPt(p.Child("at")); at != nil {
				terminals = append(terminals, gp(at))
				if _, named := termKinds[gp(at)]; !named {
					termKinds[gp(at)] = "sheet_pin"
				}
			}
		}
	}

	// Anchors from labels. A local label is sheet-scoped and qualified by the instance prefix. A
	// global label is design-wide, bare, and External, since it may continue into sheets that this
	// read did not cover (a complete project walk downgrades that, WS1-017). A hierarchical label is
	// the child half of a parent sheet-pin port, so on the walk it takes the SAME qualified name that
	// the parent's port anchor emits and is not External. On a single-sheet read (empty prefix) it
	// keeps its bare name and is marked External, because the binding parent, if any, was not read.
	//
	// Suppose a local label shares its text with a global label or a power symbol on the SAME sheet
	// instance. The local label joins that design-wide net as well, as KiCad 10 does. KiCad 10 also
	// warns about the pair (same_local_global_label). A local label on a sheet with no such name is
	// still sheet-scoped (agni issue 1234).
	libPins := libPinIndex(root, sc.syms)
	legacy := legacyPowerNames(root)
	wide := designWideNames(root, sc, libPins, legacy)
	for _, l := range root.Children("label") {
		if at := sheetPt(l.Child("at")); at != nil {
			name := netName(atomOf(l.Arg(1)))
			anchors = append(anchors, sc.localAnchors(gp(at), name, rankLocal, false)...)
			if wide[name] {
				anchors = append(anchors, netgraph.Anchor{At: gp(at), Label: name, Rank: rankGlobal})
			}
			onWire = append(onWire, gp(at))
			if _, seen := joins[gp(at)]; !seen {
				joins[gp(at)] = tapJoin{kind: "label", label: sc.local(netName(atomOf(l.Arg(1))))}
			}
		}
	}
	for _, l := range root.Children("global_label") {
		if at := sheetPt(l.Child("at")); at != nil {
			anchors = append(anchors, netgraph.Anchor{At: gp(at), Label: netName(atomOf(l.Arg(1))), External: true, Rank: rankGlobal})
			onWire = append(onWire, gp(at))
			if _, seen := joins[gp(at)]; !seen {
				joins[gp(at)] = tapJoin{kind: "label", label: netName(atomOf(l.Arg(1)))}
			}
		}
	}
	for _, l := range root.Children("hierarchical_label") {
		if at := sheetPt(l.Child("at")); at != nil {
			anchors = append(anchors, sc.localAnchors(gp(at), netName(atomOf(l.Arg(1))), rankHier, sc.prefix == "")...)
			onWire = append(onWire, gp(at))
			if _, seen := joins[gp(at)]; !seen {
				joins[gp(at)] = tapJoin{kind: "label", label: sc.local(netName(atomOf(l.Arg(1))))}
			}
		}
	}

	// A placed real component contributes its pins. A power symbol (#PWR) is not a physical
	// component, and its pin is a net-name anchor named by powerSymbolName (GND, +5V). A power
	// FLAG (#FLG, value "PWR_FLAG") only asserts a net is driven and does NOT name it, so it
	// contributes an anchor with an empty label (a pinless junction).
	for _, ps := range root.Children("symbol") {
		ref := symbolRefAt(ps, sc.instPath)
		if ref == "" {
			continue
		}
		t := kicadTransform(ps)
		local := libPins.forUnit(symbolKey(ps), unitOf(ps))
		if ref[0] == '#' {
			name := powerSymbolName(ps, local, legacy)
			isFlag := name == "PWR_FLAG" // a directive asserting the net is driven, not a net name
			if isFlag {
				name = ""
			}
			for _, pp := range local {
				at := gp(geomath.ApplyTransform(t, pp.loc))
				anchors = append(anchors, netgraph.Anchor{At: at, Label: name, Driver: isFlag, External: !isFlag, Rank: rankPower})
				// The symbol's pin ALSO becomes a typed virtual connection (WS1-014) with
				// the power evidence that rules reason over. A PWR_FLAG's power_out pin is the
				// driver, and a rail symbol's power_in pin is KiCad's "this rail wants a
				// driver" declaration. The virtual component (#PWR05) never enters
				// Components, so the direction goes in ir.Connection.attributes["direction"].
				if d := powerDir(pp.etype); d != "" {
					pins = append(pins, netgraph.Pin{At: at, Comp: ref, Pin: pp.designator, Dir: d})
				}
			}
			continue
		}
		if len(local) == 0 && libPins.lost(symbolKey(ps)) {
			if box, ok := lostPlacementBox(ps); ok {
				lostBoxes = append(lostBoxes, box)
			}
			continue
		}
		multi := libPins.multiUnit(symbolKey(ps))
		onBoard := ps.Child("on_board") == nil || atomOf(ps.Child("on_board").Arg(1)) != "no"
		for _, pp := range local {
			at := gp(geomath.ApplyTransform(t, pp.loc))
			pin := netgraph.Pin{At: at, Comp: ref, Pin: pp.designator, NoConnect: ncPts[at]}
			if onBoard {
				pin.AutoName, pin.NCName = pinNetNames(ref, unitOf(ps), multi, pp, local)
			}
			pins = append(pins, pin)
		}
	}

	// KiCad attaches LABELS and JUNCTION DOTS anywhere ALONG a wire while the solver unions by point
	// identity, so each wire is split at those on-body points. PINS and other wires' endpoints are
	// NOT split candidates. See docsite/content/architecture/net-solving.md#kicad-connection-point-semantics.
	// The joined taps must be found BEFORE the split, because afterwards a dotted or labeled tap is an
	// endpoint of both wires and looks like a point no wire crossed (agni issue 420). segments is
	// counted after, since a tap joins the wire halves that the split creates.
	preSplit := wires
	wires = splitWiresAt(wires, onWire)
	segments := map[netgraph.Point]int{}
	for _, w := range wires {
		segments[w.A]++
		segments[w.B]++
	}
	in.joinedTaps = append(in.joinedTaps, joinedTapsOnSheet(joinedTaps(preSplit, joins, segments, sc.src), sc.prefix)...)

	// WS1-012: after the split a dotted or labeled touch point is an endpoint of both wires, so an
	// endpoint still INTERIOR to another segment's body is the silent T-tap, drawn as connected and
	// electrically two nets. Crossings with no endpoint at the meet never flag, since KiCad does not
	// connect crossings and the drawing does not suggest it.
	noJunction := onSheet(noJunctionEndpoints(wires, sc.src), sc.prefix)
	in.noJunction = append(in.noJunction, noJunction...)
	// The on-body endpoints also become solver terminals, so the dangling check leaves them to
	// wire-no-junction's more specific diagnosis instead of both rules reporting the same point.
	for _, e := range noJunction {
		terminals = append(terminals, netgraph.Point{X: e.X, Y: e.Y})
		if _, named := termKinds[netgraph.Point{X: e.X, Y: e.Y}]; !named {
			termKinds[netgraph.Point{X: e.X, Y: e.Y}] = "wire_body"
		}
	}

	for _, w := range wires {
		in.wires = append(in.wires, netgraph.Wire{A: sc.at(w.A), B: sc.at(w.B), Label: w.Label, Id: w.Id, Key: w.Key, Sheet: sc.prefix})
	}
	// Every wire and anchor names its sheet instance, so the solver can tell two cases apart. In one,
	// a wire on this sheet joins two labels. In the other, only a parent sheet straps the two labels
	// together (agni issue 1249).
	for _, a := range anchors {
		a.At = sc.at(a.At)
		a.Sheet = sc.prefix
		in.anchors = append(in.anchors, a)
	}
	for _, p := range pins {
		p.At = sc.at(p.At)
		in.pins = append(in.pins, p)
	}
	if in.terminalKinds == nil {
		in.terminalKinds, in.drawnEnds = map[netgraph.Point]string{}, map[netgraph.Point]bool{}
	}
	for _, t := range terminals {
		in.terminals = append(in.terminals, sc.at(t))
		if k, ok := termKinds[t]; ok {
			in.terminalKinds[sc.at(t)] = k
		}
	}
	for _, w := range preSplit {
		in.drawnEnds[sc.at(w.A)], in.drawnEnds[sc.at(w.B)] = true, true
	}
	for _, bx := range lostBoxes {
		in.lostBoxes = append(in.lostBoxes, netgraph.Box{Min: sc.at(bx.Min), Max: sc.at(bx.Max)})
	}
}

// endpointsOnBody reports every wire endpoint lying strictly inside another segment's body, with the
// id of the wire the endpoint belongs to. O(endpoints x segments) with the bbox early-out in
// onSegment, the same cost class as the split pass.
//
// Both halves of the T-tap diagnostic run this one definition at two points in the pipeline, so the
// halves form a partition. Run POST-split it yields the silent taps, since a junction dot or a
// mid-span label has already made a joined tap an endpoint of both wires. Run PRE-split it yields
// every tap, joined or not.
func endpointsOnBody(wires []netgraph.Wire) []bodyTap {
	var out []bodyTap
	seen := map[netgraph.Point]bool{}
	for _, w := range wires {
		for _, p := range []netgraph.Point{w.A, w.B} {
			if seen[p] {
				continue
			}
			for _, o := range wires {
				if o.Id == w.Id {
					continue // a polyline's own corners are endpoints of both halves
				}
				if onSegment(o.A, o.B, p) {
					seen[p] = true
					out = append(out, bodyTap{At: p, WireId: w.Id})
					break
				}
			}
		}
	}
	return out
}

// bodyTap is one wire endpoint sitting inside another wire's body, before anything decides whether
// the two are joined.
type bodyTap struct {
	At     netgraph.Point
	WireId string
}

// noJunctionEndpoints reports the taps with NOTHING joining them (post-split, sheet frame). These
// are the silent T-taps that the rule reports.
func noJunctionEndpoints(wires []netgraph.Wire, src string) []*ir.DanglingEndpoint {
	var out []*ir.DanglingEndpoint
	for _, t := range endpointsOnBody(wires) {
		out = append(out, &ir.DanglingEndpoint{X: t.At.X, Y: t.At.Y, Prov: tapProv(t.WireId, src)})
	}
	return out
}

// joinedTaps reports the taps that ARE joined (pre-split, sheet frame), naming the construct that
// joined them (agni issue 420). joins maps a point to whatever binds along a wire there; segments
// counts the wire ends meeting at the point once the split has run. Callers run it pre-split,
// because after the split a joined tap is indistinguishable from a point that no wire crossed.
func joinedTaps(wires []netgraph.Wire, joins map[netgraph.Point]tapJoin, segments map[netgraph.Point]int, src string) []*ir.JoinedTap {
	var out []*ir.JoinedTap
	for _, t := range endpointsOnBody(wires) {
		j, ok := joins[t.At]
		if !ok {
			continue // nothing joins this tap; noJunctionEndpoints reports it after the split
		}
		out = append(out, &ir.JoinedTap{
			X: t.At.X, Y: t.At.Y,
			JoinKind: j.kind, Label: j.label,
			Segments: num.Int32(segments[t.At]),
			Prov:     tapProv(t.WireId, src),
		})
	}
	return out
}

// tapJoin records what binds a point along a wire. That is an explicit junction dot, or a label
// whose text names the net there.
type tapJoin struct {
	kind  string // "junction" | "label"
	label string
}

func tapProv(wireID, src string) *ir.Provenance {
	prov := &ir.Provenance{SourceFile: src}
	if wireID != "" {
		prov.NativeId, prov.NativeIdKind = wireID, kicadNativeIDKind
	}
	return prov
}

// splitWiresAt splits wire segments at the given points where a point lies strictly
// inside a segment (collinear, between the endpoints). Sheet-frame coordinates only, because
// the collinearity cross product needs |coord| well under sqrt(MaxInt64). Sheet coordinates
// satisfy that, and the hierarchy walk's offset bands do not.
func splitWiresAt(wires []netgraph.Wire, pts []netgraph.Point) []netgraph.Wire {
	return splitWiresAtSet(wires, pointSet(pts))
}

// pointSet is pts as a set, for splitWiresAtSet.
func pointSet(pts []netgraph.Point) map[netgraph.Point]bool {
	uniq := make(map[netgraph.Point]bool, len(pts))
	for _, p := range pts {
		uniq[p] = true
	}
	return uniq
}

// splitWiresAtSet is splitWiresAt with the points already a set. A caller that splits many wires
// one at a time at the same points builds the set once (agni issue 2136).
func splitWiresAtSet(wires []netgraph.Wire, uniq map[netgraph.Point]bool) []netgraph.Wire {
	var out []netgraph.Wire
	for _, w := range wires {
		var hits []netgraph.Point
		for p := range uniq {
			if onSegment(w.A, w.B, p) {
				hits = append(hits, p)
			}
		}
		if len(hits) == 0 {
			out = append(out, w)
			continue
		}
		// Order the cut points along the segment, then emit the chain.
		sort.Slice(hits, func(i, j int) bool {
			di := absI64(hits[i].X-w.A.X) + absI64(hits[i].Y-w.A.Y)
			dj := absI64(hits[j].X-w.A.X) + absI64(hits[j].Y-w.A.Y)
			return di < dj
		})
		prev := w.A
		for _, h := range hits {
			out = append(out, netgraph.Wire{A: prev, B: h, Label: w.Label, Id: w.Id, Key: w.Key})
			prev = h
		}
		out = append(out, netgraph.Wire{A: prev, B: w.B, Label: w.Label, Id: w.Id, Key: w.Key})
	}
	return out
}

// onSegment reports whether p lies strictly inside segment ab (collinear and between,
// excluding the endpoints, which already union by point identity).
func onSegment(a, b, p netgraph.Point) bool {
	if p == a || p == b {
		return false
	}
	if p.X < min64(a.X, b.X) || p.X > max64(a.X, b.X) || p.Y < min64(a.Y, b.Y) || p.Y > max64(a.Y, b.Y) {
		return false
	}
	if (b.X-a.X)*(p.Y-a.Y) != (b.Y-a.Y)*(p.X-a.X) {
		return false
	}
	dot := (p.X-a.X)*(b.X-a.X) + (p.Y-a.Y)*(b.Y-a.Y)
	if dot <= 0 {
		return false
	}
	length2 := (b.X-a.X)*(b.X-a.X) + (b.Y-a.Y)*(b.Y-a.Y)
	return dot < length2
}

func absI64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// sheetChildID is the id of a sheet instance named sheetName under the sheet parentID. KiCad escapes
// a slash inside a sheet name, so HackRF One's "mcu/usb/power" sheet is one level deep and its nets
// are "/mcu{slash}usb{slash}power/..." (agni issue 1946). The id prefixes every sheet-local net name.
func sheetChildID(parentID, sheetName string) string {
	return path.Join(parentID, netName(sheetName))
}

// unescapeName undoes KiCad's brace escapes in label and net names, so "VPP{slash}MCLR" and
// "VPP/MCLR" are ONE net, as kicad-cli reads them (pic_programmer has both). Unknown {tokens}
// are left literal. See docsite/content/architecture/net-solving.md#kicad-connection-point-semantics.
func unescapeName(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	return kicadEscapes.Replace(s)
}

var kicadEscapes = strings.NewReplacer(
	"{slash}", "/",
	"{colon}", ":",
	"{space}", " ",
	"{dblquote}", `"`,
	"{quote}", "'",
	"{lt}", "<",
	"{gt}", ">",
	"{bar}", "|",
	"{comma}", ",",
	"{tab}", "\t",
	"{return}", "\n",
	"{brace}", "{",
)

// gp converts a geom point to a netgraph grid point; a nil point is the origin.
func gp(p *geom.Point) netgraph.Point {
	if p == nil {
		return netgraph.Point{}
	}
	return netgraph.Point{X: p.X, Y: p.Y}
}

// unitOf reads a placement's (unit N); placements without one are unit 1.
func unitOf(ps *node) int {
	if u := ps.Child("unit"); u != nil {
		if n, err := strconv.Atoi(atomOf(u.Arg(1))); err == nil {
			return n
		}
	}
	return 1
}

// pinPos is one lib-symbol pin: its designator and its symbol-local connect point.
type pinPos struct {
	designator string
	name       string // the pin's name, empty for KiCad's "~"
	loc        *geom.Point
	etype      string // the pin's electrical type atom as printed ("power_in", "passive", ...)
	hidden     bool   // the pin is hidden, which in a legacy file makes a power_in pin name its net
}

// libPinsByUnit indexes a lib symbol's pins by unit (0 = graphics/pins common to every unit).
type libPinsByUnit map[int][]pinPos

// schPinIndex maps each lib_symbols entry (by lib_id) to its pins keyed by unit, falling
// back to the external symbol cache (WS1-016) for lib_ids that the schematic does not embed.
type schPinIndex struct {
	byID map[string]libPinsByUnit
	syms *symLibCache
}

// libPinIndex reads each lib symbol's pins (local connect point + designator, via the same kicadPin
// that the geometry reader uses) into an index keyed by lib_id then unit.
func libPinIndex(root *node, syms *symLibCache) schPinIndex {
	idx := schPinIndex{syms: syms, byID: map[string]libPinsByUnit{}}
	literal := literalTildePins(root)
	for _, libSym := range root.Child("lib_symbols").Children("symbol") {
		idx.byID[atomOf(libSym.Arg(1))] = symPinsByUnit(libSym, literal)
	}
	return idx
}

// literalTildeFrom is the first schematic file version in which a pin named "~" is named by a tilde.
// In an older file "~" means the pin has no name. KiCad 10 names an unconnected pin of the newer kind
// "unconnected-(R1-~-Pad2)", and one of the older kind "unconnected-(R1-Pad2)" (agni issue 1946).
const literalTildeFrom = 20250318

// literalTildePins reports whether a sheet file names a "~" pin by a tilde.
func literalTildePins(root *node) bool {
	v, err := strconv.Atoi(atomOf(root.Child("version").Arg(1)))
	return err == nil && v >= literalTildeFrom
}

// symPinsByUnit indexes one lib-symbol node's pins by unit. literal says whether a "~" pin name is a
// tilde, as literalTildePins decides for the file the symbol came from.
func symPinsByUnit(libSym *node, literal bool) libPinsByUnit {
	byUnit := libPinsByUnit{}
	for _, sub := range libSym.Children("symbol") {
		u := unitOfSubSymbol(atomOf(sub.Arg(1)))
		for _, pn := range sub.Children("pin") {
			if p := kicadPin(pn, pinText{}); p != nil && p.PortRef != "" {
				name := ""
				if nm := pn.Child("name"); nm != nil && (literal || atomOf(nm.Arg(1)) != "~") {
					name = atomOf(nm.Arg(1))
				}
				byUnit[u] = append(byUnit[u], pinPos{designator: p.PortRef, name: name, loc: p.Loc, etype: atomOf(pn.Arg(1)), hidden: hideFlag(pn)})
			}
		}
	}
	return byUnit
}

// multiUnit reports whether a lib symbol draws more than one unit. Only then does KiCad add the
// unit letter to a reference in a net name.
func (idx schPinIndex) multiUnit(libID string) bool {
	units := 0
	for u := range idx.byID[libID] {
		if u > 0 {
			units++
		}
	}
	return units > 1
}

// pinNetNames returns the two names that KiCad gives a net after one of its pins (agni issue 1019).
// auto is "Net-(...)" for an unlabelled net. nc is "unconnected-(...)" for a no-connect-flagged
// pin's lone stub. A pin with a real name is named by reference (with the unit letter on a multi-unit
// part) and pin name, adding the pad number when the pin is unconnected or the part has another
// pin of that name. A pin with no name, or one named by its own number, is named by pad. A
// no-connect pin type is always "unconnected". See KiCad's SCH_PIN::GetDefaultNetName.
func pinNetNames(ref string, unit int, multi bool, pp pinPos, unitPins []pinPos) (auto, nc string) {
	if ref == "" || strings.HasSuffix(ref, "?") {
		return "", ""
	}
	name := func(unconnected bool) string {
		head := "Net-("
		if unconnected {
			head = "unconnected-("
		}
		if pp.name == "" || pp.name == pp.designator {
			return head + ref + "-Pad" + netName(pp.designator) + ")"
		}
		multiple := false
		for _, o := range unitPins {
			if o.name == pp.name && o.designator != pp.designator && unconnected == (o.etype == "no_connect") {
				multiple = true
				break
			}
		}
		r := ref
		if multi {
			r += unitLetter(unit)
		}
		out := head + r + "-" + netName(pp.name)
		if unconnected || multiple {
			out += "-Pad" + netName(pp.designator)
		}
		return out + ")"
	}
	isNC := pp.etype == "no_connect"
	return name(isNC), name(true)
}

// unitLetter is KiCad's letter for a unit number: A for 1, Z for 26, then AA, AB and so on.
func unitLetter(unit int) string {
	if unit < 1 {
		return ""
	}
	var out []byte
	for unit > 0 {
		unit--
		out = append([]byte{byte('A' + unit%26)}, out...)
		unit /= 26
	}
	return string(out)
}

// lost reports whether libID resolved neither in the schematic's lib_symbols nor in the external
// cache. forUnit caches such a miss as a nil entry. A symbol that resolved with no pins, such as a
// logo, has an empty entry and is not lost.
func (idx schPinIndex) lost(libID string) bool {
	byUnit, ok := idx.byID[libID]
	return ok && byUnit == nil
}

// lostPlacementBox returns the area around a placement whose symbol is lost (agni issue 1978). The
// pins are unknown, so the box reaches as far from the placement's origin as its farthest visible
// field, plus a 2.54 mm margin, and at least 5.08 mm. KiCad places a symbol's reference and value just
// outside its body, so the box covers the body and the pin tips around it.
func lostPlacementBox(ps *node) (netgraph.Box, bool) {
	at := sheetPt(ps.Child("at"))
	if at == nil {
		return netgraph.Box{}, false
	}
	const margin, least = 2_540_000, 5_080_000 // nanometres
	reach := int64(least - margin)
	for _, prop := range ps.Children("property") {
		if fieldHidden(prop) {
			continue
		}
		if p := sheetPt(prop.Child("at")); p != nil {
			reach = max(reach, absInt64(p.X-at.X), absInt64(p.Y-at.Y))
		}
	}
	reach += margin
	return netgraph.Box{Min: netgraph.Point{X: at.X - reach, Y: at.Y - reach}, Max: netgraph.Point{X: at.X + reach, Y: at.Y + reach}}, true
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// forUnit returns the pins that a placement of the given unit exposes. Those are the common (unit 0)
// pins plus that unit's own pins.
func (idx schPinIndex) forUnit(libID string, unit int) []pinPos {
	byUnit, ok := idx.byID[libID]
	if !ok {
		if sym := idx.syms.symbol(libID); sym != nil {
			// An external library's own version is not read, so its "~" pins keep the older meaning.
			byUnit = symPinsByUnit(sym, false)
		}
		idx.byID[libID] = byUnit // cache the miss too
	}
	out := append([]pinPos(nil), byUnit[0]...)
	if unit != 0 {
		out = append(out, byUnit[unit]...)
	}
	return out
}

// designWideNames returns the set of design-wide net names drawn on one sheet instance. The set holds
// the text of its global labels and the names of its power symbols. It leaves out a power flag,
// since a flag names nothing.
func designWideNames(root *node, sc sheetScope, libPins schPinIndex, legacy bool) map[string]bool {
	out := map[string]bool{}
	for _, l := range root.Children("global_label") {
		out[netName(atomOf(l.Arg(1)))] = true
	}
	for _, ps := range root.Children("symbol") {
		if ref := symbolRefAt(ps, sc.instPath); ref != "" && ref[0] == '#' {
			local := libPins.forUnit(symbolKey(ps), unitOf(ps))
			if name := powerSymbolName(ps, local, legacy); name != "PWR_FLAG" {
				out[name] = true
			}
		}
	}
	return out
}

// legacyPowerNamesBefore is the first schematic file version in which a power symbol's Value names
// its net. In an older file a hidden power_in pin names the net instead. KiCad 10 still reads an
// older file that way: it sets the symbol's Value to that pin's name on load (agni issue 1936).
const legacyPowerNamesBefore = 20230221

// legacyPowerNames reports whether a sheet file predates legacyPowerNamesBefore. Each sheet file
// carries its own version, so a hierarchy can mix the two rules.
func legacyPowerNames(root *node) bool {
	v, err := strconv.Atoi(atomOf(root.Child("version").Arg(1)))
	return err == nil && v < legacyPowerNamesBefore
}

// powerSymbolName returns the net name a placed power symbol gives its pin. That is the symbol's
// Value, except in a legacy file, where the name of a hidden power_in pin wins. Glasgow revC3's
// "+3.3V" symbols carry a hidden pin named "+3V3", and KiCad names the rail "+3V3".
func powerSymbolName(ps *node, pins []pinPos, legacy bool) string {
	return netName(powerSymbolText(ps, pins, legacy))
}

// powerSymbolText is powerSymbolName before netName escapes it, the form a placement's net_anchor
// records.
func powerSymbolText(ps *node, pins []pinPos, legacy bool) string {
	if legacy {
		for _, pp := range pins {
			if pp.etype == "power_in" && pp.hidden && pp.name != "" {
				return pp.name
			}
		}
	}
	return propValue(ps, "Value")
}

// powerDir maps a lib pin's electrical-type atom to the connection-direction vocabulary, for
// VIRTUAL (power-symbol) pins only. Power directions pass through and everything else is empty,
// so a virtual pin never fabricates signal-direction facts.
func powerDir(etype string) string {
	switch etype {
	case "power_in", "power_out":
		return etype
	}
	return ""
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// markPinNamedLossNets sets netgraph.AttrNameFromPin on each net in d's nets_missing_pins whose
// name pinNetNames made, "Net-(...)" or "unconnected-(...)" (agni issue 1944). A lost pin can have
// named such a net on the full read, so the check can say the name may change. A read with every
// symbol resolved lists no such net, so this changes nothing there.
func markPinNamedLossNets(d *ir.Design) {
	missing := map[string]bool{}
	for _, n := range d.GetInputDiagnostics().GetNetsMissingPins() {
		missing[n] = true
	}
	if len(missing) == 0 {
		return
	}
	for _, n := range d.Nets {
		if !missing[n.Name] || !(strings.HasPrefix(n.Name, "Net-(") || strings.HasPrefix(n.Name, "unconnected-(")) {
			continue
		}
		if n.Attributes == nil {
			n.Attributes = map[string]string{}
		}
		n.Attributes[netgraph.AttrNameFromPin] = "true"
	}
}

// parentID is the sheet id a child's id is built from: "/" for the root, else the sheet's own prefix.
func (sc sheetScope) parentID() string {
	if sc.prefix == "" {
		return "/"
	}
	return sc.prefix
}

// onSheet stamps a sheet instance id on wire-end diagnostics, so two instances of one sheet report
// their taps as two subjects (agni issue 2043). sheet is "" on the root, which leaves them bare.
func onSheet(es []*ir.DanglingEndpoint, sheet string) []*ir.DanglingEndpoint {
	for _, e := range es {
		e.Sheet = sheet
	}
	return es
}

// joinedTapsOnSheet is onSheet for the joined taps, wire-no-junction's passes.
func joinedTapsOnSheet(ts []*ir.JoinedTap, sheet string) []*ir.JoinedTap {
	for _, t := range ts {
		t.Sheet = sheet
	}
	return ts
}
