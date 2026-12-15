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

// padLayerModels is a four-layer board as a parsed board and as its parts. U1 is SMD on the top, C1
// SMD on the bottom, J1 through-hole and mounted on the top, and P1 an edge connector with a finger
// on each side. J1's pad 3 has no number, as a mounting hole has none.
func padLayerModels() []struct {
	name string
	m    check.Model
} {
	b := drcBoard()
	b.Layers = []*geom.BoardLayer{
		{Number: 0, Name: "F.Cu", Kind: "signal"},
		{Number: 4, Name: "In1.Cu", Kind: "signal"},
		{Number: 6, Name: "In2.Cu", Kind: "signal"},
		{Number: 2, Name: "B.Cu", Kind: "signal"},
		{Number: 3, Name: "B.Mask", Kind: "user"},
	}
	b.Placements = []*geom.ComponentPlacement{
		{RefDes: "U1", Layer: "F.Cu", At: &geom.Point{}, Pads: []*geom.Pad{
			{Number: "1", Layers: []string{"F.Cu", "F.Paste", "F.Mask"}},
			{Number: "2", Layers: []string{"F.Cu", "F.Paste", "F.Mask"}},
		}},
		{RefDes: "C1", Layer: "B.Cu", Mirror: true, At: &geom.Point{}, Pads: []*geom.Pad{
			{Number: "1", Layers: []string{"B.Cu", "B.Mask"}},
			{Number: "2", Layers: []string{"B.Cu", "B.Mask"}},
		}},
		{RefDes: "J1", Layer: "F.Cu", At: &geom.Point{}, Pads: []*geom.Pad{
			{Number: "1", Drill: 1e6, Layers: []string{"*.Cu", "*.Mask"}},
			{Number: "2", Drill: 1e6, Layers: []string{"*.Cu", "*.Mask"}},
			{Drill: 3e6, Layers: []string{"*.Cu", "*.Mask"}},
		}},
		{RefDes: "P1", Layer: "F.Cu", At: &geom.Point{}, Pads: []*geom.Pad{
			{Number: "A1", Layers: []string{"F.Cu", "F.Mask"}},
			{Number: "B1", Layers: []string{"B.Cu", "B.Mask"}},
		}},
	}
	return []struct {
		name string
		m    check.Model
	}{
		{"parsed", check.NewModel(&ir.Design{}, check.WithBoard(b))},
		{"parts", check.NewModel(&ir.Design{}, check.WithBoardParts(check.PartsFromPieces(check.SplitBoard(b), nil), 1e6))},
	}
}

// boardRows lists a relation's rows from the board tier, as "subject@object" or
// "subject.object@value", in the order the tier projects them.
func boardRows(t *testing.T, m check.Model, rel string) []string {
	t.Helper()
	rows, err := ModelTier(context.Background(), m, facts.KindBoard)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rows {
		if r.Relation != rel {
			continue
		}
		if r.Value != "" {
			out = append(out, r.Subject+"."+r.Object+"@"+r.Value)
		} else {
			out = append(out, r.Subject+"@"+r.Object)
		}
	}
	slices.Sort(out)
	return out
}

// An SMD part touches one layer, the one it is mounted on. A through-hole part touches every copper
// layer of the board and is mounted on one outer layer. A part with pads on both sides touches both
// (agni issue 2598). A board's parts answer what the parsed board answers.
func TestBoardPartLayerNamesEveryLayerAPartsPadsTouch(t *testing.T) {
	want := []string{
		"C1@B.Cu",
		"J1@B.Cu", "J1@F.Cu", "J1@In1.Cu", "J1@In2.Cu",
		"P1@B.Cu", "P1@F.Cu",
		"U1@F.Cu",
	}
	for _, c := range padLayerModels() {
		got := boardRows(t, c.m, RelBoardPartLayer)
		mount := boardRows(t, c.m, RelBoardMountLayer)
		if len(got) != 8 || len(mount) != 4 {
			t.Fatalf("%s: %d part_layer rows and %d mount_layer rows, want 8 and 4: %v %v", c.name, len(got), len(mount), got, mount)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: board.part_layer = %v, want %v", c.name, got, want)
		}
		for _, smd := range []string{"U1", "C1"} {
			var parts, mounts []string
			for _, r := range got {
				if r[:len(smd)+1] == smd+"@" {
					parts = append(parts, r)
				}
			}
			for _, r := range mount {
				if r[:len(smd)+1] == smd+"@" {
					mounts = append(mounts, r)
				}
			}
			if len(parts) != 1 || !slices.Equal(parts, mounts) {
				t.Errorf("%s: %s has part layers %v and mount layer %v, want one, the same", c.name, smd, parts, mounts)
			}
		}
		if !slices.Contains(mount, "J1@F.Cu") {
			t.Errorf("%s: J1 mounts on %v, want F.Cu alone", c.name, mount)
		}
	}
}

// An SMD pin touches its side's outer layer, and a through-hole pin every copper layer. A pad with no
// number is no pin (agni issue 2598).
func TestBoardPinLayerNamesEveryLayerAPinsPadTouches(t *testing.T) {
	want := []string{
		"C1.1@B.Cu", "C1.2@B.Cu",
		"J1.1@B.Cu", "J1.1@F.Cu", "J1.1@In1.Cu", "J1.1@In2.Cu",
		"J1.2@B.Cu", "J1.2@F.Cu", "J1.2@In1.Cu", "J1.2@In2.Cu",
		"P1.A1@F.Cu", "P1.B1@B.Cu",
		"U1.1@F.Cu", "U1.2@F.Cu",
	}
	for _, c := range padLayerModels() {
		got := boardRows(t, c.m, RelBoardPinLayer)
		if len(got) != 14 {
			t.Fatalf("%s: %d pin_layer rows, want 14: %v", c.name, len(got), got)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: board.pin_layer = %v, want %v", c.name, got, want)
		}
	}
}
