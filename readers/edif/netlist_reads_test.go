package edif

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// readNetlistBothWays reads an EDIF file's netlist with ReadWith and from the whole tree, flattened
// and not, and fails a test when the two differ (agni issue 2344). It returns the unflattened
// design.
func readNetlistBothWays(t *testing.T, name string, data []byte) *ir.Design {
	t.Helper()
	var first *ir.Design
	for _, flatten := range []bool{false, true} {
		opts := Options{FlattenHierarchy: flatten}
		got, err := ReadWith(bytes.NewReader(data), name, opts)
		readNetlistWholeTree = true
		want, werr := ReadWith(bytes.NewReader(data), name, opts)
		readNetlistWholeTree = false
		if (err != nil) != (werr != nil) {
			t.Errorf("%s (flatten %v): ReadWith err %v, whole read err %v", name, flatten, err, werr)
			continue
		}
		if err == nil && !proto.Equal(got, want) {
			t.Errorf("%s (flatten %v): ReadWith differs from the whole read: %d parts and %d nets against %d and %d",
				name, flatten, len(got.Components), len(got.Nets), len(want.Components), len(want.Nets))
		}
		if !flatten {
			first = got
		}
	}
	return first
}

// TestEveryEDIFNetlistReadsAsTheWholeTreeDoes holds the netlist read to the whole tree's on every
// EDIF fixture and corpus file (agni issue 2344).
func TestEveryEDIFNetlistReadsAsTheWholeTreeDoes(t *testing.T) {
	files := edifFiles(t, "testdata")
	fixtures := len(files)
	files = append(files, edifFiles(t, filepath.Join("..", "..", "tools", "samples"))...)
	if fixtures < 40 {
		t.Fatalf("found %d EDIF fixtures under testdata, want at least 40", fixtures)
	}
	withNets := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if d := readNetlistBothWays(t, filepath.Base(f), data); len(d.GetNets()) > 0 {
			withNets++
		}
	}
	if withNets < 30 {
		t.Errorf("%d of %d EDIF files read with nets, want at least 30", withNets, len(files))
	}
	t.Logf("compared %d EDIF files, %d of them from the sample corpus, %d with nets", len(files), len(files)-fixtures, withNets)
}
