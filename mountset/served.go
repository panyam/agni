package mountset

import (
	"context"
	"fmt"
	"io/fs"
	"os"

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
// it is read, so the folder is found on each read rather than when the mount is listed.
//
// Each read opens the root and closes it once the read has its answer. A file it opens stays open
// after the root closes. Windows refuses to remove or rename a folder while a handle is open on it,
// so a root kept open for the server's life locked every mounted folder.
type rootFS struct {
	t *Table
	m mounts.Mount
}

// with opens the mount's folder as an os.Root, runs fn over it, and closes it.
func (f *rootFS) with(op, name string, fn func(fs.FS) error) error {
	dir := f.t.Root(f.m)
	if dir == "" {
		return &fs.PathError{Op: op, Path: name, Err: fmt.Errorf("%w: the mount %q has no files here", service.ErrNotFound, f.m.Name)}
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return &fs.PathError{Op: op, Path: name, Err: err}
	}
	defer r.Close()
	return fn(r.FS())
}

func (f *rootFS) Open(name string) (file fs.File, err error) {
	err = f.with("open", name, func(d fs.FS) error {
		file, err = d.Open(name)
		return err
	})
	return file, err
}

func (f *rootFS) Stat(name string) (info fs.FileInfo, err error) {
	err = f.with("stat", name, func(d fs.FS) error {
		info, err = fs.Stat(d, name)
		return err
	})
	return info, err
}

func (f *rootFS) ReadDir(name string) (entries []fs.DirEntry, err error) {
	err = f.with("readdir", name, func(d fs.FS) error {
		entries, err = fs.ReadDir(d, name)
		return err
	})
	return entries, err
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
