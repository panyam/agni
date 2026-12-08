package main

import (
	"math"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// measureGrid is how many cursor points measureLoad samples along each side of the board's box, so
// 64 samples 4,096 points.
const measureGrid = 64

// measureLoad counts what the viewer's Measure readout tests on a cursor move over the board's
// features (agni issue 2181). It follows featuresAt in web/src/measurefeatures.ts. A feature is
// tested when its box, as withBox grows it, holds the cursor, and a courtyard never is. A pour's test
// walks its outline's edges, and when the cursor is inside, each hole's until one holds it. The
// cursor's snap tolerance grows each box by a few screen pixels, which depends on the zoom, so the
// counts take none and read as the least a move tests.
func measureLoad(resp *webapi.GetBoardFeaturesResponse) *feedback.MeasureLoad {
	m := &feedback.MeasureLoad{}
	var boxes []measureBox
	var rings, verts []int64
	for _, f := range resp.GetFeatures() {
		switch f.GetKind() {
		case geom.BoardFeature_KIND_PAD:
			m.Pads++
		case geom.BoardFeature_KIND_VIA:
			m.Vias++
		case geom.BoardFeature_KIND_TRACK:
			m.Tracks++
		case geom.BoardFeature_KIND_ARC:
			m.Arcs++
		case geom.BoardFeature_KIND_POUR:
			m.Pours++
			n, v := int64(0), int64(0)
			for _, r := range pourRings(f) {
				n++
				v += int64(len(r.GetPoints()))
			}
			rings, verts = append(rings, n), append(verts, v)
		default:
			continue
		}
		if b, ok := featureBox(f); ok {
			boxes = append(boxes, b)
		}
	}
	m.PourRings, m.PourVertices = feedback.SpreadOf(rings), feedback.SpreadOf(verts)

	area, ok := outlineBox(resp.GetOutline())
	if !ok {
		for i, b := range boxes {
			if i == 0 {
				area = b.box
			} else {
				area = area.union(b.box)
			}
		}
	}
	if len(boxes) == 0 || area.maxX <= area.minX || area.maxY <= area.minY {
		return m
	}
	var cands, pours, edges []int64
	for i := range measureGrid {
		for j := range measureGrid {
			x := area.minX + (float64(i)+0.5)*(area.maxX-area.minX)/measureGrid
			y := area.minY + (float64(j)+0.5)*(area.maxY-area.minY)/measureGrid
			var c, p, e int64
			for _, b := range boxes {
				if !b.box.holds(x, y) {
					continue
				}
				c++
				if b.pour != nil {
					p++
					e += pourEdgesWalked(pourRings(b.pour), x, y)
				}
			}
			cands, pours, edges = append(cands, c), append(pours, p), append(edges, e)
		}
	}
	m.Points = len(cands)
	m.Candidates, m.PourCandidates, m.PourEdges = feedback.SpreadOf(cands), feedback.SpreadOf(pours), feedback.SpreadOf(edges)
	return m
}

// box is an axis-aligned box in board units.
type box struct{ minX, minY, maxX, maxY float64 }

func (b box) holds(x, y float64) bool {
	return x >= b.minX && x <= b.maxX && y >= b.minY && y <= b.maxY
}

func (b box) union(o box) box {
	return box{math.Min(b.minX, o.minX), math.Min(b.minY, o.minY), math.Max(b.maxX, o.maxX), math.Max(b.maxY, o.maxY)}
}

// measureBox is a feature's box, with the feature itself when it is a pour.
type measureBox struct {
	box  box
	pour *geom.BoardFeature
}

// featureBox is a feature's box as withBox in web/src/measurefeatures.ts grows it: a track or an arc
// by half its width, a pad or a via by half its diagonal, and a pour not at all.
func featureBox(f *geom.BoardFeature) (measureBox, bool) {
	type pt struct{ x, y float64 }
	var pts []pt
	reach := 0.0
	ax, ay := float64(f.GetAx()), float64(f.GetAy())
	switch f.GetKind() {
	case geom.BoardFeature_KIND_TRACK:
		pts = []pt{{ax, ay}, {float64(f.GetBx()), float64(f.GetBy())}}
		reach = float64(f.GetWidth()) / 2
	case geom.BoardFeature_KIND_ARC:
		cx, cy, r := float64(f.GetCx()), float64(f.GetCy()), f.GetRadius()
		pts = []pt{{ax, ay}, {float64(f.GetBx()), float64(f.GetBy())}, {cx - r, cy - r}, {cx + r, cy + r}}
		reach = float64(f.GetWidth()) / 2
	case geom.BoardFeature_KIND_PAD, geom.BoardFeature_KIND_VIA:
		pts = []pt{{ax, ay}}
		reach = math.Hypot(float64(f.GetSizeX()), float64(f.GetSizeY())) / 2
	case geom.BoardFeature_KIND_POUR:
		rs := pourRings(f)
		if len(rs) == 0 {
			return measureBox{}, false
		}
		for _, q := range rs[0].GetPoints() {
			pts = append(pts, pt{float64(q.GetX()), float64(q.GetY())})
		}
	}
	if len(pts) == 0 {
		return measureBox{}, false
	}
	b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, q := range pts {
		b = b.union(box{q.x, q.y, q.x, q.y})
	}
	b = box{b.minX - reach, b.minY - reach, b.maxX + reach, b.maxY + reach}
	mb := measureBox{box: b}
	if f.GetKind() == geom.BoardFeature_KIND_POUR {
		mb.pour = f
	}
	return mb, true
}

// pourRings is a pour's outline, then its holes, as ringsOf in web/src/measurefeatures.ts lists them.
func pourRings(f *geom.BoardFeature) []*geom.Polyline {
	if f.GetPour().GetOutline() == nil {
		return nil
	}
	return append([]*geom.Polyline{f.GetPour().GetOutline()}, f.GetPour().GetHoles()...)
}

// pourEdgesWalked counts the edges pointInRings in web/src/measurefeatures.ts walks for (x, y): the
// outline's, and when the point is inside it, each hole's until one holds it.
func pourEdgesWalked(rings []*geom.Polyline, x, y float64) int64 {
	if len(rings) == 0 {
		return 0
	}
	walked := int64(len(rings[0].GetPoints()))
	if !ringHolds(rings[0], x, y) {
		return walked
	}
	for _, h := range rings[1:] {
		walked += int64(len(h.GetPoints()))
		if ringHolds(h, x, y) {
			break
		}
	}
	return walked
}

// ringHolds is the even-odd test pointInRings runs on one ring.
func ringHolds(r *geom.Polyline, x, y float64) bool {
	ps := r.GetPoints()
	in := false
	for i, j := 0, len(ps)-1; i < len(ps); j, i = i, i+1 {
		ax, ay := float64(ps[i].GetX()), float64(ps[i].GetY())
		bx, by := float64(ps[j].GetX()), float64(ps[j].GetY())
		if (ay > y) != (by > y) && x < (bx-ax)*(y-ay)/(by-ay)+ax {
			in = !in
		}
	}
	return in
}

// outlineBox is the box of the board's edge, false for a board that states none.
func outlineBox(paths []*geom.Polyline) (box, bool) {
	b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	found := false
	for _, l := range paths {
		for _, q := range l.GetPoints() {
			b = b.union(box{float64(q.GetX()), float64(q.GetY()), float64(q.GetX()), float64(q.GetY())})
			found = true
		}
	}
	return b, found
}
