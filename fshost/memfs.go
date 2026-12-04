package fshost

import (
	"bytes"
	"io/fs"
	"testing/fstest"
)

// MemFS is an in-memory tree of the given files, keyed by slash-separated path. A seed build holds a
// design's files in one. Directories are implied by the paths. It takes ownership of each byte slice,
// so the caller must not write to one afterwards.
//
// A file opened from it lends its bytes (sexpr.Lender), so a parse reads them in place rather than
// copying them (agni 2132).
func MemFS(files map[string][]byte) fs.FS {
	m := fstest.MapFS{}
	for p, b := range files {
		m[p] = &fstest.MapFile{Data: b, Mode: 0o444}
	}
	return memFS{m}
}

// memFS forwards the read methods of its MapFS and leaves out Sub, so fs.Sub, which every mount uses,
// wraps this Open rather than MapFS's own.
type memFS struct{ m fstest.MapFS }

func (m memFS) ReadFile(name string) ([]byte, error)       { return m.m.ReadFile(name) }
func (m memFS) ReadDir(name string) ([]fs.DirEntry, error) { return m.m.ReadDir(name) }
func (m memFS) Stat(name string) (fs.FileInfo, error)      { return m.m.Stat(name) }

func (m memFS) Open(name string) (fs.File, error) {
	f, err := m.m.Open(name)
	if err != nil {
		return nil, err
	}
	if mf, ok := m.m[name]; ok && !mf.Mode.IsDir() {
		return &lentFile{f: f, r: bytes.NewReader(mf.Data), b: mf.Data}, nil
	}
	return f, nil
}

// lentFile is an open file of a memFS. It reads, seeks and reads at an offset as fstest's own file
// does, and lends its bytes.
type lentFile struct {
	f fs.File
	r *bytes.Reader
	b []byte
}

func (l *lentFile) Stat() (fs.FileInfo, error)                { return l.f.Stat() }
func (l *lentFile) Close() error                              { return l.f.Close() }
func (l *lentFile) Read(p []byte) (int, error)                { return l.r.Read(p) }
func (l *lentFile) Seek(off int64, whence int) (int64, error) { return l.r.Seek(off, whence) }
func (l *lentFile) ReadAt(p []byte, off int64) (int, error)   { return l.r.ReadAt(p, off) }
func (l *lentFile) BorrowBytes() []byte                       { return l.b }
