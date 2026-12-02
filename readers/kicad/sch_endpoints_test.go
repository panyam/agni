package kicad

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"google.golang.org/protobuf/proto"
)

// checkEndpointPartition holds a read's examined wire ends to three things (agni issue 420). The read
// declares them. No end is listed twice. The ends that landed on nothing are exactly the dangling
// endpoints, in the same order, frame and provenance. It returns how many ends the read examined.
func checkEndpointPartition(t *testing.T, name string, d *ir.Design) int {
	t.Helper()
	diag := d.GetInputDiagnostics()
	if !slices.Contains(diag.GetSupplied(), "wire_endpoints") {
		t.Errorf("%s: the read does not declare wire_endpoints", name)
	}
	seen := map[string]bool{}
	var empty []*ir.DanglingEndpoint
	for _, e := range diag.GetWireEndpoints() {
		key := fmt.Sprintf("%s@%d,%d", e.GetSheet(), e.GetX(), e.GetY())
		if seen[key] {
			t.Errorf("%s: wire end %s is listed twice", name, key)
		}
		seen[key] = true
		if e.GetLandedKind() == "" {
			empty = append(empty, &ir.DanglingEndpoint{X: e.GetX(), Y: e.GetY(), Prov: e.GetProv(), Sheet: e.GetSheet()})
		}
	}
	want := diag.GetDanglingEndpoints()
	if len(empty) != len(want) {
		t.Errorf("%s: %d ends landed on nothing, and the read lists %d dangling endpoints", name, len(empty), len(want))
		return len(seen)
	}
	for i := range want {
		if !proto.Equal(empty[i], want[i]) {
			t.Errorf("%s: unlanded end %d is %v, and dangling endpoint %d is %v", name, i, empty[i], i, want[i])
		}
	}
	return len(seen)
}

// checkPinLandings is the landed-on cross-check. For every end that names a pin, some wire drawn
// through that point must carry a net that holds that pin. The geometry read runs its own net solve
// to name each drawn wire's net, so this ties the end's landing to the connectivity a viewer shows.
// The geometry names a wire's net through its uuid, so an end whose wires have none is skipped. It
// returns how many pin landings it checked.
func checkPinLandings(t *testing.T, name string, d *ir.Design, g *geom.SchematicGeometry) int {
	t.Helper()
	netConns := map[string]map[string]bool{} // net id, and name as a fallback, to "ref.pin"
	for _, n := range d.GetNets() {
		for _, key := range []string{n.GetId(), "name:" + n.GetName()} {
			if netConns[key] == nil {
				netConns[key] = map[string]bool{}
			}
			for _, c := range n.GetConnections() {
				netConns[key][c.GetComponentRef()+"."+c.GetPinRef()] = true
			}
		}
	}
	root := ""
	if len(g.GetSheets()) > 0 {
		root = g.GetSheets()[0].GetId()
	}
	wireNets := map[string][]string{} // sheet@x,y to the nets of every wire with a vertex there
	for _, sh := range g.GetSheets() {
		for _, w := range sh.GetWires() {
			for _, pl := range w.GetPolylines() {
				for _, p := range pl.GetPoints() {
					k := fmt.Sprintf("%s@%d,%d", sh.GetId(), p.GetX(), p.GetY())
					wireNets[k] = append(wireNets[k], w.GetNetId(), "name:"+w.GetNet())
				}
			}
		}
	}
	checked := 0
	for _, e := range d.GetInputDiagnostics().GetWireEndpoints() {
		if e.GetLandedKind() != "pin" {
			continue
		}
		sheet := e.GetSheet()
		if sheet == "" {
			sheet = root
		}
		k := fmt.Sprintf("%s@%d,%d", sheet, e.GetX(), e.GetY())
		pin := e.GetLandedRef() + "." + e.GetLandedPin()
		named, ok := false, false
		for _, n := range wireNets[k] {
			if n == "" || n == "name:" {
				continue
			}
			named = true
			ok = ok || netConns[n][pin]
		}
		if !named {
			continue // the geometry names no net for a wire without a uuid, so there is nothing to compare
		}
		if !ok {
			t.Errorf("%s: the end at %s lands on %s, and no wire drawn there carries a net holding that pin (nets %v)", name, k, pin, wireNets[k])
		}
		checked++
	}
	return checked
}

// Every flat fixture, each read on its own.
func TestWireEndpointsPartitionEveryFixture(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*.kicad_sch"))
	if err != nil {
		t.Fatal(err)
	}
	reads, ends, pins := 0, 0, 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(f)
		d, err := ReadSchematic(bytes.NewReader(b), name)
		if err != nil {
			continue // a fixture built to fail the read has no ends to examine
		}
		g, err := ReadSchematicGeometry(bytes.NewReader(b), name)
		if err != nil {
			t.Fatalf("%s: the netlist read succeeded and the geometry read did not: %v", name, err)
		}
		reads++
		ends += checkEndpointPartition(t, name, d)
		pins += checkPinLandings(t, name, d, g)
	}
	// Count guards, well under today's numbers, so a glob that matches nothing cannot pass.
	if reads < 50 || ends < 200 || pins < 50 {
		t.Fatalf("examined %d reads, %d ends and %d pin landings; the fixtures should give far more", reads, ends, pins)
	}
}

// The two hierarchy fixtures that reuse a sheet. Each instance of the reused sheet draws its ends at
// the same x,y, so the sheet is what keeps them apart.
func TestWireEndpointsPartitionHierarchy(t *testing.T) {
	pins := 0
	for _, root := range []string{"hier_root.kicad_sch", "hier_samelabel_root.kicad_sch"} {
		d, _, err := ReadSchematicHierarchyNets(root, readFixture(t, root), hierOpen(t))
		if err != nil {
			t.Fatal(err)
		}
		g, err := ReadSchematicHierarchy(root, readFixture(t, root), hierOpen(t))
		if err != nil {
			t.Fatal(err)
		}
		if n := checkEndpointPartition(t, root, d); n == 0 {
			t.Errorf("%s: no wire ends examined", root)
		}
		pins += checkPinLandings(t, root, d, g)
		sheets := map[string]bool{}
		for _, e := range d.GetInputDiagnostics().GetWireEndpoints() {
			sheets[e.GetSheet()] = true
		}
		if len(sheets) < 2 {
			t.Errorf("%s: every end names one sheet (%v), so two instances of a reused sheet would collide", root, sheets)
		}
	}
	if pins == 0 {
		t.Error("no pin landing on a hierarchy was cross-checked")
	}
}

// The showcase drawing has 22 wires and 31 distinct wire ends, all landed. Counted by hand from its
// (wire (pts ...)) entries.
func TestWireEndpointsShowcaseCount(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "demo", "showcase.fires.kicad_sch"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := ReadSchematic(bytes.NewReader(b), "showcase.fires.kicad_sch")
	if err != nil {
		t.Fatal(err)
	}
	if n := checkEndpointPartition(t, "showcase", d); n != 31 {
		t.Errorf("showcase.fires: %d wire ends examined, want 31", n)
	}
}

// The positive control. Moving the label under one landed end out from under it turns that end into
// a dangling endpoint, so a landing depends on what sits at the point.
func TestWireEndpointsLabelRemovedDangles(t *testing.T) {
	b := readFixture(t, "dangling.kicad_sch")
	d, err := ReadSchematic(bytes.NewReader(b), "dangling.kicad_sch")
	if err != nil {
		t.Fatal(err)
	}
	var label *ir.WireEndpoint
	for _, e := range d.GetInputDiagnostics().GetWireEndpoints() {
		if e.GetLandedKind() == "label" {
			label = e
			break
		}
	}
	if label == nil {
		t.Fatal("dangling.kicad_sch has no end landing on a label, so the control has nothing to remove")
	}
	before := len(d.GetInputDiagnostics().GetDanglingEndpoints())

	// The label's (at x y) in the file, in millimetres, as the sheet frame stores nanometres.
	at := fmt.Sprintf("(at %s %s", mm(label.GetX()), mm(label.GetY()))
	// A local label's landed_ref is sheet-qualified ("/SIG"), and the file spells it bare.
	src := string(b)
	i := strings.Index(src, "(label \""+strings.TrimPrefix(label.GetLandedRef(), "/")+"\"")
	if i < 0 {
		t.Fatalf("no (label %q) in the fixture", label.GetLandedRef())
	}
	j := strings.Index(src[i:], at)
	if j < 0 {
		t.Fatalf("label %q is not at %s in the file", label.GetLandedRef(), at)
	}
	moved := src[:i+j] + fmt.Sprintf("(at %s %s", mm(label.GetX()+50_000_000), mm(label.GetY())) + src[i+j+len(at):]

	d2, err := ReadSchematic(strings.NewReader(moved), "dangling.kicad_sch")
	if err != nil {
		t.Fatal(err)
	}
	checkEndpointPartition(t, "moved label", d2)
	if got := len(d2.GetInputDiagnostics().GetDanglingEndpoints()); got != before+1 {
		t.Fatalf("moving the label away left %d dangling endpoints, want %d", got, before+1)
	}
	for _, e := range d2.GetInputDiagnostics().GetWireEndpoints() {
		if e.GetX() == label.GetX() && e.GetY() == label.GetY() && e.GetLandedKind() != "" {
			t.Errorf("the end the label sat on still lands on %s %q", e.GetLandedKind(), e.GetLandedRef())
		}
	}
}

// mm renders a sheet-frame nanometre coordinate the way a .kicad_sch spells it.
func mm(nm int64) string {
	s := fmt.Sprintf("%.4f", float64(nm)/1e6)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return s
}

// TestWireEndpointsCrossCheckBoard runs the partition and the landed-on cross-check over a whole
// KiCad project named by AGNI_ENDPOINT_XCHECK, its root schematic. It is how the two exercise boards
// were checked. A fixture cannot stand in for a board with thousands of ends.
func TestWireEndpointsCrossCheckBoard(t *testing.T) {
	root := os.Getenv("AGNI_ENDPOINT_XCHECK")
	if root == "" {
		t.Skip("set AGNI_ENDPOINT_XCHECK to a root .kicad_sch to cross-check a whole board")
	}
	dir := filepath.Dir(root)
	open := func(rel string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, rel)) }
	content, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := ReadSchematicHierarchyNets(filepath.Base(root), content, open)
	if err != nil {
		t.Fatal(err)
	}
	g, err := ReadSchematicHierarchy(filepath.Base(root), content, open)
	if err != nil {
		t.Fatal(err)
	}
	ends := checkEndpointPartition(t, root, d)
	pins := checkPinLandings(t, root, d, g)
	t.Logf("%d wire ends examined, %d dangling, %d pin landings cross-checked", ends, len(d.GetInputDiagnostics().GetDanglingEndpoints()), pins)
}
