package render

import (
	"regexp"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// holedLogoBoard is a 40 by 20 mm board with one filled B.SilkS graphic, a 10 mm square from (10, 5)
// with a 4 mm square void in its middle, as an Allegro logo is a filled shape with voids (agni issue
// 2105).
func holedLogoBoard() *geom.BoardGeometry {
	const mm = 1_000_000
	pt := func(x, y float64) *geom.Point { return &geom.Point{X: int64(x * mm), Y: int64(y * mm)} }
	return &geom.BoardGeometry{
		UnitNm:  1,
		Outline: &geom.BoardOutline{Paths: []*geom.Polyline{{Points: []*geom.Point{pt(0, 0), pt(40, 0), pt(40, 20), pt(0, 20), pt(0, 0)}}}},
		Graphics: []*geom.BoardGraphic{{
			Layer: "B.SilkS",
			Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Fill: geom.Shape_FILL_OUTLINE,
				Points: []*geom.Point{pt(10, 5), pt(20, 5), pt(20, 15), pt(10, 15)}},
			Holes: []*geom.Polyline{{Points: []*geom.Point{pt(13, 8), pt(17, 8), pt(17, 12), pt(13, 12)}}},
		}},
	}
}

// A filled graphic packs as triangles that cover the shape and leave its hole empty.
func TestAFilledGraphicPacksLessItsHoles(t *testing.T) {
	var fill [][2]int64
	for _, p := range worldPrims(PackBoard(holedLogoBoard())) {
		if p.kind == primTriangles {
			fill = append(fill, p.pts...)
		}
	}
	if len(fill) == 0 {
		t.Fatal("the filled graphic packs no triangles")
	}
	for _, c := range []struct {
		x, y float64
		in   bool
	}{
		{11e6, 6e6, true},
		{19e6, 14e6, true},
		{15e6, 10e6, false},
		{25e6, 10e6, false},
	} {
		if got := inTriangles(fill, c.x, c.y); got != c.in {
			t.Errorf("(%.0f, %.0f) mm: filled = %v, want %v", c.x/1e6, c.y/1e6, got, c.in)
		}
	}
}

var evenOddPath = regexp.MustCompile(`<path d="M [^"]* Z M [^"]* Z" fill="([^"]*)" fill-rule="evenodd"`)

// A filled graphic with a hole draws in the SVG as one path of two rings, filled even-odd.
func TestAFilledGraphicDrawsItsHolesEvenOddInTheSVG(t *testing.T) {
	m := evenOddPath.FindStringSubmatch(BoardSVG(holedLogoBoard()))
	if m == nil {
		t.Fatal("no even-odd path of two rings in the SVG")
	}
	if m[1] == "none" {
		t.Errorf("the path's fill is %q, want the silkscreen color", m[1])
	}
}
