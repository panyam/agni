package builtin

import (
	"fmt"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// capVoltageDerate is the margin multiplier the rated voltage must clear, so
// Vrated >= rail_V x derate. 1.25 is the common 20%-derating convention for ceramics.
// Per-run parameterization is WS3-006; a computed worst-case rail voltage is WS4.
const capVoltageDerate = 1.25

// capVoltage is the cap-voltage rule (WS10-005). A capacitor joined to its seeded
// datasheet spec must have a rated voltage clearing the worst rail it touches times the
// derate factor. The join and compare live behind the cap_voltage_detail SpecFunc, whose
// declared Reads flow into the rule's derived metadata (the WS3-004 fact capture). The
// FFI is registered inside this initializer; see rule_led_polarity.go for why.
//
// Every capacitor gets a verdict (agni issue 716). The SpecFunc returns check.NoData when there was
// nothing to compare, so a capacitor with no datasheet reads NotConsidered rather than Pass.
var capVoltage = func() *check.Rule {
	check.RegisterSpecFunc("cap_voltage_detail", &check.SpecFunc{
		Reads:      []string{"param.cap_rated_voltage", "net.max_voltage", "component.mpn", "component.dnp", "on_net"},
		Primitives: []string{"param-join", "traverse"},
		Fn: func(m check.Model, ents map[string]any, _ []any) any {
			return capVoltageDetail(m, ents["component"].(*ir.Component))
		},
	})
	return (&check.Spec{
		Over: "components",
		Let:  map[string]check.Term{"detail": check.Call{Fn: "cap_voltage_detail"}},
		// Scope is the capacitors, since the rule is about no other part.
		Scope: check.Cmp{L: check.Fact{Name: "component.class"}, Op: "==", R: check.Lit{V: "capacitor"}},
		// detail is a pass statement or a violation message. Matching the pass form, rather than
		// testing for an empty string, lets the pass witness quote the rating and rail it compared.
		Where:   check.Not{X: check.Match{T: check.Var{Name: "detail"}, Pattern: capVoltageClearsPattern}},
		Message: "{detail}",
	}).Rule(check.Rule{
		Name:     "cap-voltage",
		Severity: "error",
		Summary:  "A capacitor's datasheet rated voltage does not clear the worst rail it touches times the derate factor.",
		Impact:   "A cap run at or above its rated voltage ages fast and fails early (ceramics also lose most of their capacitance near rating). Unlike a heuristic, the limit here is the vendor's own rated voltage, cited to its page.",
		Remedy:   "Fit a capacitor rated above the worst rail it touches, with the derating the design's own rules call for. On ceramics, allow for the capacitance lost under applied DC bias as well.",
		Tags: map[string]string{
			check.KeyCategory:     check.CategoryDatasheet,
			check.KeyTier:         "R",
			check.KeyDistribution: check.DistOpen,
			"evidence":            "datasheet",
		},
		// The datasheet tier is asked for a capacitor's rated voltage, so a run can derive one no
		// published spec states, and a review tells "every cap is rated" from "nothing states a rating".
		ParamSymbols: check.CapRatedVoltageSymbols(),
		Detail:       ruleDoc("cap-voltage"),
	})
}()

// capVoltageClearsPattern matches the statement capVoltageDetail returns for a capacitor that clears
// its rating, and no violation message.
const capVoltageClearsPattern = `^rated \S+ clears `

// missingRating names the capacitor's rated voltage as the value the rule lacked, so a review lists the
// part to seed (agni issue 2507). A part with no part number names nothing to seed, and gives nil.
func missingRating(m check.Model, ref string) *check.UnmetDependency {
	if m.ComponentMPN(ref) == "" {
		return nil
	}
	d := check.MissingParams(m, ref, check.CapRatedVoltageSymbols())
	return &d
}

// capVoltageDetail is the cap_voltage_detail SpecFunc body. It does the join, the worst-rail scan
// and the derated compare, and returns one of three things.
//
//   - a pass statement matching capVoltageClearsPattern, naming the rating, the rail and the margin
//   - the full violation message, with the datasheet Citation
//
// Both come as check.Cited, so the verdict carries the rated-voltage row as a citation too.
//   - check.NoData when there was nothing to compare
//
// The no-data cases follow fet-vdss-below-rail. A part with no seeded datasheet, or one whose
// datasheet states no comparable rated-voltage row, is NotConsidered, since a missing document is a
// gap in the corpus. A capacitor on no rail with a known voltage is NoLimit, since the comparison was
// reached and the design states nothing to compare against.
func capVoltageDetail(m check.Model, c *ir.Component) any {
	spec := m.PartSpec(c.RefDes)
	if spec == nil {
		return check.NoData{Outcome: check.NotConsidered, Reason: "the part carries no seeded datasheet, so it states no rated voltage to compare a rail against", Missing: missingRating(m, c.RefDes)}
	}
	limits := check.CapRatedVoltageLimits(spec)
	if len(limits) == 0 {
		return check.NoData{Outcome: check.NotConsidered, Reason: "the datasheet states no comparable rated-voltage row for this part", Missing: missingRating(m, c.RefDes)}
	}
	binding := limits[0]
	for _, p := range limits[1:] {
		if p.Value.GetMax() < binding.Value.GetMax() {
			binding = p
		}
	}
	worstNet, worstV, found := "", 0.0, false
	for _, n := range m.Nets() {
		onNet := false
		for _, conn := range n.Connections {
			if conn.ComponentRef == c.RefDes {
				onNet = true
				break
			}
		}
		if !onNet {
			continue
		}
		if v, ok := m.RailMaxVoltage(n); ok && (!found || v > worstV) {
			worstNet, worstV, found = n.Name, v, true
		}
	}
	if !found {
		return check.NoData{Outcome: check.NoLimit, Reason: "no net the capacitor sits on states a voltage, by attribute or by name"}
	}
	required := worstV * capVoltageDerate
	cite := []*check.DatasheetCitation{check.DatasheetCitationOf(spec, binding)}
	if binding.Value.GetMax() >= required {
		return check.Cited{Text: fmt.Sprintf("rated %gV clears %gV required (rail %q %gV x derate %g), per %s",
			binding.Value.GetMax(), required, worstNet, worstV, capVoltageDerate, check.Citation(spec, binding)), Datasheet: cite}
	}
	return check.Cited{Text: fmt.Sprintf("capacitor %s (MPN %s): rated voltage %s %gV is below %gV required (rail %q %gV x derate %g), per %s",
		c.RefDes, m.ComponentMPN(c.RefDes), binding.Symbol, binding.Value.GetMax(),
		required, worstNet, worstV, capVoltageDerate, check.Citation(spec, binding)), Datasheet: cite}
}
