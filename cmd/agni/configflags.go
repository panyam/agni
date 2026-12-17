package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// configFlags are the flags agni projects config and agni designs config take, one per field of a
// ReadConfig and a CheckConfig (agni issue 2678). A flag not given leaves its field as it is, and an
// empty value clears it. Each reference is an id or a full name, at a version or not.
type configFlags struct {
	lexicon, bomMapping, partList  string
	symbolPacks, ruleSets, modules []string
}

func (f *configFlags) add(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.lexicon, "lexicon", "", "the lexicon, lexicons/<id>; empty clears it")
	cmd.Flags().StringVar(&f.bomMapping, "bom-mapping", "", "the BOM mapping, bomMappings/<id>; empty clears it")
	cmd.Flags().StringVar(&f.partList, "part-list", "", "the approved part list, partLists/<id>; empty clears it")
	cmd.Flags().StringSliceVar(&f.symbolPacks, "symbol-pack", nil, "a symbol pack, symbolPacks/<id>, repeated in the order they answer; --symbol-pack= clears them")
	cmd.Flags().StringSliceVar(&f.ruleSets, "rule-set", nil, "a rule set a check applies, rulesets/<id>, repeated in order; --rule-set= clears them")
	cmd.Flags().StringSliceVar(&f.modules, "module", nil, "a module a check loads, modules/<id>, repeated; --module= clears them")
}

// refName names a reference under prefix, keeping one that already carries it.
func refName(prefix, ref string) string {
	if ref == "" || strings.HasPrefix(ref, prefix) {
		return ref
	}
	return prefix + ref
}

func refNames(prefix string, refs []string) []string {
	var out []string
	for _, r := range refs {
		if r != "" {
			out = append(out, refName(prefix, r))
		}
	}
	return out
}

// apply sets on copies of rc and cc each field whose flag cmd was given, and returns the update_mask
// paths it changed. It changes neither rc nor cc.
func (f *configFlags) apply(cmd *cobra.Command, rc *webapi.ReadConfig, cc *webapi.CheckConfig) (*webapi.ReadConfig, *webapi.CheckConfig, []string) {
	read := &webapi.ReadConfig{Lexicon: rc.GetLexicon(), BomMapping: rc.GetBomMapping(), PartList: rc.GetPartList(), SymbolPacks: rc.GetSymbolPacks()}
	check := &webapi.CheckConfig{RuleSets: cc.GetRuleSets(), Modules: cc.GetModules()}
	changed := cmd.Flags().Changed
	var paths []string
	if changed("lexicon") || changed("bom-mapping") || changed("part-list") || changed("symbol-pack") {
		paths = append(paths, "read_config")
	}
	if changed("rule-set") || changed("module") {
		paths = append(paths, "check_config")
	}
	if changed("lexicon") {
		read.Lexicon = refName("lexicons/", f.lexicon)
	}
	if changed("bom-mapping") {
		read.BomMapping = refName("bomMappings/", f.bomMapping)
	}
	if changed("part-list") {
		read.PartList = refName("partLists/", f.partList)
	}
	if changed("symbol-pack") {
		read.SymbolPacks = refNames("symbolPacks/", f.symbolPacks)
	}
	if changed("rule-set") {
		check.RuleSets = refNames("rulesets/", f.ruleSets)
	}
	if changed("module") {
		check.Modules = refNames("modules/", f.modules)
	}
	return read, check, paths
}

// printConfig writes each reference rc and cc name, one per line, after name and a tab, or indented
// when name is empty.
func printConfig(w io.Writer, name string, rc *webapi.ReadConfig, cc *webapi.CheckConfig) {
	lead := "  "
	if name != "" {
		lead = name + "\t"
	}
	line := func(kind, ref string) {
		if ref != "" {
			fmt.Fprintf(w, "%s%s\t%s\n", lead, kind, ref)
		}
	}
	line("lexicon", rc.GetLexicon())
	line("bom mapping", rc.GetBomMapping())
	line("part list", rc.GetPartList())
	for _, r := range rc.GetSymbolPacks() {
		line("symbol pack", r)
	}
	for _, r := range cc.GetRuleSets() {
		line("rule set", r)
	}
	for _, r := range cc.GetModules() {
		line("module", r)
	}
}

// readConfigRefs lists rc's references in the order a read layers them: its symbol packs, then its
// lexicon, its BOM mapping and its part list.
func readConfigRefs(rc *webapi.ReadConfig) []string {
	out := slices.Clone(rc.GetSymbolPacks())
	for _, n := range []string{rc.GetLexicon(), rc.GetBomMapping(), rc.GetPartList()} {
		if n != "" {
			out = append(out, n)
		}
	}
	return out
}
