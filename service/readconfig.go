package service

import (
	"fmt"
	"slices"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
)

// A project, a design and a request each name what a read uses by kind, in a ReadConfig, and what a
// check applies, in a CheckConfig (agni issues 2677, 2678, docsite architecture/read-config.md).
// Each field resolves from the nearest place that sets it: the request, then the design, then its
// project. A repeated field resolves as a whole list.

// checkReadConfig refuses a reference that names another kind. A reference may carry a version,
// "{name}@{version}".
func checkReadConfig(c *webapi.ReadConfig) error {
	one := func(k keptKind, n string) error {
		if n == "" {
			return nil
		}
		base, _ := SplitVersion(n)
		if _, ok := k.id(base); !ok {
			return k.badName(n)
		}
		return nil
	}
	if err := one(lexiconsKind.keptKind, c.GetLexicon()); err != nil {
		return err
	}
	if err := one(bomMappingsKind.keptKind, c.GetBomMapping()); err != nil {
		return err
	}
	if err := one(partListsKind.keptKind, c.GetPartList()); err != nil {
		return err
	}
	for _, n := range c.GetSymbolPacks() {
		if err := one(symbolPacksKind, n); err != nil {
			return err
		}
	}
	return nil
}

// checkCheckConfig refuses a rule set or module reference that names another kind.
func checkCheckConfig(c *webapi.CheckConfig) error {
	for _, n := range c.GetRuleSets() {
		base, _ := SplitVersion(n)
		if _, ok := ruleSetsKind.id(base); !ok {
			return ruleSetsKind.badName(n)
		}
	}
	for _, n := range c.GetModules() {
		base, _ := SplitVersion(n)
		if _, ok := modulesKind.id(base); !ok {
			return modulesKind.badName(n)
		}
	}
	return nil
}

// layerReadConfig layers over onto base field by field: each field over sets replaces base's. Either
// may be nil.
func layerReadConfig(base, over *webapi.ReadConfig) *webapi.ReadConfig {
	out := &webapi.ReadConfig{Lexicon: base.GetLexicon(), BomMapping: base.GetBomMapping(), PartList: base.GetPartList(), SymbolPacks: slices.Clone(base.GetSymbolPacks())}
	if over.GetLexicon() != "" {
		out.Lexicon = over.GetLexicon()
	}
	if over.GetBomMapping() != "" {
		out.BomMapping = over.GetBomMapping()
	}
	if over.GetPartList() != "" {
		out.PartList = over.GetPartList()
	}
	if len(over.GetSymbolPacks()) > 0 {
		out.SymbolPacks = slices.Clone(over.GetSymbolPacks())
	}
	return out
}

// readConfigRefs lists c's references in the order a read layers them: its symbol packs, then its
// lexicon, its BOM mapping and its part list.
func readConfigRefs(c *webapi.ReadConfig) []string {
	out := slices.Clone(c.GetSymbolPacks())
	for _, n := range []string{c.GetLexicon(), c.GetBomMapping(), c.GetPartList()} {
		if n != "" {
			out = append(out, n)
		}
	}
	return out
}

// isReadConfigKind reports whether name, at any version, names a kind a ReadConfig holds.
func isReadConfigKind(name string) bool {
	base, _ := SplitVersion(name)
	for _, k := range []keptKind{lexiconsKind.keptKind, bomMappingsKind.keptKind, partListsKind.keptKind, symbolPacksKind} {
		if hasKind(k, base) {
			return true
		}
	}
	return false
}

// withReadConfig replaces in names each kind c sets with c's references, and keeps the rest in order.
func withReadConfig(names []string, c *webapi.ReadConfig) []string {
	if len(readConfigRefs(c)) == 0 {
		return names
	}
	sets := func(n string) bool {
		base, _ := SplitVersion(n)
		switch {
		case c.GetLexicon() != "" && hasKind(lexiconsKind.keptKind, base):
		case c.GetBomMapping() != "" && hasKind(bomMappingsKind.keptKind, base):
		case c.GetPartList() != "" && hasKind(partListsKind.keptKind, base):
		case len(c.GetSymbolPacks()) > 0 && hasKind(symbolPacksKind, base):
		default:
			return false
		}
		return true
	}
	out := slices.DeleteFunc(slices.Clone(names), sets)
	return appendNew(out, readConfigRefs(c)...)
}

func hasKind(k keptKind, name string) bool {
	_, ok := k.id(name)
	return ok
}

// resolvedReadConfig is what a read used, from the records it read: each reference at the version
// it read, "{name}@{version}".
func resolvedReadConfig(read []*storepb.KeptRecord) *webapi.ReadConfig {
	out := &webapi.ReadConfig{}
	for _, p := range read {
		n := p.GetName()
		base, _ := SplitVersion(n)
		pinned := fmt.Sprintf("%s@%s", base, PackVersion(p.GetHash()))
		switch {
		case hasKind(lexiconsKind.keptKind, base):
			out.Lexicon = pinned
		case hasKind(bomMappingsKind.keptKind, base):
			out.BomMapping = pinned
		case hasKind(partListsKind.keptKind, base):
			out.PartList = pinned
		case hasKind(symbolPacksKind, base):
			out.SymbolPacks = append(out.SymbolPacks, pinned)
		}
	}
	if len(readConfigRefs(out)) == 0 {
		return nil
	}
	return out
}

// nilIfEmptyRead is c, or nil when c names nothing.
func nilIfEmptyRead(c *webapi.ReadConfig) *webapi.ReadConfig {
	if len(readConfigRefs(c)) == 0 {
		return nil
	}
	return c
}

// nilIfEmptyCheck is c, or nil when c names nothing.
func nilIfEmptyCheck(c *webapi.CheckConfig) *webapi.CheckConfig {
	if len(c.GetRuleSets()) == 0 && len(c.GetModules()) == 0 {
		return nil
	}
	return c
}
