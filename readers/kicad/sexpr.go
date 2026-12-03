// Package kicad reads KiCad s-expression files (.kicad_pcb, .kicad_sch) into the neutral IR
// (agni.v1.ir). Readers take an io.Reader and record the file name only as provenance, never opening
// files themselves (CONSTRAINTS C1).
//
// Parsing goes through internal/sexpr in its KiCad string dialect (backslash escapes, newlines kept).
package kicad

import (
	"io"

	"github.com/panyam/agni/internal/sexpr"
)

// node is a local alias for sexpr.Node, walked via Head/Arg/Child/Children.
type node = sexpr.Node

// parse reads one top-level s-expression from r in the KiCad string dialect (backslash escapes,
// literal newlines kept), with older KiCad spellings respelled (upgrade).
func parse(r io.Reader) (*node, error) {
	root, err := sexpr.Parse(r, sexpr.KiCadStrings)
	if err == nil {
		upgrade(root)
	}
	return root, err
}

// boardSkips lists the board subtrees that no reader of a .kicad_pcb reads. A zone's fill is the
// copper KiCad last computed for it. The board reads keep only the zone's authored outline, so the
// parse leaves out the fill points, about a fifth of a large board's atoms (agni issue 946). The
// census parses without skipping, and classifies filled_polygon as a known drop.
var boardSkips = []string{"filled_polygon"}

// footprintGraphicSkips leaves out a footprint graphic on a layer that footprintLayerDrawn refuses.
// boardGraphics drops such a graphic anyway. Deciding it while parsing means those lines are never
// built. On the Jetson seed they are most of an 85 MB board, and building them set a browser worker's
// peak memory for the visit (agni issue 1005). boardGraphics still filters, so the two cannot disagree.
var footprintGraphicSkips = func() []sexpr.SkipWhen {
	var out []sexpr.SkipWhen
	for _, base := range graphicHeads {
		out = append(out, sexpr.SkipWhen{
			Head: "fp_" + base, Child: "layer",
			Drop: func(layer string) bool { return !footprintLayerDrawn(layer) },
		})
	}
	return out
}()

// implicitHeads lists the board lists whose settings KiCad reads without their '('. KiCad 9.0 writes
// every pad's teardrops as (curved_edges no)filter_ratio 0.9), and KiCad reads the file, so the parse
// reads filter_ratio as a list the next ')' closes (agni issue 681).
var implicitHeads = []string{"teardrops"}

// parseBoard parses a .kicad_pcb, leaving out boardSkips and footprintGraphicSkips. unopened counts
// the settings the parse read without their '(' (implicitHeads).
func parseBoard(r io.Reader) (root *node, unopened int, err error) {
	root, err = sexpr.ParseWith(r, sexpr.KiCadStrings, sexpr.Skips{
		Heads: boardSkips, When: footprintGraphicSkips,
		Implicit: implicitHeads, Opened: func(string, string) { unopened++ },
	})
	if err == nil {
		upgrade(root)
	}
	return root, unopened, err
}

// atomOf returns the text of an atom node, or "" for a list or nil.
func atomOf(n *node) string { return n.Text() }
