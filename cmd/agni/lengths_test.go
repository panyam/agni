package main

import (
	"bytes"
	"os"
	"path/filepath"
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
	want := "net,length_mm,vias,layers,through,chain,chain_length_mm,chain_vias,skew_mm,delay_ps,barrel_mm,chain_barrel_mm\n" +
		"BOTTOM,30.000,0,B.Cu 30.000,,BOTTOM,30.000,0,9.000,,0.000,0.000\n" +
		"TOP,21.000,1,F.Cu 21.000,,TOP,21.000,1,0.000,126.9,1.491,1.491\n"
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
	if !strings.HasSuffix(strings.TrimSpace(bare), ",,,0.000,0.000") {
		t.Fatalf("BOTTOM with no table = %q, want no skew and no delay", bare)
	}
	filled, err := runLengths(t, "--format", "csv", "--net", "BOTTOM", stackupBoardWithTable(t, "layer,epsilon_r\ndielectric 3,4.1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "BOTTOM,30.000,0,B.Cu 30.000,,BOTTOM,30.000,0,,178.8,0.000,0.000\n"; !strings.HasSuffix(filled, want) {
		t.Errorf("BOTTOM with a table = %q, want it ending %q", filled, want)
	}
}

// A via's barrel spans the stack between its layers, half of each end copper and every row between.
// TOP's through via spans 1.491 mm. INNER's blind via spans 0.2465 mm and its buried via 1.018 mm. A
// stack row with no thickness leaves the barrel blank, and the text output says so (agni issue 2061).
func TestLengthsAddsTheViaBarrelFromTheStack(t *testing.T) {
	out, err := runLengths(t, "--format", "csv", "--net", "TOP", "--net", "INNER", "../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"TOP,21.000,1,F.Cu 21.000,,TOP,21.000,1,,126.9,1.491,1.491\n", ",2,In1.Cu 30.000,,INNER,30.000,2,,207.5,1.264,1.264\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("csv =\n%s\nwant a row with %q", out, want)
		}
	}
	b, err := os.ReadFile("../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	gap := strings.Replace(string(b), "(thickness 1.0)", "", 1)
	if gap == string(b) {
		t.Fatal("the fixture no longer states dielectric 2's thickness, so this test proves nothing")
	}
	path := filepath.Join(t.TempDir(), "gap.kicad_pcb")
	if err := os.WriteFile(path, []byte(gap), 0o600); err != nil {
		t.Fatal(err)
	}
	text, err := runLengths(t, "--net", "TOP", path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "BARREL") || !strings.Contains(text, "unknown") {
		t.Errorf("text with a gap in TOP's via span =\n%s\nwant a BARREL column reading unknown", text)
	}
}

// --pair measures each named net's differential partner too, from either half, and says which named
// net has none (agni issue 2061).
func TestLengthsPairAddsTheDiffPartner(t *testing.T) {
	b, err := os.ReadFile("../../readers/kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	pair := strings.ReplaceAll(strings.ReplaceAll(string(b), `"TOP"`, `"USB_P"`), `"BOTTOM"`, `"USB_N"`)
	path := filepath.Join(t.TempDir(), "pair.kicad_pcb")
	if err := os.WriteFile(path, []byte(pair), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runLengths(t, "--format", "csv", "--net", "USB_N", "--net", "INNER", "--pair", "--ref", "USB_N", path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var nets []string
	for _, l := range lines[1:] {
		nets = append(nets, strings.SplitN(l, ",", 2)[0])
	}
	if want := []string{"INNER", "USB_N", "USB_P"}; strings.Join(nets, " ") != strings.Join(want, " ") {
		t.Errorf("nets = %v, want %v with USB_N's partner added", nets, want)
	}
	if !strings.Contains(out, "USB_P,21.000,1,F.Cu 21.000,,USB_P,21.000,1,'-9.000,") {
		t.Errorf("csv =\n%s\nwant USB_P's skew against USB_N, quoted by the csv formula guard", out)
	}
	text, err := runLengths(t, "--net", "INNER", "--pair", path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "INNER has no differential partner.") {
		t.Errorf("text =\n%s\nwant a note that INNER has no partner", text)
	}
}
