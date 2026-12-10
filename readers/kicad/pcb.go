package kicad

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
	"github.com/panyam/agni/internal/refdes"
	"github.com/panyam/agni/internal/sexpr"
)

// kicadNativeIDKind tags a KiCad uuid in Provenance. Unlike the EDIF rename &id, a KiCad
// uuid is stable across exports, so it is a sound native id. The semantic keys (ref_des,
// net name, pad) remain the cross-revision join key.
const kicadNativeIDKind = "kicad-uuid"

// Read parses a KiCad .kicad_pcb board into an ir.Design.
//
// Fidelity: lossy-bounded (netlist subset). We extract physical components (from
// footprints), the footprints they place (the provisional physical tier), and net
// connectivity (from pad net assignments). The logical structure (part types, pins, and
// multi-unit sections) lives in the .kicad_sch schematic and is a separate reader; a PCB
// component therefore has no ComponentSections. sourceFile is recorded in provenance only;
// the caller owns file I/O so the core is runtime-agnostic (CONSTRAINTS C1).
func Read(r io.Reader, sourceFile string) (*ir.Design, error) {
	if readNetlistWholeTree {
		root, _, err := parseBoard(r)
		if err != nil {
			return nil, err
		}
		if root.Head() != "kicad_pcb" {
			return nil, fmt.Errorf("kicad: not a .kicad_pcb file (root is %q)", root.Head())
		}
		return extractPCB(root, sourceFile), nil
	}
	b := newNetlistBuild(sourceFile)
	root, err := sexpr.ParseWith(r, sexpr.KiCadStrings, sexpr.Skips{
		Heads: netlistSkips, Implicit: implicitHeads,
		Take: netlistItemHeads, Took: b.took,
	})
	if err != nil {
		return nil, err
	}
	upgrade(root)
	if root.Head() != "kicad_pcb" {
		return nil, fmt.Errorf("kicad: not a .kicad_pcb file (root is %q)", root.Head())
	}
	return b.finish(root), nil
}

// netlistItemHeads are the top-level lists Read takes as each one closes (agni issue 2344). A
// footprint and a zone go into the netlist, and a via leaves the tree, since netlistSkips cannot
// leave it out.
var netlistItemHeads = []string{"footprint", "zone", "via"}

// took hears each footprint, zone and via as it closes. One at the top level leaves the tree, after
// a footprint or zone goes into the netlist. One inside another list, such as a footprint's own
// zone, stays.
func (b *netlistBuild) took(n *node, path []sexpr.Open) bool {
	if len(path) != 1 || path[0].Head() != "kicad_pcb" {
		return true
	}
	switch n.Head() {
	case "footprint":
		upgradeFootprintText(n)
		b.footprint(n)
	case "zone":
		b.zone(n)
	}
	return false
}

// readNetlistWholeTree makes Read parse every list a board read keeps, as it did before agni issue
// 2344. A test sets it to run a netlist test against both reads.
var readNetlistWholeTree bool

// extractPCB walks the board tree and builds the netlist IR: nets, physical components
// (footprints), the footprint library, and pad-to-net connections.
func extractPCB(root *node, src string) *ir.Design {
	b := newNetlistBuild(src)
	for _, fp := range root.Children("footprint") {
		b.footprint(fp)
	}
	for _, z := range root.Children("zone") {
		b.zone(z)
	}
	return b.finish(root)
}

// netlistBuild builds a board's netlist one footprint and one zone at a time, so a read can hand it
// each one as its list closes (agni issue 2344).
type netlistBuild struct {
	src string
	d   *ir.Design
	// Nets are keyed by name, built from the pads that reference them. This handles both the older
	// (net <number> "<name>") pad form and the KiCad 10 (net "<name>") name-only form. The
	// top-level (net ...) table is not needed. An empty name is the "no net" sentinel and is skipped.
	netByName map[string]*ir.Net
	// Dedup connections per net so a pad number that appears twice on the same net (e.g. a split
	// thermal pad) counts once.
	connSeen map[*ir.Net]map[string]bool
	seenFp   map[string]bool
	// pours lists the nets a zone fills, in zone order. finish marks them once every footprint has
	// made its nets.
	pours []string
}

func newNetlistBuild(src string) *netlistBuild {
	return &netlistBuild{
		src: src,
		d: &ir.Design{
			IrVersion:    "0",
			SourceFormat: "kicad-pcb",
			Attributes:   map[string]string{},
			Prov:         &ir.Provenance{SourceFile: src},
		},
		netByName: map[string]*ir.Net{},
		connSeen:  map[*ir.Net]map[string]bool{},
		seenFp:    map[string]bool{},
	}
}

// footprint adds one placed footprint: its component, its library footprint and its pads'
// connections.
func (b *netlistBuild) footprint(fp *node) {
	src, d := b.src, b.d
	ref := propValue(fp, "Reference")
	// A placeholder reference ("REF**", "C?1845") is annotation state, not an identity, so
	// keying it merges distinct parts' pads onto one component (WS1-024). BOTH this reader
	// and the board-geometry one skip placeholder footprints, as they skip Reference-less
	// graphics, so the two artifacts agree on the component set. The predicate is
	// internal/refdes's rather than this reader's; see its package comment.
	if ref == "" || refdes.IsPlaceholder(ref) {
		return
	}
	fpid := atomOf(fp.Arg(1))
	comp := &ir.Component{
		RefDes:       ref,
		FootprintRef: fpid,
		Attributes:   map[string]string{},
		Prov:         &ir.Provenance{SourceFile: src, NativeId: uuidOf(fp), NativeIdKind: kicadNativeIDKind},
	}
	props := map[string]string{}
	for _, key := range partIdentityProps {
		if v := propValue(fp, key); v != "" {
			comp.Attributes[key] = v
			props[key] = v
		}
	}
	sectionProps(fp, props)
	// A footprint marks do-not-populate as a token in its attr list, (attr smd dnp) (agni issue
	// 1970). It becomes the same dnp=yes the schematic reader writes from (dnp yes), on the part
	// and its section, so classify reads one spelling from either file.
	if footprintDNP(fp) {
		comp.Attributes["dnp"] = "yes"
		props["dnp"] = "yes"
	}
	// A placed footprint is one physical section (a board has no multi-unit split). Emit it
	// so section-aware consumers (diff's per-section part_ref, check's pin walk) see the same
	// structure they get from EDIF/schematic readers; the "part" is the footprint.
	comp.Sections = []*ir.ComponentSection{{
		Index: 0,
		// The same properties go on the SECTION as well as the component. A placed footprint is one
		// section, so the two hold the same values, and consumers read different halves. The
		// datasheet join reads the component, and the EDIF writer emits a section's attributes as
		// the instance's properties (agni issue 584).
		Attributes: props,
		PartRef:    fpid,
		LibraryRef: libPrefix(fpid),
		Prov:       &ir.Provenance{SourceFile: src, NativeId: uuidOf(fp), NativeIdKind: kicadNativeIDKind},
	}}
	d.Components = append(d.Components, comp)

	if fpid != "" && !b.seenFp[fpid] {
		b.seenFp[fpid] = true
		d.Footprints = append(d.Footprints, &ir.Footprint{
			Name:    fpid,
			Library: libPrefix(fpid),
			Prov:    &ir.Provenance{SourceFile: src},
		})
	}

	for _, pad := range fp.Children("pad") {
		name := padNetName(pad)
		if name == "" {
			continue // unconnected pad
		}
		net := b.netByName[name]
		if net == nil {
			net = &ir.Net{Name: name, Prov: &ir.Provenance{SourceFile: src}}
			b.netByName[name] = net
			d.Nets = append(d.Nets, net)
		}
		// KiCad copies a schematic pin's no-connect FLAG onto its pad as a "+no_connect" suffix on
		// the pin type. So a read of the board alone marks the net as the schematic read does.
		// The flag is the designer's statement that the pin is left open on purpose (agni issue
		// 1023). A bare "no_connect" is the pin's electrical type, an NC pin on the part, and is
		// not the flag.
		if pt := pad.Child("pintype"); pt != nil && strings.HasSuffix(atomOf(pt.Arg(1)), "+no_connect") {
			if net.Attributes == nil {
				net.Attributes = map[string]string{}
			}
			net.Attributes[netgraph.AttrNoConnect] = "true"
		}
		pin := atomOf(pad.Arg(1))
		key := ref + "." + pin
		if b.connSeen[net] == nil {
			b.connSeen[net] = map[string]bool{}
		}
		if b.connSeen[net][key] {
			continue
		}
		b.connSeen[net][key] = true
		net.Connections = append(net.Connections, &ir.Connection{
			ComponentRef: ref,
			PinRef:       pin,
			Prov:         &ir.Provenance{SourceFile: src},
		})
	}
}

// zone notes the net a zone's copper fills.
func (b *netlistBuild) zone(z *node) {
	if nn := z.Child("net_name"); nn != nil {
		b.pours = append(b.pours, atomOf(nn.Arg(1)))
	}
}

// finish reads the board's header from root, marks the poured nets and returns the design.
func (b *netlistBuild) finish(root *node) *ir.Design {
	d := b.d
	if g := root.Child("generator"); g != nil {
		d.Attributes["kicad_generator"] = atomOf(g.Arg(1))
	}
	if v := root.Child("version"); v != nil {
		d.Attributes["kicad_version"] = atomOf(v.Arg(1))
	}
	if tb := root.Child("title_block"); tb != nil {
		d.Name = atomOf(tb.Child("title").Arg(1))
	}
	// A zone names the net its copper fills. The role pass reads that as a power mark on a net whose
	// name reads as a supply, as it reads an Altium pour (agni issue 2012).
	for _, name := range b.pours {
		if net := b.netByName[name]; net != nil && name != "" {
			if net.Attributes == nil {
				net.Attributes = map[string]string{}
			}
			net.Attributes[netgraph.AttrPourNet] = "true"
		}
	}
	// A board file from before the dnp token cannot mark a footprint unfitted, so only a newer one
	// says the reader looked (agni issue 1970).
	if boardCarriesDNP(d.Attributes["kicad_version"]) {
		d.InputDiagnostics = &ir.InputDiagnostics{Supplied: []string{"dnp"}}
	}
	return d
}

// padNetName returns the net name a pad is on, or "" if it has none. Handles both the
// older (net <number> "<name>") form and the KiCad 10 (net "<name>") form by taking the
// last argument (always the name).
func padNetName(pad *node) string {
	nref := pad.Child("net")
	if nref == nil || len(nref.Kids) < 2 {
		return ""
	}
	return atomOf(nref.Arg(len(nref.Kids) - 1))
}

// propValue returns the value of the first (property "<key>" "<value>" ...) child of n.
func propValue(n *node, key string) string {
	for _, p := range n.Children("property") {
		if atomOf(p.Arg(1)) == key {
			return atomOf(p.Arg(2))
		}
	}
	return ""
}

// sectionProps copies the properties of a symbol or footprint into a section's attributes, so a house
// field ("Part Number", "DNP") reaches the lexicon's attribute keys. It skips the reference and any key
// the attributes already hold, such as a partIdentityProps value. It also skips a field KiCad leaves
// empty, as propValue does.
func sectionProps(n *node, into map[string]string) {
	for _, p := range n.Children("property") {
		key, v := atomOf(p.Arg(1)), atomOf(p.Arg(2))
		if key == "" || key == "Reference" || v == "" {
			continue
		}
		if _, ok := into[key]; !ok {
			into[key] = v
		}
	}
}

// propNode returns the (property "key" ...) child node, or nil. Unlike propValue it exposes
// the whole node so callers can read the property's position/effects, not just its value.
func propNode(n *node, key string) *node {
	for _, p := range n.Children("property") {
		if atomOf(p.Arg(1)) == key {
			return p
		}
	}
	return nil
}

// uuidOf returns a node's (uuid "...") child value, or "".
func uuidOf(n *node) string {
	if u := n.Child("uuid"); u != nil {
		return atomOf(u.Arg(1))
	}
	return ""
}

// libPrefix returns the library part of a "Lib:Name" id (footprint id or symbol lib_id),
// or "" if unqualified.
func libPrefix(id string) string {
	if i := strings.IndexByte(id, ':'); i >= 0 {
		return id[:i]
	}
	return ""
}

// firstDNPBoardVersion is the first board-file version whose footprint attr list can carry dnp.
// KiCad's own history in pcb_io_kicad_sexpr.h reads "20230410 DNP attribute propagated from
// schematic to attr". KiCad 8.0 files are 20240108 and carry it.
const firstDNPBoardVersion = 20230410

// boardCarriesDNP reports whether a board file of this (version ...) can mark a footprint
// do-not-populate. A missing or unreadable version reads as too old.
func boardCarriesDNP(version string) bool {
	v, err := strconv.Atoi(strings.TrimSpace(version))
	return err == nil && v >= firstDNPBoardVersion
}

// footprintDNP reports whether a footprint's attr list holds the dnp token.
func footprintDNP(fp *node) bool {
	attr := fp.Child("attr")
	if attr == nil {
		return false
	}
	for _, k := range attr.Kids[1:] {
		if !k.IsList && k.Atom == "dnp" {
			return true
		}
	}
	return false
}
