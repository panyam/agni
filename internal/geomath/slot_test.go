package geomath

import (
	"math"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A pad's slot turns with the pad and with its placement, and a mirrored placement reflects the
// sum, as PadAngle does (agni 2068).
func TestSlotAngleComposesWithThePad(t *testing.T) {
	pad := &geom.Pad{RotationDeg: 30, DrillSlot: &geom.DrillSlot{Length: 1650, RotationDeg: 90}}
	if got := SlotAngle(&geom.ComponentPlacement{RotationDeg: 10}, pad); math.Abs(got-130) > 1e-9 {
		t.Errorf("SlotAngle = %v, want 130", got)
	}
	if got := SlotAngle(&geom.ComponentPlacement{RotationDeg: 10, Mirror: true}, pad); math.Abs(got-230) > 1e-9 {
		t.Errorf("mirrored SlotAngle = %v, want 230", got)
	}
}

// A slot's two end centres sit half its length less half its width from its centre, along its axis.
func TestSlotEndsRunAlongTheAxis(t *testing.T) {
	ax, ay, bx, by := SlotEnds(100, 200, 600, 1650, 90)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	if !near(ax, 100) || !near(ay, 200-525) || !near(bx, 100) || !near(by, 200+525) {
		t.Errorf("SlotEnds = (%v,%v) (%v,%v), want (100,-325) (100,725)", ax, ay, bx, by)
	}
	ax, ay, bx, by = SlotEnds(0, 0, 600, 400, 0)
	if ax != 0 || ay != 0 || bx != 0 || by != 0 {
		t.Errorf("a slot shorter than its width has both ends at its centre, got (%v,%v) (%v,%v)", ax, ay, bx, by)
	}
}
