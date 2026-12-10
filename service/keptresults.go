package service

import (
	"context"
	"sort"
	"sync"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/core/timing"
)

// ruleResults holds what each rule returned on one kept model (agni issue 390). A check may ask for a
// rule that already ran on that model, and then it answers from the stored results rather than
// evaluating the rule again. Rule evaluation is most of a check's time, 9.4 of 9.9 seconds on the
// largest fetched board.
//
// ruleResults lives on the model's cache entry, and the entry makes it safe. The entry is keyed on
// the design's tiers and the overlay's identity. Every hit checks it against every file its read
// touched. So an edit to the netlist, the board, a sub-sheet or a symbol library reaches a different
// entry with nothing stored on it, and so does a different convention. Some entries cannot be kept,
// such as one whose overlay does not identify or whose corpus is fetched over the network. Such an
// entry stores nothing.
type ruleResults struct {
	mu    sync.Mutex
	rules map[ruleKey]ruleRun
}

// ruleKey names a rule within the catalog it was composed into. The service's base catalog and the
// overlay determine the composed catalog. The overlay is already in the entry's key. So a second
// service sharing the cache could change only the base catalog.
type ruleKey struct {
	base *check.Catalog
	name string
}

// ruleRun is one rule's findings and verdicts, each in the order check.RunAll returns them.
type ruleRun struct {
	findings []check.Finding
	verdicts []check.Verdict
}

// runKept is check.RunAll over rules. A rule this model has already run answers from that run's
// results, and only the rest are evaluated. runKept answers exactly as check.RunAll does over the
// same rules. Findings and verdicts are sorted by rule, and within a rule they keep RunAll's order.
// That order does not depend on which other rules ran beside it.
//
// A run stopped by its context stores nothing, and nor does a run whose part reads failed. Under a
// work budget, a rule that came back inconclusive is not stored. The budget may be what stopped it, and a request with a larger budget
// is owed the real answer. Its results still answer this request.
//
// A run under a subject scope answers a kept rule by narrowing its whole run to the scope (agni
// issue 897). It evaluates the rest under the scope without storing them, since a scoped answer is
// not the rule's answer for the design.
func (b *builtModel) runKept(ctx context.Context, base *check.Catalog, rules []*check.Rule) ([]check.Finding, []check.Verdict, error) {
	if scope := check.SubjectScope(ctx); scope != nil {
		return b.runScoped(ctx, scope, base, rules)
	}
	if !b.kept {
		timing.Cached(ctx, "results", "uncached")
		return check.RunAll(ctx, b.model, rules)
	}
	have := make(map[string]ruleRun, len(rules))
	var missing []*check.Rule
	b.results.mu.Lock()
	for _, r := range rules {
		if run, ok := b.results.rules[ruleKey{base, r.Name}]; ok {
			have[r.Name] = run
		} else {
			missing = append(missing, r)
		}
	}
	b.results.mu.Unlock()

	if len(missing) == 0 {
		timing.Cached(ctx, "results", "memory")
	} else {
		timing.Cached(ctx, "results", "built")
		fs, vs, err := check.RunAll(ctx, b.model, missing)
		if err != nil {
			return nil, nil, err
		}
		ran := make(map[string]ruleRun, len(missing))
		for _, f := range fs {
			run := ran[f.Rule]
			run.findings = append(run.findings, f)
			ran[f.Rule] = run
		}
		for _, v := range vs {
			run := ran[v.Rule]
			run.verdicts = append(run.verdicts, v)
			ran[v.Rule] = run
		}
		budgeted := query.BudgetOf(ctx) > 0
		// A run that failed to read a part answered what it could read, which is no rule's answer for
		// the design, so it stores nothing (agni issue 2302).
		failed := partRunOf(ctx) != nil && partRunOf(ctx).readFailed()
		b.results.mu.Lock()
		if b.results.rules == nil {
			b.results.rules = map[ruleKey]ruleRun{}
		}
		for _, r := range missing {
			run := ran[r.Name]
			have[r.Name] = run
			if (budgeted && run.inconclusive()) || failed {
				continue
			}
			b.results.rules[ruleKey{base, r.Name}] = run
		}
		b.results.mu.Unlock()
	}

	return joinRuns(have)
}

// runScoped is runKept under a scope. Kept rules are narrowed to the scope, the others are evaluated
// under it, and the two are joined in check.RunAll's order.
func (b *builtModel) runScoped(ctx context.Context, scope *check.Scope, base *check.Catalog, rules []*check.Rule) ([]check.Finding, []check.Verdict, error) {
	have := map[string]ruleRun{}
	var missing []*check.Rule
	if b.kept {
		b.results.mu.Lock()
		for _, r := range rules {
			if run, ok := b.results.rules[ruleKey{base, r.Name}]; ok {
				fs, vs := scope.Results(run.findings, run.verdicts)
				have[r.Name] = ruleRun{findings: fs, verdicts: vs}
			} else {
				missing = append(missing, r)
			}
		}
		b.results.mu.Unlock()
	} else {
		missing = rules
	}
	switch {
	case !b.kept:
		timing.Cached(ctx, "results", "uncached")
	case len(missing) == 0:
		timing.Cached(ctx, "results", "memory")
	default:
		timing.Cached(ctx, "results", "scoped")
	}
	if len(missing) > 0 {
		fs, vs, err := check.RunAll(ctx, b.model, missing)
		if err != nil {
			return nil, nil, err
		}
		for _, r := range missing {
			have[r.Name] = ruleRun{}
		}
		for _, f := range fs {
			run := have[f.Rule]
			run.findings = append(run.findings, f)
			have[f.Rule] = run
		}
		for _, v := range vs {
			run := have[v.Rule]
			run.verdicts = append(run.verdicts, v)
			have[v.Rule] = run
		}
	}
	return joinRuns(have)
}

// joinRuns lays per-rule results out in check.RunAll's order, by rule name and within a rule as that
// rule's run left them.
func joinRuns(have map[string]ruleRun) ([]check.Finding, []check.Verdict, error) {
	names := make([]string, 0, len(have))
	for n := range have {
		names = append(names, n)
	}
	sort.Strings(names)
	var fs []check.Finding
	var vs []check.Verdict
	for _, n := range names {
		fs = append(fs, have[n].findings...)
		vs = append(vs, have[n].verdicts...)
	}
	return fs, vs, nil
}

func (r ruleRun) inconclusive() bool {
	for _, f := range r.findings {
		if f.Inconclusive {
			return true
		}
	}
	for _, v := range r.verdicts {
		if v.Outcome == check.Inconclusive {
			return true
		}
	}
	return false
}
