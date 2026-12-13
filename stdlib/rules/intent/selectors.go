package intent

import (
	"context"
	"sort"
	"strings"

	"github.com/panyam/agni/core/check"
)

// selectorUnmatchedRule decides each nets row that finds its net by a selector (agni 2416). A row
// whose selector finds a net passes, and its witness says which net. A row whose selector finds none
// fails. That is a finding of its own, since the row's claims land nowhere, and it never reads as a
// voltage that disagrees.
func selectorUnmatchedRule(d Declaration) *check.Rule {
	return &check.Rule{
		Name:                RuleSelectorUnmatched,
		Severity:            "warning",
		Summary:             "a design intent row's selector finds no net",
		Detail:              intentDoc(RuleSelectorUnmatched),
		Impact:              "the row's declarations land on no net, so nothing compares the design against them",
		Remedy:              intentRemedy(RuleSelectorUnmatched),
		Reads:               []string{"pin.name", "pin.net"},
		Tags:                intentTags(),
		Eval:                func(ctx context.Context, m check.Model) []check.Verdict { return selectorVerdicts(m, d) },
		StatesConsideredSet: true,
	}
}

// selectorVerdicts gives one verdict per selector row. Its subject is the pin the selector names, so
// an unmatched row still names something a reader can look for.
func selectorVerdicts(m check.Model, d Declaration) []check.Verdict {
	keys := make([]string, 0, len(d.Selectors))
	for k := range d.Selectors {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []check.Verdict
	for _, key := range keys {
		ref, pin, _ := strings.Cut(d.Selectors[key], ".")
		subject := check.Entity{Kind: check.KindPin, Ref: ref, Pin: pin}
		n, why := m.IntentNet(key)
		v := check.Verdict{Subjects: []check.Entity{subject}}
		if n != nil {
			v.Outcome = check.Pass
			v.Witness = &check.Witness{Statement: "row " + key + " finds " + n.GetName() + ", " + why}
		} else {
			v.Outcome = check.Fail
			v.Witness = &check.Witness{Statement: "row " + key + ": " + why}
			v.Finding = &check.Finding{Subject: subject, Message: "intent row " + key + " selects " + d.Selectors[key] + ", and " + why}
		}
		out = append(out, v)
	}
	return out
}
