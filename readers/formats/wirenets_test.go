package formats

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
)

// The KiCad parse keeps its net solve for the geometry read, and a derived design leaves it out, so
// analyses and the wire never carry it (agni issue 2136).
func TestOnlyTheParseKeepsTheKiCadNetSolve(t *testing.T) {
	const sch = "../kicad/testdata/hier_root.kicad_sch"
	kept := func(l *Loader) int {
		d, err := l.ReadDesign(sch)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range d.GetFidelity() {
			if f.GetNote() == "wire_nets" {
				n++
			}
		}
		return n
	}
	if n := kept(&Loader{ParseOnly: true}); n != 1 {
		t.Errorf("the parse keeps %d wire maps, want 1", n)
	}
	if n := kept(&Loader{}); n != 0 {
		t.Errorf("the derived design keeps %d wire maps, want none", n)
	}
}

// A geometry read takes the net solve from WiresFrom only when that design was read from the
// schematic being drawn. Under SourceName both names are renamed alike (agni issue 2136).
func TestAGeometryReadTakesTheSolveOnlyFromItsOwnDesign(t *testing.T) {
	const sch = "../kicad/testdata/hier_root.kicad_sch"
	rename := func(p string) string { return "mnt/" + strings.TrimPrefix(p, "../kicad/testdata/") }
	l := &Loader{ParseOnly: true, SourceName: rename}
	d, err := l.ReadDesign(sch)
	if err != nil {
		t.Fatal(err)
	}
	if got := (&Loader{SourceName: rename, WiresFrom: d}).wiresFrom(sch); got != d {
		t.Error("the design read from the schematic being drawn was not used")
	}
	if got := (&Loader{SourceName: rename, WiresFrom: d}).wiresFrom("../kicad/testdata/hier.kicad_sch"); got != nil {
		t.Error("a design read from another schematic was used")
	}
	alone, err := (&Loader{SourceName: rename}).FaithfulGeometry(sch)
	if err != nil {
		t.Fatal(err)
	}
	given, err := (&Loader{SourceName: rename, WiresFrom: d}).FaithfulGeometry(sch)
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(alone, given) {
		t.Error("the geometry read given its design draws differently from the read alone")
	}
}
