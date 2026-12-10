package main

import (
	"bytes"
	"testing"

	"github.com/panyam/agni/readers/edif"
)

// TestTheGeneratedFileReads holds the generator to a file the schematic reader reads in full: every
// page a sheet, every part and ground symbol placed, and every tenth part relabelled by the viewMap.
func TestTheGeneratedFileReads(t *testing.T) {
	const pages, parts = 3, 9
	var b bytes.Buffer
	write(&b, pages, parts)
	g, err := edif.ReadSchematic(bytes.NewReader(b.Bytes()), "sheets.edf")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.GetSheets()) != pages {
		t.Fatalf("%d sheets, want %d", len(g.GetSheets()), pages)
	}
	for _, sh := range g.GetSheets() {
		// A ground symbol sits on every fourth wire, and parts-1 wires join the parts.
		if got, want := len(sh.GetPlacements()), parts+(parts+2)/4; got != want {
			t.Errorf("sheet %s places %d, want %d", sh.GetId(), got, want)
		}
		if got := len(sh.GetWires()); got != parts-1 {
			t.Errorf("sheet %s has %d wires, want %d", sh.GetId(), got, parts-1)
		}
	}
	if got, want := len(g.GetBackAnnotated()), (pages*parts+9)/10; got != want {
		t.Errorf("%d placements relabelled, want %d", got, want)
	}
	if len(g.GetSymbols()) != 4 {
		t.Errorf("%d symbols, want the ground and three parts", len(g.GetSymbols()))
	}
}
