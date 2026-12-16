package service

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A library's sections are resources under it, each kind with a service of its own (agni issue
// 2638). The library stays the versioned unit, so every write goes into one of its drafts and
// PackDraftService tries and commits it. A read names a draft to see the library as the draft leaves
// it.

// NewLibrarySectionServices returns BomMappingService, LibraryAssignmentService, LibraryKeyService and
// ApprovedPartService over drafts, which keeps the libraries' drafts and reads the libraries.
func NewLibrarySectionServices(drafts *PackDraftService) (*BomMappingService, *LibraryAssignmentService, *LibraryKeyService, *ApprovedPartService) {
	s := newSections(drafts)
	return &BomMappingService{s: s}, &LibraryAssignmentService{s: s}, &LibraryKeyService{s: s}, &ApprovedPartService{s: s}
}

// read returns library's config, as draft leaves it when draft is set.
func (s *sections) read(ctx context.Context, library, draft string) (*webapi.LibraryConfig, error) {
	if !strings.HasPrefix(library, "libraries/") {
		return nil, fmt.Errorf("%w: %q is not libraries/{library}", ErrInvalidArgument, library)
	}
	p, err := s.readPack(ctx, library, draft)
	if err != nil {
		return nil, err
	}
	return orLibrary(p.library), nil
}

// write adds the operations edit makes to one of library's drafts, as writePack does.
func (s *sections) write(ctx context.Context, library, draft string, edit func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error)) (*webapi.LibraryConfig, error) {
	p, err := s.writePack(ctx, library, draft, func(p packConfig) ([]*webapi.PackOperation, error) {
		return edit(proto.Clone(orLibrary(p.library)).(*webapi.LibraryConfig))
	})
	if err != nil {
		return nil, err
	}
	return p.library, nil
}

// BomMappingService edits a library's BOM mapping, "libraries/{library}/bomMapping", through its
// drafts.
type BomMappingService struct {
	webapiconnect.UnimplementedBomMappingServiceHandler
	s *sections
}

// bomParent splits "libraries/{library}/bomMapping" into its library.
func bomParent(name string) (string, error) {
	lib, ok := strings.CutSuffix(name, "/bomMapping")
	if !ok || !strings.HasPrefix(lib, "libraries/") || !validDraftParent(lib) {
		return "", fmt.Errorf("%w: %q is not libraries/{library}/bomMapping", ErrInvalidArgument, name)
	}
	return lib, nil
}

func bomOf(name string, cfg *webapi.LibraryConfig) *webapi.LibraryBomMapping {
	m := cfg.GetBom()
	if m == nil {
		m = &configpb.BomMapping{}
	}
	return &webapi.LibraryBomMapping{Name: name, Mapping: m}
}

// GetBomMapping returns a library's BOM mapping, empty when it maps no BOM.
func (b *BomMappingService) GetBomMapping(ctx context.Context, req *webapi.GetBomMappingRequest) (*webapi.LibraryBomMapping, error) {
	lib, err := bomParent(req.GetName())
	if err != nil {
		return nil, err
	}
	cfg, err := b.s.read(ctx, lib, req.GetDraft())
	if err != nil {
		return nil, err
	}
	return bomOf(req.GetName(), cfg), nil
}

// BatchGetBomMappings returns several libraries' BOM mappings, in the order of names.
func (b *BomMappingService) BatchGetBomMappings(ctx context.Context, req *webapi.BatchGetBomMappingsRequest) (*webapi.BatchGetBomMappingsResponse, error) {
	out := &webapi.BatchGetBomMappingsResponse{}
	for _, n := range req.GetNames() {
		m, err := b.GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: n})
		if err != nil {
			return nil, err
		}
		out.BomMappings = append(out.BomMappings, m)
	}
	return out, nil
}

// UpdateBomMapping writes the fields update_mask names into the draft.
func (b *BomMappingService) UpdateBomMapping(ctx context.Context, req *webapi.UpdateBomMappingRequest) (*webapi.LibraryBomMapping, error) {
	name := req.GetBomMapping().GetName()
	lib, err := bomParent(name)
	if err != nil {
		return nil, err
	}
	cfg, err := b.s.write(ctx, lib, req.GetDraft(), func(cfg *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		in := req.GetBomMapping().GetMapping()
		if in == nil {
			in = &configpb.BomMapping{}
		}
		m, err := merged(bomOf(name, cfg).GetMapping(), in, "mapping", req.GetUpdateMask().GetPaths())
		if err != nil {
			return nil, err
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutBomMapping{PutBomMapping: m}}}, nil
	})
	if err != nil {
		return nil, err
	}
	return bomOf(name, cfg), nil
}

// LibraryAssignmentService edits a library's assignments,
// "libraries/{library}/assignments/{assignment}", through its drafts.
type LibraryAssignmentService struct {
	webapiconnect.UnimplementedLibraryAssignmentServiceHandler
	s *sections
}

func findAssignment(cfg *webapi.LibraryConfig, id string) *configpb.Assignment {
	for _, a := range cfg.GetLexicon().GetAssign() {
		if a.GetName() == id {
			return a
		}
	}
	return nil
}

// GetLibraryAssignment returns one assignment of a library.
func (a *LibraryAssignmentService) GetLibraryAssignment(ctx context.Context, req *webapi.GetLibraryAssignmentRequest) (*webapi.LibraryAssignment, error) {
	lib, id, err := childOf(req.GetName(), "libraries/", "assignments")
	if err != nil {
		return nil, err
	}
	cfg, err := a.s.read(ctx, lib, req.GetDraft())
	if err != nil {
		return nil, err
	}
	if x := findAssignment(cfg, id); x != nil {
		return &webapi.LibraryAssignment{Name: req.GetName(), Assignment: x}, nil
	}
	return nil, fmt.Errorf("%w: %s has no assignment %s", ErrNotFound, lib, id)
}

// ListLibraryAssignments lists a library's assignments in its lexicon's order. The page token is the
// next page's first index.
func (a *LibraryAssignmentService) ListLibraryAssignments(ctx context.Context, req *webapi.ListLibraryAssignmentsRequest) (*webapi.ListLibraryAssignmentsResponse, error) {
	cfg, err := a.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	all := cfg.GetLexicon().GetAssign()
	idx, next := paginate(len(all), req.GetPageSize(), req.GetPageToken(), orderedAt(len(all)))
	out := &webapi.ListLibraryAssignmentsResponse{NextPageToken: next}
	for _, i := range idx {
		out.Assignments = append(out.Assignments, &webapi.LibraryAssignment{Name: req.GetParent() + "/assignments/" + all[i].GetName(), Assignment: all[i]})
	}
	return out, nil
}

// BatchGetLibraryAssignments returns the assignments names lists, in that order.
func (a *LibraryAssignmentService) BatchGetLibraryAssignments(ctx context.Context, req *webapi.BatchGetLibraryAssignmentsRequest) (*webapi.BatchGetLibraryAssignmentsResponse, error) {
	cfg, err := a.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchGetLibraryAssignmentsResponse{}
	for _, n := range req.GetNames() {
		lib, id, err := childOf(n, "libraries/", "assignments")
		if err != nil {
			return nil, err
		}
		x := findAssignment(cfg, id)
		if lib != req.GetParent() || x == nil {
			return nil, fmt.Errorf("%w: %s has no assignment %s", ErrNotFound, req.GetParent(), n)
		}
		out.Assignments = append(out.Assignments, &webapi.LibraryAssignment{Name: n, Assignment: x})
	}
	return out, nil
}

// CreateLibraryAssignment adds an assignment at the end of the lexicon, in the draft.
func (a *LibraryAssignmentService) CreateLibraryAssignment(ctx context.Context, req *webapi.CreateLibraryAssignmentRequest) (*webapi.LibraryAssignment, error) {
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
	return &webapi.LibraryAssignment{Name: name, Assignment: findAssignment(cfg, id)}, nil
}

// assignmentOp is the operation one UpdateLibraryAssignmentRequest makes on cfg, checked against it.
func assignmentOp(cfg *webapi.LibraryConfig, req *webapi.UpdateLibraryAssignmentRequest) (*webapi.PackOperation, string, error) {
	_, id, err := childOf(req.GetAssignment().GetName(), "libraries/", "assignments")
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

// UpdateLibraryAssignment writes the fields update_mask names, in the draft.
func (a *LibraryAssignmentService) UpdateLibraryAssignment(ctx context.Context, req *webapi.UpdateLibraryAssignmentRequest) (*webapi.LibraryAssignment, error) {
	lib, _, err := childOf(req.GetAssignment().GetName(), "libraries/", "assignments")
	if err != nil {
		return nil, err
	}
	resp, err := a.BatchUpdateLibraryAssignments(ctx, &webapi.BatchUpdateLibraryAssignmentsRequest{Parent: lib, Draft: req.GetDraft(), Requests: []*webapi.UpdateLibraryAssignmentRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetAssignments()[0], nil
}

// DeleteLibraryAssignment removes an assignment, in the draft.
func (a *LibraryAssignmentService) DeleteLibraryAssignment(ctx context.Context, req *webapi.DeleteLibraryAssignmentRequest) (*emptypb.Empty, error) {
	lib, id, err := childOf(req.GetName(), "libraries/", "assignments")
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

// BatchUpdateLibraryAssignments applies several updates to one draft, in order, as one write.
func (a *LibraryAssignmentService) BatchUpdateLibraryAssignments(ctx context.Context, req *webapi.BatchUpdateLibraryAssignmentsRequest) (*webapi.BatchUpdateLibraryAssignmentsResponse, error) {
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
	out := &webapi.BatchUpdateLibraryAssignmentsResponse{}
	for _, id := range ids {
		out.Assignments = append(out.Assignments, &webapi.LibraryAssignment{Name: req.GetParent() + "/assignments/" + id, Assignment: findAssignment(cfg, id)})
	}
	return out, nil
}

// LibraryKeyService edits the keys a library's lexicon declares, "libraries/{library}/keys/{key}",
// through its drafts.
type LibraryKeyService struct {
	webapiconnect.UnimplementedLibraryKeyServiceHandler
	s *sections
}

// GetLibraryKey returns one key a library declares.
func (k *LibraryKeyService) GetLibraryKey(ctx context.Context, req *webapi.GetLibraryKeyRequest) (*webapi.LibraryKey, error) {
	lib, id, err := childOf(req.GetName(), "libraries/", "keys")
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
	return &webapi.LibraryKey{Name: req.GetName(), Spec: spec}, nil
}

// ListLibraryKeys lists the keys a library declares, in name order.
func (k *LibraryKeyService) ListLibraryKeys(ctx context.Context, req *webapi.ListLibraryKeysRequest) (*webapi.ListLibraryKeysResponse, error) {
	cfg, err := k.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	keys := cfg.GetLexicon().GetKeys()
	page, next := pageNames(sortedNames(keys, req.GetParent()+"/keys/"), req.GetPageSize(), req.GetPageToken())
	out := &webapi.ListLibraryKeysResponse{NextPageToken: next}
	for _, n := range page {
		out.Keys = append(out.Keys, &webapi.LibraryKey{Name: n, Spec: keys[strings.TrimPrefix(n, req.GetParent()+"/keys/")]})
	}
	return out, nil
}

// BatchGetLibraryKeys returns the keys names lists, in that order.
func (k *LibraryKeyService) BatchGetLibraryKeys(ctx context.Context, req *webapi.BatchGetLibraryKeysRequest) (*webapi.BatchGetLibraryKeysResponse, error) {
	cfg, err := k.s.read(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	out := &webapi.BatchGetLibraryKeysResponse{}
	for _, n := range req.GetNames() {
		lib, id, err := childOf(n, "libraries/", "keys")
		if err != nil {
			return nil, err
		}
		spec, ok := cfg.GetLexicon().GetKeys()[id]
		if lib != req.GetParent() || !ok {
			return nil, fmt.Errorf("%w: %s declares no key %s", ErrNotFound, req.GetParent(), n)
		}
		out.Keys = append(out.Keys, &webapi.LibraryKey{Name: n, Spec: spec})
	}
	return out, nil
}

// CreateLibraryKey declares a key, in the draft.
func (k *LibraryKeyService) CreateLibraryKey(ctx context.Context, req *webapi.CreateLibraryKeyRequest) (*webapi.LibraryKey, error) {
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
	return &webapi.LibraryKey{Name: name, Spec: cfg.GetLexicon().GetKeys()[id]}, nil
}

// keyOp is the operation one UpdateLibraryKeyRequest makes on cfg, checked against it.
func keyOp(cfg *webapi.LibraryConfig, req *webapi.UpdateLibraryKeyRequest) (*webapi.PackOperation, string, error) {
	lib, id, err := childOf(req.GetKey().GetName(), "libraries/", "keys")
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

// UpdateLibraryKey writes the fields update_mask names, in the draft.
func (k *LibraryKeyService) UpdateLibraryKey(ctx context.Context, req *webapi.UpdateLibraryKeyRequest) (*webapi.LibraryKey, error) {
	lib, _, err := childOf(req.GetKey().GetName(), "libraries/", "keys")
	if err != nil {
		return nil, err
	}
	resp, err := k.BatchUpdateLibraryKeys(ctx, &webapi.BatchUpdateLibraryKeysRequest{Parent: lib, Draft: req.GetDraft(), Requests: []*webapi.UpdateLibraryKeyRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetKeys()[0], nil
}

// DeleteLibraryKey removes a key, in the draft.
func (k *LibraryKeyService) DeleteLibraryKey(ctx context.Context, req *webapi.DeleteLibraryKeyRequest) (*emptypb.Empty, error) {
	lib, id, err := childOf(req.GetName(), "libraries/", "keys")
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

// BatchUpdateLibraryKeys applies several updates to one draft, in order, as one write.
func (k *LibraryKeyService) BatchUpdateLibraryKeys(ctx context.Context, req *webapi.BatchUpdateLibraryKeysRequest) (*webapi.BatchUpdateLibraryKeysResponse, error) {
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
	out := &webapi.BatchUpdateLibraryKeysResponse{}
	for _, id := range ids {
		out.Keys = append(out.Keys, &webapi.LibraryKey{Name: req.GetParent() + "/keys/" + id, Spec: cfg.GetLexicon().GetKeys()[id]})
	}
	return out, nil
}
