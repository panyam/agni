package geda

import (
	"slices"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/refdes"
	"github.com/panyam/agni/internal/symread"
)

// A gEDA design is hierarchical when a placed symbol names a sub-sheet with source= (agni issue 134).
// The placeholder's pins are the sub-sheet's ports: the sub-sheet draws a port symbol whose refdes is
// the placeholder pin's pinlabel. The read follows Lepton's own netlister, with its defaults:
//
//   - each placement reads the sub-sheet again, so a block placed twice is two sets of parts and nets;
//   - a part inside is named <placement>/<refdes>, such as X1/R1;
//   - a net inside is named <placement>/<name>, such as X1/N1, net= power names included;
//   - a net reaching a port takes the parent's net on the matching placeholder pin, and its name;
//   - the placeholder and the port symbols are not parts.
//
// testdata/hier.lepton.net is lepton-netlist's output for testdata/hier_top.sch, and
// TestHierarchyReadsAsLeptonNetlists does holds the read to it.

// hierSeparator joins a placement's refdes to the names inside it, as Lepton's
// refdes-attribute-separator and netname-attribute-separator do by default.
const hierSeparator = "/"

// maxHierDepth bounds how deep a read walks into sub-sheets, as a guard beside the cycle check.
const maxHierDepth = 32

// hierInstance is one placement whose symbol names a sub-sheet.
type hierInstance struct {
	ref, symref, source string
}

// sheetSource returns the sub-sheet a placement names: the instance's source= attribute, else the
// symbol's own, else "".
func sheetSource(attrs map[string]string, symref string, open SymbolOpener, cache map[string]string) string {
	if s := strings.TrimSpace(attrs["source"]); s != "" {
		return s
	}
	if open == nil {
		return ""
	}
	if s, ok := cache[symref]; ok {
		return s
	}
	s := ""
	if data, err := open(symref); err == nil {
		s = symbolAttr(splitLines(data), "source")
	}
	cache[symref] = s
	return s
}

// symbolAttr is a top-level attribute of a .sym, one outside any pin's attribute block.
func symbolAttr(lines []string, key string) string {
	depth := 0
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		switch t {
		case "{":
			depth++
			continue
		case "}":
			depth--
			continue
		}
		if depth == 0 {
			if k, v, ok := splitAttr(t); ok && k == key {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

// expandHierarchy reads each placement's sub-sheet into d in place of the placeholder. stack is the
// sub-sheet files the read is inside, so a sheet that places itself is refused rather than walked
// forever.
func expandHierarchy(d *ir.Design, hier []hierInstance, open SymbolOpener, stack []string) {
	missing := map[string]*ir.UnexpandedHierarchy{}
	for _, h := range hier {
		reason := ir.UnexpandedReason_UNEXPANDED_REASON_UNSPECIFIED
		var lines []string
		switch data, err := open(h.source); {
		case slices.Contains(stack, h.source) || len(stack) >= maxHierDepth:
			reason = ir.UnexpandedReason_UNEXPANDED_REASON_CYCLE
		case err != nil:
			reason = ir.UnexpandedReason_UNEXPANDED_REASON_FILE_MISSING
		default:
			lines = splitLines(data)
			if !IsGeda([]byte(strings.Join(firstN(lines, 3), "\n"))) {
				reason = ir.UnexpandedReason_UNEXPANDED_REASON_FILE_MISSING
			}
		}
		if reason != ir.UnexpandedReason_UNEXPANDED_REASON_UNSPECIFIED {
			// The placeholder stays a part, so its pins keep their nets and the read says what it
			// left out.
			if u := missing[h.source]; u != nil {
				u.InstanceCount++
			} else {
				u := &ir.UnexpandedHierarchy{Name: h.source, Kind: "geda-source", InstanceCount: 1, Reason: reason}
				missing[h.source] = u
				ensureDiag(d).UnexpandedHierarchy = append(ensureDiag(d).UnexpandedHierarchy, u)
			}
			continue
		}
		child, childHier := extractSheet(lines, h.source, open)
		expandHierarchy(child, childHier, open, append(slices.Clone(stack), h.source))
		graft(d, child, h)
	}
	diag := ensureDiag(d)
	diag.RefDesCollisions = symread.RefDesCollisions(d.Components)
	diag.UnannotatedComponents = refdes.Unannotated(d.Components)
}

// graft puts a sub-sheet's parts and nets into d under placement h, joins each port's net to the
// parent's net on the matching placeholder pin, and drops the placeholder.
func graft(d, child *ir.Design, h hierInstance) {
	prefix := h.ref + hierSeparator
	// The placeholder's pins by label, from its part type, and the parent net on each.
	labelPin := map[string]string{}
	if p := partOf(d, h.ref); p != nil {
		for _, pin := range p.GetPins() {
			if pin.GetName() != "" {
				labelPin[pin.GetName()] = pin.GetDesignator()
			}
		}
	}
	parentNet := map[string]*ir.Net{} // placeholder pin -> the parent's net on it
	for _, n := range d.Nets {
		for _, c := range n.Connections {
			if c.ComponentRef == h.ref {
				parentNet[c.PinRef] = n
			}
		}
	}
	ports := map[string]bool{}
	for _, c := range child.Components {
		if _, ok := labelPin[c.RefDes]; ok {
			ports[c.RefDes] = true
		}
	}

	// Each child net either joins the parent net its port reaches or comes in under the prefix.
	for _, n := range child.Nets {
		var into *ir.Net
		var kept []*ir.Connection
		for _, c := range n.Connections {
			if ports[c.ComponentRef] {
				if p := parentNet[labelPin[c.ComponentRef]]; p != nil && into == nil {
					into = p
				}
				continue
			}
			c.ComponentRef = prefix + c.ComponentRef
			kept = append(kept, c)
		}
		if into != nil {
			into.Connections = append(into.Connections, kept...)
			continue
		}
		n.Connections = kept
		n.Name = prefix + n.Name
		if n.Id != "" {
			n.Id = prefix + n.Id
		}
		d.Nets = append(d.Nets, n)
	}

	// The placeholder is not a part, and neither are the ports.
	for _, n := range d.Nets {
		n.Connections = slices.DeleteFunc(n.Connections, func(c *ir.Connection) bool { return c.ComponentRef == h.ref })
	}
	d.Nets = slices.DeleteFunc(d.Nets, func(n *ir.Net) bool { return len(n.Connections) == 0 && isSynthetic(n.Name) })
	d.Components = slices.DeleteFunc(d.Components, func(c *ir.Component) bool { return c.RefDes == h.ref })
	for _, c := range child.Components {
		if ports[c.RefDes] {
			continue
		}
		c.RefDes = prefix + c.RefDes
		d.Components = append(d.Components, c)
	}
	slices.SortStableFunc(d.Components, func(a, b *ir.Component) int { return strings.Compare(a.RefDes, b.RefDes) })

	mergeLibraries(d, child)
	// A wire end on a placeholder pin lands on a hierarchical sheet pin, as KiCad's do, since the
	// placeholder is no longer a part.
	pinLabel := map[string]string{}
	for label, pin := range labelPin {
		pinLabel[pin] = label
	}
	for _, e := range d.GetInputDiagnostics().GetWireEndpoints() {
		if e.LandedKind == "pin" && e.LandedRef == h.ref {
			e.LandedKind, e.LandedPin = "sheet_pin", pinLabel[e.LandedPin]
		}
	}
	if cd := child.GetInputDiagnostics(); cd != nil {
		diag := ensureDiag(d)
		// The sub-sheet's wire ends, on the sheet named for its placement, so two placements' ends at
		// one point stay two ends. A port's pin is a sheet pin from inside too.
		sheet := func(s string) string {
			if s == "" {
				return h.ref
			}
			return prefix + s
		}
		for _, e := range cd.GetWireEndpoints() {
			e.Sheet = sheet(e.Sheet)
			switch {
			case e.LandedKind == "pin" && ports[e.LandedRef]:
				e.LandedKind, e.LandedRef, e.LandedPin = "sheet_pin", h.ref, e.LandedRef
			case e.LandedKind == "pin":
				e.LandedRef = prefix + e.LandedRef
			}
			diag.WireEndpoints = append(diag.WireEndpoints, e)
		}
		for _, e := range cd.GetDanglingEndpoints() {
			e.Sheet = sheet(e.Sheet)
			diag.DanglingEndpoints = append(diag.DanglingEndpoints, e)
		}
		// A sub-sheet that could not check its wire ends leaves the whole design unchecked.
		if !slices.Contains(cd.GetSupplied(), "wire_endpoints") {
			diag.Supplied = slices.DeleteFunc(diag.Supplied, func(c string) bool { return c == "wire_endpoints" })
		}
		for _, u := range cd.GetUnresolvedSymbols() {
			for i, r := range u.RefDes {
				u.RefDes[i] = prefix + r
			}
			diag.UnresolvedSymbols = append(diag.UnresolvedSymbols, u)
		}
		diag.UnexpandedHierarchy = append(diag.UnexpandedHierarchy, cd.GetUnexpandedHierarchy()...)
		diag.UnmodeledBuses = append(diag.UnmodeledBuses, cd.GetUnmodeledBuses()...)
	}
}

// isSynthetic reports an unnamed net's generated name, which nothing outside the read refers to.
func isSynthetic(name string) bool { return name == "" || strings.HasPrefix(name, "N$") }

// partOf is the part type a component's first section references.
func partOf(d *ir.Design, ref string) *ir.PartType {
	var part string
	for _, c := range d.Components {
		if c.RefDes == ref && len(c.Sections) > 0 {
			part = c.Sections[0].PartRef
			break
		}
	}
	for _, lib := range d.Libraries {
		for _, p := range lib.Parts {
			if p.Name == part {
				return p
			}
		}
	}
	return nil
}

// mergeLibraries adds child's part types to d's library, one per name.
func mergeLibraries(d, child *ir.Design) {
	if len(child.Libraries) == 0 {
		return
	}
	if len(d.Libraries) == 0 {
		d.Libraries = child.Libraries
		return
	}
	have := map[string]bool{}
	for _, p := range d.Libraries[0].Parts {
		have[p.Name] = true
	}
	for _, lib := range child.Libraries {
		for _, p := range lib.Parts {
			if !have[p.Name] {
				have[p.Name] = true
				d.Libraries[0].Parts = append(d.Libraries[0].Parts, p)
			}
		}
	}
}
