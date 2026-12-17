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

// A served folder holds no handle between reads, since Windows will not remove or rename a folder
// while one is open. The test counts this process's open descriptors, which Windows has no
// /dev/fd for. The Windows job's own TempDir cleanup checks it there.
func TestServedHoldsNoHandleOnAFolderBetweenReads(t *testing.T) {
	if _, err := os.ReadDir("/dev/fd"); err != nil {
		t.Skip("no /dev/fd to count open descriptors:", err)
	}
	open := func() int {
		fds, err := os.ReadDir("/dev/fd")
		if err != nil {
			t.Fatal(err)
		}
		return len(fds)
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "designs", "top.kicad_sch"), "(kicad_sch)")
	table := mountset.NewTable(mountset.Folder("lab", root))
	fsys := served(t, table, "lab")
	before := open()
	if _, err := fs.ReadFile(fsys, "designs/top.kicad_sch"); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadDir(fsys, "designs"); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(fsys, "designs/top.kicad_sch"); err != nil {
		t.Fatal(err)
	}
	if after := open(); after != before {
		t.Errorf("%d descriptors open after three reads, %d before; a read kept one", after, before)
	}
}
