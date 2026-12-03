package copperraster

import (
	"math"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// DrawBoardLayer draws one copper layer of a board's geometry: the tracks on it into tracks, and
// every via whose span covers it, every pad on it and every filled copper shape on it into lands.
// The two may be the same bitmap.
// order lists the board's copper layers top to bottom, so a via's span and a through pad ("*.Cu")
// resolve to the layers they cross. Zones are not drawn.
//
// A pad or via that names a padstack is drawn on each layer from that layer's land, and on no layer
// where the padstack has none (agni 1356). Otherwise a pad on the layer is drawn from its own shape.
//
// A pad is drawn from its shape word at its board position, composed as the contract defines it:
// world = at + M(R(rotation) * local), with M mirroring X on a mirrored placement. A padstack land
// sits at its offset, and a custom land with an outline fills it (agni 1407). A chamfered land fills
// geomath.ChamferOutline, and a roundrect rounds its corners by geomath.RoundRadius (agni 2105). Any
// other shape the contract has no outline for (custom, octagon) is drawn as its rectangle extent.
func DrawBoardLayer(g *geom.BoardGeometry, layer string, order []string, tracks, lands *Bitmap) {
	scale := float64(g.GetUnitNm())
	if scale == 0 {
		scale = 1
	}
	idx := map[string]int{}
	for i, l := range order {
		idx[l] = i
	}
	at, ok := idx[layer]
	if !ok {
		return
	}
	stacks := map[string]*geom.Padstack{}
	for _, ps := range g.GetPadstacks() {
		stacks[ps.GetId()] = ps
	}

	for _, nc := range g.GetNets() {
		for _, s := range nc.GetSegments() {
			if s.GetLayer() != layer {
				continue
			}
			for i, pts := 1, geomath.TrackPath(s); i < len(pts); i++ {
				tracks.Line(float64(pts[i-1].GetX())*scale, float64(pts[i-1].GetY())*scale,
					float64(pts[i].GetX())*scale, float64(pts[i].GetY())*scale, float64(s.GetWidth())*scale)
			}
		}
		for _, sh := range nc.GetShapes() {
			if sh.GetLayer() == layer {
				lands.Rings(shapeRings(sh, scale), true)
			}
		}
		for _, v := range nc.GetVias() {
			from, okf := idx[v.GetLayerFrom()]
			to, okt := idx[v.GetLayerTo()]
			if !okf || !okt {
				from, to = 0, len(order)-1
			}
			if ps := stacks[v.GetPadstack()]; ps != nil {
				vx, vy := float64(v.GetAt().GetX())*scale, float64(v.GetAt().GetY())*scale
				if land := LandOn(ps, layer); land != nil {
					drawShape(lands, vx, vy, land, scale, 0)
				}
				continue
			}
			if at >= min(from, to) && at <= max(from, to) {
				lands.Disc(float64(v.GetAt().GetX())*scale, float64(v.GetAt().GetY())*scale, float64(v.GetSize())*scale)
			}
		}
	}
	for _, pl := range g.GetPlacements() {
		for _, pad := range pl.GetPads() {
			if ps := stacks[pad.GetPadstack()]; ps != nil {
				if land := LandOn(ps, layer); land != nil {
					drawLand(lands, pl, pad, land, scale)
				}
				continue
			}
			if !padOn(pad, layer) || pad.GetSize() == nil {
				continue
			}
			drawPad(lands, pl, pad, scale)
		}
	}
}

func padOn(pad *geom.Pad, layer string) bool {
	for _, l := range pad.GetLayers() {
		if l == layer || (l == "*.Cu" && strings.HasSuffix(layer, ".Cu")) {
			return true
		}
	}
	return false
}

func drawPad(b *Bitmap, pl *geom.ComponentPlacement, pad *geom.Pad, scale float64) {
	land := &geom.PadShape{Shape: pad.GetShape(), Size: pad.GetSize(), Chamfer: pad.GetChamfer(), RoundRatio: pad.RoundRatio}
	if drawChamfered(b, pl, pad, land, scale) {
		return
	}
	rot := pl.GetRotationDeg() * math.Pi / 180
	s, c := math.Sincos(rot)
	lx, ly := float64(pad.GetAt().GetX()), float64(pad.GetAt().GetY())
	x, y := lx*c-ly*s, lx*s+ly*c
	angle := pl.GetRotationDeg() + pad.GetRotationDeg()
	if pl.GetMirror() {
		x = -x
		angle = -angle
	}
	cx := (float64(pl.GetAt().GetX()) + x) * scale
	cy := (float64(pl.GetAt().GetY()) + y) * scale
	drawShape(b, cx, cy, land, scale, angle)
}

// drawLand draws a padstack's land for one pad. The land's offset and outline are in the pad's own
// frame, so each point goes through the pad's rotation and then the placement's (agni 1407).
func drawLand(b *Bitmap, pl *geom.ComponentPlacement, pad *geom.Pad, land *geom.PadShape, scale float64) {
	ox, oy := float64(land.GetOffset().GetX()), float64(land.GetOffset().GetY())
	if out := land.GetOutline(); len(out) > 2 {
		ring := make([][2]float64, 0, len(out))
		for _, p := range out {
			x, y := geomath.PlaceLand(pl, pad, ox+float64(p.GetX()), oy+float64(p.GetY()))
			ring = append(ring, [2]float64{x * scale, y * scale})
		}
		b.Rings([][][2]float64{ring}, true)
		return
	}
	if drawChamfered(b, pl, pad, land, scale) {
		return
	}
	cx, cy := geomath.PlaceLand(pl, pad, ox, oy)
	angle := pl.GetRotationDeg() + pad.GetRotationDeg()
	if pl.GetMirror() {
		angle = -angle
	}
	drawShape(b, cx*scale, cy*scale, land, scale, angle)
}

// drawChamfered fills a land whose chamfer cuts a corner, placing each point of its outline through
// the pad's and the placement's turns (agni 2105). It reports false for a land with no cut corner.
func drawChamfered(b *Bitmap, pl *geom.ComponentPlacement, pad *geom.Pad, land *geom.PadShape, scale float64) bool {
	w, h := float64(land.GetSize().GetX()), float64(land.GetSize().GetY())
	out := geomath.ChamferOutline(w, h, land.GetChamfer(), geomath.RoundRadius(land.GetShape(), w, h, land.RoundRatio))
	if out == nil {
		return false
	}
	ox, oy := float64(land.GetOffset().GetX()), float64(land.GetOffset().GetY())
	ring := make([][2]float64, 0, len(out))
	for _, p := range out {
		x, y := geomath.PlaceLand(pl, pad, ox+p[0], oy+p[1])
		ring = append(ring, [2]float64{x * scale, y * scale})
	}
	b.Rings([][][2]float64{ring}, true)
	return true
}

// drawShape draws a land's shape word centred on (cx, cy), its size scaled by scale.
func drawShape(b *Bitmap, cx, cy float64, land *geom.PadShape, scale, angle float64) {
	w, h := float64(land.GetSize().GetX())*scale, float64(land.GetSize().GetY())*scale
	switch land.GetShape() {
	case "circle":
		b.Disc(cx, cy, math.Min(w, h))
	case "oval":
		b.Oval(cx, cy, w, h, angle)
	case "roundrect":
		b.RoundRect(cx, cy, w, h, geomath.RoundRadius("roundrect", w, h, land.RoundRatio), angle)
	default:
		b.Rect(cx, cy, w, h, angle)
	}
}

// DrawBoardDrills draws every drilled hole of a board's geometry into b: each via's and each pad's
// hole, through every layer. A round hole is a disc of its drill. A slot is a stadium of the drill's
// width, its DrillSlot's length long, turned to its axis (agni 2068). DrawBoardLayer draws copper as
// a Gerber film plots it, uncut, so a caller cuts the holes by clearing these pixels or compares them
// with a drill file.
func DrawBoardDrills(g *geom.BoardGeometry, b *Bitmap) {
	scale := float64(g.GetUnitNm())
	if scale == 0 {
		scale = 1
	}
	hole := func(cx, cy float64, drill int64, slot *geom.DrillSlot, deg float64) {
		if drill <= 0 {
			return
		}
		ax, ay, bx, by := geomath.SlotEnds(cx, cy, drill, slot.GetLength(), deg)
		b.Line(ax*scale, ay*scale, bx*scale, by*scale, float64(drill)*scale)
	}
	for _, nc := range g.GetNets() {
		for _, v := range nc.GetVias() {
			if v.GetAt() != nil {
				hole(float64(v.GetAt().GetX()), float64(v.GetAt().GetY()), v.GetDrill(), v.GetDrillSlot(), v.GetDrillSlot().GetRotationDeg())
			}
		}
	}
	for _, pl := range g.GetPlacements() {
		for _, pad := range pl.GetPads() {
			p := geomath.ComposePlacement(pl.GetAt(), pl.GetRotationDeg(), pl.GetMirror(), pad.GetAt())
			hole(float64(p.GetX()), float64(p.GetY()), pad.GetDrill(), pad.GetDrillSlot(), geomath.SlotAngle(pl, pad))
		}
	}
}

// LandOn is a padstack's land on one copper layer, or nil where it has none.
func LandOn(ps *geom.Padstack, layer string) *geom.PadShape {
	for _, l := range ps.GetLayers() {
		if l.GetLayer() == layer {
			return l.GetPad()
		}
	}
	return nil
}

// DrawBoardOutline strokes the board outline into b at the given width in nanometres. Allegro plots
// the outline on every copper film (its films list BOARD GEOMETRY/OUTLINE beside ETCH), so a
// comparison against them draws it on agni's side too.
func DrawBoardOutline(g *geom.BoardGeometry, width float64, b *Bitmap) {
	scale := float64(g.GetUnitNm())
	if scale == 0 {
		scale = 1
	}
	for _, p := range g.GetOutline().GetPaths() {
		pts := p.GetPoints()
		for i := 1; i < len(pts); i++ {
			b.Line(float64(pts[i-1].GetX())*scale, float64(pts[i-1].GetY())*scale,
				float64(pts[i].GetX())*scale, float64(pts[i].GetY())*scale, width)
		}
	}
}

// shapeRings is a copper shape's outline and holes as rings in nanometres, for an even-odd fill.
func shapeRings(sh *geom.CopperShape, scale float64) [][][2]float64 {
	ring := func(pl *geom.Polyline) [][2]float64 {
		out := make([][2]float64, 0, len(pl.GetPoints()))
		for _, p := range pl.GetPoints() {
			out = append(out, [2]float64{float64(p.GetX()) * scale, float64(p.GetY()) * scale})
		}
		return out
	}
	rings := [][][2]float64{ring(sh.GetOutline())}
	for _, h := range sh.GetHoles() {
		rings = append(rings, ring(h))
	}
	return rings
}
