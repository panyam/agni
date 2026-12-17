package mountset_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/mountset"
)

func writeTgz(t *testing.T, path, member, body string) {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	if err := tw.WriteHeader(&tar.Header{Name: member, Mode: 0o644, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatal(err)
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

// A member of an archive stamps with its own size and its archive file's modification time, so
// ListDesignFiles keeps its hash between listings (agni issue 2724). Before, every listing read and
// hashed each member of a packed ODB++ board, 82 MB unpacked for Jetson's.
func TestAnArchiveMemberStampsByItsArchivesTime(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "board", "odb.tgz")
	if err := os.MkdirAll(filepath.Dir(archive), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTgz(t, archive, "job/steps/pcb/eda/data", "data")
	ws := mountset.NewWorkspace(mountset.NewTable(mountset.Folder("m", root)))
	member := mounts.URI{Mount: "m", Path: "board/odb.tgz/job/steps/pcb/eda/data"}

	size, mod, ok := ws.Stamp(context.Background(), member)
	if !ok {
		t.Fatal("an archive member has no stamp, so every listing reads it again")
	}
	st, err := os.Stat(archive)
	if err != nil {
		t.Fatal(err)
	}
	if size != int64(len("data")) || !mod.Equal(st.ModTime()) {
		t.Errorf("the member stamps as %d bytes at %v, want %d bytes at the archive's %v", size, mod, len("data"), st.ModTime())
	}

	// The member edited in place keeps its size. Its archive's time moves, and so does its stamp.
	writeTgz(t, archive, "job/steps/pcb/eda/data", "DATA")
	later := st.ModTime().Add(time.Hour)
	if err := os.Chtimes(archive, later, later); err != nil {
		t.Fatal(err)
	}
	if _, mod2, ok := ws.Stamp(context.Background(), member); !ok || !mod2.Equal(later) {
		t.Errorf("after the archive was written again the member stamps at %v (ok %v), want %v", mod2, ok, later)
	}

	if _, _, ok := ws.Stamp(context.Background(), mounts.URI{Mount: "m", Path: "board/odb.tgz/job/missing"}); ok {
		t.Error("a member the archive doesn't hold has a stamp")
	}
}
