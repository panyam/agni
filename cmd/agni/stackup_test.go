package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

func runStackup(t *testing.T, args ...string) (string, error) {
	t.Helper()
	freshWorkspace(t)
	cmd := stackupCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestStackupPrintsTheStackTopToBottom(t *testing.T) {
	out, err := runStackup(t, "../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 15 {
		t.Fatalf("got %d lines, want a header, 12 rows, a blank and the total:\n%s", len(lines), out)
	}
	for i, want := range map[int]string{
		1:  "F.SilkS       silk        unknown",
		4:  "dielectric 1  dielectric  0.1 mm     PR1080    prepreg  3.96  0.02",
		7:  "dielectric 2  dielectric  1 mm       FR4       core     4.5   0.02",
		12: "B.SilkS       silk        unknown",
	} {
		if strings.TrimRight(lines[i], " ") != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
	if want := "The file states a board thickness of 1.6 mm. The layers sum to 1.546 mm."; lines[14] != want {
		t.Errorf("last line = %q, want %q", lines[14], want)
	}
}

func TestStackupJSONIsTheStackupMessage(t *testing.T) {
	out, err := runStackup(t, "--format", "json", "../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	var s geom.Stackup
	if err := protojson.Unmarshal([]byte(out), &s); err != nil {
		t.Fatalf("not a Stackup: %v\n%s", err, out)
	}
	if len(s.GetLayers()) != 12 || s.GetThickness() != 1_600_000 || s.GetLayers()[2].GetName() != "F.Cu" {
		t.Fatalf("Stackup = %v", &s)
	}
}

func TestStackupSaysWhenTheFileStatesNone(t *testing.T) {
	out, err := runStackup(t, "../../readers/kicad/testdata/board.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out) != "The board file states no stack." {
		t.Fatalf("out = %q", out)
	}
}

// stackupBoardWithTable copies the stackup fixture into a temporary folder with table beside it, as
// <board>.stackup.csv, and returns the board's path.
func stackupBoardWithTable(t *testing.T, table string) string {
	t.Helper()
	b, err := os.ReadFile("../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "board_stackup.kicad_pcb")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if table != "" {
		if err := os.WriteFile(path+".stackup.csv", []byte(table), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// A value the table beside the board supplied is marked, the file's own values are not, and a table
// value the file already states differently is reported with the file's standing (agni issue 2030).
func TestStackupMarksWhatTheTableSupplied(t *testing.T) {
	path := stackupBoardWithTable(t, "layer,kind,thickness_mm,material,epsilon_r,loss_tangent\n"+
		"F.SilkS,silk,0.01,,,\n"+
		"dielectric 3,dielectric,0.2,PR2116,4.1,0.02\n"+
		"In1.Cu,copper,0.035,,,\n")
	out, err := runStackup(t, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"F.SilkS       silk        0.01 mm*",
		"dielectric 3  dielectric  0.2 mm     PR2116*   prepreg  4.1*  0.02*",
		"A value marked * comes from board_stackup.kicad_pcb.stackup.csv, since the file left it empty.",
		"board_stackup.kicad_pcb.stackup.csv line 4 gives In1.Cu thickness as 0.035 mm. The board's file states 0.018 mm, and that value stands.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	// The file's own values carry no mark.
	if strings.Contains(out, "3.96*") || strings.Contains(out, "PR1080*") || strings.Contains(out, "0.018 mm*") {
		t.Errorf("a value the file states is marked supplied:\n%s", out)
	}
}

// --format csv writes the stack as a table with its gaps empty, and a table naming a layer the stack
// lacks fails the read with its line.
func TestStackupWritesATableToFillIn(t *testing.T) {
	out, err := runStackup(t, "--format", "csv", stackupBoardWithTable(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"layer,kind,thickness_mm,material,type,epsilon_r,loss_tangent\n",
		"F.SilkS,silk,,,,,\n",
		"dielectric 3,dielectric,0.2,,prepreg,,\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("csv lacks %q:\n%s", want, out)
		}
	}
	if _, err := runStackup(t, stackupBoardWithTable(t, "layer,epsilon_r\ndielectric 9,4.1\n")); err == nil || !strings.Contains(err.Error(), `line 2: the board's stack has no layer "dielectric 9"`) {
		t.Errorf("err = %v, want the misspelt layer refused", err)
	}
}
