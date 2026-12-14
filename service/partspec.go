package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// PartSpecService serves the contract's PartSpecService over a param.Fetcher (agni issue 2474).
// `agnids params serve`, the datasheet service's read side, runs it over a folder.DirFetcher, and agni
// is its client through `agni serve --params-url`. Another source serves the same rpcs, from its own
// Fetcher or over its own transport.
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

// listPageSize is ListPartSpecs' page when the request names none, and its cap when one names more.
const listPageSize = 500

// ListPartSpecs pages through every spec the store holds, in order of part number compared
// case-insensitively (agni issue 2523). A page token is the base64 of the last part number on the
// page before, so a page reads from the store as it stands, and the generation says whether it moved.
// A store that is no param.Lister answers ErrUnimplemented.
func (s *PartSpecService) ListPartSpecs(ctx context.Context, req *parampb.ListPartSpecsRequest) (*parampb.ListPartSpecsResponse, error) {
	lister, ok := s.store.(param.Lister)
	if !ok {
		return nil, fmt.Errorf("%w: this corpus cannot be listed whole", ErrUnimplemented)
	}
	after := ""
	if t := req.GetPageToken(); t != "" {
		b, err := base64.RawURLEncoding.DecodeString(t)
		if err != nil {
			return nil, fmt.Errorf("%w: page_token %q is not one this service wrote", ErrInvalidArgument, t)
		}
		after = string(b)
	}
	specs, gen, err := lister.List(ctx)
	if errors.Is(err, param.ErrNotListable) {
		return nil, fmt.Errorf("%w: %v", ErrUnimplemented, err)
	}
	if err != nil {
		return nil, err
	}
	slices.SortFunc(specs, func(a, b *parampb.PartSpec) int {
		return strings.Compare(param.MPNKey(a.GetMpn()), param.MPNKey(b.GetMpn()))
	})
	size := int(req.GetPageSize())
	if size <= 0 || size > listPageSize {
		size = listPageSize
	}
	start, _ := slices.BinarySearchFunc(specs, after, func(sp *parampb.PartSpec, key string) int {
		if c := strings.Compare(param.MPNKey(sp.GetMpn()), key); c != 0 || key == "" {
			return c
		}
		return 0
	})
	if after != "" {
		for start < len(specs) && param.MPNKey(specs[start].GetMpn()) <= after {
			start++
		}
	}
	end := min(start+size, len(specs))
	out := &parampb.ListPartSpecsResponse{Specs: specs[start:end], Generation: gen}
	if end < len(specs) {
		out.NextPageToken = base64.RawURLEncoding.EncodeToString([]byte(param.MPNKey(specs[end-1].GetMpn())))
	}
	return out, nil
}
