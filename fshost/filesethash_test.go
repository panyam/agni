package fshost_test

import (
	"context"
	"testing"
	"testing/fstest"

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
