package kicad

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// sheetSweepFiles lists every .kicad_sch the repo's tests hold, plus the sample corpus's when it is
// linked.
func sheetSweepFiles(t *testing.T) []string {
	t.Helper()
	roots := []string{"testdata", filepath.Join("..", "..", "core", "render", "testdata"), filepath.Join("..", "..", "examples")}
	if s, err := filepath.EvalSymlinks(filepath.Join("..", "..", "tools", "samples")); err == nil {
		roots = append(roots, s)
	}
	var out []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".kicad_sch") {
				out = append(out, p)
			}
			return nil
		})
	}
	return out
}

// readSheetNetlist reads a schematic and the sheets beside it as its hierarchy's netlist.
func readSheetNetlist(raw []byte, p string) (*ir.Design, bool, error) {
	dir := filepath.Dir(p)
	open := func(name string) ([]byte, error) {
		if name == "" || strings.Contains(name, "..") {
			return nil, errors.New("not a sheet beside the root")
		}
		return os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	}
	return ReadSchematicHierarchyNets(filepath.Base(p), raw, open)
}

// bothSheetReads runs a schematic netlist test against the walk as it reads, as the "skips"
// subtest, and against the walk parsing every list, as "whole" (agni issue 2349).
func bothSheetReads(t *testing.T, test func(t *testing.T)) {
	t.Helper()
	t.Run("skips", test)
	t.Run("whole", func(t *testing.T) {
		readSchNetlistWholeTree = true
		defer func() { readSchNetlistWholeTree = false }()
		test(t)
	})
}

// TestSheetNetlistReadsMatch reads every .kicad_sch in the repo as a hierarchy's root, with the walk
// as it reads and parsing every list, and wants the same design from each (agni issue 2349).
func TestSheetNetlistReadsMatch(t *testing.T) {
	files := sheetSweepFiles(t)
	if len(files) < 40 {
		t.Fatalf("found %d .kicad_sch files, want at least 40", len(files))
	}
	compared, withNets := 0, 0
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		got, gotComplete, err := readSheetNetlist(raw, p)
		readSchNetlistWholeTree = true
		want, wantComplete, werr := readSheetNetlist(raw, p)
		readSchNetlistWholeTree = false
		if (err != nil) != (werr != nil) {
			t.Errorf("%s: read err %v, whole read err %v", p, err, werr)
			continue
		}
		if err != nil {
			continue
		}
		if gotComplete != wantComplete || !proto.Equal(got, want) {
			t.Errorf("%s: the read differs from the whole read: %d parts and %d nets against %d and %d",
				p, len(got.Components), len(got.Nets), len(want.Components), len(want.Nets))
		}
		compared++
		if len(want.Nets) > 0 {
			withNets++
		}
	}
	if compared < 40 || withNets < 30 {
		t.Errorf("compared %d schematics, %d with nets; want at least 40 and 30", compared, withNets)
	}
	t.Logf("compared %d schematics, %d with nets", compared, withNets)
}
