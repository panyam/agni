// Package folder reads a datasheet corpus kept as files: a folder or a bucket prefix of PartSpec
// textprotos, its corpus.index.json, and its index.yaml listing (agni issues 2474, 2516, 2536). agni
// reads datasheet facts only through a datasheet service, so these readers live in the datasheet
// module, and core/param keeps the contract they serve.
package folder

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// LoadSet walks fsys for *.textproto PartSpecs, validates each, and indexes them by
// MPN. It is all-or-nothing. Any file that fails to parse or Validate, and any two
// files claiming the same MPN, fail the whole load with the offending file named, so a
// bad spec never silently shrinks the corpus.
func LoadSet(fsys fs.FS) (param.ParamSet, error) {
	files, err := LoadCorpus(fsys)
	if err != nil {
		return nil, err
	}
	set := make(param.ParamSet, len(files))
	for _, f := range files {
		set.Seed(f.Spec)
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
// anything. Every file must parse and Validate. Two files may seed one MPN only when each names its
// manufacturer and the two are different makers (agni issue 2503). Any other pair fails the load. Files
// come back in walk order, which is lexical by path. The datasheet service builds its corpus index
// from LoadCorpus, so the index and every eager load agree on what the corpus holds.
func LoadCorpus(fsys fs.FS) ([]SeededFile, error) {
	var files []SeededFile
	type seeded struct{ maker, path string }
	from := map[string][]seeded{}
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
		spec, err := param.Load(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if err := param.Validate(spec); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		key := param.MPNKey(spec.Mpn)
		for _, prev := range from[key] {
			if prev.maker == "" || spec.GetManufacturer() == "" || param.SameMaker(prev.maker, spec.GetManufacturer()) {
				return fmt.Errorf("%s: duplicate spec for mpn %q (already loaded from %s); two makers' entries for one part number each need their manufacturer", path, spec.Mpn, prev.path)
			}
		}
		from[key] = append(from[key], seeded{spec.GetManufacturer(), path})
		files = append(files, SeededFile{Spec: spec, File: path, Data: data})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
