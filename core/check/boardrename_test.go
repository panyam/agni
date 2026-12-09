package check

import (
	"context"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// A board net whose pads match a schematic net takes the schematic's name, in copper and in pours, so
// a board rule names the net a query can reach (agni issue 1946). A net whose pads differ keeps the
// board's name.
func TestBoardNetsTakeTheSchematicName(t *testing.T) {
	conn := func(ref, pin string) *ir.Connection { return &ir.Connection{ComponentRef: ref, PinRef: pin} }
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "C1"}, {RefDes: "U1"}},
		Nets: []*ir.Net{
			{Name: "Net-(U1-VIN)", Connections: []*ir.Connection{conn("C1", "1"), conn("U1", "1")}},
			{Name: "GND", Connections: []*ir.Connection{conn("C1", "2"), conn("U1", "2")}},
		},
	}
	pad := func(n, net string) *geom.Pad { return &geom.Pad{Number: n, Net: net} }
	bg := &geom.BoardGeometry{
		Placements: []*geom.ComponentPlacement{
			{RefDes: "C1", Pads: []*geom.Pad{pad("1", "Net-(C1-Pad1)"), pad("2", "GND")}},
			// U1 pad 2 sits on another net in the board, so GND's pads differ and nothing is paired.
			{RefDes: "U1", Pads: []*geom.Pad{pad("1", "Net-(C1-Pad1)"), pad("2", "GND_B")}},
		},
		Nets:  []*geom.NetCopper{{Net: "Net-(C1-Pad1)"}, {Net: "GND"}},
		Zones: []*geom.Zone{{Net: "Net-(C1-Pad1)"}},
	}
	m := NewModel(d, WithBoard(bg))
	var nets []string
	for _, bn := range boardNets(t, m) {
		nets = append(nets, bn.Net)
	}
	if len(nets) != 2 || nets[0] != "Net-(U1-VIN)" || nets[1] != "GND" {
		t.Errorf("board nets = %v, want [Net-(U1-VIN) GND]", nets)
	}
	if z, err := m.Board().Zones(context.Background()); err != nil || len(z) != 1 || z[0].Net != "Net-(U1-VIN)" {
		t.Errorf("board zones = %+v, want one on Net-(U1-VIN)", z)
	}
	if bg.GetNets()[0].GetNet() != "Net-(C1-Pad1)" {
		t.Errorf("the staged board was edited: %q", bg.GetNets()[0].GetNet())
	}
}
