package fshost

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/agni/readers/formats"
)

// maxFileSetDirs bounds the walk, as ListDesignFiles bounds its own, for a design folder that turns
// out to hold a vendored tree.
const maxFileSetDirs = 2000

// FileSetHash is a design's identity, "sha256:<hex>" over the path and content hash of every file in
// the folder that holds its entry (agni issue 1498). Say a sub-sheet, a companion board or the
// design.yaml beside the entry changes: the identity changes with it, so a revision ID, a verdict
// link and a run's provenance all see the edit. Every host that holds the same files computes the same
// value, which a hash of where the files came from could not give.
//
// The folder is the entry's ODB++ job folder for an ODB++ entry, and the folder the entry sits in
// otherwise. A name starting with "." is left out, as ListDesignFiles leaves it out. An archive is one
// file, hashed by its bytes, whether or not fsys reads it as a folder.
//
// Each file's hash comes from fsys when fsys is a formats.ContentSummer that knows it, as a browser
// worker knows each file's listed hash. Otherwise sums answers for a file whose size and modification
// time have not moved, and only then is the file read. A nil sums reads every file.
//
// It returns "" when the entry cannot be read, or the folder holds more than maxFileSetDirs folders.
// "" is the value DesignRef.content_hash documents for a producer that did not hash.
func FileSetHash(fsys fs.FS, entry string, sums *SumCache) string {
	if st, err := fs.Stat(fsys, entry); err != nil || st.IsDir() {
		return ""
	}
	dir := formats.DesignRoot(entry)
	if dir == "" {
		dir = path.Dir(entry)
	}
	var names []string
	budget := maxFileSetDirs
	err := fs.WalkDir(fsys, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name != dir && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() && name != dir && archivefs.Candidate(d.Name()) {
			names = append(names, name)
			return fs.SkipDir
		}
		if d.IsDir() {
			if budget--; budget < 0 {
				return errTooManyDirs
			}
			return nil
		}
		names = append(names, name)
		return nil
	})
	if err != nil {
		return ""
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		rel := strings.TrimPrefix(name, dir+"/")
		if dir == "." {
			rel = name
		}
		io.WriteString(h, rel)
		h.Write([]byte{0})
		io.WriteString(h, sums.sum(fsys, name))
		h.Write([]byte{'\n'})
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

type walkError string

func (e walkError) Error() string { return string(e) }

const errTooManyDirs = walkError("the design's folder holds too many folders to hash")

// SumCache keeps each file's content hash under its size and modification time, so a file that has
// not changed is not read again. A host keeps one for as long as it serves the same files. The zero
// value is ready to use, and a nil *SumCache keeps nothing.
type SumCache struct {
	mu sync.Mutex
	m  map[string]stampedSum
}

type stampedSum struct {
	size int64
	mod  time.Time
	sum  string
}

// maxSums bounds the kept hashes. Past it the cache starts again.
const maxSums = 20000

// sum is name's content hash in fsys: from fsys when it knows it, from c when the file's stamp has not
// moved, and otherwise by reading it. An unreadable file is "" and a folder is "dir", so either still
// counts toward the set.
func (c *SumCache) sum(fsys fs.FS, name string) string {
	if s, ok := fsys.(formats.ContentSummer); ok {
		if sum, _, ok := s.ContentSum(name); ok {
			return sum
		}
	}
	st, err := fs.Stat(fsys, name)
	if err != nil {
		return ""
	}
	// An archive that fsys reads as a folder is hashed by its file beneath, so a host that expands
	// archives names the same design as one that doesn't (agni issue 2724).
	hfs, hname := fsys, name
	if st.IsDir() {
		if base, inner, ok := archivefs.Beneath(fsys, name); ok {
			if bst, err := fs.Stat(base, inner); err == nil && bst.Mode().IsRegular() {
				hfs, hname, st = base, inner, bst
			}
		}
	}
	if st.IsDir() {
		// An archive fsys reads as a folder, that no summer knew, and that no file system beneath
		// gives. Its members' names stand in for its bytes.
		entries, _ := fs.ReadDir(fsys, name)
		h := sha256.New()
		for _, e := range entries {
			io.WriteString(h, e.Name())
			h.Write([]byte{0})
		}
		return "dir:" + hex.EncodeToString(h.Sum(nil))
	}
	key := ""
	if c != nil && !st.ModTime().IsZero() {
		key = name
		c.mu.Lock()
		e, ok := c.m[key]
		c.mu.Unlock()
		if ok && e.size == st.Size() && e.mod.Equal(st.ModTime()) {
			return e.sum
		}
	}
	sum := ContentHash(hfs, hname)
	if key != "" && sum != "" {
		c.mu.Lock()
		if c.m == nil || len(c.m) >= maxSums {
			c.m = map[string]stampedSum{}
		}
		c.m[key] = stampedSum{size: st.Size(), mod: st.ModTime(), sum: sum}
		c.mu.Unlock()
	}
	return sum
}
