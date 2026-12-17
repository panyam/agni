package param

import (
	"context"
	"slices"
	"strings"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A citation names its corpus with one of these, so a verdict says whose transcription it relies on.
const (
	// CorpusProject is the design's own project params/, which the project owns.
	CorpusProject = "project"
	// CorpusShared is any corpus the design's project does not own, such as a --params directory or a
	// --params-url service.
	CorpusShared = "shared"
)

// Layer is one corpus in a Layered provider, with the name a citation reports it by.
type Layer struct {
	Name     string
	Provider ParamProvider
}

// CorpusNamer is a provider that can say which of its corpora a spec it returned came from.
type CorpusNamer interface {
	CorpusOf(spec *parampb.PartSpec) string
}

// Layered is a provider that asks each layer in order and answers with the first that seeds the MPN
// (agni issue 749). A project's own params/ is layered over a shared corpus this way. The project
// decides every part it seeds and the shared corpus answers for the rest. Without the layering, a
// project that seeds two parts would lose the datasheet tier for every other part.
//
// A layer with a nil provider is skipped. Layered prefetches through every layer that needs it, so a
// remote shared corpus under a local project corpus still fails loudly when it cannot be reached.
type Layered []Layer

// Versioned is a provider whose answers can change while a process runs, such as a corpus a server
// reaches over a network that a person publishes to (agni issue 2501). Version names what it answers
// now, and changes when its answers may have. A provider that is not Versioned answers the same for
// the life of the process.
type Versioned interface {
	Version() string
}

// VersionOf names what p answers now: the Version of each layer that is Versioned, in order, or ""
// when none is. A caller keys a result read under p on it, so a corpus that moves makes a new key.
func VersionOf(p ParamProvider) string {
	switch v := p.(type) {
	case Layered:
		var parts []string
		for _, layer := range v {
			if s := VersionOf(layer.Provider); s != "" {
				parts = append(parts, layer.Name+"="+s)
			}
		}
		return strings.Join(parts, ",")
	case Versioned:
		return v.Version()
	}
	return ""
}

// Lookup returns the first layer's spec for the MPN, or nil when no layer seeds it.
func (l Layered) Lookup(mpn string) *parampb.PartSpec {
	for _, layer := range l {
		if layer.Provider == nil {
			continue
		}
		if s := layer.Provider.Lookup(mpn); s != nil {
			return s
		}
	}
	return nil
}

// Candidates returns the first layer's entries for the MPN, so a project's entries for a part number
// stand in for the shared corpus's, as Lookup's spec does (agni issue 2503).
func (l Layered) Candidates(mpn string) []*parampb.PartSpec {
	for _, layer := range l {
		if c := CandidatesOf(layer.Provider, mpn); len(c) > 0 {
			return c
		}
	}
	return nil
}

// Prefetch implements Prefetcher by prefetching every layer that is one.
func (l Layered) Prefetch(ctx context.Context, mpns []string) error {
	for _, layer := range l {
		if p, ok := layer.Provider.(Prefetcher); ok {
			if err := p.Prefetch(ctx, mpns); err != nil {
				return err
			}
		}
	}
	return nil
}

// PrefetchSymbols implements SymbolPrefetcher. A layer that is one gets the symbols, and any other
// Prefetcher layer prefetches as Prefetch does.
func (l Layered) PrefetchSymbols(ctx context.Context, mpns, symbols []string) error {
	for _, layer := range l {
		var err error
		switch p := layer.Provider.(type) {
		case SymbolPrefetcher:
			err = p.PrefetchSymbols(ctx, mpns, symbols)
		case Prefetcher:
			err = p.Prefetch(ctx, mpns)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// Resolution follows Lookup, so it reports on the spec a rule actually reads. The first layer that
// seeds the part answers: a SymbolPrefetcher with its own Resolution, any other layer from its spec.
// A project's own spec wins the whole part, so a symbol it lacks is unresolved even when a lower
// layer derived it. When no layer seeds the part, the first SymbolPrefetcher's Resolution answers,
// which can name the part's document. With no SymbolPrefetcher layer at all, it returns nil.
func (l Layered) Resolution(mpn, symbol, maker string) *parampb.Resolution {
	if !l.resolves() {
		return nil
	}
	var fallback *parampb.Resolution
	for _, layer := range l {
		if layer.Provider == nil {
			continue
		}
		sp, isSP := layer.Provider.(SymbolPrefetcher)
		if specs := ForMaker(CandidatesOf(layer.Provider, mpn), maker, nil); len(specs) > 0 {
			if isSP {
				return sp.Resolution(mpn, symbol, maker)
			}
			return storedResolution(mpn, symbol, specs[0])
		}
		if isSP && fallback == nil {
			fallback = sp.Resolution(mpn, symbol, maker)
		}
	}
	return fallback
}

// resolves reports whether any layer is a SymbolPrefetcher.
func (l Layered) resolves() bool {
	for _, layer := range l {
		if _, ok := layer.Provider.(SymbolPrefetcher); ok {
			return true
		}
	}
	return false
}

// CorpusOf names the layer a spec came from. That is the first layer whose own Lookup of the spec's
// MPN returns that same spec. It compares by identity rather than by MPN, because a lower layer can
// seed the same MPN, and a citation relies only on the spec actually returned. It returns "" when no
// layer returned the spec.
func (l Layered) CorpusOf(spec *parampb.PartSpec) string {
	if spec == nil {
		return ""
	}
	for _, layer := range l {
		if layer.Provider != nil && layer.Provider.Lookup(spec.GetMpn()) == spec {
			return layer.Name
		}
	}
	return ""
}

var (
	_ Prefetcher       = Layered(nil)
	_ SymbolPrefetcher = Layered(nil)
	_ SymbolPrefetcher = (*Remote)(nil)
	_ CorpusNamer      = Layered(nil)
)

// Fetches reports whether reading p goes beyond the process. It is true when p, or any layer of a
// Layered, fetches over the network, meaning it is a Prefetcher other than Layered or Merged. A local set,
// a nil provider, and a Layered or Merged of only those do not fetch. Both implement Prefetch to
// forward to what they hold, so asking whether a provider is a Prefetcher says nothing about whether it
// fetches. A cache deciding whether an answer can outlive the request asks Fetches instead (agni
// issue 915).
func Fetches(p ParamProvider) bool {
	switch v := p.(type) {
	case nil:
		return false
	case Layered:
		for _, layer := range v {
			if Fetches(layer.Provider) {
				return true
			}
		}
		return false
	case *Merged:
		return slices.ContainsFunc(v.members, Fetches)
	case Prefetcher:
		return true
	}
	return false
}
