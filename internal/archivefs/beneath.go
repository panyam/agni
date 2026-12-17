package archivefs

import (
	"io/fs"
	"strings"

	"github.com/panyam/goutils/mountfs"
)

// Beneath returns the file system beneath fsys's Expand layer, and name's path in it, so an archive
// reads as the file it is rather than as the folder Expand presents. It sees through Expand itself,
// through a mountfs table of mounts, and through any fsys with a Beneath method of the same
// signature. ok is false for any other fsys.
//
// A name that runs into an archive has no path beneath, and the caller's Stat or Open of it fails.
func Beneath(fsys fs.FS, name string) (base fs.FS, inner string, ok bool) {
	switch f := fsys.(type) {
	case interface {
		Beneath(name string) (fs.FS, string, bool)
	}:
		return f.Beneath(name)
	case interface{ Mounts() []mountfs.Mount }:
		mount, rest, _ := strings.Cut(name, "/")
		if rest == "" {
			return nil, "", false
		}
		for _, m := range f.Mounts() {
			if m.Name == mount {
				return Beneath(m.FS, rest)
			}
		}
	}
	return nil, "", false
}

// Beneath is the file system Expand was given, where name is name.
func (e *expanded) Beneath(name string) (fs.FS, string, bool) { return e.base, name, true }

// StatFile stats name beneath fsys's Expand layer (see Beneath). ok is false when fsys has no Expand
// layer Beneath sees through, or the stat fails.
func StatFile(fsys fs.FS, name string) (fs.FileInfo, bool) {
	base, inner, ok := Beneath(fsys, name)
	if !ok {
		return nil, false
	}
	fi, err := fs.Stat(base, inner)
	return fi, err == nil
}

// ContainerIn returns the archive a name in fsys runs through, as a path in fsys, when an Expand layer
// in fsys presents it. It is Container for a file system rather than the host's. A record of what a
// read touched stamps the archive file, since a member has no stamp of its own (agni issues 1591,
// 2724). It answers false for a name that runs through no archive, and for an fsys Beneath can't see
// through.
func ContainerIn(fsys fs.FS, name string) (string, bool) {
	if !fs.ValidPath(name) || name == "." {
		return "", false
	}
	els := strings.Split(name, "/")
	for i := 0; i < len(els)-1; i++ {
		if !Candidate(els[i]) {
			continue
		}
		prefix := strings.Join(els[:i+1], "/")
		if fi, ok := StatFile(fsys, prefix); ok && fi.Mode().IsRegular() {
			return prefix, true
		}
	}
	return "", false
}
