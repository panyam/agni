package service

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// librariesKind keeps how to read a design (agni issue 2451): its symbols, part libraries, BOM
// mapping and naming lexicon.
var librariesKind = keptKind{
	prefix: "libraries/", pattern: "libraries/{library}", noun: "library", nouns: "libraries", rpc: "Library",
	viewsDir: "@libraries", part: libraryPart,
}

// errProjectIntent refuses a project.yaml that declares intent. Intent describes one board, so it
// belongs in that design's design.yaml, and neither a library nor a rule set keeps it.
func errProjectIntent() error {
	return fmt.Errorf("%w: project.yaml declares intent; move it to each design's design.yaml, since neither a library nor a rule set keeps intent (agni issue 2451)", ErrInvalidArgument)
}

// libraryPart is the part of a project.yaml's config a library keeps: its symbol, library, BOM and
// lexicon sections. A config with intent is INVALID_ARGUMENT.
func libraryPart(cfg *webapi.AnalysisConfig) (*webapi.AnalysisConfig, error) {
	if cfg.GetIntent() != nil {
		return nil, errProjectIntent()
	}
	return libraryRecord(libraryConfigOf(cfg)).GetConfig(), nil
}

// libraryConfigOf takes a library's sections from cfg.
func libraryConfigOf(cfg *webapi.AnalysisConfig) *webapi.LibraryConfig {
	return &webapi.LibraryConfig{
		SymbolPathUris: cfg.GetSymbolPathUris(),
		LibraryUris:    cfg.GetLibraryUris(),
		LibraryModules: cfg.GetLibraryModules(),
		LibraryDocs:    cfg.GetLibraryDocs(),
		Bom:            cfg.GetBom(),
		Lexicon:        cfg.GetConventions().GetLexicon(),
		ApprovedParts:  cfg.GetApprovedParts(),
	}
}

// libraryRecord is the record a server keeps l as: its config in the project.yaml shape, which the
// overlay layers. The lexicon becomes a convention holding a lexicon alone.
func libraryRecord(l *webapi.LibraryConfig) *storepb.KeptRecord {
	cfg := &webapi.AnalysisConfig{
		SymbolPathUris: l.GetSymbolPathUris(),
		LibraryUris:    l.GetLibraryUris(),
		LibraryModules: l.GetLibraryModules(),
		LibraryDocs:    l.GetLibraryDocs(),
		Bom:            l.GetBom(),
		ApprovedParts:  l.GetApprovedParts(),
	}
	if l.GetLexicon() != nil {
		cfg.Conventions = &configpb.NamingConvention{Lexicon: l.GetLexicon()}
	}
	return &storepb.KeptRecord{Config: cfg}
}

func toLibraryRecord(l *webapi.Library) *storepb.KeptRecord {
	p := libraryRecord(l.GetConfig())
	p.Name, p.Title, p.Files = l.GetName(), l.GetTitle(), l.GetFiles()
	return p
}

func libraryOf(p *storepb.KeptRecord) *webapi.Library {
	if p == nil {
		return nil
	}
	return &webapi.Library{
		Name: p.GetName(), Title: p.GetTitle(), Config: libraryConfigOf(p.GetConfig()), Files: p.GetFiles(),
		Uri: p.GetUri(), Hash: p.GetHash(), UpdateTime: p.GetUpdateTime(), Source: p.GetSource(),
	}
}

func librariesOf(ps []*storepb.KeptRecord) []*webapi.Library {
	out := make([]*webapi.Library, 0, len(ps))
	for _, p := range ps {
		out = append(out, libraryOf(p))
	}
	return out
}

// NewLibraryKeeper returns the store-backed kernel LibraryService serves, over store, reading
// uploaded file contents from blobs. Its WithImporter, WithLinks and WithGuard wire it as they wire
// a KeptService.
func NewLibraryKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(librariesKind, store, blobs)
}

// LibraryService serves "libraries/{library}" over a kernel NewLibraryKeeper made (agni issue 2451).
type LibraryService struct{ k *KeptService }

// NewLibraryService serves the libraries k keeps. A nil k keeps none.
func NewLibraryService(k *KeptService) *LibraryService {
	if k == nil {
		k = NewLibraryKeeper(nil, nil)
	}
	return &LibraryService{k: k}
}

// CreateLibrary keeps a new library.
func (s *LibraryService) CreateLibrary(ctx context.Context, req *webapi.CreateLibraryRequest) (*webapi.Library, error) {
	p, err := s.k.create(ctx, req.GetLibraryId(), toLibraryRecord(req.GetLibrary()))
	return libraryOf(p), err
}

// GetLibrary returns one library by resource name.
func (s *LibraryService) GetLibrary(ctx context.Context, req *webapi.GetLibraryRequest) (*webapi.Library, error) {
	p, err := s.k.Kept(ctx, req.GetName())
	return libraryOf(p), err
}

// ListLibraries returns the libraries this server holds, ordered by name.
func (s *LibraryService) ListLibraries(ctx context.Context, req *webapi.ListLibrariesRequest) (*webapi.ListLibrariesResponse, error) {
	page, next, err := s.k.list(ctx, req.GetPageSize(), req.GetPageToken(), req.GetFilter())
	if err != nil {
		return nil, err
	}
	return &webapi.ListLibrariesResponse{Libraries: librariesOf(page), NextPageToken: next}, nil
}

// UpdateLibrary changes a library's title, config or files, as update_mask names.
func (s *LibraryService) UpdateLibrary(ctx context.Context, req *webapi.UpdateLibraryRequest) (*webapi.Library, error) {
	p, err := s.k.update(ctx, toLibraryRecord(req.GetLibrary()), req.GetUpdateMask().GetPaths())
	return libraryOf(p), err
}

// DeleteLibrary removes a library.
func (s *LibraryService) DeleteLibrary(ctx context.Context, req *webapi.DeleteLibraryRequest) (*emptypb.Empty, error) {
	return emptied(s.k.remove(ctx, req.GetName()))
}

// ImportLibraryFiles keeps the library a project folder's files make, creating it or replacing it
// whole.
func (s *LibraryService) ImportLibraryFiles(ctx context.Context, req *webapi.ImportLibraryFilesRequest) (*webapi.Library, error) {
	p, err := s.k.importFiles(ctx, req.GetLibraryId(), req.GetTitle(), req.GetFiles())
	return libraryOf(p), err
}

// LinkLibrary reads a project folder in a mount into a library, and records where it came from.
func (s *LibraryService) LinkLibrary(ctx context.Context, req *webapi.LinkLibraryRequest) (*webapi.Library, error) {
	p, err := s.k.link(ctx, req.GetLibraryId(), req.GetTitle(), req.GetSource())
	return libraryOf(p), err
}

// UnlinkLibrary makes a linked library an uploaded one, keeping its config and files.
func (s *LibraryService) UnlinkLibrary(ctx context.Context, req *webapi.UnlinkLibraryRequest) (*webapi.Library, error) {
	p, err := s.k.unlink(ctx, req.GetName())
	return libraryOf(p), err
}

// SyncLibrary brings a followed library to its source's current version.
func (s *LibraryService) SyncLibrary(ctx context.Context, req *webapi.SyncLibraryRequest) (*webapi.SyncLibraryResponse, error) {
	r, err := s.k.syncOne(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return &webapi.SyncLibraryResponse{Library: libraryOf(r.kept), FromVersion: r.from, ToVersion: r.to, Changed: r.changed}, nil
}
