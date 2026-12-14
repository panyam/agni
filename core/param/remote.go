package param

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// Fetcher is a published PartSpec corpus reached over some transport, in the shape of the contract's
// PartSpecService (agni issue 749). It is declared here and is transport-neutral. So the engine owns
// the caching below, and a Connect or in-process implementation is only an adapter.
type Fetcher interface {
	// BatchGet returns the current spec for each MPN that has one. It also returns the corpus
	// generation it read the answer at. An MPN with no spec is absent, not an error.
	BatchGet(ctx context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error)
	// Generation returns the corpus generation alone.
	Generation(ctx context.Context) (uint64, error)
}

// Lister is a Fetcher that can return its whole corpus, so a reader can query the corpus itself
// rather than one design's parts (agni issue 2523). List returns every spec, in no order, with the
// generation it read them at.
type Lister interface {
	List(ctx context.Context) ([]*parampb.PartSpec, uint64, error)
}

// Prefetcher is a ParamProvider that has to fetch before it can answer. Imagine a provider that
// reaches its corpus over a network, and the service is unreachable. Lookup returns no error, so the
// provider could only return nil. A nil reads as "this part is not seeded", and every datasheet rule
// skips the part silently. folder.LoadSet's all-or-nothing rule exists to prevent that shrink. So whoever
// builds a model calls Prefetch with every MPN the design names, where a context and an error exist.
// Lookup then answers from what was fetched.
type Prefetcher interface {
	ParamProvider
	Prefetch(ctx context.Context, mpns []string) error
}

// Immediate is a Prefetcher whose Lookup fetches what it was not told to prefetch, since its corpus
// answers at once, such as a datasheet service agni started over a folder on this machine (agni issue
// 2523). A read can class a part through it before any model prefetches, and it answers the same on
// every call, so the read can be cached. A corpus across a network is never Immediate (agni issue
// 2501).
type Immediate interface {
	Prefetcher
	AnswersOnLookup()
}

// SymbolPrefetcher is a Prefetcher that can also be told which parameter symbols a run's rules
// will read (agni issue 1207). Over a Resolver it asks for exactly those, so a value no published
// spec states can be derived before the rules run. Resolution then reports, per part and symbol,
// how each was answered.
type SymbolPrefetcher interface {
	Prefetcher
	PrefetchSymbols(ctx context.Context, mpns, symbols []string) error
	Resolutions
}

// Resolutions reports how a datasheet tier answered a part's symbol. Resolution returns nil for a
// part never prefetched, so a caller can tell "not asked" from "asked and unresolved". maker picks
// the entry of that maker when the part number has one per maker (agni issue 2503), and empty takes
// the first.
type Resolutions interface {
	Resolution(mpn, symbol, maker string) *parampb.Resolution
}

// Remote is a caching Prefetcher over a Fetcher. It keeps every spec it has fetched. It also keeps
// every MPN that it learned has no spec. Both are kept until the corpus generation changes. It checks
// the generation at most once per maxAge, and a generation that moved empties the cache. So a spec
// published while a server runs reaches the next request without a restart.
type Remote struct {
	fetch  Fetcher
	maxAge time.Duration
	now    func() time.Time

	mu      sync.Mutex
	gen     uint64
	checked time.Time // when gen was last confirmed; zero before the first check
	specs   map[string]*parampb.PartSpec
	// all holds every maker's entry for each MPN fetched, the one in specs first (agni issue 2503).
	all map[string][]*parampb.PartSpec
	// resolved holds what a Resolver answered, by MPNKey and then SymbolKey. A symbol in it was
	// asked, so asking again answers from the cache.
	resolved map[string]map[string]*parampb.Resolution
	// byMaker holds every Resolution a Resolver gave that names a maker, by MPNKey (agni issue 2503).
	byMaker map[string][]*parampb.Resolution
}

// NewRemote returns a Remote over f that re-checks the corpus generation at most once per maxAge.
func NewRemote(f Fetcher, maxAge time.Duration) *Remote {
	return &Remote{fetch: f, maxAge: maxAge, now: time.Now, specs: map[string]*parampb.PartSpec{}, all: map[string][]*parampb.PartSpec{}, resolved: map[string]map[string]*parampb.Resolution{}, byMaker: map[string][]*parampb.Resolution{}}
}

// Version is the corpus generation this Remote last confirmed, or "" before its first check. It asks
// nothing, so a caller with no context can name the corpus a result was read under. Prefetch and
// Refresh move it.
func (r *Remote) Version() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.checked.IsZero() {
		return ""
	}
	return strconv.FormatUint(r.gen, 10)
}

// maxRefetch bounds how many times one Prefetch starts over because the generation moved under it.
const maxRefetch = 3

// Prefetch makes every named MPN answerable by Lookup, fetching what is not cached at the current
// generation in one batch. Any failure to reach the corpus is returned, never swallowed.
func (r *Remote) Prefetch(ctx context.Context, mpns []string) error {
	return r.PrefetchSymbols(ctx, mpns, nil)
}

// PrefetchSymbols is Prefetch for a run whose rules read symbols. When the Fetcher is a Resolver and
// symbols is not empty, it asks the Resolver for every part that lacks an answer for one of them,
// in one batch, and keeps each Resolution. A second ask for the same parts and symbols at the same
// generation fetches nothing. Over a plain Fetcher it fetches as Prefetch does.
func (r *Remote) PrefetchSymbols(ctx context.Context, mpns, symbols []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.checked.IsZero() || r.now().Sub(r.checked) >= r.maxAge {
		g, err := r.fetch.Generation(ctx)
		if err != nil {
			return fmt.Errorf("the PartSpec service: %w", err)
		}
		r.adopt(g)
	}
	resolver, _ := r.fetch.(Resolver)
	if len(symbols) == 0 {
		resolver = nil
	}
	for attempt := 0; attempt < maxRefetch; attempt++ {
		missing := r.missing(mpns, symbols, resolver != nil)
		if len(missing) == 0 {
			return nil
		}
		var (
			specs []*parampb.PartSpec
			res   []*parampb.Resolution
			g     uint64
			err   error
		)
		if resolver != nil {
			specs, g, res, err = resolver.Resolve(ctx, missing, symbols)
		} else {
			specs, g, err = r.fetch.BatchGet(ctx, missing)
		}
		if err != nil {
			return fmt.Errorf("the PartSpec service: %w", err)
		}
		if g != r.gen {
			// The corpus moved between the generation check and this answer, so everything cached
			// may be stale. Keep this answer, which is at g, and fetch the rest again.
			r.adopt(g)
		}
		for _, k := range missing {
			r.specs[k] = nil
			r.all[k] = nil
		}
		for _, s := range specs {
			k := MPNKey(s.GetMpn())
			if r.specs[k] == nil {
				r.specs[k] = s
			}
			r.all[k] = append(r.all[k], s)
		}
		for _, x := range res {
			k := MPNKey(x.GetMpn())
			if r.resolved[k] == nil {
				r.resolved[k] = map[string]*parampb.Resolution{}
			}
			if _, have := r.resolved[k][SymbolKey(x.GetSymbol())]; !have {
				r.resolved[k][SymbolKey(x.GetSymbol())] = x
			}
			if x.GetManufacturer() != "" {
				r.byMaker[k] = append(r.byMaker[k], x)
			}
		}
	}
	return fmt.Errorf("the PartSpec service: the corpus changed %d times during one fetch", maxRefetch)
}

// Resolution reports how a part's symbol was answered. A Resolver's own answer comes first. A part
// fetched without one answers from its spec, RESOLUTION_SOURCE_CACHE when the spec states the symbol
// and RESOLUTION_SOURCE_UNRESOLVED otherwise. A part never prefetched is nil.
func (r *Remote) Resolution(mpn, symbol, maker string) *parampb.Resolution {
	k := MPNKey(mpn)
	if k == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if maker != "" {
		for _, x := range r.byMaker[k] {
			if SymbolKey(x.GetSymbol()) == SymbolKey(symbol) && SameMaker(x.GetManufacturer(), maker) {
				return x
			}
		}
		if specs := ForMaker(r.all[k], maker, nil); len(specs) > 0 && r.resolved[k][SymbolKey(symbol)] == nil {
			return storedResolution(mpn, symbol, specs[0])
		}
	}
	if x := r.resolved[k][SymbolKey(symbol)]; x != nil {
		return x
	}
	spec, ok := r.specs[k]
	if !ok {
		return nil
	}
	return storedResolution(mpn, symbol, spec)
}

// Lookup answers from what Prefetch fetched. An MPN that was never prefetched answers nil, like an
// unseeded one, so a caller that skips Prefetch gets no datasheet tier rather than a wrong one.
func (r *Remote) Lookup(mpn string) *parampb.PartSpec {
	if MPNKey(mpn) == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.specs[MPNKey(mpn)]
}

// Candidates answers every maker's entry Prefetch fetched for an MPN, the one Lookup gives first.
func (r *Remote) Candidates(mpn string) []*parampb.PartSpec {
	if MPNKey(mpn) == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.all[MPNKey(mpn)])
}

// Refresh asks the corpus its generation now, whatever maxAge says, and reports whether it moved from
// the one this Remote last confirmed. A moved generation empties the cache, as Prefetch does. A host
// that prepares designs calls it on a timer, so a publish reaches the parts that follow the corpus
// without waiting for a request (agni issue 2501). The first call reports no move.
func (r *Remote) Refresh(ctx context.Context) (bool, error) {
	g, err := r.fetch.Generation(ctx)
	if err != nil {
		return false, fmt.Errorf("the PartSpec service: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	moved := !r.checked.IsZero() && g != r.gen
	r.adopt(g)
	return moved, nil
}

// adopt records generation g as current, emptying the cache when it differs from the one held.
func (r *Remote) adopt(g uint64) {
	if !r.checked.IsZero() && g != r.gen {
		r.specs = map[string]*parampb.PartSpec{}
		r.all = map[string][]*parampb.PartSpec{}
		r.resolved = map[string]map[string]*parampb.Resolution{}
		r.byMaker = map[string][]*parampb.Resolution{}
	}
	r.gen, r.checked = g, r.now()
}

// missing returns the upper-cased MPNs to fetch, each once. That is every MPN not yet cached and,
// when the fetch resolves symbols, every MPN with an asked symbol it has no Resolution for.
func (r *Remote) missing(mpns, symbols []string, resolving bool) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mpns {
		k := MPNKey(m)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		if _, ok := r.specs[k]; !ok || (resolving && !r.hasAll(k, symbols)) {
			out = append(out, k)
		}
	}
	return out
}

// hasAll reports whether the part keyed k has a Resolution for every symbol.
func (r *Remote) hasAll(k string, symbols []string) bool {
	for _, s := range symbols {
		if r.resolved[k][SymbolKey(s)] == nil {
			return false
		}
	}
	return true
}
