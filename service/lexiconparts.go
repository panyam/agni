package service

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A lexicon's assignments and keys, a BOM mapping's mapping and a part list's parts are written
// through their resource's drafts (agni issues 2638, 2677). A read names a draft to see the resource
// as the draft leaves it.

// read returns the config of a lexicon, a BOM mapping or a part list, as draft leaves it when draft
// is set. It holds that resource's section alone.
func (s *sections) read(ctx context.Context, library, draft string) (*webapi.LibraryConfig, error) {
	if sectionKindOf(library) == nil {
		return nil, fmt.Errorf("%w: %q is not lexicons/{lexicon}, bomMappings/{mapping} or partLists/{list}", ErrInvalidArgument, library)
	}
	p, err := s.readPack(ctx, library, draft)
	if err != nil {
		return nil, err
	}
	return orLibrary(p.library), nil
}

// write adds the operations edit makes to one of the resource's drafts, as writePack does.
func (s *sections) write(ctx context.Context, library, draft string, edit func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error)) (*webapi.LibraryConfig, error) {
	p, err := s.writePack(ctx, library, draft, func(p packConfig) ([]*webapi.PackOperation, error) {
		return edit(proto.Clone(orLibrary(p.library)).(*webapi.LibraryConfig))
	})
	if err != nil {
		return nil, err
	}
	return p.library, nil
}

// A lexicon's assignments, "lexicons/{lexicon}/assignments/{assignment}", in the lexicon's order.

func findAssignment(cfg *webapi.LibraryConfig, id string) *configpb.Assignment {
	for _, a := range cfg.GetLexicon().GetAssign() {
		if a.GetName() == id {
			return a
		}
	}
	return nil
}

// GetLexiconAssignment returns one assignment of a library.
func (a *LexiconService) GetLexiconAssignment(ctx context.Context, req *webapi.GetLexiconAssignmentRequest) (*webapi.LexiconAssignment, error) {
	lib, id, err := childOf(req.GetName(), "lexicons/", "assignments")
	if err != nil {
		return nil, err
	}
	cfg, err := a.s.read(ctx, lib, req.GetDraft())
	if err != nil {
		return nil, err
	}
	if x := findAssignment(cfg, id); x != nil {
		return &webapi.LexiconAssignment{Name: req.GetName(), Assignment: x}, nil
	}
	return nil, fmt.Errorf("%w: %s has no assignment %s", ErrNotFound, lib, id)
}

// ListLexiconAssignments lists a library's assignments in its lexicon's order. The page token is the
// next page's first index.
func (a *LexiconService) ListLexiconAssignments(ctx context.Context, req *webapi.ListLexiconAssignmentsRequest) (*webapi.ListLexiconAssignmentsResponse, error) {
	cfg, err := a.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	all := cfg.GetLexicon().GetAssign()
	idx, next := paginate(len(all), req.GetPageSize(), req.GetPageToken(), orderedAt(len(all)))
	out := &webapi.ListLexiconAssignmentsResponse{NextPageToken: next}
	for _, i := range idx {
		out.Assignments = append(out.Assignments, &webapi.LexiconAssignment{Name: req.GetParent() + "/assignments/" + all[i].GetName(), Assignment: all[i]})
	}
	return out, nil
}

// BatchGetLexiconAssignments returns the assignments names lists, in that order.
func (a *LexiconService) BatchGetLexiconAssignments(ctx context.Context, req *webapi.BatchGetLexiconAssignmentsRequest) (*webapi.BatchGetLexiconAssignmentsResponse, error) {
	cfg, err := a.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchGetLexiconAssignmentsResponse{}
	for _, n := range req.GetNames() {
		lib, id, err := childOf(n, "lexicons/", "assignments")
		if err != nil {
			return nil, err
		}
		x := findAssignment(cfg, id)
		if lib != req.GetParent() || x == nil {
			return nil, fmt.Errorf("%w: %s has no assignment %s", ErrNotFound, req.GetParent(), n)
		}
		out.Assignments = append(out.Assignments, &webapi.LexiconAssignment{Name: n, Assignment: x})
	}
	return out, nil
}

// CreateLexiconAssignment adds an assignment at the end of the lexicon, in the draft.
func (a *LexiconService) CreateLexiconAssignment(ctx context.Context, req *webapi.CreateLexiconAssignmentRequest) (*webapi.LexiconAssignment, error) {
	id := req.GetAssignmentId()
	if id == "" || strings.Contains(id, "/") {
		return nil, fmt.Errorf("%w: assignment_id %q must be a name with no '/'", ErrInvalidArgument, id)
	}
	in := proto.Clone(req.GetAssignment().GetAssignment()).(*configpb.Assignment)
	if in == nil {
		in = &configpb.Assignment{}
	}
	if in.GetName() != "" && in.GetName() != id {
		return nil, fmt.Errorf("%w: assignment.name %q differs from assignment_id %q", ErrInvalidArgument, in.GetName(), id)
	}
	in.Name = id
	name := req.GetParent() + "/assignments/" + id
	cfg, err := a.s.write(ctx, req.GetParent(), req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		if findAssignment(cfg, id) != nil {
			return nil, fmt.Errorf("%w: %s exists", ErrAlreadyExists, name)
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutAssignment{PutAssignment: in}}}, nil
	})
	if err != nil {
		return nil, err
	}
	return &webapi.LexiconAssignment{Name: name, Assignment: findAssignment(cfg, id)}, nil
}

// assignmentOp is the operation one UpdateLexiconAssignmentRequest makes on cfg, checked against it.
func assignmentOp(cfg *webapi.LibraryConfig, req *webapi.UpdateLexiconAssignmentRequest) (*webapi.PackOperation, string, error) {
	_, id, err := childOf(req.GetAssignment().GetName(), "lexicons/", "assignments")
	if err != nil {
		return nil, "", err
	}
	in := req.GetAssignment().GetAssignment()
	if in == nil {
		in = &configpb.Assignment{}
	}
	cur := findAssignment(cfg, id)
	if cur == nil {
		if !req.GetAllowMissing() {
			return nil, "", fmt.Errorf("%w: %s has no assignment %s", ErrNotFound, strings.TrimSuffix(req.GetAssignment().GetName(), "/assignments/"+id), id)
		}
		cur = &configpb.Assignment{}
	}
	out, err := merged(cur, in, "assignment", req.GetUpdateMask().GetPaths())
	if err != nil {
		return nil, "", err
	}
	if out.GetName() != "" && out.GetName() != id {
		return nil, "", fmt.Errorf("%w: assignment.name %q differs from %s", ErrInvalidArgument, out.GetName(), req.GetAssignment().GetName())
	}
	out.Name = id
	return &webapi.PackOperation{Op: &webapi.PackOperation_PutAssignment{PutAssignment: out}}, id, nil
}

// UpdateLexiconAssignment writes the fields update_mask names, in the draft.
func (a *LexiconService) UpdateLexiconAssignment(ctx context.Context, req *webapi.UpdateLexiconAssignmentRequest) (*webapi.LexiconAssignment, error) {
	lib, _, err := childOf(req.GetAssignment().GetName(), "lexicons/", "assignments")
	if err != nil {
		return nil, err
	}
	resp, err := a.BatchUpdateLexiconAssignments(ctx, &webapi.BatchUpdateLexiconAssignmentsRequest{Parent: lib, Draft: req.GetDraft(), Requests: []*webapi.UpdateLexiconAssignmentRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetAssignments()[0], nil
}

// DeleteLexiconAssignment removes an assignment, in the draft.
func (a *LexiconService) DeleteLexiconAssignment(ctx context.Context, req *webapi.DeleteLexiconAssignmentRequest) (*emptypb.Empty, error) {
	lib, id, err := childOf(req.GetName(), "lexicons/", "assignments")
	if err != nil {
		return nil, err
	}
	_, err = a.s.write(ctx, lib, req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		if findAssignment(cfg, id) == nil {
			return nil, fmt.Errorf("%w: %s has no assignment %s", ErrNotFound, lib, id)
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_RemoveAssignment{RemoveAssignment: id}}}, nil
	})
	return emptied(err)
}

// BatchUpdateLexiconAssignments applies several updates to one draft, in order, as one write.
func (a *LexiconService) BatchUpdateLexiconAssignments(ctx context.Context, req *webapi.BatchUpdateLexiconAssignmentsRequest) (*webapi.BatchUpdateLexiconAssignmentsResponse, error) {
	var ids []string
	cfg, err := a.s.write(ctx, req.GetParent(), req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		var ops []*webapi.PackOperation
		for _, r := range req.GetRequests() {
			if err := sameBatch(req.GetParent(), req.GetDraft(), r.GetAssignment().GetName(), r.GetDraft()); err != nil {
				return nil, err
			}
			op, id, err := assignmentOp(cfg, r)
			if err != nil {
				return nil, err
			}
			// A later request in the batch reads what an earlier one wrote.
			next, err := applyLexiconOps(&configpb.NamingConvention{Lexicon: cfg.GetLexicon()}, []*webapi.PackOperation{op})
			if err != nil {
				return nil, err
			}
			cfg.Lexicon = next.GetLexicon()
			ops, ids = append(ops, op), append(ids, id)
		}
		return ops, nil
	})
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchUpdateLexiconAssignmentsResponse{}
	for _, id := range ids {
		out.Assignments = append(out.Assignments, &webapi.LexiconAssignment{Name: req.GetParent() + "/assignments/" + id, Assignment: findAssignment(cfg, id)})
	}
	return out, nil
}

// A lexicon's keys, "lexicons/{lexicon}/keys/{key}", in name order.

// GetLexiconKey returns one key a library declares.
func (k *LexiconService) GetLexiconKey(ctx context.Context, req *webapi.GetLexiconKeyRequest) (*webapi.LexiconKey, error) {
	lib, id, err := childOf(req.GetName(), "lexicons/", "keys")
	if err != nil {
		return nil, err
	}
	cfg, err := k.s.read(ctx, lib, req.GetDraft())
	if err != nil {
		return nil, err
	}
	spec, ok := cfg.GetLexicon().GetKeys()[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s declares no key %s", ErrNotFound, lib, id)
	}
	return &webapi.LexiconKey{Name: req.GetName(), Spec: spec}, nil
}

// ListLexiconKeys lists the keys a library declares, in name order.
func (k *LexiconService) ListLexiconKeys(ctx context.Context, req *webapi.ListLexiconKeysRequest) (*webapi.ListLexiconKeysResponse, error) {
	cfg, err := k.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	keys := cfg.GetLexicon().GetKeys()
	page, next := pageNames(sortedNames(keys, req.GetParent()+"/keys/"), req.GetPageSize(), req.GetPageToken())
	out := &webapi.ListLexiconKeysResponse{NextPageToken: next}
	for _, n := range page {
		out.Keys = append(out.Keys, &webapi.LexiconKey{Name: n, Spec: keys[strings.TrimPrefix(n, req.GetParent()+"/keys/")]})
	}
	return out, nil
}

// BatchGetLexiconKeys returns the keys names lists, in that order.
func (k *LexiconService) BatchGetLexiconKeys(ctx context.Context, req *webapi.BatchGetLexiconKeysRequest) (*webapi.BatchGetLexiconKeysResponse, error) {
	cfg, err := k.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchGetLexiconKeysResponse{}
	for _, n := range req.GetNames() {
		lib, id, err := childOf(n, "lexicons/", "keys")
		if err != nil {
			return nil, err
		}
		spec, ok := cfg.GetLexicon().GetKeys()[id]
		if lib != req.GetParent() || !ok {
			return nil, fmt.Errorf("%w: %s declares no key %s", ErrNotFound, req.GetParent(), n)
		}
		out.Keys = append(out.Keys, &webapi.LexiconKey{Name: n, Spec: spec})
	}
	return out, nil
}

// CreateLexiconKey declares a key, in the draft.
func (k *LexiconService) CreateLexiconKey(ctx context.Context, req *webapi.CreateLexiconKeyRequest) (*webapi.LexiconKey, error) {
	id := req.GetKeyId()
	if id == "" || strings.Contains(id, "/") {
		return nil, fmt.Errorf("%w: key_id %q must be a name with no '/'", ErrInvalidArgument, id)
	}
	name := req.GetParent() + "/keys/" + id
	spec := req.GetKey().GetSpec()
	if spec == nil {
		spec = &configpb.KeySpec{}
	}
	cfg, err := k.s.write(ctx, req.GetParent(), req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		if _, ok := cfg.GetLexicon().GetKeys()[id]; ok {
			return nil, fmt.Errorf("%w: %s exists", ErrAlreadyExists, name)
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutKey{PutKey: &webapi.NamedKey{Name: id, Spec: spec}}}}, nil
	})
	if err != nil {
		return nil, err
	}
	return &webapi.LexiconKey{Name: name, Spec: cfg.GetLexicon().GetKeys()[id]}, nil
}

// keyOp is the operation one UpdateLexiconKeyRequest makes on cfg, checked against it.
func keyOp(cfg *webapi.LibraryConfig, req *webapi.UpdateLexiconKeyRequest) (*webapi.PackOperation, string, error) {
	lib, id, err := childOf(req.GetKey().GetName(), "lexicons/", "keys")
	if err != nil {
		return nil, "", err
	}
	in := req.GetKey().GetSpec()
	if in == nil {
		in = &configpb.KeySpec{}
	}
	cur, ok := cfg.GetLexicon().GetKeys()[id]
	if !ok {
		if !req.GetAllowMissing() {
			return nil, "", fmt.Errorf("%w: %s declares no key %s", ErrNotFound, lib, id)
		}
		cur = &configpb.KeySpec{}
	}
	out, err := merged(cur, in, "spec", req.GetUpdateMask().GetPaths())
	if err != nil {
		return nil, "", err
	}
	return &webapi.PackOperation{Op: &webapi.PackOperation_PutKey{PutKey: &webapi.NamedKey{Name: id, Spec: out}}}, id, nil
}

// UpdateLexiconKey writes the fields update_mask names, in the draft.
func (k *LexiconService) UpdateLexiconKey(ctx context.Context, req *webapi.UpdateLexiconKeyRequest) (*webapi.LexiconKey, error) {
	lib, _, err := childOf(req.GetKey().GetName(), "lexicons/", "keys")
	if err != nil {
		return nil, err
	}
	resp, err := k.BatchUpdateLexiconKeys(ctx, &webapi.BatchUpdateLexiconKeysRequest{Parent: lib, Draft: req.GetDraft(), Requests: []*webapi.UpdateLexiconKeyRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetKeys()[0], nil
}

// DeleteLexiconKey removes a key, in the draft.
func (k *LexiconService) DeleteLexiconKey(ctx context.Context, req *webapi.DeleteLexiconKeyRequest) (*emptypb.Empty, error) {
	lib, id, err := childOf(req.GetName(), "lexicons/", "keys")
	if err != nil {
		return nil, err
	}
	_, err = k.s.write(ctx, lib, req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		if _, ok := cfg.GetLexicon().GetKeys()[id]; !ok {
			return nil, fmt.Errorf("%w: %s declares no key %s", ErrNotFound, lib, id)
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_RemoveKey{RemoveKey: id}}}, nil
	})
	return emptied(err)
}

// BatchUpdateLexiconKeys applies several updates to one draft, in order, as one write.
func (k *LexiconService) BatchUpdateLexiconKeys(ctx context.Context, req *webapi.BatchUpdateLexiconKeysRequest) (*webapi.BatchUpdateLexiconKeysResponse, error) {
	var ids []string
	cfg, err := k.s.write(ctx, req.GetParent(), req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		var ops []*webapi.PackOperation
		for _, r := range req.GetRequests() {
			if err := sameBatch(req.GetParent(), req.GetDraft(), r.GetKey().GetName(), r.GetDraft()); err != nil {
				return nil, err
			}
			op, id, err := keyOp(cfg, r)
			if err != nil {
				return nil, err
			}
			next, err := applyLexiconOps(&configpb.NamingConvention{Lexicon: cfg.GetLexicon()}, []*webapi.PackOperation{op})
			if err != nil {
				return nil, err
			}
			cfg.Lexicon = next.GetLexicon()
			ops, ids = append(ops, op), append(ids, id)
		}
		return ops, nil
	})
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchUpdateLexiconKeysResponse{}
	for _, id := range ids {
		out.Keys = append(out.Keys, &webapi.LexiconKey{Name: req.GetParent() + "/keys/" + id, Spec: cfg.GetLexicon().GetKeys()[id]})
	}
	return out, nil
}
