package formats

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/goutils/mountfs"
)

// writeTgz writes a gzipped tar holding files to path.
func writeTgz(t *testing.T, path string, files map[string]string) {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		body := files[n]
		if err := tw.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: int64(len(body)), ModTime: time.Unix(1, 0)}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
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

// A read of an archive's members through a served mount records the archive file, and a check stamps
// that file once (agni issue 2724). A served mount is a mountfs table over archivefs.Expand, and a
// member's own stat there walks into the archive and opens the mount's folder.
func TestAMemberReadThroughAMountIsStampedByItsArchive(t *testing.T) {
	dir := t.TempDir()
	job := map[string]string{"job/matrix/matrix": "m", "job/steps/pcb/eda/data": "d", "job/misc/info": "i"}
	writeTgz(t, filepath.Join(dir, "odb.tgz"), job)
	base := &countingFS{FS: os.DirFS(dir)}
	root := mountfs.Root([]mountfs.Mount{{Name: "m", FS: archivefs.Expand(base)}})
	rec := readAll(t, root, "m/odb.tgz/job/matrix/matrix", "m/odb.tgz/job/steps/pcb/eda/data", "m/odb.tgz/job/misc/info")

	base.stats.Store(0)
	if !rec.Unchanged() {
		t.Fatal("nothing changed and the recorder says something did")
	}
	if got := base.stats.Load(); got != 1 {
		t.Errorf("checking three members made %d stats of the mount's files, want 1 of the archive", got)
	}

	// A member edited in place keeps its name and size. The archive file is written again.
	job["job/steps/pcb/eda/data"] = "D"
	writeTgz(t, filepath.Join(dir, "odb.tgz"), job)
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "odb.tgz"), later, later); err != nil {
		t.Fatal(err)
	}
	if rec.Unchanged() {
		t.Fatal("an archive written again reads as unchanged")
	}
	if got := rec.Changed(); !slices.Equal(got, []string{"m/odb.tgz"}) {
		t.Errorf("Changed() = %v, want the archive", got)
	}
}
