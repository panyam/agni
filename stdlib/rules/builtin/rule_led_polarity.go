package builtin

import (
	"context"
	"slices"
	"strings"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// ledPolarity flags an LED wired so it can never conduct, with its anode on a ground-named
// net and its cathode on a power-rail-named net. It reads the derived pin.role fact
// (WS1-009), and is deliberately LED-only. For zeners and TVS diodes the reverse-biased
// topology is correct usage. Flagging it is a false positive, and false positives like it make
// engineers mute orientation rules. Generalizing to all diodes needs net-polarity facts (which way
// current is meant to flow), not rail names.
//
// The FFI is registered inside the rule var's own initializer rather than an init func,
// because package vars initialize before init() runs and Spec.Rule validates Call targets
// at bind time. See docsite/content/build/check-rule.md.
var ledPolarity = func() *check.Rule {
	registerLedReversed()
	r := ledPolaritySpec.Rule(ledPolarityMeta)
	r.Eval = ledPolarityVerdicts
	return r
}()

// ledPolarityVerdicts evaluates the spec, then withholds the pass from an LED whose anode or cathode
// the pin names do not identify (agni issue 769). The spec cannot fire on such an LED, so its pass
// would say the part is mounted the right way round when nothing was compared. The spec stays the
// twin in specs, and the findings of the two are identical.
func ledPolarityVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	vs := ledPolaritySpec.Verdicts(ctx, m)
	for i := range vs {
		if vs[i].Outcome != check.Pass || len(vs[i].Subjects) == 0 {
			continue
		}
		t := ledTerminalsOf(m, vs[i].Subjects[0].Ref)
		var missing []string
		if !t.hasAnode {
			missing = append(missing, "anode")
		}
		if !t.hasCathode {
			missing = append(missing, "cathode")
		}
		if len(missing) == 0 {
			continue
		}
		vs[i].Outcome = check.NotConsidered
		vs[i].Reason = "no pin name identifies the LED's " + strings.Join(missing, " or ") + ", so there is no polarity to compare"
		vs[i].Witness = nil
	}
	return vs
}

// ledTerminals is what the pin roles say about one LED's ends. An RGB LED has one anode or one
// cathode per channel, so each role holds every net its pins sit on (agni issue 1960).
type ledTerminals struct {
	anodeNets, cathodeNets []string
	hasAnode, hasCathode   bool
}

// ledTerminalsOf reads ref's pins by derived role. A pin with RoleUnknown sets neither flag, and a
// pin on no net adds no net.
func ledTerminalsOf(m check.Model, ref string) ledTerminals {
	var t ledTerminals
	for _, p := range m.Pins() {
		if p.Component.RefDes != ref {
			continue
		}
		net := m.PinNetName(ref, p.Designator)
		switch m.PinRole(ref, p.Designator) {
		case check.RoleAnode:
			t.hasAnode = true
			if net != "" {
				t.anodeNets = append(t.anodeNets, net)
			}
		case check.RoleCathode:
			t.hasCathode = true
			if net != "" {
				t.cathodeNets = append(t.cathodeNets, net)
			}
		}
	}
	return t
}

// reversed reports whether some anode sits on ground while some cathode sits on a positive rail. One
// such channel is enough, since that channel can never conduct.
func (t ledTerminals) reversed(m check.Model) bool {
	return slices.ContainsFunc(t.anodeNets, m.IsGroundName) &&
		slices.ContainsFunc(t.cathodeNets, func(n string) bool { return m.IsPowerRailName(n) && !m.IsNegativeRailName(n) })
}

var ledPolaritySpec = &check.Spec{
	Over: "components",
	// This rule's scope is LEDs. Without the split every resistor and capacitor in the design
	// would report a pass reading "component.class == led does not hold", which says the part is not
	// an LED rather than anything about its polarity.
	Scope:   check.Cmp{L: check.Fact{Name: "component.class"}, Op: "==", R: check.Lit{V: "led"}},
	Where:   check.IsTrue{T: check.Call{Fn: "led_reversed"}},
	Message: "LED anode is on ground and cathode on a power rail; it can never conduct",
}

var ledPolarityMeta = check.Rule{
	Name:     "led-polarity",
	Severity: "error",
	Summary:  "An LED's anode sits on ground and its cathode on a power rail, mounted backwards.",
	Impact:   "A reversed LED simply never lights. It passes every connectivity check (both pins are wired), survives assembly, and shows up as a dead indicator at bring-up, and fixing it takes a part-level rework for a capture-time slip.",
	Remedy:   "Swap the LED's anode and cathode connections so the anode faces the supply side and the cathode the return path through its series resistor.",
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryConnectivity,
		check.KeyTier:         "R",
		check.KeyDistribution: check.DistOpen,
	},
	Detail: ruleDoc("led-polarity"),
}

func registerLedReversed() {
	check.RegisterSpecFunc("led_reversed", &check.SpecFunc{
		// Resolves the anode and cathode by derived role, then tests the nets they sit
		// on against the rail-name conventions. Multi-clause and entity-shaped, so it
		// lives behind the FFI. A cathode on a rail below ground, such as VEE, is forward-biased from
		// GND, so it is left out (agni issue 1953).
		Reads:      []string{"net.names", "on_net", "pin.role"},
		Primitives: []string{"pin-role", "traverse", "pattern"},
		Fn: func(m check.Model, ents map[string]any, _ []any) any {
			return ledTerminalsOf(m, ents["component"].(*ir.Component).RefDes).reversed(m)
		},
	})
}
