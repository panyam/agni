package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func mmTrack(layer string, x0, x1, y float64) *geom.TrackSegment {
	return &geom.TrackSegment{Layer: layer, Width: 200_000,
		A: &geom.Point{X: int64(x0 * 1e6), Y: int64(y * 1e6)}, B: &geom.Point{X: int64(x1 * 1e6), Y: int64(y * 1e6)}}
}

// clearanceBothWays runs the rule over g read whole and read through its parts, and fails the test
// when the two disagree.
func clearanceBothWays(t *testing.T, g *geom.BoardGeometry) []check.Verdict {
	t.Helper()
	whole := copperClearanceVerdicts(context.Background(), check.NewModel(&ir.Design{}, check.WithBoard(g)))
	src := check.PartsFromPieces(check.SplitBoard(g), render.BoardFeatures(g))
	parts := copperClearanceVerdicts(context.Background(), check.NewModel(&ir.Design{}, check.WithBoardParts(src, render.BoardUnitsPerMm(g))))
	if len(whole) != len(parts) {
		t.Fatalf("%d verdicts read whole, %d through parts", len(whole), len(parts))
	}
	for i := range whole {
		if whole[i].Witness.Statement != parts[i].Witness.Statement {
			t.Errorf("verdict %d: %q read whole, %q through parts", i, whole[i].Witness.Statement, parts[i].Witness.Statement)
		}
	}
	return whole
}

// When a pair of nets falls short by the same gap on two layers, the finding names the place that
// comes first in the board's order, whatever order the board reaches its layers in. Z reaches In2.Cu
// first, while A's first track is on F.Cu.
func TestATieAcrossLayersNamesThePlaceFirstInBoardOrder(t *testing.T) {
	g := &geom.BoardGeometry{UnitNm: 1, Nets: []*geom.NetCopper{
		{Net: "Z", Segments: []*geom.TrackSegment{mmTrack("In2.Cu", 40, 41, 40)}},
		{Net: "A", Segments: []*geom.TrackSegment{mmTrack("F.Cu", 0, 1, 0), mmTrack("In2.Cu", 5, 6, 5)}},
		{Net: "B", Segments: []*geom.TrackSegment{mmTrack("In2.Cu", 5, 6, 5.25), mmTrack("F.Cu", 0, 1, 0.25)}},
	}}
	vs := clearanceBothWays(t, g)
	if len(vs) != 1 {
		t.Fatalf("%d verdicts, want 1", len(vs))
	}
	if want := "worst gap 0.050mm near (0.00, 0.00)mm"; !strings.Contains(vs[0].Witness.Statement, want) {
		t.Errorf("%q, want %s", vs[0].Witness.Statement, want)
	}
}

// Copper buried in another net's pour on two layers, as deep on each, is named at the track that
// comes first in the board's order.
func TestATieInsidePoursAcrossLayersNamesTheTrackFirstInBoardOrder(t *testing.T) {
	sq := func(layer string, x0, x1 float64) *geom.CopperShape {
		a, b := int64(x0*1e6), int64(x1*1e6)
		return &geom.CopperShape{Layer: layer, Outline: &geom.Polyline{Points: []*geom.Point{{X: a, Y: a}, {X: b, Y: a}, {X: b, Y: b}, {X: a, Y: b}}}}
	}
	g := &geom.BoardGeometry{UnitNm: 1, Nets: []*geom.NetCopper{
		{Net: "Z", Segments: []*geom.TrackSegment{mmTrack("In2.Cu", 50, 51, 50)}},
		{Net: "GND", Shapes: []*geom.CopperShape{sq("F.Cu", 0, 10), sq("In2.Cu", 20, 30)}},
		{Net: "SIG", Segments: []*geom.TrackSegment{mmTrack("F.Cu", 1, 2, 1), mmTrack("In2.Cu", 21, 22, 21)}},
	}}
	vs := clearanceBothWays(t, g)
	if len(vs) != 1 {
		t.Fatalf("%d verdicts, want 1", len(vs))
	}
	if want := "worst gap -0.100mm near (1.50, 1.00)mm"; !strings.Contains(vs[0].Witness.Statement, want) {
		t.Errorf("%q, want %s", vs[0].Witness.Statement, want)
	}
}
