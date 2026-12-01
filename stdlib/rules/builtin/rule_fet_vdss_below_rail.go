package builtin

import (
	"context"
	"fmt"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// fetVdssBelowRail flags a MOSFET connected to a power rail whose voltage is at or above the part's
// datasheet drain-source breakdown rating (WS3-116). WS3-028 established the class of
// connection-aware datasheet rules, and this rule is one of them.
//
// Above VDSS the part stops behaving like a switch. It can avalanche, conduct when it is supposed to
// block, or fail SHORT. The short is the direction that matters. A high-side switch that fails short
// hands the full rail to whatever it was protecting, so the FET's failure becomes the load's failure.
//
// VDSS is a DRAIN-SOURCE rating, so the rule compares it against the rails on the FET's drain and
// source pins, as the pin-role vocabulary resolves them (WS3-117, core/check/pinrole.go, agni issue
// 1960). A rail on the gate alone is a VGSS question, and this rule leaves it alone. A FET whose pins
// resolve no drain or source, such as one with numbered pins, is compared against every rail it
// touches, and the witness says so. A gate tied to a rail is the residual false pairing there.
var fetVdssBelowRail = &check.Rule{
	Name:       "fet-vdss-below-switched-rail",
	Severity:   "error",
	Summary:    "A MOSFET sits on a rail at or above its datasheet drain-source breakdown voltage.",
	Impact:     "Past its breakdown rating a switching FET no longer blocks: it can avalanche or fail short, and a shorted high-side switch applies the full rail to the load it was protecting. The rating is the vendor's own number, cited with the page it came from.",
	Remedy:     "Fit a FET whose drain-source rating clears the rail with margin for switching overshoot, checking it against the rail's transient peak rather than its nominal.",
	Primitives: []string{"select", "traverse", "param-join"},
	Reads:      []string{"param.fet_breakdown", "param.output_voltage", "net.max_voltage", "on_net"},
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryDatasheet,
		check.KeyTier:         "R",
		check.KeyDistribution: check.DistOpen,
		"evidence":            "datasheet",
	},
	Detail: ruleDoc("fet-vdss-below-switched-rail"),
	// The FET and the rail, in the order the message names them. VDSS is a rating on a part, but this
	// rule's question is about a part ON a rail. A high-side switch sits on its input rail and its
	// output rail at once. So a part above breakdown on both is two answers rather than one.
	SubjectShape:        []string{check.KindComponent, check.KindNet},
	Eval:                fetVdssVerdicts,
	StatesConsideredSet: true,
}

// fetVdssVerdicts decides every (FET, rail) pair in the design, one verdict each.
//
// THE PAIR IS THE SUBJECT, because of the precision limit in this rule's header, so the rule asks
// its question once per rail the part touches. Those are separate answers about separate rails, and
// keying them by the FET alone gives the ordinary high-side topology one id for two of them.
//
// SCOPE IS THE UNION OF TWO SIGNALS. A part is a subject when the design CLASSIFIES it as a
// transistor, or when its datasheet states a breakdown row. Either alone is insufficient.
//
//   - Class alone would drop a seeded FET the classifier could not subtype, losing a finding.
//   - A seeded row alone reads as "no subjects" on any design read without --params. Scoping on
//     neither claims as subjects every capacitor, diode and connector that touches a rail, and the
//     rule cannot judge them. That gave 17 verdicts on the tutorial board, a design with no
//     transistor in it.
//
// THREE SILENCES ARE ANSWERS. Each of these cases gets a verdict rather than a skip. A transistor
// has no seeded datasheet. A transistor's datasheet states no breakdown row. Nothing establishes a
// rail's voltage. Only the third is NoLimit. The first two are NotConsidered, because a missing
// document is a gap in the corpus rather than a bound nobody stated.
//
// Only rails are in scope (see the header), and a ground is not a subject.
func fetVdssVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	var out []check.Verdict
	for _, c := range m.Components() {
		spec := m.PartSpec(c.RefDes)
		// The LOWEST breakdown row binds, since a part is endangered at its weakest rating. The guard
		// checks the spec here rather than in the helper, because the helper reads spec.Parameters
		// directly.
		var vdss *parampb.Parameter
		if spec != nil {
			for _, p := range check.FetBreakdownLimits(spec) {
				if vdss == nil || p.Value.GetMax() < vdss.Value.GetMax() {
					vdss = p
				}
			}
		}
		if !m.HasClass(c.RefDes, check.ClassTransistor) && vdss == nil {
			continue // neither the design nor a datasheet calls this a switching part
		}
		resolved := fetTerminalsResolve(m, c.RefDes)
		for _, n := range m.Nets() {
			if !onNet(n, c.RefDes) || !m.IsPowerRail(n.Name) || m.IsGroundNet(n) {
				continue // not a rail this part sits on, so not a subject of this rule
			}
			if resolved && !onDrainOrSource(m, n, c.RefDes) {
				continue // a rail on the gate alone is a VGSS question
			}
			v := check.Verdict{Subjects: []check.Entity{check.ComponentEntity(c.RefDes), check.NetEntity(n)}}
			switch {
			case spec == nil:
				v.Outcome = check.NotConsidered
				v.Reason = "the part carries no seeded datasheet, so it states no breakdown voltage to compare the rail against"
			case vdss == nil:
				v.Outcome = check.NotConsidered
				v.Reason = "the datasheet states no comparable drain-source breakdown row for this part"
			default:
				volts, src, ok := railVolts(m, n)
				if !ok {
					v.Outcome = check.NoLimit
					v.Reason = "neither a driving part's datasheet nor the net's name establishes what this rail runs at"
					break
				}
				// Deliberately NOT check.CompareToBound, because this rule fails at or ABOVE the rating
				// and that helper fails strictly above. A FET run exactly at its breakdown voltage has no
				// margin at all.
				w := &check.Witness{
					Terms: []check.WitnessTerm{
						{Label: "rail", Value: fmt.Sprintf("%gV (%s)", volts, src.how)},
						{Label: vdss.Symbol, Value: fmt.Sprintf("%gV", vdss.Value.GetMax())},
					},
					Datasheet: []*check.DatasheetCitation{check.DatasheetCitationOf(spec, vdss)},
				}
				if !resolved {
					w.Terms = append(w.Terms, check.WitnessTerm{Label: "terminals", Value: "no pin names a drain or source, so every rail on the part is compared"})
				}
				if src.cite != nil {
					w.Datasheet = append(w.Datasheet, src.cite)
				}
				if volts < vdss.Value.GetMax() {
					v.Outcome = check.Pass
					w.Statement = fmt.Sprintf("rail %q runs at %gV (%s), below the part's breakdown %s of %gV",
						n.Name, volts, src.how, vdss.Symbol, vdss.Value.GetMax())
					v.Witness = w
					break
				}
				v.Outcome = check.Fail
				w.Statement = fmt.Sprintf("rail %q runs at %gV (%s), at or above the part's breakdown %s of %gV",
					n.Name, volts, src.how, vdss.Symbol, vdss.Value.GetMax())
				v.Witness = w
				f := check.Finding{
					Subject: check.ComponentEntity(c.RefDes),
					Message: fmt.Sprintf("%s sits on rail %q at %gV (%s), at or above its breakdown %s %gV, per %s",
						c.RefDes, n.Name, volts, src.how, vdss.Symbol, vdss.Value.GetMax(),
						check.Citation(spec, vdss)),
					Prov:          c.Prov,
					DatasheetProv: []*check.DatasheetCitation{check.DatasheetCitationOf(spec, vdss)},
					// The rail the message names. The FINDING's subject is the FET, because the FET is
					// the part to change. Without this entity the reader cannot get to the net from the
					// finding.
					Context: []check.ContextSubject{check.Ctx(check.NetEntity(n), "rail")},
				}
				// A rail voltage can come from a DRIVING PART's datasheet. The conclusion then depends
				// on a second vendor value, so that value gets a citation and the data-trust gate
				// weighs it.
				// A name-derived rail is a design convention, not a document, so it gets none. The
				// message says which, because "5V" from a datasheet and "5V" from a net name are not
				// equally trustworthy.
				if src.cite != nil {
					f.DatasheetProv = append(f.DatasheetProv, src.cite)
				}
				v.Finding = &f
			}
			out = append(out, v)
		}
	}
	return out
}

// fetTerminalsResolve reports whether any of ref's pins resolves to a drain or a source role.
func fetTerminalsResolve(m check.Model, ref string) bool {
	for _, n := range m.Nets() {
		if onDrainOrSource(m, n, ref) {
			return true
		}
	}
	return false
}

// onDrainOrSource reports whether ref meets n on a drain or a source pin.
func onDrainOrSource(m check.Model, n *ir.Net, ref string) bool {
	for _, conn := range n.GetConnections() {
		if conn.GetComponentRef() != ref {
			continue
		}
		if r := m.PinRole(ref, conn.GetPinRef()); r == check.RoleDrain || r == check.RoleSource {
			return true
		}
	}
	return false
}

// railEvidence records where a rail's voltage came from, as human-readable provenance for the
// message plus a citation when the number was a datasheet value rather than a naming convention.
type railEvidence struct {
	how  string
	cite *check.DatasheetCitation
}

// railVolts resolves a rail's voltage, preferring DATASHEET evidence over the net's name. The
// strongest evidence is a part on the rail whose spec states an output voltage. A directionless
// netlist leaves only the name-derived nominal as a fallback. ok is false when neither yields a
// number, so the rule skips rather than guessing.
func railVolts(m check.Model, n *ir.Net) (float64, railEvidence, bool) {
	best, found := 0.0, false
	var ev railEvidence
	for _, conn := range n.GetConnections() {
		spec := m.PartSpec(conn.GetComponentRef())
		if spec == nil {
			continue
		}
		for _, p := range check.OutputVoltageLimits(spec) {
			if v := p.Value.GetMax(); !found || v > best {
				best, found = v, true
				ev = railEvidence{
					how:  fmt.Sprintf("%s datasheet output", conn.GetComponentRef()),
					cite: check.DatasheetCitationOf(spec, p),
				}
			}
		}
	}
	if found {
		return best, ev, true
	}
	if v, ok := m.RailMaxVoltage(n); ok {
		return v, railEvidence{how: "from the net name"}, true
	}
	return 0, railEvidence{}, false
}
