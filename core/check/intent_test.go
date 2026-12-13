package check

import (
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// renamedRailDesign is rev 2 of the properties example in small: U4's VDDIO pin sits on a rail
// renamed BLAH_3V0, and VBAT is still VBAT.
func renamedRailDesign() *ir.Design {
	return &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "MCU", Pins: []*ir.Pin{
			{Name: "VDD", Designator: "1"}, {Name: "VDDIO", Designator: "16"},
		}}}}},
		Components: []*ir.Component{{RefDes: "U4", Sections: []*ir.ComponentSection{{PartRef: "MCU", LibraryRef: "lib"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets: []*ir.Net{
			{Name: "VBAT", Connections: []*ir.Connection{{ComponentRef: "U4", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}},
			{Name: "BLAH_3V0", Connections: []*ir.Connection{{ComponentRef: "U4", PinRef: "16"}}, Prov: &ir.Provenance{SourceFile: "t"}},
		},
	}
}

func nominal(v float64) *float64 { return &v }

// declaredOn lists a net's declared claims as "key=value producer".
func declaredOn(m Model, net string) []string {
	var out []string
	for _, p := range m.NetClaims(netNamed(m, net)) {
		if p.GetSource().GetKind() == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED {
			out = append(out, p.GetKey()+"="+p.GetValue()+" "+p.GetSource().GetProducer())
		}
	}
	return out
}

// A row keyed by a selector finds the renamed rail through U4's VDDIO pin, and a row keyed by name
// finds VBAT. Each row's nominal and domain become declared claims on its net (agni 2416). A second
// model over the same design stamps them once.
func TestIntentRowsBecomeDeclaredClaims(t *testing.T) {
	di := &configpb.DesignIntent{Nets: map[string]*configpb.NetIntent{
		"io_rail": {Select: &configpb.NetSelector{Pin: "U4.VDDIO"}, Nominal: nominal(1.8), Domain: "io"},
		"VBAT":    {Nominal: nominal(3.7)},
	}}
	d := renamedRailDesign()
	NewModel(d, WithIntent(di))
	m := NewModel(d, WithIntent(di))
	if got := strings.Join(declaredOn(m, "BLAH_3V0"), "; "); got != "volts=1.8 intent:io_rail; domain=io intent:io_rail" {
		t.Errorf("BLAH_3V0 declared claims = %q", got)
	}
	if got := strings.Join(declaredOn(m, "VBAT"), "; "); got != "volts=3.7 intent:VBAT" {
		t.Errorf("VBAT declared claims = %q", got)
	}
	if n, why := m.IntentNet("io_rail"); n.GetName() != "BLAH_3V0" || why != "the net on U4's pin VDDIO" {
		t.Errorf("IntentNet(io_rail) = %v, %q", n.GetName(), why)
	}
}

// A selector that finds no pin selects nothing and says why, and stamps no claim.
func TestAnUnmatchedSelectorSaysWhy(t *testing.T) {
	di := &configpb.DesignIntent{Nets: map[string]*configpb.NetIntent{
		"io_rail": {Select: &configpb.NetSelector{Pin: "U9.VDDIO"}, Nominal: nominal(1.8)},
	}}
	m := NewModel(renamedRailDesign(), WithIntent(di))
	if n, why := m.IntentNet("io_rail"); n != nil || why != "no net is on U9's pin VDDIO" {
		t.Errorf("IntentNet(io_rail) = %v, %q", n.GetName(), why)
	}
	if got := declaredOn(m, "BLAH_3V0"); len(got) != 0 {
		t.Errorf("an unmatched selector stamped %q", got)
	}
}
