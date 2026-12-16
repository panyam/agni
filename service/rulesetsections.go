package service

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A rule set's parts are resources under it, each kind with a service of its own (agni issue 2647),
// as a library's sections are. Every write goes into one of the rule set's drafts, which apply checks
// as the rule set's load does, so a write that leaves an assert naming a kind the draft lacks is
// refused where it is made.

// NewRuleSetPartServices returns RuleSetEdgeClassService, RuleSetGroupKindService and
// RuleSetAssertService over drafts, which keeps the rule sets' drafts and reads the rule sets.
func NewRuleSetPartServices(drafts *PackDraftService) (*RuleSetEdgeClassService, *RuleSetGroupKindService, *RuleSetAssertService) {
	s := newSections(drafts)
	return &RuleSetEdgeClassService{s: s}, &RuleSetGroupKindService{s: s}, &RuleSetAssertService{s: s}
}

// ruleSet reads rule set's config, as draft leaves it when draft is set.
func (s *sections) ruleSet(ctx context.Context, ruleSet, draft string) (*webapi.RuleSetConfig, error) {
	if !strings.HasPrefix(ruleSet, "rulesets/") {
		return nil, fmt.Errorf("%w: %q is not rulesets/{rule_set}", ErrInvalidArgument, ruleSet)
	}
	p, err := s.readPack(ctx, ruleSet, draft)
	if err != nil {
		return nil, err
	}
	return orRuleSet(p.ruleSet), nil
}

// writeRuleSet adds the operations edit makes to one of ruleSet's drafts, as writePack does. edit
// gets a copy of the rule set as the draft leaves it, which it may change to see a batch's earlier
// requests.
func (s *sections) writeRuleSet(ctx context.Context, ruleSet, draft string, edit func(cfg *webapi.RuleSetConfig) ([]*webapi.PackOperation, error)) (*webapi.RuleSetConfig, error) {
	if !strings.HasPrefix(ruleSet, "rulesets/") {
		return nil, fmt.Errorf("%w: %q is not rulesets/{rule_set}", ErrInvalidArgument, ruleSet)
	}
	p, err := s.writePack(ctx, ruleSet, draft, func(p packConfig) ([]*webapi.PackOperation, error) {
		return edit(proto.Clone(orRuleSet(p.ruleSet)).(*webapi.RuleSetConfig))
	})
	if err != nil {
		return nil, err
	}
	return p.ruleSet, nil
}

// partKind is one kind of rule set part as its service handles it: its collection, how to find one
// in a config, and the operations that put and remove one.
type partKind[M proto.Message] struct {
	collection string // "edge-classes"
	noun       string // "edge class"
	root       string // the update_mask root, "edge_class"
	find       func(cfg *webapi.RuleSetConfig, id string) (M, bool)
	ids        func(cfg *webapi.RuleSetConfig) []string // in list order
	put        func(id string, m M) *webapi.PackOperation
	remove     func(id string) *webapi.PackOperation
	empty      func() M
}

func (k partKind[M]) split(name string) (ruleSet, id string, err error) {
	return childOf(name, "rulesets/", k.collection)
}

func (k partKind[M]) missing(ruleSet, id string) error {
	return fmt.Errorf("%w: %s has no %s %s", ErrNotFound, ruleSet, k.noun, id)
}

// get returns the part name names, read through draft.
func (k partKind[M]) get(ctx context.Context, s *sections, name, draft string) (M, error) {
	var zero M
	rs, id, err := k.split(name)
	if err != nil {
		return zero, err
	}
	cfg, err := s.ruleSet(ctx, rs, draft)
	if err != nil {
		return zero, err
	}
	m, ok := k.find(cfg, id)
	if !ok {
		return zero, k.missing(rs, id)
	}
	return m, nil
}

// list pages through parent's parts, read through draft, and returns each name with its part.
func (k partKind[M]) list(ctx context.Context, s *sections, req *webapi.ListRuleSetPartsRequest) ([]string, []M, string, error) {
	cfg, err := s.ruleSet(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, nil, "", err
	}
	ids := k.ids(cfg)
	idx, next := paginate(len(ids), req.GetPageSize(), req.GetPageToken(), orderedAt(len(ids)))
	names, parts := make([]string, 0, len(idx)), make([]M, 0, len(idx))
	for _, i := range idx {
		m, _ := k.find(cfg, ids[i])
		names, parts = append(names, req.GetParent()+"/"+k.collection+"/"+ids[i]), append(parts, m)
	}
	return names, parts, next, nil
}

// batchGet returns the parts names lists, in that order.
func (k partKind[M]) batchGet(ctx context.Context, s *sections, req *webapi.BatchGetRuleSetPartsRequest) ([]M, error) {
	cfg, err := s.ruleSet(ctx, req.GetParent(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	var out []M
	for _, n := range req.GetNames() {
		rs, id, err := k.split(n)
		if err != nil {
			return nil, err
		}
		m, ok := k.find(cfg, id)
		if rs != req.GetParent() || !ok {
			return nil, k.missing(req.GetParent(), id)
		}
		out = append(out, m)
	}
	return out, nil
}

// create adds a part with id, in the draft.
func (k partKind[M]) create(ctx context.Context, s *sections, parent, id, draft string, in M) (M, error) {
	var zero M
	if id == "" || strings.Contains(id, "/") {
		return zero, fmt.Errorf("%w: the %s's id %q must be a name with no '/'", ErrInvalidArgument, k.noun, id)
	}
	cfg, err := s.writeRuleSet(ctx, parent, draft, func(cfg *webapi.RuleSetConfig) ([]*webapi.PackOperation, error) {
		if _, ok := k.find(cfg, id); ok {
			return nil, fmt.Errorf("%w: %s/%s/%s exists", ErrAlreadyExists, parent, k.collection, id)
		}
		return []*webapi.PackOperation{k.put(id, in)}, nil
	})
	if err != nil {
		return zero, err
	}
	m, _ := k.find(cfg, id)
	return m, nil
}

// update is one request of a batch update: the part's name, its fields, the mask and allow_missing.
type update[M proto.Message] struct {
	name, draft  string
	in           M
	paths        []string
	allowMissing bool
}

// batchUpdate applies updates in order to one draft, and returns the written parts' ids.
func (k partKind[M]) batchUpdate(ctx context.Context, s *sections, parent, draft string, ups []update[M]) (*webapi.RuleSetConfig, []string, error) {
	var ids []string
	cfg, err := s.writeRuleSet(ctx, parent, draft, func(cfg *webapi.RuleSetConfig) ([]*webapi.PackOperation, error) {
		var ops []*webapi.PackOperation
		for _, u := range ups {
			if err := sameBatch(parent, draft, u.name, u.draft); err != nil {
				return nil, err
			}
			_, id, err := k.split(u.name)
			if err != nil {
				return nil, err
			}
			cur, ok := k.find(cfg, id)
			if !ok {
				if !u.allowMissing {
					return nil, k.missing(parent, id)
				}
				cur = k.empty()
			}
			out, err := merged(cur, u.in, k.root, u.paths)
			if err != nil {
				return nil, err
			}
			op := k.put(id, out)
			// A later request in the batch reads what an earlier one wrote.
			if err := applyRuleSetOp(cfg, op); err != nil {
				return nil, err
			}
			ops, ids = append(ops, op), append(ids, id)
		}
		return ops, nil
	})
	return cfg, ids, err
}

// remove deletes the part name names, in the draft.
func (k partKind[M]) del(ctx context.Context, s *sections, name, draft string) error {
	rs, id, err := k.split(name)
	if err != nil {
		return err
	}
	_, err = s.writeRuleSet(ctx, rs, draft, func(cfg *webapi.RuleSetConfig) ([]*webapi.PackOperation, error) {
		if _, ok := k.find(cfg, id); !ok {
			return nil, k.missing(rs, id)
		}
		return []*webapi.PackOperation{k.remove(id)}, nil
	})
	return err
}

var edgeClasses = partKind[*configpb.EdgeClass]{
	collection: "edge-classes", noun: "edge class", root: "edge_class",
	find: func(cfg *webapi.RuleSetConfig, id string) (*configpb.EdgeClass, bool) {
		e, ok := cfg.GetEdgeClasses()[id]
		return e, ok
	},
	ids: func(cfg *webapi.RuleSetConfig) []string { return slices.Sorted(maps.Keys(cfg.GetEdgeClasses())) },
	put: func(id string, m *configpb.EdgeClass) *webapi.PackOperation {
		return &webapi.PackOperation{Op: &webapi.PackOperation_PutEdgeClass{PutEdgeClass: &webapi.NamedEdgeClass{Name: id, EdgeClass: m}}}
	},
	remove: func(id string) *webapi.PackOperation {
		return &webapi.PackOperation{Op: &webapi.PackOperation_RemoveEdgeClass{RemoveEdgeClass: id}}
	},
	empty: func() *configpb.EdgeClass { return &configpb.EdgeClass{} },
}

var groupKinds = partKind[*configpb.GroupKind]{
	collection: "group-kinds", noun: "group kind", root: "group_kind",
	find: func(cfg *webapi.RuleSetConfig, id string) (*configpb.GroupKind, bool) {
		g, ok := cfg.GetGroupKinds()[id]
		return g, ok
	},
	ids: func(cfg *webapi.RuleSetConfig) []string { return slices.Sorted(maps.Keys(cfg.GetGroupKinds())) },
	put: func(id string, m *configpb.GroupKind) *webapi.PackOperation {
		return &webapi.PackOperation{Op: &webapi.PackOperation_PutGroupKind{PutGroupKind: &webapi.NamedGroupKind{Name: id, GroupKind: m}}}
	},
	remove: func(id string) *webapi.PackOperation {
		return &webapi.PackOperation{Op: &webapi.PackOperation_RemoveGroupKind{RemoveGroupKind: id}}
	},
	empty: func() *configpb.GroupKind { return &configpb.GroupKind{} },
}

var asserts = partKind[*configpb.Assert]{
	collection: "asserts", noun: "assert", root: "assertion",
	find: func(cfg *webapi.RuleSetConfig, id string) (*configpb.Assert, bool) {
		i := slices.IndexFunc(cfg.GetAsserts(), func(a *configpb.Assert) bool { return a.GetName() == id })
		if i < 0 {
			return nil, false
		}
		return cfg.GetAsserts()[i], true
	},
	ids: func(cfg *webapi.RuleSetConfig) []string {
		out := make([]string, 0, len(cfg.GetAsserts()))
		for _, a := range cfg.GetAsserts() {
			out = append(out, a.GetName())
		}
		return out
	},
	put: func(id string, m *configpb.Assert) *webapi.PackOperation {
		a := proto.Clone(m).(*configpb.Assert)
		a.Name = id
		return &webapi.PackOperation{Op: &webapi.PackOperation_PutAssert{PutAssert: a}}
	},
	remove: func(id string) *webapi.PackOperation {
		return &webapi.PackOperation{Op: &webapi.PackOperation_RemoveAssert{RemoveAssert: id}}
	},
	empty: func() *configpb.Assert { return &configpb.Assert{} },
}

// RuleSetEdgeClassService edits a rule set's edge classes,
// "rulesets/{rule_set}/edge-classes/{class}", through its drafts.
type RuleSetEdgeClassService struct {
	webapiconnect.UnimplementedRuleSetEdgeClassServiceHandler
	s *sections
}

func edgeClassOf(name string, m *configpb.EdgeClass) *webapi.RuleSetEdgeClass {
	return &webapi.RuleSetEdgeClass{Name: name, EdgeClass: m}
}

// GetRuleSetEdgeClass returns one edge class of a rule set.
func (e *RuleSetEdgeClassService) GetRuleSetEdgeClass(ctx context.Context, req *webapi.GetRuleSetPartRequest) (*webapi.RuleSetEdgeClass, error) {
	m, err := edgeClasses.get(ctx, e.s, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	return edgeClassOf(req.GetName(), m), nil
}

// ListRuleSetEdgeClasses lists a rule set's edge classes in name order.
func (e *RuleSetEdgeClassService) ListRuleSetEdgeClasses(ctx context.Context, req *webapi.ListRuleSetPartsRequest) (*webapi.ListRuleSetEdgeClassesResponse, error) {
	names, parts, next, err := edgeClasses.list(ctx, e.s, req)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetEdgeClassesResponse{NextPageToken: next}
	for i, n := range names {
		out.EdgeClasses = append(out.EdgeClasses, edgeClassOf(n, parts[i]))
	}
	return out, nil
}

// BatchGetRuleSetEdgeClasses returns the edge classes names lists, in that order.
func (e *RuleSetEdgeClassService) BatchGetRuleSetEdgeClasses(ctx context.Context, req *webapi.BatchGetRuleSetPartsRequest) (*webapi.ListRuleSetEdgeClassesResponse, error) {
	parts, err := edgeClasses.batchGet(ctx, e.s, req)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetEdgeClassesResponse{}
	for i, m := range parts {
		out.EdgeClasses = append(out.EdgeClasses, edgeClassOf(req.GetNames()[i], m))
	}
	return out, nil
}

// CreateRuleSetEdgeClass declares an edge class, in the draft.
func (e *RuleSetEdgeClassService) CreateRuleSetEdgeClass(ctx context.Context, req *webapi.CreateRuleSetEdgeClassRequest) (*webapi.RuleSetEdgeClass, error) {
	in := req.GetEdgeClass().GetEdgeClass()
	if in == nil {
		in = &configpb.EdgeClass{}
	}
	m, err := edgeClasses.create(ctx, e.s, req.GetParent(), req.GetEdgeClassId(), req.GetDraft(), in)
	if err != nil {
		return nil, err
	}
	return edgeClassOf(req.GetParent()+"/edge-classes/"+req.GetEdgeClassId(), m), nil
}

// UpdateRuleSetEdgeClass writes the fields update_mask names, in the draft.
func (e *RuleSetEdgeClassService) UpdateRuleSetEdgeClass(ctx context.Context, req *webapi.UpdateRuleSetEdgeClassRequest) (*webapi.RuleSetEdgeClass, error) {
	rs, _, err := edgeClasses.split(req.GetEdgeClass().GetName())
	if err != nil {
		return nil, err
	}
	resp, err := e.BatchUpdateRuleSetEdgeClasses(ctx, &webapi.BatchUpdateRuleSetEdgeClassesRequest{Parent: rs, Draft: req.GetDraft(), Requests: []*webapi.UpdateRuleSetEdgeClassRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetEdgeClasses()[0], nil
}

// DeleteRuleSetEdgeClass removes an edge class, in the draft.
func (e *RuleSetEdgeClassService) DeleteRuleSetEdgeClass(ctx context.Context, req *webapi.DeleteRuleSetPartRequest) (*emptypb.Empty, error) {
	return emptied(edgeClasses.del(ctx, e.s, req.GetName(), req.GetDraft()))
}

// BatchUpdateRuleSetEdgeClasses applies several updates to one draft, in order, as one write.
func (e *RuleSetEdgeClassService) BatchUpdateRuleSetEdgeClasses(ctx context.Context, req *webapi.BatchUpdateRuleSetEdgeClassesRequest) (*webapi.ListRuleSetEdgeClassesResponse, error) {
	var ups []update[*configpb.EdgeClass]
	for _, r := range req.GetRequests() {
		in := r.GetEdgeClass().GetEdgeClass()
		if in == nil {
			in = &configpb.EdgeClass{}
		}
		ups = append(ups, update[*configpb.EdgeClass]{name: r.GetEdgeClass().GetName(), draft: r.GetDraft(), in: in, paths: r.GetUpdateMask().GetPaths(), allowMissing: r.GetAllowMissing()})
	}
	cfg, ids, err := edgeClasses.batchUpdate(ctx, e.s, req.GetParent(), req.GetDraft(), ups)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetEdgeClassesResponse{}
	for _, id := range ids {
		m, _ := edgeClasses.find(cfg, id)
		out.EdgeClasses = append(out.EdgeClasses, edgeClassOf(req.GetParent()+"/edge-classes/"+id, m))
	}
	return out, nil
}

// RuleSetGroupKindService edits a rule set's group kinds, "rulesets/{rule_set}/group-kinds/{kind}",
// through its drafts.
type RuleSetGroupKindService struct {
	webapiconnect.UnimplementedRuleSetGroupKindServiceHandler
	s *sections
}

func groupKindOf(name string, m *configpb.GroupKind) *webapi.RuleSetGroupKind {
	return &webapi.RuleSetGroupKind{Name: name, GroupKind: m}
}

// GetRuleSetGroupKind returns one group kind of a rule set.
func (g *RuleSetGroupKindService) GetRuleSetGroupKind(ctx context.Context, req *webapi.GetRuleSetPartRequest) (*webapi.RuleSetGroupKind, error) {
	m, err := groupKinds.get(ctx, g.s, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	return groupKindOf(req.GetName(), m), nil
}

// ListRuleSetGroupKinds lists a rule set's group kinds in name order.
func (g *RuleSetGroupKindService) ListRuleSetGroupKinds(ctx context.Context, req *webapi.ListRuleSetPartsRequest) (*webapi.ListRuleSetGroupKindsResponse, error) {
	names, parts, next, err := groupKinds.list(ctx, g.s, req)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetGroupKindsResponse{NextPageToken: next}
	for i, n := range names {
		out.GroupKinds = append(out.GroupKinds, groupKindOf(n, parts[i]))
	}
	return out, nil
}

// BatchGetRuleSetGroupKinds returns the group kinds names lists, in that order.
func (g *RuleSetGroupKindService) BatchGetRuleSetGroupKinds(ctx context.Context, req *webapi.BatchGetRuleSetPartsRequest) (*webapi.ListRuleSetGroupKindsResponse, error) {
	parts, err := groupKinds.batchGet(ctx, g.s, req)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetGroupKindsResponse{}
	for i, m := range parts {
		out.GroupKinds = append(out.GroupKinds, groupKindOf(req.GetNames()[i], m))
	}
	return out, nil
}

// CreateRuleSetGroupKind declares a group kind, in the draft.
func (g *RuleSetGroupKindService) CreateRuleSetGroupKind(ctx context.Context, req *webapi.CreateRuleSetGroupKindRequest) (*webapi.RuleSetGroupKind, error) {
	in := req.GetGroupKind().GetGroupKind()
	if in == nil {
		in = &configpb.GroupKind{}
	}
	m, err := groupKinds.create(ctx, g.s, req.GetParent(), req.GetGroupKindId(), req.GetDraft(), in)
	if err != nil {
		return nil, err
	}
	return groupKindOf(req.GetParent()+"/group-kinds/"+req.GetGroupKindId(), m), nil
}

// UpdateRuleSetGroupKind writes the fields update_mask names, in the draft.
func (g *RuleSetGroupKindService) UpdateRuleSetGroupKind(ctx context.Context, req *webapi.UpdateRuleSetGroupKindRequest) (*webapi.RuleSetGroupKind, error) {
	rs, _, err := groupKinds.split(req.GetGroupKind().GetName())
	if err != nil {
		return nil, err
	}
	resp, err := g.BatchUpdateRuleSetGroupKinds(ctx, &webapi.BatchUpdateRuleSetGroupKindsRequest{Parent: rs, Draft: req.GetDraft(), Requests: []*webapi.UpdateRuleSetGroupKindRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetGroupKinds()[0], nil
}

// DeleteRuleSetGroupKind removes a group kind, in the draft.
func (g *RuleSetGroupKindService) DeleteRuleSetGroupKind(ctx context.Context, req *webapi.DeleteRuleSetPartRequest) (*emptypb.Empty, error) {
	return emptied(groupKinds.del(ctx, g.s, req.GetName(), req.GetDraft()))
}

// BatchUpdateRuleSetGroupKinds applies several updates to one draft, in order, as one write.
func (g *RuleSetGroupKindService) BatchUpdateRuleSetGroupKinds(ctx context.Context, req *webapi.BatchUpdateRuleSetGroupKindsRequest) (*webapi.ListRuleSetGroupKindsResponse, error) {
	var ups []update[*configpb.GroupKind]
	for _, r := range req.GetRequests() {
		in := r.GetGroupKind().GetGroupKind()
		if in == nil {
			in = &configpb.GroupKind{}
		}
		ups = append(ups, update[*configpb.GroupKind]{name: r.GetGroupKind().GetName(), draft: r.GetDraft(), in: in, paths: r.GetUpdateMask().GetPaths(), allowMissing: r.GetAllowMissing()})
	}
	cfg, ids, err := groupKinds.batchUpdate(ctx, g.s, req.GetParent(), req.GetDraft(), ups)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetGroupKindsResponse{}
	for _, id := range ids {
		m, _ := groupKinds.find(cfg, id)
		out.GroupKinds = append(out.GroupKinds, groupKindOf(req.GetParent()+"/group-kinds/"+id, m))
	}
	return out, nil
}

// RuleSetAssertService edits a rule set's asserts, "rulesets/{rule_set}/asserts/{assert}", through
// its drafts.
type RuleSetAssertService struct {
	webapiconnect.UnimplementedRuleSetAssertServiceHandler
	s *sections
}

func assertOf(name string, m *configpb.Assert) *webapi.RuleSetAssert {
	return &webapi.RuleSetAssert{Name: name, Assertion: m}
}

// GetRuleSetAssert returns one assert of a rule set.
func (a *RuleSetAssertService) GetRuleSetAssert(ctx context.Context, req *webapi.GetRuleSetPartRequest) (*webapi.RuleSetAssert, error) {
	m, err := asserts.get(ctx, a.s, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	return assertOf(req.GetName(), m), nil
}

// ListRuleSetAsserts lists a rule set's asserts in its own order.
func (a *RuleSetAssertService) ListRuleSetAsserts(ctx context.Context, req *webapi.ListRuleSetPartsRequest) (*webapi.ListRuleSetAssertsResponse, error) {
	names, parts, next, err := asserts.list(ctx, a.s, req)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetAssertsResponse{NextPageToken: next}
	for i, n := range names {
		out.Asserts = append(out.Asserts, assertOf(n, parts[i]))
	}
	return out, nil
}

// BatchGetRuleSetAsserts returns the asserts names lists, in that order.
func (a *RuleSetAssertService) BatchGetRuleSetAsserts(ctx context.Context, req *webapi.BatchGetRuleSetPartsRequest) (*webapi.ListRuleSetAssertsResponse, error) {
	parts, err := asserts.batchGet(ctx, a.s, req)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetAssertsResponse{}
	for i, m := range parts {
		out.Asserts = append(out.Asserts, assertOf(req.GetNames()[i], m))
	}
	return out, nil
}

// CreateRuleSetAssert adds an assert at the end, in the draft.
func (a *RuleSetAssertService) CreateRuleSetAssert(ctx context.Context, req *webapi.CreateRuleSetAssertRequest) (*webapi.RuleSetAssert, error) {
	in := req.GetAssertion().GetAssertion()
	if in == nil {
		in = &configpb.Assert{}
	}
	if in.GetName() != "" && in.GetName() != req.GetAssertId() {
		return nil, fmt.Errorf("%w: assertion.name %q differs from assert_id %q", ErrInvalidArgument, in.GetName(), req.GetAssertId())
	}
	m, err := asserts.create(ctx, a.s, req.GetParent(), req.GetAssertId(), req.GetDraft(), in)
	if err != nil {
		return nil, err
	}
	return assertOf(req.GetParent()+"/asserts/"+req.GetAssertId(), m), nil
}

// UpdateRuleSetAssert writes the fields update_mask names, in the draft, keeping the assert's place.
func (a *RuleSetAssertService) UpdateRuleSetAssert(ctx context.Context, req *webapi.UpdateRuleSetAssertRequest) (*webapi.RuleSetAssert, error) {
	rs, _, err := asserts.split(req.GetAssertion().GetName())
	if err != nil {
		return nil, err
	}
	resp, err := a.BatchUpdateRuleSetAsserts(ctx, &webapi.BatchUpdateRuleSetAssertsRequest{Parent: rs, Draft: req.GetDraft(), Requests: []*webapi.UpdateRuleSetAssertRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetAsserts()[0], nil
}

// DeleteRuleSetAssert removes an assert, in the draft.
func (a *RuleSetAssertService) DeleteRuleSetAssert(ctx context.Context, req *webapi.DeleteRuleSetPartRequest) (*emptypb.Empty, error) {
	return emptied(asserts.del(ctx, a.s, req.GetName(), req.GetDraft()))
}

// BatchUpdateRuleSetAsserts applies several updates to one draft, in order, as one write.
func (a *RuleSetAssertService) BatchUpdateRuleSetAsserts(ctx context.Context, req *webapi.BatchUpdateRuleSetAssertsRequest) (*webapi.ListRuleSetAssertsResponse, error) {
	var ups []update[*configpb.Assert]
	for _, r := range req.GetRequests() {
		in := r.GetAssertion().GetAssertion()
		if in == nil {
			in = &configpb.Assert{}
		}
		ups = append(ups, update[*configpb.Assert]{name: r.GetAssertion().GetName(), draft: r.GetDraft(), in: in, paths: r.GetUpdateMask().GetPaths(), allowMissing: r.GetAllowMissing()})
	}
	cfg, ids, err := asserts.batchUpdate(ctx, a.s, req.GetParent(), req.GetDraft(), ups)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListRuleSetAssertsResponse{}
	for _, id := range ids {
		m, _ := asserts.find(cfg, id)
		out.Asserts = append(out.Asserts, assertOf(req.GetParent()+"/asserts/"+id, m))
	}
	return out, nil
}
