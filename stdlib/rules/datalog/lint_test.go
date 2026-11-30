package datalog

import (
	"testing"

	"github.com/panyam/agni/core/query"
)

// TestShippedDatalogRulesLintClean holds every datalog rule this package declares, registered and
// twin alike, to jaala's lint (agni issue 1963).
func TestShippedDatalogRulesLintClean(t *testing.T) {
	qs := Queries()
	if len(qs) < 3 {
		t.Fatalf("read %d datalog rules; want at least 3", len(qs))
	}
	for _, fq := range qs {
		for _, w := range query.Lint(fq.Query) {
			t.Errorf("%s: %s", fq.Rule.Name, w.Message)
		}
	}
}
