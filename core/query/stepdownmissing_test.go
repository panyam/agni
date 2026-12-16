package query

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A component rule that declares ParamSymbol names the datasheet value a stepped-down part lacks, as
// a built-in rule's NoData does, so a review lists the part to seed (agni issue 2640). A part whose
// datasheet states the symbol steps down for its circuit, and names none.
func TestAStepDownNamesTheDatasheetValueThePartLacks(t *testing.T) {
	iout := 1.0
	specs := param.ParamSet{
		"BUCKPART": {Mpn: "BUCKPART", Manufacturer: "Acme", Parameters: []*parampb.Parameter{{
			Symbol: "IOUT", LimitKind: parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING, Unit: "A",
			Value: &parampb.RangeValue{Max: &iout}, Prov: &parampb.ParamProvenance{Page: 5, Method: "hand", Confidence: 1},
		}}},
		"OTHERPART": {Mpn: "OTHERPART", Manufacturer: "Acme"},
	}
	d := &ir.Design{Components: []*ir.Component{
		{RefDes: "U1", Mpn: "BUCKPART", Prov: &ir.Provenance{SourceFile: "t"}},
		{RefDes: "U2", Mpn: "OTHERPART", Prov: &ir.Provenance{SourceFile: "t"}},
	}}
	r := MustRuleFromQuery(FindingQuery{
		Rule:        check.Rule{Name: "iout-check", Severity: "warning"},
		Query:       MustParse(`component.mpn(?r, ?m), param.max(?m, "IOUT", ?v), ?v < 6 => ?r`),
		Kind:        check.KindComponent,
		SubjectVar:  "r",
		Message:     "{r}: IOUT below requirement",
		ParamSymbol: "IOUT",
		Domain:      &Domain{Query: MustParse(`component.mpn(?r, ?m) => ?r`), Witness: "{r} meets its IOUT"},
		StepDowns:   []StepDown{{Query: MustParse(`component.mpn(?r, ?m) => ?r`), Reason: "{r} is stepped down"}},
	})
	got := map[string]check.Verdict{}
	for _, v := range r.Eval(context.Background(), check.NewModel(d, check.WithParamProvider(specs))) {
		got[v.Subjects[0].Ref] = v
	}
	if v := got["U2"]; v.Outcome != check.NotConsidered || v.Missing == nil || v.Missing.Symbol != "IOUT" || v.Missing.MPN != "OTHERPART" {
		t.Errorf("U2 = %v, Missing %+v; want not-considered naming OTHERPART's IOUT", v.Outcome, v.Missing)
	}
	if v := got["U1"]; v.Outcome != check.NotConsidered || v.Missing != nil {
		t.Errorf("U1 = %v, Missing %+v; want not-considered naming nothing, since its datasheet states IOUT", v.Outcome, v.Missing)
	}
}
