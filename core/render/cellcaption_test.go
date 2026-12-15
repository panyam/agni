package render

import (
	"os"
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
