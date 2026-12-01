package classify

import (
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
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

// A KiCad GND symbol declares ground by its library name, so a house lexicon that replaces every
// ground pattern still reads the GND symbol's net as ground and not as a rail (agni issue 1991).
func TestStampNetRolesReadsAGroundSymbolByItsLibraryName(t *testing.T) {
	role, err := BuildRoleVocab(&configpb.NamingLexicon{Net: &configpb.NetNameVocab{
		Ground: &configpb.VocabPatterns{Patterns: []string{`^RETURN$`}, Replace: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	symbol := func(ref, part string) *ir.Component {
		return &ir.Component{RefDes: ref, Sections: []*ir.ComponentSection{{PartRef: part}}}
	}
	pwr := func(ref string) *ir.Connection {
		return &ir.Connection{ComponentRef: ref, PinRef: "1", Attributes: map[string]string{"direction": "power_in"}}
	}
	sig := &ir.Connection{ComponentRef: "U1", PinRef: "1"}
	d := &ir.Design{
		Components: []*ir.Component{
			symbol("#PWR01", "power:GND"), symbol("#PWR02", "power:+3V3"),
			symbol("#PWR03", "house:GNDA"), symbol("#PWR04", "power:GND"),
		},
		Nets: []*ir.Net{
			{Name: "0V", Connections: []*ir.Connection{sig, pwr("#PWR01")}},
			{Name: "+3V3", Connections: []*ir.Connection{sig, pwr("#PWR02")}},
			{Name: "AGND", Connections: []*ir.Connection{sig, pwr("#PWR03")}},
			{Name: "GND", Connections: []*ir.Connection{sig, pwr("#PWR04")}},
		},
	}
	if role.IsGround("GND") || role.IsGround("0V") {
		t.Fatal("the house lexicon still reads GND or 0V as ground by name, so this test proves nothing")
	}
	(&Lexicon{Role: role}).StampNetRoles(d)

	want := map[string]string{"0V": "ground", "+3V3": "rail", "AGND": "ground", "GND": "ground"}
	if len(d.GetNets()) != len(want) {
		t.Fatalf("got %d nets, want %d", len(d.GetNets()), len(want))
	}
	for _, n := range d.GetNets() {
		if got := n.GetAttributes()[AttrDeclaredRole]; got != want[n.GetName()] {
			t.Errorf("%s declared_role = %q, want %q", n.GetName(), got, want[n.GetName()])
		}
	}
}

// A pour marks a net only when its name reads as a supply or a ground (agni issue 1996). A poured
// sense line or a regulator's poured switch node keeps no declared role, and a supply name with no
// pour gets none from this pass.
func TestStampNetRolesReadsAPourOnlyOnASupplyName(t *testing.T) {
	sig := &ir.Connection{ComponentRef: "U1", PinRef: "1"}
	d := &ir.Design{Nets: []*ir.Net{
		{Name: "+3V3", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "GND_ISO", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "CELL0_SENSE+", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "12V_SW", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "5V_FB", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "VDD_IO", Connections: []*ir.Connection{sig}},
		{Name: "TYPEC_VBUS", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "ISO_GPIO_SUPPLY", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "FUSED_VBAT-", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "SFP_VEER", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
		{Name: "30V_GATE", Connections: []*ir.Connection{sig}, Attributes: map[string]string{netgraph.AttrPourNet: "true"}},
	}}
	DefaultLexicon().StampNetRoles(d)
	want := map[string]string{"+3V3": "rail", "GND_ISO": "ground", "CELL0_SENSE+": "", "12V_SW": "", "5V_FB": "", "VDD_IO": "",
		"TYPEC_VBUS": "rail", "ISO_GPIO_SUPPLY": "rail", "FUSED_VBAT-": "", "SFP_VEER": "", "30V_GATE": ""}
	for _, n := range d.GetNets() {
		if got := n.GetAttributes()[AttrDeclaredRole]; got != want[n.GetName()] {
			t.Errorf("%s declared_role = %q, want %q", n.GetName(), got, want[n.GetName()])
		}
	}
}

// The rail vocabulary reads a P1V8 form, an analog or digital supply prefix, a VTT termination supply
// and a SUPPLY prefix (agni issue 2012). A supply word as a later token stays a rail only with a
// second sign, so CONN_VBUS alone is none, and a _GATE node is gate drive.
func TestTheRailVocabularyReadsMoreSupplyNames(t *testing.T) {
	v := DefaultLexicon().role()
	for name, want := range map[string]bool{
		"P1V8": true, "P3V3_AUX": true, "AVDD": true, "DVDD_1V2": true, "CVCC": true, "PVDD": true,
		"VTT": true, "SUPPLY_EXT_0": true, "CONN_VBUS": false, "PB1VALID": false, "SUPPLYING": false,
	} {
		if got := v.IsRail(name); got != want {
			t.Errorf("IsRail(%q) = %v, want %v", name, got, want)
		}
	}
	if !v.IsGateDrive("30V_GATE") {
		t.Error("30V_GATE does not read as gate drive")
	}
}
