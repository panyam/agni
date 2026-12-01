package altium

import (
	"testing"

	"github.com/panyam/agni/internal/netgraph"
)

// An internal plane in the copper stack names its net in Board6, and that net is marked a plane net
// for the role pass (agni issue 1991). A plane outside the stack and a "(No Net)" plane mark nothing.
func TestAnInternalPlaneMarksTheNetItIsAssigned(t *testing.T) {
	p := &pcb{
		board: props{"PLANE1NETNAME": "GND", "PLANE2NETNAME": "VCC_IO", "PLANE3NETNAME": "VSPARE", "PLANE4NETNAME": "(No Net)"},
		nets:  []string{"GND", "VCC_IO", "VSPARE", "SIG"},
		comps: []comp{{p: props{}, ref: "U1", namedPads: 4}},
		pads: []pad{
			{name: "1", comp: 0, net: 0}, {name: "2", comp: 0, net: 1},
			{name: "3", comp: 0, net: 2}, {name: "4", comp: 0, net: 3},
		},
		stack: []int{layerTop, 39, 40, 42, layerBottom},
	}
	d := p.toDesign("board.PcbDoc")
	want := map[string]bool{"GND": true, "VCC_IO": true, "VSPARE": false, "SIG": false}
	if len(d.GetNets()) != len(want) {
		t.Fatalf("got %d nets, want %d", len(d.GetNets()), len(want))
	}
	for _, n := range d.GetNets() {
		if got := n.GetAttributes()[netgraph.AttrPlaneNet] == "true"; got != want[n.GetName()] {
			t.Errorf("%s plane_net = %v, want %v", n.GetName(), got, want[n.GetName()])
		}
	}
}

// A polygon pour marks the net it is poured on, and a net with only tracks is left unmarked (agni
// issue 1996). A plane net keeps its plane mark when it is also poured.
func TestAPolygonPourMarksItsNet(t *testing.T) {
	p := &pcb{
		board:    props{"PLANE1NETNAME": "GND"},
		nets:     []string{"GND", "+3V3", "SIG"},
		comps:    []comp{{p: props{}, ref: "U1", namedPads: 3}},
		pads:     []pad{{name: "1", comp: 0, net: 0}, {name: "2", comp: 0, net: 1}, {name: "3", comp: 0, net: 2}},
		stack:    []int{layerTop, 39, layerBottom},
		polygons: []props{{"NET": "0", "LAYER": "TOP"}, {"NET": "1", "LAYER": "TOP"}, {"NET": "65535", "LAYER": "TOP"}},
	}
	want := map[string]string{"GND": netgraph.AttrPlaneNet, "+3V3": netgraph.AttrPourNet, "SIG": ""}
	for _, n := range p.toDesign("board.PcbDoc").GetNets() {
		got := ""
		for _, k := range []string{netgraph.AttrPlaneNet, netgraph.AttrPourNet} {
			if n.GetAttributes()[k] == "true" {
				got = k
			}
		}
		if got != want[n.GetName()] {
			t.Errorf("%s marked %q, want %q", n.GetName(), got, want[n.GetName()])
		}
	}
}
