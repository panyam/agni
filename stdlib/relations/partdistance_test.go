package relations

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/query"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/jaala/datalog"
)

// apartBoard places U1 and C1 side by side, each with a rectangular courtyard, and R9 above U1 with
// none. Its unit is the micrometre, so 1000 units make a millimetre.
func apartBoard() *geom.BoardGeometry {
	pad := func(n string, x, y, s int64) *geom.Pad {
		return &geom.Pad{Number: n, At: &geom.Point{X: x, Y: y}, Size: &geom.Point{X: s, Y: s}, Shape: "rect", Layers: []string{"F.Cu"}}
	}
	part := func(ref string, x, y int64, pads ...*geom.Pad) *geom.ComponentPlacement {
		return &geom.ComponentPlacement{RefDes: ref, At: &geom.Point{X: x, Y: y}, Layer: "F.Cu", Pads: pads}
	}
	yard := func(ref string, x0, y0, x1, y1 int64) *geom.BoardGraphic {
		return &geom.BoardGraphic{Layer: "F.CrtYd", RefDes: ref, Shape: &geom.Shape{Kind: geom.Shape_KIND_RECT, Points: []*geom.Point{{X: x0, Y: y0}, {X: x1, Y: y1}}}}
	}
	return &geom.BoardGeometry{
		UnitNm: 1000,
		Placements: []*geom.ComponentPlacement{
			part("U1", 0, 0, pad("1", -1000, 0, 1000), pad("2", 1000, 0, 1000)),
			part("C1", 5000, 0, pad("1", -500, 0, 600), pad("2", 500, 0, 600)),
			part("R9", 0, 10000, pad("1", -500, 0, 600), pad("2", 500, 0, 600)),
		},
		Graphics: []*geom.BoardGraphic{yard("U1", -2000, -1000, 2000, 1000), yard("C1", 4000, -500, 6000, 500)},
	}
}

// partDistanceRows runs text and writes each row's values for vars, space-separated.
func partDistanceRows(t *testing.T, m check.Model, text string, vars ...string) []string {
	t.Helper()
	rows, err := (query.Naive{}).Eval(context.Background(), query.MustParse(text), query.NewBase(m))
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	var out []string
	for _, r := range rows {
		var cells []string
		for _, v := range vars {
			cells = append(cells, r.Bind[datalog.Var(v)].S)
		}
		out = append(out, strings.Join(cells, " "))
	}
	return out
}

func TestPartDistanceMeasuresCentresCopperAndCourtyards(t *testing.T) {
	m := check.NewModel(&ir.Design{}, check.WithBoard(apartBoard()))
	got := partDistanceRows(t, m, `board.part_distance("U1", ?p, ?c, ?g) => ?p, ?c, ?g`, "p", "c", "g")
	want := []string{"C1 5mm 2.7mm", "R9 10mm 9.2mm"}
	if strings.Join(got, "; ") != strings.Join(want, "; ") {
		t.Errorf("U1's distances = %q, want %q", got, want)
	}
	got = partDistanceRows(t, m, `board.part_distance("U1", ?p, ?c, ?g, ?y) => ?p, ?y`, "p", "y")
	if strings.Join(got, "; ") != "C1 2mm" {
		t.Errorf("U1's courtyard gaps = %q, want only C1 at 2 mm, since R9 has no courtyard", got)
	}
	got = partDistanceRows(t, m, `board.part_distance("U1", "C1", ?c, ?g), ?g <= 3mm => ?c`, "c")
	if strings.Join(got, "; ") != "5mm" {
		t.Errorf("U1 to C1 within 3 mm = %q, want one row at 5 mm centre to centre", got)
	}
}

func TestPartDistanceNeedsFromBound(t *testing.T) {
	reg := facts.DefaultRegistry()
	if err := query.Validate(query.MustParse(`board.part_distance("U1", ?p, ?c, ?g) => ?p`), reg); err != nil {
		t.Fatalf("a bound from was refused: %v", err)
	}
	if err := query.Validate(query.MustParse(`board.part_distance(?a, ?p, ?c, ?g) => ?a, ?p`), reg); err == nil {
		t.Error("a query measuring every pair of parts was accepted, want it refused for its unbound from")
	}
}

func TestPartDistanceWithoutBoardIsEmpty(t *testing.T) {
	if got := partDistanceRows(t, check.NewModel(&ir.Design{}), `board.part_distance("U1", ?p, ?c, ?g) => ?p`, "p"); len(got) != 0 {
		t.Errorf("rows without a board = %q, want none", got)
	}
}
