package edif

import (
	"bytes"
	"testing"

	"github.com/panyam/agni/internal/netgraph"
)

// An OrCAD Capture export joins a power symbol to its net with a bare (portRef VCC), the same shape
// as an off-page connector. Only the drawing marks tell them apart, so a net tied to a power port
// is a named rail and a net tied to an off-page port is not (agni issue 426).
func TestAPowerPortMarksItsNetAGlobalRail(t *testing.T) {
	d, err := Read(bytes.NewReader(readFixture(t, "power-ports.edf")), "power-ports.edf")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"VCC":    true,  // POWERTEXT name and a POWEROBJECT symbol
		"P5V":    true,  // POWERTEXT name alone
		"VBAT":   true,  // a POWEROBJECT symbol alone
		"SIGOUT": false, // an off-page connector
	}
	seen := 0
	for _, n := range d.GetNets() {
		w, ok := want[n.GetName()]
		if !ok {
			continue
		}
		seen++
		if got := n.GetAttributes()[netgraph.AttrGlobal] == "true"; got != w {
			t.Errorf("net %s global = %v, want %v (attributes %v)", n.GetName(), got, w, n.GetAttributes())
		}
	}
	if seen != len(want) {
		t.Fatalf("saw %d of the %d nets, want all", seen, len(want))
	}
}
