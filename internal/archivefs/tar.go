package archivefs

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"sync"
	"time"
)

// A tar or a 7z is indexed when it opens and decoded when a member is read (agni issues 1966 and
// 1972). A tar wrapped in gzip or another stream compressor, and a solid 7z, can only be read from
// the front, so a member read decodes the whole archive. The decoded members go to a process-wide
// tier, which holds them for a burst of reads and gives them back once the reads stop. Opening an
// archive keeps only its member names, and its bytes when they were in memory already.

// lazyArchive is an indexed archive whose members decode together. decodeAll reads them all.
type lazyArchive struct {
	decodeAll func() (map[string][]byte, int64, error)
	// mu makes two reads of one archive decode it once.
	mu sync.Mutex
}

// tree serves the members sizes lists, each read through the decoded tier.
func (a *lazyArchive) tree(sizes map[string]int64) fs.FS {
	leaves := make(map[string]leaf, len(sizes))
	for name, size := range sizes {
		name := name
		leaves[name] = leaf{size: size, open: func() (io.ReadCloser, error) { return a.open(name) }}
	}
	return newTree(leaves)
}

// indexTar reads a tar's headers through the bounds and keeps no member's bytes. The stream is still
// decoded to its end, so a truncated or corrupt archive fails here, as it did when it decoded whole.
func indexTar(stream func() (io.ReadCloser, error)) (fs.FS, int, error) {
	rc, err := stream()
	if err != nil {
		return nil, 0, err
	}
	defer rc.Close()
	sizes := map[string]int64{}
	var count int
	var total int64
	tr := tar.NewReader(rc)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, fmt.Errorf("archivefs: tar: %w", err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		// The tar reader reads exactly h.Size bytes for a member, so the header's size is the
		// member's size and the bounds can be checked before any of it decodes.
		if count++; count > maxMembers {
			return nil, 0, ErrTooMany
		}
		if h.Size > maxMember {
			return nil, 0, ErrTooLarge
		}
		if total += h.Size; total > maxExpanded {
			return nil, 0, ErrTooLarge
		}
		if name, keep := member(h.Name); keep {
			sizes[name] = h.Size
		}
	}
	a := &lazyArchive{decodeAll: func() (map[string][]byte, int64, error) { return decodeTar(stream) }}
	return a.tree(sizes), count, nil
}

// open returns one member, decoding the archive unless the tier still holds it.
func (a *lazyArchive) open(name string) (io.ReadCloser, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	files := decoded.get(a)
	if files == nil {
		var held int64
		var err error
		if files, held, err = a.decodeAll(); err != nil {
			return nil, err
		}
		decoded.put(a, files, held)
	}
	b, ok := files[name]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

// decode reads every member through the bounds, as the archive decoded whole before agni issue 1966.
// A later member of the same name replaces an earlier one, as tar extraction does.
func decodeTar(stream func() (io.ReadCloser, error)) (map[string][]byte, int64, error) {
	rc, err := stream()
	if err != nil {
		return nil, 0, err
	}
	defer rc.Close()
	files := map[string][]byte{}
	var b budget
	tr := tar.NewReader(rc)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return files, b.bytes, nil
		}
		if err != nil {
			return nil, 0, fmt.Errorf("archivefs: tar: %w", err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name, keep := member(h.Name)
		data, err := b.take(tr)
		if err != nil {
			return nil, 0, err
		}
		if keep {
			files[name] = data
		}
	}
}

// The decoded tier's bounds. A reader opens a job's members one after another, often hundreds of
// them, so the tier keeps an archive decoded between those reads. It drops an archive DecodedIdle
// after its last read, and holds at most DecodedBudget in all, dropping the least recently read
// first. An archive larger than the budget is still held alone for its burst, since dropping it
// would decode it again for every member. MaxExpandedBytes bounds that case.
const (
	DecodedBudget = 256 << 20
	DecodedIdle   = time.Minute
)

// The bounds as the tier reads them. A test lowers them.
var (
	decodedBudget int64 = DecodedBudget
	decodedIdle         = DecodedIdle
)

var decoded = &decodedTier{entries: map[*lazyArchive]*decodedEntry{}}

type decodedTier struct {
	mu      sync.Mutex
	entries map[*lazyArchive]*decodedEntry
	held    int64
	timer   *time.Timer
}

type decodedEntry struct {
	files map[string][]byte
	held  int64
	used  time.Time
}

// get returns an archive's decoded members, or nil when the tier holds none.
func (d *decodedTier) get(a *lazyArchive) map[string][]byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	e := d.entries[a]
	if e == nil {
		return nil
	}
	e.used = time.Now()
	return e.files
}

// put holds an archive's decoded members, then drops the least recently read archives past the
// budget, never the one just put.
func (d *decodedTier) put(a *lazyArchive, files map[string][]byte, held int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if old := d.entries[a]; old != nil {
		d.held -= old.held
	}
	d.entries[a] = &decodedEntry{files: files, held: held, used: time.Now()}
	d.held += held
	for d.held > decodedBudget && len(d.entries) > 1 {
		var oldest *lazyArchive
		for k, e := range d.entries {
			if k != a && (oldest == nil || e.used.Before(d.entries[oldest].used)) {
				oldest = k
			}
		}
		d.drop(oldest)
	}
	if d.timer == nil {
		d.timer = time.AfterFunc(decodedIdle, d.expire)
	}
}

// expire drops every archive idle for decodedIdle, and runs again while any is left.
func (d *decodedTier) expire() {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	var next time.Duration
	for k, e := range d.entries {
		if idle := now.Sub(e.used); idle >= decodedIdle {
			d.drop(k)
		} else if left := decodedIdle - idle; next == 0 || left < next {
			next = left
		}
	}
	if len(d.entries) == 0 {
		d.timer = nil
		return
	}
	d.timer = time.AfterFunc(next, d.expire)
}

func (d *decodedTier) drop(a *lazyArchive) {
	d.held -= d.entries[a].held
	delete(d.entries, a)
}

// size reports how many archives the tier holds and their decoded bytes, for a test.
func (d *decodedTier) size() (int, int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.entries), d.held
}
