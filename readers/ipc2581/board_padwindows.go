package ipc2581

import (
	"slices"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// pinWindow is one solder mask or paste feature a file ties to a component pin by its PinRef (agni
// issue 2231). at and turn are in the board's frame.
type pinWindow struct {
	layer string
	prim  primShape
	at    *geom.Point
	turn  float64
}

// openingLayers names the file's solder mask and paste layers by their contract names, F.Mask or
// B.Paste and so on, from each layer's side. KiCad names its paste layers SOLDERPASTE, and Allegro
// PASTEMASK.
func (f *ipcGeomFile) openingLayers() map[string]string {
	names := map[string]string{}
	for _, l := range f.Layers {
		var kind string
		switch strings.ToUpper(l.Function) {
		case "SOLDERMASK":
			kind = "Mask"
		case "SOLDERPASTE", "PASTEMASK":
			kind = "Paste"
		default:
			continue
		}
		switch strings.ToUpper(l.Side) {
		case "TOP":
			names[l.Name] = "F." + kind
		case "BOTTOM":
			names[l.Name] = "B." + kind
		}
	}
	return names
}

// pinWindows indexes the features on the file's solder mask and paste layers by the pin each one's
// PinRef names. A layer's side gives its contract name, F.Mask or B.Paste and so on. KiCad names
// its paste layers SOLDERPASTE, and Allegro PASTEMASK. A feature that names no pin, such as a mask
// opening drawn as a contour, is not read.
func (f *ipcGeomFile) pinWindows(nmPerUnit float64, prims map[string]primShape) map[[2]string][]pinWindow {
	names := f.openingLayers()
	out := map[[2]string][]pinWindow{}
	for _, lf := range f.Features {
		layer, ok := names[lf.LayerRef]
		if !ok {
			continue
		}
		for _, set := range lf.Sets {
			for _, pads := range [][]cPadEl{set.Pads, set.FeatPads} {
				for _, p := range pads {
					ref := p.PinRef
					prim, ok := prims[p.primID()]
					if ref.ComponentRef == "" || !ok || prim.shape == "" || prim.shape == "polygon" {
						continue
					}
					key := [2]string{ref.ComponentRef, ref.Pin}
					out[key] = append(out[key], pinWindow{layer: layer, prim: prim, at: ptNm(p.Location, nmPerUnit), turn: degrees(p.Xform.Rotation)})
				}
			}
		}
	}
	return out
}

// takeWindows sets a pin's windows on its pad, and returns the ones kept as openings (agni issue
// 2231). A window on the land's centre that geomath.TakeWindow can state as a margin becomes one.
// Any other window, and every window of a pad with no copper, is an opening at its own shape and
// size, in the footprint's frame as a pad is.
func takeWindows(pl *geom.ComponentPlacement, pad *geom.Pad, wins []pinWindow) []*geom.Pad {
	land := geomath.ComposePlacement(pl.GetAt(), pl.GetRotationDeg(), pl.GetMirror(), pad.GetAt())
	var opens []*geom.Pad
	for _, w := range wins {
		win := &geom.Pad{
			Number:      pad.GetNumber(),
			Shape:       w.prim.shape,
			Size:        &geom.Point{X: w.prim.sizeX, Y: w.prim.sizeY},
			RoundRatio:  w.prim.ratio,
			RotationDeg: geomath.PadLocalAngle(pl, w.turn),
			Layers:      []string{w.layer},
		}
		dx, dy := w.at.GetX()-land.GetX(), w.at.GetY()-land.GetY()
		centred := max(dx, -dx) <= geomath.WindowTolNm && max(dy, -dy) <= geomath.WindowTolNm
		if centred && geomath.TakeWindow(pad, win, w.layer) {
			continue
		}
		win.At = geomath.LocalPoint(pl.GetAt(), pl.GetRotationDeg(), pl.GetMirror(), w.at)
		opens = append(opens, win)
	}
	return opens
}

// viaMasks are the via windows a file's mask layers draw, by the centre of each (agni issue 2231):
// the layers each opens and the widest window there.
type viaMasks map[[2]int64]struct {
	layers []string
	width  int64
}

// viaWindows indexes the pads in each mask layer's sets marked padUsage VIA. A via whose centre
// holds none is tented on both sides.
func (f *ipcGeomFile) viaWindows(nmPerUnit float64, prims map[string]primShape) viaMasks {
	names := f.openingLayers()
	out := viaMasks{}
	for _, lf := range f.Features {
		layer := names[lf.LayerRef]
		if !strings.HasSuffix(layer, ".Mask") {
			continue
		}
		for _, set := range lf.Sets {
			if !strings.EqualFold(set.PadUsage, "VIA") {
				continue
			}
			for _, pads := range [][]cPadEl{set.Pads, set.FeatPads} {
				for _, p := range pads {
					k := umKey(ptNm(p.Location, nmPerUnit))
					w := out[k]
					if !slices.Contains(w.layers, layer) {
						w.layers = append(w.layers, layer)
					}
					w.width = max(w.width, prims[p.primID()].sizeX)
					out[k] = w
				}
			}
		}
	}
	return out
}

// set gives a via the windows at its centre, and the margin the widest one reaches past its land.
func (m viaMasks) set(v *geom.Via) {
	w, ok := m[umKey(v.GetAt())]
	if !ok {
		return
	}
	v.MaskLayers = slices.Sorted(slices.Values(w.layers))
	if d := (w.width - v.GetSize()) / 2; d != 0 {
		v.MaskMargin = &d
	}
}
