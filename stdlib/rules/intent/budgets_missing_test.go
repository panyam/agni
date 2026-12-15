package intent

import (
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A rail whose regulator states an output voltage and no output current names that regulator as the
// value the budget rules lacked (agni issue 2507). A rail where no part's datasheet says it supplies
// anything names nobody, rather than a guess.
func TestRailBudgetNamesTheRegulatorWithNoCurrentRating(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	reg := regCurrentSpec("ACME-REG", "VOUT", 3.3)
	reg.Parameters[0].Name, reg.Parameters[0].Unit = "Output voltage", "V"
	reg.Parameters[0].Value = &parampb.RangeValue{Min: f(3.2), Typ: f(3.3), Max: f(3.4)}
	m := check.NewModel(budgetDesign("3V3", ""), check.WithParamProvider(param.ParamSet{"ACME-REG": reg}))
	for _, rule := range []*check.Rule{railBudgetCapacityRule(budgetDecl("3V3", 0.8, 0)), railBudgetMarginRule(budgetDecl("3V3", 0.8, 1.2))} {
		vs := check.RunVerdictsBackground(m, []*check.Rule{rule})
		if len(vs) != 1 || vs[0].Outcome != check.NotConsidered {
			t.Fatalf("%s: verdicts %+v; want the rail NotConsidered", rule.Name, vs)
		}
		got := vs[0].Missing
		if got == nil || got.MPN != "ACME-REG" || got.SpecAbsent || got.Symbol != "IOUT/IO/IOUTMAX/IOMAX/ICONT/ICONTMAX/ILOAD/IOUTDC" {
			t.Errorf("%s: Missing = %+v; want ACME-REG's output current", rule.Name, got)
		}
	}
	// Nothing on the rail states it supplies one, so nobody is named.
	bare := check.NewModel(budgetDesign("3V3", ""))
	vs := check.RunVerdictsBackground(bare, []*check.Rule{railBudgetCapacityRule(budgetDecl("3V3", 0.8, 0))})
	if len(vs) != 1 || vs[0].Missing != nil {
		t.Errorf("an unseeded rail's verdicts = %+v; want no part named", vs)
	}
}
