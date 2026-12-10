package kicad

import (
	"fmt"

	"github.com/panyam/agni/internal/sexpr"
)

// sheetTrees opens and parses each sheet file of one hierarchy read once. Before it, the bus-alias
// pass, the net solve and the walk each opened and parsed every sheet themselves, and a sheet placed
// twice was parsed once per placement. Jetson's open tokenized every sheet six times (agni 2131).
//
// Every pass only reads the trees. upgrade writes into a tree, and it runs once, at the parse.
type sheetTrees struct {
	opener func(string) ([]byte, error)
	files  map[string]opened
	trees  map[string]parsed
	// skip names the lists every parse leaves out, wherever they sit. A read that never looks at a
	// list's contents sets it, so the tree never holds them (agni issue 2349).
	skip []string
}

type opened struct {
	b   []byte
	err error
}

type parsed struct {
	n   *node
	err error
}

// newSheetTrees reads sheets through open. A nil open reads the root sheet alone, since every other
// sheet fails to open.
func newSheetTrees(open func(string) ([]byte, error)) *sheetTrees {
	if open == nil {
		open = func(string) ([]byte, error) { return nil, fmt.Errorf("no sub-sheet opener") }
	}
	return &sheetTrees{opener: open, files: map[string]opened{}, trees: map[string]parsed{}}
}

// open returns the file's bytes, read on the first call. An error is kept as well, so a missing
// sheet is asked for once. Once parse has read a sheet, open returns no bytes for it, and parse
// returns its tree.
func (s *sheetTrees) open(name string) ([]byte, error) {
	if o, ok := s.files[name]; ok {
		return o.b, o.err
	}
	b, err := s.opener(name)
	s.files[name] = opened{b, err}
	return b, err
}

// parse returns the tree of the file name, whose bytes are content, parsed on the first call. The
// root sheet's content comes from the caller, and every other sheet's from open.
func (s *sheetTrees) parse(name string, content []byte) (*node, error) {
	if p, ok := s.trees[name]; ok {
		return p.n, p.err
	}
	var n *node
	var err error
	if len(s.skip) > 0 {
		n, err = sexpr.ParseSkipping(sexpr.Borrow(content), sexpr.KiCadStrings, s.skip...)
		if err == nil {
			upgrade(n)
		}
	} else {
		n, err = parse(sexpr.Borrow(content))
	}
	s.trees[name] = parsed{n, err}
	// The tree keeps no part of the bytes, since the parse clones every atom, and a later parse of
	// this sheet returns the tree. So the bytes go, and a later open returns none (agni issue 2349).
	if o, ok := s.files[name]; ok && o.err == nil {
		s.files[name] = opened{}
	}
	return n, err
}
