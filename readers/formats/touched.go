package formats

import (
	"context"
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"sort"
	"sync"
	"time"

	"github.com/panyam/agni/internal/archivefs"
)

// Touched records every name a Loader opened, read, walked or looked for and did not find. It also
// records what each looked like at the time. A caller holding a read's result can later ask whether
// anything the read depended on has changed (agni issue 895). A host uses it to keep a parsed design
// in memory without hashing the files again on every request. Re-stamping the names a read touched
// costs a stat each, and hashing an 81MB board costs 90ms.
//
// A name that was looked for and missing is recorded too. Say a sibling or a symbol library appears
// later. That changes the read as surely as an edit does. A directory a walk visited records its
// entry names. A file added to a symbol library shows in no file's stamp, and the entry names show
// it.
//
// The zero value is unusable, and NewTouched makes one. It is safe for concurrent use, so one
// recorder can follow a design read and its board read running at once.
type Touched struct {
	mu   sync.Mutex
	seen map[string]touch
}

// touch is one recorded name. It holds the name space the name was read in, and its stamp then. The
// name space is the Loader's FS, or nil for the host filesystem. It is a value rather than part of
// the map key, because an fs.FS need not be comparable, and an fstest.MapFS is a map. One read
// resolves every name in one Loader's name space anyway.
type touch struct {
	fsys fs.FS
	s    stamp
	// archive says name is an archive a read went into, stamped as the file it is beneath fsys's
	// Expand layer (archivefs.StatFile).
	archive bool
}

type stamp struct {
	exists bool
	dir    bool
	size   int64
	mod    time.Time
	names  [32]byte // a directory's entry names, hashed
}

// NewTouched returns an empty recorder.
func NewTouched() *Touched { return &Touched{seen: map[string]touch{}} }

// Len returns how many names have been recorded. A read that recorded nothing went around the
// Loader, so a caller must not treat its result as checkable.
func (t *Touched) Len() int {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.seen)
}

// Sizes returns the size of each file the read found, by name, leaving out directories and names it
// looked for and did not find. `agni serve --diagnostics` sums it into a design's inputs.
func (t *Touched) Sizes() map[string]int64 {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make(map[string]int64, len(t.seen))
	for name, tc := range t.seen {
		if tc.s.exists && !tc.s.dir {
			out[name] = tc.s.size
		}
	}
	return out
}

// Merge adds everything other recorded. A result built from another cached result uses Merge to
// inherit what that one depended on.
func (t *Touched) Merge(other *Touched) {
	if t == nil || other == nil || t == other {
		return
	}
	other.mu.Lock()
	cp := make(map[string]touch, len(other.seen))
	for k, v := range other.seen {
		cp[k] = v
	}
	other.mu.Unlock()
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, v := range cp {
		if _, ok := t.seen[k]; !ok {
			t.seen[k] = v
		}
	}
}

// Unchanged reports whether every recorded name still stamps as it did. An empty recorder is never
// unchanged, for the reason Len gives.
func (t *Touched) Unchanged() bool { return t.unchanged(nil) }

// UnchangedIn is Unchanged under the stamp memo ctx carries, from WithStampMemo. A name another check
// under the same memo already stamped is not stamped again. With no memo it is Unchanged.
func (t *Touched) UnchangedIn(ctx context.Context) bool {
	m, _ := ctx.Value(stampMemoKey{}).(*stampMemo)
	return t.unchanged(m)
}

func (t *Touched) unchanged(memo *stampMemo) bool {
	if t == nil {
		return false
	}
	t.mu.Lock()
	names := make([]string, 0, len(t.seen))
	want := make([]touch, 0, len(t.seen))
	for n, v := range t.seen {
		names = append(names, n)
		want = append(want, v)
	}
	t.mu.Unlock()
	if len(names) == 0 {
		return false
	}
	for i, n := range names {
		if want[i].stampNow(memo, n) != want[i].s {
			return false
		}
	}
	return true
}

// WithStampMemo returns ctx with a memo of stamps, for one request. Every UnchangedIn under it stamps
// a name once. A server checks each kept part of a design on an Ingest, and the parts read the same
// files. Through a served mount each stat walks the path into its archive and opens the mount's
// folder, so without the memo a warm Ingest of Jetson's packed ODB++ board spent about 20 ms
// stamping one archive's members again and again (agni issue 2724).
//
// A file edited while the request runs may read as it was when the memo first stamped it, and the
// next request sees the edit. A ctx that already carries a memo is returned as it is.
func WithStampMemo(ctx context.Context) context.Context {
	if _, ok := ctx.Value(stampMemoKey{}).(*stampMemo); ok {
		return ctx
	}
	return context.WithValue(ctx, stampMemoKey{}, &stampMemo{m: map[memoKey]stamp{}})
}

type stampMemoKey struct{}

// stampMemo keeps each name's stamp by the name space it was read in. A nil memo keeps nothing.
type stampMemo struct {
	mu sync.Mutex
	m  map[memoKey]stamp
}

type memoKey struct {
	fsys fs.FS
	name string
}

// stamp is takeStamp, kept for the memo's life. A name space that can't be a map key, such as an
// fstest.MapFS, is stamped every time.
func (m *stampMemo) stamp(fsys fs.FS, name string) stamp {
	if m == nil || (fsys != nil && !reflect.ValueOf(fsys).Comparable()) {
		return takeStamp(fsys, name)
	}
	k := memoKey{fsys, name}
	m.mu.Lock()
	s, ok := m.m[k]
	m.mu.Unlock()
	if ok {
		return s
	}
	s = takeStamp(fsys, name)
	m.mu.Lock()
	m.m[k] = s
	m.mu.Unlock()
	return s
}

// Changed returns every recorded name that no longer stamps as it did, sorted. A stale snapshot names
// the tiers among them (agni issue 1498).
func (t *Touched) Changed() []string {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	seen := make(map[string]touch, len(t.seen))
	for n, v := range t.seen {
		seen[n] = v
	}
	t.mu.Unlock()
	var out []string
	for n, v := range seen {
		if v.stampNow(nil, n) != v.s {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// note records name as it stamps now. A name keeps the first stamp it got. Say a file is edited
// between two opens within one read. The next check then reads it as changed, rather than as
// whatever it was last.
func (t *Touched) note(fsys fs.FS, name string) {
	if t == nil {
		return
	}
	// A member of an archive has no stamp of its own, so the archive file stands for it (agni issue
	// 1591). Through a served mount a member's stat also walks into the archive and opens the mount's
	// folder, so Jetson's packed ODB++ board cost about 20 ms of stamps on each warm Ingest (agni
	// issue 2724).
	archive := false
	if fsys == nil {
		if c := archivefs.Container(name); c != "" {
			name = c
		}
	} else if c, ok := archivefs.ContainerIn(fsys, name); ok {
		name, archive = c, true
	}
	t.mu.Lock()
	_, ok := t.seen[name]
	t.mu.Unlock()
	if ok {
		return
	}
	tc := touch{fsys: fsys, archive: archive}
	tc.s = tc.stampNow(nil, name)
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.seen[name]; !ok {
		t.seen[name] = tc
	}
}

// stampNow stamps name as tc was recorded: an archive as its file, anything else by takeStamp.
func (tc touch) stampNow(memo *stampMemo, name string) stamp {
	if tc.archive {
		fi, ok := archivefs.StatFile(tc.fsys, name)
		if !ok {
			return stamp{}
		}
		return stamp{exists: true, size: fi.Size(), mod: fi.ModTime()}
	}
	return memo.stamp(tc.fsys, name)
}

func takeStamp(fsys fs.FS, name string) stamp {
	var fi fs.FileInfo
	var err error
	if fsys == nil {
		fi, err = os.Stat(name)
	} else {
		fi, err = fs.Stat(fsys, name)
	}
	if err != nil {
		// Missing and unreadable stamp alike. Either way the read could not use the name. If a later
		// stamp can use it, that is a change.
		return stamp{}
	}
	s := stamp{exists: true, dir: fi.IsDir(), size: fi.Size(), mod: fi.ModTime()}
	if s.dir {
		s.size, s.mod = 0, time.Time{} // the entry names say what matters, and a dir's own size and time vary by platform
		s.names = dirNames(fsys, name)
	}
	return s
}

func dirNames(fsys fs.FS, name string) [32]byte {
	var names []string
	if fsys == nil {
		es, err := os.ReadDir(name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return [32]byte{1}
		}
		for _, e := range es {
			names = append(names, e.Name())
		}
	} else {
		es, err := fs.ReadDir(fsys, name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return [32]byte{1}
		}
		for _, e := range es {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		h.Write([]byte(n))
		h.Write([]byte{0})
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// Rebase records, in fsys, every name t recorded, so a reader that sees the same files can keep a
// result another host read, checked by its own stamps (agni issue 2129). A name read off the host
// filesystem is recorded as name maps it, as the browser engine's mount sees a server's folder. A
// name read through a Loader's FS is recorded as it is, since agni serve and the browser engine both
// name a file by its mount and its path in it (agni issue 864).
//
// It reports false when the copy could check something other than what the read saw. That happens
// when name cannot map a host name, when a name changed since the read, or when it exists in one name
// space and not the other.
func (t *Touched) Rebase(fsys fs.FS, name func(host string) (string, bool)) (*Touched, bool) {
	if t == nil || fsys == nil || t.Len() == 0 {
		return nil, false
	}
	t.mu.Lock()
	seen := make(map[string]touch, len(t.seen))
	for n, v := range t.seen {
		seen[n] = v
	}
	t.mu.Unlock()
	out := NewTouched()
	for host, v := range seen {
		n, ok := host, true
		if v.fsys == nil {
			n, ok = name(host)
		}
		if !ok || v.stampNow(nil, host) != v.s {
			return nil, false
		}
		// An archive stays an archive in fsys when fsys can stat it as a file, and is stamped as
		// anything else otherwise.
		tc := touch{fsys: fsys}
		if v.archive {
			if _, ok := archivefs.StatFile(fsys, n); ok {
				tc.archive = true
			}
		}
		s := tc.stampNow(nil, n)
		if s.exists != v.s.exists || s.dir != v.s.dir || (s.dir && s.names != v.s.names) {
			return nil, false
		}
		tc.s = s
		out.seen[n] = tc
	}
	return out, true
}
