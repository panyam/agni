package geomath

import (
	"math"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// SlotAngle is the angle a pad's slotted drill runs at on the board, CCW in the Y-up frame. The
// slot's rotation is in the pad's own frame (agni 2068). It adds to the pad's angle and the
// placement's, and a mirrored placement reflects the sum, as PadAngle does.
func SlotAngle(pl *geom.ComponentPlacement, pad *geom.Pad) float64 {
	a := pl.GetRotationDeg() + pad.GetRotationDeg() + pad.GetDrillSlot().GetRotationDeg()
	if pl.GetMirror() {
		a = -a
	}
	return NormDeg(a)
}

// SlotEnds gives the centres of a slot's two round ends. The slot is centred on (cx, cy) and runs
// at deg degrees CCW. It is then a stroke of the given width, with round ends, from one end centre
// to the other. A slot no longer than its width has both ends at its centre, and draws as a circle.
func SlotEnds(cx, cy float64, width, length int64, deg float64) (ax, ay, bx, by float64) {
	half := math.Max(0, float64(length-width)/2)
	s, c := math.Sincos(deg * math.Pi / 180)
	return cx - half*c, cy - half*s, cx + half*c, cy + half*s
}
