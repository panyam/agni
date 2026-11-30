package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const lintDesign = "../../examples/common/boards/probe-coverage.edn"

// TestQueryWarnsOfAMissingDisequality holds agni query to printing jaala's lint on stderr, and in
// --format json's warnings, when two atoms may bind one value (agni issue 1963). The answer on stdout
// does not change, and the same query with the disequality prints no warning.
func TestQueryWarnsOfAMissingDisequality(t *testing.T) {
	freshWorkspace(t)
	bad := `pair(?r) :- component.net(?r, ?a), component.net(?r, ?b); pair(?r) => ?r`
	good := `pair(?r) :- component.net(?r, ?a), component.net(?r, ?b), ?a != ?b; pair(?r) => ?r`

	_, errOut := runRootSplit(t, "query", lintDesign, bad, "--format", "csv")
	if !strings.Contains(errOut, "warning: ") || !strings.Contains(errOut, "?a and ?b may bind the same value") {
		t.Errorf("no lint warning on stderr:\n%s", errOut)
	}
	out, _ := runRootSplit(t, "query", lintDesign, bad, "--format", "json")
	var msg struct {
		Warnings []struct{ Rule, Message string } `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(out), &msg); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if len(msg.Warnings) != 1 || !strings.HasPrefix(msg.Warnings[0].Rule, "pair(?r) :- ") {
		t.Errorf("json warnings = %+v, want one naming the pair rule", msg.Warnings)
	}

	_, errOut = runRootSplit(t, "query", lintDesign, good, "--format", "csv")
	if strings.Contains(errOut, "warning: ") {
		t.Errorf("a query with the disequality printed a warning:\n%s", errOut)
	}
}

// TestQueryWarnsOfALibraryModulesMissingDisequality holds the same lint over a project library sent
// with --lib (agni issue 1963). The warning names the module's file, so the author knows which to fix.
func TestQueryWarnsOfALibraryModulesMissingDisequality(t *testing.T) {
	freshWorkspace(t)
	lib := t.TempDir()
	mod := "two_nets(?r: component) :- component.net(?r, ?a), component.net(?r, ?b);\n"
	if err := os.WriteFile(filepath.Join(lib, "house.dl"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	_, errOut := runRootSplit(t, "query", lintDesign, `house.two_nets(?r) => ?r`, "--lib", lib, "--format", "csv")
	if !strings.Contains(errOut, "warning: ") || !strings.Contains(errOut, "house.dl") {
		t.Errorf("no lint warning naming house.dl on stderr:\n%s", errOut)
	}
}
