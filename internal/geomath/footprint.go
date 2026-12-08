package geomath

import "math"

// FootprintSize is how big a placed part's footprint is along its own axes, in its board's units
// (agni issue 2173). Pads is the box around its pads' copper, and Courtyard the box around its
// courtyard when it has one. Each box is length then width, the longer side first, so a part reads
// the same at any rotation.
//
// component.footprint_size and GetBoardFeatures' parts both measure with FootprintExtent, so a query
// and the viewer's Properties agree. testdata/footprintsize.json holds its cases.
type FootprintSize struct {
	Pads         [2]float64
	Courtyard    [2]float64
	HasCourtyard bool
}

// FootprintExtent measures a part's footprint along its own axes. rotationDeg and back are its
// placement's: the board turns the footprint by rotationDeg and then mirrors it across X when it sits
// on the back. Measuring along the board's axes would make a 0402 turned 45 degrees read 1.1 mm
// square, so the outlines are turned back first. A mirror changes no length, so a back part is turned
// back the other way and not mirrored.
func FootprintExtent(p *Part, rotationDeg float64, back bool) FootprintSize {
	turn := -rotationDeg
	if back {
		turn = rotationDeg
	}
	s, c := math.Sincos(turn * math.Pi / 180)
	box := func(os []Outline) [2]float64 {
		lo := [2]float64{math.Inf(1), math.Inf(1)}
		hi := [2]float64{math.Inf(-1), math.Inf(-1)}
		for _, o := range os {
			add := func(q [2]float64) {
				x, y := q[0]*c-q[1]*s, q[0]*s+q[1]*c
				lo = [2]float64{min(lo[0], x-o.Round), min(lo[1], y-o.Round)}
				hi = [2]float64{max(hi[0], x+o.Round), max(hi[1], y+o.Round)}
			}
			for _, path := range o.Paths {
				for _, q := range path {
					add(q)
				}
			}
			for _, region := range o.Regions {
				for _, ring := range region {
					for _, q := range ring {
						add(q)
					}
				}
			}
		}
		if lo[0] > hi[0] {
			return [2]float64{}
		}
		a, b := hi[0]-lo[0], hi[1]-lo[1]
		return [2]float64{max(a, b), min(a, b)}
	}
	out := FootprintSize{Pads: box(p.Pads)}
	if p.Courtyard != nil {
		out.Courtyard, out.HasCourtyard = box([]Outline{*p.Courtyard}), true
	}
	return out
}
