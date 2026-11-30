package check

import (
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// MarksNamedRail reports whether the source marks n as a named rail (agni issues 426, 1958). Three
// marks count. The source declares the net a rail or a ground (classify.AttrDeclaredRole, which a
// reader writes from its own format and the role pass writes from a power symbol or power port). A
// power flag marks it fed (power_driven). Or a global label joins it by name and the name reads as a
// rail, as MNT Reform's VIN does. A rail-like name alone is not a mark, since the lexicon guesses it
// rather than the source saying it. A global label alone is not one either, since a signal net can
// carry one (agni issue 1252).
func MarksNamedRail(m Model, n *ir.Net) bool {
	a := n.GetAttributes()
	if classify.DeclaresRole(n, ir.Role_ROLE_RAIL) || classify.DeclaresRole(n, ir.Role_ROLE_GROUND) ||
		a[netgraph.AttrPowerDriven] == "true" {
		return true
	}
	byName := a[netgraph.AttrGlobal] == "true" || a[netgraph.AttrExternal] == "true"
	return byName && (m.IsRailNet(n) || m.IsGroundNet(n))
}

// NamesRails reports whether any net in m carries a named-rail mark (see MarksNamedRail). It answers
// CapNamedRails. A plain EDIF netlist carries none, so a rule scoped to named rails has nothing to
// judge there and must not report its empty set as a clean one.
func NamesRails(m Model) bool {
	for _, n := range m.Nets() {
		if MarksNamedRail(m, n) {
			return true
		}
	}
	return false
}

// A zero-ohm link is a net boundary in the netlist and not in the circuit. Imagine a rail joined to
// its converter's output node through a 0 Ohm resistor. It is one rail with two names, so a rule
// asking what sits on the rail asks across the link (agni issue 1015).

// ZeroOhmLink reports whether ref is a fitted resistor whose value is zero ohms. Some libraries write
// the part name as the Value (`R_0R_22.4A_0603`). Ingestion reads the value out of that name (agni
// issue 1115), so the name needs no reading here.
func ZeroOhmLink(m Model, ref string) bool {
	if m.ComponentClass(ref) != ClassResistor || !m.IsFitted(ref) {
		return false
	}
	v, ok := ComponentValueIn(m, ref, UnitOhm)
	return ok && v == 0
}

// JoinedNet is one net of a rail and the zero-ohm link that joined it. The link is "" for the net
// the question started from.
type JoinedNet struct {
	Net *ir.Net
	Via string
}

// JoinedRail returns n and every net joined to it through zero-ohm links, transitively, with n first
// and the rest in the order the walk reached them. It never crosses into a ground, so a 0 Ohm link
// tying a rail's return to a chassis net does not make the ground part of the rail.
func JoinedRail(m Model, n *ir.Net) []JoinedNet {
	out := []JoinedNet{{Net: n}}
	if n == nil || !hasZeroOhmLink(m, n) {
		return out
	}
	netsOf := map[string][]*ir.Net{}
	for _, o := range m.Nets() {
		seen := map[string]bool{}
		for _, c := range o.Connections {
			if !seen[c.ComponentRef] {
				seen[c.ComponentRef] = true
				netsOf[c.ComponentRef] = append(netsOf[c.ComponentRef], o)
			}
		}
	}
	visited := map[string]bool{n.Name: true}
	for i := 0; i < len(out); i++ {
		for _, c := range out[i].Net.Connections {
			if !ZeroOhmLink(m, c.ComponentRef) || len(netsOf[c.ComponentRef]) != 2 {
				continue
			}
			for _, o := range netsOf[c.ComponentRef] {
				if visited[o.Name] || m.IsGroundNet(o) {
					continue
				}
				visited[o.Name] = true
				out = append(out, JoinedNet{Net: o, Via: c.ComponentRef})
			}
		}
	}
	return out
}

// hasZeroOhmLink reports whether a zero-ohm link touches n, so JoinedRail indexes the design only
// when there is a link to cross.
func hasZeroOhmLink(m Model, n *ir.Net) bool {
	for _, c := range n.Connections {
		if ZeroOhmLink(m, c.ComponentRef) {
			return true
		}
	}
	return false
}

// FirstOnRail names the first fitted part of the class on n or on a net joined to it through
// zero-ohm links. It also returns the joined net under that part, whose Via is "" when the net is n
// itself. The ref is "" when the rail has no such part.
func FirstOnRail(m Model, n *ir.Net, class ComponentClass) (string, JoinedNet) {
	for _, j := range JoinedRail(m, n) {
		for _, c := range j.Net.Connections {
			if m.HasClass(c.ComponentRef, class) && m.IsFitted(c.ComponentRef) {
				return c.ComponentRef, j
			}
		}
	}
	return "", JoinedNet{}
}

// BoardSource names what drives n from the board itself, and "" when nothing does. A connector on
// such a net is an outlet the board powers, so the rules asking how power ENTERS through a connector
// leave the net out (agni issue 1016). Jetson's +3V3 feeds an SFP cage and an M.2 socket from the
// board's own 3.3 V buck through a 0 Ohm link.
//
// A converter's output counts outright. It is read from structure, because a vendor symbol often
// types every pin passive. The walk has to reach a switching net through an inductor and also a
// feedback net, both within the power-entry walk's radius. A boost converter's INPUT reaches its
// switch node through the inductor as well. Asking for the feedback divider too keeps that input a
// supply entry, since a boost's divider sits on its output side. A net with neither name still counts
// when one part's switch pin sits behind the inductor and the same part's feedback pin is on the
// walk. Those are read from the pin names through the same vocabularies (agni issue 1253). A
// fixed-output buck wires its FB to the output this way.
//
// A power-output pin on a fitted part other than a connector counts when nothing on the walk is the
// input of another part with a power output. That rule keeps a dual-role USB-C port judged. There a
// load switch sources VBUS and a PD controller's power path sinks it, so power can still arrive
// through the connector and the entry rules still judge it. The pin also counts when the driver's own
// input comes from a net those parts do not feed. That shape is a cascade of regulators rather than a
// port (independentDriver, agni issue 1253).
//
// A cable-supply pin on the walk keeps a power output from counting at all (agni issue 1934). On
// Jetson a PD controller's VBUS1 sinks a port that a load switch sources. The symbol types VBUS1
// inout, and the controller feeds nothing back to the switch, so only the pin's name says power can
// arrive. The pin is read from the lexicon's cable_supply vocabulary. A converter's output still
// counts, so a rail a buck or boost drives keeps its board-driven read.
func BoardSource(m Model, n *ir.Net) string {
	r := m.Reach(n, PowerPathReachHops)
	var sw, coil, fb, out, cable string
	var sinks, drivers []string
	fbPin := map[string]string{} // part -> the net its feedback pin sits on
	for _, rn := range r.Nets {
		for _, c := range rn.Connections {
			ref := c.ComponentRef
			if IsVirtualRef(ref) || !m.IsFitted(ref) || m.HasClass(ref, ClassConnector) {
				continue
			}
			switch ConnDir(m, c) {
			case ir.PinDirection_PIN_DIRECTION_POWER_OUT:
				if out == "" {
					out = ref + "'s power output on " + rn.GetName()
				}
				drivers = append(drivers, ref)
			case ir.PinDirection_PIN_DIRECTION_POWER_IN:
				sinks = append(sinks, ref)
			}
			if cable == "" && cableSupplyPin(m, c) {
				cable = ref
			}
			if m.IsFeedbackPinName(m.PinName(c.ComponentRef, c.PinRef)) {
				if _, ok := fbPin[ref]; !ok {
					fbPin[ref] = rn.GetName()
				}
			}
		}
		if step, ok := r.Parent[rn.GetName()]; ok && sw == "" && m.HasClass(step.Through, ClassInductor) && m.HasAnyRole(rn, ir.Role_ROLE_SWITCHING) {
			sw, coil = rn.GetName(), step.Through
		}
		if fb == "" && m.HasAnyRole(rn, ir.Role_ROLE_FEEDBACK) {
			fb = rn.GetName()
		}
	}
	if sw == "" || fb == "" {
		for _, rn := range r.Nets {
			step, ok := r.Parent[rn.GetName()]
			if !ok || !m.HasClass(step.Through, ClassInductor) {
				continue
			}
			for _, c := range rn.Connections {
				if onFb, ok := fbPin[c.ComponentRef]; ok && m.IsSwitchingPinName(m.PinName(c.ComponentRef, c.PinRef)) {
					sw, coil, fb = rn.GetName(), step.Through, onFb
				}
			}
		}
	}
	switch {
	case sw != "" && fb != "":
		return "a converter's output, its switch node " + sw + " behind inductor " + coil + " and its feedback on " + fb
	case cable != "":
		return ""
	case out != "" && !anyPowerSource(m, sinks):
		return out
	}
	return independentDriver(m, drivers, sinks)
}

// cableSupplyPin reports whether c is a pin that draws on a cable's bus. The symbol may type it
// power_in, or leave it inout, passive or unspecified, since a vendor symbol often does. An input pin
// is a sense pin in KiCad, such as an INA233's Vbus (agni issue 1939). A clamp is never a sink, so a
// USB TVS array's VBUS pin does not count (agni issue 1257). Nor does a passive, a test point or a
// diode, which passes current and draws none, though its pin may be named VBUS (agni issue 1953).
func cableSupplyPin(m Model, c *ir.Connection) bool {
	if d := ConnDir(m, c); d != ir.PinDirection_PIN_DIRECTION_POWER_IN && !underTypedSupplyDir(d) {
		return false
	}
	if m.HasClass(c.ComponentRef, ClassTVS) || DrawsNoSupply(m, c.ComponentRef) {
		return false
	}
	return m.IsCableSupplyPinName(m.PinName(c.ComponentRef, c.PinRef))
}

// independentDriver names the first of drivers fed from a net where none of sinks has a power
// output, and "" when there is none. A driver with no wired input proves nothing, so it does not
// count.
func independentDriver(m Model, drivers, sinks []string) string {
	sink, driver := map[string]bool{}, map[string]bool{}
	for _, r := range sinks {
		sink[r] = true
	}
	for _, r := range drivers {
		driver[r] = true
	}
	fedBySink := map[string]bool{}
	inputs := map[string][]string{} // driver -> its input nets
	for _, n := range m.Nets() {
		for _, c := range n.Connections {
			switch dir := ConnDir(m, c); {
			case dir == ir.PinDirection_PIN_DIRECTION_POWER_OUT && sink[c.ComponentRef]:
				fedBySink[n.GetName()] = true
			case dir == ir.PinDirection_PIN_DIRECTION_POWER_IN && driver[c.ComponentRef] && !m.IsGroundNet(n):
				inputs[c.ComponentRef] = append(inputs[c.ComponentRef], n.GetName())
			}
		}
	}
	for _, r := range drivers {
		if len(inputs[r]) == 0 {
			continue
		}
		fed := false
		for _, n := range inputs[r] {
			fed = fed || fedBySink[n]
		}
		if !fed {
			return r + "'s power output"
		}
	}
	return ""
}

// anyPowerSource reports whether any of refs has a power-output pin anywhere in the design. If one
// does, its power input on a net is a path onward for power rather than a load.
func anyPowerSource(m Model, refs []string) bool {
	if len(refs) == 0 {
		return false
	}
	want := map[string]bool{}
	for _, r := range refs {
		want[r] = true
	}
	for _, n := range m.Nets() {
		for _, c := range n.Connections {
			if want[c.ComponentRef] && ConnDir(m, c) == ir.PinDirection_PIN_DIRECTION_POWER_OUT {
				return true
			}
		}
	}
	return false
}
