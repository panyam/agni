package stackup

import (
	"math"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// PsPerMm is the speed of light's delay in vacuum, in picoseconds per millimetre.
const PsPerMm = 1e9 / 299_792_458.0

// Delay estimates how long a signal takes to cross one millimetre of a track of width widthNm on
// copper layer, in picoseconds, from the stack's thicknesses and dielectric constants (agni issue
// 2028). It is an estimate, not a field solve.
//
// A layer between two dielectrics is a stripline, and its signal travels in their dielectric, so its
// effective dielectric constant is their mean epsilon_r. An outer layer, with one dielectric under it
// and air over it, is a microstrip, and its effective constant comes from the usual closed form,
// (er+1)/2 + (er-1)/2 / sqrt(1 + 12h/w), with h the dielectric's thickness and w the track's width.
//
// ok is false when the stack does not name layer as copper, or lacks an epsilon_r the estimate
// needs, or a microstrip's dielectric has no thickness, so a caller leaves that layer's delay blank
// rather than guess.
func Delay(st *geom.Stackup, unitNm int64, layer string, widthNm int64) (ps float64, ok bool) {
	rows := st.GetLayers()
	at := -1
	for i, r := range rows {
		if r.GetKind() == "copper" && (r.GetLayer() == layer || r.GetName() == layer) {
			at = i
			break
		}
	}
	if at < 0 {
		return 0, false
	}
	// above and below are the nearest dielectric rows on each side, or nil past an outer layer.
	near := func(step int) *geom.StackLayer {
		for i := at + step; i >= 0 && i < len(rows); i += step {
			switch rows[i].GetKind() {
			case "dielectric":
				return rows[i]
			case "copper":
				return nil
			}
		}
		return nil
	}
	above, below := near(-1), near(+1)
	switch {
	case above != nil && below != nil:
		if above.EpsilonR == nil || below.EpsilonR == nil {
			return 0, false
		}
		return PsPerMm * math.Sqrt((above.GetEpsilonR()+below.GetEpsilonR())/2), true
	case above != nil || below != nil:
		d := above
		if d == nil {
			d = below
		}
		if d.EpsilonR == nil || d.Thickness == nil || widthNm <= 0 {
			return 0, false
		}
		er := d.GetEpsilonR()
		h := float64(d.GetThickness() * unitNm)
		eff := (er+1)/2 + (er-1)/2/math.Sqrt(1+12*h/float64(widthNm))
		return PsPerMm * math.Sqrt(eff), true
	}
	return 0, false
}

// Span is the distance in the stack's units from the middle of copper layer from to the middle of
// copper layer to, which is a via barrel's length between them (agni issue 2061). It adds half of
// each end layer's copper and every copper and dielectric row between them, as KiCad's
// BOARD_STACKUP::GetLayerDistance does. The layers may come in either order, and a layer to itself
// spans zero.
//
// ok is false when the stack does not name either layer as copper, or a row in the span has no
// thickness, so a caller leaves the barrel blank rather than report a short one.
func Span(st *geom.Stackup, from, to string) (span int64, ok bool) {
	rows := st.GetLayers()
	find := func(layer string) int {
		for i, r := range rows {
			if layer != "" && r.GetKind() == "copper" && (r.GetLayer() == layer || r.GetName() == layer) {
				return i
			}
		}
		return -1
	}
	a, b := find(from), find(to)
	if a < 0 || b < 0 {
		return 0, false
	}
	if a == b {
		return 0, true
	}
	if a > b {
		a, b = b, a
	}
	for i := a; i <= b; i++ {
		r := rows[i]
		if r.GetKind() != "copper" && r.GetKind() != "dielectric" {
			continue
		}
		if r.Thickness == nil {
			return 0, false
		}
		if i == a || i == b {
			span += r.GetThickness() / 2
		} else {
			span += r.GetThickness()
		}
	}
	return span, true
}
