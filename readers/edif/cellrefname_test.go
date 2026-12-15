package edif

import (
	"os"
	"testing"

	"github.com/panyam/agni/core/classify"
)

// An export that draws a cell's name on the sheet writes the instance's cellRef as
// (cellRef (name &c40012345 (display ...)) (libraryRef L)). The netlist read links each part to that
// cell as it does a bare (cellRef &c40012345 ...), so its pins and its cell's part number reach it
// (agni issue 2584).
func TestADisplayedCellRefLinksThePartToItsCell(t *testing.T) {
	f, err := os.Open("testdata/symbol-left-behind.eds")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d, err := Read(f, "symbol-left-behind.eds")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.GetComponents()) != 3 {
		t.Fatalf("read %d parts, want 3", len(d.GetComponents()))
	}
	// The section names the cell by its id, c40012345, as a bare cellRef does, and PartIndex resolves
	// the id to the part type it names 40012345.
	index := classify.PartIndex(d)
	for _, c := range d.GetComponents() {
		if len(c.GetSections()) != 1 {
			t.Fatalf("%s has %d sections, want 1", c.GetRefDes(), len(c.GetSections()))
		}
		if s := c.GetSections()[0]; s.GetPartRef() != "c40012345" || s.GetLibraryRef() != "L" {
			t.Errorf("%s links to part %q in %q, want c40012345 in L", c.GetRefDes(), s.GetPartRef(), s.GetLibraryRef())
		}
		if p := classify.FirstPart(index, c); p.GetName() != "40012345" || p.GetMpn() != "TLV70025DDCR" {
			t.Errorf("%s resolves to part %q stating %q, want 40012345 stating TLV70025DDCR", c.GetRefDes(), p.GetName(), p.GetMpn())
		}
	}
}
