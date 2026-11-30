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
