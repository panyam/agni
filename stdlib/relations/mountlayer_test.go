package relations

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// board.mount_layer names the copper layer each placement sits on, in board.layer's layer names,
// and nothing for a placement that names none.
func TestBoardMountLayerNamesEachPlacementsLayer(t *testing.T) {
	b := drcBoard()
	b.Placements = []*geom.ComponentPlacement{
		{RefDes: "U1", Layer: "F.Cu", At: &geom.Point{}},
		{RefDes: "C1", Layer: "B.Cu", Mirror: true, At: &geom.Point{}},
		{RefDes: "X1", At: &geom.Point{}},
	}
	m := check.NewModel(&ir.Design{}, check.WithBoard(b))
	rows, err := ModelTier(context.Background(), m, facts.KindBoard)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		if r.Relation == RelBoardMountLayer {
			got = append(got, r.Subject+"@"+r.Object)
		}
	}
	if want := []string{"C1@B.Cu", "U1@F.Cu"}; !slices.Equal(got, want) {
		t.Errorf("board.mount_layer = %v, want %v", got, want)
	}
}
