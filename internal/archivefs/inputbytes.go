package archivefs

import (
	"io/fs"
	"path"
	"path/filepath"
)

// inputBytesMaxEntries bounds the walk InputBytes makes of a folder, so a mount root named as a design
// costs a bounded walk.
const inputBytesMaxEntries = 5000

// namespace is the file operations InputBytes needs, over the host or over an fs.FS.
type namespace struct {
	stat    func(string) (fs.FileInfo, error)
	readDir func(string) ([]fs.DirEntry, error)
	join    func(...string) string
	dir     func(string) string
	ext     func(string) string
}

// OSInputBytes is InputBytes over a host path, through any archive the path runs into.
func OSInputBytes(name string) (int64, error) {
	return namespace{OSStat, OSReadDir, filepath.Join, filepath.Dir, filepath.Ext}.inputBytes(name)
}

// FSInputBytes is InputBytes over a name in fsys. Archives in fsys count as folders when fsys is an
// Expand.
func FSInputBytes(fsys fs.FS, name string) (int64, error) {
	return namespace{
		func(n string) (fs.FileInfo, error) { return fs.Stat(fsys, n) },
		func(n string) ([]fs.DirEntry, error) { return fs.ReadDir(fsys, n) },
		path.Join, path.Dir, path.Ext,
	}.inputBytes(name)
}

// inputBytes is the size of the files a read of a design at name takes in (agni issue 1972). A file
// counts with its siblings of the same extension, since a hierarchical design's sheets sit beside its
// root. A folder, or an archive, counts every file under it, and an archive's members count at their
// expanded size. It overcounts a folder holding several designs, so a budget it feeds refuses early
// and never late.
func (ns namespace) inputBytes(name string) (int64, error) {
	st, err := ns.stat(name)
	if err != nil {
		return 0, err
	}
	if !st.IsDir() {
		ext := ns.ext(name)
		if ext == "" {
			return st.Size(), nil
		}
		des, err := ns.readDir(ns.dir(name))
		if err != nil {
			// The file alone is the estimate when its folder does not list.
			return st.Size(), nil
		}
		var n int64
		for _, de := range des {
			if de.IsDir() || ns.ext(de.Name()) != ext {
				continue
			}
			if fi, err := de.Info(); err == nil {
				n += fi.Size()
			}
		}
		return max(n, st.Size()), nil
	}
	var n int64
	seen := 0
	var walk func(dir string) error
	walk = func(dir string) error {
		des, err := ns.readDir(dir)
		if err != nil {
			return err
		}
		for _, de := range des {
			if seen++; seen > inputBytesMaxEntries {
				return nil
			}
			p := ns.join(dir, de.Name())
			if de.IsDir() {
				if err := walk(p); err != nil {
					return err
				}
				continue
			}
			if fi, err := de.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	}
	if err := walk(name); err != nil {
		return 0, err
	}
	return n, nil
}
