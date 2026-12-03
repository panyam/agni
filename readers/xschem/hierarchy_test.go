package xschem

import (
	"bufio"
	"bytes"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

// spicePartition reads xschem's flat SPICE netlist of two-terminal parts into nets, each the sorted
// pins on one node. A flat netlist names a part inside placement x1 as R1_X1, which the read calls
// x1/R1, and lists a part's nodes in pin number order.
func spicePartition(t *testing.T, name string) [][]string {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	byNode := map[string][]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 3 || strings.HasPrefix(fs[0], "*") || strings.HasPrefix(fs[0], ".") {
			continue
		}
		ref := fs[0]
		if part, inst, ok := strings.Cut(fs[0], "_"); ok {
			ref = strings.ToLower(inst) + "/" + part
		}
		for i, node := range fs[1:3] {
			byNode[node] = append(byNode[node], ref+"."+string(rune('1'+i)))
		}
	}
	return partition(byNode)
}

func partition(m map[string][]string) [][]string {
	var out [][]string
	for _, pins := range m {
		sort.Strings(pins)
		out = append(out, pins)
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

// hier_top.sch places one subcircuit, amp.sym with amp.sch beside it, twice (x1 and x2), and a
// resistor of its own. The pins join into nets as xschem's own flat netlister joins them,
// testdata/hier.xschem.spice, so each placement's parts are its own and a port's net is the
// parent's (agni issue 134).
func TestHierarchyJoinsAsXschemsFlatNetlistDoes(t *testing.T) {
	d, err := ReadWithSymbols(bytes.NewReader(readFixture(t, "hier_top.sch")), "hier_top.sch", testOpener(t))
	if err != nil {
		t.Fatal(err)
	}
	want := spicePartition(t, "testdata/hier.xschem.spice")
	if len(want) != 6 {
		t.Fatalf("xschem's netlist has %d nets, want 6", len(want))
	}
	got := map[string][]string{}
	for _, n := range d.GetNets() {
		for _, c := range n.GetConnections() {
			got[n.GetName()] = append(got[n.GetName()], c.GetComponentRef()+"."+c.GetPinRef())
		}
	}
	g := partition(got)
	// make exercise-formats reads these four lines into xschem's row (agni 2109). No corpus file is
	// xschem, so the row names this fixture.
	gaps := 0
	for _, side := range [][2][][]string{{g, want}, {want, g}} {
		for _, n := range side[0] {
			if !slices.ContainsFunc(side[1], func(o []string) bool { return slices.Equal(n, o) }) {
				gaps++
			}
		}
	}
	t.Logf("file: hier_top.sch (a repo fixture; no corpus file is xschem)")
	t.Logf("read: %d parts and %d nets, through two placements of one subcircuit", len(d.GetComponents()), len(got))
	t.Logf("compared: which pins share a net, against xschem 3.4.4's flat netlist of the file")
	t.Logf("gaps: %d", gaps)
	if !slices.EqualFunc(g, want, slices.Equal[[]string]) {
		t.Errorf("nets\n got %v\nwant %v", g, want)
	}
	// The parent's labels name the nets that reach a port, and a net inside is named for its placement.
	names := map[string]string{}
	for name, pins := range got {
		for _, p := range pins {
			names[p] = name
		}
	}
	for pin, want := range map[string]string{"x1/R1.1": "SIG_IN", "x2/R1.1": "MID", "x1/R2.1": "x1/N1", "x2/R2.1": "x2/N1"} {
		if names[pin] != want {
			t.Errorf("%s is on %q, want %q", pin, names[pin], want)
		}
	}
	var refs []string
	for _, c := range d.GetComponents() {
		refs = append(refs, c.GetRefDes())
	}
	if want := []string{"R1", "x1/R1", "x1/R2", "x2/R1", "x2/R2"}; !slices.Equal(refs, want) {
		t.Errorf("parts %v, want %v (the subcircuit placements are not parts)", refs, want)
	}
}

// The drawing has a sheet per placement of the subcircuit, under the root, with the parts on each
// named as the netlist names them.
func TestEachSubcircuitPlacementIsASheet(t *testing.T) {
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
	if want := []string{"root<", "x1<root", "x2<root"}; !slices.Equal(sheets, want) {
		t.Errorf("sheets %v, want %v", sheets, want)
	}
	got := refs["x2"]
	sort.Strings(got)
	if want := []string{"x2/R1", "x2/R2"}; !slices.Equal(got, want) {
		t.Errorf("sheet x2 draws %v, want %v", got, want)
	}
}
