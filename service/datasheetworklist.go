package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/review"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// WithDatasheetWork has the service answer ListDatasheetWork from the records in work, leaving out a
// part specs now has a spec for (agni issue 2578). specs is the server's own datasheet tier, and nil
// leaves every part in. It returns s.
func (s *DesignService) WithDatasheetWork(work *DatasheetWorkStore, specs param.ParamProvider) *DesignService {
	s.work, s.workSpecs = work, specs
	return s
}

// ListDatasheetWork lists the parts the stored designs need datasheet facts for (agni issue 2578).
// It reads the designs the caller may read, keeps each series' latest revision unless the request
// asks for all of them, and merges those designs' records with review.WorkListAcross.
func (s *DesignService) ListDatasheetWork(ctx context.Context, req *webapi.ListDatasheetWorkRequest) (*webapi.ListDatasheetWorkResponse, error) {
	start, err := workOffset(req.GetPageToken())
	if err != nil {
		return nil, err
	}
	if s.work == nil {
		return &webapi.ListDatasheetWorkResponse{}, nil
	}
	designs, _, err := s.catalog.Designs(ctx)
	if err != nil {
		return nil, err
	}
	counted := countedRevisions(designs, req.GetAllRevisions())
	recs, err := s.work.List(ctx)
	if err != nil {
		return nil, err
	}
	var kept []*storepb.DatasheetWork
	for _, w := range recs {
		if counted[w.GetDesign()] != nil {
			kept = append(kept, w)
		}
	}
	items, err := mergeDatasheetWork(ctx, kept, counted, s.workSpecs)
	if err != nil {
		return nil, err
	}
	size := int(req.GetPageSize())
	switch {
	case size <= 0:
		size = defaultProjectPageSize
	case size > maxProjectPageSize:
		size = maxProjectPageSize
	}
	start = min(start, len(items))
	end := min(start+size, len(items))
	resp := &webapi.ListDatasheetWorkResponse{Items: items[start:end]}
	if end < len(items) {
		resp.NextPageToken = strconv.Itoa(end)
	}
	return resp, nil
}

// workOffset reads a ListDatasheetWork page token, the offset of the page's first item. The list
// has no name to resume from, since it is ordered by how much each part blocks.
func workOffset(token string) (int, error) {
	if token == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(token)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%w: page_token %q is not one ListDatasheetWork returned", ErrInvalidArgument, token)
	}
	return n, nil
}

// countedRevisions keys the designs a work list counts by name: every design that is not archived
// with all, else each series' highest revision that is not archived. A design in no series counts on
// its own.
func countedRevisions(designs []*webapi.Design, all bool) map[string]*webapi.Design {
	out := map[string]*webapi.Design{}
	latest := map[string]*webapi.Design{}
	for _, d := range designs {
		if d.GetArchived() {
			continue
		}
		if all || d.GetSeries() == "" {
			out[d.GetName()] = d
			continue
		}
		if l := latest[d.GetSeries()]; l == nil || d.GetRevision() > l.GetRevision() {
			latest[d.GetSeries()] = d
		}
	}
	for _, d := range latest {
		out[d.GetName()] = d
	}
	return out
}

// mergeDatasheetWork merges the records into one item per part. review.WorkListAcross merges the
// facts, one per part and symbol, across the records, and this groups them by part and names the
// designs that place each. A part whose records found no spec is left out once specs has one, so a
// published spec leaves the list at the next read. A part whose records found a spec lacking a
// symbol stays until the design is prepared again, since only the rule can say whether the spec now
// answers it.
func mergeDatasheetWork(ctx context.Context, recs []*storepb.DatasheetWork, designs map[string]*webapi.Design, specs param.ParamProvider) ([]*webapi.DatasheetWorkItem, error) {
	placed := map[string][]string{}
	reports := make([]review.Report, 0, len(recs))
	for _, w := range recs {
		reports = append(reports, reportOfWork(w))
		for _, it := range w.GetItems() {
			k := param.MPNKey(it.GetDependency().GetMpn())
			if !slices.Contains(placed[k], w.GetDesign()) {
				placed[k] = append(placed[k], w.GetDesign())
			}
		}
	}
	facts := review.WorkListAcross(reports)
	if p, ok := specs.(param.Prefetcher); ok && len(facts) > 0 {
		mpns := make([]string, 0, len(facts))
		for _, f := range facts {
			mpns = append(mpns, f.GetDependency().GetMpn())
		}
		if err := p.Prefetch(ctx, mpns); err != nil {
			return nil, fmt.Errorf("%w: the datasheet service: %v", ErrUnavailable, err)
		}
	}
	byPart := map[string]*webapi.DatasheetWorkItem{}
	var order []string
	for _, f := range facts {
		dep := f.GetDependency()
		if dep.GetSpecAbsent() && specs != nil && specs.Lookup(dep.GetMpn()) != nil {
			continue
		}
		k := param.MPNKey(dep.GetMpn())
		it := byPart[k]
		if it == nil {
			it = &webapi.DatasheetWorkItem{Mpn: dep.GetMpn()}
			for _, name := range placed[k] {
				d := designs[name]
				it.Designs = append(it.Designs, &webapi.DatasheetWorkDesign{Name: name, Title: d.GetTitle(), Series: d.GetSeries(), Revision: d.GetRevision()})
			}
			slices.SortFunc(it.Designs, func(a, b *webapi.DatasheetWorkDesign) int { return strings.Compare(a.GetName(), b.GetName()) })
			byPart[k] = it
			order = append(order, k)
		}
		it.SpecAbsent = it.GetSpecAbsent() || dep.GetSpecAbsent()
		if it.GetManufacturer() == "" {
			it.Manufacturer = dep.GetManufacturer()
		}
		if it.GetPartMaker() == "" {
			it.PartMaker, it.DatasheetMakers = dep.GetPartMaker(), dep.GetDatasheetMakers()
		}
		if !slices.Contains(it.Symbols, dep.GetSymbol()) {
			it.Symbols = append(it.Symbols, dep.GetSymbol())
		}
		for _, b := range f.GetBlocked() {
			if !slices.Contains(it.Blocked, b) {
				it.Blocked = append(it.Blocked, b)
			}
		}
	}
	out := make([]*webapi.DatasheetWorkItem, 0, len(order))
	for _, k := range order {
		slices.Sort(byPart[k].Blocked)
		out = append(out, byPart[k])
	}
	// WorkList's order, by checks blocked, extended by how many designs place the part.
	slices.SortStableFunc(out, func(a, b *webapi.DatasheetWorkItem) int {
		if n := len(b.GetBlocked()) - len(a.GetBlocked()); n != 0 {
			return n
		}
		if n := len(b.GetDesigns()) - len(a.GetDesigns()); n != 0 {
			return n
		}
		return strings.Compare(a.GetMpn(), b.GetMpn())
	})
	return out, nil
}

// reportOfWork turns a record back into the review report WorkListAcross reads: one item per check
// the record's facts block, holding the facts it was waiting on.
func reportOfWork(w *storepb.DatasheetWork) review.Report {
	byCheck := map[string]*review.ItemResult{}
	var order []string
	for _, wi := range w.GetItems() {
		dep := unmetFromProto(wi.GetDependency())
		for _, b := range wi.GetBlocked() {
			it := byCheck[b]
			if it == nil {
				it = &review.ItemResult{Item: review.Item{ID: b}}
				byCheck[b] = it
				order = append(order, b)
			}
			it.Unmet = append(it.Unmet, dep)
		}
	}
	area := review.AreaResult{Area: review.Area{Name: "datasheets"}}
	for _, b := range order {
		area.Items = append(area.Items, *byCheck[b])
	}
	return review.Report{Design: w.GetDesign(), Areas: []review.AreaResult{area}}
}

// unmetFromProto is unmetProtos' inverse for one dependency.
func unmetFromProto(d *checkspb.UnmetDependency) check.UnmetDependency {
	return check.UnmetDependency{
		MPN: d.GetMpn(), Manufacturer: d.GetManufacturer(), Symbol: d.GetSymbol(), SpecAbsent: d.GetSpecAbsent(),
		PartMaker: d.GetPartMaker(), DatasheetMakers: d.GetDatasheetMakers(), Source: d.GetSource(), Document: d.GetDocument(),
	}
}
