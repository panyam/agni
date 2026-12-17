package formats

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// hostRead reads a.txt off the host filesystem by its absolute path, as agni serve reads, and looks
// for missing.txt beside it.
func hostRead(t *testing.T) (string, *Touched) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := NewTouched()
	l := &Loader{Touched: rec}
	if _, err := l.ReadFile(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReadFile(filepath.Join(dir, "missing.txt")); err == nil {
		t.Fatal("missing.txt read")
	}
	if rec.Len() != 2 {
		t.Fatalf("the host read recorded %d names, want 2", rec.Len())
	}
	return dir, rec
}

func under(dir, prefix string) func(string) (string, bool) {
	return func(host string) (string, bool) {
		rel, err := filepath.Rel(dir, host)
		if err != nil || strings.HasPrefix(rel, "..") {
			return "", false
		}
		return prefix + filepath.ToSlash(rel), true
	}
}

// A read off the host, rebased onto a mount that holds the same files, is checked by that mount's
// stamps: unchanged as it is, and changed when the mount's copy changes (agni issue 2129).
func TestARebasedReadIsCheckedInItsNewNameSpace(t *testing.T) {
	dir, rec := hostRead(t)
	mount := fstest.MapFS{"m/a.txt": {Data: []byte("a")}}
	got, ok := rec.Rebase(mount, under(dir, "m/"))
	if !ok {
		t.Fatal("a read of files the mount holds too did not rebase")
	}
	if got.Len() != 2 || !got.Unchanged() {
		t.Fatalf("rebased %d names, unchanged %v; want 2 and true", got.Len(), got.Unchanged())
	}
	if _, ok := got.Fingerprint(); !ok {
		t.Error("the rebased read has no fingerprint, so a cache could not store it")
	}
	mount["m/a.txt"] = &fstest.MapFile{Data: []byte("ab")}
	if got.Unchanged() {
		t.Error("the mount's copy changed and the rebased read still checks unchanged")
	}
}

func TestAReadRebasesOnlyOntoTheSameFiles(t *testing.T) {
	dir, rec := hostRead(t)
	// The edit goes last, since it changes the folder the other cases read.
	cases := []struct {
		name  string
		mount fstest.MapFS
		map_  func(string) (string, bool)
		edit  bool
	}{
		{name: "a file the mount lacks", mount: fstest.MapFS{"m/b.txt": {Data: []byte("b")}}, map_: under(dir, "m/")},
		{name: "a missing file the mount has", mount: fstest.MapFS{"m/a.txt": {Data: []byte("a")}, "m/missing.txt": {Data: []byte("x")}}, map_: under(dir, "m/")},
		{name: "a name that does not map", mount: fstest.MapFS{"m/a.txt": {Data: []byte("a")}}, map_: func(string) (string, bool) { return "", false }},
		{name: "a file edited since the read", mount: fstest.MapFS{"m/a.txt": {Data: []byte("a")}}, map_: under(dir, "m/"), edit: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.edit {
				if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("edited"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if _, ok := rec.Rebase(c.mount, c.map_); ok {
				t.Error("rebased onto files other than those the read saw")
			}
		})
	}
	if len(cases) != 4 {
		t.Fatalf("%d cases, want 4", len(cases))
	}
}

// A server and a browser engine name a file by its mount and its path in it, so a read through a
// Loader's FS rebases under its own name onto a tree holding the same files (agni issue 864).
func TestAReadThroughAnFSRebasesUnderItsOwnName(t *testing.T) {
	dir, l, rec := touchedOver(t)
	if _, err := l.ReadFile("a.txt"); err != nil {
		t.Fatal(err)
	}
	engine := fstest.MapFS{"a.txt": {Data: []byte("a")}}
	got, ok := rec.Rebase(engine, func(string) (string, bool) { return "", false })
	if !ok || got.Len() != 1 || !got.Unchanged() {
		t.Fatalf("the read rebased %v with %d names; want it rebased with 1, unchanged", ok, got.Len())
	}
	engine["a.txt"] = &fstest.MapFile{Data: []byte("ab")}
	if got.Unchanged() {
		t.Error("the engine's copy changed and the rebased read still checks unchanged")
	}

	if _, ok := rec.Rebase(fstest.MapFS{"b.txt": {Data: []byte("b")}}, func(n string) (string, bool) { return n, true }); ok {
		t.Error("the read rebased onto a tree that lacks its file")
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := rec.Rebase(fstest.MapFS{"a.txt": {Data: []byte("edited")}}, func(n string) (string, bool) { return n, true }); ok {
		t.Error("the read rebased after its file changed since the read")
	}
}
