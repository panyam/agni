package render

import (
	"os"
	"strings"
	"testing"

	"github.com/panyam/agni/readers/edif"
)

// An export that captions U1 with its library cell, 40012345, rather than its MPN packs that caption
// as kind "cell" with U1 as its part, so a viewer can compare the two (agni issue 2581). Its other
// labels name no part.
func TestACellCaptionPacksItsKindAndItsPart(t *testing.T) {
	f, err := os.Open("../../readers/edif/testdata/caption-vs-mpn.eds")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := edif.ReadSchematic(f, "caption-vs-mpn.eds")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.GetSheets()) != 1 {
		t.Fatalf("read %d sheets, want 1", len(g.GetSheets()))
	}
	labels := PackedLabels(PackSheet(g, g.Sheets[0]))
	cells, others := 0, 0
	for _, l := range labels {
		switch {
		case l.GetKind() == "cell":
			cells++
			if l.GetText() != "40012345" || l.GetRefDes() != "U1" {
				t.Errorf("the cell caption packs %q for %q, want 40012345 for U1", l.GetText(), l.GetRefDes())
			}
		case l.GetRefDes() == "":
			others++
		}
	}
	if cells != 1 {
		t.Errorf("packed %d cell captions, want 1", cells)
	}
	// U1's designator, its two pin names and the page's ruler text all name no cell.
	if others < 3 {
		t.Errorf("packed %d labels outside any part, want at least 3; labels: %v", others, labels)
	}
}

// The SVG drawing tags U1's Cell caption with U1, so the viewer can mark it in that drawing too
// (agni issue 2584). Only the Cell field is tagged.
func TestASheetSVGTagsACellCaptionWithItsPart(t *testing.T) {
	f, err := os.Open("../../readers/edif/testdata/caption-vs-mpn.eds")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := edif.ReadSchematic(f, "caption-vs-mpn.eds")
	if err != nil {
		t.Fatal(err)
	}
	out := SheetSVG(g, g.Sheets[0])
	if n := strings.Count(out, `data-caption-ref="U1"`); n != 1 {
		t.Fatalf("the SVG tags %d captions with U1, want 1", n)
	}
	if n := strings.Count(out, "data-caption-ref="); n != 1 {
		t.Errorf("the SVG tags %d captions in all, want 1", n)
	}
	i := strings.Index(out, `data-caption-ref="U1"`)
	if j := strings.Index(out[i:], "40012345"); j < 0 || j > 400 {
		t.Errorf("the tagged group does not hold the caption 40012345")
	}
}
