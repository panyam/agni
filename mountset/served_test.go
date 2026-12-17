package mountset_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/panyam/goutils/mountfs"

	"github.com/panyam/agni/mountset"
)

func served(t *testing.T, table *mountset.Table, name string) fs.FS {
	t.Helper()
	for _, m := range table.Served() {
		if m.Name == name {
			return m.FS
		}
	}
	t.Fatalf("Served lists no mount %q", name)
	return nil
}

func TestServedReadsAMountAsResolveDoes(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write(t, filepath.Join(root, "designs", "top.kicad_sch"), "(kicad_sch)")
	write(t, filepath.Join(root, "libs", "real.kicad_sym"), "(sym)")
	write(t, filepath.Join(outside, "secret"), "no")
	if err := os.Symlink("real.kicad_sym", filepath.Join(root, "libs", "linked.kicad_sym")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if err := os.Symlink(filepath.Join("..", "..", filepath.Base(outside), "secret"), filepath.Join(root, "libs", "out")); err != nil {
		t.Fatal(err)
	}
	table := mountset.NewTable(mountset.Folder("Boards Lab", root))
	fsys := served(t, table, "Boards Lab")

	for name, want := range map[string]string{"designs/top.kicad_sch": "(kicad_sch)", "libs/linked.kicad_sym": "(sym)"} {
		if b, err := fs.ReadFile(fsys, name); err != nil || string(b) != want {
			t.Errorf("reading %s = %q, %v; want %q", name, b, err, want)
		}
	}
	if b, err := fs.ReadFile(fsys, "libs/out"); err == nil {
		t.Errorf("a link out of the mount read %q, want it refused", b)
	}
	if _, err := fs.ReadFile(mountfs.Root(table.Served()), "Elsewhere/x"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a read in an unknown mount = %v, want not found", err)
	}
}

func TestServedKeepsAMountsFileSystemAcrossReads(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), "a")
	table := mountset.NewTable(mountset.Folder("m", root))
	if served(t, table, "m") != served(t, table, "m") {
		t.Errorf("a second Served made the mount a new file system, so an archive it opened is opened again")
	}
}
