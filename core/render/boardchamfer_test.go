package render

import (
	"regexp"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// chamferBoard is a 40 by 20 mm board with two 1.7 mm chamfered pads, as royalblue54L-feather has
// (agni 2095). J1.1 on the front is cut on all four corners. J2.3 on the back copies J1.3: the
// reader keeps its corners at top_left, top_right and bottom_left at 90 degrees in its footprint,
// and kicad-cli's Gerber draws its uncut corner at the board's top left.
func chamferBoard() *geom.BoardGeometry {
	const mm = 1_000_000
	pt := func(x, y float64) *geom.Point { return &geom.Point{X: int64(x * mm), Y: int64(y * mm)} }
	all := &geom.Chamfer{Ratio: 0.25, Corners: []string{"top_left", "top_right", "bottom_left", "bottom_right"}}
	three := &geom.Chamfer{Ratio: 0.25, Corners: []string{"top_left", "top_right", "bottom_left"}}
	return &geom.BoardGeometry{
		UnitNm:  1,
		Outline: &geom.BoardOutline{Paths: []*geom.Polyline{{Points: []*geom.Point{pt(0, 0), pt(40, 0), pt(40, 20), pt(0, 20), pt(0, 0)}}}},
		Placements: []*geom.ComponentPlacement{
			{
				RefDes: "J1", At: pt(10, 10), Layer: "F.Cu",
				Pads: []*geom.Pad{{Number: "1", At: pt(0, 0), RotationDeg: 90, Shape: "roundrect", Size: pt(1.7, 1.7), Layers: []string{"F.Cu"}, Net: "VBAT", Chamfer: all}},
			},
			{
				RefDes: "J2", At: pt(20, 10), Layer: "B.Cu", Mirror: true,
				Pads: []*geom.Pad{{Number: "3", At: pt(0, 0), RotationDeg: 90, Shape: "roundrect", Size: pt(1.7, 1.7), Layers: []string{"B.Cu"}, Net: "VBAT", Chamfer: three}},
			},
		},
	}
}

// A chamfered pad packs with its corners cut. A point 0.1 mm in from a cut corner is outside the
// pad. J2.3's top-left corner is rounded, as KiCad rounds a roundrect's uncut corners. Its point
// sits 0.15 mm in on each axis, inside the arc and inside the triangle a cut would remove.
func TestAChamferedPadPacksWithItsCornersCut(t *testing.T) {
	pads := map[string][][2]int64{}
	for _, p := range worldPrims(PackBoard(chamferBoard())) {
		if p.kind == primTriangles && p.key[3] != "" {
			pads[p.key[0]+"."+p.key[3]] = append(pads[p.key[0]+"."+p.key[3]], p.pts...)
		}
	}
	if len(pads["J1.1"]) == 0 || len(pads["J2.3"]) == 0 {
		t.Fatalf("packed pads %v, want J1.1 and J2.3", pads)
	}
	for _, c := range []struct {
		pad  string
		x, y float64
		in   bool
	}{
		{"J1.1", 10.75e6, 10.75e6, false},
		{"J1.1", 9.25e6, 9.25e6, false},
		{"J1.1", 10e6, 10.8e6, true},
		{"J1.1", 10.8e6, 10e6, true},
		{"J2.3", 19.3e6, 10.7e6, true},
		{"J2.3", 20.75e6, 10.75e6, false},
		{"J2.3", 19.25e6, 9.25e6, false},
		{"J2.3", 20.75e6, 9.25e6, false},
	} {
		if got := inTriangles(pads[c.pad], c.x, c.y); got != c.in {
			t.Errorf("%s at (%.2f, %.2f) mm: in the pad = %v, want %v", c.pad, c.x/1e6, c.y/1e6, got, c.in)
		}
	}
}

var sidePolygon = regexp.MustCompile(`<g class="copper-(front|back)"[^>]*>\s*<polygon points="([^"]*)"`)

// A chamfered pad draws in the SVG as a polygon. J1.1, cut on four corners, is an octagon. J2.3 has
// three cuts of two points each and a rounded corner of five.
func TestAChamferedPadDrawsAsAPolygonInTheSVG(t *testing.T) {
	got := map[string]int{}
	for _, m := range sidePolygon.FindAllStringSubmatch(BoardSVG(chamferBoard()), -1) {
		got[m[1]] = len(strings.Fields(m[2]))
	}
	if got["front"] != 8 || got["back"] != 11 {
		t.Errorf("the pads draw as polygons of %v points, want 8 for J1.1 on the front and 11 for J2.3 on the back", got)
	}
}

// A padstack land with a chamfer packs with its corners cut too. J3.1's F.Cu land cuts its bottom
// left at 0.25 and keeps its other corners square.
func TestAChamferedPadstackLandPacksWithItsCornerCut(t *testing.T) {
	const mm = 1_000_000
	b := chamferBoard()
	b.Padstacks = []*geom.Padstack{{Id: "padstack-1", Layers: []*geom.PadstackLayer{{
		Layer: "F.Cu",
		Pad:   &geom.PadShape{Shape: "rect", Size: &geom.Point{X: 2 * mm, Y: 2 * mm}, Chamfer: &geom.Chamfer{Ratio: 0.25, Corners: []string{"bottom_left"}}},
	}}}}
	b.Placements = append(b.Placements, &geom.ComponentPlacement{
		RefDes: "J3", At: &geom.Point{X: 30 * mm, Y: 10 * mm}, Layer: "F.Cu",
		Pads: []*geom.Pad{{Number: "1", At: &geom.Point{}, Shape: "rect", Size: &geom.Point{X: 2 * mm, Y: 2 * mm}, Layers: []string{"F.Cu"}, Padstack: "padstack-1"}},
	})
	var land [][2]int64
	for _, p := range worldPrims(PackBoard(b)) {
		if p.kind == primTriangles && p.key[0] == "J3" {
			land = append(land, p.pts...)
		}
	}
	for _, c := range []struct {
		x, y float64
		in   bool
	}{
		{29.1e6, 9.1e6, false},
		{30.9e6, 9.1e6, true},
		{29.1e6, 10.9e6, true},
		{30.9e6, 10.9e6, true},
	} {
		if got := inTriangles(land, c.x, c.y); got != c.in {
			t.Errorf("J3.1 at (%.1f, %.1f) mm: in the land = %v, want %v", c.x/1e6, c.y/1e6, got, c.in)
		}
	}
}

// A roundrect draws its corners at its round_ratio (agni 2105). Unset is a quarter of the smaller
// side, and 0 is a square corner. A 2 mm pad at the default rounds by 0.5 mm, so the SVG rect
// carries an rx. At 0 it carries none. A chamfered pad at 0 keeps its uncut corner square, so
// J2.3's polygon has six points for its three cuts and one for its square corner.
func TestARoundrectDrawsItsRoundRatio(t *testing.T) {
	const mm = 1_000_000
	zero := 0.0
	// The 2 mm pad on this 10 mm board is the only rect 320 pixels wide.
	rx := regexp.MustCompile(`<rect[^>]*width="320.000"[^>]*>`)
	for _, c := range []struct {
		ratio  *float64
		wantRx bool
	}{{nil, true}, {&zero, false}} {
		b := &geom.BoardGeometry{
			UnitNm:  1,
			Outline: &geom.BoardOutline{Paths: []*geom.Polyline{{Points: []*geom.Point{{}, {X: 10 * mm}, {X: 10 * mm, Y: 10 * mm}, {Y: 10 * mm}, {}}}}},
			Placements: []*geom.ComponentPlacement{{RefDes: "R1", At: &geom.Point{X: 5 * mm, Y: 5 * mm}, Layer: "F.Cu",
				Pads: []*geom.Pad{{Number: "1", At: &geom.Point{}, Shape: "roundrect", Size: &geom.Point{X: 2 * mm, Y: 2 * mm}, Layers: []string{"F.Cu"}, Net: "N", RoundRatio: c.ratio}}}},
		}
		svg := BoardSVG(b)
		m := rx.FindString(svg)
		if m == "" {
			t.Fatalf("ratio %v: no pad rect in the SVG", c.ratio)
		}
		if got := strings.Contains(m, ` rx="`); got != c.wantRx {
			t.Errorf("ratio %v: pad rect %s has rx = %v, want %v", c.ratio, m, got, c.wantRx)
		}
	}

	b := chamferBoard()
	b.Placements[1].Pads[0].RoundRatio = &zero
	got := map[string]int{}
	for _, m := range sidePolygon.FindAllStringSubmatch(BoardSVG(b), -1) {
		got[m[1]] = len(strings.Fields(m[2]))
	}
	if got["back"] != 7 {
		t.Errorf("J2.3 at round_ratio 0 draws a polygon of %d points, want 7", got["back"])
	}
}
