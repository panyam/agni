package param

import (
	"context"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// Snapshot is a datasheet service's whole corpus at one generation, read from the service's
// ListPartSpecs answer (agni issue 2542). Imagine the browser engine checking a project that names
// file://./params. No agnids runs in a browser, so the host that served the page lists the folder's
// service and hands the page that answer. The engine then reads the answer through Snapshot, as a
// client of the service, and never reads the folder.
//
// A Snapshot never changes, so its generation never moves. It is safe for concurrent use.
type Snapshot struct {
	set ParamSet
	all []*parampb.PartSpec
	gen uint64
}

// NewSnapshot holds resp's specs at resp's generation. Two entries for one part number are kept as
// two makers' entries, as the service listed them (agni issue 2503).
func NewSnapshot(resp *parampb.ListPartSpecsResponse) *Snapshot {
	s := &Snapshot{set: ParamSet{}, all: resp.GetSpecs(), gen: resp.GetGeneration()}
	for _, spec := range resp.GetSpecs() {
		s.set.Seed(spec)
	}
	return s
}

// BatchGet returns every maker's entry for each part number the snapshot holds, matched as MPNKey
// does. A part number it does not hold is absent.
func (s *Snapshot) BatchGet(_ context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	var out []*parampb.PartSpec
	for _, m := range mpns {
		out = append(out, s.set.Candidates(m)...)
	}
	return out, s.gen, nil
}

// Generation returns the generation the service listed the snapshot at.
func (s *Snapshot) Generation(context.Context) (uint64, error) { return s.gen, nil }

// List returns every spec in the snapshot, in the service's order.
func (s *Snapshot) List(context.Context) ([]*parampb.PartSpec, uint64, error) {
	return s.all, s.gen, nil
}

var (
	_ Fetcher = (*Snapshot)(nil)
	_ Lister  = (*Snapshot)(nil)
)
