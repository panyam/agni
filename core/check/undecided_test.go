package check

import (
	"context"
	"strings"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// undecidedNets runs r over lostNetsDesign and returns the nets the gate's finding names as
// undecided, and the finding's message.
func undecidedNets(t *testing.T, r *Rule) (map[string]bool, string) {
	t.Helper()
	fs, _, err := RunAll(context.Background(), NewModel(lostNetsDesign()), []*Rule{r})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	msg := ""
	for _, f := range fs {
		if f.Subject.Kind != KindSymbol {
			continue
		}
		msg = f.Message
		for _, c := range f.Context {
			if c.Role == UndecidedRole && c.Entity.Kind == KindNet {
				got[c.Entity.Ref] = true
			}
		}
	}
	return got, msg
}

// TestTheGateNamesTheNetsItCannotDecide is agni issue 1984. BUS kept only a resistor, and its lost IC
// pin could have been an input. A selection that needs the input on a kept pin cannot restate BUS
// without guessing, so the gate's finding names it as undecided rather than staying silent. A
// selection that lets the lost part carry the role restates BUS as a verdict, and names nothing.
func TestTheGateNamesTheNetsItCannotDecide(t *testing.T) {
	in := []ir.PinDirection{ir.PinDirection_PIN_DIRECTION_INPUT}
	got, msg := undecidedNets(t, twoPinInputNets(&LostSelection{Roles: in, MinPins: 2, KeptRoles: true}))
	if !got["BUS"] || len(got) != 1 {
		t.Fatalf("undecided = %v, want BUS alone", got)
	}
	if !strings.Contains(msg, "1 net") || !strings.Contains(msg, "(BUS)") {
		t.Errorf("message %q does not count and name the undecided net", msg)
	}
	if got, _ := undecidedNets(t, twoPinInputNets(&LostSelection{Roles: in, MinPins: 2})); len(got) != 0 {
		t.Errorf("a selection that restates BUS also named %v as undecided", got)
	}
}

// A net the net test rejects is undecided when MayHold says a lost pin could change the answer, and
// out otherwise, as for a test on the net's own name.
func TestMayHoldLeavesARejectedNetUndecided(t *testing.T) {
	in := []ir.PinDirection{ir.PinDirection_PIN_DIRECTION_INPUT}
	never := func(Model, *ir.Net) bool { return false }
	onlyBus := func(_ Model, n *ir.Net) bool { return n.GetName() == "BUS" }
	got, _ := undecidedNets(t, twoPinInputNets(&LostSelection{Roles: in, MinPins: 2, Net: never, MayHold: onlyBus}))
	if !got["BUS"] || got["SIG"] {
		t.Errorf("undecided = %v, want BUS alone, the one net MayHold admits", got)
	}
	if got, _ := undecidedNets(t, twoPinInputNets(&LostSelection{Roles: in, MinPins: 2, Net: never})); len(got) != 0 {
		t.Errorf("a net test with no MayHold left %v undecided", got)
	}
}
