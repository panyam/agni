package render

import (
	"math"
	"sync"
	"testing"

	"github.com/panyam/agni/core/timing"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	geomath "github.com/panyam/agni/internal/geomath"
)

// gridPlane is a 20 mm square GND plane on In1.Cu cut by n x n square antipads of 0.2 mm, and the
// area it covers.
func gridPlane(n int) (*geom.CopperShape, float64) {
	sq := func(x0, y0, x1, y1 int64) *geom.Polyline {
		return &geom.Polyline{Points: []*geom.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}}
	}
	const side, hole = 20_000_000, 200_000
	sh := &geom.CopperShape{Layer: "In1.Cu", Outline: sq(0, 0, side, side)}
	pitch := int64(side / (n + 1))
	for i := 1; i <= n; i++ {
		for j := 1; j <= n; j++ {
			x, y := int64(i)*pitch, int64(j)*pitch
			sh.Holes = append(sh.Holes, sq(x, y, x+hole, y+hole))
		}
	}
	return sh, float64(side)*side - float64(n*n)*hole*hole
}

// A plane too large to triangulate whole is reported once, with its layer, net and cells, and a
// small pour is not reported.
func TestPackingReportsAPlaneItTiled(t *testing.T) {
	b := shapeBoard()
	plane, _ := gridPlane(50)
	b.Nets[0].Shapes = append(b.Nets[0].Shapes, plane)
	var mu sync.Mutex
	var got []timing.TiledShape
	PackBoard(b, WithTiled(func(s timing.TiledShape) {
		mu.Lock()
		got = append(got, s)
		mu.Unlock()
	}))
	if len(got) != 1 {
		t.Fatalf("reported %d shapes, want the plane alone: %+v", len(got), got)
	}
	s := got[0]
	if s.Layer != "In1.Cu" || s.Net != "GND" || s.Holes != 2500 || s.Cells < 2 || s.Uncut != 0 || s.SlitPairs != 0 {
		t.Errorf("reported %+v, want In1.Cu's GND plane with 2500 holes in several cells, none uncut and no slits", s)
	}
}

// The plane's triangles cover it less its antipads, with the points the cuts added in board
// coordinates.
func TestATiledPlanePacksAsTrianglesCoveringItsArea(t *testing.T) {
	plane, want := gridPlane(50)
	var st geomath.TileStats
	tris := shapeTrisStats(plane, &st)
	if st.Cells < 2 {
		t.Fatalf("stats %+v, want the plane tiled", st)
	}
	var got float64
	for i := 0; i+2 < len(tris); i += 3 {
		a, b, c := tris[i], tris[i+1], tris[i+2]
		got += math.Abs(float64(b[0]-a[0])*float64(c[1]-a[1])-float64(c[0]-a[0])*float64(b[1]-a[1])) / 2
	}
	if math.Abs(got-want) > 1e-9*want {
		t.Errorf("triangles cover %.0f nm², want %.0f", got, want)
	}
}

// Every copper shape of Jetson's ODB++ export packs as triangles covering its outline less its
// holes, the planes the reader rebuilt and cut into cells included. The sample is fetched by make
// samples-oracle, and the test skips without it.
func TestJetsonsODBPlanesCoverTheirArea(t *testing.T) {
	b := readSplitBoard(t, "../../tools/samples/odb/kicad/jetson-agx-thor-baseboard.odb.tgz")
	ring := func(pl *geom.Polyline) float64 {
		pts := pl.GetPoints()
		var a float64
		for i := range pts {
			p, q := pts[i], pts[(i+1)%len(pts)]
			a += float64(p.GetX())*float64(q.GetY()) - float64(q.GetX())*float64(p.GetY())
		}
		return math.Abs(a / 2)
	}
	tiled := 0
	for _, nc := range b.GetNets() {
		for _, sh := range nc.GetShapes() {
			want := ring(sh.GetOutline())
			for _, h := range sh.GetHoles() {
				want -= ring(h)
			}
			var st geomath.TileStats
			tris := shapeTrisStats(sh, &st)
			if st.Cells > 1 {
				tiled++
			}
			var got float64
			for i := 0; i+2 < len(tris); i += 3 {
				a, b, c := tris[i], tris[i+1], tris[i+2]
				got += math.Abs(float64(b[0]-a[0])*float64(c[1]-a[1])-float64(c[0]-a[0])*float64(b[1]-a[1])) / 2
			}
			if math.Abs(got-want) > 1e-6*want {
				t.Errorf("%s %s: triangles cover %.0f nm², want %.0f (stats %+v)", sh.GetLayer(), nc.GetNet(), got, want, st)
			}
		}
	}
	if tiled < 4 {
		t.Errorf("%d shapes tiled, want at least the four GND planes", tiled)
	}
}

// BenchmarkPackJetsonODB packs Jetson's ODB++ export, its tiled planes included (agni issue 2066).
func BenchmarkPackJetsonODB(b *testing.B) {
	board := readSplitBoard(b, "../../tools/samples/odb/kicad/jetson-agx-thor-baseboard.odb.tgz")
	b.ReportAllocs()
	for b.Loop() {
		PackBoard(board)
	}
}
