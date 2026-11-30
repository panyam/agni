package lib

import (
	"testing"

	"github.com/panyam/agni/core/query"
)

// TestShippedModulesLintClean holds every shipped library module to jaala's lint (agni issue 1963),
// so a member cannot ship two atoms that may bind one value with nothing comparing them.
func TestShippedModulesLintClean(t *testing.T) {
	mods := Modules()
	if len(mods) < 2 {
		t.Fatalf("read %d library modules; want at least component and net", len(mods))
	}
	for _, m := range mods {
		ws, err := query.LintModule(m.Text)
		if err != nil {
			t.Errorf("%s: %v", m.File, err)
		}
		for _, w := range ws {
			t.Errorf("%s: %s", m.File, w.Message)
		}
	}
}

// TestLintModuleFindsAMissingDisequality is the positive control for the guard above. A member
// written the way the shipped ones are, with a typed head, still gets its warning.
func TestLintModuleFindsAMissingDisequality(t *testing.T) {
	ws, err := query.LintModule(`two_nets(?r: component) :- component.net(?r, ?a), component.net(?r, ?b);`)
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 1 {
		t.Fatalf("got %d warnings, want 1: %+v", len(ws), ws)
	}
	ok, err := query.LintModule(`two_nets(?r: component) :- component.net(?r, ?a), component.net(?r, ?b), ?a != ?b;`)
	if err != nil || len(ok) != 0 {
		t.Fatalf("a member with the disequality got %+v, %v", ok, err)
	}
}
