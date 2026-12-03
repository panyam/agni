package symread

import (
	"slices"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// HierSeparator joins a placement's reference to the names inside it, as lepton-netlist's
// refdes-attribute-separator and netname-attribute-separator do by default (agni issue 134). The
// gEDA and xschem reads name a part inside block X1 as X1/R1 and a net as X1/N1.
const HierSeparator = "/"

// MaxHierDepth bounds how deep a read walks into sub-sheets, as a guard beside the cycle check.
const MaxHierDepth = 32

// Ports says which of a sub-sheet's objects are its ports, the points where its nets meet the
// parent's (agni issue 134). Each port carries the label of the placeholder pin it joins. A gEDA
// sub-sheet draws a port as a symbol whose refdes is that label. An xschem sub-sheet draws one as
// an ipin, opin or iopin, which names the net it sits on with the label.
type Ports struct {
	// Components are the child's port parts by refdes. A port part is not a part of the design.
	Components map[string]bool
	// Nets are the child's net names that ports set.
	Nets map[string]bool
}

// Graft puts child, the read of one placement's sub-sheet, into d in place of the placement ref
// (agni issue 134). The child's parts and nets come in named ref/<name>. A child net that reaches a
// port joins the parent's net on the placeholder pin whose label the port carries, under the
// parent's name. The placeholder and the child's port parts are dropped. The child's wire ends come
// in on sheet ref, nested inside any sheet they were on, and an end on a placeholder or port pin lands
// on a sheet pin. d's designator diagnostics are the caller's to recompute once every placement is in.
func Graft(d, child *ir.Design, ref string, ports Ports) {
	prefix := ref + HierSeparator
	// The placeholder's pins by label, from its part type, and the parent net on each.
	labelPin := map[string]string{}
	if p := partOf(d, ref); p != nil {
		for _, pin := range p.GetPins() {
			if pin.GetName() != "" {
				labelPin[pin.GetName()] = pin.GetDesignator()
			}
		}
	}
	parentNet := map[string]*ir.Net{}
	for _, n := range d.Nets {
		for _, c := range n.Connections {
			if c.ComponentRef == ref {
				parentNet[c.PinRef] = n
			}
		}
	}
	portPart := func(r string) bool {
		_, isLabel := labelPin[r]
		return isLabel && ports.Components[r]
	}

	for _, n := range child.Nets {
		var into *ir.Net
		if ports.Nets[n.Name] {
			into = parentNet[labelPin[n.Name]]
		}
		var kept []*ir.Connection
		for _, c := range n.Connections {
			if portPart(c.ComponentRef) {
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

	for _, n := range d.Nets {
		n.Connections = slices.DeleteFunc(n.Connections, func(c *ir.Connection) bool { return c.ComponentRef == ref })
	}
	d.Nets = slices.DeleteFunc(d.Nets, func(n *ir.Net) bool { return len(n.Connections) == 0 && isSynthetic(n.Name) })
	d.Components = slices.DeleteFunc(d.Components, func(c *ir.Component) bool { return c.RefDes == ref })
	for _, c := range child.Components {
		if portPart(c.RefDes) {
			continue
		}
		c.RefDes = prefix + c.RefDes
		d.Components = append(d.Components, c)
	}
	slices.SortStableFunc(d.Components, func(a, b *ir.Component) int { return strings.Compare(a.RefDes, b.RefDes) })
	mergeLibraries(d, child)

	pinLabel := map[string]string{}
	for label, pin := range labelPin {
		pinLabel[pin] = label
	}
	if d.InputDiagnostics == nil {
		d.InputDiagnostics = &ir.InputDiagnostics{}
	}
	diag := d.InputDiagnostics
	for _, e := range diag.WireEndpoints {
		if e.LandedKind == "pin" && e.LandedRef == ref {
			e.LandedKind, e.LandedPin = "sheet_pin", pinLabel[e.LandedPin]
		}
	}
	cd := child.GetInputDiagnostics()
	if cd == nil {
		return
	}
	sheet := func(s string) string {
		if s == "" {
			return ref
		}
		return prefix + s
	}
	for _, e := range cd.WireEndpoints {
		e.Sheet = sheet(e.Sheet)
		switch {
		case e.LandedKind == "pin" && portPart(e.LandedRef):
			e.LandedKind, e.LandedRef, e.LandedPin = "sheet_pin", ref, e.LandedRef
		case e.LandedKind == "pin":
			e.LandedRef = prefix + e.LandedRef
		}
		diag.WireEndpoints = append(diag.WireEndpoints, e)
	}
	for _, e := range cd.DanglingEndpoints {
		e.Sheet = sheet(e.Sheet)
		diag.DanglingEndpoints = append(diag.DanglingEndpoints, e)
	}
	// A sub-sheet that could not check its wire ends leaves the whole design unchecked.
	if !slices.Contains(cd.Supplied, "wire_endpoints") {
		diag.Supplied = slices.DeleteFunc(diag.Supplied, func(c string) bool { return c == "wire_endpoints" })
	}
	for _, u := range cd.UnresolvedSymbols {
		for i, r := range u.RefDes {
			u.RefDes[i] = prefix + r
		}
		diag.UnresolvedSymbols = append(diag.UnresolvedSymbols, u)
	}
	diag.UnexpandedHierarchy = append(diag.UnexpandedHierarchy, cd.UnexpandedHierarchy...)
	diag.UnmodeledBuses = append(diag.UnmodeledBuses, cd.UnmodeledBuses...)
}

// NoteUnexpanded records one placement of a sub-sheet the read left out, counting placements of the
// same sheet under one entry.
func NoteUnexpanded(d *ir.Design, source, kind string, reason ir.UnexpandedReason) {
	if d.InputDiagnostics == nil {
		d.InputDiagnostics = &ir.InputDiagnostics{}
	}
	for _, u := range d.InputDiagnostics.UnexpandedHierarchy {
		if u.Name == source && u.Reason == reason {
			u.InstanceCount++
			return
		}
	}
	d.InputDiagnostics.UnexpandedHierarchy = append(d.InputDiagnostics.UnexpandedHierarchy,
		&ir.UnexpandedHierarchy{Name: source, Kind: kind, InstanceCount: 1, Reason: reason})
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

// mergeLibraries adds child's part types to d's first library, one per name.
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
