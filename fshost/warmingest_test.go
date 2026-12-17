package fshost

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"

	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// statCountingFS counts the stats made of each name through it.
type statCountingFS struct {
	fs.FS
	mu    sync.Mutex
	stats map[string]int
}

func (c *statCountingFS) Stat(name string) (fs.FileInfo, error) {
	c.mu.Lock()
	c.stats[name]++
	c.mu.Unlock()
	return fs.Stat(c.FS, name)
}

func (c *statCountingFS) reset() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := c.stats
	c.stats = map[string]int{}
	return out
}

// A warm Ingest checks every kept part of the design, and the parts read the same files. The checks
// stamp each file once per Ingest, however many parts read it (agni issue 2724). Through a served mount a
// stamp walks into the file's archive and opens the mount's folder, so on Jetson's packed ODB++
// board the repeated stamps took about 20 ms of each warm Ingest.
func TestAWarmIngestChecksEachFileOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "examples", "cross-probe-project", "boards", "jetson-cut"))); err != nil {
		t.Fatal(err)
	}
	// The copy stands alone, without the project its descriptor extends.
	if err := os.Remove(filepath.Join(dir, "design.yaml")); err != nil {
		t.Fatal(err)
	}
	fsys := &statCountingFS{FS: os.DirFS(dir), stats: map[string]int{}}
	ms := []Mount{{Name: "m", FS: fsys}}
	res := &service.ProjectResolver{Store: projects.NewFSStore(projects.Tree{Mount: "m", FS: fsys}), Config: &ConfigResolver{Mounts: ms}}
	loader := service.NewCachingLoader(New(ms...), service.NewDesignCache(64))
	view := service.NewDesignViewService(loader, nil, render.DefaultStyle, res).ServeFromParts(true)
	snaps := view.Snapshots().PreparesWith(view.PrepareSnapshot)
	def := &webapi.Snapshot{Uri: "mount://m/jetson-cut.kicad_sch", BoardUri: "mount://m/jetson-cut.kicad_pcb"}

	ingestWith(t, snaps, def)
	cold := fsys.reset()
	ingestWith(t, snaps, def)
	warm := fsys.reset()

	if len(cold) == 0 || len(warm) == 0 {
		t.Fatalf("the cold ingest stamped %d names and the warm one %d; a count of nothing proves nothing", len(cold), len(warm))
	}
	// The design's identity stats each file in its folder once. The kept reads' checks stat each file
	// they read once more. The entry is left out, since resolving the tiers stats it as well.
	var over []string
	for name, n := range warm {
		if name != "jetson-cut.kicad_sch" && n > 2 {
			over = append(over, fmt.Sprintf("%s %d times", name, n))
		}
	}
	sort.Strings(over)
	if len(over) > 0 {
		t.Errorf("a warm ingest stamped these files more than once past the design's identity: %v", over)
	}
	if warm["jetson-cut.kicad_pcb"] == 0 {
		t.Error("the warm ingest never stamped the board, so its parts were not checked")
	}
}
