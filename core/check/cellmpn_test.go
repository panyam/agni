package check

import (
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// A placement's own part number and the one its library cell states are both on the model, so a
// rule can see a symbol a part swap left behind (agni issue 2584). A cell that states none gives "".
func TestTheModelKnowsTheNumberACellStates(t *testing.T) {
	d := &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "L", Parts: []*ir.PartType{
			{Name: "40012345", Mpn: "TLV70025DDCR"},
			{Name: "R", Attributes: map[string]string{"Manufacturer_PN": "RC0402-10K"}},
			{Name: "BARE"},
		}}},
		Components: []*ir.Component{
			{RefDes: "U1", Mpn: "TLV70033DDCR", Sections: []*ir.ComponentSection{{PartRef: "40012345", LibraryRef: "L"}}},
			{RefDes: "R1", Sections: []*ir.ComponentSection{{PartRef: "R", LibraryRef: "L"}}},
			{RefDes: "C1", Mpn: "GRM155", Sections: []*ir.ComponentSection{{PartRef: "BARE", LibraryRef: "L"}}},
		},
	}
	m := NewModel(d)
	want := map[string][2]string{
		"U1": {"TLV70033DDCR", "TLV70025DDCR"},
		"R1": {"", "RC0402-10K"},
		"C1": {"GRM155", ""},
	}
	for ref, w := range want {
		if got := m.CellMPN(ref); got != w[1] {
			t.Errorf("CellMPN(%s) = %q, want %q", ref, got, w[1])
		}
		if got := m.ComponentMPN(ref); w[0] != "" && got != w[0] {
			t.Errorf("ComponentMPN(%s) = %q, want %q", ref, got, w[0])
		}
	}
	if len(want) != 3 {
		t.Fatalf("checked %d parts, want 3", len(want))
	}
}
