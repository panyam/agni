package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/panyam/agni/core/svg"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// A pad or via that names a padstack draws its land on each copper layer the padstack has one,
// in that layer's group, so a reader who shows one layer sees that layer's lands at their own size
// (agni 1356). Through copper is then the plated barrel alone.

// stackIndex finds a board's padstack entries by id.
type stackIndex map[string]*geom.Padstack

func padstacksOf(b *geom.BoardGeometry) stackIndex {
	ix := stackIndex{}
	for _, ps := range b.GetPadstacks() {
		ix[ps.GetId()] = ps
	}
	return ix
}

// of is the entry a pad or via names, or nil when it names none the board holds. A nil entry
// draws the pad as it did before padstacks, from its own shape.
func (ix stackIndex) of(id string) *stackView {
	if ps, ok := ix[id]; ok && id != "" {
		return &stackView{ps}
	}
	return nil
}

type stackView struct{ ps *geom.Padstack }

// on is the padstack's entry for one copper layer, or nil where it has nothing there.
func (v *stackView) on(layer string) *geom.PadstackLayer {
	for _, l := range v.ps.GetLayers() {
		if l.GetLayer() == layer {
			return l
		}
	}
	return nil
}

// layers lists the copper layers the padstack has an entry on.
func (v *stackView) layers() []string {
	var out []string
	for _, l := range v.ps.GetLayers() {
		out = append(out, l.GetLayer())
	}
	return out
}

// planeIndex holds, for each plane layer, the nets its zones carry. A board marks a plane by its
// layer kind: Allegro's "power", IPC-2581's "PLANE".
type planeIndex map[string]map[string]bool

func planesOf(b *geom.BoardGeometry) planeIndex {
	ix := planeIndex{}
	for _, l := range b.GetLayers() {
		switch strings.ToLower(l.GetKind()) {
		case "power", "plane":
			ix[l.GetName()] = map[string]bool{}
		}
	}
	for _, z := range b.GetZones() {
		if nets, ok := ix[z.GetLayer()]; ok {
			nets[z.GetNet()] = true
		}
	}
	return ix
}

// cuts is whether a pad on net cuts an antipad on layer: the layer is a plane, and none of its
// zones carry the pad's net.
func (ix planeIndex) cuts(layer, net string) bool {
	nets, ok := ix[layer]
	return ok && !nets[net]
}

// drawStackLayer draws a padstack's land on one layer at the pad's position, and its antipad as an
// outline where cut says the layer clears around it. The antipad takes no clicks.
func drawStackLayer(c *svg.Canvas, pl *geom.ComponentPlacement, pad *geom.Pad, l *geom.PadstackLayer, fr sheetFrame, color string, cut bool, keys ...svg.Attr) {
	draw := func(sh *geom.PadShape, attrs ...svg.Attr) {
		cx, cy, ring := landAt(pl, pad, sh)
		if ring != nil {
			c.El("polygon", append([]svg.Attr{svg.A("points", points(ring, fr.tx, fr.ty))}, attrs...)...)
			return
		}
		drawShapeAt(c, cx, cy, sh.GetShape(), sh.GetSize(), geomath.PadAngle(pl, pad), fr, attrs...)
	}
	if a := l.GetAntipad(); cut && a != nil {
		draw(a, svg.A("fill", "none"), svg.A("stroke", color), svg.F("stroke-width", 2*strokePx),
			svg.A("stroke-dasharray", "3 2"), svg.A("pointer-events", "none"))
	}
	if p := l.GetPad(); p != nil {
		draw(p, append([]svg.Attr{svg.A("fill", color)}, keys...)...)
	}
}

// landAt places one shape of a padstack on the board (agni 1407). It returns the shape's centre,
// moved by its offset, and for a custom or chamfered shape its outline as board points. Both go
// through geomath.PlaceLand, so the land turns and mirrors with its pad. A chamfered shape's cut
// corners are not symmetric in x, so it is drawn only as this outline (agni 2095).
func landAt(pl *geom.ComponentPlacement, pad *geom.Pad, sh *geom.PadShape) (cx, cy int64, ring []*geom.Point) {
	ox, oy := float64(sh.GetOffset().GetX()), float64(sh.GetOffset().GetY())
	x, y := geomath.PlaceLand(pl, pad, ox, oy)
	out := make([][2]float64, 0, len(sh.GetOutline()))
	for _, p := range sh.GetOutline() {
		out = append(out, [2]float64{float64(p.GetX()), float64(p.GetY())})
	}
	if len(out) <= 2 {
		out = chamferOutline(sh)
	}
	if len(out) > 2 {
		ring = make([]*geom.Point, 0, len(out))
		for _, p := range out {
			px, py := geomath.PlaceLand(pl, pad, ox+p[0], oy+p[1])
			ring = append(ring, &geom.Point{X: int64(math.Round(px)), Y: int64(math.Round(py))})
		}
	}
	return int64(math.Round(x)), int64(math.Round(y)), ring
}

// chamferOutline is a chamfered shape's outline in its own frame, or nil for a shape with no cut
// corner. A roundrect rounds the corners it keeps by a quarter of its smaller side, as drawShapeAt
// does.
func chamferOutline(sh *geom.PadShape) [][2]float64 {
	w, h := float64(sh.GetSize().GetX()), float64(sh.GetSize().GetY())
	round := 0.0
	if sh.GetShape() == "roundrect" {
		round = math.Min(w, h) * 0.25
	}
	return geomath.ChamferOutline(w, h, sh.GetChamfer(), round)
}

// padLand is a pad's own shape as a padstack land, centred on the pad.
func padLand(pad *geom.Pad) *geom.PadShape {
	return &geom.PadShape{Shape: pad.GetShape(), Size: pad.GetSize(), Chamfer: pad.GetChamfer()}
}

// drawBarrel draws a plated hole's barrel, a ring at the drill's edge around a page-coloured hole.
func drawBarrel(c *svg.Canvas, h svgHole, style Style, keys ...svg.Attr) {
	drawHole(c, h, append([]svg.Attr{svg.A("fill", style.Page), svg.A("stroke", style.Via), svg.F("stroke-width", strokePx)}, keys...)...)
}

// svgHole is a drill hole in sheet pixels. (cx, cy) is its centre and w its drill. A slot also has
// its length l and its axis deg, in degrees CCW on the board (agni 2068). A round hole has l 0.
type svgHole struct {
	cx, cy, w, l, deg float64
}

// viaHole is a via's hole in the sheet's frame. A via's slot turns in the board's frame.
func viaHole(v *geom.Via, fr sheetFrame) svgHole {
	h := svgHole{cx: fr.tx(v.GetAt().GetX()), cy: fr.ty(v.GetAt().GetY()), w: float64(v.GetDrill()) * fr.scale}
	if sl := v.GetDrillSlot(); sl != nil {
		h.l, h.deg = float64(sl.GetLength())*fr.scale, sl.GetRotationDeg()
	}
	return h
}

// padHole is a pad's hole in the sheet's frame. A pad's slot turns with the pad (geomath.SlotAngle).
func padHole(pl *geom.ComponentPlacement, pad *geom.Pad, fr sheetFrame) svgHole {
	wx, wy := padWorld(pl, pad)
	h := svgHole{cx: fr.tx(wx), cy: fr.ty(wy), w: float64(pad.GetDrill()) * fr.scale}
	if sl := pad.GetDrillSlot(); sl != nil {
		h.l, h.deg = float64(sl.GetLength())*fr.scale, geomath.SlotAngle(pl, pad)
	}
	return h
}

// drawHole draws a hole with the caller's paint. A round hole is a circle. A slot is a rectangle as
// long as the slot, with ends rounded to half its width, turned to its axis. The angle is negated
// for the Y flip, as drawShapeAt does. Its geometry is written to a thousandth of a pixel, so the
// measuring tool snaps to it (agni issue 133).
func drawHole(c *svg.Canvas, h svgHole, attrs ...svg.Attr) {
	r := math.Max(h.w/2, strokePx/2)
	if h.l <= 2*r {
		c.El("circle", append([]svg.Attr{svg.F3("cx", h.cx), svg.F3("cy", h.cy), svg.F3("r", r)}, attrs...)...)
		return
	}
	at := []svg.Attr{svg.F3("x", h.cx-h.l/2), svg.F3("y", h.cy-r), svg.F3("width", h.l), svg.F3("height", 2*r), svg.F3("rx", r)}
	if h.deg != 0 {
		at = append(at, svg.A("transform", fmt.Sprintf("rotate(%.3f %.3f %.3f)", -h.deg, h.cx, h.cy)))
	}
	c.El("rect", append(at, attrs...)...)
}
