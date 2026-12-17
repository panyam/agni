package fshost_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/internal/archivefs"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/goapplib/storage/mounts"
)

func jetsonCut() fstest.MapFS {
	return fstest.MapFS{
		"boards/cut/cut.kicad_sch":   {Data: []byte("(kicad_sch root)")},
		"boards/cut/power.kicad_sch": {Data: []byte("(kicad_sch power)")},
		"boards/cut/cut.kicad_pcb":   {Data: []byte("(kicad_pcb)")},
		"boards/cut/design.yaml":     {Data: []byte("entry: cut.kicad_sch\n")},
		"boards/other/other.edn":     {Data: []byte("(edif other)")},
	}
}

func TestFileSetHashMovesWithEveryFileInTheDesignsFolder(t *testing.T) {
	base := fshost.FileSetHash(jetsonCut(), "boards/cut/cut.kicad_sch", nil)
	if base == "" {
		t.Fatal("the cut's identity is empty")
	}
	for _, name := range []string{"boards/cut/power.kicad_sch", "boards/cut/cut.kicad_pcb", "boards/cut/design.yaml"} {
		fsys := jetsonCut()
		fsys[name] = &fstest.MapFile{Data: append(append([]byte{}, fsys[name].Data...), '\n')}
		if got := fshost.FileSetHash(fsys, "boards/cut/cut.kicad_sch", nil); got == base {
			t.Errorf("editing %s left the identity at %s", name, got)
		}
	}
	added := jetsonCut()
	added["boards/cut/usb.kicad_sch"] = &fstest.MapFile{Data: []byte("(kicad_sch usb)")}
	if got := fshost.FileSetHash(added, "boards/cut/cut.kicad_sch", nil); got == base {
		t.Errorf("adding a sub-sheet left the identity at %s", got)
	}
}

func TestFileSetHashIgnoresFilesOutsideTheFolderAndHiddenOnes(t *testing.T) {
	base := fshost.FileSetHash(jetsonCut(), "boards/cut/cut.kicad_sch", nil)
	fsys := jetsonCut()
	fsys["boards/other/other.edn"] = &fstest.MapFile{Data: []byte("(edif other changed)")}
	fsys["boards/cut/.agni-sums.json"] = &fstest.MapFile{Data: []byte("{}")}
	if got := fshost.FileSetHash(fsys, "boards/cut/cut.kicad_sch", nil); got != base {
		t.Errorf("a file outside the folder or a hidden one moved the identity: %s, want %s", got, base)
	}
}

func TestFileSetHashIsTheSameWhereverTheFolderSits(t *testing.T) {
	moved := fstest.MapFS{}
	for name, f := range jetsonCut() {
		moved["elsewhere/"+name] = f
	}
	a := fshost.FileSetHash(jetsonCut(), "boards/cut/cut.kicad_sch", nil)
	b := fshost.FileSetHash(moved, "elsewhere/boards/cut/cut.kicad_sch", nil)
	if a != b {
		t.Errorf("the same folder at two paths hashes %s and %s", a, b)
	}
}

func TestFileSetHashOfAnUnreadableEntryIsEmpty(t *testing.T) {
	if got := fshost.FileSetHash(jetsonCut(), "boards/cut/missing.kicad_sch", nil); got != "" {
		t.Errorf("a missing entry hashes %q, want empty", got)
	}
}

func TestAHostsDesignHashMovesWhenASubSheetChanges(t *testing.T) {
	ctx := context.Background()
	u := mounts.URI{Mount: "p", Path: "boards/cut/cut.kicad_sch"}
	before, err := fshost.New(fshost.Mount{Name: "p", FS: jetsonCut()}).DesignHash(ctx, u)
	if err != nil || before == "" {
		t.Fatalf("DesignHash = %q, %v", before, err)
	}
	edited := jetsonCut()
	edited["boards/cut/power.kicad_sch"] = &fstest.MapFile{Data: []byte("(kicad_sch power edited)")}
	after, err := fshost.New(fshost.Mount{Name: "p", FS: edited}).DesignHash(ctx, u)
	if err != nil || after == before {
		t.Errorf("after the sub-sheet's edit DesignHash = %q, %v; want other than %s", after, err, before)
	}
}

// writeTgz writes a gzipped tar holding files to path.
func writeTgz(t *testing.T, path string, files map[string]string) {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, n := range slices.Sorted(maps.Keys(files)) {
		if err := tw.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: int64(len(files[n]))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(files[n])); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A design whose folder holds a packed board has one identity on every host. agni serve reads it
// through a mount that expands archives, and `agni check --url-base` reads the plain folder. Hashing
// the archive by its members' names gave the two different revisions (agni issue 2724).
func TestFileSetHashIsOneValueWhetherArchivesExpandOrNot(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cut.kicad_sch"), []byte("(kicad_sch root)"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTgz(t, filepath.Join(dir, "odb.tgz"), map[string]string{"job/matrix/matrix": "m", "job/misc/info": "i"})
	plain := fshost.FileSetHash(os.DirFS(dir), "cut.kicad_sch", nil)
	if plain == "" {
		t.Fatal("the plain folder hashed to nothing")
	}
	for _, c := range []struct {
		name  string
		fsys  fs.FS
		entry string
	}{
		{"archivefs.Expand", archivefs.Expand(os.DirFS(dir)), "cut.kicad_sch"},
		{"fshost.ExpandArchives", fshost.ExpandArchives(os.DirFS(dir)), "cut.kicad_sch"},
		{"a mount over archivefs.Expand", fshost.Root([]fshost.Mount{{Name: "m", FS: archivefs.Expand(os.DirFS(dir))}}), "m/cut.kicad_sch"},
	} {
		if got := fshost.FileSetHash(c.fsys, c.entry, &fshost.SumCache{}); got != plain {
			t.Errorf("through %s the design is %s, and %s in the plain folder", c.name, got, plain)
		}
	}
}
