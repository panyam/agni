package check

import (
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/param"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// byMaker is a corpus with an entry per maker for each part number.
type byMaker map[string][]*parampb.PartSpec

func (c byMaker) Lookup(mpn string) *parampb.PartSpec {
	if s := c[param.MPNKey(mpn)]; len(s) > 0 {
		return s[0]
	}
	return nil
}

func (c byMaker) Candidates(mpn string) []*parampb.PartSpec { return c[param.MPNKey(mpn)] }

// makerDesign has U1 to U4, all AC1234-X but U4, which names a part the corpus lacks. U1 names
// Acme Semi, U2 Acme Semiconductor, U3 no maker, and U4 Acme Semi. MakerKey doesn't fold Semi into
// Semiconductor, as it folds Acme into Acme Semiconductor, so U1 matches no entry.
func makerDesign() *ir.Design {
	comp := func(ref, mpn, maker string) *ir.Component {
		return &ir.Component{RefDes: ref, Mpn: mpn, Manufacturer: maker}
	}
	return &ir.Design{Components: []*ir.Component{
		comp("U1", "AC1234-X", "Acme Semi"),
		comp("U2", "AC1234-X", "Acme Semiconductor"),
		comp("U3", "AC1234-X", ""),
		comp("U4", "ZZ9-NONE", "Acme Semi"),
	}}
}

var acmeCorpus = byMaker{"AC1234-X": {{Mpn: "AC1234-X", Manufacturer: "Acme Semiconductor",
	Parameters: []*parampb.Parameter{{Symbol: "PPM"}}}}}

// A part whose maker matches no entry for its part number is a maker miss, and its needs-data
// dependency names both makers (agni issue 2551). A part that names the corpus's maker, or none, or
// whose part number the corpus lacks, is not one. Naming the design's spelling in the lexicon's
// manufacturer map joins them, and the part gets its entry back.
func TestAMakerTheDatasheetsSpellAnotherWayIsAMakerMiss(t *testing.T) {
	m := NewModel(makerDesign(), WithParamProvider(acmeCorpus))
	misses := MakerMisses(m)
	if len(misses) != 1 {
		t.Fatalf("MakerMisses = %+v; want U1 alone", misses)
	}
	if got := misses[0]; got.RefDes != "U1" || got.MPN != "AC1234-X" || got.Maker != "Acme Semi" ||
		!slices.Equal(got.Datasheets, []string{"Acme Semiconductor"}) {
		t.Errorf("U1's miss = %+v; want AC1234-X from Acme Semi, with the datasheets naming Acme Semiconductor", got)
	}

	d := MissingParams(m, "U1", []string{"PPM"})
	if !d.SpecAbsent || d.PartMaker != "Acme Semi" || !slices.Equal(d.DatasheetMakers, []string{"Acme Semiconductor"}) {
		t.Errorf("U1's dependency = %+v; want spec absent, naming Acme Semi against Acme Semiconductor", d)
	}
	note := SpecAbsentNote(d.PartMaker, d.DatasheetMakers)
	if !strings.Contains(note, "Acme Semi") || !strings.Contains(note, "have Acme Semiconductor") {
		t.Errorf("the note reads %q; want both makers", note)
	}
	unseeded := UnseededSymbols(m, []string{"VIN"}, nil)
	named := 0
	for _, u := range unseeded {
		if u.MPN == "AC1234-X" && u.SpecAbsent {
			named++
			if u.PartMaker != "Acme Semi" {
				t.Errorf("UnseededSymbols' AC1234-X = %+v; want it to name the part's maker", u)
			}
		}
	}
	if named != 1 {
		t.Errorf("UnseededSymbols named AC1234-X as absent %d times in %+v; want once, for U1", named, unseeded)
	}
	for _, ref := range []string{"U2", "U3", "U4"} {
		if d := MissingParams(m, ref, []string{"PPM"}); d.PartMaker != "" {
			t.Errorf("%s's dependency names a maker miss, %+v; want none", ref, d)
		}
	}
	if SpecAbsentNote("", nil) != "no spec" {
		t.Errorf("SpecAbsentNote with no maker = %q; want no spec", SpecAbsentNote("", nil))
	}

	lex, err := BuildRoleVocab(&configpb.NamingLexicon{Manufacturer: map[string]*configpb.AttributeKeys{
		"Acme Semiconductor": {Keys: []string{"Acme Semi"}}}})
	if err != nil {
		t.Fatal(err)
	}
	m = NewModel(makerDesign(), WithParamProvider(acmeCorpus), WithLexicon(&Lexicon{Role: lex}))
	if got := MakerMisses(m); len(got) != 0 {
		t.Errorf("with Acme Semi in the lexicon, MakerMisses = %+v; want none", got)
	}
	if specs := PartSpecs(m, "U1"); len(specs) != 1 {
		t.Errorf("with the lexicon entry U1 has %d entries; want Acme Semiconductor's", len(specs))
	}
}
