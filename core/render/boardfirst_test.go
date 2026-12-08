package render

import (
	"slices"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A board opens with its fab rows hidden (agni 1486), and the rows say so, so every client opens it
// the same way (agni issue 2016). Its assembly, drill drawing and document rows open hidden too (agni
// issue 2079). Silk, courtyard and KiCad's own user layers still open shown.
func TestFabAndDocumentRowsAreHiddenByDefault(t *testing.T) {
	line := func(layer string) *geom.BoardGraphic {
		return &geom.BoardGraphic{Layer: layer, Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: []*geom.Point{{X: 0, Y: 0}, {X: 1_000_000, Y: 0}}}}
	}
	b := &geom.BoardGeometry{Graphics: []*geom.BoardGraphic{line("F.Fab"), line("B.Fab"), line("F.SilkS"), line("F.CrtYd"), line("Dwgs.User"),
		line("F.ASSY_TOP.Assy"), line("NCLEGEND-1-6.DrillDwg"), line("DIMENSION.Doc")}}
	var hidden []string
	kinds := map[string]string{}
	for _, r := range BoardLayers(b) {
		kinds[r.GetName()] = r.GetKind()
		if r.GetHiddenByDefault() {
			hidden = append(hidden, r.GetName())
		}
	}
	slices.Sort(hidden)
	if want := []string{"B.Fab", "DIMENSION.Doc", "F.ASSY_TOP.Assy", "F.Fab", "NCLEGEND-1-6.DrillDwg"}; !slices.Equal(hidden, want) {
		t.Errorf("rows hidden by default %v, want %v", hidden, want)
	}
	want := map[string]string{"F.Fab": "fab", "B.Fab": "fab", "F.SilkS": "silk", "F.CrtYd": "courtyard", "Dwgs.User": "graphic",
		"F.ASSY_TOP.Assy": "assembly", "NCLEGEND-1-6.DrillDwg": "drill-drawing", "DIMENSION.Doc": "document"}
	if len(kinds) != len(want) {
		t.Errorf("%d rows, want %d: %v", len(kinds), len(want), kinds)
	}
	for name, kind := range want {
		if kinds[name] != kind {
			t.Errorf("row %s kind %q, want %q", name, kinds[name], kind)
		}
	}
}

// A viewer's first draw fetches no documentation row unless the reader chose it (agni issue 2079).
// The rows come from BoardLayers, so the kinds and the defaults are the ones a board's own rows get.
// The documentation rows follow the board's other drawing rows.
func TestFirstChunksLeaveOutDocumentRowsUntilChosen(t *testing.T) {
	line := func(layer string) *geom.BoardGraphic {
		return &geom.BoardGraphic{Layer: layer, Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: []*geom.Point{{X: 0, Y: 0}, {X: 1_000_000, Y: 0}}}}
	}
	b := &geom.BoardGeometry{Graphics: []*geom.BoardGraphic{line("F.SilkS"), line("F.Fab"), line("F.ASSY_TOP.Assy"),
		line("B.ASSY_BOT.Assy"), line("DRILL-1-6.DrillDwg"), line("OUTLINE.Doc")}}
	rows := BoardLayers(b)
	if got, want := FirstChunks(rows, false, nil), []string{OtherChunk, "F.SilkS"}; !slices.Equal(got, want) {
		t.Errorf("first chunks with no choice %v, want %v", got, want)
	}
	got := FirstChunks(rows, true, []string{"F.Fab", "B.ASSY_BOT.Assy", "OUTLINE.Doc"})
	if want := []string{OtherChunk, "F.SilkS", "DRILL-1-6.DrillDwg", "F.ASSY_TOP.Assy"}; !slices.Equal(got, want) {
		t.Errorf("first chunks with a choice %v, want %v", got, want)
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

// A board's solder mask and paste rows say so, so a viewer's layer list can name them and carry a
// reader's choice to the other side when the view turns over (agni issue 2184).
func TestMaskAndPasteRowsHaveTheirOwnKinds(t *testing.T) {
	line := func(layer string) *geom.BoardGraphic {
		return &geom.BoardGraphic{Layer: layer, Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: []*geom.Point{{X: 0, Y: 0}, {X: 1_000_000, Y: 0}}}}
	}
	b := &geom.BoardGeometry{Graphics: []*geom.BoardGraphic{line("F.Mask"), line("B.Mask"), line("F.Paste"), line("B.Paste"), line("F.Adhes")}}
	want := map[string]string{"F.Mask": "mask", "B.Mask": "mask", "F.Paste": "paste", "B.Paste": "paste", "F.Adhes": "graphic"}
	got := map[string]string{}
	for _, r := range BoardLayers(b) {
		got[r.GetName()] = r.GetKind()
	}
	if len(got) != len(want) {
		t.Errorf("%d rows, want %d: %v", len(got), len(want), got)
	}
	for name, kind := range want {
		if got[name] != kind {
			t.Errorf("row %s kind %q, want %q", name, got[name], kind)
		}
	}
}
