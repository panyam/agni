package main

import (
	"io/fs"
	"os"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
)

// servedHost is the loader agni serve reads designs through: fshost.Host over the mount table, as
// the table stands at each read, with the host's symbol and model folders beside the mounts (agni
// issue 864). The browser engine reads through the same Host over the files it was sent, so the two
// read one tree the same way. guard refuses a read the caller may not make, and nil reads everything.
func servedHost(table *mountset.Table, guard *service.AccessGuard) *fshost.Host {
	vars, _ := resolveModelVars(os.Getenv)
	varFS := make(map[string]fs.FS, len(vars))
	for v, dir := range vars {
		varFS[v] = os.DirFS(dir)
	}
	return fshost.NewFrom(servedMounts{table}).
		WithHostFolders(dirFSes(resolveSymbolPaths(os.Getenv)), dirFSes(resolveModelPaths(os.Getenv)), varFS).
		WithGuard(guard)
}

// servedMounts is the mount table as an fshost.Source.
type servedMounts struct{ t *mountset.Table }

func (s servedMounts) Mounts() []fshost.Mount { return s.t.Served() }

func dirFSes(dirs []string) []fs.FS {
	out := make([]fs.FS, 0, len(dirs))
	for _, d := range dirs {
		out = append(out, os.DirFS(d))
	}
	return out
}
