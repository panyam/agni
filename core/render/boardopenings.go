package render

import (
	"math"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"google.golang.org/protobuf/proto"
)

// padOpening is one pad's window on one solder mask or paste layer (agni issue 2226). pad is shaped
// and sized as the window draws, its margin applied.
type padOpening struct {
	pl    *geom.ComponentPlacement
	pad   *geom.Pad
	layer string
}

// padOpenings lists every pad's windows on the board's mask and paste layers, in placement order,
// then each untented via's.
// A copper pad opens the mask by its mask margin and takes paste by its paste margin, on each mask
// and paste layer its layers name. A pad in openings, which has no copper, opens at its own size, as
// KiCad draws it.
func padOpenings(b *geom.BoardGeometry) []padOpening {
	var out []padOpening
	for _, pl := range b.GetPlacements() {
		for _, pad := range pl.GetPads() {
			for _, ly := range openingLayers(pad.GetLayers()) {
				var g *geom.Pad
				if strings.HasSuffix(ly, ".Mask") {
					g = grownPad(pad, pad.GetMaskMargin(), pad.GetMaskMargin())
				} else {
					g = grownPad(pad, pad.GetPasteMargin().GetX(), pad.GetPasteMargin().GetY())
				}
				if g != nil {
					out = append(out, padOpening{pl: pl, pad: g, layer: ly})
				}
			}
		}
		for _, pad := range pl.GetOpenings() {
			for _, ly := range openingLayers(pad.GetLayers()) {
				if g := grownPad(pad, 0, 0); g != nil {
					out = append(out, padOpening{pl: pl, pad: g, layer: ly})
				}
			}
		}
	}
	// A via the mask leaves open on a side has a round window there, its land grown by its mask
	// margin (agni issue 2231). It draws as a pad of a placement at the via's centre.
	for _, nc := range b.GetNets() {
		for _, v := range nc.GetVias() {
			if len(v.GetMaskLayers()) == 0 {
				continue
			}
			d := v.GetSize() + 2*v.GetMaskMargin()
			if d <= 0 {
				continue
			}
			pl := &geom.ComponentPlacement{At: v.GetAt()}
			for _, ly := range v.GetMaskLayers() {
				out = append(out, padOpening{pl: pl, pad: &geom.Pad{Shape: "circle", Size: &geom.Point{X: d, Y: d}}, layer: ly})
			}
		}
	}
	return out
}

// openingLayers lists the mask and paste layers a pad's layers name, a wildcard naming both sides.
func openingLayers(layers []string) []string {
	var out []string
	for _, l := range layers {
		switch l {
		case "F.Mask", "B.Mask", "F.Paste", "B.Paste":
			out = append(out, l)
		case "*.Mask":
			out = append(out, "F.Mask", "B.Mask")
		case "*.Paste":
			out = append(out, "F.Paste", "B.Paste")
		}
	}
	return out
}

// grownPad is a copy of pad grown by mx along x and my along y on each side, shrunk by a negative
// margin, as its window draws. A rect grown outward takes corners rounded by the margin and a
// roundrect's corner radius grows with it, as KiCad inflates a pad's shape. A roundrect shrunk keeps
// its corner ratio, as KiCad's paste windows do. A chamfered pad grown
// draws as its plain rectangle. A window that shrinks to nothing is nil. The copy has no hole and
// no padstack, since a window is one shape on one layer.
func grownPad(pad *geom.Pad, mx, my int64) *geom.Pad {
	g := proto.Clone(pad).(*geom.Pad)
	g.Drill, g.DrillSlot, g.Padstack = 0, nil, ""
	if mx == 0 && my == 0 {
		return g
	}
	w, h := pad.GetSize().GetX(), pad.GetSize().GetY()
	if pad.GetShape() == "circle" {
		my = mx
	}
	nw, nh := w+2*mx, h+2*my
	if nw <= 0 || nh <= 0 {
		return nil
	}
	g.Size = &geom.Point{X: nw, Y: nh}
	g.Chamfer = nil
	short := float64(min(nw, nh))
	switch pad.GetShape() {
	case "rect":
		if m := min(mx, my); m > 0 {
			g.Shape = "roundrect"
			r := math.Min(0.5, float64(m)/short)
			g.RoundRatio = &r
		}
	case "roundrect":
		// A window grown outward rounds its corners by the margin as well. One shrunk keeps the pad's
		// ratio, as KiCad shrinks a roundrect, so the ratio carries over unchanged.
		if m := min(mx, my); m > 0 {
			ratio := 0.25
			if pad.RoundRatio != nil {
				ratio = *pad.RoundRatio
			}
			r := math.Min(0.5, (ratio*float64(min(w, h))+float64(m))/short)
			g.RoundRatio = &r
		}
	}
	return g
}
