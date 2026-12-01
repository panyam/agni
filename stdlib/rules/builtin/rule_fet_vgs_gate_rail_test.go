package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// fetGateSpec is fetSpec with a gate-source rating row of +/-vgss and a VGS(th) characteristic row,
// which the rule must not read as a rating.
func fetGateSpec(vgss float64) *parampb.PartSpec {
	f := func(v float64) *float64 { return &v }
	spec := fetSpec("ACME-FET", 60)
	row := func(sym string, kind parampb.LimitKind, v *parampb.RangeValue) *parampb.Parameter {
		return &parampb.Parameter{
			Name: sym, Symbol: sym, LimitKind: kind, Value: v, Unit: "V",
			Conditions:        []*parampb.Condition{{Symbol: "TA", Eq: f(25), Unit: "C", Raw: "TA = 25C"}},
			ConditionCoverage: parampb.ConditionCoverage_CONDITION_COVERAGE_COMPLETE,
			Prov:              &parampb.ParamProvenance{DocRef: "ds", Page: 1, TableOrFigure: "Absolute Maximum Ratings", Method: "hand", Confidence: 1},
		}
	}
	spec.Parameters = append(spec.Parameters,
		row("VGSS", parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX, &parampb.RangeValue{Min: f(-vgss), Max: f(vgss)}),
		row("VGS(th)", parampb.LimitKind_LIMIT_KIND_CHARACTERISTIC, &parampb.RangeValue{Max: f(1.5)}))
	return spec
}

func vgsVerdicts(t *testing.T, names, nets [3]string, specs param.ParamSet) []check.Verdict {
	t.Helper()
	m := check.NewModel(fetPinnedDesign(names, nets), check.WithParamProvider(specs))
	return fetVgsVerdicts(context.Background(), m)
}

// A gate on a rail measures VGS against the source: 24V over a grounded source fails a +/-20V part,
// 5V passes, and a gate rail 8V below a P-FET's source rail passes. The drain rail is no subject.
func TestFetVgsMeasuresTheGateRailAgainstTheSource(t *testing.T) {
	specs := param.ParamSet{"ACME-FET": fetGateSpec(20)}
	for _, tc := range []struct {
		gate, source string
		want         check.Outcome
		vgs          string
	}{
		{"+24V", "GND", check.Fail, "24V"},
		{"+5V", "GND", check.Pass, "5V"},
		{"+12V", "+20V", check.Pass, "8V"},
	} {
		vs := vgsVerdicts(t, [3]string{"G", "S", "D"}, [3]string{tc.gate, tc.source, "+48V"}, specs)
		if len(vs) != 1 {
			t.Fatalf("gate %s: want 1 verdict (the gate rail), got %d: %+v", tc.gate, len(vs), vs)
		}
		v := vs[0]
		if got := check.EntityRef(v.Subjects[1]); got != tc.gate {
			t.Errorf("gate %s: subject rail = %q", tc.gate, got)
		}
		if v.Outcome != tc.want {
			t.Errorf("gate %s over source %s = %v, want %v", tc.gate, tc.source, v.Outcome, tc.want)
		}
		found := false
		for _, term := range v.Witness.Terms {
			found = found || (term.Label == "VGS" && term.Value == tc.vgs)
		}
		if !found {
			t.Errorf("gate %s: witness %+v carries no VGS %s", tc.gate, v.Witness.Terms, tc.vgs)
		}
		if tc.want == check.Fail && (v.Finding == nil || !strings.Contains(v.Finding.Message, "VGSS 20V")) {
			t.Errorf("gate %s: finding %+v must name VGSS 20V", tc.gate, v.Finding)
		}
	}
}

// A FET with numbered pins names no gate, so it is no subject, and a FET with no seeded datasheet
// is not-considered rather than passed.
func TestFetVgsSilences(t *testing.T) {
	if vs := vgsVerdicts(t, [3]string{"1", "2", "3"}, [3]string{"+24V", "GND", "+48V"}, param.ParamSet{"ACME-FET": fetGateSpec(20)}); len(vs) != 0 {
		t.Errorf("numbered pins: want no verdicts, got %+v", vs)
	}
	vs := vgsVerdicts(t, [3]string{"G", "S", "D"}, [3]string{"+24V", "GND", "+48V"}, param.ParamSet{"OTHER": fetGateSpec(20)})
	if len(vs) != 1 || vs[0].Outcome != check.NotConsidered {
		t.Errorf("no seeded datasheet: want one not-considered verdict, got %+v", vs)
	}
}
