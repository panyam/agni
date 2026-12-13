package intent

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"google.golang.org/protobuf/proto"
)

// selectorModel builds rev 2 of the properties example in small, U4's VDDIO pin on BLAH_3V0, under an
// intent whose io_rail row selects the given pin.
func selectorModel(t *testing.T, pin string) (Declaration, check.Model) {
	t.Helper()
	di := &configpb.DesignIntent{Nets: map[string]*configpb.NetIntent{
		"io_rail": {Select: &configpb.NetSelector{Pin: pin}, Nominal: proto.Float64(1.8), Domain: "io"},
	}}
	decl, err := FromProto("rev 2", di)
	if err != nil {
		t.Fatal(err)
	}
	d := &ir.Design{
		Libraries:  []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "MCU", Pins: []*ir.Pin{{Name: "VDDIO", Designator: "16"}}}}}},
		Components: []*ir.Component{{RefDes: "U4", Sections: []*ir.ComponentSection{{PartRef: "MCU", LibraryRef: "lib"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets:       []*ir.Net{{Name: "BLAH_3V0", Connections: []*ir.Connection{{ComponentRef: "U4", PinRef: "16"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	return decl, check.NewModel(d, check.WithIntent(di))
}

// The row finds the renamed rail through U4's VDDIO pin and passes. voltage-domain-mismatch finds it
// too, so nothing says the rail is absent (agni 2416).
func TestASelectorFindsTheRenamedRail(t *testing.T) {
	decl, m := selectorModel(t, "U4.VDDIO")
	vs := verdictsFor(t, decl, m, RuleSelectorUnmatched)
	if len(vs) != 1 || vs[0].Outcome != check.Pass || !strings.Contains(vs[0].Witness.Statement, "finds BLAH_3V0") {
		t.Fatalf("selector-unmatched = %+v, want one pass finding BLAH_3V0", vs)
	}
	dom := verdictsFor(t, decl, m, RuleVoltageDomain)
	if len(dom) != 1 || dom[0].Subjects[0].Ref != "BLAH_3V0" || dom[0].Outcome == check.NotConsidered {
		t.Errorf("voltage-domain-mismatch = %+v, want one verdict on BLAH_3V0", dom)
	}
	for _, v := range dom {
		if v.Finding != nil && strings.Contains(v.Finding.Message, "not present") {
			t.Errorf("voltage-domain-mismatch says %q", v.Finding.Message)
		}
	}
}

// A selector naming a pin U9 does not have fails with the reason, and voltage-domain-mismatch leaves
// the row to this rule rather than calling a label an absent rail.
func TestAnUnmatchedSelectorIsItsOwnFinding(t *testing.T) {
	decl, m := selectorModel(t, "U9.VDDIO")
	vs := verdictsFor(t, decl, m, RuleSelectorUnmatched)
	if len(vs) != 1 || vs[0].Finding == nil || vs[0].Finding.Message != "intent row io_rail selects U9.VDDIO, and no net is on U9's pin VDDIO" {
		t.Fatalf("selector-unmatched = %+v", vs)
	}
	for _, v := range verdictsFor(t, decl, m, RuleVoltageDomain) {
		if v.Outcome != check.NotConsidered {
			t.Errorf("voltage-domain-mismatch on an unmatched selector row = %q, want not considered", v.Outcome)
		}
	}
}

// A selector row declares a nominal and a domain only today.
func TestASelectorRowRefusesOtherDeclarations(t *testing.T) {
	_, err := FromProto("x", &configpb.DesignIntent{Nets: map[string]*configpb.NetIntent{
		"io_rail": {Select: &configpb.NetSelector{Pin: "U4.VDDIO"}, Peak: proto.Float64(0.5)},
	}})
	if err == nil || !strings.Contains(err.Error(), "declares only nominal and domain today") {
		t.Errorf("error %v, want the selector row refused", err)
	}
}
