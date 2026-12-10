package edif

import (
	"fmt"
	"io"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/sexpr"
)

// A schematic read builds each page into its sheet as the parse closes the page, and the page never
// joins the tree (agni issue 2338). The whole tree of a large export held every page at once, and
// every sheet with it.
//
// A page needs things the file may give after it. The read settles some of them at the end, since
// the sheet keeps what they change. A placement's view, cell and library names resolve through the
// file's last name for each, and the design's viewMap gives back-annotated designators. Two things
// change what a page builds, so a page is built only when both are known as it closes: every cell
// and library its instances reference, which decides a title-block border, and every figureGroup
// height its instance displays inherit. EDIF normally declares its libraries before the design
// library, so its pages are built as they close. A page that comes first stays in the tree, and the
// read builds it at the end, as the whole-tree read does.
//
// The end of the read checks each guess a built page rested on. A later library can rename a cell
// a page already used, or a view can draw a symbol that takes the annotations of a page in it. When
// a guess is wrong, ReadSchematic reads the file again as one tree. So no file reads differently.

// pageReadStats counts how a read built its pages, for a test.
type pageReadStats struct {
	built, kept int  // pages built as they closed, and pages left in the tree
	reread      bool // a guess failed and the file was read again as one tree
}

// observePageRead hears each read's counts. Only a test sets it.
var observePageRead func(pageReadStats)

// pageSlot is one page in file order. built is a page built as it closed, and contents is the list
// that held it. kept is a page left in the tree, which the end of the read builds along with any
// page inside it.
type pageSlot struct {
	built    *builtPage
	contents *node
	kept     *node
}

// pageReader holds what a read knows while the parse runs.
type pageReader struct {
	src   string
	names refNames         // the names of the cells, libraries and views closed so far
	fgh   map[string]int64 // the figureGroup heights closed so far
	slots []pageSlot
	stats pageReadStats

	// The guesses the end of the read checks.
	usedHeights    map[string]int64 // each figureGroup height a built page inherited
	titleBlocks    map[instRefs]bool
	pagesWithNotes map[*node]bool // views holding a built page that has an annotation
	wrong          bool           // a guess already failed
}

// readSchematicPages reads a schematic, building each page as it closes. It reports false when a
// guess failed, and ReadSchematic then reads the file again as one tree.
func readSchematicPages(r io.Reader, src string) (*geom.SchematicGeometry, bool, error) {
	pr := &pageReader{
		src:            src,
		names:          newRefNames(),
		fgh:            map[string]int64{},
		usedHeights:    map[string]int64{},
		titleBlocks:    map[instRefs]bool{},
		pagesWithNotes: map[*node]bool{},
	}
	root, err := sexpr.ParseWith(r, sexpr.EDIFStrings, sexpr.Skips{
		Take:     []string{"page", "cell", "library", "figureGroup"},
		TakeFold: true,
		Took:     pr.took,
	})
	if err != nil {
		return nil, false, err
	}
	canonicalize(root)
	ver := edifVersion(root)
	if len(ver) > 0 && ver[0] != "2" {
		return nil, false, fmt.Errorf("edif: unsupported version %s (schematic reader supports 2.0.0)", strings.Join(ver, "."))
	}
	g, ok := pr.finish(root)
	pr.stats.reread = !ok
	if observePageRead != nil {
		observePageRead(pr.stats)
	}
	return g, ok, nil
}

// took hears each page, cell, library and figureGroup as it closes, and says whether it stays in the
// tree. Only a built page leaves.
func (pr *pageReader) took(n *node, path []sexpr.Open) bool {
	head := n.Head()
	switch {
	case strings.EqualFold(head, "page"):
		return pr.page(n, path)
	case strings.EqualFold(head, "figureGroup"):
		canonicalize(n)
		addFigureGroup(pr.fgh, n)
	case strings.EqualFold(head, "cell"):
		// readLibraries reads only a cell directly inside a library.
		if len(path) > 0 && strings.EqualFold(path[len(path)-1].Head(), "library") {
			canonicalize(n)
			pr.names.addCell(n)
		}
	case strings.EqualFold(head, "library"):
		if name := n.Arg(1); name != nil {
			canonicalize(name)
		}
		pr.names.addLibrary(n.Arg(1))
	}
	return true
}

// page builds a page that just closed into its sheet, when it can, and reports whether the page
// stays in the tree.
func (pr *pageReader) page(p *node, path []sexpr.Open) bool {
	for _, o := range path {
		if strings.EqualFold(o.Head(), "page") {
			return true // the enclosing page stays too, and its slot builds this one
		}
	}
	keep := func() bool {
		pr.slots = append(pr.slots, pageSlot{kept: p})
		pr.stats.kept++
		return true
	}
	// Leaving the page out shifts its later siblings, which only a contents list never reads by
	// position.
	if len(path) < 2 || !strings.EqualFold(path[len(path)-1].Head(), "contents") {
		return keep()
	}
	canonicalize(p)
	inside, ok := scanPage(p)
	if !ok {
		return keep()
	}
	for _, g := range inside.heights {
		if _, known := pr.fgh[g]; !known {
			return keep()
		}
	}
	// The library and cell holding the page have not closed yet, but their names are read. A
	// hierarchical block's instance can reference the cell its own page sits in.
	for i, o := range path {
		if len(o.Kids) < 2 {
			continue
		}
		switch {
		case strings.EqualFold(o.Head(), "library"):
			canonicalize(o.Kids[1])
			pr.names.addLibrary(o.Kids[1])
		case strings.EqualFold(o.Head(), "cell") && i > 0 && strings.EqualFold(path[i-1].Head(), "library"):
			canonicalize(o.Kids[1])
			pr.names.addCellName(o.Kids[1])
		}
	}
	for _, r := range inside.refs {
		if r.hasCell && !known(pr.names.cells, r.cell) || r.hasLib && !known(pr.names.libs, r.lib) {
			return keep()
		}
	}

	bp := buildPage(p, pr.src, pr.names, pr.fgh)
	for _, g := range inside.heights {
		pr.usedHeights[g] = pr.fgh[g]
	}
	for _, in := range bp.insts {
		pr.guessTitleBlock(in.refs, in.pl == nil)
	}
	if inside.notes {
		for _, o := range path {
			if strings.EqualFold(o.Head(), "view") {
				pr.pagesWithNotes[o.List] = true
			}
		}
	}
	pr.slots = append(pr.slots, pageSlot{built: bp, contents: path[len(path)-1].List})
	pr.stats.built++
	return false
}

func known(m map[string]string, k string) bool {
	_, ok := m[k]
	return ok
}

// guessTitleBlock records that a built page took an instance referencing r for a title-block border,
// or not.
func (pr *pageReader) guessTitleBlock(r instRefs, border bool) {
	if was, seen := pr.titleBlocks[r]; seen && was != border {
		pr.wrong = true
	}
	pr.titleBlocks[r] = border
}

// pageContents is what a page holds that decides whether it can be built as it closes.
type pageContents struct {
	refs    []instRefs // each instance's references
	heights []string   // the figureGroups an instance display may inherit a height from
	notes   bool       // the page holds an annotation, which a symbol in its view would take
}

// notInPage names the lists the end of the read looks for across the whole tree. A page holding one
// stays in the tree, so the end of the read finds it.
var notInPage = map[string]bool{
	"page": true, "library": true, "cell": true, "view": true, "design": true, "symbol": true,
	"figureGroup": true, "scale": true, "written": true, "edifVersion": true,
}

// scanPage reads what a canonicalized page holds. It reports false when the page holds a list that
// notInPage names.
func scanPage(p *node) (pageContents, bool) {
	var c pageContents
	ok := true
	var walk func(n *node, inInstance bool)
	walk = func(n *node, inInstance bool) {
		if !ok || !n.IsList {
			return
		}
		h := n.Head()
		if n != p && notInPage[h] {
			ok = false
			return
		}
		switch h {
		case "annotate":
			c.notes = true
		case "instance":
			c.refs = append(c.refs, refsOf(n))
			inInstance = true
		case "display":
			if inInstance && !ownHeight(n) {
				if g := displayGroup(n); g != "" {
					c.heights = append(c.heights, g)
				}
			}
		}
		for _, k := range n.Kids {
			walk(k, inInstance)
		}
	}
	walk(p, false)
	return c, ok
}

// ownHeight reports whether a display states its own text height, as displayHeight reads it.
func ownHeight(d *node) bool {
	th := findFirst(d, "textHeight")
	return th != nil && glyphHeight(parseInt(atom(th.Arg(1)))) > 0
}

// finish builds the geometry once the parse is done. It checks every guess a built page rested on,
// and reports false when one failed.
func (pr *pageReader) finish(root *node) (*geom.SchematicGeometry, bool) {
	if pr.wrong {
		return nil, false
	}
	g := geomHeader(root, pr.src)
	fgh := figureGroupHeights(root)
	for name, h := range pr.usedHeights {
		if fgh[name] != h {
			return nil, false
		}
	}
	names, symbols, missed := readLibraries(root, pr.src, fgh, pr.pagesWithNotes)
	if missed {
		return nil, false
	}
	for r, border := range pr.titleBlocks {
		if isTitleBlockCell(refsCellLib(r, names.cells, names.libs)) != border {
			return nil, false
		}
	}
	g.Symbols = symbols

	owned := contentsOwners(root)
	keptOwners := pageOwners(root)
	var pages []*builtPage
	for _, s := range pr.slots {
		if s.built != nil {
			if o, ok := owned[s.contents]; ok {
				s.built.owner = &o
			}
			pages = append(pages, s.built)
			continue
		}
		var kept []*node
		collect(s.kept, "page", &kept)
		for _, p := range kept {
			bp := buildPage(p, pr.src, names, fgh)
			if o, ok := keptOwners[p]; ok {
				bp.owner = &o
			}
			pages = append(pages, bp)
		}
	}
	addSheets(g, pages, names, backAnnotatedRefDes(root))
	return g, true
}
