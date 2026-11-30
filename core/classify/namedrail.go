package classify

import (
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// A source can name a net as a power net in its own way. A KiCad schematic draws a power symbol, an
// EDIF page drops a power port, and IPC-2581 names a POWER net class. Each rule used to list those
// marks itself. stampMarkedRails turns them into one IR fact, the declared role, so a rule asks one
// question whatever format the design came from (agni issue 1958). IPC-2581 writes the declared role
// in its reader, since its net class says ground or power outright.
//
// A power flag (netgraph.AttrPowerDriven) stays a fact of its own. It says the net is fed, and it
// marks the power entry nets a protection walk has to reach, so it must not stop that walk the way a
// declared rail does (check.IsBusLike).

// stampMarkedRails writes AttrDeclaredRole on each net a source-level power mark names and no reader
// has given a declared role. The marks are a power symbol (a virtual connection, ref "#...", on a
// power-input pin) and a power port a reader stamps (netgraph.AttrPowerPort). A net whose name reads
// as ground gets the ground role and every other one gets the rail role, since a power symbol on GND
// says the net is the return path. A reader that knows its format's role better writes the attribute itself, and
// this pass leaves that net alone.
//
// A global label is not a mark. It joins nets by name across sheets, and a signal net can carry one
// (agni issue 1252). A net running onto a sheet the read did not open is not a mark either.
func stampMarkedRails(index map[string]*ir.PartType, components []*ir.Component, nets []*ir.Net, v *RoleVocab) {
	comps := map[string]*ir.Component{}
	for _, c := range components {
		comps[c.GetRefDes()] = c
	}
	for _, n := range nets {
		if n.GetAttributes()[AttrDeclaredRole] != "" || !sourceMarksPower(index, comps, n) {
			continue
		}
		role := ir.Role_ROLE_RAIL
		if v.IsGround(n.GetName()) {
			role = ir.Role_ROLE_GROUND
		}
		if n.Attributes == nil {
			n.Attributes = map[string]string{}
		}
		n.Attributes[AttrDeclaredRole] = RoleToken(role)
	}
}

// sourceMarksPower reports whether the source draws n as a power net, by a power port or a power
// symbol.
func sourceMarksPower(index map[string]*ir.PartType, comps map[string]*ir.Component, n *ir.Net) bool {
	if n.GetAttributes()[netgraph.AttrPowerPort] == "true" {
		return true
	}
	for _, c := range n.GetConnections() {
		ref := c.GetComponentRef()
		if len(ref) == 0 || ref[0] != '#' {
			continue
		}
		if c.GetAttributes()["direction"] == "power_in" {
			return true
		}
		if comp := comps[ref]; comp != nil {
			if p := pinOf(index, comp, c.GetPinRef()); p != nil && p.GetDirection() == ir.PinDirection_PIN_DIRECTION_POWER_IN {
				return true
			}
		}
	}
	return false
}

// DeclaresRole reports whether n's source declared it role r, through AttrDeclaredRole. A reader
// writes that attribute from its own format, and StampNetRoles writes it from a power symbol or a
// power port. A role the naming lexicon guesses from the name is not a declared one.
func DeclaresRole(n *ir.Net, r ir.Role) bool {
	return n.GetAttributes()[AttrDeclaredRole] == RoleToken(r)
}
