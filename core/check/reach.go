package check

import (
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// passClass reports whether the walk may cross a component class terminal to terminal. Those
// classes are the series pass elements. Capacitors are absent because a series cap is a DC block,
// as are diodes (polarity) and everything active.
func passClass(c ComponentClass) bool {
	switch c {
	case ClassResistor, ClassInductor, ClassFerrite, ClassFuse, ClassNetTie:
		return true
	}
	return false
}

// maxWalkFan bounds the fan-out of a net that the walk may cross INTO. A series node carries a
// handful of members and a rail or bus carries dozens, so without this guard a name-only rail (an
// EDIF "+5V" with no attributes) turns a pull-up into a doorway to the whole design.
const maxWalkFan = 16

// ProtectionReachHops is the radius every protection guard asks at, so a clamp, fuse or power pin
// counts only within two series crossings of the net. The number is ELECTRICAL (series impedance
// before the clamp conducts), not a search budget, so it is much smaller than query.reachHops, which
// answers a topology question. Widening it credits distant clamps and turns unprotected pins into
// silent passes. See docsite/content/architecture/net-solving.md#how-far-a-walk-crosses-series-parts.
const ProtectionReachHops = 2

// SupplyPathReachHops is the radius a supply-compatibility question asks at (WS3-028). One crossing
// lets a filter bead or series resistor between a regulator and its load through. Wider is wrong
// because voltage does NOT degrade along the path, so every part would look fed by every regulator.
// See docsite/content/architecture/net-solving.md#how-far-a-walk-crosses-series-parts.
const SupplyPathReachHops = 1

// PowerPathReachHops is the radius the power-entry walk asks at (UnprotectedPowerReach), one hop
// wider than ProtectionReachHops. A power entry crosses connector, fuse and bead before the
// regulator's input node, and the signal radius would stop short of the regulator and read an
// unprotected path as having nothing to protect.
const PowerPathReachHops = 3

// IsBusLike reports a shared-DISTRIBUTION net, which the series-reach walk must not cross INTO. It
// is a ground, a net marked global, a net its source declares a rail, or one with more than
// maxWalkFan connections. A declared rail stops the walk on a flat netlist that marks no net global,
// as IPC-2581 does, where a KiCad read stops at the power symbol's global net (agni issue 1958). A
// rail-looking NAME is NOT bus-like, since protection rules walk through nodes like VBUS and 5V_PROT. The power_driven
// fact does not make a net bus-like either. A PWR_FLAG marks the power entry nets, and the walk
// exists to reach those. The reach
// walk and the net.bus_like relation share this ONE definition (WS3-080), and the walk's start net
// is never treated as a stop.
//
// Reach and PowerReach leave a bus-like net out of the result, so the power guards never see the
// power pins on a crowded rail. A connector signal pulled up to 3V3 then stays a signal. Recording
// the rail would make every such pull-up a power path. On the six sample boards that moved about 75
// signal nets out of the ESD rules and changed no power entry's outcome (agni issue 157).
func IsBusLike(m Model, n *ir.Net) bool {
	a := n.GetAttributes()
	return a[netgraph.AttrGlobal] == "true" || classify.DeclaresRole(n, ir.Role_ROLE_RAIL) ||
		m.IsGroundNet(n) || len(n.Connections) > maxWalkFan
}

// Reach runs the bounded BFS over the model's pass-element adjacency, refusing a bus-like net
// outright. See walk for the shared body and admitTerminus for the other admission rule.
func (m *irModel) Reach(start *ir.Net, hops int) Reach {
	return m.walk(start, hops, false, false)
}

// PowerReach is Reach for the power-entry walk. It also crosses a fitted transistor from its source
// to its drain, or back, so a load switch between a connector and its load does not end the walk
// (agni issue 1941). A transistor touching the walk through its gate is never crossed, and neither
// is one whose far terminal the netlist does not pin to exactly one net.
func (m *irModel) PowerReach(start *ir.Net, hops int) Reach {
	return m.walk(start, hops, false, true)
}

// ReachToTerminus is Reach except that a bus-like net is admitted as a DESTINATION while still
// refused as a transit node. The walk reaches a rail, records how it got there, and does not
// continue through it.
//
// Reach excludes a bus-like net from the result set entirely, not merely from the frontier, so it
// cannot arrive at the rail where a pull-up terminates. PullUpPathToRail has its own BFS for that
// reason. Use this variant when the question's endpoint may be a rail. Endpoint versus transit is
// a property of the POSITION in the path, so filtering the node set once cannot express it (agni
// issue 374).
func (m *irModel) ReachToTerminus(start *ir.Net, hops int) Reach {
	return m.walk(start, hops, true, false)
}

// walk is the bounded BFS the reach variants share. admitTerminus decides whether a bus-like net is
// skipped entirely or recorded and never expanded. crossSwitch lets the walk cross a transistor from
// source to drain (PowerReach).
func (m *irModel) walk(start *ir.Net, hops int, admitTerminus, crossSwitch bool) Reach {
	r := Reach{Crossed: map[string]bool{}, Parent: map[string]ReachStep{}, Depth: map[string]int{}}
	if start == nil {
		return r
	}
	visited := map[string]bool{start.Name: true}
	frontier := []*ir.Net{start}
	r.Nets = append(r.Nets, start)
	r.Depth[start.Name] = 0
	for depth := 0; depth < hops && len(frontier) > 0; depth++ {
		var next []*ir.Net
		for _, n := range frontier {
			for _, c := range n.Connections {
				// A part marked do-not-populate joins nothing on the assembled board, so a link left out
				// to select an option is no path (agni issue 961).
				if !m.IsFitted(c.ComponentRef) {
					continue
				}
				var others []*ir.Net
				switch class := m.ComponentClass(c.ComponentRef); {
				case passClass(class):
					others = m.passNets[c.ComponentRef]
					if len(others) != 2 {
						continue // only a TWO-net element is a series crossing
					}
				case crossSwitch && class == ClassTransistor:
					far := m.switchFar(c.ComponentRef, c.PinRef)
					if far == nil {
						continue
					}
					others = []*ir.Net{far}
				default:
					continue
				}
				for _, o := range others {
					if visited[o.Name] || o.Name == n.Name {
						continue
					}
					busLike := IsBusLike(m, o)
					if busLike && !admitTerminus {
						continue
					}
					visited[o.Name] = true
					r.Crossed[c.ComponentRef] = true
					r.Parent[o.Name] = ReachStep{
						From: n.Name, Through: c.ComponentRef,
						FromPin: c.PinRef, ToPin: pinOn(o, c.ComponentRef),
					}
					r.Depth[o.Name] = depth + 1 // BFS, so the first visit is the shortest
					r.Nets = append(r.Nets, o)
					if busLike {
						continue // a legal destination, never a transit node
					}
					next = append(next, o)
				}
			}
		}
		frontier = next
	}
	return r
}

// switchFar returns the net on the other side of a transistor's channel from pin, meaning its drain
// when pin is its source and its source when pin is its drain. It returns nil for a gate or an
// unroled pin, and when the far terminal's pins sit on no net or on more than one.
func (m *irModel) switchFar(ref, pin string) *ir.Net {
	var want PinRole
	switch m.PinRole(ref, pin) {
	case RoleSource:
		want = RoleDrain
	case RoleDrain:
		want = RoleSource
	default:
		return nil
	}
	var far *ir.Net
	for _, p := range m.switchPins(ref) {
		if m.PinRole(ref, p) != want {
			continue
		}
		n := m.netByName[m.pinNet[ref+"\x00"+p]]
		if n == nil {
			continue
		}
		if far != nil && far.Name != n.Name {
			return nil
		}
		far = n
	}
	return far
}

// switchPins returns the pin designators each transistor has on some net, built once per model.
func (m *irModel) switchPins(ref string) []string {
	byRef := m.Memo(switchPinsKey{}, func() any {
		out := map[string][]string{}
		for _, n := range m.d.GetNets() {
			for _, c := range n.Connections {
				if m.ComponentClass(c.ComponentRef) == ClassTransistor {
					out[c.ComponentRef] = append(out[c.ComponentRef], c.PinRef)
				}
			}
		}
		return out
	}).(map[string][]string)
	return byRef[ref]
}

type switchPinsKey struct{}

// pinOn returns ref's pin designator on net n, or "" when the connection carries none. The first
// match wins. A part with both pins on one net is a short rather than a crossing, and the walk
// refuses that case (o.Name == n.Name) before it gets here.
func pinOn(n *ir.Net, ref string) string {
	for _, c := range n.Connections {
		if c.ComponentRef == ref {
			return c.PinRef
		}
	}
	return ""
}

// Between reports whether a component of the given class sits ON the series path from
// one net to another, within the hop bound. It is also false when `to` is not reachable at
// all, so a caller that needs to tell unreachable from unprotected tests reachability first
// via Reach.
func (m *irModel) Between(from, to *ir.Net, class ComponentClass, hops int) bool {
	if from == nil || to == nil {
		return false
	}
	r := m.Reach(from, hops)
	if _, ok := r.Parent[to.Name]; !ok {
		return false
	}
	for _, ref := range r.ThroughOnPath(to) {
		if m.ComponentClass(ref) == class {
			return true
		}
	}
	return false
}
