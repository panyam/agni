package kicad

import (
	"bytes"
	"slices"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// TestSchematicReadersSupplyDNP holds both KiCad schematic readers to declaring "dnp" (agni issue
// 1964). Each keeps a symbol's (dnp yes) token as its dnp attribute, so a part with none is fitted.
// R1 in sch.kicad_sch is marked dnp, which shows the declaration matches a token the reader kept.
func TestSchematicReadersSupplyDNP(t *testing.T) {
	src := readFixture(t, "sch.kicad_sch")
	flat, err := ReadSchematic(bytes.NewReader(src), "sch.kicad_sch")
	if err != nil {
		t.Fatal(err)
	}
	hier, _, err := ReadSchematicHierarchyNets("sch.kicad_sch", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, d := range map[string]*ir.Design{"ReadSchematic": flat, "ReadSchematicHierarchyNets": hier} {
		if got := d.GetInputDiagnostics().GetSupplied(); !slices.Contains(got, "dnp") {
			t.Errorf("%s supplied %v, want dnp in it", name, got)
		}
		var r1 string
		for _, c := range d.GetComponents() {
			if c.GetRefDes() == "R1" {
				r1 = c.GetAttributes()["dnp"]
			}
		}
		if r1 != "yes" {
			t.Errorf("%s: R1 dnp attribute = %q, want yes", name, r1)
		}
	}
}

// boardWithDNP is a two-footprint board at the given file version. R1's attr list carries dnp, and
// R2's does not.
func boardWithDNP(version string) string {
	return `(kicad_pcb (version ` + version + `) (generator "pcbnew")
  (footprint "Resistor_SMD:R_0603" (property "Reference" "R1") (attr smd exclude_from_bom dnp)
    (pad "1" smd rect (net 1 "N1")) (pad "2" smd rect (net 2 "N2")))
  (footprint "Resistor_SMD:R_0603" (property "Reference" "R2") (attr smd)
    (pad "1" smd rect (net 1 "N1")) (pad "2" smd rect (net 2 "N2"))))`
}

// TestBoardReaderSuppliesDNP holds the board reader to keeping a footprint's dnp attr token as
// dnp=yes, the schematic's spelling, and to declaring dnp only on a file new enough to carry the
// token (agni issue 1970). KiCad's board format added it at version 20230410.
func TestBoardReaderSuppliesDNP(t *testing.T) { bothBoardReads(t, testBoardReaderSuppliesDNP) }

func testBoardReaderSuppliesDNP(t *testing.T) {
	for _, tc := range []struct {
		version  string
		supplied bool
	}{
		{"20240108", true},  // KiCad 8.0
		{"20230410", true},  // the first version with the token
		{"20221018", false}, // KiCad 7
	} {
		d, err := Read(bytes.NewReader([]byte(boardWithDNP(tc.version))), "b.kicad_pcb")
		if err != nil {
			t.Fatalf("%s: %v", tc.version, err)
		}
		if got := slices.Contains(d.GetInputDiagnostics().GetSupplied(), "dnp"); got != tc.supplied {
			t.Errorf("version %s: supplies dnp = %v, want %v", tc.version, got, tc.supplied)
		}
		want := map[string]string{"R1": "yes", "R2": ""}
		seen := 0
		for _, c := range d.GetComponents() {
			w, ok := want[c.GetRefDes()]
			if !ok {
				continue
			}
			seen++
			if got := c.GetAttributes()["dnp"]; got != w {
				t.Errorf("version %s: %s dnp = %q, want %q", tc.version, c.GetRefDes(), got, w)
			}
			for _, s := range c.GetSections() {
				if got := s.GetAttributes()["dnp"]; got != w {
					t.Errorf("version %s: %s section dnp = %q, want %q", tc.version, c.GetRefDes(), got, w)
				}
			}
		}
		if seen != 2 {
			t.Errorf("version %s: read %d of 2 footprints", tc.version, seen)
		}
	}
}
