// Package edif parses EDIF 2.0.0 netlists into the agni IR.
//
// S-expression parsing uses the shared internal/sexpr package. One parser serves KiCad and EDIF,
// parameterized on the string dialect. EDIF uses the no-escape, drop-CR/LF mode, which rejoins a
// column-wrapped token (WS1-026). node is a local alias, so reader.go's many `*node` signatures and
// the `atom` accessor read unchanged.
package edif

import (
	"io"
	"strings"

	"github.com/panyam/agni/internal/sexpr"
)

// node is the shared s-expression node; the reader walks it via Head/Arg/Child/Children.
type node = sexpr.Node

// parse reads a full EDIF document in the EDIF string dialect (no escapes; CR/LF dropped). It then
// respells every keyword the reader looks up to the reader's own spelling.
func parse(r io.Reader) (*node, error) {
	root, err := sexpr.Parse(r, sexpr.EDIFStrings)
	if err != nil {
		return nil, err
	}
	canonicalize(root)
	return root, nil
}

// netlistSkips lists the EDIF lists the netlist read never reads. They hold a drawing's points and
// shapes, and where and how a display draws its text. The parse reads each to its close without
// building it, matching its head ignoring case (agni issue 2344). A figure and a display stay, since
// the read asks for their names. TestEveryEDIFNetlistReadsAsTheWholeTreeDoes holds the read to the
// whole tree's.
var netlistSkips = []string{
	"pointList", "path", "rectangle", "circle", "arc", "dot", "openShape", "polygon", "shape",
	"origin", "transform", "orientation", "justify", "figureGroupOverride", "visible", "textHeight",
	"boundingBox", "pageSize", "commentGraphics",
}

// parseNetlist reads one EDIF document for its netlist, leaving out netlistSkips.
func parseNetlist(r io.Reader) (*node, error) {
	root, err := sexpr.ParseWith(r, sexpr.EDIFStrings, sexpr.Skips{Heads: netlistSkips, HeadsFold: true})
	if err != nil {
		return nil, err
	}
	canonicalize(root)
	return root, nil
}

// collect appends every list in n's subtree whose Head is head.
func collect(n *node, head string, out *[]*node) {
	sexpr.Collect(n, head, out)
}

// keywords lists every EDIF keyword the reader uses to look a list up, in the reader's spelling.
// TestEveryLookedUpKeywordIsCanonicalized holds this list to the reader's source.
var keywords = []string{
	"annotate", "arc", "array", "author", "boolean", "boundingBox", "cell", "cellRef", "cellType", "circle",
	"commentGraphics", "connectLocation", "contents", "curve", "dataOrigin", "design", "designator", "direction",
	"display", "dot", "e", "edifVersion", "false", "figure", "figureGroup", "figureGroupOverride",
	"instance", "instanceBackAnnotate", "instanceRef", "integer", "interface", "justify", "keywordDisplay", "library",
	"libraryRef", "member", "name", "net", "openShape", "orientation", "origin", "page", "pageSize",
	"path", "pointList", "port", "portImplementation", "portInstance", "portRef", "program", "property", "pt",
	"rectangle", "rename", "scale", "scaleX", "scaleY", "string", "stringDisplay", "symbol",
	"textHeight", "transform", "true", "unit", "view", "viewMap", "viewRef", "visible", "written",
}

// canonical maps a keyword's lower-case form to the reader's spelling of it.
var canonical = func() map[string]string {
	m := make(map[string]string, len(keywords))
	for _, k := range keywords {
		m[strings.ToLower(k)] = k
	}
	return m
}()

// canonicalize respells each list's keyword the way the reader looks it up (agni issue 941). EDIF
// keywords are case-insensitive, and Altium's export writes `(Net`, `(PortRef` and `(Instance`, so
// an exact match found nothing in its files and they read as empty designs. Every EDIF list opens
// with a keyword, so only heads change and names and strings keep their case. A keyword the reader
// never looks up keeps its spelling, since nothing asks for it.
//
// canonicalize puts a new node in the list for a respelled head and never edits the old one. sexpr
// shares one node among every atom spelled the same, and the same word may be a name elsewhere in
// the file, as in `(Net Net ...)` (agni issue 945).
func canonicalize(root *node) {
	respelled := map[string]*node{}
	var walk func(n *node)
	walk = func(n *node) {
		if n == nil || !n.IsList {
			return
		}
		if len(n.Kids) > 0 {
			if h := n.Kids[0]; !h.IsList && !h.Quoted {
				if k, ok := canonical[strings.ToLower(h.Atom)]; ok && k != h.Atom {
					c := respelled[k]
					if c == nil {
						c = &node{Atom: k}
						respelled[k] = c
					}
					n.Kids[0] = c
				}
			}
		}
		for _, k := range n.Kids {
			walk(k)
		}
	}
	walk(root)
}
