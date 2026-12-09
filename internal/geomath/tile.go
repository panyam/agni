package geomath

import (
	"math"
	"slices"
	"sort"
)

// EarcutTiled cuts a polygon past tileAbove vertices into cells and triangulates each cell on its own
// (agni 2014). Ear clipping slows faster than its vertex count grows. A plane with 1,200 antipads
// took about 390 ms in one piece and about 15 ms as 64 cells.
const (
	tileAbove = 8000
	tileCell  = 2000
)

// TileStats is what EarcutTiled did with one polygon, for a caller that reports it.
type TileStats struct {
	Vertices int // in the input, outline and holes
	Holes    int
	// Cells is how many pieces were triangulated, 1 for a polygon EarcutTiled left whole.
	Cells int
	// LargestCell is the vertex count of the biggest piece, holes included.
	LargestCell int
	// Uncut counts the pieces left larger than tileCell because every cut across them would have
	// crossed a hole. Each is triangulated whole, as the polygon was before tiling.
	Uncut int
	// SlitPairs counts outline edges the ring also walks in reverse, the zero-width slits of a ring a
	// reader did not pass through Unslit. It is counted only on a polygon large enough to tile.
	SlitPairs int
}

// EarcutTiled triangulates a polygon with holes, as Earcut does, and takes the same input. A polygon
// of up to tileAbove vertices goes to Earcut whole, and verts is data itself.
//
// A larger polygon is cut in two again and again until each piece holds about tileCell vertices.
// Each cut is an axis-aligned line at a whole coordinate that crosses no hole's bounding box, so
// every hole stays whole and only the outline is clipped. Where no such line exists, the piece is
// triangulated whole.
//
// verts holds data's vertices first, at their own indices, then each point a cut added where it
// crossed the outline, rounded to a whole coordinate. Both pieces on either side of a cut share that
// point. A point where a later cut ended on an earlier one is added to the earlier cut's edge on the
// other side as well, so no triangle edge passes through another triangle's corner and the pieces
// fill without cracks. tris indexes verts, three per triangle. stats, when not nil, receives what
// happened.
func EarcutTiled(data []float64, holes []int, stats *TileStats) (verts []float64, tris []int) {
	verts, tris, _ = earcutTiled(data, holes, tileAbove, tileCell, stats, nil)
	return verts, tris
}

// earcutTiled is EarcutTiled with its limits and work counts open to the tests. It also returns the
// tiler, nil for a polygon left whole, so a test can find the cuts.
func earcutTiled(data []float64, holes []int, above, cell int, stats *TileStats, es *earcutStats) ([]float64, []int, *tiler) {
	n := len(data) / 2
	st := stats
	if st == nil {
		st = &TileStats{}
	}
	*st = TileStats{Vertices: n, Holes: len(holes), Cells: 1, LargestCell: n}
	if n <= above {
		return data, earcut(data, holes, es), nil
	}
	outerEnd := n
	if len(holes) > 0 {
		outerEnd = holes[0]
	}
	st.SlitPairs = reversedEdgePairs(data, outerEnd)
	t := &tiler{cell: cell, data: data, verts: append([]float64(nil), data...), newAt: map[[2]float64]int{}, onCut: [2]map[float64]bool{{}, {}}}
	root := tcell{box: [4]float64{math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)}}
	for i := range outerEnd {
		root.ring = append(root.ring, tv{data[2*i], data[2*i+1], i})
	}
	for k, h := range holes {
		end := n
		if k+1 < len(holes) {
			end = holes[k+1]
		}
		if end-h < 1 {
			continue
		}
		hb := thole{start: h, end: end, box: [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}}
		for i := h; i < end; i++ {
			x, y := data[2*i], data[2*i+1]
			hb.box = [4]float64{min(hb.box[0], x), min(hb.box[1], y), max(hb.box[2], x), max(hb.box[3], y)}
		}
		t.holes = append(t.holes, hb)
		root.holes = append(root.holes, len(t.holes)-1)
	}
	t.split(root)
	t.splice()
	st.Cells = 0
	st.LargestCell = 0
	var out []int
	// One state, and one set of buffers, serve every cell (agni issue 2066).
	ecs := &earcutState{stats: es}
	var local []float64
	var global, lh, cellTris []int
	for _, c := range t.leaves {
		if len(c.ring) < 3 {
			continue
		}
		local = slices.Grow(local[:0], 2*c.size(t))
		global = slices.Grow(global[:0], c.size(t))
		keep := c.keeps()
		for _, v := range c.ring {
			local = append(local, v.x, v.y)
			global = append(global, v.i)
		}
		lh = lh[:0]
		for _, k := range c.holes {
			h := t.holes[k]
			lh = append(lh, len(global))
			for i := h.start; i < h.end; i++ {
				local = append(local, data[2*i], data[2*i+1])
				global = append(global, i)
			}
		}
		st.Cells++
		st.LargestCell = max(st.LargestCell, len(global))
		cellTris = ecs.run(local, lh, keep, cellTris[:0])
		for _, i := range cellTris {
			out = append(out, global[i])
		}
	}
	st.Uncut = t.uncut
	return t.verts, out, t
}

// tv is one vertex of a piece's ring: its position and its index in the output vertices.
type tv struct {
	x, y float64
	i    int
}

func (v tv) at(axis int) float64 {
	if axis == 0 {
		return v.x
	}
	return v.y
}

// thole is one hole of the input: its vertex range and its bounding box, minX, minY, maxX, maxY.
type thole struct {
	start, end int
	box        [4]float64
}

// tcell is one piece of the polygon: its clipped outline, the holes inside it, and the box the cuts
// left it, minX, minY, maxX, maxY. A side no cut has bounded is infinite.
type tcell struct {
	ring  []tv
	holes []int
	box   [4]float64
}

// keeps marks the ring points earcut must keep even where they are collinear. A point on one of the
// cuts that bound c is kept, so a corner of the piece across that cut stays a corner here. A point
// on a cut elsewhere on the plane is not, since no piece across it shares the point (agni 2014). A
// point the ring passes twice, at the ends of a zero-width run along a cut, is left to earcut, which
// cannot fill past two kept points at one spot.
func (c tcell) keeps() []bool {
	at := make(map[[2]float64]int, len(c.ring))
	for _, v := range c.ring {
		at[[2]float64{v.x, v.y}]++
	}
	keep := make([]bool, len(c.ring))
	for k, v := range c.ring {
		keep[k] = c.onEdge(v) && at[[2]float64{v.x, v.y}] == 1
	}
	return keep
}

// onEdge reports whether v lies on one of the cuts that bound c.
func (c tcell) onEdge(v tv) bool {
	return v.x == c.box[0] || v.x == c.box[2] || v.y == c.box[1] || v.y == c.box[3]
}

func (c tcell) size(t *tiler) int {
	n := len(c.ring)
	for _, k := range c.holes {
		n += t.holes[k].end - t.holes[k].start
	}
	return n
}

type tiler struct {
	cell   int
	data   []float64
	verts  []float64
	newAt  map[[2]float64]int
	holes  []thole
	leaves []tcell
	uncut  int
	// onCut holds the coordinate of every cut, on x (0) and on y (1).
	onCut [2]map[float64]bool
}

func (t *tiler) split(c tcell) {
	w := c.size(t)
	if w <= t.cell {
		t.leaves = append(t.leaves, c)
		return
	}
	axis, at, ok := t.cut(c, w)
	if !ok {
		t.uncut++
		t.leaves = append(t.leaves, c)
		return
	}
	t.onCut[axis][at] = true
	lo, hi := tcell{ring: t.clip(c.ring, axis, at, -1), box: c.box}, tcell{ring: t.clip(c.ring, axis, at, 1), box: c.box}
	lo.box[2+axis], hi.box[axis] = at, at
	for _, k := range c.holes {
		if t.holes[k].box[2+axis] < at {
			lo.holes = append(lo.holes, k)
		} else {
			hi.holes = append(hi.holes, k)
		}
	}
	t.split(lo)
	t.split(hi)
}

// cut picks the line that splits c most evenly by vertex count while crossing no hole's box. It
// tries each axis, and on each the whole coordinate nearest the weighted median that lies in a gap
// between the holes. Each point where the line crosses the outline counts on both sides, since both
// pieces gain it. A line along a jagged side crosses it at every tooth, so the line
// across that side wins (agni issue 2294).
func (t *tiler) cut(c tcell, w int) (axis int, at float64, ok bool) {
	best := w
	for a := range 2 {
		type wt struct {
			at float64
			n  int
		}
		var pts []wt
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, v := range c.ring {
			p := v.at(a)
			pts = append(pts, wt{p, 1})
			lo, hi = min(lo, p), max(hi, p)
		}
		type span struct{ lo, hi float64 }
		var spans []span
		for _, k := range c.holes {
			h := t.holes[k]
			pts = append(pts, wt{(h.box[a] + h.box[2+a]) / 2, h.end - h.start})
			spans = append(spans, span{h.box[a], h.box[2+a]})
		}
		sort.Slice(pts, func(i, j int) bool { return pts[i].at < pts[j].at })
		median, sum := pts[len(pts)-1].at, 0
		for _, p := range pts {
			if sum += p.n; 2*sum >= w {
				median = p.at
				break
			}
		}
		sort.Slice(spans, func(i, j int) bool { return spans[i].lo < spans[j].lo })
		cand, dist := 0.0, math.Inf(1)
		try := func(glo, ghi float64) {
			first, last := math.Floor(glo)+1, math.Ceil(ghi)-1
			if first > last {
				return
			}
			x := min(max(math.Round(median), first), last)
			if d := math.Abs(x - median); d < dist {
				cand, dist = x, d
			}
		}
		reach := lo
		for _, s := range spans {
			if s.lo > reach {
				try(reach, s.lo)
			}
			reach = max(reach, s.hi)
		}
		try(reach, hi)
		if math.IsInf(dist, 1) {
			continue
		}
		below, above := 0, 0
		for _, v := range c.ring {
			if p := v.at(a); p <= cand {
				below++
			} else {
				above++
			}
		}
		for _, k := range c.holes {
			h := t.holes[k]
			if h.box[2+a] < cand {
				below += h.end - h.start
			} else {
				above += h.end - h.start
			}
		}
		for i, v := range c.ring {
			if q := c.ring[(i+1)%len(c.ring)]; (v.at(a) <= cand) != (q.at(a) <= cand) {
				below++
				above++
			}
		}
		if m := max(below, above); m < best {
			best, axis, at, ok = m, a, cand, true
		}
	}
	return axis, at, ok
}

// clip keeps the part of ring on one side of the line where axis equals at, side -1 for below and
// 1 for above, by Sutherland and Hodgman. Where the outline is concave the kept part can be several
// pieces, and they come back as one ring joined by zero-width runs along the line, which Earcut
// fills as it fills a slit.
func (t *tiler) clip(ring []tv, axis int, at float64, side float64) []tv {
	in := func(v tv) bool { return side*(v.at(axis)-at) >= 0 }
	var out []tv
	push := func(v tv) {
		if k := len(out); k > 0 && out[k-1].x == v.x && out[k-1].y == v.y {
			return
		}
		out = append(out, v)
	}
	for i, p := range ring {
		q := ring[(i+1)%len(ring)]
		pin, qin := in(p), in(q)
		if pin {
			push(p)
		}
		if pin != qin && p.at(axis) != at && q.at(axis) != at {
			push(t.crossing(p, q, axis, at))
		}
	}
	if k := len(out); k > 1 && out[0].x == out[k-1].x && out[0].y == out[k-1].y {
		out = out[:k-1]
	}
	return out
}

// crossing is where the edge from p to q crosses the line, rounded to a whole coordinate. It orders
// the ends first, so both pieces of a cut compute the same point, and it gives each new point one
// index.
func (t *tiler) crossing(p, q tv, axis int, at float64) tv {
	if q.x < p.x || (q.x == p.x && q.y < p.y) {
		p, q = q, p
	}
	o := 1 - axis
	f := (at - p.at(axis)) / (q.at(axis) - p.at(axis))
	other := math.Round(p.at(o) + f*(q.at(o)-p.at(o)))
	xy := [2]float64{at, other}
	if axis == 1 {
		xy = [2]float64{other, at}
	}
	i, ok := t.newAt[xy]
	if !ok {
		i = len(t.verts) / 2
		t.verts = append(t.verts, xy[0], xy[1])
		t.newAt[xy] = i
	}
	return tv{xy[0], xy[1], i}
}

// splice adds to each piece's edges along a cut every piece corner that lies on that edge. A cut
// made inside one side of an earlier cut ends on the earlier line, and the piece across the line
// would otherwise have an edge running past that corner.
func (t *tiler) splice() {
	var on [2]map[float64][]tv
	for a := range 2 {
		on[a] = map[float64][]tv{}
	}
	seen := map[[3]float64]bool{}
	for _, c := range t.leaves {
		for _, v := range c.ring {
			for a := range 2 {
				p := v.at(a)
				if !t.onCut[a][p] {
					continue
				}
				if k := [3]float64{float64(a), v.x, v.y}; !seen[k] {
					seen[k] = true
					on[a][p] = append(on[a][p], v)
				}
			}
		}
	}
	for a := range 2 {
		for p, vs := range on[a] {
			o := 1 - a
			sort.Slice(vs, func(i, j int) bool { return vs[i].at(o) < vs[j].at(o) })
			on[a][p] = vs
		}
	}
	for li, c := range t.leaves {
		var ring []tv
		for i, p := range c.ring {
			ring = append(ring, p)
			q := c.ring[(i+1)%len(c.ring)]
			for a := range 2 {
				if e := p.at(a); e != q.at(a) || (e != c.box[a] && e != c.box[2+a]) {
					continue
				}
				o := 1 - a
				vs := on[a][p.at(a)]
				lo, hi := min(p.at(o), q.at(o)), max(p.at(o), q.at(o))
				from := sort.Search(len(vs), func(k int) bool { return vs[k].at(o) > lo })
				to := sort.Search(len(vs), func(k int) bool { return vs[k].at(o) >= hi })
				if from >= to {
					continue
				}
				if p.at(o) < q.at(o) {
					ring = append(ring, vs[from:to]...)
				} else {
					for k := to - 1; k >= from; k-- {
						ring = append(ring, vs[k])
					}
				}
			}
		}
		t.leaves[li].ring = ring
	}
}

// reversedEdgePairs counts the edges of the ring data[:2*end] that the ring also walks in reverse.
func reversedEdgePairs(data []float64, end int) int {
	type edge [4]float64
	seen := make(map[edge]int, end)
	pairs := 0
	for i := range end {
		j := (i + 1) % end
		e := edge{data[2*i], data[2*i+1], data[2*j], data[2*j+1]}
		if e[0] == e[2] && e[1] == e[3] {
			continue
		}
		r := edge{e[2], e[3], e[0], e[1]}
		if seen[r] > 0 {
			seen[r]--
			pairs++
			continue
		}
		seen[e]++
	}
	return pairs
}
