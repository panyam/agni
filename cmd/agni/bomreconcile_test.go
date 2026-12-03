package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/encoding/protojson"
)

// examples/bom-reconcile reads its gateway's bom.csv through the project's bom_mapping, and agni
// check reports the one disagreement of each kind the BOM was written with (agni issue 373). The
// README's table lists the same four.
func TestTheBomExampleReportsEachDisagreement(t *testing.T) {
	got := bomFindings(t, filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway"))
	want := []string{
		"bom-designator-twice: U3 is ordered by 2 BOM lines (bom.csv:13, bom.csv:16)",
		"bom-line-not-on-board: bom.csv:9 orders R4, which is not on the board",
		"bom-part-not-ordered: U5 is on the board and no BOM line orders it",
		"bom-quantity-mismatch: bom.csv:5 orders 3 for 2 designators (C5, C6)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The same project with `bom: bom.xlsx` reads the example's spreadsheet twin, and reports the same
// four disagreements at the same rows of the sheet (agni issue 2106).
func TestTheBomExampleReadsItsXlsxTwin(t *testing.T) {
	src := filepath.Join("..", "..", "examples", "bom-reconcile")
	dst := t.TempDir()
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	dy := filepath.Join(dst, "boards", "gateway", "design.yaml")
	y, err := os.ReadFile(dy)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(y), "bom: bom.csv") {
		t.Fatalf("design.yaml names no bom.csv:\n%s", y)
	}
	if err := os.WriteFile(dy, []byte(strings.Replace(string(y), "bom: bom.csv", "bom: bom.xlsx", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	got := bomFindings(t, filepath.Join(dst, "boards", "gateway"))
	want := []string{
		"bom-designator-twice: U3 is ordered by 2 BOM lines (bom.xlsx:13, bom.xlsx:16)",
		"bom-line-not-on-board: bom.xlsx:9 orders R4, which is not on the board",
		"bom-part-not-ordered: U5 is on the board and no BOM line orders it",
		"bom-quantity-mismatch: bom.xlsx:5 orders 3 for 2 designators (C5, C6)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// bomFindings runs the four bom-* rules on a design folder and returns each finding as
// "rule: message", sorted.
func bomFindings(t *testing.T, dir string) []string {
	t.Helper()
	var resp webapi.CheckDesignResponse
	out := runCheck(t, "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice", dir)
	if err := protojson.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range resp.GetFindings() {
		got = append(got, f.GetRule()+": "+f.GetMessage())
	}
	slices.Sort(got)
	return got
}
