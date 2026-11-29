package review

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
)

func runOneItem(t *testing.T, cat *check.Catalog, conventions []string, rule string) ItemResult {
	t.Helper()
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "1", Title: "item", Binding: Binding{Rule: rule}},
	}}}}
	return runBackground(RunParams{
		Model: check.NewModel(&ir.Design{}), Catalog: cat, Manifest: man, Design: "d",
		Conventions: conventions,
	}).Areas[0].Items[0]
}

// A checklist item bound to house/signal-net-naming on a run with no convention used to read
// not-automated, the word for a rule nobody wrote (agni issue 159).
func TestNeedsConfigWhenNoConventionLoaded(t *testing.T) {
	r := runOneItem(t, check.DefaultCatalog(), nil, "house/signal-net-naming")
	if r.Outcome != NeedsConfig {
		t.Fatalf("convention-bound item, no convention loaded: want needs-config, got %s", r.Outcome)
	}
	if !strings.Contains(r.Note, "house") || !strings.Contains(r.Note, "--conventions") {
		t.Errorf("note must name the missing convention and the flag, got %q", r.Note)
	}
}

// With a different convention loaded, the item is not waiting on config. The run has a convention,
// and it supplies no rule by that name, so nothing checks the item.
func TestConventionMismatchStaysNotAutomated(t *testing.T) {
	cat, err := check.DefaultCatalog().With(check.NewSource("gateway", []*check.Rule{
		{Name: "signal-net-naming", Severity: "warning", Eval: func(context.Context, check.Model) []check.Verdict { return nil }},
	}))
	if err != nil {
		t.Fatal(err)
	}
	r := runOneItem(t, cat, []string{"gateway"}, "house/signal-net-naming")
	if r.Outcome != NotAutomated {
		t.Fatalf("convention house wanted, gateway loaded: want not-automated, got %s", r.Outcome)
	}
	if !strings.Contains(r.Note, "gateway") {
		t.Errorf("note must name the loaded convention, got %q", r.Note)
	}
}

// A namespace the catalog already uses belongs to a shipped source. A missing rule under it is a
// typo or an unshipped rule, and reading it as needs-config would count it as covered.
func TestShippedNamespaceTypoStaysNotAutomated(t *testing.T) {
	for _, rule := range []string{"profile/no-such-requirement", "not-a-real-rule"} {
		if got := runOneItem(t, check.DefaultCatalog(), nil, rule).Outcome; got != NotAutomated {
			t.Errorf("%s: want not-automated, got %s", rule, got)
		}
	}
}

// intent/ keeps its own outcome, since the intent compiler owns that namespace.
func TestIntentNamespaceIsNotAConvention(t *testing.T) {
	if got := runOneItem(t, check.DefaultCatalog(), nil, "intent/module-missing").Outcome; got != NeedsDesignIntent {
		t.Errorf("intent-bound item: want needs-design-intent, got %s", got)
	}
}

func TestNeedsConfigIsCoveredAndUnanswered(t *testing.T) {
	tl := TallyOf(NeedsConfig, Pass)
	if tl.NeedsConfig != 1 || tl.Covered() != 2 || tl.Answered() != 1 {
		t.Errorf("tally = needs-config:%d covered:%d answered:%d, want 1/2/1", tl.NeedsConfig, tl.Covered(), tl.Answered())
	}
	if !blockedOutcome(NeedsConfig) {
		t.Error("needs-config never reached a verdict, so it must count as blocked")
	}
}
