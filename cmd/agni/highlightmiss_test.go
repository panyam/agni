package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// twoSheetGeom draws /SCL on the root sheet and /Power/EN on a second one.
func twoSheetGeom() (*geom.SchematicGeometry, *geom.SheetGeometry, *geom.SheetGeometry) {
	g, root := oneSheetGeom()
	wire := func(net string) *geom.WireGeometry {
		return &geom.WireGeometry{Net: net, Polylines: []*geom.Polyline{{Points: []*geom.Point{{X: 0, Y: 0}, {X: 100, Y: 0}}}}}
	}
	root.Wires = []*geom.WireGeometry{wire("/SCL")}
	power := &geom.SheetGeometry{Id: "s1", Name: "Power", Wires: []*geom.WireGeometry{wire("/Power/EN")}}
	g.Sheets = append(g.Sheets, power)
	return g, root, power
}

func TestAHighlightNoSheetDrawsIsRefusedWithTheNearestNames(t *testing.T) {
	g, root, _ := twoSheetGeom()
	specs, err := parseHighlightSpecs([]string{"net=SCL"})
	if err != nil {
		t.Fatal(err)
	}
	var warn bytes.Buffer
	err = checkHighlights(&warn, g, root, specs, []string{"net=SCL"})
	if err == nil || !strings.Contains(err.Error(), "--highlight net=SCL matches nothing the design draws; did you mean /SCL?") {
		t.Errorf("want a refusal offering /SCL, got %v", err)
	}
}

func TestAHighlightAnotherSheetDrawsWarnsAndRenders(t *testing.T) {
	g, root, _ := twoSheetGeom()
	raw := []string{"net=/Power/EN", "net=/SCL"}
	specs, err := parseHighlightSpecs(raw)
	if err != nil {
		t.Fatal(err)
	}
	var warn bytes.Buffer
	if err := checkHighlights(&warn, g, root, specs, raw); err != nil {
		t.Fatalf("a net drawn on another sheet is refused: %v", err)
	}
	if want := `--highlight net=/Power/EN draws nothing on sheet "S0"; it is drawn on sheet "Power"`; !strings.Contains(warn.String(), want) {
		t.Errorf("warning %q, want it to say %q", warn.String(), want)
	}
	if strings.Contains(warn.String(), "/SCL") {
		t.Errorf("a highlight this sheet draws is warned about: %q", warn.String())
	}
	var out bytes.Buffer
	note, err := renderGeometry(&out, g, root, "svg", specs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(note, ", 1 of 2 highlight(s)") {
		t.Errorf("note %q, want it to count the one highlight drawn of two", note)
	}
}

func TestRankNamesPutsALastSegmentMatchFirst(t *testing.T) {
	names := map[string]bool{"/SCL": true, "/Power/SCL": true, "/SCLK": true, "/SDA": true, "SCK": true, "SCL1": true, "/VBUS": true}
	got := rankNames("scl", names)
	want := []string{"/Power/SCL", "/SCL", "SCL1", "/SCLK", "SCK"}
	if !slices.Equal(got, want) {
		t.Errorf("rankNames(scl) = %v, want %v", got, want)
	}
}

// The ticket's own case, through the command: the showcase's SCL is /SCL.
func TestRenderRefusesTheShowcasesUnscopedSCL(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.svg")
	cmd := rootCmd()
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"render", "testdata/conformance/showcase.fires.kicad_sch", "--highlight", "net=SCL", "-o", out})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "did you mean /SCL?") {
		t.Fatalf("want a refusal offering /SCL, got %v (stderr %q)", err, stderr.String())
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a refused render wrote its file")
	}
}
