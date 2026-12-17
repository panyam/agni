package service

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/panyam/agni/core/facts"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/jaala/datalog"
	"github.com/panyam/jaala/ns"
)

// A module is a file of derived relations in Datalog (agni issue 2644, docsite
// architecture/read-config.md). It is kept as a record like a library, holding one inline module.

// modulesKind keeps "modules/{module}".
var modulesKind = keptKind{
	prefix: "modules/", pattern: "modules/{module}", noun: "module", nouns: "modules", rpc: "Module",
	viewsDir: "@modules",
}

// NewModuleKeeper keeps modules in store.
func NewModuleKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(modulesKind, store, blobs)
}

func moduleRecord(c *webapi.ModuleConfig) *webapi.AnalysisConfig {
	return &webapi.AnalysisConfig{LibraryModules: []*webapi.LibraryModule{{Path: c.GetPath(), Language: c.GetLanguage(), Text: c.GetText()}}}
}

func moduleConfigOf(cfg *webapi.AnalysisConfig) *webapi.ModuleConfig {
	if ms := cfg.GetLibraryModules(); len(ms) > 0 {
		return &webapi.ModuleConfig{Path: ms[0].GetPath(), Language: ms[0].GetLanguage(), Text: ms[0].GetText()}
	}
	return &webapi.ModuleConfig{}
}

func moduleOf(p *storepb.KeptRecord) *webapi.Module {
	return &webapi.Module{Name: p.GetName(), Title: p.GetTitle(), Config: moduleConfigOf(p.GetConfig()), Hash: p.GetHash(), UpdateTime: p.GetUpdateTime()}
}

// checkModule parses a module as a check would load it, so a module that does not parse is refused
// where it is written. Its errors name the module and line.
func checkModule(name string, c *webapi.ModuleConfig) error {
	if c.GetPath() == "" {
		return fmt.Errorf("%w: %s names no module path", ErrInvalidArgument, name)
	}
	lang := c.GetLanguage()
	if lang == "" {
		lang = datalogLanguage
	}
	if _, err := facts.NewRegistry(append(facts.Registered(), facts.WithModules(ns.Module{Path: c.GetPath(), Language: lang, Text: c.GetText(), Origin: name}))...); err != nil {
		// jaala's parse error knows where it stopped, and its message doesn't say (agni issue 2683).
		var pe *datalog.ParseError
		if errors.As(err, &pe) {
			return fmt.Errorf("%w: %s does not load at line %d, column %d: %w", ErrInvalidArgument, name, pe.Line, pe.Column, err)
		}
		return fmt.Errorf("%w: %s does not load: %w", ErrInvalidArgument, name, err)
	}
	return nil
}

// moduleDraftKind lets a module keep drafts. A draft replaces its config. Try reads no designs yet,
// since no design names a module until agni issue 2678.
var moduleDraftKind = &draftKind{
	prefix: modulesKind.prefix,
	shape:  modulesKind.pattern,
	kept:   func(s *PackDraftService) *KeptService { return s.modules.k },
	read: func(ctx context.Context, s *PackDraftService, name string) (packConfig, error) {
		p, err := s.modules.k.Kept(ctx, name)
		if err != nil {
			return packConfig{}, err
		}
		return packConfig{name: name, hash: p.GetHash(), linked: keptLinked(p), title: p.GetTitle(), module: moduleConfigOf(p.GetConfig())}, nil
	},
	apply: func(p packConfig, ops []*webapi.PackOperation) (packConfig, error) {
		out := p
		for _, op := range ops {
			c := op.GetPutModuleConfig()
			if c == nil {
				kind, id := opPart(op)
				return packConfig{}, fmt.Errorf("%w: a module's draft changes its config, not %s %s", ErrInvalidArgument, kind, id)
			}
			if err := checkModule(p.name, c); err != nil {
				return packConfig{}, err
			}
			out.module = proto.Clone(c).(*webapi.ModuleConfig)
		}
		return out, nil
	},
	commit: func(ctx context.Context, s *PackDraftService, name string, next packConfig) (string, error) {
		rec, err := s.modules.k.update(ctx, &storepb.KeptRecord{Name: name, Config: moduleRecord(next.module)}, []string{"config"})
		return rec.GetHash(), err
	},
	render: func(context.Context, *PackDraftService, packConfig) (*webapi.RenderedPack, error) {
		return nil, fmt.Errorf("%w: a module has no yaml form", ErrFailedPrecondition)
	},
}

// ModuleService serves "modules/{module}" (agni issue 2644).
type ModuleService struct {
	webapiconnect.UnimplementedModuleServiceHandler
	k *KeptService
	s *sections
}

// NewModuleService serves the modules k keeps. Update goes into the drafts drafts keeps, and drafts
// commits them.
func NewModuleService(k *KeptService, drafts *PackDraftService) *ModuleService {
	s := &ModuleService{k: k, s: newSections(drafts)}
	drafts.modules = s
	return s
}

// CreateModule keeps a new module after parsing it. An empty id takes the module's path.
func (s *ModuleService) CreateModule(ctx context.Context, req *webapi.CreateModuleRequest) (*webapi.Module, error) {
	c := req.GetModule().GetConfig()
	id := req.GetModuleId()
	if id == "" {
		id = slugOf(c.GetPath())
	}
	if err := checkModule(modulesKind.name(id), c); err != nil {
		return nil, err
	}
	p, err := s.k.create(ctx, id, &storepb.KeptRecord{Title: req.GetModule().GetTitle(), Config: moduleRecord(c)})
	if err != nil {
		return nil, err
	}
	return moduleOf(p), nil
}

// GetModule returns one module, as its draft leaves it when one is named.
func (s *ModuleService) GetModule(ctx context.Context, req *webapi.GetModuleRequest) (*webapi.Module, error) {
	if req.GetDraft() == "" {
		p, err := s.k.Kept(ctx, req.GetName())
		if err != nil {
			return nil, err
		}
		return moduleOf(p), nil
	}
	p, err := s.s.readPack(ctx, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	return &webapi.Module{Name: req.GetName(), Title: p.title, Config: p.module, Hash: p.hash}, nil
}

// ListModules lists the server's modules by name.
func (s *ModuleService) ListModules(ctx context.Context, req *webapi.ListModulesRequest) (*webapi.ListModulesResponse, error) {
	ps, next, err := s.k.list(ctx, req.GetPageSize(), req.GetPageToken(), "")
	if err != nil {
		return nil, err
	}
	out := &webapi.ListModulesResponse{NextPageToken: next}
	for _, p := range ps {
		out.Modules = append(out.Modules, moduleOf(p))
	}
	return out, nil
}

// BatchGetModules returns the modules names lists, in that order.
func (s *ModuleService) BatchGetModules(ctx context.Context, req *webapi.BatchGetModulesRequest) (*webapi.BatchGetModulesResponse, error) {
	out := &webapi.BatchGetModulesResponse{}
	for _, n := range req.GetNames() {
		p, err := s.k.Kept(ctx, n)
		if err != nil {
			return nil, err
		}
		out.Modules = append(out.Modules, moduleOf(p))
	}
	return out, nil
}

// UpdateModule writes the module's config into its draft. Text that does not parse is refused.
func (s *ModuleService) UpdateModule(ctx context.Context, req *webapi.UpdateModuleRequest) (*webapi.Module, error) {
	name := req.GetModule().GetName()
	p, err := s.s.writePack(ctx, name, req.GetDraft(), func(cur packConfig) ([]*webapi.PackOperation, error) {
		in := req.GetModule().GetConfig()
		if in == nil {
			in = &webapi.ModuleConfig{}
		}
		cfg := cur.module
		if cfg == nil {
			cfg = &webapi.ModuleConfig{}
		}
		next, err := merged(cfg, in, "config", req.GetUpdateMask().GetPaths())
		if err != nil {
			return nil, err
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutModuleConfig{PutModuleConfig: next}}}, nil
	})
	if err != nil {
		return nil, err
	}
	return &webapi.Module{Name: name, Title: p.title, Config: p.module, Hash: p.hash}, nil
}

// DeleteModule removes a module.
func (s *ModuleService) DeleteModule(ctx context.Context, req *webapi.DeleteModuleRequest) (*emptypb.Empty, error) {
	return emptied(s.k.remove(ctx, req.GetName()))
}
