package review

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
)

// statedRule states its considered set and answers each named net with the given outcome.
func statedRule(name string, verdicts map[string]check.Outcome) *check.Rule {
	return &check.Rule{
		Name:                name,
		Severity:            "error",
		Summary:             name,
		StatesConsideredSet: true,
		Eval: func(context.Context, check.Model) []check.Verdict {
			var out []check.Verdict
			for _, net := range sortedKeys(verdicts) {
				v := check.Verdict{Outcome: verdicts[net], Subjects: []check.Entity{{Kind: check.KindNet, Ref: net}}}
				switch v.Outcome {
				case check.Pass:
					v.Witness = &check.Witness{Statement: "clean"}
				case check.NotConsidered:
					v.Reason = "the connector's power pin reaches no load within 3 series hops"
				}
				out = append(out, v)
			}
			return out
		},
	}
}

func sortedKeys(m map[string]check.Outcome) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func runOne(t *testing.T, it Item, p RunParams, rules ...*check.Rule) ItemResult {
	t.Helper()
	cat, err := check.NewCatalog(check.NewSource("", rules))
	if err != nil {
		t.Fatal(err)
	}
	p.Catalog = cat
	p.Model = check.NewModel(oneDesign())
	p.Manifest = Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{it}}}}
	p.Design = "d"
	return runBackground(p).Areas[0].Items[0]
}

// An item whose rule considered subjects and judged none of them must not read pass (agni issue
// 1967). This is input-protection on a design where every connector feeds no load the rule reads.
func TestAnItemWhoseRuleJudgedNobodyIsInconclusive(t *testing.T) {
	r := statedRule("input-protection", map[string]check.Outcome{"VIN": check.NotConsidered, "VBUS": check.NotConsidered})
	got := runOne(t, Item{ID: "1", Title: "input protection", Binding: Binding{Rule: "input-protection"}}, RunParams{}, r)
	if got.Outcome != Inconclusive {
		t.Fatalf("every verdict not-considered: got %s, want inconclusive", got.Outcome)
	}
	for _, want := range []string{"judged no subject", "2 not considered", "reaches no load"} {
		if !strings.Contains(got.Note, want) {
			t.Errorf("note %q does not say %q", got.Note, want)
		}
	}
}

// A stated bound that the datasheet never gave is no comparison either, so it is no pass.
func TestAnItemWhoseRuleFoundOnlyUnstatedLimitsIsInconclusive(t *testing.T) {
	r := statedRule("abs-max", map[string]check.Outcome{"VIN": check.NoLimit})
	got := runOne(t, Item{ID: "1", Title: "abs max", Binding: Binding{Rule: "abs-max"}}, RunParams{}, r)
	if got.Outcome != Inconclusive {
		t.Fatalf("only no-limit verdicts: got %s, want inconclusive", got.Outcome)
	}
	if !strings.Contains(got.Note, "1 with no stated limit") {
		t.Errorf("note %q does not count the no-limit verdict", got.Note)
	}
}

// One judged subject is enough for a pass, the esd-clamp-not-tvs shape in the issue.
func TestOnePassAmongNotConsideredStillPasses(t *testing.T) {
	vs := map[string]check.Outcome{"VIN": check.Pass}
	for _, n := range []string{"A", "B", "C", "D", "E"} {
		vs[n] = check.NotConsidered
	}
	got := runOne(t, Item{ID: "1", Title: "esd", Binding: Binding{Rule: "esd-clamp-not-tvs"}}, RunParams{}, statedRule("esd-clamp-not-tvs", vs))
	if got.Outcome != Pass {
		t.Fatalf("one pass beside five not-considered: got %s (%s), want pass", got.Outcome, got.Note)
	}
}

// A rule that states its considered set and emits no verdict had nothing on the design to judge, so
// the design settles the item (agni issue 1974). This is crystal-load-caps on a board with no crystal.
func TestAStatedRuleWithNoSubjectIsComputedNA(t *testing.T) {
	empty := statedRule("crystal-load-caps", nil)
	got := runOne(t, Item{ID: "1", Title: "crystal", Binding: Binding{Rule: "crystal-load-caps"}}, RunParams{}, empty)
	if got.Outcome != ComputedNA {
		t.Fatalf("a stated rule with no subjects: got %s, want computed-n/a", got.Outcome)
	}
	if !strings.Contains(got.Note, "crystal-load-caps") || !strings.Contains(got.Note, "no subject") {
		t.Errorf("note %q does not name the rule and say it had no subject", got.Note)
	}
}

// An unconverted rule's silence says nothing about what it judged, so it keeps reading pass.
func TestAnUnconvertedSilentRuleKeepsReadingPass(t *testing.T) {
	quiet := &check.Rule{Name: "quiet", Severity: "error", Summary: "q", Eval: check.FailuresOnly(func(context.Context, check.Model) []check.Finding { return nil })}
	if got := runOne(t, Item{ID: "1", Title: "q", Binding: Binding{Rule: "quiet"}}, RunParams{}, quiet); got.Outcome != Pass {
		t.Errorf("an unconverted silent rule: got %s, want pass", got.Outcome)
	}
	stated := statedRule("stated", nil)
	stated.Tags = map[string]string{"group": "g"}
	quiet.Tags = map[string]string{"group": "g"}
	if got := runOne(t, Item{ID: "1", Title: "mixed", Binding: Binding{Tag: "group=g"}}, RunParams{}, stated, quiet); got.Outcome != Pass {
		t.Errorf("a stated rule with no subjects beside an unconverted one: got %s, want pass", got.Outcome)
	}
}

// A pin-subject fail on a part of the item's interface fails the item. Before agni issue 1974 the
// scope filter kept nets and parts only, so the pin finding dropped out and the item read pass.
func TestAScopedItemKeepsAPinOnItsOwnPart(t *testing.T) {
	r := &check.Rule{Name: "pin-rule", Severity: "error", Summary: "p", StatesConsideredSet: true,
		Eval: func(context.Context, check.Model) []check.Verdict {
			f := check.Finding{Subject: check.PinEntity("U1", "1"), Message: "bad pin"}
			return []check.Verdict{{Outcome: check.Fail, Subjects: []check.Entity{check.PinEntity("U1", "1")}, Witness: &check.Witness{Statement: "bad"}, Finding: &f}}
		}}
	it := Item{ID: "1", Title: "p", Binding: Binding{Rule: "pin-rule", Scope: ScopeBinding{Profiles: []string{"BUS"}}}}
	own := func(name string) map[string]bool {
		if name == "BUS" {
			return map[string]bool{"U1": true}
		}
		return nil
	}
	if got := runOne(t, it, RunParams{CompScope: own}, r); got.Outcome != Fail {
		t.Errorf("a pin fail on the interface's own part: got %s, want fail", got.Outcome)
	}
	byNet := func(name string) map[string]bool {
		if name == "BUS" {
			return map[string]bool{"SIG": true}
		}
		return nil
	}
	if got := runOne(t, it, RunParams{Scope: byNet}, r); got.Outcome != Fail {
		t.Errorf("a pin fail on the interface's own net: got %s, want fail", got.Outcome)
	}
	other := func(name string) map[string]bool {
		if name == "BUS" {
			return map[string]bool{"U9": true}
		}
		return nil
	}
	if got := runOne(t, it, RunParams{CompScope: other}, r); got.Outcome == Fail {
		t.Errorf("a pin fail on another interface's part failed the item")
	}
}

// An item that mixes a judged-nobody rule with an unconverted one cannot tell what the second one
// judged, so it keeps today's pass rather than guess.
func TestAnUnconvertedRuleBesideAJudgedNobodyRuleKeepsPass(t *testing.T) {
	stated := statedRule("stated", map[string]check.Outcome{"VIN": check.NotConsidered})
	stated.Tags = map[string]string{"group": "g"}
	quiet := &check.Rule{Name: "quiet", Severity: "error", Summary: "q", Tags: map[string]string{"group": "g"},
		Eval: check.FailuresOnly(func(context.Context, check.Model) []check.Finding { return nil })}
	got := runOne(t, Item{ID: "1", Title: "mixed", Binding: Binding{Tag: "group=g"}}, RunParams{}, stated, quiet)
	if got.Outcome != Pass {
		t.Fatalf("mixed converted and unconverted rules: got %s (%s), want pass", got.Outcome, got.Note)
	}
}

// A scoped item counts only the verdicts on its own interface. Another bus's pass must not lift an
// item whose own nets were all not-considered.
func TestAScopedItemCountsOnlyItsOwnVerdicts(t *testing.T) {
	r := statedRule("input-protection", map[string]check.Outcome{"VIN": check.NotConsidered, "OTHER": check.Pass})
	scope := func(name string) map[string]bool {
		if name == "PWR" {
			return map[string]bool{"VIN": true}
		}
		return nil
	}
	it := Item{ID: "1", Title: "ip", Binding: Binding{Rule: "input-protection", Scope: ScopeBinding{Profiles: []string{"PWR"}}}}
	got := runOne(t, it, RunParams{Scope: scope}, r)
	if got.Outcome != Inconclusive {
		t.Fatalf("scoped to a net that was not considered, beside another net's pass: got %s, want inconclusive", got.Outcome)
	}
	if !strings.Contains(got.Note, "1 not considered") {
		t.Errorf("note %q counted verdicts outside the scope", got.Note)
	}
}
