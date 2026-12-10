package sexpr

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

// inputReaders are the ways a parse is handed its input. A lent input is parsed in place. A sized
// reader says how long it is, and an unsized one hands over a byte per Read and says nothing.
var inputReaders = []struct {
	name string
	open func([]byte) io.Reader
}{
	{"lent", Borrow},
	{"sized", func(b []byte) io.Reader { return bytes.NewReader(b) }},
	{"unsized", func(b []byte) io.Reader { return iotest.OneByteReader(bytes.NewReader(b)) }},
}

// skipsUnderTest leaves lists out by head and by a child's value, and opens implicit lists, as the
// KiCad board read does. It logs every value Drop is asked about and every list Opened hears, so a
// parse can be held to the same calls in the same order.
func skipsUnderTest(log *[]string) Skips {
	return Skips{
		Heads: []string{"filled_polygon", "skip"},
		When: []SkipWhen{
			{Head: "g", Child: "layer", Drop: func(v string) bool {
				*log = append(*log, "drop? "+v)
				return strings.HasPrefix(v, "User.")
			}},
			{Head: "fp_line", Child: "layer", Drop: func(v string) bool {
				*log = append(*log, "drop? "+v)
				return v == "Dwgs.User"
			}},
		},
		Implicit: []string{"teardrops"},
		Opened:   func(parent, keyword string) { *log = append(*log, "opened "+parent+"/"+keyword) },
	}
}

// skipInputs exercise the skip rules: lists dropped and kept by a child's value, quoted values, a
// nested child that does not count, a parenthesis inside a skipped string, and a bare keyword.
var skipInputs = []string{
	`(fp (g (start 0 0) (layer "User.9") (s "a) (")) (g (layer F.SilkS)) (g (start 1 1))
		(g (inner (layer User.9))) (h (layer User.9)))`,
	`(pcb (pad 1 (teardrops (best_length_ratio 0.5) (curved_edges no)filter_ratio 0.9)
		(enabled yes)) (net 1)) (fp_text reference "R1" (at 0 0) hide (effects)))`,
	`(a (skip (x "))(") y) (filled_polygon (pts (xy 1 2))) (b))`,
	`(a (fp_line (start 0 0) (end 1 1) (layer "Dwgs.User")) (fp_line (layer F.Cu) (width 0.1)))`,
	`(a (g (layer`, `(a (skip (x "`, `(a (g (layer User.1)`,
	// A value or keyword read long before its list closes, so a buffered parse refills several times
	// between reading it and handing it to Drop or Opened.
	`(a (g (layer "User.5")` + strings.Repeat(` (xy 1 2)`, 300) + `) (g (layer F.Cu)` + strings.Repeat(` (xy 3 4)`, 300) + `))`,
	`(a (teardrops (best 1)filter_ratio` + strings.Repeat(` (xy 5 6)`, 300) + `) (b))`,
}

// sameEveryWay parses src through every input reader, plainly and under skipsUnderTest, and reports
// the first way that builds a different tree, fails differently or calls back differently from the
// lent parse.
func sameEveryWay(src []byte, mode StringMode) string {
	type result struct {
		n   *Node
		err error
		log []string
	}
	parse := func(r io.Reader, skips bool) result {
		var res result
		if skips {
			res.n, res.err = ParseWith(r, mode, skipsUnderTest(&res.log))
		} else {
			res.n, res.err = Parse(r, mode)
		}
		return res
	}
	for _, skips := range []bool{false, true} {
		want := parse(inputReaders[0].open(src), skips)
		for _, in := range inputReaders[1:] {
			got := parse(in.open(src), skips)
			what := fmt.Sprintf("%s, skips %v", in.name, skips)
			switch {
			case (got.err == nil) != (want.err == nil):
				return fmt.Sprintf("%s: error %v, want %v", what, got.err, want.err)
			case got.err != nil && got.err.Error() != want.err.Error():
				return fmt.Sprintf("%s: error %q, want %q", what, got.err, want.err)
			case strings.Join(got.log, "|") != strings.Join(want.log, "|"):
				return fmt.Sprintf("%s: calls %q, want %q", what, got.log, want.log)
			case got.err == nil:
				if d := sameTree(got.n, want.n, ""); d != "" {
					return fmt.Sprintf("%s: %s", what, d)
				}
			}
		}
	}
	return ""
}

// withChunk runs fn with a parse reading size bytes at a time, so a refill lands inside tokens.
func withChunk(size int, fn func()) {
	defer func(was int) { chunkSize = was }(chunkSize)
	chunkSize = size
	fn()
}

func TestEveryReaderParsesTheEdgeInputsAlike(t *testing.T) {
	for _, size := range []int{1, 2, 3, 7, 64, chunkSize} {
		withChunk(size, func() {
			for _, src := range append(append([]string{}, edgeInputs...), skipInputs...) {
				for _, mode := range []StringMode{KiCadStrings, EDIFStrings} {
					if diff := sameEveryWay([]byte(src), mode); diff != "" {
						t.Errorf("chunk %d, %q (mode %d): %s", size, src, mode, diff)
					}
					if diff := sameParse([]byte(src), mode); diff != "" {
						t.Errorf("chunk %d, %q (mode %d) against the reference: %s", size, src, mode, diff)
					}
				}
			}
		})
	}
}

func TestEveryReaderParsesTheFixturesAlike(t *testing.T) {
	for _, size := range []int{61, chunkSize} {
		withChunk(size, func() {
			eachFixture(t, func(rel string, src []byte) {
				if diff := sameEveryWay(src, sexprExts[strings.ToLower(rel[strings.LastIndex(rel, "."):])]); diff != "" {
					t.Errorf("chunk %d, %s: %s", size, rel, diff)
				}
			})
		})
	}
}

// FuzzEveryReaderParsesAlike searches for an input, a dialect and a chunk size that the lent and
// the buffered parses read differently.
func FuzzEveryReaderParsesAlike(f *testing.F) {
	for _, src := range append(append([]string{}, edgeInputs...), skipInputs...) {
		f.Add([]byte(src), false, uint8(1))
		f.Add([]byte(src), true, uint8(7))
	}
	f.Fuzz(func(t *testing.T, src []byte, edif bool, size uint8) {
		mode := KiCadStrings
		if edif {
			mode = EDIFStrings
		}
		withChunk(1+int(size%32), func() {
			if diff := sameEveryWay(src, mode); diff != "" {
				t.Errorf("chunk %d, %q (mode %d): %s", 1+int(size%32), src, mode, diff)
			}
		})
	})
}

// A parse of a reader that does not lend holds about a chunk of the input at a time, however large
// the input. A skipped list never stays in the buffer, and a list kept for a lookahead stays only
// while the lookahead runs (agni issue 2253).
func TestAPlainInputIsHeldAChunkAtATime(t *testing.T) {
	var b strings.Builder
	b.WriteString("(kicad_pcb (version 20240108)\n")
	for i := 0; i < 20000; i++ {
		fmt.Fprintf(&b, "  (footprint \"R%d\" (at %d 2) (fp_line (start 0 0) (end 1 1) (layer \"Dwgs.User\"))\n", i, i)
		fmt.Fprintf(&b, "    (fp_line (start 0 0) (end 1 1) (layer F.SilkS)) (property \"Value\" \"10k\"))\n")
	}
	b.WriteString("  (zone (filled_polygon (pts")
	for i := 0; i < 200000; i++ {
		fmt.Fprintf(&b, " (xy %d %d)", i, i)
	}
	b.WriteString(")))\n)\n")
	src := []byte(b.String())
	var log []string
	_, tok, err := parseWith(bytes.NewReader(src), KiCadStrings, skipsUnderTest(&log))
	if err != nil {
		t.Fatal(err)
	}
	if len(src) < 64*chunkSize {
		t.Fatalf("the input is %d bytes, too small to show a chunked parse against %d-byte chunks", len(src), chunkSize)
	}
	if tok.maxSrc > 2*chunkSize {
		t.Errorf("the parse held %d bytes of a %d-byte input at once, want at most two %d-byte chunks", tok.maxSrc, len(src), chunkSize)
	}
	if len(log) != 40000 {
		t.Errorf("Drop was asked %d times, want once per fp_line", len(log))
	}
}
