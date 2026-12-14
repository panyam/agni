//lint:file-ignore SA1019 a config stored before agni issue 2523 may name params folders, which pass through here so the resolver refuses them by name.

package service

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/panyam/agni/core/pack"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// ruleSetsKind keeps what to check a design for (agni issue 2451): rules, query sets, profiles,
// params, checklists and naming rules.
var ruleSetsKind = keptKind{
	prefix: "rulesets/", pattern: "rulesets/{rule_set}", noun: "rule set", nouns: "rule sets", rpc: "RuleSet",
	viewsDir: "@rulesets", part: ruleSetPart,
}

// ruleSetPart is the part of a project.yaml's config a rule set keeps: its rule, query set, profile,
// param, checklist and naming rule sections. A config with intent is INVALID_ARGUMENT.
func ruleSetPart(cfg *webapi.AnalysisConfig) (*webapi.AnalysisConfig, error) {
	if cfg.GetIntent() != nil {
		return nil, errProjectIntent()
	}
	rs := ruleSetConfigOf(cfg)
	if err := checkRuleSetParts(rs); err != nil {
		return nil, err
	}
	return ruleSetRecord(rs).GetConfig(), nil
}

// ruleSetConfigOf takes a rule set's sections from cfg.
func ruleSetConfigOf(cfg *webapi.AnalysisConfig) *webapi.RuleSetConfig {
	return &webapi.RuleSetConfig{
		RuleUris:        cfg.GetRuleUris(),
		QuerySetUris:    cfg.GetQuerySetUris(),
		ProfileUris:     cfg.GetProfileUris(),
		ParamUris:       cfg.GetParamUris(),
		DatasheetUris:   cfg.GetDatasheetUris(),
		Checklists:      cfg.GetChecklists(),
		NamingNamespace: cfg.GetConventions().GetName(),
		NamingRules:     cfg.GetConventions().GetRules(),
		EdgeClasses:     cfg.GetEdgeClasses(),
		GroupKinds:      cfg.GetGroupKinds(),
		Asserts:         cfg.GetAsserts(),
	}
}

// ruleSetRecord is the record a server keeps r as: its config in the project.yaml shape, which the
// overlay layers. The naming rules become a convention with no lexicon, so they check names under
// whatever lexicon the design's libraries teach.
func ruleSetRecord(r *webapi.RuleSetConfig) *storepb.KeptRecord {
	cfg := &webapi.AnalysisConfig{
		RuleUris:      r.GetRuleUris(),
		QuerySetUris:  r.GetQuerySetUris(),
		ProfileUris:   r.GetProfileUris(),
		ParamUris:     r.GetParamUris(),
		DatasheetUris: r.GetDatasheetUris(),
		Checklists:    r.GetChecklists(),
		EdgeClasses:   r.GetEdgeClasses(),
		GroupKinds:    r.GetGroupKinds(),
		Asserts:       r.GetAsserts(),
	}
	if r.GetNamingNamespace() != "" || len(r.GetNamingRules()) > 0 {
		cfg.Conventions = &configpb.NamingConvention{Name: r.GetNamingNamespace(), Rules: r.GetNamingRules()}
	}
	return &storepb.KeptRecord{Config: cfg}
}

func toRuleSetRecord(r *webapi.RuleSet) *storepb.KeptRecord {
	p := ruleSetRecord(r.GetConfig())
	p.Name, p.Title, p.Files = r.GetName(), r.GetTitle(), r.GetFiles()
	return p
}

func ruleSetOf(p *storepb.KeptRecord) *webapi.RuleSet {
	if p == nil {
		return nil
	}
	return &webapi.RuleSet{
		Name: p.GetName(), Title: p.GetTitle(), Config: ruleSetConfigOf(p.GetConfig()), Files: p.GetFiles(),
		Uri: p.GetUri(), Hash: p.GetHash(), UpdateTime: p.GetUpdateTime(), Source: p.GetSource(),
	}
}

func ruleSetsOf(ps []*storepb.KeptRecord) []*webapi.RuleSet {
	out := make([]*webapi.RuleSet, 0, len(ps))
	for _, p := range ps {
		out = append(out, ruleSetOf(p))
	}
	return out
}

// NewRuleSetKeeper returns the store-backed kernel RuleSetService serves, as NewLibraryKeeper does
// for libraries.
func NewRuleSetKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(ruleSetsKind, store, blobs)
}

// RuleSetService serves "rulesets/{rule_set}" over a kernel NewRuleSetKeeper made (agni issue 2451).
type RuleSetService struct{ k *KeptService }

// NewRuleSetService serves the rule sets k keeps. A nil k keeps none.
func NewRuleSetService(k *KeptService) *RuleSetService {
	if k == nil {
		k = NewRuleSetKeeper(nil, nil)
	}
	return &RuleSetService{k: k}
}

// checkRuleSetParts checks a rule set's edge classes, group kinds and asserts together, since an
// assert names kinds and edge classes beside it (agni 2491). A broken part is INVALID_ARGUMENT.
func checkRuleSetParts(r *webapi.RuleSetConfig) error {
	if err := (pack.Checks{EdgeClasses: r.GetEdgeClasses(), GroupKinds: r.GetGroupKinds(), Asserts: r.GetAsserts()}).Validate(); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	return nil
}

// CreateRuleSet keeps a new rule set.
func (s *RuleSetService) CreateRuleSet(ctx context.Context, req *webapi.CreateRuleSetRequest) (*webapi.RuleSet, error) {
	if err := checkRuleSetParts(req.GetRuleSet().GetConfig()); err != nil {
		return nil, err
	}
	p, err := s.k.create(ctx, req.GetRuleSetId(), toRuleSetRecord(req.GetRuleSet()))
	return ruleSetOf(p), err
}

// GetRuleSet returns one rule set by resource name.
func (s *RuleSetService) GetRuleSet(ctx context.Context, req *webapi.GetRuleSetRequest) (*webapi.RuleSet, error) {
	p, err := s.k.Kept(ctx, req.GetName())
	return ruleSetOf(p), err
}

// ListRuleSets returns the rule sets this server holds, ordered by name.
func (s *RuleSetService) ListRuleSets(ctx context.Context, req *webapi.ListRuleSetsRequest) (*webapi.ListRuleSetsResponse, error) {
	page, next, err := s.k.list(ctx, req.GetPageSize(), req.GetPageToken(), req.GetFilter())
	if err != nil {
		return nil, err
	}
	return &webapi.ListRuleSetsResponse{RuleSets: ruleSetsOf(page), NextPageToken: next}, nil
}

// UpdateRuleSet changes a rule set's title, config or files, as update_mask names.
func (s *RuleSetService) UpdateRuleSet(ctx context.Context, req *webapi.UpdateRuleSetRequest) (*webapi.RuleSet, error) {
	if err := checkRuleSetParts(req.GetRuleSet().GetConfig()); err != nil {
		return nil, err
	}
	p, err := s.k.update(ctx, toRuleSetRecord(req.GetRuleSet()), req.GetUpdateMask().GetPaths())
	return ruleSetOf(p), err
}

// DeleteRuleSet removes a rule set.
func (s *RuleSetService) DeleteRuleSet(ctx context.Context, req *webapi.DeleteRuleSetRequest) (*emptypb.Empty, error) {
	return emptied(s.k.remove(ctx, req.GetName()))
}

// ImportRuleSetFiles keeps the rule set a project folder's files make, creating it or replacing it
// whole.
func (s *RuleSetService) ImportRuleSetFiles(ctx context.Context, req *webapi.ImportRuleSetFilesRequest) (*webapi.RuleSet, error) {
	p, err := s.k.importFiles(ctx, req.GetRuleSetId(), req.GetTitle(), req.GetFiles())
	return ruleSetOf(p), err
}

// LinkRuleSet reads a project folder in a mount into a rule set, and records where it came from.
func (s *RuleSetService) LinkRuleSet(ctx context.Context, req *webapi.LinkRuleSetRequest) (*webapi.RuleSet, error) {
	p, err := s.k.link(ctx, req.GetRuleSetId(), req.GetTitle(), req.GetSource())
	return ruleSetOf(p), err
}

// UnlinkRuleSet makes a linked rule set an uploaded one, keeping its config and files.
func (s *RuleSetService) UnlinkRuleSet(ctx context.Context, req *webapi.UnlinkRuleSetRequest) (*webapi.RuleSet, error) {
	p, err := s.k.unlink(ctx, req.GetName())
	return ruleSetOf(p), err
}

// SyncRuleSet brings a followed rule set to its source's current version.
func (s *RuleSetService) SyncRuleSet(ctx context.Context, req *webapi.SyncRuleSetRequest) (*webapi.SyncRuleSetResponse, error) {
	r, err := s.k.syncOne(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return &webapi.SyncRuleSetResponse{RuleSet: ruleSetOf(r.kept), FromVersion: r.from, ToVersion: r.to, Changed: r.changed}, nil
}
