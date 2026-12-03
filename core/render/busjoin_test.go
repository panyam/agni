package render

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/readers/kicad"
)

// busBend reads bus-bend.kicad_sch: a bus that runs right from (100,120) to (150,120) and turns
// down to (150,150), as two KiCad segments, with one entry on its trunk (agni 1328).
func busBend(t *testing.T) (*geom.SchematicGeometry, *geom.SheetGeometry) {
	t.Helper()
	src := "bus-bend.kicad_sch"
	raw, err := os.ReadFile(filepath.Join("..", "..", "readers", "kicad", "testdata", src))
	if err != nil {
		t.Fatal(err)
	}
	g, err := kicad.ReadSchematicGeometry(bytes.NewReader(raw), src)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := PickSheet(g, "root")
	if err != nil {
		t.Fatal(err)
	}
	return g, sheet
}

// A bus segment's end is a butt by default in SVG, so two segments meeting at a bend leave a notch
// at the outer corner (agni 1328). A round cap fills it.
func TestSVGBusStrokesHaveRoundCaps(t *testing.T) {
	g, sheet := busBend(t)
	out := SheetSVG(g, sheet)
	stroke := regexp.MustCompile(`<polyline[^>]*stroke="` + regexp.QuoteMeta(DefaultStyle.Bus) + `"[^>]*>`)
	lines := stroke.FindAllString(out, -1)
	if len(lines) != 3 {
		t.Fatalf("bus polylines = %d, want 3 (two trunk segments and an entry)", len(lines))
	}
	for _, l := range lines {
		for _, attr := range []string{`stroke-linecap="round"`, `stroke-linejoin="round"`} {
			if !regexp.MustCompile(regexp.QuoteMeta(attr)).MatchString(l) {
				t.Errorf("bus polyline lacks %s: %s", attr, l)
			}
		}
	}
}

// The WebGL bus is a quad per segment, so the same notch shows there. A point just outside the
// outer corner, inside a disc of the bus's width but outside both segments' quads, must be drawn.
func TestPackedBusBendFillsItsOuterCorner(t *testing.T) {
	g, sheet := busBend(t)
	ps := PackSheet(g, sheet)
	verts := decodeVerts(ps.Vertices)
	const mm = 1_000_000
	off := int64(busWidthNm * 3 / 10)
	// The geometry's y grows up the sheet, so the bend sits at (150, -120) mm and its outer corner is
	// up and to the right of it.
	probe := [2]int64{150*mm + off - ps.OriginX, -120*mm + off - ps.OriginY}
	var busTris int
	for _, r := range decodeRecords(ps.Primitives) {
		if r.group != groupBus || r.kind != primTriangles {
			continue
		}
		for i := r.firstVertex; i+2 < r.firstVertex+r.count; i += 3 {
			busTris++
			if inTriangle(probe, verts[i], verts[i+1], verts[i+2]) {
				return
			}
		}
	}
	if busTris == 0 {
		t.Fatal("no bus triangles packed")
	}
	t.Errorf("the bend's outer corner at %v is not drawn by any of %d bus triangles", probe, busTris)
}

func inTriangle(p [2]int64, a, b, c [2]int32) bool {
	side := func(u, v [2]int32) int64 {
		return (int64(v[0])-int64(u[0]))*(p[1]-int64(u[1])) - (int64(v[1])-int64(u[1]))*(p[0]-int64(u[0]))
	}
	d1, d2, d3 := side(a, b), side(b, c), side(c, a)
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}

// TestGoldenSVGBusBend holds the bend's SVG, so a change to how a bus joins shows in review.
func TestGoldenSVGBusBend(t *testing.T) {
	g, sheet := busBend(t)
	goldenCompare(t, "bus-bend.svg", SheetSVG(g, sheet))
}
