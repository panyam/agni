package render

import (
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A board text's kind reaches both renderers, so a viewer can show, hide or thin each kind on its own
// (agni issue 2251). A footprint library such as Antmicro's stamps an author and a licence line on
// every part's fab layer, and a reader turns those off without turning off the fab outlines.
func TestABoardTextsKindReachesBothRenderers(t *testing.T) {
	texts := []*geom.BoardText{
		{Text: "R1", Kind: "reference", Layer: "F.SilkS", Height: 1_000_000, At: &geom.Point{X: 0, Y: 0}},
		{Text: "10k", Kind: "value", Layer: "F.Fab", Height: 1_000_000, At: &geom.Point{X: 0, Y: 2_000_000}},
		{Text: "License: Apache-2.0", Kind: "user", Layer: "F.Fab", Height: 1_000_000, At: &geom.Point{X: 0, Y: 4_000_000}},
		{Text: "Rev B", Kind: "gr", Layer: "F.SilkS", Height: 1_000_000, At: &geom.Point{X: 0, Y: 6_000_000}},
	}
	b := &geom.BoardGeometry{UnitNm: 1, Texts: texts}

	svg := BoardSVG(b)
	for _, want := range texts {
		if !strings.Contains(svg, `data-text-kind="`+want.GetKind()+`"`) {
			t.Errorf("the SVG board carries no %s text", want.GetKind())
		}
	}

	byText := map[string]string{}
	n := 0
	for _, l := range PackedLabels(PackBoard(b)) {
		byText[l.GetText()] = l.GetKind()
		n++
	}
	if n != len(texts) {
		t.Fatalf("the packed board has %d labels, want %d", n, len(texts))
	}
	for _, want := range texts {
		if got := byText[want.GetText()]; got != want.GetKind() {
			t.Errorf("the packed %q reads kind %q, want %q", want.GetText(), got, want.GetKind())
		}
	}
}

// A schematic's labels have no kind, so its packed sheet carries no kind column.
func TestLabelsWithNoKindPackNoKindColumn(t *testing.T) {
	cols := packLabels([]*geom.PackedLabel{{Text: "VCC"}, {Text: "GND"}})
	if len(cols.GetKinds()) != 0 {
		t.Errorf("labels with no kind packed %d kinds, want none", len(cols.GetKinds()))
	}
}
