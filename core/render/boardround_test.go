package render

import (
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// roundBoard is a 20 by 10 mm board with three pads, each at a whole millimetre. R1.1 is a 2 mm
// roundrect at the default ratio, so its corners round by 0.5 mm. R2.1 is the same pad at ratio 0. J1.1
// is a 3 by 1 mm oval turned 90 degrees, so it stands 3 mm tall with round ends.
func roundBoard() *geom.BoardGeometry {
	const mm = 1_000_000
	pt := func(x, y float64) *geom.Point { return &geom.Point{X: int64(x * mm), Y: int64(y * mm)} }
	zero := 0.0
	pad := func(shape string, size *geom.Point, ratio *float64, rot float64) []*geom.Pad {
		return []*geom.Pad{{Number: "1", At: pt(0, 0), RotationDeg: rot, Shape: shape, Size: size, Layers: []string{"F.Cu"}, Net: "N", RoundRatio: ratio}}
	}
	return &geom.BoardGeometry{
		UnitNm:  1,
		Outline: &geom.BoardOutline{Paths: []*geom.Polyline{{Points: []*geom.Point{pt(0, 0), pt(20, 0), pt(20, 10), pt(0, 10), pt(0, 0)}}}},
		Placements: []*geom.ComponentPlacement{
			{RefDes: "R1", At: pt(5, 5), Layer: "F.Cu", Pads: pad("roundrect", pt(2, 2), nil, 0)},
			{RefDes: "R2", At: pt(10, 5), Layer: "F.Cu", Pads: pad("roundrect", pt(2, 2), &zero, 0)},
			{RefDes: "J1", At: pt(15, 5), Layer: "F.Cu", Pads: pad("oval", pt(3, 1), nil, 90)},
		},
	}
}

// packedPads collects each pad's packed triangles, keyed "R1.1".
func packedPads(b *geom.BoardGeometry) map[string][][2]int64 {
	pads := map[string][][2]int64{}
	for _, p := range worldPrims(PackBoard(b)) {
		if p.kind == primTriangles && p.key[3] != "" {
			pads[p.key[0]+"."+p.key[3]] = append(pads[p.key[0]+"."+p.key[3]], p.pts...)
		}
	}
	return pads
}

// The packed render rounds a roundrect's corners by its round ratio and an oval's ends by half its
// short side, as the SVG draws them (agni 2114). A point 0.05 mm in from a rounded corner is outside
// the pad, and a point inside the arc is in. A roundrect at ratio 0 keeps its square corner.
func TestRoundedPadsPackWithTheirCornersRounded(t *testing.T) {
	pads := packedPads(roundBoard())
	for _, c := range []struct {
		pad  string
		x, y float64
		in   bool
	}{
		{"R1.1", 4.05, 4.05, false},
		{"R1.1", 5.95, 5.95, false},
		{"R1.1", 4.6, 4.6, true},
		{"R1.1", 5, 4.05, true},
		{"R1.1", 4.05, 5, true},
		{"R2.1", 9.05, 4.05, true},
		{"R2.1", 10.95, 5.95, true},
		{"J1.1", 15.45, 6.45, false},
		{"J1.1", 14.55, 3.55, false},
		{"J1.1", 15, 6.45, true},
		{"J1.1", 15.45, 5, true},
	} {
		if len(pads[c.pad]) == 0 {
			t.Fatalf("no packed triangles for %s in %v", c.pad, pads)
		}
		if got := inTriangles(pads[c.pad], c.x*1e6, c.y*1e6); got != c.in {
			t.Errorf("%s at (%.2f, %.2f) mm: in the pad = %v, want %v", c.pad, c.x, c.y, got, c.in)
		}
	}
}

// A padstack land rounds as a pad does. J2.1's F.Cu land is a 3 by 1 mm oval, unturned.
func TestARoundedPadstackLandPacksRounded(t *testing.T) {
	const mm = 1_000_000
	b := roundBoard()
	b.Padstacks = []*geom.Padstack{{Id: "padstack-1", Layers: []*geom.PadstackLayer{{
		Layer: "F.Cu",
		Pad:   &geom.PadShape{Shape: "oval", Size: &geom.Point{X: 3 * mm, Y: 1 * mm}},
	}}}}
	b.Placements = append(b.Placements, &geom.ComponentPlacement{
		RefDes: "J2", At: &geom.Point{X: 5 * mm, Y: 8 * mm}, Layer: "F.Cu",
		Pads: []*geom.Pad{{Number: "1", At: &geom.Point{}, Shape: "oval", Size: &geom.Point{X: 3 * mm, Y: 1 * mm}, Layers: []string{"F.Cu"}, Padstack: "padstack-1"}},
	})
	land := packedPads(b)["J2.1"]
	if len(land) == 0 {
		t.Fatal("no packed triangles for J2.1")
	}
	for _, c := range []struct {
		x, y float64
		in   bool
	}{
		{3.55, 7.55, false},
		{6.45, 8.45, false},
		{3.55, 8, true},
		{5, 7.55, true},
	} {
		if got := inTriangles(land, c.x*1e6, c.y*1e6); got != c.in {
			t.Errorf("J2.1 at (%.2f, %.2f) mm: in the land = %v, want %v", c.x, c.y, got, c.in)
		}
	}
}
