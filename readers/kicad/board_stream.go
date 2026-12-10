package kicad

import (
	"fmt"
	"io"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/sexpr"
)

// boardItemHeads are the top-level lists boardBuild converts, which a board read takes as each one
// closes (agni issue 2338). layers and setup are taken too, and stay in the tree: the first item
// needs both. Each row of the net table is read into a map and leaves the tree.
var boardItemHeads = []string{
	"footprint", "segment", "arc", "via", "zone", "gr_text",
	"gr_line", "gr_arc", "gr_circle", "gr_poly", "gr_rect",
	"layers", "setup", "net",
}

// readBoardWholeTree makes the board read parse the whole file before it converts any item. A test
// sets it to run a board test against both reads (agni issue 2338).
var readBoardWholeTree bool

// readBoard reads a board, converting each top-level item as its list closes, and then reads each
// item's models through open, when it is set. note adds the read note for settings KiCad 9.0 writes
// without their '(', which ReadBoardGeometryWithModels has never written.
//
// An item converts as it closes when the board's layer table and setup have closed before the first
// item, as KiCad writes them. A board that puts an item first is read as one tree, and its items
// convert at the end. Either way the board is the same.
func readBoard(r io.Reader, src string, open ModelOpener, note bool) (*geom.BoardGeometry, error) {
	s := &boardStream{src: src, nets: map[string]string{}}
	skips := sexpr.Skips{
		Heads: boardSkips, When: footprintGraphicSkips,
		Implicit: implicitHeads, Opened: func(string, string) { s.unopened++ },
	}
	if !readBoardWholeTree {
		skips.Take, skips.Took = boardItemHeads, s.took
	}
	root, err := sexpr.ParseWith(r, sexpr.KiCadStrings, skips)
	if err != nil {
		return nil, err
	}
	upgrade(root)
	if root.Head() != "kicad_pcb" {
		return nil, fmt.Errorf("kicad: not a .kicad_pcb file (root is %q)", root.Head())
	}
	var g *geom.BoardGeometry
	var models []footprintModels
	switch {
	case s.b != nil:
		g = s.b.g
		g.DesignRef = boardTitle(root)
		g.Stackup = boardStackup(root, s.tableNames)
		s.b.finish(s.nets)
		models = s.models
	case readBoardWholeTree:
		g = extractBoardGeometry(root, src)
	default:
		// The items stayed in the tree, and the net table's rows went into s.nets as they closed.
		g = boardGeometryWith(root, src, s.nets)
	}
	if s.b == nil {
		for _, fp := range root.Children("footprint") {
			models = append(models, footprintModelsOf(fp))
		}
	}
	if observeBoardRead != nil {
		observeBoardRead(s.built)
	}
	if note && s.unopened > 0 {
		g.ReadNotes = append(g.ReadNotes, &geom.ReadNote{
			File: src, Field: "teardrops", Value: fmt.Sprint(s.unopened),
			Reason: "settings written without their '(', as KiCad 9.0 writes filter_ratio, read as KiCad reads them",
		})
	}
	if open != nil {
		modelHeights(models, g, open)
	}
	return g, nil
}

// observeBoardRead hears how many items each board read converted as their lists closed. Only a
// test sets it.
var observeBoardRead func(built int)

// boardStream is what a board read knows while the parse runs.
type boardStream struct {
	src           string
	unopened      int
	layers, setup *node
	decided       bool
	b             *boardBuild // set at the first item, when it converts as it closes
	tableNames    map[string]bool
	nets          map[string]string // the net table, by number, as boardNetNames reads it
	models        []footprintModels
	built         int
}

// took hears each item, layer table and setup as it closes, and says whether it stays in the tree.
// A converted item leaves, and the item functions keep no part of it, since the parse clears a list
// it drops.
func (s *boardStream) took(n *node, path []sexpr.Open) bool {
	if len(path) != 1 || path[0].Head() != "kicad_pcb" {
		return true // an arc inside a zone's outline, say
	}
	head := n.Head()
	switch head {
	case "net":
		// A row of the net table. Like boardNetNames, a later row for a number replaces an earlier
		// one.
		s.nets[atomOf(n.Arg(1))] = atomOf(n.Arg(2))
		return false
	case "layers":
		if s.layers == nil {
			s.layers = n
		}
		return true
	case "setup":
		if s.setup == nil {
			s.setup = n
		}
		return true
	}
	if !s.decided {
		s.decided = true
		if s.layers != nil && s.setup != nil {
			var g *geom.BoardGeometry
			g, s.tableNames = boardHeader(s.src, s.layers)
			s.b = newBoardBuild(g, s.src, s.setup)
		}
	}
	if s.b == nil {
		return true
	}
	if head == "footprint" {
		upgradeFootprintText(n)
		s.models = append(s.models, footprintModelsOf(n))
	}
	s.b.item(n)
	s.built++
	return false
}
