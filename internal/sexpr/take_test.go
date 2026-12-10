package sexpr

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

// takeLog parses src under s with Took logging each list it hears, as "<list> @ <path>". The path
// names each open ancestor by its head and the atoms read after it so far. keep decides which lists
// stay in their parent.
func takeLog(t *testing.T, src string, s Skips, keep func(n *Node) bool) (*Node, []string) {
	t.Helper()
	var log []string
	s.Took = func(n *Node, path []Open) bool {
		var p []string
		for _, o := range path {
			e := o.Head()
			for _, k := range o.Kids[1:] {
				if !k.IsList {
					e += " " + k.Atom
				}
			}
			p = append(p, e)
		}
		log = append(log, show(n)+" @ "+strings.Join(p, " / "))
		return keep(n)
	}
	n, err := ParseWith(strings.NewReader(src), KiCadStrings, s)
	if err != nil {
		t.Fatal(err)
	}
	return n, log
}

// show writes a node back as an s-expression.
func show(n *Node) string {
	if n == nil {
		return "<nil>"
	}
	if !n.IsList {
		if n.Quoted {
			return fmt.Sprintf("%q", n.Atom)
		}
		return n.Atom
	}
	var parts []string
	for _, k := range n.Kids {
		parts = append(parts, show(k))
	}
	return "(" + strings.Join(parts, " ") + ")"
}

func never(*Node) bool { return false }

// TestTookHearsEachNamedListAsItClosesWithItsAncestors holds Took to every list Take names, in the
// order the lists close, each with the path of lists still open around it (agni issue 2338).
func TestTookHearsEachNamedListAsItClosesWithItsAncestors(t *testing.T) {
	src := `(lib L1 (cell C1 (view V1 (contents (page P1 (x 1)) (page P2)))) (page P3))`
	root, log := takeLog(t, src, Skips{Take: []string{"page"}}, never)
	want := []string{
		"(page P1 (x 1)) @ lib L1 / cell C1 / view V1 / contents",
		"(page P2) @ lib L1 / cell C1 / view V1 / contents",
		"(page P3) @ lib L1",
	}
	if strings.Join(log, "\n") != strings.Join(want, "\n") {
		t.Errorf("Took heard\n%s\nwant\n%s", strings.Join(log, "\n"), strings.Join(want, "\n"))
	}
	if got := show(root); got != "(lib L1 (cell C1 (view V1 (contents))))" {
		t.Errorf("tree %s, want every page left out", got)
	}
}

// TestTookKeepsTheListsItReturnsTrueFor holds the parse to keeping a taken list in its parent, in its
// place, when Took says to.
func TestTookKeepsTheListsItReturnsTrueFor(t *testing.T) {
	root, log := takeLog(t, `(a (item 1) (b 2) (item 2) (item 3))`, Skips{Take: []string{"item"}},
		func(n *Node) bool { return n.Arg(1).Text() == "2" })
	if len(log) != 3 {
		t.Errorf("Took heard %d lists, want 3", len(log))
	}
	if got := show(root); got != "(a (b 2) (item 2))" {
		t.Errorf("tree %s, want (a (b 2) (item 2))", got)
	}
}

// TestTookPathGivesAnAncestorsChildrenSoFar holds an ancestor's Kids to what precedes the taken list,
// lists included, so a reader can read an enclosing list's name.
func TestTookPathGivesAnAncestorsChildrenSoFar(t *testing.T) {
	var got []string
	s := Skips{Take: []string{"page"}, Took: func(n *Node, path []Open) bool {
		for _, o := range path {
			got = append(got, fmt.Sprintf("%s:%d", o.Head(), len(o.Kids)))
		}
		cell := path[1]
		got = append(got, show(cell.Kids[1]))
		if cell.List.Kids != nil {
			got = append(got, "cell closed early")
		}
		return true
	}}
	root, err := ParseWith(strings.NewReader(`(lib (cell (rename C1 "Cell 1") (view V) (page P) (after))) `), EDIFStrings, s)
	if err != nil {
		t.Fatal(err)
	}
	want := `lib:1 cell:3 (rename C1 "Cell 1")`
	if strings.Join(got, " ") != want {
		t.Errorf("path %q, want %q", strings.Join(got, " "), want)
	}
	if show(root) != `(lib (cell (rename C1 "Cell 1") (view V) (page P) (after)))` {
		t.Errorf("tree %s, want it whole", show(root))
	}
}

// TestTakenListsNestHearsTheInnerFirst holds a taken list inside another taken list to closing first,
// with the outer list on its path, and to being gone from the outer list when Took drops it.
func TestTakenListsNestHearsTheInnerFirst(t *testing.T) {
	_, log := takeLog(t, `(a (item 1 (item 2)))`, Skips{Take: []string{"item"}}, never)
	want := []string{"(item 2) @ a / item 1", "(item 1) @ a"}
	if strings.Join(log, "|") != strings.Join(want, "|") {
		t.Errorf("Took heard %q, want %q", log, want)
	}
}

// TestTakeFoldMatchesAHeadInAnyCase holds TakeFold to EDIF's case-blind keywords, and a parse without
// it to the exact head.
func TestTakeFoldMatchesAHeadInAnyCase(t *testing.T) {
	src := `(root (Page 1) (PAGE 2) (page 3) (pager 4))`
	_, folded := takeLog(t, src, Skips{Take: []string{"page"}, TakeFold: true}, never)
	if len(folded) != 3 {
		t.Errorf("TakeFold heard %q, want the three pages", folded)
	}
	_, exact := takeLog(t, src, Skips{Take: []string{"page"}}, never)
	if len(exact) != 1 || !strings.HasPrefix(exact[0], "(page 3)") {
		t.Errorf("an exact Take heard %q, want (page 3) alone", exact)
	}
}

// TestTookHearsNothingInsideASkippedList holds a skipped list to never being parsed, so a taken list
// inside one is never handed over, and a list both skipped and taken is skipped.
func TestTookHearsNothingInsideASkippedList(t *testing.T) {
	src := `(a (zone (item 1)) (item 2) (g (layer User.1) (item 3)) (g (layer F.Cu) (item 4)) (skipme (x)))`
	s := Skips{
		Heads: []string{"zone", "skipme"},
		When:  []SkipWhen{{Head: "g", Child: "layer", Drop: func(v string) bool { return strings.HasPrefix(v, "User.") }}},
		Take:  []string{"item", "skipme"},
	}
	root, log := takeLog(t, src, s, never)
	want := []string{"(item 2) @ a", "(item 4) @ a / g"}
	if strings.Join(log, "|") != strings.Join(want, "|") {
		t.Errorf("Took heard %q, want %q", log, want)
	}
	if got := show(root); got != "(a (g (layer F.Cu)))" {
		t.Errorf("tree %s, want (a (g (layer F.Cu)))", got)
	}
}

// TestTookHearsAListInsideAnImplicitList holds an implicit list to the same rules as a written one,
// as an ancestor on the path.
func TestTookHearsAListInsideAnImplicitList(t *testing.T) {
	s := Skips{Implicit: []string{"teardrops"}, Take: []string{"item"}}
	root, log := takeLog(t, `(pad (teardrops (best 1) filter_ratio (item 1)) (enabled yes)))`, s, never)
	if want := "(item 1) @ pad / teardrops / filter_ratio"; len(log) != 1 || log[0] != want {
		t.Errorf("Took heard %q, want %q", log, want)
	}
	if got := show(root); got != "(pad (teardrops (best 1) (filter_ratio) (enabled yes)))" {
		t.Errorf("tree %s", got)
	}
}

// takeInputs exercise Take through refills: a taken list longer than a chunk, strings with
// parentheses in a taken list, a taken list in a skipped one, and an unclosed taken list.
var takeInputs = []string{
	`(a (item "x)(" 1) (b (item 2 (c "(")) (skip (item 3))) (item` + strings.Repeat(` (xy 1 2)`, 300) + `))`,
	`(lib (cell C (view V (contents (item P` + strings.Repeat(` (pt 3 4)`, 200) + `) (item Q)))))`,
	`(a (item 1 (item 2 (item 3))) (g (layer "User.1") (item 4)) (g (layer F.Cu) (item 5)))`,
	`(a (item 1 (b 2)`,
}

// TestTakeReadsAlikeThroughEveryReaderAndChunk holds Took's calls and the tree left behind to one
// answer however the input arrives, with a refill landing inside every token.
func TestTakeReadsAlikeThroughEveryReaderAndChunk(t *testing.T) {
	type result struct {
		tree, err string
		log       []string
	}
	parse := func(src string, in int) result {
		var res result
		s := Skips{
			Heads: []string{"skip"},
			When:  []SkipWhen{{Head: "g", Child: "layer", Drop: func(v string) bool { return strings.HasPrefix(v, "User.") }}},
			Take:  []string{"item"},
			Took: func(n *Node, path []Open) bool {
				var p []string
				for _, o := range path {
					p = append(p, o.Head())
				}
				res.log = append(res.log, show(n)+" @ "+strings.Join(p, "/"))
				return n.Arg(1).Text() == "Q"
			},
		}
		n, err := ParseWith(inputReaders[in].open([]byte(src)), EDIFStrings, s)
		if err != nil {
			res.err = err.Error()
		}
		res.tree = show(n)
		return res
	}
	compared := 0
	for _, src := range takeInputs {
		want := parse(src, 0)
		if want.err == "" && len(want.log) == 0 {
			t.Fatalf("%q: Took heard nothing", src)
		}
		for _, size := range []int{1, 2, 3, 7, 64, chunkSize} {
			withChunk(size, func() {
				for in := range inputReaders {
					got := parse(src, in)
					compared++
					if got.tree != want.tree || got.err != want.err || strings.Join(got.log, "|") != strings.Join(want.log, "|") {
						t.Errorf("chunk %d, %s, %q: got %+v, want %+v", size, inputReaders[in].name, src, got, want)
					}
				}
			})
		}
	}
	if want := len(takeInputs) * 6 * len(inputReaders); compared != want {
		t.Fatalf("compared %d parses, want %d", compared, want)
	}
}

// TestADroppedListIsCleared holds a list Took drops to holding nothing once the call returns, and the
// atoms it shared with the tree to reading as before.
func TestADroppedListIsCleared(t *testing.T) {
	var dropped *Node
	s := Skips{Take: []string{"item"}, Took: func(n *Node, _ []Open) bool {
		dropped = n
		return false
	}}
	root, err := ParseWith(strings.NewReader(`(a (item x (b x)) (c x))`), KiCadStrings, s)
	if err != nil {
		t.Fatal(err)
	}
	if dropped == nil || dropped.Kids != nil {
		t.Errorf("the dropped list holds %v, want nothing", dropped)
	}
	if got := show(root); got != "(a (c x))" {
		t.Errorf("tree %s, want (a (c x))", got)
	}
}

// TestDroppedListsAreFreed holds the parse to letting the memory of the lists Took drops go while it
// runs (agni issue 2338). Lists come from shared slabs, and the collector keeps a whole slab while
// anything points into it. The parse keeps every atom until it ends, and every item here has names
// of its own, as an EDIF page's instances do. The test reads the live heap as the last list closes.
func TestDroppedListsAreFreed(t *testing.T) {
	var b strings.Builder
	b.WriteString("(design (library (cell part))")
	for i := range 4000 {
		fmt.Fprintf(&b, ` (item I%d (pt 1 2) (net N%d (pt 3 4) (pt 5 6)) (field (display (origin (pt 7 8)) (justify left)))`+
			` (property (value (string "10K" (display (origin (pt 9 9))))) (visible (false))))`, i, i)
	}
	b.WriteString(" (end))")
	src := b.String()
	live := func(keep bool) uint64 {
		runtime.GC()
		var before, at runtime.MemStats
		runtime.ReadMemStats(&before)
		took := func(n *Node, _ []Open) bool {
			if n.Head() == "end" {
				runtime.GC()
				runtime.ReadMemStats(&at)
				return true
			}
			return keep
		}
		if _, err := ParseWith(strings.NewReader(src), KiCadStrings, Skips{Take: []string{"item", "end"}, Took: took}); err != nil {
			t.Fatal(err)
		}
		return at.HeapAlloc - min(at.HeapAlloc, before.HeapAlloc)
	}
	kept, dropped := live(true), live(false)
	t.Logf("live as the parse ends: %d bytes with every item kept, %d with every item dropped", kept, dropped)
	if dropped*3 > kept {
		t.Errorf("the parse holds %d bytes with every item dropped and %d with every item kept, want under a third", dropped, kept)
	}
}

// TestDistinctAtomsInDroppedListsAreFreed parses items that each write coordinates no other item
// writes, and drops every item (agni issue 2338). The parse shares each distinct atom through a
// table, and the table must not keep every dropped item's atoms until the parse ends.
func TestDistinctAtomsInDroppedListsAreFreed(t *testing.T) {
	var b strings.Builder
	b.WriteString("(board")
	const items = 60000
	for i := range items {
		fmt.Fprintf(&b, ` (seg (start %d.125 %d.25) (end %d.5 %d.75) (width 0.2))`, i, i+1, i+2, i+3)
	}
	b.WriteString(" (done))")
	src := b.String()
	runtime.GC()
	var before, at runtime.MemStats
	runtime.ReadMemStats(&before)
	took := func(n *Node, _ []Open) bool {
		if n.Head() == "done" {
			runtime.GC()
			runtime.ReadMemStats(&at)
			return true
		}
		return false
	}
	if _, err := ParseWith(strings.NewReader(src), KiCadStrings, Skips{Take: []string{"seg", "done"}, Took: took}); err != nil {
		t.Fatal(err)
	}
	held := at.HeapAlloc - min(at.HeapAlloc, before.HeapAlloc)
	t.Logf("live as the parse ends, every item dropped: %d bytes for %d distinct atoms", held, 4*items)
	if held > 4<<20 {
		t.Errorf("the parse holds %d bytes with every item dropped, want under 4 MiB", held)
	}
}
