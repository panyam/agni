package datalog

import (
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/stdlib/relations"
)

// symbolParts pairs each part's own number with the number its library cell states, each as a key
// in lower case with its spaces taken out, so RC0402 10K and rc0402 10k are one number.
const symbolParts = `
		key(?ref, ?own, ?cell, ?a, ?b) :- component.mpn(?ref, ?own), component.cell_mpn(?ref, ?cell), str.lower(?own, ?lo), str.replace(?lo, " ", "", ?a), str.lower(?cell, ?lc), str.replace(?lc, " ", "", ?b);`

// symbolPartMismatch flags a part whose own part number differs from the one its library cell states
// (agni issue 2584). A part swapped in the netlist or the BOM while its symbol stayed looks this way:
// the sheet still draws, and may caption, the old part's symbol.
//
// It is info, because a library may state a generic number for a cell that many parts share.
var symbolPartMismatchQ = query.FindingQuery{
	Rule: check.Rule{
		Name:     "symbol-part-mismatch",
		Severity: "info",
		Summary:  "A part's own part number differs from the one its library cell states.",
		Impact:   "The sheet draws the cell's symbol and may caption the part with the cell, so a reviewer reads the old part. If the swap changed the pinout, the symbol's pins no longer match the part on the board.",
		Remedy:   "Check whether the part was swapped. If it was, update the symbol from the new part's library cell. If the cell's number is a generic one many parts share, the finding can be waived.",
		Reads:    []string{relations.RelComponentMPN, relations.RelComponentCellMPN},
		Tags: map[string]string{
			check.KeyCategory:     check.CategoryBOM,
			check.KeyTier:         "R",
			check.KeyDistribution: check.DistOpen,
		},
		Detail: ruleDoc("symbol-part-mismatch"),
	},
	Query: query.MustParse(symbolParts + `
		bad(?ref, ?own, ?cell) :- key(?ref, ?own, ?cell, ?a, ?b), ?a != ?b;
		bad(?ref, ?own, ?cell) => ?ref, ?own, ?cell`),
	// The considered set is every part that has both numbers. A part whose cell states none has
	// nothing to compare, so it is left out rather than passed.
	Domain: &query.Domain{
		Query: query.MustParse(symbolParts + `
		scope(?ref, ?own, ?cell) :- key(?ref, ?own, ?cell, _, _);
		scope(?ref, ?own, ?cell) => ?ref, ?own, ?cell`),
		Witness: "{ref} is {own}, and its cell states {cell}",
	},
	Kind:       check.KindComponent,
	SubjectVar: "ref",
	Message:    "{ref} is {own}, but the library cell it is drawn from states {cell}, so the symbol may be left from a part swap",
}

var symbolPartMismatch = query.MustRuleFromQuery(symbolPartMismatchQ)
