package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A design another design links to is kept from a plain delete (agni issue 2431). Picture DV1 @1
// naming DV0 @3 as its predecessor. Deleting @3 would leave DV1 @1's "compare with previous" with
// nothing to read, so the delete is refused, and the request either archives @3 or forces the
// delete, which unlinks DV1 @1 first.

// successors are the designs linking to one design, by how they link.
type successors struct {
	predecessorOf []*webapi.Design // name it as their predecessor
	relatedOf     []*webapi.Design // list it as a related design
}

func (s successors) empty() bool { return len(s.predecessorOf) == 0 && len(s.relatedOf) == 0 }

// names lists every successor by name, sorted, each once.
func (s successors) names() []string {
	var out []string
	for _, d := range append(slices.Clone(s.predecessorOf), s.relatedOf...) {
		if !slices.Contains(out, d.GetName()) {
			out = append(out, d.GetName())
		}
	}
	slices.Sort(out)
	return out
}

// successorsOf finds the stored designs that name design as their predecessor or list it as
// related. It reads every design, as ListDesigns does.
func (s *DesignService) successorsOf(ctx context.Context, design string) (successors, error) {
	var out successors
	all, _, err := s.catalog.Designs(ctx)
	if err != nil {
		return out, err
	}
	for _, d := range all {
		if d.GetName() == design {
			continue
		}
		if d.GetPredecessor() == design {
			out.predecessorOf = append(out.predecessorOf, d)
		}
		if slices.ContainsFunc(d.GetRelated(), func(r *webapi.RelatedDesign) bool { return r.GetDesign() == design }) {
			out.relatedOf = append(out.relatedOf, d)
		}
	}
	return out, nil
}

// refuseWithSuccessors is ErrFailedPrecondition naming design's successors, or nil when it has none.
func refuseWithSuccessors(design string, s successors) error {
	if s.empty() {
		return nil
	}
	return fmt.Errorf("%w: %s is the predecessor or a related design of %s; archive it with UpdateDesign to keep every link, or force the delete to unlink them",
		ErrFailedPrecondition, design, strings.Join(s.names(), ", "))
}
