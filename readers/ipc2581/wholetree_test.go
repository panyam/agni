package ipc2581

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

// wholeTreeBoard reads a file keeping every LayerFeature whole until the end, as ReadBoardGeometry
// did before it drew each one as it decoded (agni issue 2338).
func wholeTreeBoard(t *testing.T, raw []byte, src string) *geom.BoardGeometry {
	t.Helper()
	readWholeTree = true
	defer func() { readWholeTree = false }()
	g, f, err := readBoardGeometry(bytes.NewReader(raw), src)
	if err != nil {
		t.Fatalf("whole-tree read %s: %v", src, err)
	}
	if f.Stream.drawn != 0 {
		t.Fatalf("whole-tree read %s drew %d LayerFeatures as they decoded, want 0", src, f.Stream.drawn)
	}
	return g
}

// ipcSweepFiles lists every IPC-2581 file the repo's tests hold, plus the sample corpus's when it
// is linked. tools/samples is a symlink in a worktree, and WalkDir does not follow one, so the walk
// starts at its target.
func ipcSweepFiles(t *testing.T) []string {
	t.Helper()
	var out []string
	roots := []string{"testdata", filepath.Join("..", "..", "core", "render", "testdata")}
	if s, err := filepath.EvalSymlinks(filepath.Join("..", "..", "tools", "samples")); err == nil {
		roots = append(roots, s)
	}
	if p := os.Getenv("AGNI_IPC_SWEEP"); p != "" {
		roots = append(roots, p)
	}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".xml") {
				return nil
			}
			head := make([]byte, 512)
			fh, err := os.Open(p)
			if err != nil {
				return nil
			}
			n, _ := fh.Read(head)
			fh.Close()
			if bytes.Contains(head[:n], []byte("<IPC-2581")) {
				out = append(out, p)
			}
			return nil
		})
	}
	return out
}

// TestBoardGeometryMatchesTheWholeTreeRead reads every IPC-2581 file in the repo both ways, and
// wants the same board from each (agni issue 2338). AGNI_IPC_SWEEP names one more file or folder,
// such as a generated pour board.
func TestBoardGeometryMatchesTheWholeTreeRead(t *testing.T) {
	files := ipcSweepFiles(t)
	if len(files) < 12 {
		t.Fatalf("found %d IPC-2581 files, want at least 12 (the reader's and core/render's fixtures)", len(files))
	}
	compared, drawn := 0, 0
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		got, f, err := readBoardGeometry(bytes.NewReader(raw), filepath.Base(p))
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		want := wholeTreeBoard(t, raw, filepath.Base(p))
		if !proto.Equal(got, want) {
			t.Errorf("%s: the board differs from the whole-tree read", p)
		}
		compared++
		// Every file here states its units before its LayerFeatures, so each one draws as it decodes.
		if f.units() != "" && f.Stream.drawn != len(f.Features) {
			t.Errorf("%s: drew %d of %d LayerFeatures as they decoded, want all", p, f.Stream.drawn, len(f.Features))
		}
		drawn += f.Stream.drawn
	}
	if drawn == 0 {
		t.Errorf("no LayerFeature drew as it decoded")
	}
	t.Logf("compared %d IPC-2581 files, %d LayerFeatures drawn as they decoded", compared, drawn)
}

// bothBoardReads runs a board test against the read that draws each LayerFeature as it decodes, as
// the "drawn" subtest, and against the whole-tree read, as "whole" (agni issue 2338). A file whose
// units come after its LayerFeatures takes the whole-tree read in both.
func bothBoardReads(t *testing.T, test func(t *testing.T)) {
	t.Helper()
	t.Run("drawn", test)
	t.Run("whole", func(t *testing.T) {
		readWholeTree = true
		defer func() { readWholeTree = false }()
		test(t)
	})
}
