package kicad

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
	"github.com/panyam/agni/internal/refdes"
)

// instStep is the X offset between sheet instances in the design-wide net solve, so wires join only
// within their own sheet while labels union across bands. About 2.2e12 nm (2.2 km) per band dwarfs any
// sheet (an A0 page is ~1.2e9 nm) and keeps thousands of instances far from int64 range.
const instStep = int64(1) << 41

// ReadSchematicHierarchyNets reads a schematic and its sub-sheet tree into ONE netlist Design
// (WS1-018), with per-instance reference designators for reused sheet files. It shares
// ReadSchematicHierarchy's traversal, cycle guard and sheet ids ("/", "/<Sheetname>", ...), so
// netlist and geometry agree on sheet identity.
//
// open fetches a child by its relative Sheetfile path, resolved by the caller, so this package does
// no file I/O (CONSTRAINTS C1). The returned complete flag is true only when every referenced
// sub-sheet was opened and walked. A missing child skips its subtree and leaves complete false, and
// the caller gates WS1-017's external->global downgrade on it (see ReadProject). A nil open reads the
// root sheet alone, complete only if it references no sub-sheets.
//
// Net names match kicad-cli's netlist export: globals, power rails and root-sheet locals are bare,
// sub-sheet local and hierarchical names carry the instance's sheet path
// ("/ampli_ht_vertical/PIEZO_IN"), and bare beats qualified with shallower winning ties. See
// docsite/content/architecture/net-solving.md#the-hierarchy-walk.
func ReadSchematicHierarchyNets(rootName string, rootContent []byte, open func(relPath string) ([]byte, error)) (*ir.Design, bool, error) {
	return ReadSchematicHierarchyNetsWithSymbols(rootName, rootContent, open, nil)
}

// schNetlistSkips lists the sheet lists the netlist walk never reads (agni issue 2349). They draw a
// symbol's body and style its text, and on Jetson's sheets they are most of the lists. A field's
// effects stay, since a hidden field leaves a lost placement's box (fieldHidden), and so does any
// hide, since a hidden power pin names its net in a legacy file. TestSheetNetlistReadsMatch holds
// the walk to the whole tree's.
var schNetlistSkips = []string{
	"font", "justify", "color", "stroke", "fill",
	"polyline", "rectangle", "circle", "arc", "bezier", "text", "text_box",
}

// readSchNetlistWholeTree makes the netlist walk parse every list of every sheet. A test sets it to
// run a netlist test against both reads.
var readSchNetlistWholeTree bool

// ReadSchematicHierarchyNetsWithSymbols is the walk plus external symbol-library resolution
// (WS1-016). openSym fetches .kicad_sym bytes by library nickname for lib_id references that no
// sheet embeds. One cache serves the whole walk, and a nil openSym resolves nothing.
func ReadSchematicHierarchyNetsWithSymbols(rootName string, rootContent []byte, open, openSym func(string) ([]byte, error)) (*ir.Design, bool, error) {
	d := &ir.Design{
		IrVersion:    "0",
		SourceFormat: "kicad-sch",
		Attributes:   map[string]string{},
		Prov:         &ir.Provenance{SourceFile: rootName},
	}
	trees := newSheetTrees(open)
	if !readSchNetlistWholeTree {
		trees.skip = schNetlistSkips
	}
	w := &hierNetWalker{
		aliases:  projectBusAliases(rootName, rootContent, trees),
		d:        d,
		libs:     newLibAccum(),
		comps:    newCompAccum(),
		syms:     newSymLibCache(openSym),
		complete: true,
		trees:    trees,
	}
	if err := w.walk(rootContent, rootName, "/", "", map[string]bool{}, nil); err != nil {
		return nil, false, err
	}

	var collisions []*ir.RefDesCollision
	d.Components, collisions = w.comps.components()
	unresolvedSyms := w.libs.resolveExternal(d.Components, w.syms, rootName)
	d.Libraries = w.libs.libraries()

	built, dangles, wireNets, pointNets := netgraph.BuildWithPoints(w.in.wires, w.in.anchors, w.in.pins, w.in.terminals, kicadNaming)
	lone := netgraph.UnionSorted(netgraph.LoneNets(w.in.wires, w.in.anchors, w.in.pins, w.in.terminals, pointNets),
		netgraph.StrandedJunctionNets(w.in.wires, w.in.anchors, w.in.pins, w.in.terminals, pointNets, w.in.lostBoxes))
	kept := built[:0]
	for _, n := range built {
		if len(n.Conns) > 0 {
			kept = append(kept, n) // KiCad itself omits a named-but-pinless net
		}
	}
	d.Nets = netgraph.IRNets(kept, rootName)
	stampNetSheets(d.Nets, pointNets, d.Sheets)
	carriedBy(w.groupBuses, w.buses, kept)
	d.InputDiagnostics = &ir.InputDiagnostics{
		DanglingEndpoints: hierDangles(dangles, w.srcs, d.Sheets),
		WireEndpoints: netgraph.IRWireEndpoints(w.in.endpoints(), func(ds []netgraph.Dangle) []*ir.DanglingEndpoint {
			return hierDangles(ds, w.srcs, d.Sheets)
		}),
		RefDesCollisions: collisions,
		// Declared even when empty, so an empty list reads as "looked, found none" (agni issue 309).
		Supplied:              []string{"ref_des_collisions", "resolved_symbols", "junction_taps", "range_labels", "nets_missing_pins", "dnp", "wire_endpoints"},
		NoJunctionEndpoints:   w.in.noJunction,
		JoinedTaps:            w.in.joinedTaps,
		UnmodeledBuses:        w.buses,
		GroupBuses:            w.groupBuses,
		RangeLabels:           w.ranges,
		UnresolvedSymbols:     unresolvedSyms,
		NetsMissingPins:       netsMissingPins(unresolvedSyms, lone),
		ResolvedSymbols:       w.libs.resolvedSymbols(),
		UnannotatedComponents: refdes.Unannotated(d.Components),
	}
	markPinNamedLossNets(d)
	// The geometry read names each wire by this solve's map, so the design keeps it for that read
	// rather than have it solve again (agni issue 2136).
	if f := wireNetsFragment(wireNets, rootName); f != nil {
		d.Fidelity = append(d.Fidelity, f)
	}
	return d, w.complete, nil
}

// kicadBusVectorRe matches KiCad's vector-bus spelling `PREFIX[first..last]` (two dots) and ONLY it.
// netgraph.IsBusName also accepts xschem and gEDA's `[hi:lo]`. That suits the shared bus-not-modeled
// diagnostic. But KiCad reads `DATA[1:0]` as a scalar label, and its netlist export keeps `/DATA0` and
// `/sub/DATA0` apart, so promoting members off one would invent a connection.
// TestHierBusMembersDoNotCross is the control.
var kicadBusVectorRe = regexp.MustCompile(`^(.*)\[(\d+)\.\.(\d+)\]$`)

// groupBus splits a group bus label, KiCad's `PREFIX{...}` spelling, into its prefix and its members.
// The members are named under the prefix (`PREFIX.MEMBER`). It reports false for anything that is
// not a group bus.
//
// The braces either name a `bus_alias`, as the jetson baseboard writes `I2C7{I2C}`, or list the members
// inline, separated by spaces or commas, as the RoyalBlue54L Feather writes `ANALOG{A[0..5]}`,
// `DIG{D5 D6 D[9..13]}` and `SWD_TRG{~{RESET}, SWDIO, SWDCLK}`. A member may be a vector, whether
// it is listed or comes from an alias, and a vector member expands. So Cynthion's `ULPI` alias takes
// `DATA0` to `DATA7` across a sheet pin, not one member named `DATA[0..7]` (agni issue 1234). A
// listed member may also have formatting braces of its own (agni issue 936). The group is the LAST
// top-level brace pair, so a prefix may have a subscript, as in `I2C_{SYS}{I2C}`. That shape covers
// 33 of the jetson baseboard's 224 group-bus occurrences.
//
// A brace pair right after `_`, `^` or `~` is KiCad's subscript, superscript or overbar, so `V_{OUT}`
// and `SWD_TRG.~{RESET}` are scalar labels. Reading one as a group would promote a member across a
// sheet boundary and join nets that the design keeps apart.
func groupBus(name string, aliases map[string][]string) (prefix string, members []string, ok bool) {
	open := lastBraceGroup(name)
	if open <= 0 {
		return "", nil, false
	}
	prefix, inner := name[:open], name[open+1:len(name)-1]
	if strings.ContainsAny(prefix[len(prefix)-1:], "_^~") {
		return "", nil, false
	}
	listed := splitGroupMembers(inner)
	if am, ok := aliases[inner]; ok && len(am) > 0 {
		listed = am
	}
	for _, m := range listed {
		if v := busMembersAscending(m); v != nil {
			members = append(members, v...)
		} else {
			members = append(members, m)
		}
	}
	if len(members) == 0 {
		return "", nil, false
	}
	return prefix, members, true
}

// lastBraceGroup is the index of the `{` that opens a trailing top-level brace pair in name, or -1 when
// name does not end in one.
func lastBraceGroup(name string) int {
	if !strings.HasSuffix(name, "}") {
		return -1
	}
	depth := 0
	for i := len(name) - 1; i >= 0; i-- {
		switch name[i] {
		case '}':
			depth++
		case '{':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// splitGroupMembers splits an inline member list at spaces and commas outside any formatting braces.
func splitGroupMembers(inner string) []string {
	var out []string
	depth, start := 0, 0
	flush := func(end int) {
		if m := strings.TrimSpace(inner[start:end]); m != "" {
			out = append(out, m)
		}
	}
	for i, r := range inner {
		switch {
		case r == '{':
			depth++
		case r == '}':
			depth--
		case depth == 0 && (r == ' ' || r == ','):
			flush(i)
			start = i + 1
		}
	}
	flush(len(inner))
	return out
}

// busMembersAscending expands a KiCad vector bus into its members by ASCENDING index, the order in
// which two buses pair up, and returns nil for anything that is not one. kicad-cli joins bit 0 of a
// child's `B[0..1]` to `A0` of a parent's `A[3..0]`, not to `A3`. netgraph.ExpandBusName keeps the
// WRITTEN direction, so that a diagram reads its bits as drawn. This function cannot reuse it.
func busMembersAscending(name string) []string {
	m := kicadBusVectorRe.FindStringSubmatch(name)
	if m == nil {
		return nil
	}
	first, _ := strconv.Atoi(m[2])
	last, _ := strconv.Atoi(m[3])
	if first > last {
		first, last = last, first
	}
	out := make([]string, 0, last-first+1)
	for i := first; i <= last; i++ {
		out = append(out, m[1]+strconv.Itoa(i))
	}
	return out
}

// sheetBusNames maps each bus sheet pin on a sheet to the name of the bus BRANCH under it. That name
// is the nearest bus label along the `(bus ...)` segments.
//
// It takes the nearest label rather than one name per connected bus, because a trunk's labelled
// branches have different members. `vme-wren` cuts PP_OUT[0..31] into four eight-wide slices for
// four instances of one driver sheet, and naming the cluster would map every instance's bit 0 onto
// the same parent member. Buses wired together share members by NAME, while a bus crossing a sheet
// pin maps BY BIT POSITION, so the branch's own label decides. See
// docsite/content/architecture/net-solving.md#buses-cross-by-a-different-rule.
//
// labelled reports, per pin, whether its branch's name is a bus LABEL drawn on this sheet rather than
// one inferred from the sheet pins, since only a label gives the members a name on this sheet.
func sheetBusNames(root *node, aliases map[string][]string) (names map[netgraph.Point]string, labelled map[netgraph.Point]bool, drivers map[netgraph.Point]busDriver) {
	var segs []netgraph.Wire
	for _, b := range root.Children("bus") {
		pts := xyPoints(b.Child("pts"), sheetPt)
		for i := 0; i+1 < len(pts); i++ {
			segs = append(segs, netgraph.Wire{A: gp(pts[i]), B: gp(pts[i+1])})
		}
	}
	if len(segs) == 0 {
		return nil, nil, nil
	}
	labelAt := map[netgraph.Point]string{}
	var onBus []netgraph.Point
	for _, tag := range []string{"label", "global_label", "hierarchical_label"} {
		for _, l := range root.Children(tag) {
			at := sheetPt(l.Child("at"))
			if at == nil {
				continue
			}
			onBus = append(onBus, gp(at))
			if name := unescapeName(atomOf(l.Arg(1))); isBusLabel(name, aliases) {
				labelAt[gp(at)] = name
			}
		}
	}
	pinAt := map[netgraph.Point]string{}
	pinSheet := map[netgraph.Point]string{}
	for _, sh := range root.Children("sheet") {
		for _, p := range sh.Children("pin") {
			if at := sheetPt(p.Child("at")); at != nil {
				onBus = append(onBus, gp(at))
				pinAt[gp(at)] = unescapeName(atomOf(p.Arg(1)))
				pinSheet[gp(at)] = netName(propValue(sh, "Sheetname"))
			}
		}
	}
	// A junction dot joins a bus that ends on another bus's middle, as it joins wires. kicad-cli
	// leaves such a T apart without the dot (agni issue 1978).
	for _, j := range root.Children("junction") {
		if at := sheetPt(j.Child("at")); at != nil {
			onBus = append(onBus, gp(at))
		}
	}
	// A label sits ALONG a bus rather than at a segment end, so split the segments at every label,
	// pin and junction as the wire solve splits wires. Without the split every bus comes back
	// anonymous.
	adj := map[netgraph.Point][]netgraph.Point{}
	for _, w := range splitWiresAt(segs, onBus) {
		adj[w.A] = append(adj[w.A], w.B)
		adj[w.B] = append(adj[w.B], w.A)
	}

	out := map[netgraph.Point]string{}
	labelled = map[netgraph.Point]bool{}
	drivers = map[netgraph.Point]busDriver{}
	for pin, pinName := range pinAt {
		if name, ok := nearestBusLabel(pin, adj, labelAt); ok {
			out[pin] = name
			labelled[pin] = true
		} else if _, onIt := adj[pin]; onIt {
			// Nothing labels the branch, so the pins on it name it. A GROUP bus joining sibling sheets
			// takes one name for the whole bus, so members of the same name meet even when the two
			// sheets spell the group differently. kicad-cli joins the Feather's `I2C{SCL, SDA}` and
			// `I2C_54{SCL, SDA}` across one bare bus wire (agni issue 936). Anything else keeps its own
			// name and its members cross as spelled.
			out[pin] = pinName
			if _, _, ok := groupBus(pinName, aliases); ok {
				out[pin] = groupBusNameOf(pin, adj, pinAt, aliases)
				drivers[pin] = busDriverOf(pin, adj, pinAt, pinSheet, func(n string) bool { _, _, g := groupBus(n, aliases); return g })
			} else if busMembersAscending(pinName) != nil {
				drivers[pin] = busDriverOf(pin, adj, pinAt, pinSheet, func(n string) bool { return busMembersAscending(n) != nil })
			}
		}
	}
	return out, labelled, drivers
}

// busDriver is the label that names an unlabelled bus in KiCad, the hierarchical label of one
// sub-sheet on the bus. It holds that sheet's name and the label's text (agni issue 1954).
type busDriver struct {
	sheet string
	label string
}

// busDriverOf picks the sub-sheet whose hierarchical label names an unlabelled bus, as KiCad's
// connection graph does. kind keeps the candidates to start's own spelling, a group bus or a vector.
// Each such pin reachable from start stands for its child's
// hierarchical label. Those labels outrank the sheet pins, sit at the same depth, and so tie on
// priority and path length. KiCad then keeps the alphabetically first full name, which compares
// the sheet name before the label, so "/Alpha/X{PAIR}" beats "/Zed/X{PAIR}".
func busDriverOf(start netgraph.Point, adj map[netgraph.Point][]netgraph.Point, pinAt, pinSheet map[netgraph.Point]string, kind func(string) bool) busDriver {
	best := busDriver{sheet: pinSheet[start], label: pinAt[start]}
	key := func(d busDriver) string { return d.sheet + "/" + d.label }
	seen := map[netgraph.Point]bool{start: true}
	frontier := []netgraph.Point{start}
	for len(frontier) > 0 {
		var next []netgraph.Point
		for _, p := range frontier {
			if name, ok := pinAt[p]; ok && kind(name) {
				if d := (busDriver{sheet: pinSheet[p], label: name}); key(d) < key(best) {
					best = d
				}
			}
			for _, q := range adj[p] {
				if !seen[q] {
					seen[q] = true
					next = append(next, q)
				}
			}
		}
		frontier = next
	}
	return best
}

// groupBusNameOf returns the name of an unlabelled bus. The bus connects every group-bus pin that is
// reachable from start along it, and the name is the first of those pins in sorted order.
func groupBusNameOf(start netgraph.Point, adj map[netgraph.Point][]netgraph.Point, pinAt map[netgraph.Point]string, aliases map[string][]string) string {
	best := pinAt[start]
	seen := map[netgraph.Point]bool{start: true}
	frontier := []netgraph.Point{start}
	for len(frontier) > 0 {
		var next []netgraph.Point
		for _, p := range frontier {
			if name, ok := pinAt[p]; ok && name < best {
				if _, _, group := groupBus(name, aliases); group {
					best = name
				}
			}
			for _, q := range adj[p] {
				if !seen[q] {
					seen[q] = true
					next = append(next, q)
				}
			}
		}
		frontier = next
	}
	return best
}

// isBusLabel reports whether a label names a bus that this walk acts on, in either of KiCad's two
// spellings. Everything else is a scalar label. A label wrongly read as a bus would promote member
// names across a sheet boundary and join nets that the design keeps apart.
func isBusLabel(name string, aliases map[string][]string) bool {
	if busMembersAscending(name) != nil {
		return true
	}
	_, _, ok := groupBus(name, aliases)
	return ok
}

// nearestBusLabel breadth-first searches the bus graph from start and returns the closest bus
// label. It reports false when nothing is reachable, and when two DIFFERENT labels tie at the same
// distance, since the drawing then does not say which branch the pin is on and guessing would invent
// a connection.
func nearestBusLabel(start netgraph.Point, adj map[netgraph.Point][]netgraph.Point, labelAt map[netgraph.Point]string) (string, bool) {
	return nearestOf([]netgraph.Point{start}, adj, labelAt)
}

// reusedSheetFiles names the sub-sheet files that this sheet instantiates more than once. Every
// instance's bus pin is spelled identically, so promoting by the pin's own members would merge the
// instances, and nearestBusLabel cannot resolve the branch on a bus that forks four ways (`vme-wren`
// places one driver sheet four times off slices of PP_OUT[0..31]). A reused sheet promotes nothing,
// and its nets are left split.
func reusedSheetFiles(root *node) map[string]bool {
	n := map[string]int{}
	for _, sh := range root.Children("sheet") {
		n[propValue(sh, "Sheetfile")]++
	}
	out := map[string]bool{}
	for f, c := range n {
		if c > 1 {
			out[f] = true
		}
	}
	return out
}

// busPinPromotions returns the name overrides that a child sheet inherits through sub's BUS sheet
// pins, or nil for a reused sheet. A bus's members are tapped off elsewhere on each sheet rather than
// at the pin. So inside the child, each member of a crossing bus resolves to its name in the PARENT
// (agni issue 561).
//
// Vectors pair BY BIT POSITION, not member name, so a renamed member still pairs. kicad-cli joins a
// child's `PP_OUT0` to the parent's `PP_OUT2` when the parent's bus at that pin is `PP_OUT[2..3]`,
// and pairs off only as far as the shorter bus. Only members are promoted, never the bus name,
// because the parent's anchor for the pin is the child-qualified `/<sheet>/AN[0..7]` and promoting
// it would break that join. Promotion composes through nesting, since a member that this sheet
// itself inherited joins the inherited name. See
// docsite/content/architecture/net-solving.md#buses-cross-by-a-different-rule.
func busPinPromotions(sub *node, sc sheetScope, busAt map[netgraph.Point]string, busLabelled map[netgraph.Point]bool, drivers map[netgraph.Point]busDriver, aliases map[string][]string, reused bool) map[string]promotion {
	if reused {
		return nil
	}
	out := map[string]promotion{}
	// A child member must promote to exactly one parent name. The rules below never produce two, so a
	// collision means an assumption here is wrong, and the member is left unpromoted rather than
	// picking one.
	conflict := map[string]bool{}
	set := func(from string, to promotion) {
		if prev, ok := out[from]; ok && prev.name != to.name {
			conflict[from] = true
			return
		}
		out[from] = to
	}
	// parentName returns the name that a child member joins. If the parent inherited the member
	// through a bus pin too, that is the parent's own join, so promotion composes through nesting.
	// Otherwise it is the member's qualified name.
	parentName := func(member string, labelled bool) promotion {
		if p, ok := sc.join(member); ok {
			return p
		}
		if labelled {
			// The parent's bus label names the member on the parent sheet, a real local label there.
			return promotion{name: sc.local(member), rank: rankLocal + sc.depth()}
		}
		return promotion{name: sc.local(member), rank: rankJoin}
	}
	for _, p := range sub.Children("pin") {
		at := sheetPt(p.Child("at"))
		if at == nil {
			continue
		}
		pinName, busName, labelled := unescapeName(atomOf(p.Arg(1))), busAt[gp(at)], busLabelled[gp(at)]
		// A VECTOR pairs by bit position, so a member renamed across the boundary still pairs.
		if mine, theirs := busMembersAscending(pinName), busMembersAscending(busName); mine != nil && theirs != nil {
			drv, hasDriver := drivers[gp(at)]
			named := busMembersAscending(drv.label)
			for j := 0; j < len(mine) && j < len(theirs); j++ {
				pr := parentName(theirs[j], labelled)
				if !labelled && hasDriver && j < len(named) && pr.rank == rankJoin {
					pr.driver = sheetChildID(sc.parentID(), drv.sheet) + "/" + netName(named[j])
				}
				set(mine[j], pr)
			}
			continue
		}
		// A GROUP BUS pairs by member NAME, measured against kicad-cli. A parent `A0{ALPHA}` of
		// members XX/YY against a child pin `B0{BETA}` of members PP/QQ joins NOTHING, so pairing by
		// position would short two unrelated signals while moving the net count the right way.
		// Members come from the parent's bus, re-prefixed with the child's, so a child alias
		// declaring other members yields names that no net has, and the entries never apply.
		childPrefix, _, okChild := groupBus(pinName, aliases)
		parentPrefix, members, okParent := groupBus(busName, aliases)
		if !okChild || !okParent {
			continue
		}
		// On an unlabelled parent bus, KiCad names each member after the bus's winning hierarchical
		// label, and that name beats a local label tapped off the bus (agni issue 1954).
		drv, hasDriver := drivers[gp(at)]
		drvPrefix, _, okDrv := groupBus(drv.label, aliases)
		for _, m := range members {
			pr := parentName(parentPrefix+"."+m, labelled)
			if !labelled && hasDriver && okDrv && pr.rank == rankJoin {
				pr.driver = sheetChildID(sc.parentID(), drv.sheet) + "/" + netName(drvPrefix+"."+m)
			}
			set(childPrefix+"."+m, pr)
		}
	}
	for k := range conflict {
		delete(out, k)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// projectBusAliases unions the bus_alias declarations of every sheet in the tree, because an alias
// resolves PROJECT-WIDE though it is written into one sheet file. Nine of the fourteen jetson sheets
// that USE a group bus declare no alias. kicad-cli crosses the boundary unchanged with the alias only
// in the CHILD. Resolving per file recognized 12 of that board's 251 split members.
//
// KiCad 10 keeps the aliases in the project file instead, under `schematic.bus_aliases` in the
// .kicad_pro beside the root sheet (agni issue 1560), so that table is read too. Without it no group
// bus on a KiCad 10 board crosses a sheet boundary. A sheet's declaration wins over the project
// file's, and the first declaration of a name wins among sheets, in traversal order. A missing or
// unreadable sub-sheet is skipped here and reported by the walk. A missing project file adds nothing.
func projectBusAliases(rootName string, rootContent []byte, trees *sheetTrees) map[string][]string {
	out := map[string][]string{}
	seen := map[string]bool{}
	var visit func(name string, content []byte, depth int)
	visit = func(name string, content []byte, depth int) {
		if depth > 64 {
			return
		}
		root, err := trees.parse(name, content)
		if err != nil {
			return
		}
		for name, members := range busAliases(root) {
			if _, ok := out[name]; !ok {
				out[name] = members
			}
		}
		for _, sub := range root.Children("sheet") {
			file := propValue(sub, "Sheetfile")
			if file == "" || seen[file] {
				continue
			}
			seen[file] = true
			child, err := trees.open(file)
			if err != nil {
				continue
			}
			visit(file, child, depth+1)
		}
	}
	visit(rootName, rootContent, 0)
	if pro, err := trees.open(strings.TrimSuffix(path.Base(rootName), ".kicad_sch") + ".kicad_pro"); err == nil {
		for name, members := range projectFileBusAliases(pro) {
			if _, ok := out[name]; !ok {
				out[name] = members
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// projectFileBusAliases reads `schematic.bus_aliases` from a .kicad_pro, where KiCad 10 keeps each
// alias as a name mapped to its member list. A project file from KiCad 9 or earlier has no such key,
// and one that isn't JSON yields nothing, since the sheets' own declarations then carry the aliases.
func projectFileBusAliases(pro []byte) map[string][]string {
	var p struct {
		Schematic struct {
			BusAliases map[string][]string `json:"bus_aliases"`
		} `json:"schematic"`
	}
	if json.Unmarshal(pro, &p) != nil {
		return nil
	}
	return p.Schematic.BusAliases
}

// hierNetWalker holds the hierarchical netlist walk's accumulator state. One walk call runs per
// sheet instance.
type hierNetWalker struct {
	// aliases is the PROJECT-wide bus_alias table, collected before the walk because a sheet may use
	// an alias that another sheet declares.
	aliases    map[string][]string
	d          *ir.Design
	libs       *libAccum
	comps      *compAccum
	syms       *symLibCache
	in         netInputs
	srcs       []string            // per-instance source file, indexed by the instance's offset band
	buses      []*ir.BusNotModeled // bus constructs detected across sheets (WS1-034)
	groupBuses []*ir.GroupBus      // group buses labelled across sheets, with their members (agni issue 1435)
	ranges     []*ir.RangeLabel    // range-spelled labels, one per name and source file (agni issue 605)
	complete   bool
	trees      *sheetTrees
}

// walk reads one sheet instance (content) at hierarchical id, appends its libraries,
// components, nets, and sheet record, then recurses into referenced sub-sheets. ancestors is
// the source-file set on the path from the root, for cycle breaking; instPath is the KiCad
// instance path used to resolve per-instance reference designators.
func (w *hierNetWalker) walk(content []byte, src, id, instPath string, ancestors map[string]bool, promoted map[string]promotion) error {
	if len(ancestors) > 64 {
		w.complete = false // depth backstop, in addition to the ancestor-cycle guard
		return nil
	}
	root, err := w.trees.parse(src, content)
	if err != nil {
		return err
	}
	if root.Head() != "kicad_sch" {
		return fmt.Errorf("kicad: %q is not a .kicad_sch file (root is %q)", src, root.Head())
	}

	name := ""
	if id == "/" {
		if tb := root.Child("title_block"); tb != nil {
			w.d.Name = atomOf(tb.Child("title").Arg(1))
		}
		name = w.d.Name
		if u := uuidOf(root); u != "" {
			instPath = "/" + u
		}
	}

	k := int64(len(w.srcs))
	w.srcs = append(w.srcs, src)
	sc := sheetScope{offset: netgraph.Point{X: k * instStep}, instPath: instPath, src: src, syms: w.syms, wirePfx: id, promoted: promoted}
	if id != "/" {
		sc.prefix = id
		name = unescapeName(path.Base(id))
	}
	busAt, busLabelled, busDrivers := sheetBusNames(root, w.aliases)
	reusedSheet := reusedSheetFiles(root)
	w.libs.collect(root, src)
	w.comps.collect(root, src, instPath)
	collectSheetNets(root, sc, &w.in)
	w.buses = append(w.buses, collectBuses(root, src, sc.local)...)
	w.groupBuses = append(w.groupBuses, collectGroupBuses(root, src, w.aliases, sc.local)...)
	for _, r := range rangeLabels(root, src) {
		if !slices.ContainsFunc(w.ranges, func(o *ir.RangeLabel) bool {
			return o.GetLabel() == r.GetLabel() && o.GetProv().GetSourceFile() == src
		}) {
			w.ranges = append(w.ranges, r)
		}
	}
	w.d.Sheets = append(w.d.Sheets, &ir.Sheet{
		Id:   id,
		Name: name,
		Prov: &ir.Provenance{SourceFile: src},
	})

	for _, sub := range root.Children("sheet") {
		file := propValue(sub, "Sheetfile")
		childID := sheetChildID(id, propValue(sub, "Sheetname"))
		// Each sheet pin gets the parent half of its port. That half is an anchor with the
		// CHILD-qualified name that the child's hierarchical_label emits, so label-union joins the
		// two sheets. Emitted even when the child fails to open, so a partial read still names the
		// parent net.
		for _, p := range sub.Children("pin") {
			if at := sheetPt(p.Child("at")); at != nil {
				w.in.anchors = append(w.in.anchors, netgraph.Anchor{At: sc.at(gp(at)), Label: childID + "/" + netName(atomOf(p.Arg(1))), Rank: rankSheetPin + sc.depth(), Sheet: sc.prefix})
			}
		}
		if file == "" || ancestors[file] {
			w.complete = false // unreferenced or a cycle back to an ancestor
			continue
		}
		childBytes, err := w.trees.open(file)
		if err != nil {
			w.complete = false // a missing/unreadable sub-sheet is skipped, not fatal
			continue
		}
		childAnc := map[string]bool{src: true}
		for a := range ancestors {
			childAnc[a] = true
		}
		if err := w.walk(childBytes, file, childID, instPath+"/"+uuidOf(sub), childAnc, busPinPromotions(sub, sc, busAt, busLabelled, busDrivers, w.aliases, reusedSheet[propValue(sub, "Sheetfile")])); err != nil {
			return err
		}
	}
	return nil
}

// hierWireNets runs the same combined solve as ReadSchematicHierarchyNets and returns each wire's
// uuid -> solved net name (WS1-022). The geometry reader uses it so its wire net names are
// byte-identical to the netlist read's (same N$ numbering, same per-instance qualification). A
// finding's net -> wire -> sheet join needs that match. It repeats the walk's traversal but collects
// only solver inputs. A nil open reads the root sheet alone.
func hierWireNets(rootName string, rootContent []byte, trees *sheetTrees, aliases map[string][]string, openSym func(string) ([]byte, error)) map[string]netgraph.NetRef {
	syms := newSymLibCache(openSym)
	var in netInputs
	var k int64

	var walk func(content []byte, src, id, instPath string, ancestors map[string]bool, promoted map[string]promotion)
	walk = func(content []byte, src, id, instPath string, ancestors map[string]bool, promoted map[string]promotion) {
		if len(ancestors) > 64 {
			return
		}
		root, err := trees.parse(src, content)
		if err != nil || root.Head() != "kicad_sch" {
			return
		}
		if id == "/" {
			if u := uuidOf(root); u != "" {
				instPath = "/" + u
			}
		}
		busAt, busLabelled, busDrivers := sheetBusNames(root, aliases)
		reusedSheet := reusedSheetFiles(root)
		sc := sheetScope{offset: netgraph.Point{X: k * instStep}, instPath: instPath, src: src, syms: syms, wirePfx: id, promoted: promoted}
		if id != "/" {
			sc.prefix = id
		}
		k++
		collectSheetNets(root, sc, &in)
		for _, sub := range root.Children("sheet") {
			file := propValue(sub, "Sheetfile")
			childID := sheetChildID(id, propValue(sub, "Sheetname"))
			for _, p := range sub.Children("pin") {
				if at := sheetPt(p.Child("at")); at != nil {
					in.anchors = append(in.anchors, netgraph.Anchor{At: sc.at(gp(at)), Label: childID + "/" + netName(atomOf(p.Arg(1))), Rank: rankSheetPin + sc.depth(), Sheet: sc.prefix})
				}
			}
			if file == "" || ancestors[file] {
				continue
			}
			childBytes, err := trees.open(file)
			if err != nil {
				continue
			}
			childAnc := map[string]bool{src: true}
			for a := range ancestors {
				childAnc[a] = true
			}
			walk(childBytes, file, childID, instPath+"/"+uuidOf(sub), childAnc, busPinPromotions(sub, sc, busAt, busLabelled, busDrivers, aliases, reusedSheet[propValue(sub, "Sheetfile")]))
		}
	}

	walk(rootContent, rootName, "/", "", map[string]bool{}, nil)
	_, _, wireNets := netgraph.Build(in.wires, in.anchors, in.pins, in.terminals, kicadNaming)
	return wireNets
}

// stampNetSheets records on each net the sheet instances that the net touches (WS9-028), so a net
// finding gets a sheet badge like a component one. Membership comes from pointNets and each point's X
// band (the instStep offset that hierDangles decodes), so a wireless single-pin net on a sub-sheet is
// placed too. Ids come out in sheet order. A single-sheet read gets no attribute, since the badge
// layer hides badges below two sheets.
func stampNetSheets(nets []*ir.Net, pointNets map[netgraph.Point]netgraph.NetRef, sheets []*ir.Sheet) {
	if len(sheets) <= 1 {
		return
	}
	// Key by the per-instance net id, NOT the name (WS9), or two distinct nets sharing a name both get
	// the union of their sheets and a design-global finding shows up on every sheet. A pinless net has
	// no id and keys by name.
	sheetKey := func(r netgraph.NetRef) string {
		if r.ID != "" {
			return r.ID
		}
		return r.Name
	}
	// net key -> band -> present, then flattened in band (sheet) order.
	bands := map[string]map[int64]bool{}
	for pt, ref := range pointNets {
		k := floorDiv(pt.X+instStep/2, instStep)
		if k < 0 || k >= int64(len(sheets)) {
			continue
		}
		key := sheetKey(ref)
		if bands[key] == nil {
			bands[key] = map[int64]bool{}
		}
		bands[key][k] = true
	}
	for _, n := range nets {
		key := n.GetId()
		if key == "" {
			key = n.GetName()
		}
		present := bands[key]
		if len(present) == 0 {
			continue
		}
		var ids []string
		for k := int64(0); k < int64(len(sheets)); k++ {
			if present[k] {
				ids = append(ids, sheets[k].GetId())
			}
		}
		if len(ids) == 0 {
			continue
		}
		if n.Attributes == nil {
			n.Attributes = map[string]string{}
		}
		n.Attributes[netgraph.AttrSheets] = netgraph.EncodeSheets(ids)
	}
}

// hierDangles translates dangling endpoints back out of their instance offset bands into
// sheet-frame coordinates (the viewer draws these on the sheet), attributing each to its
// instance's source file.
func hierDangles(dangles []netgraph.Dangle, srcs []string, sheets []*ir.Sheet) []*ir.DanglingEndpoint {
	var out []*ir.DanglingEndpoint
	for _, dg := range dangles {
		k := floorDiv(dg.At.X+instStep/2, instStep)
		src := ""
		if k >= 0 && k < int64(len(srcs)) {
			src = srcs[k]
		}
		prov := &ir.Provenance{SourceFile: src}
		if dg.WireId != "" {
			prov.NativeId, prov.NativeIdKind = dg.WireId, kicadNativeIDKind
		}
		out = append(out, &ir.DanglingEndpoint{X: dg.At.X - k*instStep, Y: dg.At.Y, Prov: prov, Sheet: bandSheet(dg.At, sheets)})
	}
	return out
}

// bandSheet is the id of the sheet instance whose grid band holds p, the band hierDangles and
// stampNetSheets read. It is "" when p falls outside every band.
func bandSheet(p netgraph.Point, sheets []*ir.Sheet) string {
	k := floorDiv(p.X+instStep/2, instStep)
	if k < 0 || k >= int64(len(sheets)) {
		return ""
	}
	return sheets[k].GetId()
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}
