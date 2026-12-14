package check

import (
	"slices"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// The placements that name no part number, in designator order. A part number from the BOM counts,
// so a BOM line covering R2 takes it off the list (agni issue 2503).
func TestUnnumberedListsThePlacementsNoDatasheetJoinsTo(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{
			{RefDes: "TP10"}, {RefDes: "U1", Mpn: "LM1117"}, {RefDes: "TP2"}, {RefDes: "R2"}, {RefDes: "H1"},
		},
		Bom: []*ir.BomLine{{RefDes: []string{"R2"}, Mpn: "RC0402FR-0710KL"}},
	}
	if got, want := Unnumbered(d), []string{"H1", "TP2", "TP10"}; !slices.Equal(got, want) {
		t.Errorf("Unnumbered = %v; want %v", got, want)
	}
}
