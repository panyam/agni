package classify

import (
	"strings"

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
// power-input pin), a power port a reader stamps (netgraph.AttrPowerPort), and a board net that owns
// plane copper (netgraph.AttrPlaneNet, agni issue 1991). A net whose name reads
// as ground gets the ground role and every other one gets the rail role, since a power symbol on GND
// says the net is the return path. A reader that knows its format's role better writes the attribute itself, and
// this pass leaves that net alone.
//
// A pour on a signal layer (netgraph.AttrPourNet) is a mark only on a net whose name reads as a rail
// or ground, and not as a regulator's own feedback, switch, control or gate-drive node. A sense line
// or a guard ring can own a pour, as foxbms pours its cell-feedback nets on an inner layer, and a
// buck's switch node is poured on most boards (agni issue 1996).
//
// A global label is not a mark. It joins nets by name across sheets, and a signal net can carry one
// (agni issue 1252). A net running onto a sheet the read did not open is not a mark either.
func stampMarkedRails(index map[string]*ir.PartType, components []*ir.Component, nets []*ir.Net, v *RoleVocab) {
	comps := map[string]*ir.Component{}
	for _, c := range components {
		comps[c.GetRefDes()] = c
	}
	for _, n := range nets {
		if n.GetAttributes()[AttrDeclaredRole] != "" {
			continue
		}
		marked, groundSymbol := sourceMarksPower(index, comps, n)
		if !marked && pourOnSupplyName(n, v) {
			marked = true
		}
		if !marked {
			continue
		}
		role := ir.Role_ROLE_RAIL
		if groundSymbol || v.IsGround(n.GetName()) {
			role = ir.Role_ROLE_GROUND
		}
		if n.Attributes == nil {
			n.Attributes = map[string]string{}
		}
		n.Attributes[AttrDeclaredRole] = RoleToken(role)
	}
}

// pourOnSupplyName reports whether n owns a pour and its name reads as a supply or a ground. A supply
// word as a later token (TYPEC_VBUS, ISO_GPIO_SUPPLY) counts here, since the pour is the second sign
// that inferRails takes from a fed supply pin (agni issue 2012).
func pourOnSupplyName(n *ir.Net, v *RoleVocab) bool {
	if n.GetAttributes()[netgraph.AttrPourNet] != "true" {
		return false
	}
	name := n.GetName()
	if !v.IsRail(name) && !v.IsGround(name) && !laterSupplyName(v, name) {
		return false
	}
	return !v.IsFeedback(name) && !v.IsSwitching(name) && !v.IsControl(name) && !v.IsGateDrive(name)
}

// laterSupplyName reports whether name carries a supply word as a later token, or a SUPPLY token. A
// name ending in "-" is a negative terminal, such as foxbms's FUSED_VBAT-, and a VEE token is a
// ground on an SFP module's VEER, so neither counts.
func laterSupplyName(v *RoleVocab, name string) bool {
	if strings.HasSuffix(name, "-") {
		return false
	}
	if w := laterSupplyToken(v, name); w != "" && !strings.HasPrefix(strings.ToUpper(w), "VEE") {
		return true
	}
	for _, t := range nameTokens.FindAllString(roleLeaf(name), -1) {
		if strings.EqualFold(t, "SUPPLY") {
			return true
		}
	}
	return false
}

// sourceMarksPower reports whether the source draws n as a power net, by a power port or a power
// symbol, or by copper on a board's plane layer. ground reports whether one of those symbols is a ground symbol by its library name.
func sourceMarksPower(index map[string]*ir.PartType, comps map[string]*ir.Component, n *ir.Net) (marked, ground bool) {
	marked = n.GetAttributes()[netgraph.AttrPowerPort] == "true" || n.GetAttributes()[netgraph.AttrPlaneNet] == "true"
	for _, c := range n.GetConnections() {
		ref := c.GetComponentRef()
		if len(ref) == 0 || ref[0] != '#' {
			continue
		}
		comp := comps[ref]
		symbol := c.GetAttributes()["direction"] == "power_in"
		if !symbol && comp != nil {
			p := pinOf(index, comp, c.GetPinRef())
			symbol = p != nil && p.GetDirection() == ir.PinDirection_PIN_DIRECTION_POWER_IN
		}
		if !symbol {
			continue
		}
		marked = true
		if isGroundSymbol(comp) {
			ground = true
		}
	}
	return marked, ground
}

// groundSymbols are the ground symbols of KiCad's shipped power library. A KiCad power symbol has no
// ground type, so its library name is the only thing in the file that says the net is a return path.
// Reading the name first keeps GND a ground under a lexicon that drops every ground pattern
// (agni issue 1991).
var groundSymbols = map[string]bool{
	"GND": true, "GNDA": true, "GNDD": true, "GNDPWR": true, "GNDREF": true, "GNDS": true,
	"Earth": true, "Earth_Clean": true, "Earth_Protective": true,
}

// isGroundSymbol reports whether c is drawn from a ground symbol. The library prefix ("power:") is
// dropped, so a project that copied the symbol into a library of its own still matches.
func isGroundSymbol(c *ir.Component) bool {
	for _, s := range c.GetSections() {
		name := s.GetPartRef()
		if i := strings.LastIndexByte(name, ':'); i >= 0 {
			name = name[i+1:]
		}
		if groundSymbols[name] {
			return true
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
