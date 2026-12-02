package main

import (
	"bytes"
	"strings"
	"testing"
)

func runLengths(t *testing.T, args ...string) (string, error) {
	t.Helper()
	freshWorkspace(t)
	cmd := lengthsCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

// The fixture routes TOP 21 mm on F.Cu with one via, over 0.1 mm of er 3.96, and BOTTOM 30 mm on B.Cu
// over a dielectric with no er. So TOP has a delay, 6.04 ps/mm for its 0.5 mm track, and BOTTOM
// has none (agni issue 2028).
func TestLengthsMeasuresEachNetAgainstTheReference(t *testing.T) {
	out, err := runLengths(t, "--format", "csv", "--net", "top", "--net", "b*", "--ref", "top",
		"../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	want := "net,length_mm,vias,layers,through,chain,chain_length_mm,chain_vias,skew_mm,delay_ps\n" +
		"BOTTOM,30.000,0,B.Cu 30.000,,BOTTOM,30.000,0,9.000,\n" +
		"TOP,21.000,1,F.Cu 21.000,,TOP,21.000,1,0.000,126.9\n"
	if out != want {
		t.Errorf("csv =\n%s\nwant\n%s", out, want)
	}
}

// A pattern that names nothing is reported, and a request that measures nothing fails.
func TestLengthsReportsAPatternThatNamesNothing(t *testing.T) {
	out, err := runLengths(t, "--net", "TOP", "--net", "NOPE*", "../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "NOPE* names no net.") {
		t.Errorf("output does not report the unmatched pattern:\n%s", out)
	}
	if _, err := runLengths(t, "--net", "NOPE", "../../readers/kicad/testdata/board_stackup.kicad_pcb"); err == nil || !strings.Contains(err.Error(), "no net matches NOPE") {
		t.Errorf("err = %v, want no net matches NOPE", err)
	}
}

// BOTTOM's dielectric has no er in the file, so its delay is blank until a stackup table beside the
// board supplies one (agni issue 2030).
func TestLengthsDelayUsesTheSuppliedStack(t *testing.T) {
	bare, err := runLengths(t, "--format", "csv", "--net", "BOTTOM", stackupBoardWithTable(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(strings.TrimSpace(bare), ",,") {
		t.Fatalf("BOTTOM with no table = %q, want no skew and no delay", bare)
	}
	filled, err := runLengths(t, "--format", "csv", "--net", "BOTTOM", stackupBoardWithTable(t, "layer,epsilon_r\ndielectric 3,4.1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "BOTTOM,30.000,0,B.Cu 30.000,,BOTTOM,30.000,0,,178.8\n"; !strings.HasSuffix(filled, want) {
		t.Errorf("BOTTOM with a table = %q, want it ending %q", filled, want)
	}
}
