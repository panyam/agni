package check

import (
	"context"
	"testing"
)

// A SpecFunc that returns NoData must never yield a Pass or a Fail (agni issue 716). The carrier's
// Outcome is honoured when it is NoLimit or NotConsidered, and any other value, Pass included, reads
// as NotConsidered.
func TestSpecNoDataNeverPasses(t *testing.T) {
	for _, tc := range []struct {
		carried Outcome
		want    Outcome
	}{
		{NotConsidered, NotConsidered},
		{NoLimit, NoLimit},
		{Pass, NotConsidered},
		{Fail, NotConsidered},
		{"", NotConsidered},
	} {
		RegisterSpecFunc("test_no_data", &SpecFunc{Fn: func(Model, map[string]any, []any) any {
			return NoData{Outcome: tc.carried, Reason: "nothing to compare"}
		}})
		s := &Spec{
			Over:    "nets",
			Let:     map[string]Term{"d": Call{Fn: "test_no_data"}},
			Where:   Cmp{L: Var{Name: "d"}, Op: "!=", R: Lit{V: ""}},
			Message: "{d}",
		}
		vs := s.Verdicts(context.Background(), NewModel(scopeDesign()))
		if len(vs) == 0 {
			t.Fatal("the fixture produced no subjects, so this asserted nothing")
		}
		for _, v := range vs {
			if v.Outcome != tc.want || v.Reason != "nothing to compare" || v.Finding != nil || v.Witness != nil {
				t.Errorf("carried %q: want %s with the reason and no finding or witness, got %+v", tc.carried, tc.want, v)
			}
		}
	}
	delete(specFuncs, "test_no_data")
}

// A Let that only the Message reads cannot veto the outcome, because Where never consulted it.
func TestSpecNoDataOnlyCountsWhatWhereRead(t *testing.T) {
	RegisterSpecFunc("test_no_data_msg", &SpecFunc{Fn: func(Model, map[string]any, []any) any {
		return NoData{Outcome: NoLimit, Reason: "unused"}
	}})
	defer delete(specFuncs, "test_no_data_msg")
	s := &Spec{
		Over:    "nets",
		Let:     map[string]Term{"d": Call{Fn: "test_no_data_msg"}},
		Where:   Cmp{L: Lit{V: 1}, Op: "==", R: Lit{V: 2}},
		Message: "{d}",
	}
	for _, v := range s.Verdicts(context.Background(), NewModel(scopeDesign())) {
		if v.Outcome != Pass {
			t.Errorf("Where never read d, so the outcome is Where's: want pass, got %+v", v)
		}
	}
}
