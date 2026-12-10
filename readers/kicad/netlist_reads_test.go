package kicad

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// wholeNetlist reads a board's netlist from the whole tree, as Read did before agni issue 2344.
func wholeNetlist(t *testing.T, raw []byte, src string) (*ir.Design, error) {
	t.Helper()
	root, _, err := parseBoard(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return extractPCB(root, src), nil
}

// TestBoardNetlistReadsMatch reads every .kicad_pcb in the repo with Read and from the whole tree,
// and wants the same design from each (agni issue 2344).
func TestBoardNetlistReadsMatch(t *testing.T) {
	files := boardSweepFiles(t)
	if len(files) < 15 {
		t.Fatalf("found %d .kicad_pcb files, want at least 15", len(files))
	}
	compared, withNets := 0, 0
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		src := filepath.Base(p)
		want, werr := wholeNetlist(t, raw, src)
		got, err := Read(bytes.NewReader(raw), src)
		if (err != nil) != (werr != nil) {
			t.Errorf("%s: Read err %v, whole read err %v", p, err, werr)
			continue
		}
		if err != nil {
			continue
		}
		if !proto.Equal(got, want) {
			t.Errorf("%s: Read differs from the whole read: %d parts and %d nets against %d and %d",
				p, len(got.Components), len(got.Nets), len(want.Components), len(want.Nets))
		}
		compared++
		if len(want.Nets) > 0 {
			withNets++
		}
	}
	if compared < 15 || withNets < 10 {
		t.Errorf("compared %d boards, %d with nets; want at least 15 and 10", compared, withNets)
	}
	t.Logf("compared %d boards, %d with nets", compared, withNets)
}
