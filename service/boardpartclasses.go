package service

import (
	"context"
	"fmt"
	"slices"

	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/render"
)

// boardPartClasses is the render option that gives each placed part its design classes, most
// specific first, so the stack view colours a part by what it is (agni 1653). A board holds no
// classes, so the join is by ref-des. A part the design does not hold, or a design that does not
// read, gets no class, and its body keeps the plain colour.
//
// The classes are the design read's, which a corpus fetched over a network never reaches
// (DeviceClassLookup), joined with that corpus's after it fetches the design's parts (agni issue
// 2501). So the class layer is the same on every server and every call at one corpus version. A
// corpus it cannot reach is an error, since a layer built without it would be kept as current.
func (s *DesignViewService) boardPartClasses(ctx context.Context, snap Snap) (render.Option, error) {
	d, err := LoaderOr(snap, s.loader).Design(ctx, snap.Netlist, snap.Overlay.ReadOptions()...)
	if err != nil {
		return render.WithPartClasses(nil), nil
	}
	specs := s.corpusOf(snap)
	if p, ok := specs.(param.Prefetcher); ok {
		mpns := make([]string, 0, len(d.GetComponents()))
		for _, c := range d.GetComponents() {
			mpns = append(mpns, c.GetMpn())
		}
		if err := p.Prefetch(ctx, mpns); err != nil {
			return nil, fmt.Errorf("%w: the board's part classes: %v", ErrUnavailable, err)
		}
	}
	byRef := map[string][]string{}
	for _, c := range d.GetComponents() {
		names := classify.ClassNames(c)
		if specs != nil && c.GetMpn() != "" {
			for _, n := range classify.ClassesOf(classify.NormalizeDeviceClass(param.ClassFor(specs, c.GetMpn(), c.GetManufacturer(), nil))) {
				if !slices.Contains(names, n) {
					names = append(names, n)
				}
			}
		}
		if len(names) > 0 {
			byRef[c.GetRefDes()] = classify.BySpecificity(names)
		}
	}
	return render.WithPartClasses(func(ref string) []string { return byRef[ref] }), nil
}

// WithSpecs gives the service the server's own datasheet corpus, as CheckService's Specs is, and
// returns s. The board's class layer reads it under each design's project params (agni issue 2501).
func (s *DesignViewService) WithSpecs(specs param.ParamProvider) *DesignViewService {
	s.specs = specs
	return s
}

// corpusOf is the datasheet corpus snap reads parts' facts from: its project's params over the
// server's own corpus, as a check reads them (Overlay.SpecsOver).
func (s *DesignViewService) corpusOf(snap Snap) param.ParamProvider {
	return snap.Overlay.SpecsOver(s.specs)
}
