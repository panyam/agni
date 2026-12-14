package dsservice

import (
	"context"
	"errors"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/service"
)

// ErrNoCorpus is returned by PartSpecService and the draft rpcs on a server started without a
// published corpus (--corpus). Drafts are kept in that corpus too. A transport maps the error to
// FailedPrecondition, since the operator must name a corpus.
var ErrNoCorpus = errors.New("no published corpus is served")

// ErrCorpusNotReady reports a corpus that exists but cannot be served as it stands. Either it has
// no index, or the index no longer matches its files. The store wraps its own cause in it, so the
// message says what to run, and a transport maps it to FailedPrecondition.
var ErrCorpusNotReady = errors.New("the published corpus cannot be served")

// PartSpecService is the read side of the published corpus, the contract's PartSpecService (agni
// issue 749). `agni serve --params-url` reads this service's published specs through it. It serves
// published specs only, through store, and never a workbench draft. It answers through the root
// module's service.PartSpecService, the one `agnids params serve` runs (agni issue 2474), and adds only
// the answer for a server with no corpus.
type PartSpecService struct {
	corpus *service.PartSpecService
}

// NewPartSpecService returns the service over store, which may be nil for a server that publishes no
// corpus; every call then reports ErrNoCorpus.
func NewPartSpecService(store param.Fetcher) *PartSpecService {
	if store == nil {
		return &PartSpecService{}
	}
	return &PartSpecService{corpus: service.NewPartSpecService(store)}
}

// BatchGetPartSpecs returns the current spec for each requested part number that has one.
func (s *PartSpecService) BatchGetPartSpecs(ctx context.Context, req *parampb.BatchGetPartSpecsRequest) (*parampb.BatchGetPartSpecsResponse, error) {
	if s.corpus == nil {
		return nil, ErrNoCorpus
	}
	return s.corpus.BatchGetPartSpecs(ctx, req)
}

// GetGeneration returns the corpus generation.
func (s *PartSpecService) GetGeneration(ctx context.Context, req *parampb.GetGenerationRequest) (*parampb.GetGenerationResponse, error) {
	if s.corpus == nil {
		return nil, ErrNoCorpus
	}
	return s.corpus.GetGeneration(ctx, req)
}

// ResolvePartSpecs answers the parameters a run asks for (agni issue 1207). It answers through the
// root service, so a store that derives from documents is a param.Resolver and fills what no
// published spec states.
func (s *PartSpecService) ResolvePartSpecs(ctx context.Context, req *parampb.ResolvePartSpecsRequest) (*parampb.ResolvePartSpecsResponse, error) {
	if s.corpus == nil {
		return nil, ErrNoCorpus
	}
	return s.corpus.ResolvePartSpecs(ctx, req)
}

// ListPartSpecs pages through every published spec (agni issue 2523), through the root service, so
// a store that cannot list its corpus answers Unimplemented.
func (s *PartSpecService) ListPartSpecs(ctx context.Context, req *parampb.ListPartSpecsRequest) (*parampb.ListPartSpecsResponse, error) {
	if s.corpus == nil {
		return nil, ErrNoCorpus
	}
	return s.corpus.ListPartSpecs(ctx, req)
}
