package geomath

import (
	"math"
	"slices"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// ChamferCorners is the order geom.Chamfer lists its corners in.
var ChamferCorners = []string{"top_left", "top_right", "bottom_left", "bottom_right"}

// chamferArcSegments is how many chords draw a rounded corner the chamfer leaves.
const chamferArcSegments = 4

// ChamferOutline is a w by h rectangle with the chamfer's corners cut, in the shape's own frame:
// centred on the origin, +y up, counter-clockwise from the left side's lower end (agni 2095). A cut
// runs ch.ratio * min(w, h) along each side from its corner, capped at half the smaller side. A
// corner the chamfer leaves out is rounded to radius round, or square when round is 0. It returns
// nil when the chamfer cuts no corner, and the caller then draws the shape word.
func ChamferOutline(w, h float64, ch *geom.Chamfer, round float64) [][2]float64 {
	if len(ch.GetCorners()) == 0 || w <= 0 || h <= 0 {
		return nil
	}
	short := math.Min(w, h)
	c := math.Min(ch.GetRatio()*short, short/2)
	if c <= 0 {
		return nil
	}
	round = math.Min(math.Max(round, 0), short/2)
	hw, hh := w/2, h/2
	// Each corner in counter-clockwise order, with its signs and the angle its rounding arc starts at.
	corners := []struct {
		name   string
		sx, sy float64
		from   float64
	}{
		{"bottom_left", -1, -1, math.Pi},
		{"bottom_right", 1, -1, 1.5 * math.Pi},
		{"top_right", 1, 1, 0},
		{"top_left", -1, 1, 0.5 * math.Pi},
	}
	var out [][2]float64
	for _, k := range corners {
		x, y := k.sx*hw, k.sy*hh
		switch {
		case slices.Contains(ch.GetCorners(), k.name):
			// Going counter-clockwise, the bottom-left and top-right corners are reached along a
			// vertical side, and the other two along a horizontal side.
			onSide, onNext := [2]float64{x, y - k.sy*c}, [2]float64{x - k.sx*c, y}
			if k.sx*k.sy < 0 {
				onSide, onNext = onNext, onSide
			}
			out = append(out, onSide, onNext)
		case round > 0:
			ox, oy := x-k.sx*round, y-k.sy*round
			for i := 0; i <= chamferArcSegments; i++ {
				t := k.from + 0.5*math.Pi*float64(i)/chamferArcSegments
				out = append(out, [2]float64{ox + round*math.Cos(t), oy + round*math.Sin(t)})
			}
		default:
			out = append(out, [2]float64{x, y})
		}
	}
	return out
}

// MirrorChamfer is the chamfer of a shape mirrored in x: its left and right corners swap. A reader
// whose source stores a back part's shapes already mirrored writes this, since the contract's
// placement mirrors them once more.
func MirrorChamfer(ch *geom.Chamfer) *geom.Chamfer {
	if ch == nil {
		return nil
	}
	swap := map[string]string{
		"top_left": "top_right", "top_right": "top_left",
		"bottom_left": "bottom_right", "bottom_right": "bottom_left",
	}
	set := map[string]bool{}
	for _, c := range ch.GetCorners() {
		set[swap[c]] = true
	}
	return &geom.Chamfer{Ratio: ch.GetRatio(), Corners: SortChamferCorners(set)}
}

// SortChamferCorners lists a set of corner names in ChamferCorners' order. A name outside it is
// dropped.
func SortChamferCorners(set map[string]bool) []string {
	var out []string
	for _, c := range ChamferCorners {
		if set[c] {
			out = append(out, c)
		}
	}
	return out
}

// DefaultRoundRatio is a roundrect's corner radius as a fraction of its smaller side when the
// source states none, as KiCad writes by default.
const DefaultRoundRatio = 0.25

// RoundRadius is the corner radius a pad shape word draws with, w by h in any unit (agni 2105). A
// "roundrect" rounds by ratio times its smaller side, or by DefaultRoundRatio when ratio is nil,
// capped at half that side. Every other shape word has square corners and returns 0.
func RoundRadius(shape string, w, h float64, ratio *float64) float64 {
	if shape != "roundrect" {
		return 0
	}
	r := DefaultRoundRatio
	if ratio != nil {
		r = *ratio
	}
	return math.Min(math.Max(r, 0), 0.5) * math.Min(w, h)
}
