package param

import (
	"sort"
	"strings"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// ParamProvider is the one call the model makes to reach a part's seeded datasheet spec, given
// its MPN. A part's ratings are the same for every design that uses the MPN, so the source is
// pluggable rather than tied to one on-disk corpus. Backends are ParamSet (a textproto corpus
// loaded from a directory) and ProviderFunc (an in-memory mock), and a shared datasheet service
// would slot in behind this one method with no rule or model change.
type ParamProvider interface {
	// Lookup returns the spec seeded for an MPN, or nil when the part is unseeded or unknown.
	// A nil return keeps datasheet-backed rules silent by construction (skip, never false-pass).
	Lookup(mpn string) *parampb.PartSpec
}

// ProviderFunc adapts a plain lookup function to ParamProvider (the http.HandlerFunc pattern),
// for in-memory mocks and tests: param.ProviderFunc(func(mpn string) *param.PartSpec { ... }).
type ProviderFunc func(mpn string) *parampb.PartSpec

// Lookup calls the wrapped function.
func (f ProviderFunc) Lookup(mpn string) *parampb.PartSpec { return f(mpn) }

// ParamSet is a seeded parameter corpus of PartSpecs indexed by upper-cased MPN. It is the
// directory-backed ParamProvider, and the spec-side half of the WS10-003 validation join (design
// component -> PartSpec). A nil or empty ParamSet is valid and means nothing is seeded, so every
// Lookup misses.
type ParamSet map[string]*parampb.PartSpec

// MPNKey is the key an MPN is seeded and looked up under: upper-cased, since vendor and BOM casing of
// the same MPN routinely differ, with the spaces around it trimmed, since a schematic field typed as
// "SIC431AED-T1-GE3 " names the same part (agni issue 2476). There is no other normalization (no
// suffix stripping, no package-code fuzzing), because a near-miss MPN is a different part until a
// human says otherwise.
func MPNKey(mpn string) string { return strings.ToUpper(strings.TrimSpace(mpn)) }

// Lookup returns the spec seeded for an MPN, or nil, matching as MPNKey does. When several makers'
// entries seed it, Lookup answers the first loaded, and Candidates answers them all.
func (s ParamSet) Lookup(mpn string) *parampb.PartSpec {
	if s == nil || MPNKey(mpn) == "" {
		return nil
	}
	return s[MPNKey(mpn)]
}

// makerSep joins an MPN's key to a maker's key, for each maker's entry after the first one loaded for
// that MPN (agni issue 2503). The first entry keeps the MPN's own key, so Lookup and a hand-built
// ParamSet keyed by MPN work as before.
const makerSep = "\x00"

// Candidates returns every maker's entry for an MPN, the first loaded first and the rest by maker.
func (s ParamSet) Candidates(mpn string) []*parampb.PartSpec {
	k := MPNKey(mpn)
	if s == nil || k == "" {
		return nil
	}
	var out []*parampb.PartSpec
	if v := s[k]; v != nil {
		out = append(out, v)
	}
	var others []string
	for key := range s {
		if strings.HasPrefix(key, k+makerSep) {
			others = append(others, key)
		}
	}
	sort.Strings(others)
	for _, key := range others {
		out = append(out, s[key])
	}
	return out
}

// Seed adds spec to s under its MPN, or, when another maker's entry already holds that MPN, under the
// MPN and its maker, so Lookup keeps answering the first loaded and Candidates answers each (agni issue
// 2503). A loader that has checked two entries are different makers seeds both through it.
func (s ParamSet) Seed(spec *parampb.PartSpec) {
	k := MPNKey(spec.GetMpn())
	if _, taken := s[k]; taken {
		k += makerSep + MakerKey(spec.GetManufacturer())
	}
	s[k] = spec
}
