package sexpr

import (
	"bytes"
	"io"
	"runtime"
	"strings"
	"testing"
)

// allocated is how many bytes parsing r allocates. The input is one list the parse skips, so the
// tree is a few nodes and any copy of the input dominates.
func allocated(t *testing.T, r io.Reader) uint64 {
	t.Helper()
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	if _, err := ParseSkipping(r, KiCadStrings, "skip"); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// Neither a lent input nor a plain reader is copied whole (agni issues 2132, 2253). A lent input is
// tokenized in place, and a plain reader is read a chunk at a time.
func TestALentInputIsTokenizedInPlace(t *testing.T) {
	src := []byte("(root (skip " + strings.Repeat("x ", 2<<20) + "))")
	size := uint64(len(src))
	withChunk(len(src), func() {
		if got := allocated(t, bytes.NewReader(src)); got < size {
			t.Fatalf("a plain reader read in one chunk allocated %d bytes for a %d-byte input, want a copy at least its size, or the measure shows nothing", got, size)
		}
	})
	if got := allocated(t, bytes.NewReader(src)); got > size/8 {
		t.Errorf("a plain reader allocated %d bytes for a %d-byte input, want no copy of it", got, size)
	}
	if got := allocated(t, Borrow(src)); got > size/8 {
		t.Errorf("a lent input allocated %d bytes for a %d-byte input, want no copy of it", got, size)
	}
}

func TestTheTreeKeepsNoPartOfALentInput(t *testing.T) {
	src := []byte(`(kicad_sch (label "VPP") (wire x))`)
	n, err := Parse(Borrow(src), KiCadStrings)
	if err != nil {
		t.Fatal(err)
	}
	for i := range src {
		src[i] = 'Z'
	}
	if n.Head() != "kicad_sch" || n.Child("label").Arg(1).Text() != "VPP" || n.Child("wire").Arg(1).Text() != "x" {
		t.Errorf("writing over the lent bytes after the parse changed the tree: head %q, label %q, wire %q",
			n.Head(), n.Child("label").Arg(1).Text(), n.Child("wire").Arg(1).Text())
	}
}
