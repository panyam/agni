package builtin

import (
	"context"
	"fmt"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// voltsAgreement compares the volts claims of different kinds on one net: the name, a declaration
// and a datasheet (agni 2418). Two claims agree when their ranges overlap. Rev 2b keeps the name
// PMIC_IO_1V8 on a 3.0 V LDO, and this rule is what notices.
//
// Claims of one kind are not compared here. Two name assignments that disagree are an overlap, which
// assignment-overlap reports, and neither counts.
var voltsAgreement = &check.Rule{
	Name:       "volts-agreement",
	Severity:   "warning",
	Summary:    "Two kinds of claim about a net's voltage disagree: its name, a declaration or a datasheet.",
	Impact:     "One of the sources is wrong. A rail renamed after a part change, or a part changed under a rail that kept its name, sends every reader of the schematic to the wrong voltage, and a rule reading the name judges parts against a voltage the board does not have.",
	Remedy:     "Find which source is stale. Rename the net, change the part, or fix the declaration, so all of them state one voltage.",
	Primitives: []string{"select", "compare"},
	Reads:      []string{"net.property"},
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryPower,
		check.KeyTier:         "R",
		check.KeyDistribution: check.DistOpen,
	},
	Detail:              ruleDoc("volts-agreement"),
	SubjectShape:        []string{check.KindNet},
	Eval:                voltsAgreementVerdicts,
	Scoping:             check.ScopeSubjects,
	StatesConsideredSet: true,
}

// voltsAgreementVerdicts gives one verdict per net whose counting volts claims come from two or more
// kinds, which is the considered set. classify.Agree makes the comparison, and the net fails on the
// first pair of claims of different kinds whose ranges do not overlap. The finding names both claims
// and their sources.
func voltsAgreementVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	var out []check.Verdict
	for _, n := range check.ScopedNets(ctx, m) {
		ag, ok := classify.Agree(m.NetClaims(n), classify.PropVolts)
		if !ok {
			continue
		}
		v := check.Verdict{Subjects: []check.Entity{check.NetEntity(n)}, Outcome: check.Pass}
		if ag.Agrees() {
			v.Witness = &check.Witness{Statement: fmt.Sprintf("%d volts claims of %d kinds, and their ranges overlap", len(ag.Claims), ag.Kinds)}
			out = append(out, v)
			continue
		}
		a, b := ag.A, ag.B
		statement := fmt.Sprintf("%s, and %s", classify.DescribeClaim(a), classify.DescribeClaim(b))
		v.Outcome = check.Fail
		v.Witness = &check.Witness{Statement: statement, Terms: []check.WitnessTerm{
			{Label: claimKindWord(a), Value: rangeOf(a)}, {Label: claimKindWord(b), Value: rangeOf(b)},
		}}
		v.Finding = &check.Finding{Subject: check.NetEntity(n), Message: statement, Prov: n.GetProv()}
		out = append(out, v)
	}
	return out
}

func claimKindWord(p *ir.Property) string { return classify.SourceKindToken(classify.ClaimKind(p)) }

func rangeOf(p *ir.Property) string {
	lo, hi, _ := classify.ClaimRange(p)
	return classify.RangeText(&lo, &hi)
}
