package render

import (
	"math"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// BoardFeatures lists a board's copper features for the measuring tool (agni issue 2027): each track
// and arc with its width, length and an arc's radius, each pad with its size, shape and drill, each
// via with its drill, its pad on each layer and its span, and each pour with its area. Each part's
// courtyard follows the copper (agni issue 2177). Each names
// the BoardLayerRow it draws in, so a client keeps the features of the rows it shows. They come from
// the board file alone, as the board's geometry does.
func BoardFeatures(b *geom.BoardGeometry) []*geom.BoardFeature {
	return BoardFeaturesWhere(b, nil)
}

// FeatureFilter says whether to build a feature of kind on layer. It sees both before the feature is
// built, so a filter that keeps one layer costs only that layer's features.
type FeatureFilter func(kind geom.BoardFeature_Kind, layer string) bool

// BoardFeaturesWhere is BoardFeatures with only the features keep accepts, in BoardFeatures' order.
// A nil keep keeps every feature. A host that writes the features one layer at a time asks for each
// layer in turn, so it never holds every feature at once (agni issue 2480).
func BoardFeaturesWhere(b *geom.BoardGeometry, keep FeatureFilter) []*geom.BoardFeature {
	if keep == nil {
		keep = func(geom.BoardFeature_Kind, string) bool { return true }
	}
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
			arc, isArc := geomath.ArcThrough(s.GetA(), s.GetMid(), s.GetB())
			if !keep(trackKind(isArc), s.GetLayer()) {
				continue
			}
			f := &geom.BoardFeature{
				Kind: geom.BoardFeature_KIND_TRACK, Layer: s.GetLayer(), Net: nc.GetNet(),
				Ax: s.GetA().X, Ay: s.GetA().Y, Bx: s.GetB().X, By: s.GetB().Y,
				Width: s.GetWidth(), Length: geomath.TrackLength(s),
			}
			if isArc {
				f.Kind = geom.BoardFeature_KIND_ARC
				f.Cx, f.Cy, f.Radius = int64(math.Round(arc.Cx)), int64(math.Round(arc.Cy)), arc.R
			}
			out = append(out, f)
		}
		for _, sh := range nc.GetShapes() {
			if len(sh.GetOutline().GetPoints()) < 3 || !keep(geom.BoardFeature_KIND_POUR, sh.GetLayer()) {
				continue
			}
			area := math.Abs(ringArea(sh.GetOutline().GetPoints()))
			for _, h := range sh.GetHoles() {
				area -= math.Abs(ringArea(h.GetPoints()))
			}
			out = append(out, &geom.BoardFeature{Kind: geom.BoardFeature_KIND_POUR, Layer: sh.GetLayer(), Net: nc.GetNet(), Area: area, Pour: sh})
		}
		for _, v := range nc.GetVias() {
			if v.GetAt() == nil || !keep(geom.BoardFeature_KIND_VIA, "Through") {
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
			layer := padFeatureLayer(pad, front, back)
			if !keep(geom.BoardFeature_KIND_PAD, layer) {
				continue
			}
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
			f.Layer = layer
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
	return append(out, courtyardFeatures(b, keep)...)
}

// BoardFeatureLayers lists the layers BoardFeatures' features name, in the order its features first
// reach each. It builds no feature.
func BoardFeatureLayers(b *geom.BoardGeometry) []string {
	var order []string
	seen := map[string]bool{}
	BoardFeaturesWhere(b, func(_ geom.BoardFeature_Kind, layer string) bool {
		if !seen[layer] {
			seen[layer] = true
			order = append(order, layer)
		}
		return false
	})
	return order
}

// trackKind is the kind of a track's feature: an arc when it bends through its middle point.
func trackKind(isArc bool) geom.BoardFeature_Kind {
	if isArc {
		return geom.BoardFeature_KIND_ARC
	}
	return geom.BoardFeature_KIND_TRACK
}

// padFeatureLayer is the layer a pad's feature names: Through for a pad through the board or with a
// drill, and otherwise the outer copper layer on its side.
func padFeatureLayer(pad *geom.Pad, front, back string) string {
	switch side := padSide(pad); {
	case side == "through" || pad.GetDrill() > 0:
		return "Through"
	case side == "back":
		return back
	default:
		return front
	}
}

// courtyardFeatures gives each part one feature per courtyard layer it draws on, with its lines as
// paths (agni issue 2177). A filled polygon closes, as a rectangle and a circle do, and an arc comes as
// chords. keep sees each courtyard's layer before its path is built.
func courtyardFeatures(b *geom.BoardGeometry, keep FeatureFilter) []*geom.BoardFeature {
	type key struct{ ref, layer string }
	var order []key
	by := map[key]*geom.BoardFeature{}
	for _, g := range b.GetGraphics() {
		if g.GetRefDes() == "" || artKind(g.GetLayer()) != "courtyard" {
			continue
		}
		path := courtyardPath(g.GetShape())
		if len(path) == 0 || !keep(geom.BoardFeature_KIND_COURTYARD, g.GetLayer()) {
			continue
		}
		k := key{g.GetRefDes(), g.GetLayer()}
		if by[k] == nil {
			by[k] = &geom.BoardFeature{Kind: geom.BoardFeature_KIND_COURTYARD, Layer: g.GetLayer(), RefDes: g.GetRefDes()}
			order = append(order, k)
		}
		by[k].Paths = append(by[k].Paths, &geom.Polyline{Points: path})
	}
	out := make([]*geom.BoardFeature, 0, len(order))
	for _, k := range order {
		out = append(out, by[k])
	}
	return out
}

func courtyardPath(s *geom.Shape) []*geom.Point {
	pts := s.GetPoints()
	pt := func(x, y float64) *geom.Point { return &geom.Point{X: int64(math.Round(x)), Y: int64(math.Round(y))} }
	switch s.GetKind() {
	case geom.Shape_KIND_RECT:
		if len(pts) < 2 {
			return nil
		}
		a, c := pts[0], pts[1]
		return []*geom.Point{{X: a.X, Y: a.Y}, {X: c.X, Y: a.Y}, {X: c.X, Y: c.Y}, {X: a.X, Y: c.Y}, {X: a.X, Y: a.Y}}
	case geom.Shape_KIND_CIRCLE:
		if len(pts) < 1 {
			return nil
		}
		x, y, r := float64(pts[0].X), float64(pts[0].Y), float64(s.GetRadius())
		out := make([]*geom.Point, 0, 33)
		for k := 0; k <= 32; k++ {
			t := float64(k%32) * 2 * math.Pi / 32
			out = append(out, pt(x+r*math.Cos(t), y+r*math.Sin(t)))
		}
		return out
	case geom.Shape_KIND_ARC:
		if len(pts) < 3 {
			return nil
		}
		return geomath.ArcChords(pts[0], pts[1], pts[2])
	case geom.Shape_KIND_POLYLINE:
		out := append([]*geom.Point{}, pts...)
		if len(out) > 2 && s.GetFill() != geom.Shape_FILL_UNSPECIFIED && (out[0].X != out[len(out)-1].X || out[0].Y != out[len(out)-1].Y) {
			out = append(out, out[0])
		}
		return out
	}
	return nil
}

// BoardUnitsPerMm is how many of b's units make a millimetre, as its PackedSheets state it.
func BoardUnitsPerMm(b *geom.BoardGeometry) float64 {
	return boardUnitsPerMm(b)
}
