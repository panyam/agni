package builtin

import (
	"context"
	"fmt"
	"math"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// fetVgsGateRail flags a MOSFET whose gate sits on a power rail at a voltage that puts its
// gate-source voltage at or above the part's datasheet VGSS rating (agni issue 2012). It is the
// gate half of fet-vdss-below-switched-rail, which compares only the drain and source rails.
//
// Past VGSS the gate oxide breaks down. The gate then leaks or shorts to the channel, and the FET
// stops switching. An always-on FET or a level shifter often has its gate tied straight to a rail,
// so the rail's voltage against the source sets VGS for the part's whole life.
var fetVgsGateRail = &check.Rule{
	Name:       "fet-vgs-gate-rail",
	Severity:   "error",
	Summary:    "A MOSFET's gate sits on a rail that puts its gate-source voltage at or above its datasheet rating.",
	Impact:     "Past its gate-source rating a FET's gate oxide breaks down: the gate leaks or shorts to the channel and the part no longer switches. A gate tied to a rail holds that voltage for the part's whole life. The rating is the vendor's own number, cited with the page it came from.",
	Remedy:     "Fit a FET whose gate-source rating clears the rail, or drive the gate through a divider or a clamp that keeps VGS inside the rating.",
	Primitives: []string{"select", "traverse", "param-join"},
	Reads:      []string{"param.fet_gate_source", "param.output_voltage", "net.max_voltage", "on_net", "pin.role"},
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryDatasheet,
		check.KeyTier:         "R",
		check.KeyDistribution: check.DistOpen,
		"evidence":            "datasheet",
	},
	Detail: ruleDoc("fet-vgs-gate-rail"),
	// The FET and the rail on its gate, one verdict per pair, as fet-vdss keys them.
	SubjectShape:        []string{check.KindComponent, check.KindNet},
	Eval:                fetVgsVerdicts,
	StatesConsideredSet: true,
}

// fetVgsVerdicts decides every (FET, gate rail) pair. A part is a subject when the design classifies
// it as a transistor or its datasheet states a gate-source row, as fet-vdss scopes it. Only a FET
// whose pins name a gate has a gate rail, so a part with numbered pins is no subject here.
//
// VGS is the gate rail's voltage less the source's. A source on ground is at 0 V. A source on a rail
// is at that rail's voltage, so a P-FET with its gate pulled to its own source rail reads 0 V. A
// source whose voltage nothing establishes leaves the pair NoLimit, as an unknown gate rail does.
func fetVgsVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	var out []check.Verdict
	for _, c := range m.Components() {
		spec := m.PartSpec(c.RefDes)
		var vgss *parampb.Parameter
		if spec != nil {
			for _, p := range check.FetGateSourceLimits(spec) {
				if vgss == nil || p.Value.GetMax() < vgss.Value.GetMax() {
					vgss = p
				}
			}
		}
		if !m.HasClass(c.RefDes, check.ClassTransistor) && vgss == nil {
			continue
		}
		var sources []*ir.Net
		for _, n := range m.Nets() {
			if onRole(m, n, c.RefDes, check.RoleSource) {
				sources = append(sources, n)
			}
		}
		for _, n := range m.Nets() {
			if !onRole(m, n, c.RefDes, check.RoleGate) || !m.IsPowerRail(n.Name) || m.IsGroundNet(n) {
				continue
			}
			v := check.Verdict{Subjects: []check.Entity{check.ComponentEntity(c.RefDes), check.NetEntity(n)}}
			out = append(out, fetVgsVerdict(m, c, n, spec, vgss, sources, v))
		}
	}
	return out
}

// fetVgsVerdict decides one (FET, gate rail) pair.
func fetVgsVerdict(m check.Model, c *ir.Component, gate *ir.Net, spec *parampb.PartSpec, vgss *parampb.Parameter, sources []*ir.Net, v check.Verdict) check.Verdict {
	switch {
	case spec == nil:
		v.Outcome, v.Reason = check.NotConsidered, "the part carries no seeded datasheet, so it states no gate-source rating to compare the rail against"
		return v
	case vgss == nil:
		v.Outcome, v.Reason = check.NotConsidered, "the datasheet states no comparable gate-source rating row for this part"
		return v
	case len(sources) == 0:
		v.Outcome, v.Reason = check.NoLimit, "no pin on the part names a source, so its gate-source voltage cannot be measured"
		return v
	}
	gv, gsrc, ok := railVolts(m, gate)
	if !ok {
		v.Outcome, v.Reason = check.NoLimit, "neither a driving part's datasheet nor the net's name establishes what the gate rail runs at"
		return v
	}
	vgs, worst := 0.0, sources[0]
	var ssrc railEvidence
	for _, s := range sources {
		sv, ev := 0.0, railEvidence{how: "ground"}
		if !m.IsGroundNet(s) {
			var known bool
			if sv, ev, known = railVolts(m, s); !known {
				v.Outcome, v.Reason = check.NoLimit, fmt.Sprintf("nothing establishes the voltage on the source net %q", s.Name)
				return v
			}
		}
		if d := math.Abs(gv - sv); d >= vgs {
			vgs, worst, ssrc = d, s, ev
		}
	}
	limit := vgss.Value.GetMax()
	w := &check.Witness{
		Terms: []check.WitnessTerm{
			{Label: "gate rail", Value: fmt.Sprintf("%gV (%s)", gv, gsrc.how)},
			{Label: "source", Value: fmt.Sprintf("%s (%s)", worst.Name, ssrc.how)},
			{Label: "VGS", Value: fmt.Sprintf("%gV", vgs)},
			{Label: vgss.Symbol, Value: fmt.Sprintf("%gV", limit)},
		},
		Datasheet: []*check.DatasheetCitation{check.DatasheetCitationOf(spec, vgss)},
	}
	for _, cite := range []*check.DatasheetCitation{gsrc.cite, ssrc.cite} {
		if cite != nil {
			w.Datasheet = append(w.Datasheet, cite)
		}
	}
	v.Witness = w
	if vgs < limit {
		v.Outcome = check.Pass
		w.Statement = fmt.Sprintf("gate on %q puts %gV across gate and source, below the part's %s of %gV", gate.Name, vgs, vgss.Symbol, limit)
		return v
	}
	v.Outcome = check.Fail
	w.Statement = fmt.Sprintf("gate on %q puts %gV across gate and source, at or above the part's %s of %gV", gate.Name, vgs, vgss.Symbol, limit)
	v.Finding = &check.Finding{
		Subject: check.ComponentEntity(c.RefDes),
		Message: fmt.Sprintf("%s's gate sits on rail %q, %gV from its source on %q, at or above its %s %gV, per %s",
			c.RefDes, gate.Name, vgs, worst.Name, vgss.Symbol, limit, check.Citation(spec, vgss)),
		Prov:          c.Prov,
		DatasheetProv: w.Datasheet,
		Context:       []check.ContextSubject{check.Ctx(check.NetEntity(gate), "gate rail"), check.Ctx(check.NetEntity(worst), "source")},
	}
	return v
}

// onRole reports whether ref meets n on a pin of the given role.
func onRole(m check.Model, n *ir.Net, ref string, role check.PinRole) bool {
	for _, conn := range n.GetConnections() {
		if conn.GetComponentRef() == ref && m.PinRole(ref, conn.GetPinRef()) == role {
			return true
		}
	}
	return false
}
