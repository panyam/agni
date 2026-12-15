package check

import (
	"slices"
	"testing"

	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// A BOM that orders a different part from the schematic's names the part both the class pass and the
// checks read, so a part reads as one class in a check and on the board (agni issue 2503).
func TestTheClassPassReadsTheBOMsPartNumber(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "L1", Mpn: "SCHEMATIC-PART", Prov: &ir.Provenance{SourceFile: "t"}}},
		Bom:        []*ir.BomLine{{RefDes: []string{"L1"}, Mpn: "ORDERED-PART"}},
	}
	set := param.ParamSet{
		"SCHEMATIC-PART": {Mpn: "SCHEMATIC-PART", Manufacturer: "Acme", DeviceClass: "capacitor"},
		"ORDERED-PART":   {Mpn: "ORDERED-PART", Manufacturer: "Acme", DeviceClass: "inductor"},
	}
	m := NewModel(d, WithParamProvider(set))
	var got []string
	for _, c := range m.Classes("L1") {
		got = append(got, string(c))
	}
	if !slices.Contains(got, "inductor") || slices.Contains(got, "capacitor") {
		t.Errorf("L1's classes = %v; want the ordered part's inductor and not the schematic's capacitor", got)
	}
	if m.ComponentMPN("L1") != "ORDERED-PART" || m.PartSpec("L1").GetMpn() != "ORDERED-PART" {
		t.Errorf("L1 joins %q, %q; want ORDERED-PART", m.ComponentMPN("L1"), m.PartSpec("L1").GetMpn())
	}
}
