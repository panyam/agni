package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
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
