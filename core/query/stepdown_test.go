package query

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
)

// stubRule is pin-on-stub-net over pinDesign, with the given step-downs. U1.1 sits alone on STUB and
// fails, and U1.2 and R1.1 share SHARED and pass.
func stubRule(t *testing.T, steps ...StepDown) (*check.Rule, error) {
	t.Helper()
	return RuleFromQuery(FindingQuery{
		Rule:       check.Rule{Name: "pin-on-stub-net", Severity: "warning"},
		Query:      MustParse(`pin.net(?ref, ?pin, ?net), net.pin_count(?net, ?c), ?c < 2 => ?ref, ?pin, ?net`),
		Kind:       check.KindPin,
		SubjectVar: "ref",
		PinVar:     "pin",
		Message:    "pin {pin} sits alone on net {net}",
		Domain: &Domain{
			Query:   MustParse(`pin.net(?ref, ?pin, ?net) => ?ref, ?pin, ?net`),
			Witness: "pin {pin} shares net {net} with another pin",
		},
		StepDowns: steps,
	})
}

func outcomes(t *testing.T, r *check.Rule) map[string]check.Verdict {
	t.Helper()
	out := map[string]check.Verdict{}
	for _, v := range r.Eval(context.Background(), check.NewModel(pinDesign())) {
		key := v.Subjects[0].Ref + "." + v.Subjects[0].Pin
		if _, dup := out[key]; dup {
			t.Errorf("%s has two verdicts", key)
		}
		out[key] = v
	}
	return out
}

// A step-down turns a failing subject into a not-considered one with the shape's reason, and the
// finding goes with it (agni issue 1956). The subjects it does not name keep their verdicts.
func TestAStepDownAnswersNotConsideredOverAFail(t *testing.T) {
	r, err := stubRule(t, StepDown{
		Query:  MustParse(`pin.net(?ref, ?pin, "STUB") => ?ref, ?pin`),
		Reason: "{ref} pin {pin} is left on a stub by design",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := outcomes(t, r)
	if v := got["U1.1"]; v.Outcome != check.NotConsidered || v.Reason != "U1 pin 1 is left on a stub by design" {
		t.Errorf("U1.1 = %s %q, want not-considered with the step-down's reason", v.Outcome, v.Reason)
	}
	for _, k := range []string{"U1.2", "R1.1"} {
		if got[k].Outcome != check.Pass {
			t.Errorf("%s = %s, want pass", k, got[k].Outcome)
		}
	}
	if fs := r.Findings(context.Background(), check.NewModel(pinDesign())); len(fs) != 0 {
		t.Errorf("a stepped-down subject still reported a finding: %+v", fs)
	}
}

// The first step-down that names a subject gives its reason, so the author's order decides which
// shape a subject answers to (agni issue 1956, step 4a).
func TestTheFirstStepDownThatNamesASubjectWins(t *testing.T) {
	r, err := stubRule(t,
		StepDown{Query: MustParse(`pin.net(?ref, ?pin, ?net), ?ref = "R1" => ?ref, ?pin`), Reason: "first {ref}"},
		StepDown{Query: MustParse(`pin.net(?ref, ?pin, ?net) => ?ref, ?pin`), Reason: "second {ref}"},
	)
	if err != nil {
		t.Fatal(err)
	}
	got := outcomes(t, r)
	want := map[string]string{"R1.1": "first R1", "U1.1": "second U1", "U1.2": "second U1"}
	if len(got) != len(want) {
		t.Fatalf("got %d verdicts, want %d", len(got), len(want))
	}
	for k, reason := range want {
		if v := got[k]; v.Outcome != check.NotConsidered || v.Reason != reason {
			t.Errorf("%s = %s %q, want not-considered %q", k, v.Outcome, v.Reason, reason)
		}
	}
}

// A step-down is refused when it cannot work: with no domain to step down from, with no reason,
// and when its rows cannot name the subject.
func TestAStepDownThatCannotWorkIsRefused(t *testing.T) {
	_, err := RuleFromQuery(FindingQuery{
		Rule: check.Rule{Name: "r"}, Query: MustParse(`pin.net(?ref, ?pin, ?net) => ?ref, ?pin`),
		Kind: check.KindPin, SubjectVar: "ref", PinVar: "pin", Message: "m",
		StepDowns: []StepDown{{Query: MustParse(`pin.net(?ref, ?pin, ?net) => ?ref, ?pin`), Reason: "r"}},
	})
	if err == nil || !strings.Contains(err.Error(), "needs a domain") {
		t.Errorf("no domain: err = %v", err)
	}
	if _, err := stubRule(t, StepDown{Query: MustParse(`pin.net(?ref, ?pin, ?net) => ?ref, ?pin`)}); err == nil || !strings.Contains(err.Error(), "has no reason") {
		t.Errorf("no reason: err = %v", err)
	}
	if _, err := stubRule(t, StepDown{Query: MustParse(`pin.net(?ref, ?pin, ?net) => ?ref`), Reason: "r"}); err == nil || !strings.Contains(err.Error(), "step-down 1 does not project ?pin") {
		t.Errorf("no pin: err = %v", err)
	}
}
