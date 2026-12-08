package main

import (
	"testing"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

func square(x0, y0, x1, y1 int64) *geom.Polyline {
	return &geom.Polyline{Points: []*geom.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}}
}

// TestMeasureLoadCountsWhatAMoveTests holds measureLoad to featuresAt's walk on a board whose counts
// can be worked by hand (agni issue 2181). The board is 64 units square, so the grid samples each
// unit's centre. A pour covers it with one hole, and a 2 by 2 pad at (10, 10) reaches out by half its
// diagonal, so its box holds the four centres from 9.5 to 10.5.
func TestMeasureLoadCountsWhatAMoveTests(t *testing.T) {
	resp := &webapi.GetBoardFeaturesResponse{
		Outline: []*geom.Polyline{square(0, 0, 64, 64)},
		Features: []*geom.BoardFeature{
			{Kind: geom.BoardFeature_KIND_POUR, Pour: &geom.CopperShape{Outline: square(0, 0, 64, 64), Holes: []*geom.Polyline{square(40, 40, 50, 50)}}},
			{Kind: geom.BoardFeature_KIND_PAD, Ax: 10, Ay: 10, SizeX: 2, SizeY: 2},
			{Kind: geom.BoardFeature_KIND_COURTYARD, Paths: []*geom.Polyline{square(0, 0, 64, 64)}},
		},
	}
	got := measureLoad(resp)
	want := feedback.MeasureLoad{
		Pads: 1, Pours: 1,
		PourRings:    feedback.Spread{Median: 2, P95: 2, Max: 2},
		PourVertices: feedback.Spread{Median: 8, P95: 8, Max: 8},
		Points:       measureGrid * measureGrid,
		// The pour everywhere, and the pad too at four of 4,096 centres.
		Candidates:     feedback.Spread{Median: 1, P95: 1, Max: 2},
		PourCandidates: feedback.Spread{Median: 1, P95: 1, Max: 1},
		// Every centre lies inside the outline, so each move walks the outline's 4 edges and the hole's 4.
		PourEdges: feedback.Spread{Median: 8, P95: 8, Max: 8},
	}
	if *got != want {
		t.Errorf("measureLoad = %+v\nwant %+v", *got, want)
	}
}

// TestPourEdgesStopAtTheHoleThatHoldsThePoint follows pointInRings: outside the outline it walks the
// outline alone, and inside it walks holes until one holds the point.
func TestPourEdgesStopAtTheHoleThatHoldsThePoint(t *testing.T) {
	rings := []*geom.Polyline{square(0, 0, 100, 100), square(10, 10, 20, 20), square(30, 30, 40, 40), square(50, 50, 60, 60)}
	for _, c := range []struct {
		x, y float64
		want int64
	}{{150, 50, 4}, {15, 15, 8}, {35, 35, 12}, {80, 80, 16}} {
		if got := pourEdgesWalked(rings, c.x, c.y); got != c.want {
			t.Errorf("at (%v, %v) walked %d edges, want %d", c.x, c.y, got, c.want)
		}
	}
}
