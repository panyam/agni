package formats

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/fstest"
)

// countingFS counts the stats a freshness check makes through it.
type countingFS struct {
	fs.FS
	stats atomic.Int32
}

func (c *countingFS) Stat(name string) (fs.FileInfo, error) {
	c.stats.Add(1)
	return fs.Stat(c.FS, name)
}

func readAll(t *testing.T, fsys fs.FS, names ...string) *Touched {
	t.Helper()
	rec := NewTouched()
	l := &Loader{FS: fsys, Touched: rec}
	for _, n := range names {
		if _, err := l.ReadFile(n); err != nil {
			t.Fatal(err)
		}
	}
	return rec
}

// One Ingest checks every kept part of a design, and the parts read the same files (agni issue
// 2724). Under one memo each file is stamped once, however many recorders name it.
func TestOneMemoStampsEachFileOnceAcrossRecorders(t *testing.T) {
	dir := t.TempDir()
	names := []string{"a.txt", "b.txt", "c.txt"}
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fsys := &countingFS{FS: os.DirFS(dir)}
	recs := []*Touched{readAll(t, fsys, names...), readAll(t, fsys, names...), readAll(t, fsys, names...)}

	fsys.stats.Store(0)
	ctx := WithStampMemo(context.Background())
	for i, rec := range recs {
		if !rec.UnchangedIn(ctx) {
			t.Fatalf("recorder %d: nothing changed and it says something did", i)
		}
	}
	if got, want := fsys.stats.Load(), int32(len(names)); got != want {
		t.Fatalf("three recorders of %d files made %d stats under one memo, want %d", len(names), got, want)
	}

	// Without a memo each recorder stamps its own files, as Unchanged always has.
	fsys.stats.Store(0)
	for _, rec := range recs {
		rec.UnchangedIn(context.Background())
	}
	if got, want := fsys.stats.Load(), int32(len(names)*len(recs)); got != want {
		t.Fatalf("with no memo the checks made %d stats, want %d", got, want)
	}
}

// A file edited before the memo's request sees it reads as changed. The memo holds what it stamped,
// so an edit during the request shows on the next one.
func TestAMemoStillSeesAnEditMadeBeforeItsRequest(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	fsys := &countingFS{FS: os.DirFS(dir)}
	rec := readAll(t, fsys, "a.txt")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("ab"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rec.UnchangedIn(WithStampMemo(context.Background())) {
		t.Fatal("an edited file reads as unchanged under a memo")
	}
}

// A name read in a file system that can't be a map key, such as an fstest.MapFS, is stamped without
// the memo rather than panicking.
func TestAMemoPassesOverAnUncomparableFS(t *testing.T) {
	fsys := fstest.MapFS{"a.txt": {Data: []byte("a")}}
	rec := readAll(t, fsys, "a.txt")
	if !rec.UnchangedIn(WithStampMemo(context.Background())) {
		t.Fatal("nothing changed and the recorder says something did")
	}
}

// wrapFS is a comparable type holding a file system that is not, as a value type wrapping an
// fstest.MapFS would be.
type wrapFS struct{ fs.FS }

func TestAMemoPassesOverAComparableTypeHoldingAnUncomparableFS(t *testing.T) {
	fsys := wrapFS{fstest.MapFS{"a.txt": {Data: []byte("a")}}}
	rec := readAll(t, fsys, "a.txt")
	if !rec.UnchangedIn(WithStampMemo(context.Background())) {
		t.Fatal("nothing changed and the recorder says something did")
	}
}
