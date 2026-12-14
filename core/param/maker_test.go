package param

import (
	"strings"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

func TestTwoSpellingsOfOneMakerAreTheSameMaker(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"Diodes Incorporated", "Diodes Inc.", true},
		{"Vishay", "Vishay Siliconix", true},
		{"Texas Instruments", "texas  instruments", true},
		{"Samsung Electro-Mechanics", "Samsung Electro Mechanics", true},
		{"onsemi", "Nexperia", false},
		{"NXP", "Nexperia", false},
		{"TI", "Texas Instruments", false}, // the lexicon names TI, not the key
		{"", "onsemi", false},
		{"Inc.", "Inc.", false}, // nothing left once the legal words go
	} {
		if got := SameMaker(c.a, c.b); got != c.same {
			t.Errorf("SameMaker(%q, %q) = %v; want %v", c.a, c.b, got, c.same)
		}
	}
}

func TestAPartIsJudgedAgainstItsOwnMakersEntry(t *testing.T) {
	onsemi, nexperia := &parampb.PartSpec{Mpn: "2N7002", Manufacturer: "onsemi"}, &parampb.PartSpec{Mpn: "2N7002", Manufacturer: "Nexperia"}
	both := []*parampb.PartSpec{onsemi, nexperia}
	if got := ForMaker(both, "", nil); len(got) != 2 {
		t.Errorf("no maker named: %d entries; want both", len(got))
	}
	if got := ForMaker(both, "Nexperia B.V.", nil); len(got) != 1 || got[0] != nexperia {
		t.Errorf("Nexperia named: %v; want Nexperia's entry alone", got)
	}
	if got := ForMaker(both, "Diodes", nil); len(got) != 0 {
		t.Errorf("Diodes named: %v; want none, rather than another maker's figures", got)
	}
	aliases := func(n string) string {
		if strings.EqualFold(strings.TrimSpace(n), "ON Semi") {
			return "onsemi"
		}
		return n
	}
	if got := ForMaker(both, "ON Semi", aliases); len(got) != 1 || got[0] != onsemi {
		t.Errorf("ON Semi named through the lexicon: %v; want onsemi's entry", got)
	}
}

// A part's datasheet class comes from its own maker's entry, or from every maker's when it names none,
// and only when the entries that state a class agree (agni issue 2503).
func TestAPartsClassComesFromItsMakersEntries(t *testing.T) {
	corpus := Layered{{Name: CorpusShared, Provider: ParamSet{
		"U1":                     {Mpn: "U1", Manufacturer: "Acme", DeviceClass: "regulator"},
		"U1" + makerSep + "BETA": {Mpn: "U1", Manufacturer: "Beta", DeviceClass: "ldo"},
		"Q1":                     {Mpn: "Q1", Manufacturer: "Acme", DeviceClass: "nmos"},
		"Q1" + makerSep + "BETA": {Mpn: "Q1", Manufacturer: "Beta"},
	}}}
	for _, c := range []struct{ mpn, maker, want string }{
		{"U1", "Acme Inc.", "regulator"},
		{"U1", "Beta", "ldo"},
		{"U1", "", ""}, // two makers disagree
		{"Q1", "", "nmos"},
		{"Q1", "Beta", ""},
		{"U1", "Gamma", ""},
	} {
		if got := ClassFor(corpus, c.mpn, c.maker, nil); got != c.want {
			t.Errorf("ClassFor(%s, %q) = %q; want %q", c.mpn, c.maker, got, c.want)
		}
	}
}
