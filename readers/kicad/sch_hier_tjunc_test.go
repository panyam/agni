package kicad

import (
	"fmt"
	"sort"
	"testing"
)

// A sheet drawing a T-tap without its dot, and its dotted twin, each instanced twice. Each instance's tap is its own
// diagnostic, so each must name its sheet instance and keep the sheet-frame point the file draws.
func TestHierarchyNoJunctionTapsNameTheirSheet(t *testing.T) {
	d, complete, err := ReadSchematicHierarchyNets("hier_tjunc_root.kicad_sch", readFixture(t, "hier_tjunc_root.kicad_sch"), hierOpen(t))
	if err != nil {
		t.Fatal(err)
	}
	if !complete {
		t.Fatal("both sub-sheets open, walk must report complete")
	}
	var got []string
	for _, e := range d.GetInputDiagnostics().GetNoJunctionEndpoints() {
		got = append(got, fmt.Sprintf("%s@%d,%d", e.GetSheet(), e.GetX(), e.GetY()))
	}
	sort.Strings(got)
	want := []string{"/tapa@65000000,-50000000", "/tapb@65000000,-50000000"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("no-junction taps = %v, want %v", got, want)
	}
	got = nil
	for _, e := range d.GetInputDiagnostics().GetJoinedTaps() {
		got = append(got, fmt.Sprintf("%s@%d,%d", e.GetSheet(), e.GetX(), e.GetY()))
	}
	sort.Strings(got)
	want = []string{"/dota@65000000,-50000000", "/dotb@65000000,-50000000"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("joined taps = %v, want %v", got, want)
	}
}
