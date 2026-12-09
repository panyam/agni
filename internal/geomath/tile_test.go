package geomath

import (
	"math"
	"testing"
)

// tJunctions counts the triangle edges that run along one of t's cuts with another triangle's corner
// strictly inside them. A missed splice shows up here, and the GPU can leave a crack along such an
// edge. Earcut leaves a few such edges of its own elsewhere, where it drops a collinear point after
// using it, so the count looks only along the cuts.
func tJunctions(t *tiler, verts []float64, tris []int) int {
	used := map[[2]float64]bool{}
	for _, i := range tris {
		used[[2]float64{verts[2*i], verts[2*i+1]}] = true
	}
	byX, byY := map[float64][]float64{}, map[float64][]float64{}
	for p := range used {
		byX[p[0]] = append(byX[p[0]], p[1])
		byY[p[1]] = append(byY[p[1]], p[0])
	}
	bad := 0
	for k := 0; k+2 < len(tris); k += 3 {
		for e := range 3 {
			a, b := tris[k+e], tris[k+(e+1)%3]
			ax, ay, bx, by := verts[2*a], verts[2*a+1], verts[2*b], verts[2*b+1]
			var along []float64
			var lo, hi float64
			switch {
			case ax == bx && t.onCut[0][ax]:
				along, lo, hi = byX[ax], min(ay, by), max(ay, by)
			case ay == by && t.onCut[1][ay]:
				along, lo, hi = byY[ay], min(ax, bx), max(ax, bx)
			default:
				continue
			}
			for _, v := range along {
				if v > lo && v < hi {
					bad++
					break
				}
			}
		}
	}
	return bad
}

func TestEarcutTiledLeavesASmallPolygonWhole(t *testing.T) {
	data, holes, _ := antipadPlane(100)
	var st TileStats
	verts, tris := EarcutTiled(data, holes, &st)
	if &verts[0] != &data[0] || st.Cells != 1 {
		t.Errorf("a %d-vertex polygon was cut into %d cells, want it whole", len(data)/2, st.Cells)
	}
	if want := Earcut(data, holes); len(tris) != len(want) {
		t.Errorf("%d triangle indices, want Earcut's %d", len(tris), len(want))
	}
}

// A plane with 4,000 antipads is cut into cells of at most tileCell vertices, and the cells' triangles
// cover the plane less its holes, with no crack along a cut.
func TestEarcutTiledCoversAPlaneWithThousandsOfHoles(t *testing.T) {
	data, holes, want := antipadPlane(4000)
	var st TileStats
	verts, tris, tl := earcutTiled(data, holes, tileAbove, tileCell, &st, nil)
	if got := trianglesArea(verts, tris); math.Abs(got-want) > 1e-9*want {
		t.Errorf("triangles cover %.0f, want %.0f", got, want)
	}
	if st.Cells < 2 || st.LargestCell > tileCell || st.Uncut != 0 {
		t.Errorf("stats %+v, want several cells of at most %d vertices and none uncut", st, tileCell)
	}
	if n := tJunctions(tl, verts, tris); n != 0 {
		t.Errorf("%d triangle edges along a cut pass another triangle's corner", n)
	}
}

// Jetson's rebuilt plane has a concave outline, so a cut can leave one side in several pieces. Small
// limits make it cut often.
func TestEarcutTiledCutsJetsonsConcavePlane(t *testing.T) {
	outer, holes, err := Unslit(pairs(jetsonPlaneRing(t)))
	if err != nil {
		t.Fatal(err)
	}
	var rings [][][2]float64
	for _, r := range append([][][2]int64{outer}, holes...) {
		var f [][2]float64
		for _, p := range r {
			f = append(f, [2]float64{float64(p[0]), float64(p[1])})
		}
		rings = append(rings, f)
	}
	data, hs := flatten(rings...)
	want := math.Abs(ringSignedArea(outer))
	for _, h := range holes {
		want -= math.Abs(ringSignedArea(h))
	}
	var st TileStats
	verts, tris, tl := earcutTiled(data, hs, 500, 300, &st, nil)
	if st.Cells < 8 {
		t.Fatalf("stats %+v, want the plane cut into many cells", st)
	}
	// Each crossing rounds to a whole nanometre, which moves the outline by under a nanometre.
	if got := trianglesArea(verts, tris); math.Abs(got-want) > 1e-6*want {
		t.Errorf("triangles cover %.0f, want %.0f (stats %+v)", got, want, st)
	}
	if n := tJunctions(tl, verts, tris); n != 0 {
		t.Errorf("%d triangle edges along a cut pass another triangle's corner", n)
	}
}

// A hole whose box covers the polygon leaves no line to cut on, so the piece is triangulated whole
// and counted.
func TestEarcutTiledCountsAPieceItCannotCut(t *testing.T) {
	outer := [][2]float64{{0, 0}, {1e6, 0}, {1e6, 1e6}, {0, 1e6}}
	hole := circle(5e5, 5e5, 4.9e5, 9000, false)
	for k := range hole {
		hole[k] = [2]float64{math.Round(hole[k][0]), math.Round(hole[k][1])}
	}
	data, holes := flatten(outer, hole)
	var st TileStats
	verts, tris := EarcutTiled(data, holes, &st)
	if st.Uncut == 0 {
		t.Errorf("stats %+v, want an uncut piece", st)
	}
	want := ringArea(outer) - ringArea(hole)
	if got := trianglesArea(verts, tris); math.Abs(got-want) > 1e-9*want {
		t.Errorf("triangles cover %.0f, want %.0f", got, want)
	}
}

// Tiling keeps the work per vertex flat, so the points ear clipping checks grow about 3.9x from 1,000
// to 4,000 holes. On the whole plane they grow 5.5x, and the time 8x (agni 2014). The test counts work
// rather than time, so a loaded machine cannot fail it.
func TestEarcutTiledWorkGrowsLinearly(t *testing.T) {
	work := func(n int) int {
		data, holes, _ := antipadPlane(n)
		var es earcutStats
		earcutTiled(data, holes, tileAbove, tileCell, nil, &es)
		return es.earChecks + es.bridgeWalk
	}
	small, large := work(1000), work(4000)
	if small == 0 {
		t.Fatal("no work counted at 1000 holes")
	}
	if ratio := float64(large) / float64(small); ratio > 4.5 {
		t.Errorf("work grew %.1fx from 1000 to 4000 holes (%d to %d), want about 4x", ratio, small, large)
	}
}

// sawtoothPlane is a 33 by 28 mm plane, in nanometres, whose sides each run as n points with every
// odd point 5 um inward, the shape tools/pourboard draws with -ring-points (agni issue 2294). A grid
// of 12 by 10 round holes sits inside it.
func sawtoothPlane(n int) (data []float64, holes []int, want float64) {
	const x0, y0, x1, y1, wiggle = 0.5e6, 0.5e6, 33e6, 28e6, 5000
	sides := []struct{ ax, ay, bx, by, ix, iy float64 }{
		{x0, y0, x1, y0, 0, 1},
		{x1, y0, x1, y1, -1, 0},
		{x1, y1, x0, y1, 0, -1},
		{x0, y1, x0, y0, 1, 0},
	}
	var plane [][2]float64
	for _, sd := range sides {
		for i := range n {
			f := float64(i) / float64(n)
			x, y := sd.ax+(sd.bx-sd.ax)*f, sd.ay+(sd.by-sd.ay)*f
			if i%2 == 1 {
				x, y = x+sd.ix*wiggle, y+sd.iy*wiggle
			}
			plane = append(plane, [2]float64{math.Round(x), math.Round(y)})
		}
	}
	rings := [][][2]float64{plane}
	want = ringArea(plane)
	for c := range 12 {
		for r := range 10 {
			ring := circle(3e6+float64(c)*2.5e6, 3e6+float64(r)*2.5e6, 0.6e6, 24, false)
			for k := range ring {
				ring[k] = [2]float64{math.Round(ring[k][0]), math.Round(ring[k][1])}
			}
			rings = append(rings, ring)
			want -= ringArea(ring)
		}
	}
	data, holes = flatten(rings...)
	return data, holes, want
}

// A cut along a sawtooth side crosses every tooth and leaves a sliver cell per tooth, with every
// crossing point added to the output. A cut across the side crosses it once, so a plane with
// sawtooth sides is cut into about as many cells as one with straight sides, and each cut adds only
// a few points.
func TestEarcutTiledCutsAcrossASawtoothSide(t *testing.T) {
	data, holes, _ := sawtoothPlane(8000)
	var st TileStats
	verts, tris, tl := earcutTiled(data, holes, tileAbove, tileCell, &st, nil)
	// Earcut whole over-covers this plane by about 45 square um, so the cells are held to its area.
	if got, want := trianglesArea(verts, tris), trianglesArea(data, Earcut(data, holes)); math.Abs(got-want) > 1e-9*want {
		t.Errorf("triangles cover %.0f, want Earcut's %.0f", got, want)
	}
	added := len(verts)/2 - len(data)/2
	if st.Cells < 2 || added > 4*st.Cells {
		t.Errorf("stats %+v added %d points, want several cells and at most 4 points per cell", st, added)
	}
	if n := tJunctions(tl, verts, tris); n != 0 {
		t.Errorf("%d triangle edges along a cut pass another triangle's corner", n)
	}
}

func BenchmarkEarcutTiledManyHoles(b *testing.B) {
	for _, n := range []int{1000, 4000} {
		data, holes, _ := antipadPlane(n)
		b.Run("holes="+itoa(n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				EarcutTiled(data, holes, nil)
			}
		})
	}
}

func itoa(n int) string {
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}

// A cell keeps only the points on its own cuts. The plane gets an outline point on its bottom edge
// at the x of a cut that stops short of that edge, so the point lies on a cut's line in a cell that
// cut does not bound. Earcut may drop it there.
func TestACellKeepsOnlyThePointsOnItsOwnCuts(t *testing.T) {
	d, h, _ := antipadPlane(1000)
	_, _, first := earcutTiled(d, h, 500, 300, nil, nil)
	x := math.Inf(1)
	for c := range first.onCut[0] {
		reaches := false
		for _, l := range first.leaves {
			if (l.box[0] == c || l.box[2] == c) && math.IsInf(l.box[1], -1) {
				reaches = true
			}
		}
		if !reaches {
			x = min(x, c)
		}
	}
	if math.IsInf(x, 1) {
		t.Fatal("every vertical cut reaches the bottom edge")
	}
	// The outline runs (0,0), (w,0), (w,h), (0,h). The new point goes between the first two.
	data := append([]float64{d[0], d[1], x, 0}, d[2:]...)
	holes := make([]int, len(h))
	for k := range h {
		holes[k] = h[k] + 1
	}
	_, _, tl := earcutTiled(data, holes, 500, 300, nil, nil)
	elsewhere := 0
	for _, c := range tl.leaves {
		for k, keep := range c.keeps() {
			v := c.ring[k]
			if keep && !c.onEdge(v) {
				t.Fatalf("cell %v keeps (%.0f, %.0f), which is on none of its own cuts", c.box, v.x, v.y)
			}
			if !c.onEdge(v) && (tl.onCut[0][v.x] || tl.onCut[1][v.y]) {
				elsewhere++
			}
		}
	}
	if elsewhere == 0 {
		t.Error("no point lies on a cut outside its own cell, so the test shows nothing")
	}
}

// A tiled plane's cells share one pool of ring nodes, so tiling allocates far fewer objects than
// the plane has vertices (agni issue 2066). One heap node per vertex made the allocation and its
// collection cost more than the clipping on Jetson's ODB++ planes.
func TestEarcutTiledAllocatesNoNodePerVertex(t *testing.T) {
	data, holes, _ := antipadPlane(1000)
	n := len(data) / 2
	allocs := testing.AllocsPerRun(3, func() { EarcutTiled(data, holes, nil) })
	if allocs > float64(n)/4 {
		t.Errorf("tiling a %d-vertex plane allocated %.0f times, want under %d", n, allocs, n/4)
	}
}
