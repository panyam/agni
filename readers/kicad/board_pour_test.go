package kicad

import (
	"strings"
	"testing"

	"github.com/panyam/agni/internal/netgraph"
)

// A zone names the net its copper fills, so a board read alone marks that net as poured (agni issue
// 2012). A keepout zone names no net, and a net with only pads is left unmarked.
func TestAZoneMarksTheNetItFills(t *testing.T) { bothBoardReads(t, testAZoneMarksTheNetItFills) }

func testAZoneMarksTheNetItFills(t *testing.T) {
	const board = `(kicad_pcb (version 20240108) (generator "pcbnew")
  (footprint "R" (layer "F.Cu") (property "Reference" "R1")
    (pad "1" smd rect (at 0 0) (size 1 1) (layers "F.Cu") (net 1 "+3V3"))
    (pad "2" smd rect (at 1 0) (size 1 1) (layers "F.Cu") (net 2 "SIG")))
  (zone (net 1) (net_name "+3V3") (layer "In1.Cu") (polygon (pts (xy 0 0) (xy 1 0) (xy 1 1))))
  (zone (net 0) (net_name "") (layer "F.Cu") (keepout (tracks not_allowed)) (polygon (pts (xy 0 0) (xy 1 0) (xy 1 1)))))`
	d, err := Read(strings.NewReader(board), "t.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"+3V3": true, "SIG": false}
	if len(d.GetNets()) != len(want) {
		t.Fatalf("got %d nets, want %d", len(d.GetNets()), len(want))
	}
	for _, n := range d.GetNets() {
		if got := n.GetAttributes()[netgraph.AttrPourNet] == "true"; got != want[n.GetName()] {
			t.Errorf("%s pour_net = %v, want %v", n.GetName(), got, want[n.GetName()])
		}
	}
}

// A zone written before the footprint whose pad makes its net still marks that net (agni issue
// 2344). Read takes each zone as it closes, before any footprint has made the net.
func TestAZoneBeforeItsFootprintMarksItsNet(t *testing.T) {
	const board = `(kicad_pcb (version 20240108) (generator "pcbnew")
  (zone (net 1) (net_name "GND") (layer "In1.Cu") (polygon (pts (xy 0 0) (xy 1 0) (xy 1 1))))
  (footprint "R" (layer "F.Cu") (property "Reference" "R1")
    (pad "1" smd rect (at 0 0) (size 1 1) (layers "F.Cu") (net 1 "GND"))))`
	d, err := Read(strings.NewReader(board), "t.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.GetNets()) != 1 || d.GetNets()[0].GetAttributes()[netgraph.AttrPourNet] != "true" {
		t.Errorf("nets = %v, want GND marked as poured", d.GetNets())
	}
}
