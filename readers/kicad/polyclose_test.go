package kicad

import (
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// KiCad always closes a poly, so an unfilled one comes back as a ring whose last point is its first,
// and a renderer or a courtyard gap sees its closing edge (agni issue 2213). A filled one stays as
// KiCad wrote it, since a renderer fills it as a polygon.
func TestAnUnfilledPolyComesBackClosed(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		const board = `(kicad_pcb (version 20240108) (generator test)
  (footprint "agni:POLY" (layer "F.Cu") (at 10 10)
    (fp_poly (pts (xy -2 -1) (xy 2 -1) (xy 2 1) (xy -2 1)) (stroke (width 0.05) (type solid)) (fill no) (layer "F.CrtYd"))
    (fp_poly (pts (xy -1 -1) (xy 1 -1) (xy 0 1)) (stroke (width 0.1) (type solid)) (fill solid) (layer "F.SilkS"))
    (pad "1" smd rect (at 0 0) (size 1 1) (layers "F.Cu"))
  )
)`
		g, err := ReadBoardGeometry(strings.NewReader(board), "b.kicad_pcb")
		if err != nil {
			t.Fatal(err)
		}
		var yard, silk *geom.Shape
		for _, gr := range g.Graphics {
			switch gr.GetLayer() {
			case "F.CrtYd":
				yard = gr.GetShape()
			case "F.SilkS":
				silk = gr.GetShape()
			}
		}
		if yard == nil || silk == nil {
			t.Fatalf("courtyard %v, silk %v: want both polys read", yard, silk)
		}
		p := yard.GetPoints()
		if len(p) != 5 || p[0].X != p[4].X || p[0].Y != p[4].Y {
			t.Errorf("the unfilled courtyard has %d points ending at %v, want 5 ending on its first, %v", len(p), p[len(p)-1], p[0])
		}
		if n := len(silk.GetPoints()); n != 3 {
			t.Errorf("the filled silk poly has %d points, want its 3 as written", n)
		}
	})
}
