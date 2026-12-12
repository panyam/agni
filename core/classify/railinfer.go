package classify

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// nameTokens splits a hierarchy leaf into its alphanumeric tokens, so LPC_VCC reads as LPC and VCC.
var nameTokens = regexp.MustCompile(`[A-Za-z0-9]+`)

// inferRails adds the rail role to a net when the rail vocabulary did not match it, its name has a
// supply word as a LATER token (LPC_VCC, FAN_VDD), and it feeds a fitted part's power_in pin.
// Both halves are required. The name alone would make EN_VCC a rail, and a supply pin alone would make
// a regulator's sense or bias net one. A net with a single physical pin connects nothing, so an
// unwired supply pin's stub (KiCad's unconnected-(U30-VPP_FAST)) is not a rail either. A connector's
// own power_in pin is not counted, because on a receptacle it marks where a cable delivers or takes
// power rather than a part drawing it (agni issues 1243, 1254). The role records the pin that
// justified it.
//
// It runs after rolesFor and after StampPowerInPins, since StampPowerInPins fills the pin types it
// reads.
func inferRails(d *ir.Design, v *RoleVocab) {
	if !v.InfersRails() {
		return
	}
	index := PartIndex(d)
	comps := map[string]*ir.Component{}
	for _, c := range d.GetComponents() {
		comps[c.GetRefDes()] = c
	}
	for _, n := range d.GetNets() {
		if hasRole(n, ir.Role_ROLE_RAIL) || hasRole(n, ir.Role_ROLE_GROUND) || physicalPins(n) < 2 {
			continue
		}
		// An assignment that beats the name's rail claim beats an inferred one too, so a regulator's
		// BUCK_VCC_FB is no rail however it is wired (agni 2414).
		if v.OverridesAssignment(n.GetName(), "rail") {
			continue
		}
		word := laterSupplyToken(v, n.GetName())
		if word == "" {
			continue
		}
		pin := firstSupplyLoad(v, index, comps, n)
		if pin == "" {
			continue
		}
		addNetRoleWhy(n, ir.Role_ROLE_RAIL, ir.RoleSource_ROLE_SOURCE_CONVENTION,
			fmt.Sprintf("the name's token %s is a supply word and the net feeds %s, a supply input", word, pin), ProducerSupplyPinInference)
	}
}

// laterSupplyToken returns the first token of the leaf, after its first, that is a supply-pin name,
// or "". It skips the first token because the rail vocabulary already reads a VCC prefix.
func laterSupplyToken(v *RoleVocab, name string) string {
	toks := nameTokens.FindAllString(roleLeaf(name), -1)
	for _, t := range toks[min(1, len(toks)):] {
		if v.IsSupplyPin(t) {
			return t
		}
	}
	return ""
}

// firstSupplyLoad names a power_in pin on n that belongs to a fitted part other than a connector, as
// "U18 pin 1 (VDD)". It picks the label that sorts first as a string, so U10 comes before U9. ""
// when there is none.
func firstSupplyLoad(v *RoleVocab, index map[string]*ir.PartType, comps map[string]*ir.Component, n *ir.Net) string {
	var loads []string
	for _, conn := range n.GetConnections() {
		c := comps[conn.GetComponentRef()]
		if c == nil || v.IsUnfitted(c) || isConnector(c) {
			continue
		}
		p := pinOf(index, c, conn.GetPinRef())
		if p == nil || p.GetDirection() != ir.PinDirection_PIN_DIRECTION_POWER_IN {
			continue
		}
		loads = append(loads, fmt.Sprintf("%s pin %s (%s)", c.GetRefDes(), conn.GetPinRef(), p.GetName()))
	}
	if len(loads) == 0 {
		return ""
	}
	sort.Strings(loads)
	return loads[0]
}

func pinOf(index map[string]*ir.PartType, c *ir.Component, designator string) *ir.Pin {
	for _, s := range c.GetSections() {
		pt := index[s.GetLibraryRef()+"/"+s.GetPartRef()]
		if pt == nil {
			pt = index["/"+s.GetPartRef()]
		}
		for _, p := range pt.GetPins() {
			if p.GetDesignator() == designator {
				return p
			}
		}
	}
	return nil
}

func hasRole(n *ir.Net, role ir.Role) bool {
	for _, r := range n.GetRoles() {
		if r.GetRoleKind() == role {
			return true
		}
	}
	return false
}

func isConnector(c *ir.Component) bool {
	for _, t := range c.GetDeviceClasses() {
		if t.GetClass() == string(ClassConnector) {
			return true
		}
	}
	return false
}

// physicalPins counts n's connections to real parts, leaving out a power symbol's virtual pin.
func physicalPins(n *ir.Net) int {
	k := 0
	for _, c := range n.GetConnections() {
		if !strings.HasPrefix(c.GetComponentRef(), "#") {
			k++
		}
	}
	return k
}
