package dsservice

import (
	"context"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/candidate"
	"github.com/panyam/agni/datasheet/derive"
	candpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/candidate"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// DerivingStore is a published corpus that also resolves (agni issue 1207). A run asks it for the
// symbols its rules read. A symbol the published spec states answers from the corpus. A symbol it
// does not state is derived from the part's datasheet: the corpus's listing names the document by
// the part's ordering code (agni issue 2516), DocLoader reads its doc-IR, and derive.Run classifies it through the recipes. Only the doc-IR is
// read, so nothing extracts a PDF during a run.
//
// A derived value waits for a person unless derive could prove its conditions. Derive keeps its
// trust defaults (datasheet-layer.md#trust-defaults): a row with no conditions channel is
// under-specified, and a row qualified by printed text, such as TI's "over operating free-air
// temperature range", is not machine-comparable. Such a symbol resolves NEEDS_PERSON with its
// document named, and the derived row still travels in the spec as the candidate a person
// confirms. Only a machine-comparable derived row resolves RECIPE, and it keeps derive's confidence,
// below 1, so a finding over it is provisional.
//
// Nothing derived is published or kept. Derivation is a pure function of the doc-IR and the
// recipes, and the engine's param.Remote caches the answer until the corpus generation moves.
type DerivingStore struct {
	param.Fetcher
	docs    DocLoader
	listing param.Listing
	recipes []*derivepb.Recipe
	patches []*derivepb.Patch
}

// NewDerivingStore resolves over published, the corpus's published specs. listing names each part's
// datasheet, and is read on every call, so a new row needs no restart. A row whose document is not a
// mount URI, such as a source_url, has no doc-IR to derive from, so its part needs a person.
func NewDerivingStore(published param.Fetcher, docs DocLoader, listing param.Listing, recipes []*derivepb.Recipe, patches []*derivepb.Patch) *DerivingStore {
	return &DerivingStore{Fetcher: published, docs: docs, listing: listing, recipes: recipes, patches: patches}
}

var _ param.Resolver = (*DerivingStore)(nil)

// Propose offers the rows its recipes derive from the document for the requested symbol, as
// candidate.DerivedSource does (agni issue 261). The corpus that derives a value for a run is the
// one that proposes it to the person who confirms it, so both read the same recipes.
func (s *DerivingStore) Propose(req *candpb.Request, d *docpb.Document) ([]*candpb.Candidate, error) {
	return candidate.DerivedSource{Recipes: s.recipes, Patches: s.patches}.Propose(req, d)
}

var _ candidate.Source = (*DerivingStore)(nil)

// Derivation runs the recipes over d for mpn and returns the run's manifest, the same run Resolve and
// Propose make (agni issue 1212). The listing's row for mpn gives the document's number and revision,
// as it does for a resolved part. A part with no such row runs with none, and the manifest then has
// an unidentified-document gap.
func (s *DerivingStore) Derivation(ctx context.Context, d *docpb.Document, mpn string) (*derivepb.RunManifest, error) {
	title := ""
	if s.listing != nil {
		rows, err := s.listing.Datasheets(ctx)
		if err != nil {
			return nil, err
		}
		if listed := param.ListedFor(rows, mpn); len(listed) > 0 {
			title = param.DocumentTitle(listed[0])
		}
	}
	_, manifest, err := derive.Run(d, s.recipes, s.patches, derive.Identity{MPN: mpn, Title: title})
	return manifest, err
}

var _ Deriver = (*DerivingStore)(nil)

// Resolve answers each part and symbol from the published spec, else from the part's derived
// doc-IR. A part whose document has no doc-IR yet, whose doc-IR the recipes find nothing in, or
// whose derived row cannot be compared unattended needs a person, and its resolution names the
// document. A part with no document is unresolved. A
// corpus that cannot be read, or a listing that does not parse, is an error.
func (s *DerivingStore) Resolve(ctx context.Context, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error) {
	asked := distinct(mpns)
	keys := make([]string, len(asked))
	for i, m := range asked {
		keys[i] = param.MPNKey(m)
	}
	published, gen, err := s.BatchGet(ctx, keys)
	if err != nil {
		return nil, 0, nil, err
	}
	docs, err := param.DocumentsFor(ctx, s.listing, asked)
	if err != nil {
		return nil, 0, nil, err
	}
	// A derived spec cites its datasheet by the listing row's number and revision (agni issue 290).
	titles := map[string]string{}
	if s.listing != nil {
		rows, err := s.listing.Datasheets(ctx)
		if err != nil {
			return nil, 0, nil, err
		}
		for i, m := range asked {
			if listed := param.ListedFor(rows, m); len(listed) > 0 {
				titles[keys[i]] = param.DocumentTitle(listed[0])
			}
		}
	}
	byMPN := map[string]*parampb.PartSpec{}
	makers := map[string][]*parampb.PartSpec{}
	for _, p := range published {
		k := param.MPNKey(p.GetMpn())
		if byMPN[k] == nil {
			byMPN[k] = p
		}
		makers[k] = append(makers[k], p)
	}
	var specs []*parampb.PartSpec
	var res []*parampb.Resolution
	for i, m := range asked {
		k := keys[i]
		if len(makers[k]) > 1 {
			// A part number with an entry per maker answers per entry from what is published, each
			// resolution naming its maker, and a value an entry lacks needs a person with the
			// part's document (agni issue 2503). Deriving fills one spec per part number, so it
			// waits for a part number with one maker.
			specs = append(specs, makers[k]...)
			for _, r := range param.StoredResolutions(makers[k], []string{m}, symbols) {
				if r.GetSource() == parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED && docs[k] != "" {
					r.Source, r.Document = parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, docs[k]
				}
				res = append(res, r)
			}
			continue
		}
		spec, doc := byMPN[k], docs[k]
		stated := param.StatedSymbols(spec)
		need := map[string]bool{}
		for _, sym := range symbols {
			if !stated[param.SymbolKey(sym)] {
				need[param.SymbolKey(sym)] = true
			}
		}
		var derived *parampb.PartSpec
		if doc != "" && (len(need) > 0 || (len(symbols) == 0 && spec == nil)) {
			derived = s.derive(ctx, k, doc, titles[k])
		}
		comparable := comparableSymbols(derived)
		source := func(sym string) parampb.ResolutionSource {
			switch {
			case sym == "" && spec != nil, sym != "" && stated[param.SymbolKey(sym)]:
				return parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE
			case sym == "" && len(comparable) > 0, sym != "" && comparable[param.SymbolKey(sym)]:
				return parampb.ResolutionSource_RESOLUTION_SOURCE_RECIPE
			case doc != "":
				return parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON
			}
			return parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED
		}
		if len(symbols) == 0 {
			res = append(res, &parampb.Resolution{Mpn: m, Source: source(""), Document: doc})
		}
		for _, sym := range symbols {
			res = append(res, &parampb.Resolution{Mpn: m, Symbol: sym, Source: source(sym), Document: doc})
		}
		if merged := merge(spec, derived, need); merged != nil {
			specs = append(specs, merged)
		}
	}
	return specs, gen, res, nil
}

// derive reads the part's doc-IR and runs the recipes over it. It returns nil when the document has
// no doc-IR, cannot be read, or yields nothing. That part then needs a person, which its resolution
// says, rather than failing every other part in the batch.
func (s *DerivingStore) derive(ctx context.Context, mpn, doc, title string) *parampb.PartSpec {
	uri, err := mounts.ParseURI(doc)
	if err != nil {
		return nil
	}
	d, err := s.docs.Document(ctx, uri)
	if err != nil || d == nil {
		return nil
	}
	spec, _, err := derive.Run(d, s.recipes, s.patches, derive.Identity{MPN: mpn, Locator: doc, Title: title})
	if err != nil || len(spec.GetParameters()) == 0 {
		return nil
	}
	return spec
}

// comparableSymbols returns the SymbolKey of every derived row a rule may compare unattended.
func comparableSymbols(spec *parampb.PartSpec) map[string]bool {
	out := map[string]bool{}
	for _, p := range spec.GetParameters() {
		if param.MachineComparable(p) {
			out[param.SymbolKey(p.GetSymbol())] = true
		}
	}
	return out
}

// merge adds to a published spec the derived parameters whose symbol it lacked and the run asked
// for. A part with no published spec takes the derived one whole. A derived document reference is
// renamed so it cannot collide with one the published spec cites. A merge that fails validation
// keeps the published spec alone.
func merge(spec, derived *parampb.PartSpec, need map[string]bool) *parampb.PartSpec {
	if derived == nil {
		return spec
	}
	if spec == nil {
		return derived
	}
	out := proto.Clone(spec).(*parampb.PartSpec)
	ref := map[string]string{}
	for _, d := range derived.GetDocs() {
		id := "derived-" + d.GetId()
		ref[d.GetId()] = id
		c := proto.Clone(d).(*parampb.SourceDoc)
		c.Id = id
		out.Docs = append(out.Docs, c)
	}
	added := false
	for _, p := range derived.GetParameters() {
		if !need[param.SymbolKey(p.GetSymbol())] {
			continue
		}
		c := proto.Clone(p).(*parampb.Parameter)
		if c.Prov != nil {
			c.Prov.DocRef = ref[c.Prov.GetDocRef()]
		}
		out.Parameters = append(out.Parameters, c)
		added = true
	}
	if !added {
		return spec
	}
	if err := param.Validate(out); err != nil {
		return spec
	}
	return out
}

// distinct returns each part number once by param.MPNKey, in the spelling first asked, skipping
// empty ones.
func distinct(mpns []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mpns {
		k := param.MPNKey(m)
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, m)
		}
	}
	return out
}

// List lists the published corpus when it can be listed whole (agni issue 2523). It lists what was
// published, never what derive would fill.
func (s *DerivingStore) List(ctx context.Context) ([]*parampb.PartSpec, uint64, error) {
	lister, ok := s.Fetcher.(param.Lister)
	if !ok {
		return nil, 0, param.ErrNotListable
	}
	return lister.List(ctx)
}
