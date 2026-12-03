package xschem

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"google.golang.org/protobuf/proto"
)

// Every fixture that reads with its symbols resolved records each wire end once, and the ends that
// landed on nothing are exactly its dangling endpoints (agni issue 420). A pin landing names a pin
// the netlist connects.
func TestWireEndpointsPartition(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*.sch"))
	if err != nil {
		t.Fatal(err)
	}
	reads, ends, dangling := 0, 0, 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		d, err := ReadWithSymbols(bytes.NewReader(b), filepath.Base(f), testOpener(t))
		if err != nil || len(d.GetInputDiagnostics().GetUnresolvedSymbols()) > 0 {
			continue
		}
		diag := d.GetInputDiagnostics()
		if !slices.Contains(diag.GetSupplied(), "wire_endpoints") {
			t.Errorf("%s: every symbol resolved, and the read does not declare wire_endpoints", f)
		}
		conns := map[string]bool{}
		for _, n := range d.GetNets() {
			for _, c := range n.GetConnections() {
				conns[c.GetComponentRef()+"."+c.GetPinRef()] = true
			}
		}
		// An end is its point on its sheet (ir.WireEndpoint.sheet), so two placements of one
		// subcircuit each draw their own end at a point (agni issue 134).
		type end struct {
			x, y  int64
			sheet string
		}
		seen := map[end]bool{}
		var empty []*ir.DanglingEndpoint
		for _, e := range diag.GetWireEndpoints() {
			at := end{e.GetX(), e.GetY(), e.GetSheet()}
			if seen[at] {
				t.Errorf("%s: wire end %v listed twice", f, at)
			}
			seen[at] = true
			switch e.GetLandedKind() {
			case "":
				empty = append(empty, &ir.DanglingEndpoint{X: e.GetX(), Y: e.GetY(), Prov: e.GetProv(), Sheet: e.GetSheet()})
			case "pin":
				if !conns[e.GetLandedRef()+"."+e.GetLandedPin()] {
					t.Errorf("%s: the end at %v lands on %s.%s, which no net connects", f, at, e.GetLandedRef(), e.GetLandedPin())
				}
			}
		}
		want := diag.GetDanglingEndpoints()
		if len(empty) != len(want) {
			t.Errorf("%s: %d ends landed on nothing, and the read lists %d dangling endpoints", f, len(empty), len(want))
		} else {
			for i := range want {
				if !proto.Equal(empty[i], want[i]) {
					t.Errorf("%s: unlanded end %v, dangling endpoint %v", f, empty[i], want[i])
				}
			}
		}
		reads++
		ends += len(seen)
		dangling += len(want)
	}
	if reads < 3 || ends < 10 || dangling == 0 {
		t.Fatalf("examined %d reads, %d ends, %d dangling; the fixtures should give more", reads, ends, dangling)
	}
}

// An unresolved symbol suppresses the dangling endpoints, so it withholds the examined ends too, and
// the read does not claim to have looked.
func TestWireEndpointsSuppressedOnUnresolved(t *testing.T) {
	failOpen := func(string) ([]byte, error) { return nil, os.ErrNotExist }
	d, err := ReadWithSymbols(bytes.NewReader(readFixture(t, "dangle.sch")), "dangle.sch", failOpen)
	if err != nil {
		t.Fatal(err)
	}
	diag := d.GetInputDiagnostics()
	if len(diag.GetWireEndpoints()) != 0 || slices.Contains(diag.GetSupplied(), "wire_endpoints") {
		t.Errorf("an unresolved symbol must withhold the examined ends; got %d and supplied %v", len(diag.GetWireEndpoints()), diag.GetSupplied())
	}
}
