package archivefs

import (
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Expand presents every archive in fsys as a directory of the same name holding the archive's
// members. It nests, so an archive inside an archive is a directory too. A file that has an archive's
// name and does not open as one stays a file. An archive is opened on first use and kept while its
// size and modification time hold, up to KeptBytes across the archives this Expand has open. A
// listing sniffs an archive's first block and opens none (agni issue 1966).
func Expand(fsys fs.FS) fs.FS {
	return &expanded{base: fsys, open: map[string]*keptArchive{}}
}

// KeptBytes bounds what one Expand, and the host filesystem's archives, keep open. An archive read
// through a file counts its member index, and an archive inside another counts its bytes as well,
// which is what each holds while kept (see openAt). The most recently used archive is kept even when
// it alone is larger.
const KeptBytes = 256 << 20

// keptBytes is KeptBytes as the caches read it. A test lowers it.
var keptBytes int64 = KeptBytes

type expanded struct {
	base fs.FS
	mu   sync.Mutex
	open map[string]*keptArchive // archive path in base terms -> its members
	held int64
	tick uint64
}

// keptArchive is one opened archive. fsys is nil for a file with an archive's name that did not open
// as one. parent is the file system it was opened from.
type keptArchive struct {
	fsys   fs.FS
	parent fs.FS
	held   int64
	size   int64
	mod    time.Time
	used   uint64
}

// Resolve walks name one element at a time and descends into each archive on the way. It returns
// the file system that holds name, and name's path inside it.
func (e *expanded) resolve(op, name string) (fs.FS, string, error) {
	if !fs.ValidPath(name) {
		return nil, "", &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	cur, inner, prefix := e.base, "", ""
	if name == "." {
		return cur, ".", nil
	}
	for _, el := range strings.Split(name, "/") {
		next := el
		if inner != "" {
			next = inner + "/" + el
		}
		if Candidate(el) {
			if a := e.archive(cur, next, prefix); a != nil {
				cur, inner = a, ""
				prefix = path.Join(prefix, next)
				continue
			}
		}
		inner = next
	}
	if inner == "" {
		inner = "."
	}
	return cur, inner, nil
}

// archive returns the archive at name in cur, or nil when name is not a readable archive. It is
// opened once and kept under its full path while its size and modification time hold. An archive
// inside another is kept only while the outer one is, since an outer archive read again can hold an
// inner one of the same size and time with other bytes (agni issue 1972).
func (e *expanded) archive(cur fs.FS, name, prefix string) fs.FS {
	st, err := fs.Stat(cur, name)
	if err != nil || st.IsDir() {
		return nil
	}
	key := path.Join(prefix, name)
	e.mu.Lock()
	// At the top, cur is the base, which may be a type no == can compare, such as fstest.MapFS.
	if k := e.open[key]; k != nil && k.size == st.Size() && k.mod.Equal(st.ModTime()) && (prefix == "" || k.parent == cur) {
		e.tick++
		k.used = e.tick
		e.mu.Unlock()
		return k.fsys
	}
	e.mu.Unlock()
	a, held, err := openIn(cur, name, st.Size())
	if err != nil {
		a, held = nil, 0
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if old := e.open[key]; old != nil {
		e.held -= old.held
	}
	e.tick++
	e.open[key] = &keptArchive{fsys: a, parent: cur, held: held, size: st.Size(), mod: st.ModTime(), used: e.tick}
	e.held += held
	for e.held > keptBytes && len(e.open) > 1 {
		oldest := ""
		for k, v := range e.open {
			if k != key && (oldest == "" || v.used < e.open[oldest].used) {
				oldest = k
			}
		}
		e.held -= e.open[oldest].held
		delete(e.open, oldest)
	}
	return a
}

// openIn opens the archive at name in fsys. A file that reads at an offset, as a host file does, is
// read through again on each member read (see reopener), so the archive's bytes stay on disk and the
// file stays closed. Any other file is read into memory.
func openIn(fsys fs.FS, name string, size int64) (fs.FS, int64, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, 0, err
	}
	if _, ok := f.(io.ReaderAt); ok {
		f.Close()
		return openReopened(func() (readAtCloser, error) {
			f, err := fsys.Open(name)
			if err != nil {
				return nil, err
			}
			ra, ok := f.(readAtCloser)
			if !ok {
				f.Close()
				return nil, fs.ErrInvalid
			}
			return ra, nil
		}, size)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, 0, err
	}
	return open(b)
}

// failed reports whether the archive at key was opened and found not to be one.
func (e *expanded) failed(key string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	k, ok := e.open[key]
	return ok && k.fsys == nil
}

func (e *expanded) Open(name string) (fs.File, error) {
	fsys, inner, err := e.resolve("open", name)
	if err != nil {
		return nil, err
	}
	f, err := fsys.Open(inner)
	if err != nil {
		return nil, err
	}
	if inner == "." && name != "." {
		// An archive's root reports itself as "." inside the archive. Here it reports the
		// archive's name, as its directory entry does.
		d, _ := f.(fs.ReadDirFile)
		return &dirFile{ReadDirFile: d, e: e, dir: name, name: path.Base(name)}, nil
	}
	if d, ok := f.(fs.ReadDirFile); ok {
		return &dirFile{ReadDirFile: d, e: e, dir: name}, nil
	}
	return f, nil
}

func (e *expanded) ReadDir(name string) ([]fs.DirEntry, error) {
	fsys, inner, err := e.resolve("readdir", name)
	if err != nil {
		return nil, err
	}
	des, err := fs.ReadDir(fsys, inner)
	if err != nil {
		return nil, err
	}
	return e.asDirs(name, des), nil
}

func (e *expanded) Stat(name string) (fs.FileInfo, error) {
	fsys, inner, err := e.resolve("stat", name)
	if err != nil {
		return nil, err
	}
	if inner == "." && name != "." {
		return entry{name: path.Base(name), dir: true}, nil
	}
	return fs.Stat(fsys, inner)
}

// asDirs reports each archive in a listing as a directory. It reads each archive's first block alone,
// as IsArchiveFile does on the host, so listing a folder of large archives opens none of them. A file
// that starts like an archive and does not open reads as a file once something tries to open it.
func (e *expanded) asDirs(dir string, des []fs.DirEntry) []fs.DirEntry {
	out := make([]fs.DirEntry, len(des))
	var parent fs.FS
	var inner string
	resolved := false
	for i, de := range des {
		out[i] = de
		if de.IsDir() || !Candidate(de.Name()) {
			continue
		}
		full := de.Name()
		if dir != "." {
			full = dir + "/" + de.Name()
		}
		if e.failed(full) {
			continue
		}
		if !resolved {
			parent, inner, _ = e.resolve("readdir", dir)
			resolved = true
		}
		if parent != nil && sniffIn(parent, path.Join(inner, de.Name())) {
			out[i] = entry{name: de.Name(), dir: true}
		}
	}
	return out
}

// sniffIn reports whether the file at name in fsys starts as an archive does.
func sniffIn(fsys fs.FS, name string) bool {
	f, err := fsys.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	return Sniff(head[:n])
}

// dirFile is a directory opened through Expand. Reading it through the file, as fs.WalkDir does,
// also reports archives as directories. name, when set, is the archive's own name for its root.
type dirFile struct {
	fs.ReadDirFile
	e    *expanded
	dir  string
	name string
	list []fs.DirEntry
	read bool
}

func (d *dirFile) Stat() (fs.FileInfo, error) {
	if d.name != "" {
		return entry{name: d.name, dir: true}, nil
	}
	return d.ReadDirFile.Stat()
}

// ReadDir lists the whole directory once and pages through it, so reading through the file agrees
// with ReadDir on the file system.
func (d *dirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	if !d.read {
		des, err := d.ReadDirFile.ReadDir(-1)
		if err != nil {
			return nil, err
		}
		d.list, d.read = d.e.asDirs(d.dir, des), true
	}
	if n <= 0 {
		out := d.list
		d.list = nil
		return out, nil
	}
	if len(d.list) == 0 {
		return nil, io.EOF
	}
	if n > len(d.list) {
		n = len(d.list)
	}
	out := d.list[:n]
	d.list = d.list[n:]
	return out, nil
}

// The host filesystem. The CLI and `agni serve` read designs by host path. A path that runs through
// an archive, such as /boards/job.7z/odb/matrix/matrix, opens the archive's member. The archive is
// kept while its size and modification time hold, up to KeptBytes across every host archive.

type osArchive struct {
	fsys fs.FS
	held int64
	size int64
	mod  time.Time
	used time.Time
}

var (
	osMu   sync.Mutex
	osOpen = map[string]*osArchive{}
	osHeld int64
)

// Container returns the archive file a host path runs through, or "" when the path names a file or
// directory of its own. A record of what a read touched stamps the archive, since its members have no
// stamp of their own on the host filesystem.
func Container(name string) string {
	a, _, ok := split(name)
	if !ok {
		return ""
	}
	return a
}

// split finds the archive a host path runs through. It answers false when the path exists as it is,
// or no element before its last names an archive file.
func split(name string) (archive, inner string, ok bool) {
	if _, err := os.Lstat(name); err == nil {
		return "", "", false
	}
	clean := filepath.Clean(name)
	vol := filepath.VolumeName(clean)
	parts := strings.Split(strings.TrimPrefix(clean[len(vol):], string(filepath.Separator)), string(filepath.Separator))
	root := vol
	if strings.HasPrefix(clean[len(vol):], string(filepath.Separator)) {
		root += string(filepath.Separator)
	}
	for i := range parts {
		prefix := root + filepath.Join(parts[:i+1]...)
		if !Candidate(parts[i]) {
			continue
		}
		if st, err := os.Stat(prefix); err == nil && st.Mode().IsRegular() {
			return prefix, path.Join(parts[i+1:]...), true
		}
	}
	return "", "", false
}

// osFS returns the members of the archive file at archive, opening it once while it is unchanged.
func osFS(archive string) (fs.FS, error) {
	st, err := os.Stat(archive)
	if err != nil {
		return nil, err
	}
	osMu.Lock()
	a := osOpen[archive]
	if a != nil && a.size == st.Size() && a.mod.Equal(st.ModTime()) {
		a.used = time.Now()
		osMu.Unlock()
		return a.fsys, nil
	}
	osMu.Unlock()
	// The file is opened only while something reads the archive (see reopener).
	members, held, err := openReopened(func() (readAtCloser, error) {
		return os.Open(archive) // #nosec G304 -- a host path the caller resolved through its mounts
	}, st.Size())
	if err != nil {
		return nil, err
	}
	fsys := Expand(members)
	osMu.Lock()
	defer osMu.Unlock()
	if old := osOpen[archive]; old != nil {
		osHeld -= old.held
	}
	osOpen[archive] = &osArchive{fsys: fsys, held: held, size: st.Size(), mod: st.ModTime(), used: time.Now()}
	osHeld += held
	for osHeld > keptBytes && len(osOpen) > 1 {
		var oldest string
		for k, v := range osOpen {
			if k != archive && (oldest == "" || v.used.Before(osOpen[oldest].used)) {
				oldest = k
			}
		}
		osHeld -= osOpen[oldest].held
		delete(osOpen, oldest)
	}
	return fsys, nil
}

// through opens a host path that runs through an archive, or answers the error os gave for it.
func through[T any](name string, osErr error, inside func(fs.FS, string) (T, error)) (T, error) {
	var zero T
	archive, inner, ok := split(name)
	if !ok {
		return zero, osErr
	}
	fsys, err := osFS(archive)
	if err != nil {
		return zero, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	if inner == "" {
		inner = "."
	}
	return inside(fsys, inner)
}

// OSOpen opens a host path as os.Open does, and through an archive where the path runs into one. An
// archive file itself opens as a file, as os.Open opens it.
func OSOpen(name string) (fs.File, error) {
	f, err := os.Open(name) // #nosec G304 -- a host path the caller resolved through its mounts
	if err == nil {
		return f, nil
	}
	return through(name, err, func(fsys fs.FS, inner string) (fs.File, error) { return fsys.Open(inner) })
}

// OSReadFile reads a host path as os.ReadFile does, and through an archive where the path runs into one.
func OSReadFile(name string) ([]byte, error) {
	b, err := os.ReadFile(name) // #nosec G304 -- a host path the caller resolved through its mounts
	if err == nil {
		return b, nil
	}
	return through(name, err, fs.ReadFile)
}

// OSStat stats a host path as os.Stat does, and through an archive where the path runs into one. An
// archive file stats as the directory it reads as.
func OSStat(name string) (fs.FileInfo, error) {
	st, err := os.Stat(name)
	if err == nil {
		if st.Mode().IsRegular() && Candidate(st.Name()) && IsArchiveFile(name) {
			return entry{name: st.Name(), dir: true, mod: st.ModTime()}, nil
		}
		return st, nil
	}
	return through(name, err, fs.Stat)
}

// OSReadDir lists a host directory as os.ReadDir does, with each archive listed as a directory, and
// lists inside an archive where the path runs into or names one.
func OSReadDir(name string) ([]fs.DirEntry, error) {
	if st, err := os.Stat(name); err == nil && st.Mode().IsRegular() {
		fsys, err := osFS(name)
		if err != nil {
			return nil, err
		}
		return fs.ReadDir(fsys, ".")
	}
	des, err := os.ReadDir(name)
	if err != nil {
		return through(name, err, fs.ReadDir)
	}
	for i, de := range des {
		if !de.IsDir() && Candidate(de.Name()) && IsArchiveFile(filepath.Join(name, de.Name())) {
			des[i] = entry{name: de.Name(), dir: true}
		}
	}
	return des, nil
}

// IsArchiveFile reports whether the host file at name starts as an archive does. It reads the file's
// first bytes alone, so a listing of a folder of large archives opens none of them. A file that
// starts like one and does not open fails when it is read.
//
// An archive already open and unchanged since answers without a read, so a listing that runs again
// reads none of its bytes (agni issue 2724).
func IsArchiveFile(name string) bool {
	if st, err := os.Stat(name); err == nil {
		osMu.Lock()
		a := osOpen[filepath.Clean(name)]
		osMu.Unlock()
		if a != nil && a.size == st.Size() && a.mod.Equal(st.ModTime()) {
			return true
		}
	}
	f, err := os.Open(name) // #nosec G304 -- a host path the caller resolved through its mounts
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	return Sniff(head[:n])
}

// OSMembers is the archive file at a host path as the folder it was made from. It is kept while the
// file is unchanged.
func OSMembers(name string) (fs.FS, error) { return osFS(name) }
