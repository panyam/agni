package render

import (
	"math"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// BoardFeatures lists a board's copper features for the measuring tool (agni issue 2027): each track
// and arc with its width, length and an arc's radius, each pad with its size, shape and drill, each
// via with its drill, its pad on each layer and its span, and each pour with its area. Each names
// the BoardLayerRow it draws in, so a client keeps the features of the rows it shows. They come from
// the board file alone, as the board's geometry does.
func BoardFeatures(b *geom.BoardGeometry) []*geom.BoardFeature {
	stacks := padstacksOf(b)
	var front, back string
	for _, ly := range copperLayersBackToFront(b) {
		switch layerSide(ly) {
		case "front":
			front = ly
		case "back":
			if back == "" {
				back = ly
			}
		}
	}
	var out []*geom.BoardFeature
	for _, nc := range b.GetNets() {
		for _, s := range nc.GetSegments() {
			if s.GetA() == nil || s.GetB() == nil {
				continue
			}
			f := &geom.BoardFeature{
				Kind: geom.BoardFeature_KIND_TRACK, Layer: s.GetLayer(), Net: nc.GetNet(),
				Ax: s.GetA().X, Ay: s.GetA().Y, Bx: s.GetB().X, By: s.GetB().Y,
				Width: s.GetWidth(), Length: geomath.TrackLength(s),
			}
			if arc, ok := geomath.ArcThrough(s.GetA(), s.GetMid(), s.GetB()); ok {
				f.Kind = geom.BoardFeature_KIND_ARC
				f.Cx, f.Cy, f.Radius = int64(math.Round(arc.Cx)), int64(math.Round(arc.Cy)), arc.R
			}
			out = append(out, f)
		}
		for _, sh := range nc.GetShapes() {
			if len(sh.GetOutline().GetPoints()) < 3 {
				continue
			}
			area := math.Abs(ringArea(sh.GetOutline().GetPoints()))
			for _, h := range sh.GetHoles() {
				area -= math.Abs(ringArea(h.GetPoints()))
			}
			out = append(out, &geom.BoardFeature{Kind: geom.BoardFeature_KIND_POUR, Layer: sh.GetLayer(), Net: nc.GetNet(), Area: area, Pour: sh})
		}
		for _, v := range nc.GetVias() {
			if v.GetAt() == nil {
				continue
			}
			f := &geom.BoardFeature{
				Kind: geom.BoardFeature_KIND_VIA, Layer: "Through", Net: nc.GetNet(),
				Ax: v.GetAt().X, Ay: v.GetAt().Y, Drill: v.GetDrill(),
				FromLayer: v.GetLayerFrom(), ToLayer: v.GetLayerTo(), SizeX: v.GetSize(), SizeY: v.GetSize(), Shape: "circle",
			}
			if sl := v.GetDrillSlot(); sl != nil {
				f.DrillSlot = &geom.DrillSlot{Length: sl.GetLength(), RotationDeg: sl.GetRotationDeg()}
			}
			if st := stacks.of(v.GetPadstack()); st != nil {
				for _, l := range st.ps.GetLayers() {
					if sz := l.GetPad().GetSize(); sz != nil {
						f.Lands = append(f.Lands, &geom.ViaLand{Layer: l.GetLayer(), Size: max(sz.X, sz.Y)})
					}
				}
			} else {
				for _, ly := range []string{v.GetLayerFrom(), v.GetLayerTo()} {
					if ly != "" {
						f.Lands = append(f.Lands, &geom.ViaLand{Layer: ly, Size: v.GetSize()})
					}
				}
			}
			out = append(out, f)
		}
	}
	for _, pl := range b.GetPlacements() {
		for _, pad := range pl.GetPads() {
			wx, wy := padWorld(pl, pad)
			f := &geom.BoardFeature{
				Kind: geom.BoardFeature_KIND_PAD, Net: pad.GetNet(), RefDes: pl.GetRefDes(), Pin: pad.GetNumber(),
				Ax: wx, Ay: wy, SizeX: pad.GetSize().GetX(), SizeY: pad.GetSize().GetY(),
				RotationDeg: geomath.PadAngle(pl, pad), Shape: pad.GetShape(), Drill: pad.GetDrill(),
			}
			if sl := pad.GetDrillSlot(); sl != nil {
				// A feature is in the board's frame, so the slot's angle is too (agni 2068).
				f.DrillSlot = &geom.DrillSlot{Length: sl.GetLength(), RotationDeg: geomath.SlotAngle(pl, pad)}
			}
			// The measuring tool reads a pad's own corners (agni 2105): a roundrect's radius, and a
			// chamfered land's outline as placed.
			w, h := float64(pad.GetSize().GetX()), float64(pad.GetSize().GetY())
			f.CornerRadius = int64(math.Round(geomath.RoundRadius(pad.GetShape(), w, h, pad.RoundRatio)))
			if pad.GetChamfer() != nil {
				_, _, f.Outline = landAt(pl, pad, padLand(pad))
			}
			switch side := padSide(pad); {
			case side == "through" || pad.GetDrill() > 0:
				f.Layer = "Through"
			case side == "back":
				f.Layer = back
			default:
				f.Layer = front
			}
			if f.SizeX == 0 && f.SizeY == 0 {
				// A pad drawn only by its padstack takes its first land's size.
				if st := stacks.of(pad.GetPadstack()); st != nil {
					for _, l := range st.ps.GetLayers() {
						if sz := l.GetPad().GetSize(); sz != nil {
							f.SizeX, f.SizeY, f.Shape = sz.X, sz.Y, l.GetPad().GetShape()
							break
						}
					}
				}
			}
			out = append(out, f)
		}
	}
	return out
}

// BoardUnitsPerMm is how many of b's units make a millimetre, as its PackedSheets state it.
func BoardUnitsPerMm(b *geom.BoardGeometry) float64 {
	return boardUnitsPerMm(b)
}
