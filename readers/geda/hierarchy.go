package geda

import (
	"slices"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/refdes"
	"github.com/panyam/agni/internal/symread"
)

// A gEDA design is hierarchical when a placed symbol names a sub-sheet with source= (agni issue 134).
// The placeholder's pins are the sub-sheet's ports: the sub-sheet draws a port symbol whose refdes is
// the placeholder pin's pinlabel. The read follows Lepton's own netlister, with its defaults:
//
//   - each placement reads the sub-sheet again, so a block placed twice is two sets of parts and nets;
//   - a part inside is named <placement>/<refdes>, such as X1/R1;
//   - a net inside is named <placement>/<name>, such as X1/N1, net= power names included;
//   - a net reaching a port takes the parent's net on the matching placeholder pin, and its name;
//   - the placeholder and the port symbols are not parts.
//
// testdata/hier.lepton.net is lepton-netlist's output for testdata/hier_top.sch, and
// TestHierarchyReadsAsLeptonNetlists does holds the read to it.

// hierSeparator and maxHierDepth are symread's, which the xschem read shares.
const (
	hierSeparator = symread.HierSeparator
	maxHierDepth  = symread.MaxHierDepth
)

// hierInstance is one placement whose symbol names a sub-sheet.
type hierInstance struct {
	ref, symref, source string
}

// sheetSource returns the sub-sheet a placement names: the instance's source= attribute, else the
// symbol's own, else "".
func sheetSource(attrs map[string]string, symref string, open SymbolOpener, cache map[string]string) string {
	if s := strings.TrimSpace(attrs["source"]); s != "" {
		return s
	}
	if open == nil {
		return ""
	}
	if s, ok := cache[symref]; ok {
		return s
	}
	s := ""
	if data, err := open(symref); err == nil {
		s = symbolAttr(splitLines(data), "source")
	}
	cache[symref] = s
	return s
}

// symbolAttr is a top-level attribute of a .sym, one outside any pin's attribute block.
func symbolAttr(lines []string, key string) string {
	depth := 0
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		switch t {
		case "{":
			depth++
			continue
		case "}":
			depth--
			continue
		}
		if depth == 0 {
			if k, v, ok := splitAttr(t); ok && k == key {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

// expandHierarchy reads each placement's sub-sheet into d in place of the placeholder. stack is the
// sub-sheet files the read is inside, so a sheet that places itself is refused rather than walked
// forever.
func expandHierarchy(d *ir.Design, hier []hierInstance, open SymbolOpener, stack []string) {
	for _, h := range hier {
		reason := ir.UnexpandedReason_UNEXPANDED_REASON_UNSPECIFIED
		var lines []string
		switch data, err := open(h.source); {
		case slices.Contains(stack, h.source) || len(stack) >= maxHierDepth:
			reason = ir.UnexpandedReason_UNEXPANDED_REASON_CYCLE
		case err != nil:
			reason = ir.UnexpandedReason_UNEXPANDED_REASON_FILE_MISSING
		default:
			lines = splitLines(data)
			if !IsGeda([]byte(strings.Join(firstN(lines, 3), "\n"))) {
				reason = ir.UnexpandedReason_UNEXPANDED_REASON_FILE_MISSING
			}
		}
		if reason != ir.UnexpandedReason_UNEXPANDED_REASON_UNSPECIFIED {
			// The placeholder stays a part, so its pins keep their nets and the read says what it
			// left out.
			symread.NoteUnexpanded(d, h.source, "geda-source", reason)
			continue
		}
		child, childHier := extractSheet(lines, h.source, open)
		expandHierarchy(child, childHier, open, append(slices.Clone(stack), h.source))
		// A port is a symbol whose refdes is the placeholder pin's label, so every child part is a
		// candidate, and Graft keeps the ones a placeholder pin names.
		ports := symread.Ports{Components: map[string]bool{}}
		for _, c := range child.Components {
			ports.Components[c.RefDes] = true
		}
		symread.Graft(d, child, h.ref, ports)
	}
	diag := ensureDiag(d)
	diag.RefDesCollisions = symread.RefDesCollisions(d.Components)
	diag.UnannotatedComponents = refdes.Unannotated(d.Components)
}
