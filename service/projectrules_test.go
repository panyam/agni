package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/stdlib/rulefiles"
)

func projectRule(t *testing.T, match string) rulefiles.Def {
	t.Helper()
	d, err := rulefiles.Parse([]byte("name: rail-check\nkind: net\nsubject: n\nmessage: '{n}'\nmatch: '"+match+"'\n"), "rules/rail-check.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// A project's rule joins the catalog under the project's name, and one that does not compile fails
// the run naming its file, rather than leaving the project's check quietly missing (agni issue 1713).
func TestOverlayCatalogCompilesAProjectsRules(t *testing.T) {
	base := check.CatalogWith()
	o := Overlay{Rules: []ProjectRules{{Source: "house", Defs: []rulefiles.Def{projectRule(t, "net.rail(?n) => ?n")}}}}
	cat, err := o.Catalog(base)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range cat.Rules() {
		if r.Name == "house/rail-check" {
			found = true
		}
	}
	if !found {
		t.Error("the catalog has no house/rail-check")
	}

	bad := Overlay{Rules: []ProjectRules{{Source: "house", Defs: []rulefiles.Def{projectRule(t, "net.railz(?n) => ?n")}}}}
	if _, err := bad.Catalog(base); !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "rules/rail-check.yaml") {
		t.Errorf("Catalog = %v, want an invalid-argument error naming the file", err)
	}
	if bad.isZero() {
		t.Error("an overlay carrying only rules reads as contributing nothing")
	}
}
