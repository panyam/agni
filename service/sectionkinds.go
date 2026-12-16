package service

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A lexicon, a BOM mapping and a part list each change the model a read builds, and each is a
// resource of its own (agni issues 2677, 2678, docsite architecture/read-config.md). Each is kept as
// a record holding one section of an AnalysisConfig, and its drafts read and apply that section as
// a LibraryConfig holding nothing else, so a draft of any of them reuses applyLibrary's checks.

// sectionKind is one of the three kinds.
type sectionKind struct {
	keptKind
	// what says, for an error, which operations this kind's draft takes.
	what string
	// owns says whether op changes this kind's section.
	owns func(op *webapi.PackOperation) bool
	// keep is cfg reduced to this kind's section.
	keep func(cfg *webapi.LibraryConfig) *webapi.LibraryConfig
	// keeper is the KeptService the draft service holds for this kind.
	keeper func(s *PackDraftService) *KeptService
}

var lexiconsKind = &sectionKind{
	keptKind: keptKind{prefix: "lexicons/", pattern: "lexicons/{lexicon}", noun: "lexicon", nouns: "lexicons", rpc: "Lexicon", viewsDir: "@lexicons"},
	what:     "assignments and keys",
	owns: func(op *webapi.PackOperation) bool {
		switch op.GetOp().(type) {
		case *webapi.PackOperation_PutAssignment, *webapi.PackOperation_RemoveAssignment, *webapi.PackOperation_PutKey, *webapi.PackOperation_RemoveKey, *webapi.PackOperation_PutLexiconVocab:
			return true
		}
		return false
	},
	keep:   func(c *webapi.LibraryConfig) *webapi.LibraryConfig { return &webapi.LibraryConfig{Lexicon: c.GetLexicon()} },
	keeper: func(s *PackDraftService) *KeptService { return s.lexicons },
}

var bomMappingsKind = &sectionKind{
	keptKind: keptKind{prefix: "bomMappings/", pattern: "bomMappings/{mapping}", noun: "BOM mapping", nouns: "BOM mappings", rpc: "BomMapping", viewsDir: "@bomMappings"},
	what:     "its mapping",
	owns:     func(op *webapi.PackOperation) bool { return op.GetPutBomMapping() != nil },
	keep:     func(c *webapi.LibraryConfig) *webapi.LibraryConfig { return &webapi.LibraryConfig{Bom: c.GetBom()} },
	keeper:   func(s *PackDraftService) *KeptService { return s.bomMappings },
}

var partListsKind = &sectionKind{
	keptKind: keptKind{prefix: "partLists/", pattern: "partLists/{list}", noun: "part list", nouns: "part lists", rpc: "PartList", viewsDir: "@partLists"},
	what:     "its parts",
	owns: func(op *webapi.PackOperation) bool {
		return op.GetPutApprovedPart() != nil || op.GetRemoveApprovedPart() != ""
	},
	keep:   func(c *webapi.LibraryConfig) *webapi.LibraryConfig { return &webapi.LibraryConfig{ApprovedParts: c.GetApprovedParts()} },
	keeper: func(s *PackDraftService) *KeptService { return s.partLists },
}

// sectionKinds are the three kinds, for the draft service and the section reads.
var sectionKinds = []*sectionKind{lexiconsKind, bomMappingsKind, partListsKind}

func init() {
	for _, k := range sectionKinds {
		draftKinds = append(draftKinds, k.draftKind())
	}
}

// sectionKindOf is the kind name's prefix names, or nil.
func sectionKindOf(name string) *sectionKind {
	for _, k := range sectionKinds {
		if strings.HasPrefix(name, k.prefix) {
			return k
		}
	}
	return nil
}

// record is cfg kept as this kind's record: its one section of an AnalysisConfig.
func (k *sectionKind) record(name, title string, cfg *webapi.LibraryConfig) *storepb.KeptRecord {
	r := libraryRecord(k.keep(cfg))
	r.Name, r.Title = name, title
	return r
}

// config reads a record of this kind as a LibraryConfig holding its section alone.
func (k *sectionKind) config(p *storepb.KeptRecord) *webapi.LibraryConfig {
	return k.keep(libraryConfigOf(p.GetConfig()))
}

// draftKind lets this kind keep drafts. Try reads every design whose resolved config names it.
func (k *sectionKind) draftKind() *draftKind {
	return &draftKind{
		prefix: k.prefix,
		shape:  k.pattern,
		kept:   k.keeper,
		read: func(ctx context.Context, s *PackDraftService, name string) (packConfig, error) {
			p, err := k.keeper(s).Kept(ctx, name)
			if err != nil {
				return packConfig{}, err
			}
			return packConfig{name: name, hash: p.GetHash(), title: p.GetTitle(), library: k.config(p)}, nil
		},
		apply: func(p packConfig, ops []*webapi.PackOperation) (packConfig, error) {
			for _, op := range ops {
				if !k.owns(op) {
					kind, id := opPart(op)
					return packConfig{}, fmt.Errorf("%w: a %s's draft changes %s, not %s %s", ErrInvalidArgument, k.noun, k.what, kind, id)
				}
			}
			return applyLibrary(p, ops)
		},
		commit: func(ctx context.Context, s *PackDraftService, name string, next packConfig) (string, error) {
			rec, err := k.keeper(s).update(ctx, k.record(name, "", next.library), []string{"config"})
			return rec.GetHash(), err
		},
		render: func(context.Context, *PackDraftService, packConfig) (*webapi.RenderedPack, error) {
			return nil, fmt.Errorf("%w: a %s is kept on the server and links to no repo", ErrFailedPrecondition, k.noun)
		},
		tries: true,
	}
}

// NewLexiconKeeper, NewBomMappingKeeper and NewPartListKeeper keep the three kinds in store.
func NewLexiconKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(lexiconsKind.keptKind, store, blobs)
}

// NewBomMappingKeeper keeps BOM mappings in store.
func NewBomMappingKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(bomMappingsKind.keptKind, store, blobs)
}

// NewPartListKeeper keeps part lists in store.
func NewPartListKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(partListsKind.keptKind, store, blobs)
}

// checkSection refuses cfg when its section would not load, as a draft's apply would.
func (k *sectionKind) checkSection(name string, cfg *webapi.LibraryConfig) error {
	_, err := applyLibrary(packConfig{name: name, library: cfg}, nil)
	return err
}

// --- LexiconService's lexicons ---

// WithStore lets the lexicon service keep lexicons in k, with their drafts in drafts, and returns
// it. Without it, a lexicon rpc answers FAILED_PRECONDITION.
func (s *LexiconService) WithStore(k *KeptService, drafts *PackDraftService) *LexiconService {
	s.k, s.s = k, newSections(drafts)
	drafts.lexicons = k
	return s
}

func lexiconOf(p *storepb.KeptRecord) *webapi.Lexicon {
	return &webapi.Lexicon{Name: p.GetName(), Title: p.GetTitle(), Lexicon: lexiconsKind.config(p).GetLexicon(), Hash: p.GetHash(), UpdateTime: p.GetUpdateTime()}
}

func (s *LexiconService) keeper() (*KeptService, error) {
	if s.k == nil {
		return nil, fmt.Errorf("%w: this server keeps no lexicons", ErrFailedPrecondition)
	}
	return s.k, nil
}

// CreateLexicon keeps a new lexicon after checking it loads.
func (s *LexiconService) CreateLexicon(ctx context.Context, req *webapi.CreateLexiconRequest) (*webapi.Lexicon, error) {
	k, err := s.keeper()
	if err != nil {
		return nil, err
	}
	cfg := &webapi.LibraryConfig{Lexicon: req.GetLexicon().GetLexicon()}
	if err := lexiconsKind.checkSection(lexiconsKind.name(req.GetLexiconId()), cfg); err != nil {
		return nil, err
	}
	p, err := k.create(ctx, req.GetLexiconId(), lexiconsKind.record("", req.GetLexicon().GetTitle(), cfg))
	if err != nil {
		return nil, err
	}
	return lexiconOf(p), nil
}

// GetLexicon returns one lexicon, as its draft leaves it when one is named.
func (s *LexiconService) GetLexicon(ctx context.Context, req *webapi.GetLexiconRequest) (*webapi.Lexicon, error) {
	k, err := s.keeper()
	if err != nil {
		return nil, err
	}
	if req.GetDraft() == "" {
		p, err := k.Kept(ctx, req.GetName())
		if err != nil {
			return nil, err
		}
		return lexiconOf(p), nil
	}
	p, err := s.s.readPack(ctx, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	return &webapi.Lexicon{Name: req.GetName(), Title: p.title, Lexicon: p.library.GetLexicon(), Hash: p.hash}, nil
}

// ListLexicons lists the server's lexicons by name.
func (s *LexiconService) ListLexicons(ctx context.Context, req *webapi.ListLexiconsRequest) (*webapi.ListLexiconsResponse, error) {
	k, err := s.keeper()
	if err != nil {
		return nil, err
	}
	ps, next, err := k.list(ctx, req.GetPageSize(), req.GetPageToken(), "")
	if err != nil {
		return nil, err
	}
	out := &webapi.ListLexiconsResponse{NextPageToken: next}
	for _, p := range ps {
		out.Lexicons = append(out.Lexicons, lexiconOf(p))
	}
	return out, nil
}

// BatchGetLexicons returns the lexicons names lists, in that order.
func (s *LexiconService) BatchGetLexicons(ctx context.Context, req *webapi.BatchGetLexiconsRequest) (*webapi.BatchGetLexiconsResponse, error) {
	out := &webapi.BatchGetLexiconsResponse{}
	for _, n := range req.GetNames() {
		l, err := s.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: n})
		if err != nil {
			return nil, err
		}
		out.Lexicons = append(out.Lexicons, l)
	}
	return out, nil
}

// UpdateLexicon writes the fields update_mask names into the draft as operations, one per
// assignment and key that differs, so a commit's conflict check reads each one.
func (s *LexiconService) UpdateLexicon(ctx context.Context, req *webapi.UpdateLexiconRequest) (*webapi.Lexicon, error) {
	if _, err := s.keeper(); err != nil {
		return nil, err
	}
	name := req.GetLexicon().GetName()
	cfg, err := s.s.write(ctx, name, req.GetDraft(), func(cur *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		in := req.GetLexicon().GetLexicon()
		if in == nil {
			in = &configpb.NamingLexicon{}
		}
		had := cur.GetLexicon()
		if had == nil {
			had = &configpb.NamingLexicon{}
		}
		next, err := merged(had, in, "lexicon", req.GetUpdateMask().GetPaths())
		if err != nil {
			return nil, err
		}
		return lexiconOps(had, next), nil
	})
	if err != nil {
		return nil, err
	}
	return &webapi.Lexicon{Name: name, Lexicon: cfg.GetLexicon()}, nil
}

// lexiconOps is what changes had into next: a put of its vocabularies when they differ, a put of each
// key and assignment next holds that had does not, or holds differently, and a remove of each it
// drops.
func lexiconOps(had, next *configpb.NamingLexicon) []*webapi.PackOperation {
	var ops []*webapi.PackOperation
	if v := lexiconVocab(next); !proto.Equal(lexiconVocab(had), v) {
		ops = append(ops, &webapi.PackOperation{Op: &webapi.PackOperation_PutLexiconVocab{PutLexiconVocab: v}})
	}
	for _, k := range sortedNames(next.GetKeys(), "") {
		if !proto.Equal(had.GetKeys()[k], next.GetKeys()[k]) {
			ops = append(ops, &webapi.PackOperation{Op: &webapi.PackOperation_PutKey{PutKey: &webapi.NamedKey{Name: k, Spec: next.GetKeys()[k]}}})
		}
	}
	keep := map[string]bool{}
	for _, a := range next.GetAssign() {
		keep[a.GetName()] = true
		if old := findIn(had.GetAssign(), a.GetName()); old == nil || !proto.Equal(old, a) {
			ops = append(ops, &webapi.PackOperation{Op: &webapi.PackOperation_PutAssignment{PutAssignment: a}})
		}
	}
	for _, a := range had.GetAssign() {
		if !keep[a.GetName()] {
			ops = append(ops, &webapi.PackOperation{Op: &webapi.PackOperation_RemoveAssignment{RemoveAssignment: a.GetName()}})
		}
	}
	for _, k := range sortedNames(had.GetKeys(), "") {
		if _, ok := next.GetKeys()[k]; !ok {
			ops = append(ops, &webapi.PackOperation{Op: &webapi.PackOperation_RemoveKey{RemoveKey: k}})
		}
	}
	return ops
}

func findIn(as []*configpb.Assignment, name string) *configpb.Assignment {
	for _, a := range as {
		if a.GetName() == name {
			return a
		}
	}
	return nil
}

// DeleteLexicon removes a lexicon.
func (s *LexiconService) DeleteLexicon(ctx context.Context, req *webapi.DeleteLexiconRequest) (*emptypb.Empty, error) {
	k, err := s.keeper()
	if err != nil {
		return nil, err
	}
	return emptied(k.remove(ctx, req.GetName()))
}

// --- BomMappingService ---

// BomMappingService keeps BOM mappings, "bomMappings/{mapping}" (agni issue 2677).
type BomMappingService struct {
	webapiconnect.UnimplementedBomMappingServiceHandler
	k *KeptService
	s *sections
}

// NewBomMappingService serves the mappings k keeps, with their drafts in drafts.
func NewBomMappingService(k *KeptService, drafts *PackDraftService) *BomMappingService {
	drafts.bomMappings = k
	return &BomMappingService{k: k, s: newSections(drafts)}
}

func bomMappingOf(p *storepb.KeptRecord) *webapi.BomMapping {
	m := bomMappingsKind.config(p).GetBom()
	if m == nil {
		m = &configpb.BomMapping{}
	}
	return &webapi.BomMapping{Name: p.GetName(), Title: p.GetTitle(), Mapping: m, Hash: p.GetHash(), UpdateTime: p.GetUpdateTime()}
}

// CreateBomMapping keeps a new mapping.
func (b *BomMappingService) CreateBomMapping(ctx context.Context, req *webapi.CreateBomMappingRequest) (*webapi.BomMapping, error) {
	p, err := b.k.create(ctx, req.GetBomMappingId(), bomMappingsKind.record("", req.GetBomMapping().GetTitle(), &webapi.LibraryConfig{Bom: req.GetBomMapping().GetMapping()}))
	if err != nil {
		return nil, err
	}
	return bomMappingOf(p), nil
}

// GetBomMapping returns one mapping, as its draft leaves it when one is named.
func (b *BomMappingService) GetBomMapping(ctx context.Context, req *webapi.GetBomMappingRequest) (*webapi.BomMapping, error) {
	if req.GetDraft() == "" {
		p, err := b.k.Kept(ctx, req.GetName())
		if err != nil {
			return nil, err
		}
		return bomMappingOf(p), nil
	}
	p, err := b.s.readPack(ctx, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	m := p.library.GetBom()
	if m == nil {
		m = &configpb.BomMapping{}
	}
	return &webapi.BomMapping{Name: req.GetName(), Title: p.title, Mapping: m, Hash: p.hash}, nil
}

// ListBomMappings lists the server's mappings by name.
func (b *BomMappingService) ListBomMappings(ctx context.Context, req *webapi.ListBomMappingsRequest) (*webapi.ListBomMappingsResponse, error) {
	ps, next, err := b.k.list(ctx, req.GetPageSize(), req.GetPageToken(), "")
	if err != nil {
		return nil, err
	}
	out := &webapi.ListBomMappingsResponse{NextPageToken: next}
	for _, p := range ps {
		out.BomMappings = append(out.BomMappings, bomMappingOf(p))
	}
	return out, nil
}

// BatchGetBomMappings returns the mappings names lists, in that order.
func (b *BomMappingService) BatchGetBomMappings(ctx context.Context, req *webapi.BatchGetBomMappingsRequest) (*webapi.BatchGetBomMappingsResponse, error) {
	out := &webapi.BatchGetBomMappingsResponse{}
	for _, n := range req.GetNames() {
		p, err := b.k.Kept(ctx, n)
		if err != nil {
			return nil, err
		}
		out.BomMappings = append(out.BomMappings, bomMappingOf(p))
	}
	return out, nil
}

// UpdateBomMapping writes the fields update_mask names into the draft.
func (b *BomMappingService) UpdateBomMapping(ctx context.Context, req *webapi.UpdateBomMappingRequest) (*webapi.BomMapping, error) {
	name := req.GetBomMapping().GetName()
	cfg, err := b.s.write(ctx, name, req.GetDraft(), func(cur *webapi.LibraryConfig) ([]*webapi.PackOperation, error) {
		in := req.GetBomMapping().GetMapping()
		if in == nil {
			in = &configpb.BomMapping{}
		}
		had := cur.GetBom()
		if had == nil {
			had = &configpb.BomMapping{}
		}
		m, err := merged(had, in, "mapping", req.GetUpdateMask().GetPaths())
		if err != nil {
			return nil, err
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutBomMapping{PutBomMapping: m}}}, nil
	})
	if err != nil {
		return nil, err
	}
	m := cfg.GetBom()
	if m == nil {
		m = &configpb.BomMapping{}
	}
	return &webapi.BomMapping{Name: name, Mapping: m}, nil
}

// DeleteBomMapping removes a mapping.
func (b *BomMappingService) DeleteBomMapping(ctx context.Context, req *webapi.DeleteBomMappingRequest) (*emptypb.Empty, error) {
	return emptied(b.k.remove(ctx, req.GetName()))
}

// --- PartListService's lists ---

// PartListService keeps part lists, "partLists/{list}", and their parts (agni issue 2677).
type PartListService struct {
	webapiconnect.UnimplementedPartListServiceHandler
	k *KeptService
	s *sections
}

// NewPartListService serves the lists k keeps, with their drafts in drafts.
func NewPartListService(k *KeptService, drafts *PackDraftService) *PartListService {
	drafts.partLists = k
	return &PartListService{k: k, s: newSections(drafts)}
}

func partListOf(p *storepb.KeptRecord) *webapi.PartList {
	return &webapi.PartList{Name: p.GetName(), Title: p.GetTitle(), Hash: p.GetHash(), UpdateTime: p.GetUpdateTime()}
}

// CreatePartList keeps a new list with its first parts, refusing one whose parts would not load.
func (a *PartListService) CreatePartList(ctx context.Context, req *webapi.CreatePartListRequest) (*webapi.PartList, error) {
	cfg := &webapi.LibraryConfig{ApprovedParts: req.GetParts()}
	if _, err := applyApprovedPartOps(nil, putParts(req.GetParts())); err != nil {
		return nil, err
	}
	p, err := a.k.create(ctx, req.GetPartListId(), partListsKind.record("", req.GetPartList().GetTitle(), cfg))
	if err != nil {
		return nil, err
	}
	return partListOf(p), nil
}

func putParts(parts []*ir.ApprovedPart) []*webapi.PackOperation {
	var ops []*webapi.PackOperation
	for _, ap := range parts {
		ops = append(ops, &webapi.PackOperation{Op: &webapi.PackOperation_PutApprovedPart{PutApprovedPart: ap}})
	}
	return ops
}

// GetPartList returns one list.
func (a *PartListService) GetPartList(ctx context.Context, req *webapi.GetPartListRequest) (*webapi.PartList, error) {
	if req.GetDraft() == "" {
		p, err := a.k.Kept(ctx, req.GetName())
		if err != nil {
			return nil, err
		}
		return partListOf(p), nil
	}
	p, err := a.s.readPack(ctx, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	return &webapi.PartList{Name: req.GetName(), Title: p.title, Hash: p.hash}, nil
}

// ListPartLists lists the server's lists by name.
func (a *PartListService) ListPartLists(ctx context.Context, req *webapi.ListPartListsRequest) (*webapi.ListPartListsResponse, error) {
	ps, next, err := a.k.list(ctx, req.GetPageSize(), req.GetPageToken(), "")
	if err != nil {
		return nil, err
	}
	out := &webapi.ListPartListsResponse{NextPageToken: next}
	for _, p := range ps {
		out.PartLists = append(out.PartLists, partListOf(p))
	}
	return out, nil
}

// BatchGetPartLists returns the lists names lists, in that order.
func (a *PartListService) BatchGetPartLists(ctx context.Context, req *webapi.BatchGetPartListsRequest) (*webapi.BatchGetPartListsResponse, error) {
	out := &webapi.BatchGetPartListsResponse{}
	for _, n := range req.GetNames() {
		p, err := a.k.Kept(ctx, n)
		if err != nil {
			return nil, err
		}
		out.PartLists = append(out.PartLists, partListOf(p))
	}
	return out, nil
}

// DeletePartList removes a list.
func (a *PartListService) DeletePartList(ctx context.Context, req *webapi.DeletePartListRequest) (*emptypb.Empty, error) {
	return emptied(a.k.remove(ctx, req.GetName()))
}
