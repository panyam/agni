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
// kinds, which is the considered set. The net fails on the first pair of claims of different kinds
// whose ranges do not overlap, and the finding names both claims and their sources.
func voltsAgreementVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	var out []check.Verdict
	for _, n := range check.ScopedNets(ctx, m) {
		var claims []*ir.Property
		kinds := map[ir.PropertySourceKind]bool{}
		for _, p := range m.NetClaims(n) {
			if p.GetKey() != classify.PropVolts || !classify.Counts(p) {
				continue
			}
			if _, _, ok := classify.ClaimRange(p); !ok {
				continue
			}
			claims = append(claims, p)
			kinds[claimKind(p)] = true
		}
		if len(kinds) < 2 {
			continue
		}
		v := check.Verdict{Subjects: []check.Entity{check.NetEntity(n)}, Outcome: check.Pass}
		a, b := disagreeingPair(claims)
		if a == nil {
			v.Witness = &check.Witness{Statement: fmt.Sprintf("%d volts claims of %d kinds, and their ranges overlap", len(claims), len(kinds))}
			out = append(out, v)
			continue
		}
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

// claimKind is a claim's kind, with an unstated kind read as a name claim, as RoleSource's contract
// says.
func claimKind(p *ir.Property) ir.PropertySourceKind {
	if k := p.GetSource().GetKind(); k != ir.PropertySourceKind_PROPERTY_SOURCE_KIND_UNSPECIFIED {
		return k
	}
	return ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME
}

func claimKindWord(p *ir.Property) string { return classify.SourceKindToken(claimKind(p)) }

func rangeOf(p *ir.Property) string {
	lo, hi, _ := classify.ClaimRange(p)
	return classify.RangeText(&lo, &hi)
}

// disagreeingPair returns two claims of different kinds whose ranges do not overlap, or nil when
// every such pair agrees. It tries the kinds in an order, declared against the datasheet, then the
// name against the datasheet, then declared against the name, so a finding leads with what the
// design meant and ends with what the circuit does (agni 2416). The first claim of the pair is the
// one the message states first.
func disagreeingPair(claims []*ir.Property) (*ir.Property, *ir.Property) {
	const (
		declared  = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED
		datasheet = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET
		name      = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME
	)
	for _, kinds := range [][2]ir.PropertySourceKind{{declared, datasheet}, {name, datasheet}, {declared, name}} {
		for _, x := range claims {
			if claimKind(x) != kinds[0] {
				continue
			}
			for _, y := range claims {
				if claimKind(y) != kinds[1] {
					continue
				}
				xl, xh, _ := classify.ClaimRange(x)
				yl, yh, _ := classify.ClaimRange(y)
				if xl > yh || yl > xh {
					return x, y
				}
			}
		}
	}
	return nil, nil
}
