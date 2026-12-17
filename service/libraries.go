package service

import (
	"fmt"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// librariesKind names the records a server kept as libraries until agni issue 2692. Each kind a
// library held is a resource of its own now, and ConvertLibraries reads the old records at start.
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
func libraryConfigOf(cfg *webapi.AnalysisConfig) *webapi.SectionConfig {
	return &webapi.SectionConfig{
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
func libraryRecord(l *webapi.SectionConfig) *storepb.KeptRecord {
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

// NewLibraryKeeper reads the libraries/ store a server kept before agni issue 2692. ConvertLibraries
// converts what it holds at start, and a bootstrap plan reads its libraries' project folders through
// it, so it keeps nothing new.
func NewLibraryKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(librariesKind, store, blobs)
}
