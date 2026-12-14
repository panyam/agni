package service

import (
	"context"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// PartSpecService serves the contract's PartSpecService over a param.Fetcher (agni issue 2474). `agni
// params serve` runs it over a param.DirFetcher, so `agni serve --params-url` and the viewer run end
// to end with no datasheet module. A real datasheet source replaces the stub by serving the same two
// rpcs, from its own Fetcher or over its own transport.
type PartSpecService struct {
	store param.Fetcher
}

// NewPartSpecService returns the service over store, which must not be nil.
func NewPartSpecService(store param.Fetcher) *PartSpecService {
	return &PartSpecService{store: store}
}

// BatchGetPartSpecs returns the current spec for each requested part number that has one, at the
// generation the store read them at. A part number with no spec is absent from the answer.
func (s *PartSpecService) BatchGetPartSpecs(ctx context.Context, req *parampb.BatchGetPartSpecsRequest) (*parampb.BatchGetPartSpecsResponse, error) {
	specs, gen, err := s.store.BatchGet(ctx, req.GetMpns())
	if err != nil {
		return nil, err
	}
	return &parampb.BatchGetPartSpecsResponse{Specs: specs, Generation: gen}, nil
}

// ResolvePartSpecs answers the parameters a run asks for (agni issue 1207). A store that is a
// param.Resolver answers itself. Any other store answers from its published specs, so every pair
// they do not state is RESOLUTION_SOURCE_UNRESOLVED, and nothing is derived.
func (s *PartSpecService) ResolvePartSpecs(ctx context.Context, req *parampb.ResolvePartSpecsRequest) (*parampb.ResolvePartSpecsResponse, error) {
	resolve := func(ctx context.Context, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error) {
		return param.ResolveStored(ctx, s.store, mpns, symbols)
	}
	if r, ok := s.store.(param.Resolver); ok {
		resolve = r.Resolve
	}
	specs, gen, res, err := resolve(ctx, req.GetMpns(), req.GetSymbols())
	if err != nil {
		return nil, err
	}
	return &parampb.ResolvePartSpecsResponse{Specs: specs, Generation: gen, Resolutions: res}, nil
}

// GetGeneration returns the store's corpus generation.
func (s *PartSpecService) GetGeneration(ctx context.Context, _ *parampb.GetGenerationRequest) (*parampb.GetGenerationResponse, error) {
	gen, err := s.store.Generation(ctx)
	if err != nil {
		return nil, err
	}
	return &parampb.GetGenerationResponse{Generation: gen}, nil
}
