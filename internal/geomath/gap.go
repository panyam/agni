package geomath

import (
	"math"
	"sort"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// Outline is a board feature as a gap reads it: lines, the regions they enclose, and a rounding. The
// feature is every point within Round of its lines or inside one of its regions. A track is its
// centreline with half its width as the rounding, a via a point with its radius, a pad its core
// polygon and its corner rounding, a pour its rings, and a courtyard its lines (agni issues 2176,
// 2177).
//
// web/src/measurefeatures.ts builds the same outlines in the page for the measuring tool, and
// testdata/featuregap.json holds cases both sides must agree on.
type Outline struct {
	// Paths are polylines. A closed ring repeats its first point last. A path of one point is a dot.
	Paths [][][2]float64
	// Regions are areas, each its outer ring and then its holes, by the even-odd rule.
	Regions [][][][2]float64
	Round   float64
}

// arcChords is how many chords an arc becomes, enough for a gap to the micrometre on any board arc.
const arcChords = 32

// FeatureOutline is a feature's outline in its board's units, and false for a kind with no copper or
// courtyard to measure.
func FeatureOutline(f *geom.BoardFeature) (Outline, bool) {
	a := [2]float64{float64(f.GetAx()), float64(f.GetAy())}
	b := [2]float64{float64(f.GetBx()), float64(f.GetBy())}
	switch f.GetKind() {
	case geom.BoardFeature_KIND_TRACK:
		return Outline{Paths: [][][2]float64{{a, b}}, Round: float64(f.GetWidth()) / 2}, true
	case geom.BoardFeature_KIND_ARC:
		c := [2]float64{float64(f.GetCx()), float64(f.GetCy())}
		return Outline{Paths: [][][2]float64{arcPath(a, b, c, f.GetRadius())}, Round: float64(f.GetWidth()) / 2}, true
	case geom.BoardFeature_KIND_VIA:
		return Outline{Paths: [][][2]float64{{a}}, Round: float64(f.GetSizeX()) / 2}, true
	case geom.BoardFeature_KIND_PAD:
		core, round := padCore(f)
		return Outline{Paths: [][][2]float64{closed(core)}, Regions: [][][][2]float64{{core}}, Round: round}, true
	case geom.BoardFeature_KIND_POUR:
		var rings [][][2]float64
		for _, r := range append([]*geom.Polyline{f.GetPour().GetOutline()}, f.GetPour().GetHoles()...) {
			if ring := points(r); len(ring) > 0 {
				rings = append(rings, ring)
			}
		}
		if len(rings) == 0 {
			return Outline{}, false
		}
		var paths [][][2]float64
		for _, r := range rings {
			paths = append(paths, closed(r))
		}
		return Outline{Paths: paths, Regions: [][][][2]float64{rings}}, true
	case geom.BoardFeature_KIND_COURTYARD:
		return CourtyardOutline(f.GetPaths()), true
	}
	return Outline{}, false
}

// CourtyardOutline is a courtyard's lines, with a region for each closed ring among them. A courtyard
// drawn as loose lines encloses the convex hull of its points instead, so a part inside another's
// courtyard reads a gap of 0 either way.
func CourtyardOutline(lines []*geom.Polyline) Outline {
	var o Outline
	var all [][2]float64
	for _, l := range lines {
		p := points(l)
		if len(p) == 0 {
			continue
		}
		o.Paths = append(o.Paths, p)
		all = append(all, p...)
		if len(p) > 3 && p[0] == p[len(p)-1] {
			o.Regions = append(o.Regions, [][][2]float64{p[:len(p)-1]})
		}
	}
	if len(o.Regions) == 0 {
		if hull := Hull(all); len(hull) >= 3 {
			o.Regions = [][][][2]float64{{hull}}
		}
	}
	return o
}

// Merge joins outlines of one rounding into one, as a part's courtyard drawn on two layers.
func Merge(os ...Outline) Outline {
	var m Outline
	for _, o := range os {
		m.Paths = append(m.Paths, o.Paths...)
		m.Regions = append(m.Regions, o.Regions...)
		m.Round = max(m.Round, o.Round)
	}
	return m
}

// Gap is the distance between two outlines' edges, and 0 where they touch or overlap.
func Gap(a, b Outline) float64 {
	if crosses(a, b) || holds(a, b) || holds(b, a) {
		return 0
	}
	d := math.Inf(1)
	for _, pa := range a.Paths {
		for _, pb := range b.Paths {
			eachSeg(pa, func(p, q [2]float64) {
				eachSeg(pb, func(r, s [2]float64) { d = min(d, segDist(p, q, r, s)) })
			})
		}
	}
	return max(0, d-a.Round-b.Round)
}

func crosses(a, b Outline) bool {
	hit := false
	for _, pa := range a.Paths {
		for _, pb := range b.Paths {
			eachSeg(pa, func(p, q [2]float64) {
				eachSeg(pb, func(r, s [2]float64) { hit = hit || segsCross(p, q, r, s) })
			})
		}
	}
	return hit
}

// holds says one of b's points lies inside one of a's regions.
func holds(a, b Outline) bool {
	for _, reg := range a.Regions {
		for _, path := range b.Paths {
			for _, p := range path {
				if inRegion(p, reg) {
					return true
				}
			}
		}
	}
	return false
}

func eachSeg(path [][2]float64, f func(p, q [2]float64)) {
	if len(path) == 1 {
		f(path[0], path[0])
	}
	for i := 1; i < len(path); i++ {
		f(path[i-1], path[i])
	}
}

func points(l *geom.Polyline) [][2]float64 {
	out := make([][2]float64, 0, len(l.GetPoints()))
	for _, p := range l.GetPoints() {
		out = append(out, [2]float64{float64(p.GetX()), float64(p.GetY())})
	}
	return out
}

func closed(ring [][2]float64) [][2]float64 {
	if len(ring) < 2 || ring[0] == ring[len(ring)-1] {
		return ring
	}
	return append(append([][2]float64{}, ring...), ring[0])
}

// arcPath is an arc as chords, the shorter way from a to b about c.
func arcPath(a, b, c [2]float64, r float64) [][2]float64 {
	start := math.Atan2(a[1]-c[1], a[0]-c[0])
	sweep := math.Atan2(b[1]-c[1], b[0]-c[0]) - start
	for sweep > math.Pi {
		sweep -= 2 * math.Pi
	}
	for sweep < -math.Pi {
		sweep += 2 * math.Pi
	}
	out := make([][2]float64, 0, arcChords+1)
	for i := 0; i <= arcChords; i++ {
		t := start + sweep*float64(i)/arcChords
		out = append(out, [2]float64{c[0] + r*math.Cos(t), c[1] + r*math.Sin(t)})
	}
	return out
}

// padCore is a pad as a polygon and a rounding. A chamfered pad is its outline with no rounding. Any
// other pad is its rectangle shrunk by its rounding on every side, turned to its angle on the board.
func padCore(f *geom.BoardFeature) ([][2]float64, float64) {
	if len(f.GetOutline()) > 2 {
		out := make([][2]float64, 0, len(f.GetOutline()))
		for _, p := range f.GetOutline() {
			out = append(out, [2]float64{float64(p.GetX()), float64(p.GetY())})
		}
		return out, 0
	}
	sx, sy := float64(f.GetSizeX()), float64(f.GetSizeY())
	var round float64
	switch f.GetShape() {
	case "circle":
		round = sx / 2
	case "oval":
		round = min(sx, sy) / 2
	default:
		round = min(float64(f.GetCornerRadius()), min(sx, sy)/2)
	}
	r := f.GetRotationDeg() * math.Pi / 180
	hx, hy := sx/2-round, sy/2-round
	ax, ay := float64(f.GetAx()), float64(f.GetAy())
	core := make([][2]float64, 0, 4)
	for _, c := range [][2]float64{{-hx, -hy}, {hx, -hy}, {hx, hy}, {-hx, hy}} {
		core = append(core, [2]float64{ax + c[0]*math.Cos(r) - c[1]*math.Sin(r), ay + c[0]*math.Sin(r) + c[1]*math.Cos(r)})
	}
	return core, round
}

func dist(a, b [2]float64) float64 { return math.Hypot(a[0]-b[0], a[1]-b[1]) }

func nearestOnSeg(p, a, b [2]float64) [2]float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return a
	}
	t := min(1, max(0, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/l2))
	return [2]float64{a[0] + t*dx, a[1] + t*dy}
}

func segDist(a, b, c, d [2]float64) float64 {
	if segsCross(a, b, c, d) {
		return 0
	}
	return min(dist(a, nearestOnSeg(a, c, d)), dist(b, nearestOnSeg(b, c, d)), dist(c, nearestOnSeg(c, a, b)), dist(d, nearestOnSeg(d, a, b)))
}

func segsCross(a, b, c, d [2]float64) bool {
	o := func(p, q, r [2]float64) float64 {
		v := (q[0]-p[0])*(r[1]-p[1]) - (q[1]-p[1])*(r[0]-p[0])
		switch {
		case v > 0:
			return 1
		case v < 0:
			return -1
		}
		return 0
	}
	return o(a, b, c)*o(a, b, d) < 0 && o(c, d, a)*o(c, d, b) < 0
}

// inRegion says p lies inside a region's outer ring and outside each of its holes.
func inRegion(p [2]float64, rings [][][2]float64) bool {
	inside := func(ring [][2]float64) bool {
		c := false
		for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
			a, b := ring[i], ring[j]
			if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < (b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0] {
				c = !c
			}
		}
		return c
	}
	if len(rings) == 0 || !inside(rings[0]) {
		return false
	}
	for _, h := range rings[1:] {
		if inside(h) {
			return false
		}
	}
	return true
}

// Hull is the convex hull of pts, counter-clockwise, by Andrew's monotone chain. It drops points that
// sit on an edge.
func Hull(pts [][2]float64) [][2]float64 {
	if len(pts) < 3 {
		return nil
	}
	p := append([][2]float64{}, pts...)
	sort.Slice(p, func(i, j int) bool { return p[i][0] < p[j][0] || (p[i][0] == p[j][0] && p[i][1] < p[j][1]) })
	cross := func(o, a, b [2]float64) float64 { return (a[0]-o[0])*(b[1]-o[1]) - (a[1]-o[1])*(b[0]-o[0]) }
	hull := make([][2]float64, 0, 2*len(p))
	for _, q := range p {
		for len(hull) >= 2 && cross(hull[len(hull)-2], hull[len(hull)-1], q) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, q)
	}
	lower := len(hull) + 1
	for i := len(p) - 2; i >= 0; i-- {
		for len(hull) >= lower && cross(hull[len(hull)-2], hull[len(hull)-1], p[i]) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, p[i])
	}
	return hull[:len(hull)-1]
}

// PartGap is how far apart two parts sit on a board: their centres, the gap between their nearest
// pads' copper, and the gap between their courtyards when both have one. A part's centre is the
// middle of the box around its pads' centres, a point a reader can find with two Measure clicks.
type PartGap struct {
	Centre, Copper float64
	Courtyard      float64
	HasCourtyard   bool
}

// Part is one part's pads and courtyard, as PartsOf gathers them from a board's features.
type Part struct {
	Ref       string
	Centre    [2]float64
	Pads      []Outline
	Courtyard *Outline
}

// PartsOf gathers each part's pads and courtyard from a board's features, by ref. A part with no pad
// has no centre and is left out.
func PartsOf(fs []*geom.BoardFeature) map[string]*Part {
	type acc struct {
		pads     []Outline
		yard     []Outline
		lo, hi   [2]float64
		havePads bool
	}
	by := map[string]*acc{}
	get := func(ref string) *acc {
		if by[ref] == nil {
			by[ref] = &acc{}
		}
		return by[ref]
	}
	for _, f := range fs {
		ref := f.GetRefDes()
		if ref == "" {
			continue
		}
		switch f.GetKind() {
		case geom.BoardFeature_KIND_PAD:
			o, _ := FeatureOutline(f)
			a := get(ref)
			x, y := float64(f.GetAx()), float64(f.GetAy())
			if !a.havePads {
				a.lo, a.hi, a.havePads = [2]float64{x, y}, [2]float64{x, y}, true
			}
			a.lo = [2]float64{min(a.lo[0], x), min(a.lo[1], y)}
			a.hi = [2]float64{max(a.hi[0], x), max(a.hi[1], y)}
			a.pads = append(a.pads, o)
		case geom.BoardFeature_KIND_COURTYARD:
			o, _ := FeatureOutline(f)
			get(ref).yard = append(get(ref).yard, o)
		}
	}
	out := map[string]*Part{}
	for ref, a := range by {
		if !a.havePads {
			continue
		}
		p := &Part{Ref: ref, Centre: [2]float64{(a.lo[0] + a.hi[0]) / 2, (a.lo[1] + a.hi[1]) / 2}, Pads: a.pads}
		if len(a.yard) > 0 {
			m := Merge(a.yard...)
			p.Courtyard = &m
		}
		out[ref] = p
	}
	return out
}

// Apart measures two parts, in the units their features are in.
func Apart(a, b *Part) PartGap {
	g := PartGap{Centre: dist(a.Centre, b.Centre), Copper: math.Inf(1)}
	for _, pa := range a.Pads {
		for _, pb := range b.Pads {
			g.Copper = min(g.Copper, Gap(pa, pb))
		}
	}
	if a.Courtyard != nil && b.Courtyard != nil {
		g.Courtyard, g.HasCourtyard = Gap(*a.Courtyard, *b.Courtyard), true
	}
	return g
}
