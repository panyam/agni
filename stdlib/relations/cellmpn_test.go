package relations

import (
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/readers/formats"
)

// Each part drawn from cell 40012345 gets the number the cell states, TLV70025DDCR, and its own
// component.mpn beside it (agni issue 2584). U1 carries its own number, U2 none, so it takes the
// cell's, and U3 the cell's in lower case.
func TestCellMPNStandsBesideEachPartsOwnNumber(t *testing.T) {
	d, err := (&formats.Loader{}).ReadDesign("../../readers/edif/testdata/symbol-left-behind.eds")
	if err != nil {
		t.Fatal(err)
	}
	byRel := factsByRelation(mustFacts(check.NewModel(d)))
	cell := map[string]string{}
	for _, r := range byRel[RelComponentCellMPN] {
		cell[r.Subject] = r.Value
	}
	own := map[string]string{}
	for _, r := range byRel[RelComponentMPN] {
		own[r.Subject] = r.Value
	}
	want := map[string][2]string{
		"U1": {"TLV70033DDCR", "TLV70025DDCR"},
		"U2": {"TLV70025DDCR", "TLV70025DDCR"},
		"U3": {"tlv70025ddcr", "TLV70025DDCR"},
	}
	if len(cell) != len(want) {
		t.Fatalf("component.cell_mpn has %d rows %v, want %d", len(cell), cell, len(want))
	}
	for ref, w := range want {
		if own[ref] != w[0] || cell[ref] != w[1] {
			t.Errorf("%s: component.mpn %q, cell_mpn %q; want %q, %q", ref, own[ref], cell[ref], w[0], w[1])
		}
	}
}
