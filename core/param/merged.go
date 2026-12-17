package param

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"google.golang.org/protobuf/proto"
)

// Merged is one corpus spread over several services, read as one by parameter (agni issue 2706). A
// team runs a seeded folder and a workbench side by side. The folder has a spec for a part, and a
// person publishes a value the folder lacks in the workbench. Layered would answer with the folder's
// spec alone and hide the published value. Merged answers with one spec per part and maker, built
// by MergeSpecs from every member's entry in member order.
//
// Merged never crosses corpora. A project's corpus and the shared corpus each merge their own
// services, and Layered then puts the project's spec over the shared one for the whole part (agni
// issue 749).
//
// Lookup and Candidates return the same pointer for as long as every member returns the same
// entries, so Layered.CorpusOf can still match a spec by identity. Build one with Merge.
type Merged struct {
	members []ParamProvider

	mu    sync.Mutex
	cache map[string]mergedEntry
}

// mergedEntry is the merge of one part number's entries, kept while the members' entries are the
// same pointers.
type mergedEntry struct {
	inputs []*parampb.PartSpec
	out    []*parampb.PartSpec
}

// Merge returns one provider over members in order, the first member's values winning. A nil member
// is left out. It returns nil for no members and the member itself for one, so a run with one
// service reads it exactly as before.
func Merge(members ...ParamProvider) ParamProvider {
	members = slices.DeleteFunc(slices.Clone(members), func(p ParamProvider) bool { return p == nil })
	switch len(members) {
	case 0:
		return nil
	case 1:
		return members[0]
	}
	return &Merged{members: members, cache: map[string]mergedEntry{}}
}

// Members returns the providers m merges, in order. A caller that keeps only some of them, such as
// the local layers of a corpus, merges what it keeps with Merge.
func (m *Merged) Members() []ParamProvider { return slices.Clone(m.members) }

// Lookup returns the merged spec for the maker of the first member's entry, or nil when no member
// has the part.
func (m *Merged) Lookup(mpn string) *parampb.PartSpec {
	if c := m.Candidates(mpn); len(c) > 0 {
		return c[0]
	}
	return nil
}

// Candidates returns one merged spec per maker across the members, as MergeEntries builds them. A
// spec that states no maker merges only with others that state none, since a maker named on one side
// and not the other could be two parts.
func (m *Merged) Candidates(mpn string) []*parampb.PartSpec {
	k := MPNKey(mpn)
	if k == "" {
		return nil
	}
	var inputs []*parampb.PartSpec
	for _, p := range m.members {
		inputs = append(inputs, CandidatesOf(p, mpn)...)
	}
	if len(inputs) == 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if e, ok := m.cache[k]; ok && slices.Equal(e.inputs, inputs) {
		return slices.Clone(e.out)
	}
	out := MergeEntries(inputs)
	m.cache[k] = mergedEntry{inputs: inputs, out: out}
	return slices.Clone(out)
}

// MergeEntries merges one part number's entries from several services, given in service order, into
// one spec per maker with MergeSpecs. Makers come out in the order each first appears. An entry that
// states no maker merges only with others that state none.
func MergeEntries(specs []*parampb.PartSpec) []*parampb.PartSpec {
	var groups [][]*parampb.PartSpec
	for _, s := range specs {
		if s == nil {
			continue
		}
		i := slices.IndexFunc(groups, func(g []*parampb.PartSpec) bool { return sameEntryMaker(g[0], s) })
		if i < 0 {
			groups = append(groups, []*parampb.PartSpec{s})
			continue
		}
		groups[i] = append(groups[i], s)
	}
	out := make([]*parampb.PartSpec, len(groups))
	for i, g := range groups {
		out[i] = MergeSpecs(g...)
	}
	return out
}

// sameEntryMaker reports whether two entries for one part number are the same maker's part. Two
// entries that state no maker are, and an entry that states none never matches one that does.
func sameEntryMaker(a, b *parampb.PartSpec) bool {
	ma, mb := strings.TrimSpace(a.GetManufacturer()), strings.TrimSpace(b.GetManufacturer())
	if ma == "" || mb == "" {
		return ma == mb
	}
	return SameMaker(ma, mb)
}

// Prefetch prefetches every member that is a Prefetcher, and returns the first error.
func (m *Merged) Prefetch(ctx context.Context, mpns []string) error {
	return m.PrefetchSymbols(ctx, mpns, nil)
}

// PrefetchSymbols tells every member that is a SymbolPrefetcher the symbols, and prefetches every
// other Prefetcher member, as Layered does. Every member is asked, since a lower member can hold the
// value an upper one lacks.
func (m *Merged) PrefetchSymbols(ctx context.Context, mpns, symbols []string) error {
	for _, p := range m.members {
		var err error
		switch v := p.(type) {
		case SymbolPrefetcher:
			err = v.PrefetchSymbols(ctx, mpns, symbols)
		case Prefetcher:
			err = v.Prefetch(ctx, mpns)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// Resolution reports how the merged spec answers a part's symbol. The first member whose
// Resolution answers it (RESOLUTION_SOURCE_CACHE or RESOLUTION_SOURCE_RECIPE) gives it, matching the
// member MergeSpecs took the value from. When none answers, the first member that says a person is
// needed gives it, since that one can point at a document. Otherwise the first member with any
// Resolution gives it. A member that is not a Resolutions answers from its stored entry. With no
// member that is a Resolutions, it returns nil, as Layered does.
func (m *Merged) Resolution(mpn, symbol, maker string) *parampb.Resolution {
	if !slices.ContainsFunc(m.members, func(p ParamProvider) bool { _, ok := p.(Resolutions); return ok }) {
		return nil
	}
	var person, first *parampb.Resolution
	for _, p := range m.members {
		var r *parampb.Resolution
		if res, ok := p.(Resolutions); ok {
			r = res.Resolution(mpn, symbol, maker)
		} else if specs := ForMaker(CandidatesOf(p, mpn), maker, nil); len(specs) > 0 {
			r = storedResolution(mpn, symbol, specs[0])
		}
		switch r.GetSource() {
		case parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE, parampb.ResolutionSource_RESOLUTION_SOURCE_RECIPE:
			return r
		case parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON:
			if person == nil {
				person = r
			}
		}
		if first == nil {
			first = r
		}
	}
	if person != nil {
		return person
	}
	return first
}

// Version names every member's Version by its position, or "" when no member is Versioned, so a
// result read under m is keyed on every service it read.
func (m *Merged) Version() string {
	var parts []string
	for i, p := range m.members {
		if v := VersionOf(p); v != "" {
			parts = append(parts, strconv.Itoa(i)+":"+v)
		}
	}
	return strings.Join(parts, ";")
}

var (
	_ SymbolPrefetcher = (*Merged)(nil)
	_ Candidates       = (*Merged)(nil)
	_ Versioned        = (*Merged)(nil)
)

// paramKey is what MergeSpecs merges parameter rows by: the symbol as SymbolKey spells it, and the
// limit kind. An absolute maximum and an operating range for one symbol are two keys.
type paramKey struct {
	symbol string
	kind   parampb.LimitKind
}

func keyOf(p *parampb.Parameter) paramKey {
	return paramKey{symbol: SymbolKey(p.GetSymbol()), kind: p.GetLimitKind()}
}

// MergeSpecs merges entries for one part number and maker, the first entry's values winning. It
// returns specs[0] itself when only one entry is not nil, and a new spec otherwise. It changes none
// of its arguments.
//
//   - A parameter row goes in when no earlier entry has a row with its symbol and limit kind. A later
//     entry gives every row it has for a key, so the conditions and pins one source states for a value
//     stay together.
//   - The pin table (pins, packages and relations) comes whole from the first entry that has one. A
//     later entry's row that names pins goes in only when each pin it names has the same id and name
//     in that table. Otherwise it is left out, since a row with no pins would read as one for the part
//     as a whole.
//   - Every entry's documents go in. A later document whose id an earlier one already uses, for a
//     different document, gets a new id, and the rows and pins that cite it cite the new one.
//   - Manufacturer and device class come from the first entry that states one, and each attribute
//     from the first entry that has it.
func MergeSpecs(specs ...*parampb.PartSpec) *parampb.PartSpec {
	specs = slices.DeleteFunc(slices.Clone(specs), func(s *parampb.PartSpec) bool { return s == nil })
	switch len(specs) {
	case 0:
		return nil
	case 1:
		return specs[0]
	}
	out := proto.Clone(specs[0]).(*parampb.PartSpec)
	have := map[paramKey]bool{}
	for _, p := range out.GetParameters() {
		have[keyOf(p)] = true
	}
	hasPinTable := func(s *parampb.PartSpec) bool {
		return len(s.GetPins())+len(s.GetPackages())+len(s.GetRelations()) > 0
	}
	for _, s := range specs[1:] {
		ref := mergeDocs(out, s)
		if strings.TrimSpace(out.GetManufacturer()) == "" {
			out.Manufacturer = s.GetManufacturer()
		}
		if strings.TrimSpace(out.GetDeviceClass()) == "" {
			out.DeviceClass = s.GetDeviceClass()
		}
		for k, v := range s.GetAttributes() {
			if _, ok := out.GetAttributes()[k]; !ok {
				if out.Attributes == nil {
					out.Attributes = map[string]string{}
				}
				out.Attributes[k] = v
			}
		}
		tookPins := false
		if !hasPinTable(out) && hasPinTable(s) {
			tookPins = true
			for _, p := range s.GetPins() {
				c := proto.Clone(p).(*parampb.Pin)
				recite(c.GetProv(), ref)
				out.Pins = append(out.Pins, c)
			}
			for _, p := range s.GetPackages() {
				out.Packages = append(out.Packages, proto.Clone(p).(*parampb.Package))
			}
			for _, r := range s.GetRelations() {
				c := proto.Clone(r).(*parampb.PinRelation)
				recite(c.GetProv(), ref)
				out.Relations = append(out.Relations, c)
			}
		}
		added := map[paramKey]bool{}
		for _, p := range s.GetParameters() {
			k := keyOf(p)
			if have[k] {
				continue
			}
			if !tookPins && len(p.GetPinRefs()) > 0 && !samePins(out, s, p.GetPinRefs()) {
				continue
			}
			c := proto.Clone(p).(*parampb.Parameter)
			recite(c.GetProv(), ref)
			out.Parameters = append(out.Parameters, c)
			added[k] = true
		}
		for k := range added {
			have[k] = true
		}
	}
	return out
}

// mergeDocs adds s's documents to out and returns the id each of s's documents has in out. A
// document equal to one out already has keeps that one's id.
func mergeDocs(out, s *parampb.PartSpec) map[string]string {
	ids := map[string]*parampb.SourceDoc{}
	for _, d := range out.GetDocs() {
		ids[d.GetId()] = d
	}
	ref := map[string]string{}
	for _, d := range s.GetDocs() {
		id := d.GetId()
		if prior, ok := ids[id]; ok {
			if proto.Equal(prior, d) {
				ref[id] = id
				continue
			}
			for n := 2; ; n++ {
				id = d.GetId() + "~" + strconv.Itoa(n)
				if ids[id] == nil {
					break
				}
			}
		}
		c := proto.Clone(d).(*parampb.SourceDoc)
		c.Id = id
		ids[id] = c
		ref[d.GetId()] = id
		out.Docs = append(out.Docs, c)
	}
	return ref
}

// recite points prov at the id its document has in the merged spec.
func recite(prov *parampb.ParamProvenance, ref map[string]string) {
	if prov == nil {
		return
	}
	if id, ok := ref[prov.GetDocRef()]; ok {
		prov.DocRef = id
	}
}

// samePins reports whether every pin id in refs names a pin of from that out has under the same id
// and name.
func samePins(out, from *parampb.PartSpec, refs []string) bool {
	for _, id := range refs {
		a := pinOfID(from, id)
		b := pinOfID(out, id)
		if a == nil || b == nil || !strings.EqualFold(strings.TrimSpace(a.GetName()), strings.TrimSpace(b.GetName())) {
			return false
		}
	}
	return true
}

func pinOfID(s *parampb.PartSpec, id string) *parampb.Pin {
	for _, p := range s.GetPins() {
		if p.GetId() == id {
			return p
		}
	}
	return nil
}
