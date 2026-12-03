package geda

import (
	"bytes"
	"slices"
	"sort"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// hier_top.sch places one block, amp.sch, twice (X1 and X2), and a resistor of its own. Each pin's
// net is held to lepton-netlist's netlist of the same design, testdata/hier.lepton.net, so the parts
// inside each placement are their own, named X1/R1 and X2/R1, and a net reaching a port takes the
// parent's net (agni issue 134).
func TestHierarchyReadsAsLeptonNetlistsIt(t *testing.T) {
	d, err := ReadWithSymbols(bytes.NewReader(readFixture(t, "hier_top.sch")), "hier_top.sch", testOpener(t))
	if err != nil {
		t.Fatal(err)
	}
	want := leptonNets(t, "testdata/hier.lepton.net")
	if len(want) != 10 {
		t.Fatalf("Lepton's netlist has %d pin rows, want 10 (five resistors, two pins each)", len(want))
	}
	var got []string
	for _, n := range d.GetNets() {
		for _, c := range n.GetConnections() {
			got = append(got, c.GetComponentRef()+"."+c.GetPinRef()+"="+n.GetName())
		}
	}
	sort.Strings(got)
	if !slices.Equal(got, want) {
		t.Errorf("pin nets\n got %v\nwant %v", got, want)
	}
	var refs []string
	for _, c := range d.GetComponents() {
		refs = append(refs, c.GetRefDes())
	}
	if want := []string{"R1", "X1/R1", "X1/R2", "X2/R1", "X2/R2"}; !slices.Equal(refs, want) {
		t.Errorf("parts %v, want %v (the placeholders and ports are not parts)", refs, want)
	}
	if d.GetInputDiagnostics().GetUnexpandedHierarchy() != nil {
		t.Errorf("unexpanded %v, want none", d.GetInputDiagnostics().GetUnexpandedHierarchy())
	}
}

// A sub-sheet the read cannot open keeps its placeholder as a part, so its pins keep their nets, and
// the read says what it left out.
func TestAMissingSubSheetIsReportedAndKept(t *testing.T) {
	open := testOpener(t)
	noAmp := func(name string) ([]byte, error) {
		if name == "amp.sch" {
			return nil, errMissing
		}
		return open(name)
	}
	d, err := ReadWithSymbols(bytes.NewReader(readFixture(t, "hier_top.sch")), "hier_top.sch", noAmp)
	if err != nil {
		t.Fatal(err)
	}
	un := d.GetInputDiagnostics().GetUnexpandedHierarchy()
	if len(un) != 1 || un[0].GetName() != "amp.sch" || un[0].GetInstanceCount() != 2 || un[0].GetReason() != ir.UnexpandedReason_UNEXPANDED_REASON_FILE_MISSING {
		t.Errorf("unexpanded %v, want amp.sch placed twice, its file missing", un)
	}
	var refs []string
	for _, c := range d.GetComponents() {
		refs = append(refs, c.GetRefDes())
	}
	if want := []string{"R1", "X1", "X2"}; !slices.Equal(refs, want) {
		t.Errorf("parts %v, want %v", refs, want)
	}
}

var errMissing = &parseError{"missing"}

// The drawing has a sheet per placement of the block, under the sheet that places it, and the parts
// on each are named as the netlist names them, so a finding on X2/R1 highlights on sheet X2. The port
// symbols are not parts, so they carry no designator.
func TestEachPlacementOfABlockIsASheet(t *testing.T) {
	g, err := ReadSchematicGeometry(bytes.NewReader(readFixture(t, "hier_top.sch")), "hier_top.sch", testOpener(t))
	if err != nil {
		t.Fatal(err)
	}
	var sheets []string
	refs := map[string][]string{}
	for _, s := range g.GetSheets() {
		sheets = append(sheets, s.GetId()+"<"+s.GetParentId())
		for _, pl := range s.GetPlacements() {
			if pl.GetRefDes() != "" {
				refs[s.GetId()] = append(refs[s.GetId()], pl.GetRefDes())
			}
		}
	}
	if want := []string{"root<", "X1<root", "X2<root"}; !slices.Equal(sheets, want) {
		t.Errorf("sheets %v, want %v", sheets, want)
	}
	for id, want := range map[string][]string{"X2": {"X2/R1", "X2/R2"}} {
		got := refs[id]
		sort.Strings(got)
		sort.Strings(want)
		if !slices.Equal(got, want) {
			t.Errorf("sheet %s draws %v, want %v", id, got, want)
		}
	}
}
