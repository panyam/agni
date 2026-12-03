package render

import (
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A field that names its own font, such as xschem's font=Monospace on a code block, draws in it in
// both renderers, and a field that names none draws in the sheet's font (agni issue 154).
func TestAFieldDrawsInItsOwnFont(t *testing.T) {
	sheet := &geom.SheetGeometry{Id: "s1", Placements: []*geom.SymbolPlacement{{
		RefDes: "X1",
		Fields: []*geom.Field{
			{Name: "Annotation", Value: ".op", Origin: &geom.Point{X: 0, Y: 0}, Height: 100, Visible: true, Font: "Monospace"},
			{Name: "Annotation", Value: "CMDS", Origin: &geom.Point{X: 0, Y: 500}, Height: 100, Visible: true},
		},
	}}}
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{sheet}}

	out := SheetSVG(g, sheet)
	at := strings.Index(out, `font-family="Monospace"`)
	if at < 0 {
		t.Fatalf("the SVG names no Monospace group:\n%s", out)
	}
	end := at + strings.Index(out[at:], "</g>")
	op, cmds := strings.Index(out, ">.op<"), strings.Index(out, ">CMDS<")
	if !(at < op && op < end) || !(cmds > end || cmds < at) || strings.Count(out, `font-family="Monospace"`) != 1 {
		t.Errorf("want .op inside the one Monospace group and CMDS outside it, got group %d to %d, .op at %d, CMDS at %d", at, end, op, cmds)
	}

	fonts := map[string]string{}
	for _, l := range PackedLabels(PackSheet(g, sheet)) {
		fonts[l.GetText()] = l.GetFontFamily()
	}
	if fonts[".op"] != "Monospace" || fonts["CMDS"] != "" {
		t.Errorf("packed label fonts %v, want .op in Monospace and CMDS in the sheet's", fonts)
	}
}
