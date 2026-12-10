package edif

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

// readSchematicBothWays reads data as ReadSchematic does, and again with the whole tree parsed
// before any sheet is built (agni issue 2338). It fails the test when the two differ.
func readSchematicBothWays(t *testing.T, name string, data []byte) *geom.SchematicGeometry {
	t.Helper()
	got, gotErr := ReadSchematic(bytes.NewReader(data), name)
	readWholeTree = true
	want, wantErr := ReadSchematic(bytes.NewReader(data), name)
	readWholeTree = false
	switch {
	case (gotErr == nil) != (wantErr == nil):
		t.Errorf("%s: error %v, whole tree %v", name, gotErr, wantErr)
	case gotErr != nil && gotErr.Error() != wantErr.Error():
		t.Errorf("%s: error %q, whole tree %q", name, gotErr, wantErr)
	case !proto.Equal(got, want):
		t.Errorf("%s: geometry differs from the whole-tree read:\n%s", name, firstDifference(got, want))
	}
	return got
}

// firstDifference shows the first line where two geometries' text forms part.
func firstDifference(got, want *geom.SchematicGeometry) string {
	opts := prototext.MarshalOptions{Multiline: true}
	g := strings.Split(opts.Format(got), "\n")
	w := strings.Split(opts.Format(want), "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var a, b string
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			return "line " + strconv.Itoa(i+1) + ":\n  read:       " + a + "\n  whole tree: " + b
		}
	}
	return "(the text forms match)"
}

// edifFiles lists the EDIF files under dir, following dir itself when it is a link, since WalkDir
// does not.
func edifFiles(t *testing.T, dir string) []string {
	t.Helper()
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil
	}
	var out []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".eds", ".edn", ".edf", ".edif":
			if !d.IsDir() {
				out = append(out, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestEveryEDIFFixtureReadsAsTheWholeTreeDoes holds ReadSchematic to the whole-tree read on every
// EDIF file the repo and the sample corpus hold (agni issue 2338).
func TestEveryEDIFFixtureReadsAsTheWholeTreeDoes(t *testing.T) {
	files := edifFiles(t, "testdata")
	fixtures := len(files)
	files = append(files, edifFiles(t, filepath.Join("..", "..", "tools", "samples"))...)
	// The count guard. testdata holds 44 EDIF files today, and a sweep over none of them passes.
	if fixtures < 40 {
		t.Fatalf("found %d EDIF fixtures under testdata, want at least 40", fixtures)
	}
	compared := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		readSchematicBothWays(t, filepath.Base(f), data)
		compared++
	}
	if compared != len(files) {
		t.Fatalf("compared %d files of %d", compared, len(files))
	}
	t.Logf("compared %d EDIF files, %d of them from the sample corpus", compared, compared-fixtures)
}
