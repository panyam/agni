package profiles

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"google.golang.org/protobuf/proto"
)

// The Reads audit for profile-compiled rules (agni issue 628). stdlib/rules/builtin's audit covers
// the built-in catalog only, and a requirement type may compile to Go with hand-declared Reads, as
// missing-pullup does since #622. Nothing held that declaration to the body.
//
// Only HAND-DECLARED rules are audited. A query-compiled rule derives its Reads from its query body
// (query.ReadsFrom), and a recording cannot check it anyway. The fact base computes relations a unit
// at a time, so asking for component.attr also computes every pin fact, and every query rule would
// read as reading the connectivity tier. The audit tells the two apart by behavior. A rule that asked
// the model for a datalog fact base is query-compiled, and any other rule has a Go body. So a
// requirement type that moves to Go joins the audit without anyone listing it.

// auditSpy records whether a rule built or reused a datalog fact base, on top of the tiers
// RecordingModel records.
type auditSpy struct {
	*check.RecordingModel
	usedBase bool
}

// Memo intercepts the model's memo table. core/query keys its shared fact base on a baseKey value,
// and nothing else in a rule's evaluation does, so seeing one means the rule ran a datalog query.
func (s *auditSpy) Memo(key any, build func() any) any {
	if fmt.Sprintf("%T", key) == "query.baseKey" {
		s.usedBase = true
	}
	return check.Memo(s.RecordingModel.Model, key, build)
}

// auditPartMPN is the part every fixture component is given, so each has a seeded datasheet with pin
// data. A pull-up walk that finds no resistor then asks whether a part pulls the net up internally,
// and that lookup reads the part's datasheet (param tier) and its pin names (connectivity tier).
// Without a seeded spec the walk returns before reading a pin name, and the connectivity
// declaration would never be exercised.
const auditPartMPN = "AUDIT-PART"

func auditSpecs() param.ParamSet {
	spec := &parampb.PartSpec{Mpn: auditPartMPN, Docs: []*parampb.SourceDoc{{Title: "audit fixture"}}}
	for i := 1; i <= 8; i++ {
		id := fmt.Sprint(i)
		spec.Pins = append(spec.Pins, &parampb.Pin{Id: id, Name: "P" + id})
	}
	return param.ParamSet{auditPartMPN: spec}
}

// auditDesigns are the per-profile fixtures, good and broken, each a copy with every component
// carrying the seeded MPN. The union of what a rule reads across them is what the audit compares.
func auditDesigns() map[string]*ir.Design {
	src := map[string]*ir.Design{
		"spinorGood": spinorGood(), "spinorBroken": spinorBroken(),
		"emmcGood": emmcGood(), "emmcBroken": emmcBroken(),
		"canGood": canGood(), "canBroken": canBroken(), "canExposed": canExposed(),
		"linGood": linGood(), "linBroken": linBroken(),
		"mdioGood": mdioGood(), "mdioBroken": mdioBroken(),
		"sdGood": sdGood(), "sdNoDetect": sdSlot(false),
	}
	out := map[string]*ir.Design{}
	for name, d := range src {
		c := proto.Clone(d).(*ir.Design)
		for _, comp := range c.Components {
			comp.Mpn = auditPartMPN
		}
		out[name] = c
	}
	return out
}

// gateFor names the gate a tier feeds, which is the reason a wrong declaration matters.
func gateFor(t check.FactTier) string {
	switch t {
	case check.TierParam:
		return "check.Available, which reads the rule not-applicable when no datasheet set is seeded"
	case check.TierBoard:
		return "check.Available, which reads the rule not-applicable when the design carries no board"
	case check.TierConnectivity:
		return "the unresolved-symbol gate, which reads the rule inconclusive while a symbol is unresolved"
	}
	return "no gate"
}

type auditResult struct {
	rule     *check.Rule
	observed map[check.FactTier]bool
	goBody   bool
	usedBase bool
	ran      bool
}

// auditProfileRules runs every rule the built-in profiles compile against every audit fixture.
func auditProfileRules() []auditResult {
	var rules []*check.Rule
	for _, p := range Profiles {
		rules = append(rules, Compile(p)...)
	}
	results := make([]auditResult, len(rules))
	for i, r := range rules {
		results[i] = auditResult{rule: r, observed: map[check.FactTier]bool{}}
	}
	for _, d := range auditDesigns() {
		spy := &auditSpy{RecordingModel: check.NewRecordingModel(check.NewModel(d, check.WithParamProvider(auditSpecs())))}
		for i, r := range rules {
			spy.Reset()
			spy.usedBase = false
			check.RunBackground(spy, []*check.Rule{r})
			for _, tier := range spy.Read() {
				results[i].observed[tier] = true
			}
			results[i].usedBase = results[i].usedBase || spy.usedBase
			results[i].ran = results[i].ran || len(spy.Read()) > 0
		}
	}
	for i := range results {
		// A rule gated off on a fixture reaches nothing and builds no base either, so only a rule
		// that observably did work, and never through a fact base, counts as Go-bodied.
		results[i].goBody = results[i].ran && !results[i].usedBase
	}
	return results
}

// TestProfileRuleReadsMatchTheirBody fails when a hand-declared profile rule reads a gated tier it
// does not declare, or declares one no fixture ever saw it read. Both directions are asserted here,
// where the built-in audit asserts one, because the fixtures above are chosen to drive the pull-up
// walk down every path that reads a tier.
func TestProfileRuleReadsMatchTheirBody(t *testing.T) {
	results := auditProfileRules()
	audited := 0
	for _, res := range results {
		if !res.goBody {
			continue
		}
		audited++
		r := res.rule
		declared := check.DeclaredTiers(r)
		for tier := range res.observed {
			if !declared[tier] {
				t.Errorf("%s reads the %s tier but does not declare it (Reads: %v). The tier feeds %s, so the rule escapes that gate and reports over data it does not have",
					r.Name, tier, r.Reads, gateFor(tier))
			}
		}
		var extra []string
		for tier := range declared {
			if !res.observed[tier] {
				extra = append(extra, string(tier))
			}
		}
		sort.Strings(extra)
		for _, tier := range extra {
			t.Errorf("%s declares the %s tier but no audit fixture saw it read one (Reads: %v). The tier feeds %s, so the rule is gated where it would have worked",
				r.Name, tier, r.Reads, gateFor(check.FactTier(tier)))
		}
	}
	// A count guard. Every profile with a pull-up signal compiles a Go-bodied missing-pullup rule, so
	// an audit that classified none checked nothing.
	want := 0
	for _, p := range Profiles {
		for _, s := range p.Signals {
			if s.PullUp {
				want++
				break
			}
		}
	}
	if audited < want || want == 0 {
		var names []string
		for _, res := range results {
			names = append(names, fmt.Sprintf("%s(go=%v)", res.rule.Name, res.goBody))
		}
		t.Fatalf("audited %d hand-declared rules, want at least %d (one per pull-up profile): %s", audited, want, strings.Join(names, ", "))
	}
}

// TestProfileReadsAuditClassifiesByBehavior pins the classification the audit rests on. A query
// rule must read as query-compiled, or the audit would hold it to a recording that over-reports.
func TestProfileReadsAuditClassifiesByBehavior(t *testing.T) {
	for _, res := range auditProfileRules() {
		wantGo := strings.HasSuffix(res.rule.Name, "-missing-pullup")
		if res.goBody != wantGo {
			t.Errorf("%s: classified go-bodied=%v, want %v", res.rule.Name, res.goBody, wantGo)
		}
	}
}
