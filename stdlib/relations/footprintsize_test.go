package relations

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/query"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"google.golang.org/protobuf/proto"
)

// sizeBoard places three 0402 resistors: R1 turned 90 degrees with a 0.35 mm height, R2 on the back
// turned 30 degrees with none, and R3 square. Its unit is the nanometre, as a KiCad board's is, since
// a placement truncates each pad's position to the unit.
func sizeBoard() *geom.BoardGeometry {
	r0402 := func(ref string, rot float64, back bool, height *int64) *geom.ComponentPlacement {
		pad := func(n string, x int64) *geom.Pad {
			return &geom.Pad{Number: n, At: &geom.Point{X: x}, Size: &geom.Point{X: 540_000, Y: 640_000}, Shape: "rect", Layers: []string{"F.Cu"}}
		}
		layer := "F.Cu"
		if back {
			layer = "B.Cu"
		}
		return &geom.ComponentPlacement{RefDes: ref, At: &geom.Point{X: 3_000_000, Y: 4_000_000}, RotationDeg: rot, Mirror: back, Layer: layer, Height: height, Pads: []*geom.Pad{pad("1", -510_000), pad("2", 510_000)}}
	}
	return &geom.BoardGeometry{
		UnitNm:     1,
		Placements: []*geom.ComponentPlacement{r0402("R1", 90, false, proto.Int64(350_000)), r0402("R2", 30, true, nil), r0402("R3", 0, false, nil)},
	}
}

func TestFootprintSizeMeasuresAlongThePartsOwnAxes(t *testing.T) {
	m := check.NewModel(&ir.Design{}, check.WithBoard(sizeBoard()))
	for _, ref := range []string{"R1", "R2", "R3"} {
		got := partDistanceRows(t, m, `component.footprint_size("`+ref+`", ?l, ?w) => ?l, ?w`, "l", "w")
		if strings.Join(got, "; ") != "1.56mm 0.64mm" {
			t.Errorf("%s's footprint = %q, want 1.56mm 0.64mm at any rotation and on either side", ref, got)
		}
	}
	got := partDistanceRows(t, m, `component.footprint_size("R1", ?l, ?w, ?h) => ?h`, "h")
	if strings.Join(got, "; ") != "0.35mm" {
		t.Errorf("R1's height = %q, want 0.35mm", got)
	}
	if got := partDistanceRows(t, m, `component.footprint_size("R2", ?l, ?w, ?h) => ?h`, "h"); len(got) != 0 {
		t.Errorf("R2's height = %q, want no row, since the board gives none", got)
	}
	if got := partDistanceRows(t, m, `component.footprint_size("R1", ?l, ?w), ?w <= 1mm => ?w`, "w"); len(got) != 1 {
		t.Errorf("R1 narrower than 1 mm = %q, want one row", got)
	}
}

func TestFootprintSizeNeedsThePartBound(t *testing.T) {
	reg := facts.DefaultRegistry()
	if err := query.Validate(query.MustParse(`component.footprint_size("R1", ?l, ?w) => ?l`), reg); err != nil {
		t.Fatalf("a bound part was refused: %v", err)
	}
	if err := query.Validate(query.MustParse(`component.footprint_size(?p, ?l, ?w) => ?p`), reg); err == nil {
		t.Error("a query over every part's footprint was accepted, want it refused for its unbound part")
	}
}

func TestFootprintSizeWithoutBoardOrPartIsEmpty(t *testing.T) {
	if got := partDistanceRows(t, check.NewModel(&ir.Design{}), `component.footprint_size("R1", ?l, ?w) => ?l`, "l"); len(got) != 0 {
		t.Errorf("rows without a board = %q, want none", got)
	}
	m := check.NewModel(&ir.Design{}, check.WithBoard(sizeBoard()))
	if got := partDistanceRows(t, m, `component.footprint_size("R9", ?l, ?w) => ?l`, "l"); len(got) != 0 {
		t.Errorf("rows for a part the board does not place = %q, want none", got)
	}
}
