package service

import (
	"context"
	"fmt"
	"slices"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// IngestMount makes each design that mount's files propose into a stored design, or updates the one
// it made before, as AddDesigns does with on_exists UPDATE (agni issue 2268). A customer drops a
// board into a bucket the server mounts, and the board becomes a design before anyone opens it. Each
// write reaches OnChange, so a server with a Preparer makes the design into parts then. A design whose
// files are unchanged writes nothing.
//
// A proposal whose design id names a stored design that mount never made is refused, so a drop never
// overwrites a design someone pushed or imported. A design whose folder left the mount is kept, since
// a mount that lists nothing for a moment, as a bucket can, would otherwise remove every design.
//
// It runs as the server, past the access guard, since no one asked. It answers one AddResult per
// proposal, and an error only when it could not propose or write at all.
func (s *DesignService) IngestMount(ctx context.Context, mount string) ([]*webapi.AddResult, error) {
	if s.proposer == nil || s.mountRead == nil {
		return nil, fmt.Errorf("%w: this server reads no mounted folders into designs", ErrFailedPrecondition)
	}
	ctx = unguarded(ctx)
	root := "mount://" + mount + "/"
	proposed, err := s.proposer.ProposeDesigns(ctx, &webapi.ProposeDesignsRequest{Uri: root})
	if err != nil {
		return nil, err
	}
	ours, err := s.SourcedFrom(ctx, mount, "")
	if err != nil {
		return nil, err
	}
	var refused []*webapi.AddResult
	req := &webapi.AddDesignsRequest{Uri: root, OnExists: webapi.OnExists_ON_EXISTS_UPDATE, AllowPartial: true}
	for _, p := range proposed.GetDesigns() {
		id := DefaultDesignID(p, proposed.GetDesigns())
		name := StandaloneDesignName(id)
		want := &webapi.DesignToAdd{Folder: p.GetFolder(), Entry: p.GetDesign().GetEntryUri(), DesignId: id}
		if _, err := s.catalog.Design(ctx, name); err == nil && !slices.Contains(ours, name) {
			refused = append(refused, &webapi.AddResult{Folder: want.GetFolder(), Entry: want.GetEntry(), Design: name, Outcome: webapi.AddOutcome_ADD_OUTCOME_REFUSED,
				Reason: fmt.Sprintf("%s exists and was not made from %s, so the drop leaves it alone", name, root)})
			continue
		}
		req.Designs = append(req.Designs, want)
	}
	if len(req.GetDesigns()) == 0 {
		return refused, nil
	}
	resp, err := s.AddDesigns(ctx, req)
	if err != nil {
		return refused, err
	}
	return append(resp.GetResults(), refused...), nil
}
