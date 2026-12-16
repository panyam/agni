package service

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// ApprovedPartService edits the parts a library approves, "libraries/{library}/approvedParts/{id}",
// through its drafts (agni issue 2645).
type ApprovedPartService struct {
	webapiconnect.UnimplementedApprovedPartServiceHandler
	s *sections
}

// approvedPartID is the id a library names ap by: its own, else its part number, path-escaped.
func approvedPartID(ap *ir.ApprovedPart) string {
	if ap.GetId() != "" {
		return ap.GetId()
	}
	return url.PathEscape(ap.GetPartNumber())
}

func findApprovedPart(cfg *webapi.LibraryConfig, id string) *ir.ApprovedPart {
	for _, ap := range cfg.GetApprovedParts() {
		if approvedPartID(ap) == id {
			return ap
		}
	}
	return nil
}

// applyApprovedPartOps returns parts with a library draft's approved-part operations applied. A put
// replaces the part with its id in place, or adds it at the end. A part number two parts share, or
// an id that names nothing to remove, is INVALID_ARGUMENT.
func applyApprovedPartOps(parts []*ir.ApprovedPart, ops []*webapi.PackOperation) ([]*ir.ApprovedPart, error) {
	out := parts
	cloned := false
	for _, op := range ops {
		put, isPut := op.GetOp().(*webapi.PackOperation_PutApprovedPart)
		rm, isRemove := op.GetOp().(*webapi.PackOperation_RemoveApprovedPart)
		if !isPut && !isRemove {
			continue
		}
		if !cloned {
			out, cloned = append([]*ir.ApprovedPart(nil), parts...), true
		}
		if isRemove {
			i := approvedPartIndex(out, rm.RemoveApprovedPart)
			if i < 0 {
				return nil, fmt.Errorf("%w: no approved part %s to remove", ErrInvalidArgument, rm.RemoveApprovedPart)
			}
			out = append(out[:i:i], out[i+1:]...)
			continue
		}
		ap := put.PutApprovedPart
		if ap.GetPartNumber() == "" {
			return nil, fmt.Errorf("%w: an approved part names no part_number", ErrInvalidArgument)
		}
		id := approvedPartID(ap)
		for _, o := range out {
			if approvedPartID(o) != id && strings.EqualFold(o.GetPartNumber(), ap.GetPartNumber()) {
				return nil, fmt.Errorf("%w: approved parts %s and %s both name part number %s", ErrInvalidArgument, approvedPartID(o), id, ap.GetPartNumber())
			}
		}
		if i := approvedPartIndex(out, id); i >= 0 {
			out[i] = ap
		} else {
			out = append(out, ap)
		}
	}
	return out, nil
}

func approvedPartIndex(parts []*ir.ApprovedPart, id string) int {
	for i, ap := range parts {
		if approvedPartID(ap) == id {
			return i
		}
	}
	return -1
}

func approvedPartOf(parent string, ap *ir.ApprovedPart) *webapi.LibraryApprovedPart {
	return &webapi.LibraryApprovedPart{Name: parent + "/approvedParts/" + approvedPartID(ap), Part: ap}
}

// GetApprovedPart returns one part a library approves.
func (a *ApprovedPartService) GetApprovedPart(ctx context.Context, req *webapi.GetApprovedPartRequest) (*webapi.LibraryApprovedPart, error) {
	lib, id, err := childOf(req.GetName(), "libraries/", "approvedParts")
	if err != nil {
		return nil, err
	}
	cfg, err := a.s.read(ctx, lib, req.GetDraft())
	if err != nil {
		return nil, err
	}
	if ap := findApprovedPart(cfg, id); ap != nil {
		return approvedPartOf(lib, ap), nil
	}
	return nil, fmt.Errorf("%w: %s approves no part %s", ErrNotFound, lib, id)
}

// ListApprovedParts lists a library's approved parts in its order. The page token is the next page's
// first index.
func (a *ApprovedPartService) ListApprovedParts(ctx context.Context, req *webapi.ListApprovedPartsRequest) (*webapi.ListApprovedPartsResponse, error) {
	cfg, err := a.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	all := cfg.GetApprovedParts()
	idx, next := paginate(len(all), req.GetPageSize(), req.GetPageToken(), orderedAt(len(all)))
	out := &webapi.ListApprovedPartsResponse{NextPageToken: next}
	for _, i := range idx {
		out.ApprovedParts = append(out.ApprovedParts, approvedPartOf(req.GetParent(), all[i]))
	}
	return out, nil
}

// BatchGetApprovedParts returns the parts names lists, in that order.
func (a *ApprovedPartService) BatchGetApprovedParts(ctx context.Context, req *webapi.BatchGetApprovedPartsRequest) (*webapi.BatchGetApprovedPartsResponse, error) {
	cfg, err := a.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchGetApprovedPartsResponse{}
	for _, n := range req.GetNames() {
		lib, id, err := childOf(n, "libraries/", "approvedParts")
		if err != nil {
			return nil, err
		}
		ap := findApprovedPart(cfg, id)
		if lib != req.GetParent() || ap == nil {
			return nil, fmt.Errorf("%w: %s approves no part %s", ErrNotFound, req.GetParent(), n)
		}
		out.ApprovedParts = append(out.ApprovedParts, approvedPartOf(lib, ap))
	}
	return out, nil
}

// validApprovedPartID checks an id a caller names: one path segment that unescapes cleanly.
func validApprovedPartID(id string) error {
	if _, err := url.PathUnescape(id); err != nil || id == "" || strings.Contains(id, "/") {
		return fmt.Errorf("%w: approved part id %q must be one path segment, with a / in a part number written %%2F", ErrInvalidArgument, id)
	}
	return nil
}

// CreateApprovedPart approves a part, in the draft, at the end of the library's list. The part keeps
// its id, so a later change to its part number leaves its name as it was.
func (a *ApprovedPartService) CreateApprovedPart(ctx context.Context, req *webapi.CreateApprovedPartRequest) (*webapi.LibraryApprovedPart, error) {
	in := proto.Clone(req.GetApprovedPart().GetPart()).(*ir.ApprovedPart)
	if in == nil || in.GetPartNumber() == "" {
		return nil, fmt.Errorf("%w: approved_part.part names no part_number", ErrInvalidArgument)
	}
	id := req.GetApprovedPartId()
	if id == "" {
		id = approvedPartID(in)
	}
	if in.GetId() != "" && in.GetId() != id {
		return nil, fmt.Errorf("%w: approved_part.part.id %q differs from approved_part_id %q", ErrInvalidArgument, in.GetId(), id)
	}
	if err := validApprovedPartID(id); err != nil {
		return nil, err
	}
	in.Id = id
	name := req.GetParent() + "/approvedParts/" + id
	cfg, err := a.s.write(ctx, req.GetParent(), req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		if findApprovedPart(cfg, id) != nil {
			return nil, fmt.Errorf("%w: %s exists", ErrAlreadyExists, name)
		}
		for _, o := range cfg.GetApprovedParts() {
			if strings.EqualFold(o.GetPartNumber(), in.GetPartNumber()) {
				return nil, fmt.Errorf("%w: %s/approvedParts/%s approves part number %s", ErrAlreadyExists, req.GetParent(), approvedPartID(o), in.GetPartNumber())
			}
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutApprovedPart{PutApprovedPart: in}}}, nil
	})
	if err != nil {
		return nil, err
	}
	return approvedPartOf(req.GetParent(), findApprovedPart(cfg, id)), nil
}

// approvedPartOp is the operation one UpdateApprovedPartRequest makes on cfg, checked against it.
func approvedPartOp(cfg *webapi.LibraryConfig, req *webapi.UpdateApprovedPartRequest) (*webapi.PackOperation, string, error) {
	lib, id, err := childOf(req.GetApprovedPart().GetName(), "libraries/", "approvedParts")
	if err != nil {
		return nil, "", err
	}
	if err := validApprovedPartID(id); err != nil {
		return nil, "", err
	}
	in := req.GetApprovedPart().GetPart()
	if in == nil {
		in = &ir.ApprovedPart{}
	}
	cur := findApprovedPart(cfg, id)
	if cur == nil {
		if !req.GetAllowMissing() {
			return nil, "", fmt.Errorf("%w: %s approves no part %s", ErrNotFound, lib, id)
		}
		cur = &ir.ApprovedPart{}
	}
	out, err := merged(cur, in, "part", req.GetUpdateMask().GetPaths())
	if err != nil {
		return nil, "", err
	}
	if in.GetId() != "" && in.GetId() != id {
		return nil, "", fmt.Errorf("%w: part.id %q differs from %s", ErrInvalidArgument, in.GetId(), req.GetApprovedPart().GetName())
	}
	out.Id = id
	return &webapi.PackOperation{Op: &webapi.PackOperation_PutApprovedPart{PutApprovedPart: out}}, id, nil
}

// UpdateApprovedPart writes the fields update_mask names, in the draft.
func (a *ApprovedPartService) UpdateApprovedPart(ctx context.Context, req *webapi.UpdateApprovedPartRequest) (*webapi.LibraryApprovedPart, error) {
	lib, _, err := childOf(req.GetApprovedPart().GetName(), "libraries/", "approvedParts")
	if err != nil {
		return nil, err
	}
	resp, err := a.BatchUpdateApprovedParts(ctx, &webapi.BatchUpdateApprovedPartsRequest{Parent: lib, Draft: req.GetDraft(), Requests: []*webapi.UpdateApprovedPartRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetApprovedParts()[0], nil
}

// DeleteApprovedPart removes an approved part, in the draft.
func (a *ApprovedPartService) DeleteApprovedPart(ctx context.Context, req *webapi.DeleteApprovedPartRequest) (*emptypb.Empty, error) {
	lib, id, err := childOf(req.GetName(), "libraries/", "approvedParts")
	if err != nil {
		return nil, err
	}
	_, err = a.s.write(ctx, lib, req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		if findApprovedPart(cfg, id) == nil {
			return nil, fmt.Errorf("%w: %s approves no part %s", ErrNotFound, lib, id)
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_RemoveApprovedPart{RemoveApprovedPart: id}}}, nil
	})
	return emptied(err)
}

// BatchUpdateApprovedParts applies several updates to one draft, in order, as one write.
func (a *ApprovedPartService) BatchUpdateApprovedParts(ctx context.Context, req *webapi.BatchUpdateApprovedPartsRequest) (*webapi.BatchUpdateApprovedPartsResponse, error) {
	var ids []string
	cfg, err := a.s.write(ctx, req.GetParent(), req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		var ops []*webapi.PackOperation
		for _, r := range req.GetRequests() {
			if err := sameBatch(req.GetParent(), req.GetDraft(), r.GetApprovedPart().GetName(), r.GetDraft()); err != nil {
				return nil, err
			}
			op, id, err := approvedPartOp(cfg, r)
			if err != nil {
				return nil, err
			}
			// A later request in the batch reads what an earlier one wrote.
			next, err := applyApprovedPartOps(cfg.GetApprovedParts(), []*webapi.PackOperation{op})
			if err != nil {
				return nil, err
			}
			cfg.ApprovedParts = next
			ops, ids = append(ops, op), append(ids, id)
		}
		return ops, nil
	})
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchUpdateApprovedPartsResponse{}
	for _, id := range ids {
		out.ApprovedParts = append(out.ApprovedParts, approvedPartOf(req.GetParent(), findApprovedPart(cfg, id)))
	}
	return out, nil
}
