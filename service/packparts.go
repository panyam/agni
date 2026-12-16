package service

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v3"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A pack stays one versioned document, and these rpcs read it part by part (agni 2421). Each part is
// a read-only child named by the part's own name within the pack. A library's parts are read and
// edited through their section services instead (librarysections.go, agni 2638).

// childOf splits "libraries/{library}/assignments/{assignment}" into the parent and the part's id,
// checking the collection. A name of another shape is INVALID_ARGUMENT.
func childOf(name, parentPrefix, collection string) (parent, id string, err error) {
	rest, ok := strings.CutPrefix(name, parentPrefix)
	parts := strings.Split(rest, "/")
	if !ok || len(parts) != 3 || parts[0] == "" || parts[1] != collection || parts[2] == "" {
		return "", "", fmt.Errorf("%w: %q is not %s{id}/%s/{%s}", ErrInvalidArgument, name, parentPrefix, collection, strings.TrimSuffix(collection, "s"))
	}
	return parentPrefix + parts[0], parts[2], nil
}

// pageNames pages a sorted list of child names.
func pageNames(names []string, pageSize int32, pageToken string) ([]string, string) {
	idx, next := paginate(len(names), pageSize, pageToken, func(i int) string { return names[i] })
	out := make([]string, len(idx))
	for i, j := range idx {
		out[i] = names[j]
	}
	return out, next
}

// orderedAt keys the i'th item of a list kept in its own order, so paginate pages it in that order:
// the key is the index, zero-padded, and the page token is the next page's first key.
func orderedAt(int) func(int) string {
	return func(i int) string { return fmt.Sprintf("%08d", i) }
}

// sortedNames is each map key with prefix, in name order.
func sortedNames[V any](m map[string]V, prefix string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, prefix+k)
	}
	sort.Strings(out)
	return out
}

func (s *RuleSetService) config(ctx context.Context, name string) (*webapi.RuleSetConfig, error) {
	p, err := s.k.Kept(ctx, name)
	if err != nil {
		return nil, err
	}
	return ruleSetOf(p).GetConfig(), nil
}

// ListRuleSetEdgeClasses lists a rule set's edge classes in name order.
func (s *RuleSetService) ListRuleSetEdgeClasses(ctx context.Context, req *webapi.ListRuleSetPartsRequest) (*webapi.ListRuleSetEdgeClassesResponse, error) {
	cfg, err := s.config(ctx, req.GetParent())
	if err != nil {
		return nil, err
	}
	prefix := req.GetParent() + "/edge-classes/"
	page, next := pageNames(sortedNames(cfg.GetEdgeClasses(), prefix), req.GetPageSize(), req.GetPageToken())
	out := &webapi.ListRuleSetEdgeClassesResponse{NextPageToken: next}
	for _, n := range page {
		out.EdgeClasses = append(out.EdgeClasses, &webapi.RuleSetEdgeClass{Name: n, EdgeClass: cfg.GetEdgeClasses()[strings.TrimPrefix(n, prefix)]})
	}
	return out, nil
}

// GetRuleSetEdgeClass returns one edge class of a rule set.
func (s *RuleSetService) GetRuleSetEdgeClass(ctx context.Context, req *webapi.GetRuleSetPartRequest) (*webapi.RuleSetEdgeClass, error) {
	parent, id, err := childOf(req.GetName(), "rulesets/", "edge-classes")
	if err != nil {
		return nil, err
	}
	cfg, err := s.config(ctx, parent)
	if err != nil {
		return nil, err
	}
	e, ok := cfg.GetEdgeClasses()[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s has no edge class %s", ErrNotFound, parent, id)
	}
	return &webapi.RuleSetEdgeClass{Name: req.GetName(), EdgeClass: e}, nil
}

// ListRuleSetGroupKinds lists a rule set's group kinds in name order.
func (s *RuleSetService) ListRuleSetGroupKinds(ctx context.Context, req *webapi.ListRuleSetPartsRequest) (*webapi.ListRuleSetGroupKindsResponse, error) {
	cfg, err := s.config(ctx, req.GetParent())
	if err != nil {
		return nil, err
	}
	prefix := req.GetParent() + "/group-kinds/"
	page, next := pageNames(sortedNames(cfg.GetGroupKinds(), prefix), req.GetPageSize(), req.GetPageToken())
	out := &webapi.ListRuleSetGroupKindsResponse{NextPageToken: next}
	for _, n := range page {
		out.GroupKinds = append(out.GroupKinds, &webapi.RuleSetGroupKind{Name: n, GroupKind: cfg.GetGroupKinds()[strings.TrimPrefix(n, prefix)]})
	}
	return out, nil
}

// GetRuleSetGroupKind returns one group kind of a rule set.
func (s *RuleSetService) GetRuleSetGroupKind(ctx context.Context, req *webapi.GetRuleSetPartRequest) (*webapi.RuleSetGroupKind, error) {
	parent, id, err := childOf(req.GetName(), "rulesets/", "group-kinds")
	if err != nil {
		return nil, err
	}
	cfg, err := s.config(ctx, parent)
	if err != nil {
		return nil, err
	}
	g, ok := cfg.GetGroupKinds()[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s has no group kind %s", ErrNotFound, parent, id)
	}
	return &webapi.RuleSetGroupKind{Name: req.GetName(), GroupKind: g}, nil
}

// ListRuleSetAsserts lists a rule set's asserts in its own order.
func (s *RuleSetService) ListRuleSetAsserts(ctx context.Context, req *webapi.ListRuleSetPartsRequest) (*webapi.ListRuleSetAssertsResponse, error) {
	cfg, err := s.config(ctx, req.GetParent())
	if err != nil {
		return nil, err
	}
	all := cfg.GetAsserts()
	idx, next := paginate(len(all), req.GetPageSize(), req.GetPageToken(), orderedAt(len(all)))
	out := &webapi.ListRuleSetAssertsResponse{NextPageToken: next}
	for _, i := range idx {
		out.Asserts = append(out.Asserts, &webapi.RuleSetAssert{Name: req.GetParent() + "/asserts/" + all[i].GetName(), Assertion: all[i]})
	}
	return out, nil
}

// GetRuleSetAssert returns one assert of a rule set.
func (s *RuleSetService) GetRuleSetAssert(ctx context.Context, req *webapi.GetRuleSetPartRequest) (*webapi.RuleSetAssert, error) {
	parent, id, err := childOf(req.GetName(), "rulesets/", "asserts")
	if err != nil {
		return nil, err
	}
	cfg, err := s.config(ctx, parent)
	if err != nil {
		return nil, err
	}
	for _, a := range cfg.GetAsserts() {
		if a.GetName() == id {
			return &webapi.RuleSetAssert{Name: req.GetName(), Assertion: a}, nil
		}
	}
	return nil, fmt.Errorf("%w: %s has no assert %s", ErrNotFound, parent, id)
}

// RenderLibrary writes a library as the project.yaml that holds it: its name, title, symbol and
// library folders, BOM mapping, lexicon and approved parts.
func (s *LibraryService) RenderLibrary(ctx context.Context, req *webapi.RenderLibraryRequest) (*webapi.RenderedPack, error) {
	id, title, cfg := strings.TrimPrefix(req.GetName(), "libraries/"), req.GetTitle(), req.GetConfig()
	if req.GetName() != "" {
		p, err := s.k.Kept(ctx, req.GetName())
		if err != nil {
			return nil, err
		}
		lib := libraryOf(p)
		title, cfg = lib.GetTitle(), lib.GetConfig()
	} else if cfg == nil {
		return nil, fmt.Errorf("%w: RenderLibrary needs a name or a config", ErrInvalidArgument)
	}
	var conv proto.Message
	if cfg.GetLexicon() != nil {
		conv = &configpb.NamingConvention{Lexicon: cfg.GetLexicon()}
	}
	return renderPack(id, title, []packSection{
		{"symbols", cfg.GetSymbolPathUris()}, {"lib", cfg.GetLibraryUris()},
		{"bom_mapping", cfg.GetBom()}, {"conventions", conv}, {"approved_parts", messages(yamlApprovedParts(cfg.GetApprovedParts()))},
	})
}

// yamlApprovedParts is parts as project.yaml writes them: an id that its part number, path-escaped,
// already gives is left out (agni issue 2645).
func yamlApprovedParts(parts []*ir.ApprovedPart) []*ir.ApprovedPart {
	out := make([]*ir.ApprovedPart, len(parts))
	for i, ap := range parts {
		out[i] = ap
		if ap.GetId() != "" && ap.GetId() == url.PathEscape(ap.GetPartNumber()) {
			c := proto.Clone(ap).(*ir.ApprovedPart)
			c.Id = ""
			out[i] = c
		}
	}
	return out
}

// messages is each item of list as a proto.Message, for a packSection.
func messages[M proto.Message](list []M) []proto.Message {
	out := make([]proto.Message, len(list))
	for i, m := range list {
		out[i] = m
	}
	return out
}

// RenderRuleSet writes a rule set as the project.yaml that holds it.
func (s *RuleSetService) RenderRuleSet(ctx context.Context, req *webapi.RenderRuleSetRequest) (*webapi.RenderedPack, error) {
	id, title, cfg := strings.TrimPrefix(req.GetName(), "rulesets/"), req.GetTitle(), req.GetConfig()
	if req.GetName() != "" {
		p, err := s.k.Kept(ctx, req.GetName())
		if err != nil {
			return nil, err
		}
		rs := ruleSetOf(p)
		title, cfg = rs.GetTitle(), rs.GetConfig()
	} else if cfg == nil {
		return nil, fmt.Errorf("%w: RenderRuleSet needs a name or a config", ErrInvalidArgument)
	}
	var conv proto.Message
	if cfg.GetNamingNamespace() != "" || len(cfg.GetNamingRules()) > 0 {
		conv = &configpb.NamingConvention{Name: cfg.GetNamingNamespace(), Rules: cfg.GetNamingRules()}
	}
	parts := &webapi.AnalysisConfig{EdgeClasses: cfg.GetEdgeClasses(), GroupKinds: cfg.GetGroupKinds(), Asserts: cfg.GetAsserts()}
	return renderPack(id, title, []packSection{
		{"rules", cfg.GetRuleUris()}, {"queries", cfg.GetQuerySetUris()}, {"profiles", cfg.GetProfileUris()},
		{"datasheets", cfg.GetDatasheetUris()}, {"conventions", conv}, {"", parts},
	})
}

// packSection is one top-level key of a rendered project.yaml: a list of paths, or a message or list
// of messages written with the field names the YAML binding reads. A message with no key spreads its fields at the top.
type packSection struct {
	key   string
	value any
}

func renderPack(id, title string, sections []packSection) (*webapi.RenderedPack, error) {
	doc := &yaml.Node{Kind: yaml.MappingNode}
	add := func(k string, v *yaml.Node) {
		doc.Content = append(doc.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, v)
	}
	if id != "" {
		add("name", &yaml.Node{Kind: yaml.ScalarNode, Value: id})
	}
	if title != "" {
		add("title", &yaml.Node{Kind: yaml.ScalarNode, Value: title})
	}
	for _, sec := range sections {
		switch v := sec.value.(type) {
		case []string:
			if len(v) == 0 {
				continue
			}
			list := &yaml.Node{Kind: yaml.SequenceNode}
			for _, p := range v {
				list.Content = append(list.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: p})
			}
			add(sec.key, list)
		case []proto.Message:
			if len(v) == 0 {
				continue
			}
			list := &yaml.Node{Kind: yaml.SequenceNode}
			for _, m := range v {
				n, err := protoNode(m)
				if err != nil {
					return nil, err
				}
				list.Content = append(list.Content, n)
			}
			add(sec.key, list)
		case proto.Message:
			if v == nil || !v.ProtoReflect().IsValid() || proto.Size(v) == 0 {
				continue
			}
			n, err := protoNode(v)
			if err != nil {
				return nil, err
			}
			if sec.key == "" {
				doc.Content = append(doc.Content, n.Content...)
				continue
			}
			add(sec.key, n)
		}
	}
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return &webapi.RenderedPack{Content: out.Bytes(), ContentType: "application/yaml", Filename: "project.yaml"}, nil
}

// protoNode is m as a YAML mapping with the field names the YAML binding reads, in schema order.
func protoNode(m proto.Message) (*yaml.Node, error) {
	b, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(m)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	plainStyle(&doc)
	return doc.Content[0], nil
}
