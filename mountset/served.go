package mountset

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"sync"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goutils/mountfs"

	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/agni/service"
)

// Served lists every mount as an fs.FS, for a host that reads through one, such as fshost.Host (agni
// issue 864). Each reads as Resolve does:
//
//   - A path may run into an archive, which reads as a folder of its members.
//   - Opening a file in a lazy mount fetches the folder holding it first, since a reader opens files
//     beside the one it was given, as a KiCad schematic opens its sheets.
//   - A mount this server hides as private is still listed, and every read of it is refused as
//     Resolve refuses it, rather than reading as a mount that doesn't exist.
//
// A mount keeps one fs.FS for as long as it holds the same version, so an archive opened once stays
// open across reads.
func (t *Table) Served() []mountfs.Mount {
	all, err := t.reg.List(context.Background())
	if err != nil {
		return nil
	}
	t.servedMu.Lock()
	defer t.servedMu.Unlock()
	if t.served == nil {
		t.served = map[string]servedFS{}
	}
	out := make([]mountfs.Mount, 0, len(all))
	live := make(map[string]bool, len(all))
	for _, m := range all {
		live[m.Name] = true
		s, ok := t.served[m.Name]
		if !ok || s.version != m.Version || s.kind != m.Kind {
			s = servedFS{version: m.Version, kind: m.Kind, fsys: t.serve(m)}
			t.served[m.Name] = s
		}
		out = append(out, mountfs.Mount{Name: m.Name, FS: s.fsys})
	}
	for name := range t.served {
		if !live[name] {
			delete(t.served, name)
		}
	}
	return out
}

// servedFS is the fs.FS Served keeps for one mount at one version.
type servedFS struct {
	version string
	kind    mounts.Kind
	fsys    fs.FS
}

func (t *Table) serve(m mounts.Mount) fs.FS {
	if t.hidePrivate && t.privateMount(m.Name) {
		return refusedFS{fmt.Errorf("%w: the mount %q reads a private repo, which this server can't check your access to", service.ErrPermissionDenied, m.Name)}
	}
	var fsys fs.FS = &rootFS{t: t, m: m}
	if Lazy(m) {
		fsys = neighboursFS{t: t, m: m}
	}
	return archivefs.Expand(fsys)
}

// rootFS is a mount's host folder, opened as an os.Root, so a link inside the folder reads and one
// that leaves it is refused, as Resolve refuses it. A GitHub snapshot builds its view the first time
// it is read, so the folder is opened on the first read rather than when the mount is listed.
type rootFS struct {
	t    *Table
	m    mounts.Mount
	mu   sync.Mutex
	root *os.Root
}

func (f *rootFS) dir() (fs.FS, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.root == nil {
		dir := f.t.Root(f.m)
		if dir == "" {
			return nil, fmt.Errorf("%w: the mount %q has no files here", service.ErrNotFound, f.m.Name)
		}
		r, err := os.OpenRoot(dir)
		if err != nil {
			return nil, err
		}
		f.root = r
	}
	return f.root.FS(), nil
}

func (f *rootFS) Open(name string) (fs.File, error) {
	d, err := f.dir()
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	return d.Open(name)
}

func (f *rootFS) Stat(name string) (fs.FileInfo, error) {
	d, err := f.dir()
	if err != nil {
		return nil, &fs.PathError{Op: "stat", Path: name, Err: err}
	}
	return fs.Stat(d, name)
}

func (f *rootFS) ReadDir(name string) ([]fs.DirEntry, error) {
	d, err := f.dir()
	if err != nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: err}
	}
	return fs.ReadDir(d, name)
}

// neighboursFS is a lazy mount's files. Opening a file fetches the folder holding it first.
type neighboursFS struct {
	t *Table
	m mounts.Mount
}

func (f neighboursFS) Open(name string) (fs.File, error) {
	if fs.ValidPath(name) && name != "." {
		_ = f.t.fetchNeighbours(context.Background(), f.m, mounts.URI{Mount: f.m.Name, Path: name})
	}
	return f.t.FS(f.m).Open(name)
}

func (f neighboursFS) Stat(name string) (fs.FileInfo, error) { return fs.Stat(f.t.FS(f.m), name) }

func (f neighboursFS) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(f.t.FS(f.m), name)
}

// refusedFS refuses every read with err.
type refusedFS struct{ err error }

func (f refusedFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: f.err}
}
