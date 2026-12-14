package param

import (
	"bytes"
	"fmt"
	"io/fs"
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

// Lookup returns the spec seeded for an MPN, or nil, matching as MPNKey does.
func (s ParamSet) Lookup(mpn string) *parampb.PartSpec {
	if s == nil || MPNKey(mpn) == "" {
		return nil
	}
	return s[MPNKey(mpn)]
}

// LoadSet walks fsys for *.textproto PartSpecs, validates each, and indexes them by
// MPN. It is all-or-nothing. Any file that fails to parse or Validate, and any two
// files claiming the same MPN, fail the whole load with the offending file named, so a
// bad spec never silently shrinks the corpus.
func LoadSet(fsys fs.FS) (ParamSet, error) {
	files, err := LoadCorpus(fsys)
	if err != nil {
		return nil, err
	}
	set := make(ParamSet, len(files))
	for _, f := range files {
		set[MPNKey(f.Spec.Mpn)] = f.Spec
	}
	return set, nil
}

// SeededFile is one corpus file as LoadCorpus read it. It holds the spec, its path within the corpus,
// and the bytes it was parsed from. A caller that keeps an index of the corpus can then hash exactly
// what was validated rather than reading the file a second time.
type SeededFile struct {
	Spec *parampb.PartSpec
	File string
	Data []byte
}

// LoadCorpus makes the same walk as LoadSet and keeps each file. It applies the same all-or-nothing
// rules. Only *.textproto is read, and a workbench draft is never one, so a draft never seeds
// anything. Every file must parse and Validate, and two files claiming one MPN fail the load. Files
// come back in walk order, which is lexical by path. The datasheet service builds its corpus index
// from LoadCorpus, so the index and every eager load agree on what the corpus holds.
func LoadCorpus(fsys fs.FS) ([]SeededFile, error) {
	var files []SeededFile
	from := map[string]string{}
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".textproto") {
			return nil
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		spec, err := Load(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if err := Validate(spec); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		key := MPNKey(spec.Mpn)
		if prev, dup := from[key]; dup {
			return fmt.Errorf("%s: duplicate spec for mpn %q (already loaded from %s)", path, spec.Mpn, prev)
		}
		from[key] = path
		files = append(files, SeededFile{Spec: spec, File: path, Data: data})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
