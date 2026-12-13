package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The example project's rail-volts assignment reads PMIC_IO_1V8's three parts through agni query,
// each a claim with the assignment as its producer (agni 2412). The default pack's voltage assignment
// reads the same 1.8 V, and the two claims stay apart.
func TestAProjectAssignmentSetsKeysFromNamedGroups(t *testing.T) {
	out, err := runAgni(t, "query", "../../examples/properties-project/boards/rev-1/rev-1.tel",
		`net.property("PMIC_IO_1V8", ?k, ?v, ?s, ?p) => ?k, ?v, ?p`, "--format", "csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"domain,PMIC,assign:rail-volts", "type,IO,assign:rail-volts", "volts,1.8,assign:rail-volts", "volts,1.8,assign:voltage"} {
		if !strings.Contains(out, want) {
			t.Errorf("PMIC_IO_1V8 has no %q row:\n%s", want, out)
		}
	}
}

// The example project's elephant assignment selects MY_HAPPY_ELEPHANT by name_is and states its
// properties by hand, since its name carries none of them.
func TestANameIsAssignmentStatesPropertiesByHand(t *testing.T) {
	out, err := runAgni(t, "query", "../../examples/properties-project/boards/rev-1/rev-1.tel",
		`net.property("MY_HAPPY_ELEPHANT", ?k, ?v, ?s, ?p) => ?k, ?v, ?p`, "--format", "csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"role,rail,assign:elephant", "domain,power,assign:elephant", "type,IO,assign:elephant", "volts,8.2,assign:elephant"} {
		if !strings.Contains(out, want) {
			t.Errorf("MY_HAPPY_ELEPHANT has no %q row:\n%s", want, out)
		}
	}
}

// overlapProject copies the example project and appends exercise step 4's rail-prefix assignment,
// with any extra lines after it.
func overlapProject(t *testing.T, extra string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "examples", "properties-project"))); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(root, "project.yaml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString("      - name: rail-prefix\n        match: ['^[0-9]+V[0-9]*_']\n        sets: {role: rail}\n" + extra); err != nil {
		t.Fatal(err)
	}
	return root
}

// agni lexicon --net shows both sides of an unresolved overlap, each marked with the other (agni
// 2415), and the claims the pack's feedback beat.
func TestLexiconNetMarksTheOverlapPair(t *testing.T) {
	root := overlapProject(t, "")
	out, err := runAgni(t, "lexicon", filepath.Join(root, "boards", "rev-1"), "--net", "3V3_FB")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"conflicts with assign:rail-prefix", "conflicts with assign:feedback", "beaten by assign:feedback", "no roles"} {
		if !strings.Contains(out, want) {
			t.Errorf("agni lexicon --net 3V3_FB says nothing like %q:\n%s", want, out)
		}
	}
}
