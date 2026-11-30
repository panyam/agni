package classify

import (
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// A power symbol or a power port names its net a rail, whatever the name says, and the role pass
// writes that as the declared role (agni issue 1958). A power flag and a global label do not, and a
// role a reader already declared stays as the reader wrote it.
func TestStampNetRolesDeclaresWhatAPowerSymbolOrPortNames(t *testing.T) {
	pwr := func(ref string) *ir.Connection {
		return &ir.Connection{ComponentRef: ref, PinRef: "1", Attributes: map[string]string{"direction": "power_in"}}
	}
	sig := &ir.Connection{ComponentRef: "U1", PinRef: "1"}
	d := &ir.Design{Nets: []*ir.Net{
		{Name: "MAIN_SUPPLY", Connections: []*ir.Connection{sig, pwr("#PWR01")}},
		{Name: "GND", Connections: []*ir.Connection{sig, pwr("#PWR02")}},
		{Name: "P5V", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPowerPort: "true"}},
		{Name: "ENTRY", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPowerDriven: "true"}},
		{Name: "DATA0", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrGlobal: "true"}},
		{Name: "N$17", Connections: []*ir.Connection{sig, pwr("#PWR03")},
			Attributes: map[string]string{AttrDeclaredRole: RoleToken(ir.Role_ROLE_GROUND)}},
	}}
	DefaultLexicon().StampNetRoles(d)

	want := map[string]string{
		"MAIN_SUPPLY": "rail",
		"GND":         "ground",
		"P5V":         "rail",
		"ENTRY":       "",
		"DATA0":       "",
		"N$17":        "ground",
	}
	for _, n := range d.GetNets() {
		if got := n.GetAttributes()[AttrDeclaredRole]; got != want[n.GetName()] {
			t.Errorf("%s declared_role = %q, want %q", n.GetName(), got, want[n.GetName()])
		}
	}
	main := d.GetNets()[0]
	declared := false
	for _, r := range main.GetRoles() {
		if r.GetRoleKind() == ir.Role_ROLE_RAIL && r.GetSource() == ir.RoleSource_ROLE_SOURCE_DECLARED {
			declared = true
		}
	}
	if !declared {
		t.Errorf("MAIN_SUPPLY roles = %v, want a rail role from the declared source", main.GetRoles())
	}
	if !DeclaresRole(main, ir.Role_ROLE_RAIL) || DeclaresRole(main, ir.Role_ROLE_GROUND) {
		t.Error("DeclaresRole on MAIN_SUPPLY disagrees with its declared_role attribute")
	}
}
