package intent

import (
	"context"
	"fmt"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// voltageDomainRule fails when a declared rail keyed by name is absent (KindNet finding, no
// provenance). A rail it finds passes. The rail's declared voltage is a declared claim on it, and
// volts-agreement compares that with what its name and its regulator say (agni 2416). A row keyed by
// a selector that finds nothing is selector-unmatched's.
func voltageDomainRule(d Declaration) *check.Rule {
	return &check.Rule{
		Name:                RuleVoltageDomain,
		Severity:            "warning",
		Summary:             "a declared voltage domain's rail is absent",
		Detail:              intentDoc(RuleVoltageDomain),
		Impact:              "a power rail is missing or named for a different voltage than its declared domain, so the power tree does not match the declared architecture",
		Remedy:              intentRemedy(RuleVoltageDomain),
		Reads:               []string{"net.name"},
		Tags:                intentTags(),
		Eval:                func(ctx context.Context, m check.Model) []check.Verdict { return voltageDomainVerdicts(m, d) },
		StatesConsideredSet: true,
	}
}

// voltageDomainVerdicts decides each rail of every declared domain, one verdict each: present, absent,
// or left to selector-unmatched.
func voltageDomainVerdicts(m check.Model, d Declaration) []check.Verdict {
	var out []check.Verdict
	for _, dom := range d.VoltageDomains {
		for _, rail := range dom.Rails {
			n, why := m.IntentNet(rail)
			if n == nil && d.Selectors[rail] != "" {
				// selector-unmatched reports a row whose selector finds nothing.
				out = append(out, check.Verdict{Subjects: []check.Entity{check.NetNameEntity(rail)}, Outcome: check.NotConsidered, Reason: why})
				continue
			}
			if n == nil {
				out = append(out, check.Verdict{
					Subjects: []check.Entity{check.NetNameEntity(rail)},
					Outcome:  check.Fail,
					Witness:  &check.Witness{Statement: fmt.Sprintf("the design carries no net named %q", rail)},
					Finding: &check.Finding{
						Subject: check.NetNameEntity(rail),
						Message: fmt.Sprintf("declared rail %q of voltage domain %q (%gV) is not present on the design", rail, dom.Name, dom.Nominal),
					},
				})
				continue
			}
			v := check.Verdict{Subjects: []check.Entity{check.NetEntity(n)}}
			declared := check.WitnessTerm{Label: "declared", Value: fmt.Sprintf("%gV", dom.Nominal)}
			// The rail is on the design. Its declared voltage is a declared claim on it now, and
			// volts-agreement compares that with the name and the datasheet (agni 2416), so this rule
			// no longer reads the name.
			v.Outcome = check.Pass
			v.Witness = &check.Witness{
				Statement: fmt.Sprintf("voltage domain %q's rail is on the design as %s, %s", dom.Name, n.GetName(), why),
				Terms:     []check.WitnessTerm{declared},
			}
			out = append(out, v)
		}
	}
	return out
}

// netByName returns the first design net with the given name, or nil when none matches. Rails are
// unique by name in practice; the first match is the rail. It reads Model.Nets (the same slice the IR
// carries), so returning a raw *ir.Net is still inside the C19 read surface.
func netByName(m check.Model, name string) *ir.Net {
	for _, n := range m.Nets() {
		if n.GetName() == name {
			return n
		}
	}
	return nil
}
