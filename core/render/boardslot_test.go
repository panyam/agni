package render

import (
	"math"
	"regexp"
	"strconv"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// slotBoard is a 30 by 20 mm board with one slotted through pad and one slotted via, in
// nanometres. The pad's slot is 0.6 by 1.65 mm and stands upright, as Jetson's shield slots do. The
// via's runs along x (agni 2068).
func slotBoard() *geom.BoardGeometry {
	const mm = 1_000_000
	pt := func(x, y float64) *geom.Point { return &geom.Point{X: int64(x * mm), Y: int64(y * mm)} }
	return &geom.BoardGeometry{
		UnitNm:  1,
		Outline: &geom.BoardOutline{Paths: []*geom.Polyline{{Points: []*geom.Point{pt(0, 0), pt(30, 0), pt(30, 20), pt(0, 20), pt(0, 0)}}}},
		Placements: []*geom.ComponentPlacement{{
			RefDes: "J1", At: pt(10, 10), Layer: "F.Cu",
			Pads: []*geom.Pad{{
				Number: "SH", At: pt(0, 0), Shape: "oval", Size: pt(1, 2.05), Layers: []string{"*.Cu"},
				Drill: 600_000, DrillSlot: &geom.DrillSlot{Length: 1_650_000, RotationDeg: 90}, Net: "GND",
			}},
		}},
		Nets: []*geom.NetCopper{{Net: "GND", Vias: []*geom.Via{{
			At: pt(20, 10), Size: 1_000_000, Drill: 600_000, DrillSlot: &geom.DrillSlot{Length: 1_650_000},
			LayerFrom: "F.Cu", LayerTo: "B.Cu",
		}}}},
	}
}

// inTriangles reports whether a board point lies in any of the triangles, each three points in turn.
func inTriangles(pts [][2]int64, x, y float64) bool {
	side := func(a, b [2]int64) float64 {
		return (float64(b[0])-float64(a[0]))*(y-float64(a[1])) - (float64(b[1])-float64(a[1]))*(x-float64(a[0]))
	}
	for i := 0; i+2 < len(pts); i += 3 {
		d1, d2, d3 := side(pts[i], pts[i+1]), side(pts[i+1], pts[i+2]), side(pts[i+2], pts[i])
		if (d1 >= 0 && d2 >= 0 && d3 >= 0) || (d1 <= 0 && d2 <= 0 && d3 <= 0) {
			return true
		}
	}
	return false
}

// A slotted hole packs as a stadium. A point 0.6 mm along the slot's axis from its centre lies in
// the slot and outside the 0.3 mm circle a round hole of the slot's width would cut (agni 2068).
func TestASlotPacksAsAStadium(t *testing.T) {
	var holes [][2]int64
	for _, p := range worldPrims(PackBoard(slotBoard())) {
		if p.group == groupBoardHole {
			holes = append(holes, p.pts...)
		}
	}
	if len(holes) == 0 {
		t.Fatal("no hole triangles packed")
	}
	for _, c := range []struct {
		what string
		x, y float64
		in   bool
	}{
		{"the pad's slot along its axis", 10e6, 10.6e6, true},
		{"the pad's slot at its centre", 10e6, 10e6, true},
		{"beside the pad's slot", 10.4e6, 10e6, false},
		{"the via's slot along its axis", 20.6e6, 10e6, true},
		{"beside the via's slot", 20e6, 10.4e6, false},
	} {
		if got := inTriangles(holes, c.x, c.y); got != c.in {
			t.Errorf("%s at (%.1f, %.1f) mm: in a hole = %v, want %v", c.what, c.x/1e6, c.y/1e6, got, c.in)
		}
	}
}

var pageRect = regexp.MustCompile(`<rect x="[-\d.]+" y="[-\d.]+" width="([\d.]+)" height="([\d.]+)" rx="([\d.]+)"(?: transform="rotate\(([-\d.]+) [^"]*\)")? fill="` + regexp.QuoteMeta(DefaultStyle.Page) + `"`)

// A slotted hole draws in the SVG as a page-coloured rectangle as long as the slot, rounded to half
// its width, and turned to its axis. The pad's slot stands upright, so it turns a quarter turn, and
// the via's runs along x and does not turn (agni 2068).
func TestASlotDrawsAsAStadiumInTheSVG(t *testing.T) {
	ms := pageRect.FindAllStringSubmatch(BoardSVG(slotBoard()), -1)
	if len(ms) != 2 {
		t.Fatalf("drew %d page-coloured rounded rectangles, want the pad's slot and the via's", len(ms))
	}
	var turns []string
	for _, m := range ms {
		w, _ := strconv.ParseFloat(m[1], 64)
		h, _ := strconv.ParseFloat(m[2], 64)
		r, _ := strconv.ParseFloat(m[3], 64)
		if math.Abs(w/h-1.65/0.6) > 0.01 || math.Abs(r-h/2) > 0.001 {
			t.Errorf("slot %q is %v by %v with corners %v, want 1.65:0.6 with fully rounded ends", m[0], w, h, r)
		}
		turns = append(turns, m[4])
	}
	// The through copper draws the vias before the pads.
	if turns[0] != "" || turns[1] != "-90.000" {
		t.Errorf("slots turn %q, want the via's unturned and the pad's by -90 for the Y flip", turns)
	}
}
