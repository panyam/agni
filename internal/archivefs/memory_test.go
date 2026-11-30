package archivefs

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// netlistText is n bytes of text shaped like an EDIF netlist. It compresses about 7 to 1, as a real
// netlist does, so a tgz of it is small on disk and large once expanded.
func netlistText(n int) []byte {
	r := rand.New(rand.NewSource(1))
	words := []string{"(net ", "(portRef ", "(instanceRef ", "U12 ", "R7 ", "GND) ", "+3V3) ", "\n"}
	var b bytes.Buffer
	b.Grow(n)
	for b.Len() < n {
		b.WriteString(words[r.Intn(len(words))])
	}
	return b.Bytes()[:n]
}

// liveHeap is the heap left after two collections.
func liveHeap() int64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc) // #nosec G115 -- a heap size fits an int64
}

const bigMember = 64 << 20

// bigArchives writes the same 64 MB member as board.tgz and board.zip, each in its own folder, and
// returns the two folders by kind.
func bigArchives(t *testing.T, body []byte) map[string]string {
	t.Helper()
	files := map[string]string{"design/design.edn": string(body)}
	out := map[string]string{}
	for kind, b := range map[string][]byte{"tgz": gz(t, tarOf(t, files)), "zip": zipOf(t, files, 0)} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "board."+kind), b, 0o600); err != nil {
			t.Fatal(err)
		}
		out[kind] = dir
	}
	return out
}

// A project walk lists every folder in a mount. Listing a folder that holds an archive used to
// decode the archive and keep it for the server's life, 64 MB for a 9 MB tgz (agni issue 1966).
func TestListingAFolderDecodesNoArchiveInIt(t *testing.T) {
	body := netlistText(bigMember)
	for kind, dir := range bigArchives(t, body) {
		before := liveHeap()
		e := Expand(os.DirFS(dir))
		des, err := fs.ReadDir(e, ".")
		if err != nil {
			t.Fatal(err)
		}
		kept := liveHeap() - before
		runtime.KeepAlive(e)
		if len(des) != 1 || !des[0].IsDir() {
			t.Fatalf("%s: the folder lists %v, want board.%s as a directory", kind, des, kind)
		}
		if kept > 2<<20 {
			t.Errorf("%s: listing the folder kept %d MB", kind, kept>>20)
		}
	}
	runtime.KeepAlive(body)
}

// Reading one member of a tgz decodes it, and the expanded members must not outlive the read. Before
// agni issue 1966 a folder's Expand and the host path's archive cache each kept all 64 MB.
func TestATgzMemberIsReadAndItsExpansionLetGo(t *testing.T) {
	body := netlistText(bigMember)
	dir := bigArchives(t, body)["tgz"]
	lowerDecodedIdle(t)

	before := liveHeap()
	e := Expand(os.DirFS(dir))
	got, err := fs.ReadFile(e, "board.tgz/design/design.edn")
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("the member read back %d bytes, %v; want the %d it holds", len(got), err, len(body))
	}
	got = nil
	waitDecodedEmpty(t)
	if kept := liveHeap() - before; kept > bigMember/4 {
		t.Errorf("Expand kept %d MB after reading a member of a %d MB tgz", kept>>20, bigMember>>20)
	}
	runtime.KeepAlive(e)

	host := filepath.Join(dir, "board.tgz", "design", "design.edn")
	before = liveHeap()
	got, err = OSReadFile(host)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("OSReadFile read back %d bytes, %v; want the %d it holds", len(got), err, len(body))
	}
	got = nil
	waitDecodedEmpty(t)
	if kept := liveHeap() - before; kept > bigMember/4 {
		t.Errorf("the host path kept %d MB after reading a member of a %d MB tgz", kept>>20, bigMember>>20)
	}
	runtime.KeepAlive(body)
}

// A folder's archive is read again once it changes, as a host path's already was.
func TestAChangedArchiveInAFolderIsReadAgain(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "job.tgz")
	if err := os.WriteFile(archive, gz(t, tarOf(t, job)), 0o600); err != nil {
		t.Fatal(err)
	}
	e := Expand(os.DirFS(dir))
	if b, err := fs.ReadFile(e, "job.tgz/job/matrix/matrix"); err != nil || string(b) != job["job/matrix/matrix"] {
		t.Fatalf("the matrix reads %q, %v", b, err)
	}
	changed := map[string]string{"job/matrix/matrix": "STEP {\nNAME=ANOTHER_STEP\n}\n"}
	if err := os.WriteFile(archive, gz(t, tarOf(t, changed)), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := fs.ReadFile(e, "job.tgz/job/matrix/matrix"); err != nil || string(b) != changed["job/matrix/matrix"] {
		t.Errorf("after the archive changed, the matrix reads %q, %v", b, err)
	}
}

// lowerDecodedIdle makes the decoded tier drop an archive soon after its last read, and empties it
// before and after the test.
func lowerDecodedIdle(t *testing.T) {
	t.Helper()
	resetDecoded := func() {
		decoded.mu.Lock()
		defer decoded.mu.Unlock()
		if decoded.timer != nil {
			decoded.timer.Stop()
			decoded.timer = nil
		}
		decoded.entries = map[*lazyArchive]*decodedEntry{}
		decoded.held = 0
	}
	idle := decodedIdle
	resetDecoded()
	decodedIdle = 20 * time.Millisecond
	t.Cleanup(func() {
		resetDecoded()
		decodedIdle = idle
	})
}

// waitDecodedEmpty waits for the decoded tier to drop everything it holds.
func waitDecodedEmpty(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if n, _ := decoded.size(); n == 0 {
			return
		}
	}
	n, held := decoded.size()
	t.Fatalf("the decoded tier still holds %d archives, %d bytes", n, held)
}

// A job's members are read one after another, so the tier keeps a decoded archive for the next read,
// and drops the least recently read archive once it holds more than its budget.
func TestTheDecodedTierKeepsABurstAndHoldsItsBudget(t *testing.T) {
	lowerDecodedIdle(t)
	decodedIdle = time.Hour
	budget := decodedBudget
	decodedBudget = 1 << 20
	t.Cleanup(func() { decodedBudget = budget })

	body := string(netlistText(600 << 10))
	dir := t.TempDir()
	for _, name := range []string{"a.tgz", "b.tgz"} {
		files := map[string]string{"one": body, "two": body[:10]}
		if err := os.WriteFile(filepath.Join(dir, name), gz(t, tarOf(t, files)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e := Expand(os.DirFS(dir))
	read := func(p string) {
		t.Helper()
		if b, err := fs.ReadFile(e, p); err != nil || len(b) == 0 {
			t.Fatalf("%s read %d bytes, %v", p, len(b), err)
		}
	}
	read("a.tgz/one")
	if n, held := decoded.size(); n != 1 || held != int64(len(body)+10) {
		t.Fatalf("after one read the tier holds %d archives, %d bytes; want 1 and %d", n, held, len(body)+10)
	}
	var a *lazyArchive
	for k := range decoded.entries {
		a = k
	}
	read("a.tgz/two")
	if decoded.entries[a] == nil {
		t.Fatal("the second member of a.tgz decoded the archive again")
	}
	read("b.tgz/one")
	if n, held := decoded.size(); n != 1 || held > decodedBudget {
		t.Errorf("past its budget the tier holds %d archives, %d bytes; want 1 within %d", n, held, decodedBudget)
	}
	if decoded.entries[a] != nil {
		t.Error("past its budget the tier kept a.tgz, the least recently read")
	}
}

// An Expand keeps its archives within keptBytes, dropping the least recently used.
func TestAnExpandKeepsItsArchivesWithinItsBudget(t *testing.T) {
	kept := keptBytes
	// A zip on disk holds its index alone while kept, so the budget is one zip's index.
	keptBytes = indexBytesPerMember
	t.Cleanup(func() { keptBytes = kept })
	dir := t.TempDir()
	names := []string{"a.zip", "b.zip", "c.zip"}
	for i, name := range names {
		body := string(netlistText(600<<10 + i))
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "m", Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, body); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e := Expand(os.DirFS(dir)).(*expanded)
	for i, name := range names {
		b, err := fs.ReadFile(e, name+"/m")
		if err != nil || len(b) != 600<<10+i {
			t.Fatalf("%s/m read %d bytes, %v", name, len(b), err)
		}
	}
	if len(e.open) != 1 || e.held > keptBytes || e.open["c.zip"] == nil {
		var keys []string
		for k := range e.open {
			keys = append(keys, k)
		}
		t.Errorf("the Expand keeps %v, %d bytes; want c.zip alone within %d", keys, e.held, keptBytes)
	}
}

// The host filesystem's archives are kept within keptBytes too, the most recently read kept.
func TestTheHostPathsKeepTheirArchivesWithinTheBudget(t *testing.T) {
	kept := keptBytes
	keptBytes = indexBytesPerMember
	osMu.Lock()
	osOpen, osHeld = map[string]*osArchive{}, 0
	osMu.Unlock()
	t.Cleanup(func() {
		keptBytes = kept
		osMu.Lock()
		osOpen, osHeld = map[string]*osArchive{}, 0
		osMu.Unlock()
	})
	dir := t.TempDir()
	var last string
	for i, name := range []string{"a.zip", "b.zip", "c.zip"} {
		body := string(netlistText(600<<10 + i))
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "m", Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, body); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		last = filepath.Join(dir, name)
		if err := os.WriteFile(last, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		if b, err := OSReadFile(filepath.Join(last, "m")); err != nil || len(b) != len(body) {
			t.Fatalf("%s/m read %d bytes, %v", name, len(b), err)
		}
	}
	osMu.Lock()
	defer osMu.Unlock()
	if len(osOpen) != 1 || osHeld > keptBytes || osOpen[last] == nil {
		t.Errorf("the host paths keep %d archives, %d bytes; want c.zip alone within %d", len(osOpen), osHeld, keptBytes)
	}
}

// A zip kept open on the host is read through its file, so it holds its member index and none of
// its bytes (agni issue 1972). It used to hold the whole zip, about 9 MB here.
func TestAKeptZipOnDiskHoldsItsIndexAlone(t *testing.T) {
	osMu.Lock()
	osOpen, osHeld = map[string]*osArchive{}, 0
	osMu.Unlock()
	t.Cleanup(func() {
		osMu.Lock()
		osOpen, osHeld = map[string]*osArchive{}, 0
		osMu.Unlock()
	})
	body := netlistText(bigMember)
	dir := bigArchives(t, body)["zip"]
	st, err := os.Stat(filepath.Join(dir, "board.zip"))
	if err != nil {
		t.Fatal(err)
	}
	before := liveHeap()
	got, err := OSReadFile(filepath.Join(dir, "board.zip", "design", "design.edn"))
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("OSReadFile read back %d bytes, %v; want the %d it holds", len(got), err, len(body))
	}
	got = nil
	kept := liveHeap() - before
	osMu.Lock()
	held, n := osHeld, len(osOpen)
	osMu.Unlock()
	if n != 1 || held > 4*indexBytesPerMember {
		t.Errorf("the host keeps %d archives holding %d bytes; want the zip's index alone", n, held)
	}
	if kept > st.Size()/4 {
		t.Errorf("keeping a %d MB zip open holds %d MB", st.Size()>>20, kept>>20)
	}
	runtime.KeepAlive(body)
}

// A zip inside a zip is read again when the outer zip changes, even when the inner one keeps its
// size and time (agni issue 1972).
func TestANestedArchiveIsReadAgainWhenItsOuterArchiveChanges(t *testing.T) {
	stamp := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	inner := func(body string) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "m", Method: zip.Store, Modified: stamp})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, body); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	outer := func(body string) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "inner.zip", Method: zip.Store, Modified: stamp})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(inner(body)); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	dir := t.TempDir()
	at := filepath.Join(dir, "outer.zip")
	if err := os.WriteFile(at, outer("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := Expand(os.DirFS(dir))
	if b, err := fs.ReadFile(e, "outer.zip/inner.zip/m"); err != nil || string(b) != "first" {
		t.Fatalf("the first read gave %q, %v", b, err)
	}
	if err := os.WriteFile(at, outer("again"), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(at, later, later); err != nil {
		t.Fatal(err)
	}
	if b, err := fs.ReadFile(e, "outer.zip/inner.zip/m"); err != nil || string(b) != "again" {
		t.Errorf("after the outer zip changed the member reads %q, %v; want %q", b, err, "again")
	}
}

// A 7z opens to its index and decodes when a member is read, into the decoded tier that gives it
// back once the reads stop, as a tgz does (agni issue 1972). It used to decode whole when it opened.
func TestASevenZipDecodesWhenAMemberIsRead(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "readers", "formats", "testdata", "board.odb.7z"))
	if err != nil {
		t.Fatal(err)
	}
	lowerDecodedIdle(t)
	fsys, held, err := open(b)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := decoded.size(); n != 0 {
		t.Errorf("opening the 7z decoded it into the tier")
	}
	if held >= int64(len(b))+64*indexBytesPerMember {
		t.Errorf("the opened 7z holds %d bytes; want its %d bytes and its index", held, len(b))
	}
	var first string
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && first == "" {
			first = p
		}
		return err
	})
	if err != nil || first == "" {
		t.Fatalf("the 7z lists no member: %v", err)
	}
	if _, err := fs.ReadFile(fsys, first); err != nil {
		t.Fatalf("reading %s: %v", first, err)
	}
	if n, _ := decoded.size(); n != 1 {
		t.Errorf("after a member read the tier holds %d archives; want the 7z", n)
	}
	waitDecodedEmpty(t)
}

// countingFile counts the opens and closes of one file.
type countingFile struct {
	*os.File
	closes *int
}

func (f countingFile) Close() error { *f.closes++; return f.File.Close() }

// A kept archive leaves its file closed between reads, so Windows can delete or replace it while a
// server keeps the archive (agni issue 1972). Every open of the file is closed once the open, a
// member read or a 7z's decode is done.
func TestAKeptArchiveLeavesItsFileClosed(t *testing.T) {
	lowerDecodedIdle(t)
	dir := t.TempDir()
	zipAt := filepath.Join(dir, "job.zip")
	if err := os.WriteFile(zipAt, zipOf(t, map[string]string{"a/m": "member"}, 0), 0o600); err != nil {
		t.Fatal(err)
	}
	seven, err := filepath.Abs(filepath.Join("..", "..", "readers", "formats", "testdata", "board.odb.7z"))
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []string{zipAt, seven} {
		opens, closes := 0, 0
		open := func() (readAtCloser, error) {
			f, err := os.Open(at)
			if err != nil {
				return nil, err
			}
			opens++
			return countingFile{File: f, closes: &closes}, nil
		}
		st, err := os.Stat(at)
		if err != nil {
			t.Fatal(err)
		}
		fsys, _, err := openReopened(open, st.Size())
		if err != nil {
			t.Fatal(err)
		}
		if opens == 0 || opens != closes {
			t.Errorf("%s: opening it opened the file %d times and closed it %d", filepath.Base(at), opens, closes)
		}
		var first string
		_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && first == "" {
				first = p
			}
			return err
		})
		if _, err := fs.ReadFile(fsys, first); err != nil {
			t.Fatalf("%s: reading %s: %v", filepath.Base(at), first, err)
		}
		if opens != closes {
			t.Errorf("%s: after a member read the file is open %d times", filepath.Base(at), opens-closes)
		}
	}
}
