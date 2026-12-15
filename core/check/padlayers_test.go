package check

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// padLayerBoard is a four-layer board with a mask layer in its table and three parts: R1 is SMD on
// the top, C1 is SMD on the bottom, and J1 is through-hole, with one pad written "*.Cu", one KiCad's
// older "F&B.Cu" and one with a drill and only its side named, as IPC-2581 writes a plated pin.
func padLayerBoard() *geom.BoardGeometry {
	return &geom.BoardGeometry{
		Layers: []*geom.BoardLayer{
			{Number: 0, Name: "F.Cu", Kind: "signal"},
			{Number: 4, Name: "In1.Cu", Kind: "signal"},
			{Number: 6, Name: "In2.Cu", Kind: "power"},
			{Number: 2, Name: "B.Cu", Kind: "signal"},
			{Number: 1, Name: "F.Mask", Kind: "user"},
		},
		Placements: []*geom.ComponentPlacement{
			{RefDes: "R1", Layer: "F.Cu", Pads: []*geom.Pad{
				{Number: "1", Layers: []string{"F.Cu", "F.Paste", "F.Mask"}},
				{Number: "2", Layers: []string{"F.Cu", "F.Paste", "F.Mask"}},
			}},
			{RefDes: "C1", Layer: "B.Cu", Mirror: true, Pads: []*geom.Pad{
				{Number: "1", Layers: []string{"B.Cu", "B.Mask"}},
			}},
			{RefDes: "J1", Layer: "F.Cu", Pads: []*geom.Pad{
				{Number: "1", Drill: 1000, Layers: []string{"*.Cu", "*.Mask"}},
				{Number: "2", Drill: 1000, Layers: []string{"F&B.Cu"}},
				{Number: "3", Drill: 1000, Layers: []string{"F.Cu"}},
				{Number: "4", Layers: []string{"F.Mask"}},
			}},
		},
	}
}

func padLayerRows(t *testing.T, m Model) []string {
	t.Helper()
	pads, err := BoardPadLayers(context.Background(), m.Board())
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range pads {
		out = append(out, fmt.Sprintf("%s.%s:%s", p.Ref, p.Pad, strings.Join(p.Layers, ",")))
	}
	return out
}

// An SMD pad touches its own side's outer layer. A through-hole pad touches every copper layer of the
// board, however its file writes it, and a pad on mask alone touches none (agni issue 2598). A model
// built from the board's parts answers the same pads as one built from the parsed board.
func TestBoardPadLayersExpandsThroughPadsToEveryCopperLayer(t *testing.T) {
	all := "F.Cu,In1.Cu,In2.Cu,B.Cu"
	want := []string{"R1.1:F.Cu", "R1.2:F.Cu", "C1.1:B.Cu", "J1.1:" + all, "J1.2:" + all, "J1.3:" + all}
	bg := padLayerBoard()
	for _, c := range []struct {
		name string
		m    Model
	}{
		{"parsed", NewModel(&ir.Design{}, WithBoard(bg))},
		{"parts", NewModel(&ir.Design{}, WithBoardParts(PartsFromPieces(SplitBoard(bg), nil), 1e6))},
	} {
		got := padLayerRows(t, c.m)
		if len(got) != 6 {
			t.Fatalf("%s: %d pads touch copper, want 6: %v", c.name, len(got), got)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: pad layers\n%v\nwant\n%v", c.name, got, want)
		}
	}
}

// A board whose layer table names no copper expands "*.Cu" to the layers its copper reaches.
func TestBoardPadLayersFallsBackToTheCopperTheBoardReaches(t *testing.T) {
	bg := padLayerBoard()
	bg.Layers = nil
	bg.Nets = []*geom.NetCopper{{Net: "GND", Segments: []*geom.TrackSegment{
		{Layer: "F.Cu", A: &geom.Point{}, B: &geom.Point{X: 10}},
		{Layer: "B.Cu", A: &geom.Point{}, B: &geom.Point{X: 10}},
	}}}
	got := padLayerRows(t, NewModel(&ir.Design{}, WithBoard(bg)))
	if len(got) != 6 || got[3] != "J1.1:F.Cu,B.Cu" {
		t.Errorf("pad layers = %v, want J1's first pad on F.Cu and B.Cu", got)
	}
}
