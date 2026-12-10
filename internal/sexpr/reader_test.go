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

func TestEveryReaderParsesTheEdgeInputsAlike(t *testing.T) {
	for _, src := range append(append([]string{}, edgeInputs...), skipInputs...) {
		for _, mode := range []StringMode{KiCadStrings, EDIFStrings} {
			if diff := sameEveryWay([]byte(src), mode); diff != "" {
				t.Errorf("%q (mode %d): %s", src, mode, diff)
			}
		}
	}
}

func TestEveryReaderParsesTheFixturesAlike(t *testing.T) {
	eachFixture(t, func(rel string, src []byte) {
		if diff := sameEveryWay(src, sexprExts[strings.ToLower(rel[strings.LastIndex(rel, "."):])]); diff != "" {
			t.Errorf("%s: %s", rel, diff)
		}
	})
}
