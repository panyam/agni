package builtin

import (
	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// The selections a net rule declares, so the unresolved-symbol gate can restate a net a lost pin may
// have brought in (agni issue 1981). Each says what the rule's own Eval selects on.
var (
	// lostMultiPinNet is a net with two pins or more, the scope of the pin-matrix rows.
	lostMultiPinNet = &check.LostSelection{MinPins: 2, Net: notExternal}
	// lostInputNet is a net with a logic input and two pins or more, floating-input's subject.
	// A lost IC's pin could be an input or an output, so only a kept input qualifies a net. A lost
	// pin then counts only toward the two pins.
	lostInputNet = &check.LostSelection{Roles: []ir.PinDirection{ir.PinDirection_PIN_DIRECTION_INPUT}, MinPins: 2, KeptRoles: true}
	// lostPowerInNet is a net with a power input, the subject of the supply rules. railNet reads the
	// net's pin names, so a lost supply pin may change its answer on a net that looks bypassed.
	lostPowerInNet = &check.LostSelection{Roles: []ir.PinDirection{ir.PinDirection_PIN_DIRECTION_POWER_IN}, Net: railNet, MayHold: bypassedNet}
	// lostPulledI2CNet is an I2C net whose pull-up resistors may be the lost parts.
	lostPulledI2CNet = &check.LostSelection{Classes: []check.ComponentClass{check.ClassResistor}, Net: func(m check.Model, n *ir.Net) bool {
		return m.IsI2CName(n.GetName())
	}}
	// lostConnectorNet is a net a lost connector may have exposed, the subject of the ESD rules.
	lostConnectorNet = &check.LostSelection{Classes: []check.ComponentClass{check.ClassConnector}, Net: func(m check.Model, n *ir.Net) bool {
		return !m.IsGroundNet(n)
	}}
	// lostPowerEntryNet is a connector net that may reach a lost power input, the subject of the
	// power-entry rules.
	lostPowerEntryNet = &check.LostSelection{
		Roles:   []ir.PinDirection{ir.PinDirection_PIN_DIRECTION_POWER_IN},
		Classes: []check.ComponentClass{check.ClassConnector},
		Reach:   true,
		MayHold: bypassedNet,
		Net: func(m check.Model, n *ir.Net) bool {
			return railNet(m, n) && check.Exists(n.Connections, func(c *ir.Connection) bool {
				return m.ExposedConnector(c.ComponentRef)
			})
		},
	}
)

// notExternal accepts a net the read covers whole. A net that continues onto an unread sheet is no
// pin-matrix row's subject.
func notExternal(_ check.Model, n *ir.Net) bool {
	return n.GetAttributes()[netgraph.AttrExternal] != "true"
}

// railNet accepts a net the read takes for a supply rail, by its drivers or its name. A lost IC
// carries its power input on a rail, so a signal net it touched is no supply rule's subject.
func railNet(m check.Model, n *ir.Net) bool {
	if m.IsGroundNet(n) {
		return false
	}
	if m.IsRailNet(n) || m.IsPowerRailName(n.GetName()) {
		return true
	}
	return check.Exists(n.Connections, func(c *ir.Connection) bool {
		name := m.PinName(c.ComponentRef, c.PinRef)
		return m.IsSupplyPinName(name) || m.IsCableSupplyPinName(name)
	})
}

// bypassedNet accepts a net with a fitted capacitor whose other pin is on ground. A lost part's supply
// pin may be what made such a net a rail, so a supply rule cannot rule it out (agni issue 1984). The
// test runs only on a lossy read, over the nets a lost pin joined.
func bypassedNet(m check.Model, n *ir.Net) bool {
	for _, c := range n.GetConnections() {
		ref := c.GetComponentRef()
		if !m.HasClass(ref, check.ClassCapacitor) || !m.IsFitted(ref) {
			continue
		}
		for _, g := range m.Nets() {
			if g == n || !m.IsGroundNet(g) {
				continue
			}
			if check.Exists(g.GetConnections(), func(gc *ir.Connection) bool {
				return gc.GetComponentRef() == ref && gc.GetPinRef() != c.GetPinRef()
			}) {
				return true
			}
		}
	}
	return false
}
