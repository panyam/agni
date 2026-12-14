package param

import (
	"context"
	"slices"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// Resolver is a Fetcher that also answers which of a run's asked-for parameters it could supply, in
// the shape of PartSpecService.ResolvePartSpecs (agni issue 1207). A run asks for the symbols its
// rules read. A Resolver may fill a symbol no published spec states, by deriving it from the part's
// document, and it reports a Resolution for each part and symbol either way. So a part the corpus
// cannot answer for is named, with its document when one is known, rather than skipped.
type Resolver interface {
	Fetcher
	// Resolve returns a spec for each MPN that has one, the generation the published part was read
	// at, and one Resolution per MPN and symbol. Empty symbols asks for whole parts. An unreachable
	// corpus is an error. A part with no answer is a Resolution, never an error.
	Resolve(ctx context.Context, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error)
}

// ResolveStored answers a resolve request from published specs alone, so a Fetcher with nothing to
// derive from serves the same contract. Every pair the specs answer is RESOLUTION_SOURCE_CACHE, and
// every other pair is RESOLUTION_SOURCE_UNRESOLVED.
func ResolveStored(ctx context.Context, f Fetcher, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error) {
	specs, gen, err := f.BatchGet(ctx, distinctMPNs(mpns))
	if err != nil {
		return nil, 0, nil, err
	}
	return specs, gen, StoredResolutions(specs, mpns, symbols), nil
}

// StoredResolutions reports, for each distinct MPN and each symbol, whether specs states it. A spec
// states a symbol when one of its parameters has the same SymbolKey. With no symbols it reports one
// whole-part Resolution per MPN, answered when the MPN has a spec at all. MPNs keep the spelling
// they were asked with, in the order asked, so a caller can match an answer to its own key.
//
// A part number with an entry per maker gets a Resolution per entry and symbol, each naming its
// entry's maker, so one that needs a person says which maker's entry lacks the value (agni issue
// 2503).
func StoredResolutions(specs []*parampb.PartSpec, mpns, symbols []string) []*parampb.Resolution {
	byMPN := make(map[string][]*parampb.PartSpec, len(specs))
	for _, s := range specs {
		k := MPNKey(s.GetMpn())
		byMPN[k] = append(byMPN[k], s)
	}
	var out []*parampb.Resolution
	seen := map[string]bool{}
	for _, m := range mpns {
		k := MPNKey(m)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		entries := byMPN[k]
		if len(entries) == 0 {
			entries = []*parampb.PartSpec{nil}
		}
		for _, spec := range entries {
			if len(symbols) == 0 {
				out = append(out, storedResolution(m, "", spec))
				continue
			}
			for _, sym := range symbols {
				out = append(out, storedResolution(m, sym, spec))
			}
		}
	}
	return out
}

// StatedSymbols returns the SymbolKey of every parameter spec states. A nil spec states none.
func StatedSymbols(spec *parampb.PartSpec) map[string]bool {
	have := map[string]bool{}
	for _, p := range spec.GetParameters() {
		have[SymbolKey(p.GetSymbol())] = true
	}
	return have
}

// distinctMPNs returns each MPNKey once, in the order first asked, with no empty key.
func distinctMPNs(mpns []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mpns {
		k := MPNKey(m)
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// storedResolution answers one part and symbol from its published spec alone. An empty symbol asks
// for the part as a whole, answered when it has a spec.
func storedResolution(mpn, symbol string, spec *parampb.PartSpec) *parampb.Resolution {
	answered := spec != nil
	if symbol != "" {
		answered = StatedSymbols(spec)[SymbolKey(symbol)]
	}
	src := parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED
	if answered {
		src = parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE
	}
	return &parampb.Resolution{Mpn: mpn, Symbol: symbol, Source: src, Manufacturer: spec.GetManufacturer()}
}

// Asking returns p told to ask for symbols whenever it prefetches, so a caller that knows only
// Prefetch, such as the model build, still asks for what the rules read (agni issue 1207). The
// engine wraps its shared corpus this way with every symbol its catalog declares. A p that is not a
// SymbolPrefetcher, and an empty symbols, return p unchanged.
func Asking(p ParamProvider, symbols []string) ParamProvider {
	sp, ok := p.(SymbolPrefetcher)
	if !ok || len(symbols) == 0 {
		return p
	}
	return asking{inner: sp, symbols: slices.Clone(symbols)}
}

// asking is a SymbolPrefetcher that adds its symbols to every prefetch.
type asking struct {
	inner   SymbolPrefetcher
	symbols []string
}

func (a asking) Lookup(mpn string) *parampb.PartSpec { return a.inner.Lookup(mpn) }

func (a asking) Candidates(mpn string) []*parampb.PartSpec { return CandidatesOf(a.inner, mpn) }

func (a asking) Prefetch(ctx context.Context, mpns []string) error {
	return a.inner.PrefetchSymbols(ctx, mpns, a.symbols)
}

func (a asking) PrefetchSymbols(ctx context.Context, mpns, symbols []string) error {
	return a.inner.PrefetchSymbols(ctx, mpns, unionSymbols(a.symbols, symbols))
}

func (a asking) Resolution(mpn, symbol, maker string) *parampb.Resolution {
	return a.inner.Resolution(mpn, symbol, maker)
}

// CorpusOf passes through, so a corpus that names its layers still does when wrapped.
func (a asking) CorpusOf(spec *parampb.PartSpec) string {
	if n, ok := a.inner.(CorpusNamer); ok {
		return n.CorpusOf(spec)
	}
	return ""
}

// Version passes through, so a board's class layer keys on the corpus generation when wrapped.
func (a asking) Version() string { return VersionOf(a.inner) }

// unionSymbols returns a then each symbol of b with a SymbolKey a lacks.
func unionSymbols(a, b []string) []string {
	out := slices.Clone(a)
	seen := map[string]bool{}
	for _, s := range a {
		seen[SymbolKey(s)] = true
	}
	for _, s := range b {
		if k := SymbolKey(s); !seen[k] {
			seen[k] = true
			out = append(out, s)
		}
	}
	return out
}
