package service

import (
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A claim from a stored lexicon names that lexicon without its version, so the Properties panel links
// to its page (agni issue 2692). A rule set's convention names none.
func TestAClaimNamesTheStoredLexiconItCameFrom(t *testing.T) {
	lex := &webapi.AnalysisConfig{Conventions: &configpb.NamingConvention{Lexicon: &configpb.NamingLexicon{}}}
	for _, c := range []struct {
		what  string
		packs []*storepb.KeptRecord
		want  string
	}{
		{"a lexicon at a version", []*storepb.KeptRecord{{Name: "lexicons/house@3f2a9c1b7d0e", Config: lex}, {Name: "rulesets/team"}}, "lexicons/house"},
		{"a rule set's convention", []*storepb.KeptRecord{{Name: "rulesets/team", Config: lex}}, ""},
		{"no packs", nil, ""},
	} {
		if got := conventionLexicon(Snap{Packs: c.packs}); got != c.want {
			t.Errorf("%s: conventionLexicon = %q; want %q", c.what, got, c.want)
		}
	}
}
