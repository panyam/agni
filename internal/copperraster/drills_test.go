package copperraster

import (
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A slotted hole rasterizes as a stadium (agni 2068). The board has one through pad at (10, 10) mm
// with a 0.6 by 1.65 mm slot standing upright, and one round 0.6 mm via at (20, 10) mm. At 0.05 mm
// a pixel, a point 0.6 mm up the slot's axis is drilled, and so is the slot's centre. A point 0.4 mm
// beside it is not, and neither is 0.6 mm up from the round via.
func TestASlotRasterizesAsAStadium(t *testing.T) {
	const mm = 1_000_000
	g := &geom.BoardGeometry{
		UnitNm: 1,
		Placements: []*geom.ComponentPlacement{{
			RefDes: "J1", At: &geom.Point{X: 10 * mm, Y: 10 * mm},
			Pads: []*geom.Pad{{
				Number: "SH", At: &geom.Point{}, Shape: "oval", Size: &geom.Point{X: 1 * mm, Y: 2.05 * mm}, Layers: []string{"*.Cu"},
				Drill: 600_000, DrillSlot: &geom.DrillSlot{Length: 1_650_000, RotationDeg: 90},
			}},
		}},
		Nets: []*geom.NetCopper{{Net: "GND", Vias: []*geom.Via{{At: &geom.Point{X: 20 * mm, Y: 10 * mm}, Size: 1 * mm, Drill: 600_000}}}},
	}
	b := New(0, 0, 30*mm, 20*mm, 50_000)
	DrawBoardDrills(g, b)
	px := func(v float64) int { return int(v * mm / 50_000) }
	for _, c := range []struct {
		what string
		x, y float64
		in   bool
	}{
		{"the slot's centre", 10, 10, true},
		{"0.6 mm up the slot's axis", 10, 10.6, true},
		{"0.6 mm down the slot's axis", 10, 9.4, true},
		{"0.4 mm beside the slot", 10.4, 10, false},
		{"the round via's centre", 20, 10, true},
		{"0.6 mm up from the round via", 20, 10.6, false},
	} {
		if got := b.Get(px(c.x), px(c.y)); got != c.in {
			t.Errorf("%s at (%v, %v) mm: drilled = %v, want %v", c.what, c.x, c.y, got, c.in)
		}
	}
}
