package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A design another design links to is kept from a plain delete (agni issue 2431). Picture DV1 @1
// naming DV0 @3 as its predecessor. Deleting @3 would leave DV1 @1's "compare with previous" with
// nothing to read, so the delete is refused, and the request either archives @3 or forces the
// delete, which unlinks DV1 @1 first.

// The delete first marks the design in its series as one an append skips, so no design saved into
// the series at the same moment takes it as its default predecessor. A design in another series that
// names it at the same moment can still race it: the records hold no lock across designs.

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

// unlink clears every link successors hold to d, and records d on each as removed, so a diff against
// "the previous revision" says it was deleted rather than reading another (agni issue 2431).
func (s *DesignService) unlink(ctx context.Context, d *webapi.Design, succ successors) error {
	arts, err := s.catalog.Artifacts(ctx, d.GetName())
	if err != nil {
		return err
	}
	removed := RemovedDesign{Design: d.GetName(), Title: d.GetTitle(), ContentHash: artifactsHash(arts), RemoveTime: time.Now().UTC().Truncate(time.Second)}
	for _, x := range succ.predecessorOf {
		if _, err := s.catalog.UpdateDesign(ctx, x.GetName(), func(r *DesignRecord) {
			if r.Predecessor == d.GetName() {
				r.Predecessor = ""
				rr := removed
				r.RemovedPredecessor = &rr
			}
		}); err != nil {
			return fmt.Errorf("unlinking %s from %s: %w", d.GetName(), x.GetName(), err)
		}
	}
	for _, x := range succ.relatedOf {
		if _, err := s.catalog.UpdateDesign(ctx, x.GetName(), func(r *DesignRecord) {
			var kept []RelatedDesign
			for _, rel := range r.Related {
				if rel.Design != d.GetName() {
					kept = append(kept, rel)
					continue
				}
				rr := removed
				rr.Kind = rel.Kind
				r.RemovedRelated = append(r.RemovedRelated, rr)
			}
			r.Related = kept
		}); err != nil {
			return fmt.Errorf("unlinking %s from %s: %w", d.GetName(), x.GetName(), err)
		}
	}
	return nil
}

// artifactsHash is "sha256:<hex>" over a design's artifacts, each file by its artifact, path and hash,
// in order, so two designs holding the same files hash alike.
func artifactsHash(arts []*webapi.Artifact) string {
	var lines []string
	for _, a := range arts {
		for _, f := range a.GetFiles() {
			lines = append(lines, a.GetName()[strings.LastIndex(a.GetName(), "/")+1:]+"\x00"+f.GetPath()+"\x00"+f.GetSha256())
		}
	}
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return "sha256:" + hex.EncodeToString(sum[:])
}
