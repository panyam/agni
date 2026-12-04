package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/encoding/protojson"
)

// boardProjectDesign writes a design whose entry is the tutorial gateway's EDIF netlist and whose
// declared companion is its KiCad board, the shape agni issue 1107 names. pro is the board's
// gateway.kicad_pro, and an empty pro writes none.
func boardProjectDesign(t *testing.T, pro string) string {
	t.Helper()
	src := filepath.Join("..", "..", "examples", "tutorial-project", "boards", "gateway")
	dir := t.TempDir()
	for _, f := range []string{"gateway.edn", "gateway.kicad_pcb"} {
		b, err := os.ReadFile(filepath.Join(src, f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{"design.yaml": "name: gateway\nentry: gateway.edn\ncompanions: [gateway.kicad_pcb]\n"}
	if pro != "" {
		files["gateway.kicad_pro"] = pro
	}
	for f, body := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// clearanceFindings runs copper-clearance on dir and returns each finding's message.
func clearanceFindings(t *testing.T, dir string) []string {
	t.Helper()
	var resp webapi.CheckDesignResponse
	out := runCheck(t, "--format", "json", "--rule", "copper-clearance", dir)
	if err := protojson.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range resp.GetFindings() {
		got = append(got, f.GetMessage())
	}
	return got
}

// A design whose entry is EDIF checks its copper against the minimum its KiCad board's project
// declares, as KiCad's own DRC does (agni issue 1107). With no project, the same board is held to the
// fixed floor, and the tutorial plants nine pairs under it.
func TestAnEdifDesignChecksCopperAgainstItsBoardProject(t *testing.T) {
	floor := clearanceFindings(t, boardProjectDesign(t, ""))
	if len(floor) != 9 {
		t.Fatalf("with no project, %d copper-clearance findings; want the tutorial's 9:\n%s", len(floor), strings.Join(floor, "\n"))
	}
	for _, m := range floor {
		if !strings.Contains(m, "0.127mm fabrication floor") {
			t.Errorf("with no project, a finding not held to the floor: %s", m)
		}
	}

	declared := clearanceFindings(t, boardProjectDesign(t, `{"board": {"design_settings": {"rules": {"min_clearance": 0.1}}}}`))
	if len(declared) == 0 || len(declared) >= len(floor) {
		t.Fatalf("under a declared 0.1mm minimum, %d findings; want some of the %d, and fewer:\n%s", len(declared), len(floor), strings.Join(declared, "\n"))
	}
	for _, m := range declared {
		if !strings.Contains(m, "0.1mm minimum the board declares") {
			t.Errorf("a finding not held to the board's declared minimum: %s", m)
		}
	}

	if loose := clearanceFindings(t, boardProjectDesign(t, `{"board": {"design_settings": {"rules": {"min_clearance": 0.05}}}}`)); len(loose) != 0 {
		t.Errorf("under a declared 0.05mm minimum, %d findings; want none, since every planted gap is at least 0.05mm:\n%s", len(loose), strings.Join(loose, "\n"))
	}
}

// The board's project also assigns net classes, and a query of the EDIF design sees them (agni issue
// 1107).
func TestAnEdifDesignTakesItsBoardProjectsNetClasses(t *testing.T) {
	dir := boardProjectDesign(t, `{"net_settings": {"classes": [{"name": "Default"}, {"name": "CAN", "clearance": 0.2}], "netclass_patterns": [{"netclass": "CAN", "pattern": "CAN1_*"}]}}`)
	out, err := runAgni(t, "query", dir, `net.netclass(?n, "CAN") => ?n`, "--format", "csv")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, line := range strings.Fields(out) {
		got = append(got, strings.SplitN(line, ",", 2)[0])
	}
	want := []string{"n", "CAN1_CANH", "CAN1_CANL", "CAN1_RXD", "CAN1_TXD"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("nets in class CAN = %v; want %v", got, want)
	}
}
