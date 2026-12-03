package main

import (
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
	var resp webapi.CheckDesignResponse
	out := runCheck(t, "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice", filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway"))
	if err := protojson.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range resp.GetFindings() {
		got = append(got, f.GetRule()+": "+f.GetMessage())
	}
	slices.Sort(got)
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
