package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// ruleVerdictOn is a rule's whole verdict on the subject named ref, or nil when the rule gave it none.
func ruleVerdictOn(r *check.Rule, d *ir.Design, ref string) *check.Verdict {
	for _, v := range r.Eval(context.Background(), check.NewModel(d)) {
		for _, s := range v.Subjects {
			if s.Ref == ref {
				return &v
			}
		}
	}
	return nil
}

// A pin the symbol never typed is not a driver the rule saw. When it is the only pin on an input's
// net that is not an input, the rule cannot say the net is driven, so it does not pass it (#769).
func TestFloatingInputUnspecifiedPinIsNotADriver(t *testing.T) {
	in := ir.PinDirection_PIN_DIRECTION_INPUT
	out := ir.PinDirection_PIN_DIRECTION_OUTPUT
	unspec := ir.PinDirection_PIN_DIRECTION_UNSPECIFIED
	d := pinDesign(map[string][]supplyPin{
		"U1": {{"EN", "1", in}, {"MODE", "2", in}},
		"U2": {{"X", "1", unspec}, {"Y", "2", out}, {"Z", "3", unspec}},
	}, map[string][]string{
		"EN":   {"U1.1", "U2.1"},
		"MODE": {"U1.2", "U2.2", "U2.3"},
	})

	v := ruleVerdictOn(floatingInput, d, "EN")
	if v == nil || v.Outcome != check.NotConsidered {
		t.Fatalf("an input whose only other pin is untyped: verdict %+v, want not-considered", v)
	}
	if !strings.Contains(v.Reason, "U2.1") {
		t.Errorf("reason %q does not name the untyped pin U2.1", v.Reason)
	}
	// A typed driver beside an untyped pin still decides the net.
	if got := verdictOn(t, floatingInput, d, "MODE"); got != string(check.Pass) {
		t.Errorf("an input with a typed output beside an untyped pin = %q, want pass", got)
	}
}
