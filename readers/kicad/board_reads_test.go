package kicad

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// boardSweepFiles lists every .kicad_pcb the repo's tests hold, plus the sample corpus's when it is
// linked. tools/samples is a symlink in a worktree, and WalkDir does not follow one, so the walk
// starts at its target.
func boardSweepFiles(t *testing.T) []string {
	t.Helper()
	roots := []string{"testdata", filepath.Join("..", "..", "core", "render", "testdata")}
	if s, err := filepath.EvalSymlinks(filepath.Join("..", "..", "tools", "samples")); err == nil {
		roots = append(roots, s)
	}
	var out []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".kicad_pcb") {
				out = append(out, p)
			}
			return nil
		})
	}
	return out
}

// noModels answers every model as missing, so a read with models fills the unread list without a
// model library.
func noModels(string) ([]byte, error) { return nil, ErrModelNotFound }

// wholeBoard reads a board as one tree, with models when open is set.
func wholeBoard(t *testing.T, raw []byte, src string, open ModelOpener) (*geom.BoardGeometry, error) {
	t.Helper()
	readBoardWholeTree = true
	defer func() { readBoardWholeTree = false }()
	if open != nil {
		return ReadBoardGeometryWithModels(bytes.NewReader(raw), src, open)
	}
	return ReadBoardGeometry(bytes.NewReader(raw), src)
}

// itemsAfterHeader counts a board's top-level items, and reports whether its layer table and setup
// both come before the first of them, so each item converts as its list closes.
func itemsAfterHeader(t *testing.T, raw []byte) (items int, headerFirst bool) {
	t.Helper()
	root, _, err := parseBoard(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	var layers, setup bool
	for _, k := range root.Kids {
		switch h := k.Head(); h {
		case "layers":
			layers = true
		case "setup":
			setup = true
		default:
			for _, ih := range boardItemHeads[:len(boardItemHeads)-2] {
				if h == ih {
					if items == 0 {
						headerFirst = layers && setup
					}
					items++
				}
			}
		}
	}
	return items, headerFirst
}

// TestBoardReadsMatch reads every .kicad_pcb in the repo item by item and as one tree, with and
// without models, and wants the same board from each (agni issue 2338). A board whose layer table
// and setup come first converts every item as it closes, and any other converts none.
func TestBoardReadsMatch(t *testing.T) {
	files := boardSweepFiles(t)
	if len(files) < 15 {
		t.Fatalf("found %d .kicad_pcb files, want at least 15", len(files))
	}
	var built int
	observeBoardRead = func(n int) { built = n }
	defer func() { observeBoardRead = nil }()
	compared, streamed := 0, 0
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		src := filepath.Base(p)
		for _, open := range []ModelOpener{nil, noModels} {
			want, werr := wholeBoard(t, raw, src, open)
			built = -1
			var got *geom.BoardGeometry
			var err error
			if open != nil {
				got, err = ReadBoardGeometryWithModels(bytes.NewReader(raw), src, open)
			} else {
				got, err = ReadBoardGeometry(bytes.NewReader(raw), src)
			}
			if (err != nil) != (werr != nil) {
				t.Errorf("%s: item read err %v, whole read err %v", p, err, werr)
				continue
			}
			if err != nil {
				continue
			}
			if !proto.Equal(got, want) {
				t.Errorf("%s (models %v): the item read differs from the whole read", p, open != nil)
			}
			items, headerFirst := itemsAfterHeader(t, raw)
			switch {
			case headerFirst && built != items:
				t.Errorf("%s: converted %d of %d items as they closed, want all", p, built, items)
			case !headerFirst && built != 0:
				t.Errorf("%s: converted %d items as they closed with no layer table and setup first, want 0", p, built)
			}
			if open == nil {
				compared++
				if built > 0 {
					streamed++
				}
			}
		}
	}
	if compared < 15 || streamed == 0 {
		t.Errorf("compared %d boards, %d item by item; want at least 15, and some item by item", compared, streamed)
	}
	t.Logf("compared %d boards, %d item by item", compared, streamed)
}

// TestALateNetRowNamesAnEarlierTrack reads a board whose net table comes after a segment that names
// net 1 by number (agni issue 2338). The segment converts as its list closes, and takes its net's
// name from the whole table.
func TestALateNetRowNamesAnEarlierTrack(t *testing.T) {
	raw := []byte(`(kicad_pcb (version 20240108)
	(layers (0 "F.Cu" signal) (31 "B.Cu" signal))
	(setup (pad_to_mask_clearance 0))
	(segment (start 0 0) (end 1 0) (width 0.25) (layer "F.Cu") (net 1))
	(net 0 "")
	(net 1 "GND"))`)
	var built int
	observeBoardRead = func(n int) { built = n }
	defer func() { observeBoardRead = nil }()
	got, err := ReadBoardGeometry(bytes.NewReader(raw), "late-net.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if built != 1 {
		t.Errorf("converted %d items as they closed, want 1", built)
	}
	if len(got.Nets) != 1 || got.Nets[0].Net != "GND" || len(got.Nets[0].Segments) != 1 {
		t.Fatalf("nets = %v, want GND with one segment", got.Nets)
	}
	want, err := wholeBoard(t, raw, "late-net.kicad_pcb", nil)
	if err != nil || !proto.Equal(got, want) {
		t.Errorf("the item read differs from the whole read (%v)", err)
	}
}

// TestAnItemBeforeTheSetupIsReadWhole reads a board whose via comes before the setup that opens its
// mask (agni issue 2338). No item converts as it closes, and the via takes the setup's windows and
// margin at the end, as the whole read gives them.
func TestAnItemBeforeTheSetupIsReadWhole(t *testing.T) {
	raw := []byte(`(kicad_pcb (version 20250000)
	(layers (0 "F.Cu" signal) (31 "B.Cu" signal))
	(net 0 "")
	(net 1 "GND")
	(via (at 0 0) (size 0.6) (drill 0.3) (layers "F.Cu" "B.Cu") (net 1))
	(setup (pad_to_mask_clearance 0.05) (tenting (front no) (back no))))`)
	var built int
	observeBoardRead = func(n int) { built = n }
	defer func() { observeBoardRead = nil }()
	got, err := ReadBoardGeometry(bytes.NewReader(raw), "via-first.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if built != 0 {
		t.Errorf("converted %d items as they closed, want 0", built)
	}
	if len(got.Nets) != 1 || len(got.Nets[0].Vias) != 1 {
		t.Fatalf("nets = %v, want GND with one via", got.Nets)
	}
	if v := got.Nets[0].Vias[0]; len(v.MaskLayers) != 2 || v.GetMaskMargin() != 50_000 {
		t.Errorf("via mask layers %v, margin %d; want F.Mask and B.Mask, 50000", v.MaskLayers, v.GetMaskMargin())
	}
	want, err := wholeBoard(t, raw, "via-first.kicad_pcb", nil)
	if err != nil || !proto.Equal(got, want) {
		t.Errorf("the item read differs from the whole read (%v)", err)
	}
}

// bothBoardReads runs a board test against the item read, as the "items" subtest, and against the
// whole-tree read, as "whole" (agni issues 2338 and 2344). A board with no layer table and setup
// before its first item takes the whole-tree read in both. The netlist read, Read, takes the
// whole-tree read in "whole" too.
func bothBoardReads(t *testing.T, test func(t *testing.T)) {
	t.Helper()
	t.Run("items", test)
	t.Run("whole", func(t *testing.T) {
		readBoardWholeTree, readNetlistWholeTree = true, true
		defer func() { readBoardWholeTree, readNetlistWholeTree = false, false }()
		test(t)
	})
}
