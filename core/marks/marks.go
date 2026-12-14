// Package marks records what a mark's anchor looked like when the mark was made, and reads it again
// on another revision (agni issue 2397, docsite architecture/design-marks.md).
//
// A mark keeps a few named fields per anchor. On a later revision the same fields are read again,
// and the mark reads missing when its key names nothing, changed when a field differs, and unchanged
// otherwise. The fields are the ones the semantic diff counts as a component change or a hard net
// change (core/diff), so a mark and `agni diff` agree on what changed.
package marks

import (
	"fmt"
	"sort"
	"strings"

	"github.com/panyam/agni/core/model"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// Reading is what became of a mark's anchor on the design it was read against.
type Reading int

const (
	// Unchanged means the key resolves and every recorded field is the same.
	Unchanged Reading = iota
	// Changed means the key resolves and a recorded field differs.
	Changed
	// Missing means the key names nothing in the design.
	Missing
)

// Component records a part by its ref-des: its value, footprint, MPN, do-not-populate flag, and the
// net on each of its pins. It reports false when the design has no such part.
func Component(m model.Model, ref string) (map[string]string, bool) {
	c := component(m, ref)
	if c == nil {
		return nil, false
	}
	out := partFields(c, "")
	for pin, net := range pinNets(m, ref) {
		out["pin "+pin] = net
	}
	return out, true
}

// Pin records a pin by its part's ref-des and pin number: the net it is on and its part's value. It
// reports false when the part is gone or has no such pin on any net.
func Pin(m model.Model, ref, pin string) (map[string]string, bool) {
	c := component(m, ref)
	if c == nil {
		return nil, false
	}
	net, ok := pinNets(m, ref)[pin]
	if !ok {
		return nil, false
	}
	return map[string]string{"net": net, "part value": c.GetAttributes()["Value"]}, true
}

// Net records a net by its name: its member pins, and each member part's value, footprint and
// do-not-populate flag. A check that judged the net judged the parts on it, so a new value on any of
// them reads as a change to the net. It reports false when no net has the name.
func Net(m model.Model, name string) (map[string]string, bool) {
	var n *ir.Net
	for _, x := range m.Nets() {
		if x.GetName() == name {
			n = x
			break
		}
	}
	if n == nil {
		return nil, false
	}
	out := map[string]string{}
	var members []string
	parts := map[string]bool{}
	for _, c := range n.GetConnections() {
		members = append(members, c.GetComponentRef()+"."+c.GetPinRef())
		parts[c.GetComponentRef()] = true
	}
	sort.Strings(members)
	out["members"] = strings.Join(members, ", ")
	for ref := range parts {
		if c := component(m, ref); c != nil {
			for k, v := range partFields(c, ref+" ") {
				if k != ref+" mpn" {
					out[k] = v
				}
			}
		}
	}
	return out, true
}

// Subject records a finding's subject by its kind, as Component, Pin and Net do. A subject of any
// other kind, such as the design or a bus, records no fields and always resolves, so its finding
// reads unchanged while it is raised.
func Subject(m model.Model, kind, ref, pin string) (map[string]string, bool) {
	switch kind {
	case "component":
		return Component(m, ref)
	case "pin":
		return Pin(m, ref, pin)
	case "net":
		return Net(m, ref)
	}
	return map[string]string{}, true
}

// Read compares the fields recorded when a mark was made with the fields read now. found is false
// when the anchor names nothing now. The reason names each field that differs, its old value and its
// new one, in field order.
func Read(recorded, now map[string]string, found bool) (Reading, string) {
	if !found {
		return Missing, "nothing in this revision has its name"
	}
	keys := map[string]bool{}
	for k := range recorded {
		keys[k] = true
	}
	for k := range now {
		keys[k] = true
	}
	var names []string
	for k := range keys {
		names = append(names, k)
	}
	sort.Strings(names)
	var diffs []string
	for _, k := range names {
		o, oldHas := recorded[k]
		n, newHas := now[k]
		switch {
		case oldHas && newHas && o != n:
			diffs = append(diffs, fmt.Sprintf("%s %s to %s", k, show(o), show(n)))
		case oldHas && !newHas:
			diffs = append(diffs, fmt.Sprintf("%s %s is gone", k, show(o)))
		case !oldHas && newHas:
			diffs = append(diffs, fmt.Sprintf("%s %s is new", k, show(n)))
		}
	}
	if len(diffs) == 0 {
		return Unchanged, ""
	}
	return Changed, strings.Join(diffs, "; ")
}

func show(v string) string {
	if v == "" {
		return "(empty)"
	}
	return v
}

func component(m model.Model, ref string) *ir.Component {
	for _, c := range m.Components() {
		if c.GetRefDes() == ref {
			return c
		}
	}
	return nil
}

// partFields are the fields core/diff compares on a part, plus its MPN, each key led by prefix.
func partFields(c *ir.Component, prefix string) map[string]string {
	a := c.GetAttributes()
	return map[string]string{
		prefix + "value":     a["Value"],
		prefix + "footprint": a["Footprint"],
		prefix + "dnp":       a["dnp"],
		prefix + "mpn":       c.GetMpn(),
	}
}

// pinNets maps each of a part's pins to the net it is on.
func pinNets(m model.Model, ref string) map[string]string {
	out := map[string]string{}
	for _, n := range m.Nets() {
		for _, c := range n.GetConnections() {
			if c.GetComponentRef() == ref {
				out[c.GetPinRef()] = n.GetName()
			}
		}
	}
	return out
}
