package render

import (
	"math"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
	"github.com/panyam/agni/readers/kicad"
)

// U1's courtyard is an unfilled polygon whose closing edge runs down its left side, at x 8. C1's
// courtyard is a rectangle 3 mm to the left of it, shorter than that edge, so the gap reads 3 mm only
// when the polygon's closing edge is there (agni issue 2213).
func TestACourtyardGapReachesAPolygonsClosingEdge(t *testing.T) {
	const board = `(kicad_pcb (version 20240108) (generator test)
  (footprint "agni:POLY" (layer "F.Cu") (at 10 10)
    (property "Reference" "U1" (at 0 -2.5) (layer "F.SilkS"))
    (fp_poly (pts (xy -2 -1) (xy 2 -1) (xy 2 1) (xy -2 1)) (stroke (width 0.05) (type solid)) (fill no) (layer "F.CrtYd"))
    (pad "1" smd rect (at 0 0) (size 1 1) (layers "F.Cu"))
  )
  (footprint "agni:RECT" (layer "F.Cu") (at 4 10)
    (property "Reference" "C1" (at 0 -1.5) (layer "F.SilkS"))
    (fp_rect (start -1 -0.5) (end 1 0.5) (stroke (width 0.05) (type solid)) (fill no) (layer "F.CrtYd"))
    (pad "1" smd rect (at 0 0) (size 0.5 0.5) (layers "F.Cu"))
  )
)`
	b, err := kicad.ReadBoardGeometry(strings.NewReader(board), "b.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	var yards []*geom.BoardFeature
	for _, f := range BoardFeatures(b) {
		if f.GetKind() == geom.BoardFeature_KIND_COURTYARD {
			yards = append(yards, f)
		}
	}
	if len(yards) != 2 {
		t.Fatalf("courtyards = %d, want U1's and C1's", len(yards))
	}
	a, _ := geomath.FeatureOutline(yards[0])
	c, _ := geomath.FeatureOutline(yards[1])
	if got := geomath.Gap(a, c) / BoardUnitsPerMm(b); math.Abs(got-3) > 1e-6 {
		t.Errorf("U1's courtyard to C1's = %.6f mm, want 3 mm to the polygon's closing edge", got)
	}
}
