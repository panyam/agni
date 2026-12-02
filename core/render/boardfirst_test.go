package render

import (
	"slices"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A board opens with its fab rows hidden (agni 1486), and the rows say so, so every client opens it
// the same way (agni issue 2016).
func TestOnlyFabRowsAreHiddenByDefault(t *testing.T) {
	line := func(layer string) *geom.BoardGraphic {
		return &geom.BoardGraphic{Layer: layer, Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: []*geom.Point{{X: 0, Y: 0}, {X: 1_000_000, Y: 0}}}}
	}
	b := &geom.BoardGeometry{Graphics: []*geom.BoardGraphic{line("F.Fab"), line("B.Fab"), line("F.SilkS"), line("F.CrtYd"), line("Dwgs.User")}}
	var hidden []string
	for _, r := range BoardLayers(b) {
		if r.GetHiddenByDefault() {
			hidden = append(hidden, r.GetName())
		}
	}
	slices.Sort(hidden)
	if want := []string{"B.Fab", "F.Fab"}; !slices.Equal(hidden, want) {
		t.Errorf("rows hidden by default %v, want %v", hidden, want)
	}
}

func TestFirstChunksFollowTheChoiceOrTheDefault(t *testing.T) {
	rows := []*geom.BoardLayerRow{
		{Name: "F.Cu", Kind: "copper"},
		{Name: "B.Cu", Kind: "copper"},
		{Name: "Pours", Kind: "pours"},
		{Name: "Zones", Kind: "zones"},
		{Name: "F.SilkS", Kind: "silk"},
		{Name: "F.Fab", Kind: "fab", HiddenByDefault: true},
	}
	cases := []struct {
		name   string
		chosen bool
		hidden []string
		want   []string
	}{
		{"no choice hides the default rows", false, nil, []string{OtherChunk, "F.Cu", "B.Cu", "F.SilkS"}},
		{"no choice ignores a hidden list", false, []string{"F.Cu"}, []string{OtherChunk, "F.Cu", "B.Cu", "F.SilkS"}},
		{"a choice shows what it does not hide", true, []string{"B.Cu", "F.SilkS"}, []string{OtherChunk, "F.Cu", "F.Fab"}},
		{"an empty choice shows every row", true, nil, []string{OtherChunk, "F.Cu", "B.Cu", "F.SilkS", "F.Fab"}},
	}
	for _, c := range cases {
		if got := FirstChunks(rows, c.chosen, c.hidden); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
