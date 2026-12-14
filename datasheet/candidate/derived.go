package candidate

import (
	"fmt"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/derive"
	"github.com/panyam/agni/datasheet/doc"
	candpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/candidate"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
)

// DerivedSource proposes the rows derive reads out of the document for the requested symbol, each
// citing the cell its value came from and quoting that cell (agni issue 261). It is the source a
// blocked check's NEEDS_PERSON answer points at: derive found a row, and a person has to confirm it.
//
// A candidate carries the value and its limit kind, and never the row's conditions. Confirming the
// conditions is the person's part, so an accepted candidate is under-specified until they do.
type DerivedSource struct {
	Recipes []*derivepb.Recipe
	Patches []*derivepb.Patch
}

// Propose runs derive over the document and offers each row whose symbol matches the request. A
// document no recipe classifies, or one that states no such row, proposes nothing. A request with no
// part number is refused, since derive keys what it emits on one.
func (s DerivedSource) Propose(req *candpb.Request, d *docpb.Document) ([]*candpb.Candidate, error) {
	if req.GetMpn() == "" {
		return nil, fmt.Errorf("candidate: a derived proposal needs the part number")
	}
	spec, manifest, err := derive.Run(d, s.Recipes, s.Patches, derive.Identity{MPN: req.GetMpn()})
	if err != nil {
		return nil, err
	}
	want := param.SymbolKey(req.GetSymbol())
	var out []*candpb.Candidate
	for i, p := range spec.GetParameters() {
		if want == "" || param.SymbolKey(p.GetSymbol()) != want || i >= len(manifest.GetParameterRegions()) {
			continue
		}
		r := manifest.GetParameterRegions()[i]
		quote := cellText(d, r)
		if quote == "" {
			continue
		}
		out = append(out, &candpb.Candidate{
			Request:    req,
			Citation:   &candpb.Citation{Page: r.GetPage(), RegionId: r.GetTableId(), Row: r.GetRow(), Col: r.GetCol(), Quote: quote},
			Value:      p.GetValue(),
			Unit:       p.GetUnit(),
			LimitKind:  p.GetLimitKind(),
			Source:     derive.Version,
			Confidence: derive.Confidence,
		})
	}
	return out, nil
}

// cellText is the text of the cell a region names, or "" when the document has no such cell.
func cellText(d *docpb.Document, r *derivepb.ParameterRegion) string {
	for _, pg := range d.GetPages() {
		if pg.GetNumber() != r.GetPage() {
			continue
		}
		for _, t := range pg.GetTables() {
			if t.GetId() == r.GetTableId() {
				if c := doc.CellAt(t, r.GetRow(), r.GetCol()); c != nil {
					return c.GetText()
				}
			}
		}
	}
	return ""
}
