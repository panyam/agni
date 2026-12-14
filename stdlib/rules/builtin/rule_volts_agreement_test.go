package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// claimNet builds a net with a name volts claim at the name's voltage and a datasheet claim with a
// range.
func claimNet(name string, nameV, lo, typ, hi float64) *ir.Net {
	ds := &ir.Property{Key: classify.PropVolts, Value: "x", Num: &typ, Min: &lo, Max: &hi, Unit: "V",
		Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET, Producer: "datasheet:SYN-LDO", Rule: "U3 pin 5 is the datasheet's power output"}}
	nm := &ir.Property{Key: classify.PropVolts, Value: "n", Num: &nameV, Unit: "V",
		Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME, Producer: "assign:voltage"}}
	return &ir.Net{Name: name, Properties: []*ir.Property{nm, ds}}
}

// Rev 2b's PMIC_IO_1V8: the name says 1.8 V and the LDO gives 2.94 to 3.06 V, so the net fails and
// the finding names both claims. On a 1.8 V LDO the ranges overlap and the net passes (agni 2418).
// A net with a name claim alone is not considered.
func TestVoltsAgreementComparesNameAndDatasheet(t *testing.T) {
	alone := 3.3
	d := &ir.Design{Nets: []*ir.Net{
		claimNet("PMIC_IO_1V8", 1.8, 2.94, 3.0, 3.06),
		claimNet("IO_OK_1V8", 1.8, 1.76, 1.8, 1.84),
		{Name: "VCC_3V3", Properties: []*ir.Property{{Key: classify.PropVolts, Value: "3.3", Num: &alone,
			Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME, Producer: "assign:voltage"}}}},
	}}
	got := map[string]check.Verdict{}
	for _, v := range voltsAgreementVerdicts(context.Background(), check.NewModel(d)) {
		got[v.Subjects[0].Ref] = v
	}
	bad := got["PMIC_IO_1V8"]
	if bad.Outcome != check.Fail || bad.Finding == nil {
		t.Fatalf("PMIC_IO_1V8 = %q, want a failure with a finding", bad.Outcome)
	}
	for _, want := range []string{"the name says 1.8 V (assign:voltage)", "the datasheet says 2.94 to 3.06 V (datasheet:SYN-LDO: U3 pin 5"} {
		if !strings.Contains(bad.Finding.Message, want) {
			t.Errorf("finding %q does not say %q", bad.Finding.Message, want)
		}
	}
	if got["IO_OK_1V8"].Outcome != check.Pass {
		t.Errorf("IO_OK_1V8 = %q, want pass", got["IO_OK_1V8"].Outcome)
	}
	if _, ok := got["VCC_3V3"]; ok {
		t.Error("VCC_3V3 has one kind of claim and got a verdict")
	}
}

// An intent row's nominal is a declared claim, so volts-agreement compares it with the name (agni
// 2416). 5V0 declared at 3.3 V fails, PMIC_CORE_3V3 declared at 3.3 V passes, and VBUS, whose name
// states no voltage, has one kind of claim and is not considered. The last case is the one agni issue
// 417 fixed in voltage-domain-mismatch, where such a rail used to read as agreement.
func TestVoltsAgreementComparesTheDeclaredVoltage(t *testing.T) {
	v := func(f float64) *float64 { return &f }
	di := &configpb.DesignIntent{Nets: map[string]*configpb.NetIntent{
		"5V0": {Nominal: v(3.3)}, "PMIC_CORE_3V3": {Nominal: v(3.3)}, "VBUS": {Nominal: v(3.3)},
	}}
	d := &ir.Design{Nets: []*ir.Net{{Name: "5V0"}, {Name: "PMIC_CORE_3V3"}, {Name: "VBUS"}}}
	classify.DefaultLexicon().StampNetRoles(d)
	classify.DefaultLexicon().StampProperties(d)
	got := map[string]check.Verdict{}
	for _, vd := range voltsAgreementVerdicts(context.Background(), check.NewModel(d, check.WithIntent(di))) {
		got[vd.Subjects[0].Ref] = vd
	}
	if f := got["5V0"].Finding; f == nil || !strings.Contains(f.Message, "the design declares 3.3 V (intent:5V0), and the name says 4.75 to 5.25 V (assign:voltage)") {
		t.Errorf("5V0 = %+v, want a finding naming both claims", got["5V0"])
	}
	if got["PMIC_CORE_3V3"].Outcome != check.Pass {
		t.Errorf("PMIC_CORE_3V3 = %q, want pass", got["PMIC_CORE_3V3"].Outcome)
	}
	if _, ok := got["VBUS"]; ok {
		t.Error("VBUS has one kind of claim and got a verdict")
	}
}

// Rev 2's BLAH_3V0: the name says 3.0 V, the LDO 2.94 to 3.06 V, and the intent row 1.8 V. The
// finding leads with the declaration against the datasheet, which says the IO rail moved, rather than
// the name against the declaration (agni 2416).
func TestVoltsAgreementLeadsWithTheDeclarationAgainstTheCircuit(t *testing.T) {
	n := claimNet("BLAH_3V0", 3.0, 2.94, 3.0, 3.06)
	declared := 1.8
	n.Properties = append(n.Properties, &ir.Property{Key: classify.PropVolts, Value: "1.8", Num: &declared, Unit: "V",
		Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED, Producer: "format:edif"}})
	vs := voltsAgreementVerdicts(context.Background(), check.NewModel(&ir.Design{Nets: []*ir.Net{n}}))
	if len(vs) != 1 || vs[0].Finding == nil {
		t.Fatalf("BLAH_3V0 = %+v, want one failure", vs)
	}
	if want := "the design declares 1.8 V (format:edif), and the datasheet says 2.94 to 3.06 V"; !strings.HasPrefix(vs[0].Finding.Message, want) {
		t.Errorf("finding %q, want it to start %q", vs[0].Finding.Message, want)
	}
}
