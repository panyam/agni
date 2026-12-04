package service_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// countingFiles reads the tutorial project and counts each file's reads.
type countingFiles struct {
	inner service.FileReader
	mu    sync.Mutex
	reads map[string]int
}

func (c *countingFiles) ReadFile(ctx context.Context, uri mounts.URI) ([]byte, error) {
	c.mu.Lock()
	c.reads[uri.Path]++
	c.mu.Unlock()
	return c.inner.ReadFile(ctx, uri)
}

func (c *countingFiles) count(path string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reads[path]
}

// stampedFiles is countingFiles that can also stamp a file, with each file's real size and a
// modification time the test moves.
type stampedFiles struct {
	*countingFiles
	root  string
	moved map[string]time.Time
}

func (s *stampedFiles) Stamp(_ context.Context, uri mounts.URI) (int64, time.Time, bool) {
	fi, err := os.Stat(filepath.Join(s.root, filepath.FromSlash(uri.Path)))
	if err != nil || !fi.Mode().IsRegular() {
		return 0, time.Time{}, false
	}
	return fi.Size(), s.moved[uri.Path], true
}

// tutorialFiles serves the tutorial project as mount "tut" over files.
func tutorialFiles(t *testing.T, wrap func(root string, inner service.FileReader) service.FileReader) *service.WorkspaceService {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	m := fshost.Mount{Name: "tut", FS: os.DirFS(root)}
	host := fshost.New(m)
	resolver := &service.ProjectResolver{
		Store:  projects.NewFSStore(projects.Tree{Mount: m.Name, FS: m.FS}),
		Config: &fshost.ConfigResolver{Mounts: []fshost.Mount{m}},
	}
	return service.NewWorkspaceService(host.Workspace()).WithDesignFiles(resolver, wrap(root, host.Workspace()))
}

const gatewayBoard = "boards/gateway/gateway.kicad_pcb"

// A host that can stamp its files reads each one once across listings, and again only when its stamp
// moves (agni issues 2091, 2122). Before, every listing read and hashed every file whole, which on
// Jetson is 92 MB per request that names the design.
func TestListDesignFilesReadsAnUnchangedFileOnce(t *testing.T) {
	var files *stampedFiles
	svc := tutorialFiles(t, func(root string, inner service.FileReader) service.FileReader {
		files = &stampedFiles{countingFiles: &countingFiles{inner: inner, reads: map[string]int{}}, root: root, moved: map[string]time.Time{}}
		return files
	})
	first := listDesignFiles(t, svc, "mount://tut/boards/gateway")
	second := listDesignFiles(t, svc, "mount://tut/boards/gateway")
	paths := filePaths(first)
	if len(paths) < 5 || !slices.Contains(paths, gatewayBoard) {
		t.Fatalf("listed %v, want the gateway's files and its board", paths)
	}
	if !sameListing(first, second) {
		t.Errorf("the second listing differs from the first:\n%v\n%v", first.GetFiles(), second.GetFiles())
	}
	for _, p := range paths {
		if n := files.count(p); n != 1 {
			t.Errorf("%s read %d times over two listings, want once", p, n)
		}
	}

	files.moved[gatewayBoard] = time.Unix(1, 0)
	listDesignFiles(t, svc, "mount://tut/boards/gateway")
	for _, p := range paths {
		want := 1
		if p == gatewayBoard {
			want = 2
		}
		if n := files.count(p); n != want {
			t.Errorf("after the board's stamp moved, %s read %d times, want %d", p, n, want)
		}
	}
}

// The control for the test above. A host that cannot stamp reads every file on every listing, so a
// count of one there comes from the kept hashes and not from the listing reading less.
func TestListDesignFilesReadsEveryFileWithNoStamp(t *testing.T) {
	var files *countingFiles
	svc := tutorialFiles(t, func(_ string, inner service.FileReader) service.FileReader {
		files = &countingFiles{inner: inner, reads: map[string]int{}}
		return files
	})
	listDesignFiles(t, svc, "mount://tut/boards/gateway")
	paths := filePaths(listDesignFiles(t, svc, "mount://tut/boards/gateway"))
	if len(paths) < 5 {
		t.Fatalf("listed %v, want the gateway's files", paths)
	}
	for _, p := range paths {
		if n := files.count(p); n != 2 {
			t.Errorf("%s read %d times over two listings, want twice", p, n)
		}
	}
}

func sameListing(a, b *webapi.ListDesignFilesResponse) bool {
	if len(a.GetFiles()) != len(b.GetFiles()) || a.GetTotalSize() != b.GetTotalSize() {
		return false
	}
	for i, f := range a.GetFiles() {
		g := b.GetFiles()[i]
		if f.GetPath() != g.GetPath() || f.GetSize() != g.GetSize() || f.GetSha256() != g.GetSha256() || f.GetBoard() != g.GetBoard() {
			return false
		}
	}
	return true
}
