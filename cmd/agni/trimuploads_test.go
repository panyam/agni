package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// trimUploads keeps a bucket --uploads' local copies under their bound (agni issue 2305). It drops the
// copies nothing links first. A view read in the last hour keeps the copies it links, and the sweep
// says so. Once the view goes unread for an hour it is dropped with its copies, and reading the
// design brings both back from the bucket.
func TestTrimUploadsKeepsTheCacheUnderItsBound(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	uploads := filepath.Join(root, "uploads")
	local, err := blobs.NewDir(filepath.Join(uploads, "blobs"))
	if err != nil {
		t.Fatal(err)
	}
	cached := blobs.NewCached(blobs.NewMemory(), local)
	recs, err := records.NewDir(filepath.Join(root, "store"))
	if err != nil {
		t.Fatal(err)
	}
	ds, err := projects.NewStoreOver(recs, uploads, uploadsMount, projects.NewBlobDirOver(cached))
	if err != nil {
		t.Fatal(err)
	}
	netlist := bytes.Repeat([]byte("n"), 4000)
	sum := sha256.Sum256(netlist)
	h := "sha256:" + hex.EncodeToString(sum[:])
	if _, err := ds.CreateDesign(ctx, "gw", service.DesignRecord{}); err != nil {
		t.Fatal(err)
	}
	if _, err := ds.WriteArtifacts(ctx, "gw", []service.ArtifactWrite{{ID: "netlist", AllowMissing: true,
		Files: []*webapi.SnapshotFile{{Path: "gw.edn", Sha256: h, Size: int64(len(netlist))}}}},
		func(context.Context, string) ([]byte, bool) { return netlist, true }); err != nil {
		t.Fatal(err)
	}
	if _, err := ds.Design(ctx, "gw"); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		if _, err := cached.Put(ctx, bytes.NewReader(bytes.Repeat([]byte{byte('a' + i)}, 4000))); err != nil {
			t.Fatal(err)
		}
	}
	held := func() int64 { return bytesOfDir(t, filepath.Join(uploads, "blobs")) }
	view := func() string {
		t.Helper()
		m, _ := filepath.Glob(filepath.Join(uploads, "designs", "gw", "*", "netlist", "gw.edn"))
		if len(m) != 1 {
			return ""
		}
		return m[0]
	}
	if got := held(); got < 16000 {
		t.Fatalf("the cache holds %d bytes before the trim; want the design's copy and three loose ones", got)
	}

	var log bytes.Buffer
	if err := trimUploads(ctx, ds, 6000, newServeLog(&log)); err != nil {
		t.Fatal(err)
	}
	if got := held(); got > 6000 || view() == "" {
		t.Errorf("after trimming to 6000 bytes the cache holds %d and the view is at %q; want the loose copies gone and the view kept", got, view())
	}

	log.Reset()
	if err := trimUploads(ctx, ds, 1000, newServeLog(&log)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "views read within") || view() == "" {
		t.Errorf("trimming past a view read just now logged %q and left the view at %q; want the view kept and a warning", log.String(), view())
	}

	long := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(filepath.Dir(filepath.Dir(view())), long, long); err != nil {
		t.Fatal(err)
	}
	log.Reset()
	if err := trimUploads(ctx, ds, 1000, newServeLog(&log)); err != nil {
		t.Fatal(err)
	}
	if got := held(); got > 1000 || view() != "" || !strings.Contains(log.String(), "1 unread design views") {
		t.Errorf("trimming past a view unread for two hours: %d bytes held, view at %q, log %q; want the view and its copy gone", got, view(), log.String())
	}
	if _, err := ds.Design(ctx, "gw"); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(view()); err != nil || !bytes.Equal(b, netlist) {
		t.Errorf("reading the design again gives a view of %d bytes, %v; want its netlist back from the bucket", len(b), err)
	}
}

func bytesOfDir(t *testing.T, dir string) int64 {
	t.Helper()
	var n int64
	_ = filepath.Walk(dir, func(_ string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			n += fi.Size()
		}
		return nil
	})
	return n
}

// A design's view hard-links the cache's copies, and a snapshot stamps each file it read by its size
// and mtime. Writing a second design with the same bytes puts and links the same copy. The first
// design's view file must keep its mtime, or its snapshot reads as stale with nobody having edited it
// (agni issue 2327).
func TestAnotherDesignOfTheSameBytesKeepsAViewsMtime(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	uploads := filepath.Join(root, "uploads")
	local, err := blobs.NewDir(filepath.Join(uploads, "blobs"))
	if err != nil {
		t.Fatal(err)
	}
	recs, err := records.NewDir(filepath.Join(root, "store"))
	if err != nil {
		t.Fatal(err)
	}
	ds, err := projects.NewStoreOver(recs, uploads, uploadsMount, projects.NewBlobDirOver(blobs.NewCached(blobs.NewMemory(), local)))
	if err != nil {
		t.Fatal(err)
	}
	netlist := []byte("(edif gw)")
	sum := sha256.Sum256(netlist)
	h := "sha256:" + hex.EncodeToString(sum[:])
	write := func(id string) {
		t.Helper()
		if _, err := ds.CreateDesign(ctx, id, service.DesignRecord{}); err != nil {
			t.Fatal(err)
		}
		if _, err := ds.WriteArtifacts(ctx, id, []service.ArtifactWrite{{ID: "netlist", AllowMissing: true,
			Files: []*webapi.SnapshotFile{{Path: "gw.edn", Sha256: h, Size: int64(len(netlist))}}}},
			func(context.Context, string) ([]byte, bool) { return netlist, true }); err != nil {
			t.Fatal(err)
		}
		if _, err := ds.Design(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	write("gw")
	m, _ := filepath.Glob(filepath.Join(uploads, "designs", "gw", "*", "netlist", "gw.edn"))
	if len(m) != 1 {
		t.Fatalf("found %d view files for gw, want 1", len(m))
	}
	read := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(m[0], read, read); err != nil {
		t.Fatal(err)
	}
	write("gw-copy")
	fi, err := os.Stat(m[0])
	if err != nil {
		t.Fatal(err)
	}
	if !fi.ModTime().Equal(read) {
		t.Errorf("writing a second design of the same bytes moved gw's view file mtime from %v to %v", read, fi.ModTime())
	}
}
