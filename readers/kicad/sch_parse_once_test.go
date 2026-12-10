package kicad

import (
	"strings"
	"testing"
)

// countingOpen counts how often each sheet file is opened.
func countingOpen(t *testing.T, opens map[string]int) func(string) ([]byte, error) {
	open := hierOpen(t)
	return func(rel string) ([]byte, error) {
		if strings.HasSuffix(rel, ".kicad_sch") {
			opens[rel]++
		}
		return open(rel)
	}
}

// One read opens each sheet file once, though the bus-alias pass, the net solve and the walk all
// read it and hier_root places its child twice (agni 2131). Jetson's open tokenized every sheet six
// times.
func TestAHierarchyReadOpensEachSheetOnce(t *testing.T) {
	root := readFixture(t, "hier_root.kicad_sch")
	for _, read := range []struct {
		name string
		run  func(open func(string) ([]byte, error)) error
	}{
		{"netlist", func(open func(string) ([]byte, error)) error {
			_, _, err := ReadSchematicHierarchyNets("hier_root.kicad_sch", root, open)
			return err
		}},
		{"geometry", func(open func(string) ([]byte, error)) error {
			_, err := ReadSchematicHierarchy("hier_root.kicad_sch", root, open)
			return err
		}},
	} {
		opens := map[string]int{}
		if err := read.run(countingOpen(t, opens)); err != nil {
			t.Fatal(err)
		}
		if len(opens) == 0 {
			t.Fatalf("the %s read opened no sub-sheet, so the count shows nothing", read.name)
		}
		for file, n := range opens {
			if n != 1 {
				t.Errorf("the %s read opened %s %d times, want once", read.name, file, n)
			}
		}
	}
}

// A sheet's bytes go once its tree is parsed, and a later parse returns the same tree (agni issue
// 2349). Jetson's walk held all 11 MB of its sheets until it ended.
func TestSheetTreesLetGoOfAParsedSheetsBytes(t *testing.T) {
	trees := newSheetTrees(hierOpen(t))
	b, err := trees.open("hier_child.kicad_sch")
	if err != nil || len(b) == 0 {
		t.Fatalf("open: %d bytes, %v", len(b), err)
	}
	n, err := trees.parse("hier_child.kicad_sch", b)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := trees.open("hier_child.kicad_sch"); err != nil || again != nil {
		t.Errorf("open after the parse: %d bytes, %v; want none", len(again), err)
	}
	if again, err := trees.parse("hier_child.kicad_sch", nil); err != nil || again != n {
		t.Errorf("a second parse returned another tree (%v)", err)
	}
}
