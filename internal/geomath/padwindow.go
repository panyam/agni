package geomath

import (
	"math"
	"slices"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// WindowTolNm is how far a window's margin may differ between its two axes and still read as one
// mask margin. It is a micrometre, the precision of KiCad's and Allegro's exports.
const WindowTolNm = 1000

// TakeWindow sets a mask or paste window, which a reader found as its own feature, on the copper
// pad it opens (agni issue 2231). The contract states a copper pad's windows as margins past its
// land (agni issue 2226), and the renderer grows the land by them. So the window becomes a margin
// only when the renderer would grow the land into this same shape. Then the pad lists layer, and
// TakeWindow says true. Otherwise the pad is unchanged, and the caller keeps the window as an
// opening at its own shape and size.
//
// The caller has checked that the window sits on the land's centre. win's shape, size and turn are
// in the same frame as pad's. A circle or an oval grows or shrinks by any margin. A rect or a
// roundrect may only shrink or stay as it is, since the renderer rounds the corners of a rect it
// grows, and the source draws a grown window with its own corners. A mask margin is the same on
// both axes, and a pad has one mask margin and one paste margin, so a second window on another
// side must agree with the first.
func TakeWindow(pad, win *geom.Pad, layer string) bool {
	if pad.GetShape() == "" || win.GetShape() != pad.GetShape() || slices.Contains(pad.GetLayers(), layer) {
		return false
	}
	if t := math.Mod(math.Abs(win.GetRotationDeg()-pad.GetRotationDeg()), 360); t > 0.01 && t < 359.99 {
		return false
	}
	dw := win.GetSize().GetX() - pad.GetSize().GetX()
	dh := win.GetSize().GetY() - pad.GetSize().GetY()
	mx, my := dw/2, dh/2
	switch pad.GetShape() {
	case "circle":
		my = mx
	case "oval":
	case "rect", "roundrect":
		if mx > 0 || my > 0 || win.GetRoundRatio() != pad.GetRoundRatio() {
			return false
		}
	default:
		if dw != 0 || dh != 0 {
			return false
		}
	}
	mask := strings.HasSuffix(layer, ".Mask")
	switch {
	case mask && (abs(mx-my) > WindowTolNm || onKind(pad.GetLayers(), ".Mask") && mx != pad.GetMaskMargin()):
		return false
	case !mask && onKind(pad.GetLayers(), ".Paste") && (mx != pad.GetPasteMargin().GetX() || my != pad.GetPasteMargin().GetY()):
		return false
	}
	pad.Layers = append(pad.Layers, layer)
	if mask && mx != 0 {
		pad.MaskMargin = &mx
	} else if !mask && (mx != 0 || my != 0) {
		pad.PasteMargin = &geom.Point{X: mx, Y: my}
	}
	return true
}

// LocalPoint is ComposePlacement turned around: the offset in a footprint's frame that places at
// world on the board. It rounds, so a point composed and taken back lands where it started.
func LocalPoint(at *geom.Point, rotationDeg float64, mirror bool, world *geom.Point) *geom.Point {
	dx, dy := float64(world.GetX()-at.GetX()), float64(world.GetY()-at.GetY())
	if mirror {
		dx = -dx
	}
	rad := rotationDeg * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	return &geom.Point{X: int64(math.Round(cos*dx + sin*dy)), Y: int64(math.Round(-sin*dx + cos*dy))}
}

func onKind(layers []string, suffix string) bool {
	return slices.ContainsFunc(layers, func(l string) bool { return strings.HasSuffix(l, suffix) })
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
