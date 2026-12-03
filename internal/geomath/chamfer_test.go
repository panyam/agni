package geomath

import (
	"math"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A 1.7 mm square with all four corners cut at 0.25 is an octagon. Each cut runs 0.425 mm along
// both sides from its corner, as KiCad draws royalblue54L-feather's J2.1 (agni 2095).
func TestChamferOutlineCutsEachNamedCorner(t *testing.T) {
	all := &geom.Chamfer{Ratio: 0.25, Corners: []string{"top_left", "top_right", "bottom_left", "bottom_right"}}
	got := ChamferOutline(1700, 1700, all, 0)
	want := [][2]float64{
		{-850, -425}, {-425, -850}, {425, -850}, {850, -425},
		{850, 425}, {425, 850}, {-425, 850}, {-850, 425},
	}
	if len(got) != len(want) {
		t.Fatalf("outline has %d points, want the octagon's %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if math.Abs(got[i][0]-want[i][0]) > 1e-9 || math.Abs(got[i][1]-want[i][1]) > 1e-9 {
			t.Errorf("point %d = %v, want %v", i, got[i], want[i])
		}
	}
}

// A corner the chamfer leaves out keeps the corner the shape word gives it. A rect keeps it square,
// so a pad cut on one corner has five points. A roundrect rounds it, so its point lies inside the
// square corner, on the arc of the rounding radius.
func TestChamferOutlineKeepsTheOtherCorners(t *testing.T) {
	one := &geom.Chamfer{Ratio: 0.2, Corners: []string{"top_right"}}
	sq := ChamferOutline(2000, 1000, one, 0)
	if len(sq) != 5 {
		t.Fatalf("one cut corner on a rect gave %d points, want 5: %v", len(sq), sq)
	}
	has := func(pts [][2]float64, x, y float64) bool {
		for _, p := range pts {
			if math.Abs(p[0]-x) < 1e-9 && math.Abs(p[1]-y) < 1e-9 {
				return true
			}
		}
		return false
	}
	for _, c := range [][2]float64{{-1000, -500}, {1000, -500}, {-1000, 500}, {1000, 300}, {800, 500}} {
		if !has(sq, c[0], c[1]) {
			t.Errorf("rect cut at top_right lacks %v: %v", c, sq)
		}
	}
	if has(sq, 1000, 500) {
		t.Errorf("rect cut at top_right keeps its top-right corner: %v", sq)
	}
	rounded := ChamferOutline(2000, 1000, one, 250)
	if has(rounded, -1000, -500) {
		t.Errorf("roundrect keeps a square bottom-left corner: %v", rounded)
	}
	// The arc's middle point sits on the radius about the corner's centre (-750, -250).
	r := 250 / math.Sqrt2
	if !hasNear(rounded, -750-r, -250-r) {
		t.Errorf("roundrect's bottom-left corner lacks its arc midpoint (%v, %v): %v", -750-r, -250-r, rounded)
	}
	if !has(rounded, 1000, 300) || !has(rounded, 800, 500) {
		t.Errorf("roundrect lost its cut at top_right: %v", rounded)
	}
}

// No corner named means no outline, so the caller draws the shape word.
func TestChamferOutlineWithNoCornersIsNil(t *testing.T) {
	if got := ChamferOutline(1000, 1000, &geom.Chamfer{Ratio: 0.25}, 0); got != nil {
		t.Errorf("no corners gave %v, want nil", got)
	}
	if got := ChamferOutline(1000, 1000, nil, 0); got != nil {
		t.Errorf("nil chamfer gave %v, want nil", got)
	}
}

func hasNear(pts [][2]float64, x, y float64) bool {
	for _, p := range pts {
		if math.Abs(p[0]-x) < 1e-6 && math.Abs(p[1]-y) < 1e-6 {
			return true
		}
	}
	return false
}

// Mirroring a shape in x swaps its left and right corners and keeps their order.
func TestMirrorChamferSwapsLeftAndRight(t *testing.T) {
	got := MirrorChamfer(&geom.Chamfer{Ratio: 0.25, Corners: []string{"top_left", "top_right", "bottom_right"}})
	if got.GetRatio() != 0.25 || len(got.GetCorners()) != 3 ||
		got.GetCorners()[0] != "top_left" || got.GetCorners()[1] != "top_right" || got.GetCorners()[2] != "bottom_left" {
		t.Errorf("mirrored chamfer = %v, want 0.25 at top_left, top_right and bottom_left", got)
	}
	if MirrorChamfer(nil) != nil {
		t.Error("mirroring no chamfer gave one")
	}
}
