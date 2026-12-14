package param

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"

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

const fet = `mpn: "2N7002"
manufacturer: %q
device_class: "nmos"
`

func corpusFS(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, body := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(body)}
	}
	return fsys
}

func spec2N7002(maker string) string { return strings.Replace(fet, "%q", `"`+maker+`"`, 1) }

// One part number, several makers (agni issue 2503): each maker's entry loads, Lookup keeps answering
// one, and Candidates answers them all.
func TestAPartNumberSeveralMakersSellLoadsAnEntryPerMaker(t *testing.T) {
	set, err := LoadSet(corpusFS(map[string]string{"a-onsemi.textproto": spec2N7002("onsemi"), "b-nexperia.textproto": spec2N7002("Nexperia")}))
	if err != nil {
		t.Fatal(err)
	}
	all := set.Candidates("2n7002")
	if len(all) != 2 || all[0].GetManufacturer() != "onsemi" || all[1].GetManufacturer() != "Nexperia" {
		t.Fatalf("Candidates(2N7002) = %v; want onsemi's then Nexperia's", all)
	}
	if got := set.Lookup("2N7002").GetManufacturer(); got != "onsemi" {
		t.Errorf("Lookup(2N7002) answers %q; want the first loaded, onsemi's", got)
	}
	for name, files := range map[string]map[string]string{
		"one maker twice":    {"a.textproto": spec2N7002("onsemi"), "b.textproto": spec2N7002("onsemi")},
		"a maker and none":   {"a.textproto": spec2N7002("onsemi"), "b.textproto": "mpn: \"2N7002\"\ndevice_class: \"nmos\"\n"},
		"a legal-name spell": {"a.textproto": spec2N7002("Diodes Incorporated"), "b.textproto": spec2N7002("Diodes Inc.")},
	} {
		if _, err := LoadSet(corpusFS(files)); err == nil || !strings.Contains(err.Error(), "duplicate spec") {
			t.Errorf("%s: LoadSet = %v; want a duplicate refused", name, err)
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

// Every maker's entry reaches a server's client, and a project's entries for a part number stand in
// for the shared corpus's.
func TestEveryMakersEntryCrossesTheServiceAndTheLayers(t *testing.T) {
	ctx := context.Background()
	d, err := NewDirFetcher(corpusFS(map[string]string{"a.textproto": spec2N7002("onsemi"), "b.textproto": spec2N7002("Nexperia")}))
	if err != nil {
		t.Fatal(err)
	}
	remote := NewRemote(d, time.Minute)
	if err := remote.Prefetch(ctx, []string{"2N7002"}); err != nil {
		t.Fatal(err)
	}
	if got := CandidatesOf(remote, "2N7002"); len(got) != 2 {
		t.Fatalf("the Remote holds %d entries; want both makers'", len(got))
	}
	shared := Layered{{Name: CorpusShared, Provider: remote}}
	if got := CandidatesOf(Asking(shared, []string{"VDS"}), "2N7002"); len(got) != 2 {
		t.Errorf("through the layers and the asking wrapper: %d entries; want 2", len(got))
	}
	project := ParamSet{"2N7002": {Mpn: "2N7002", Manufacturer: "Diodes Incorporated"}}
	layered := Layered{{Name: CorpusProject, Provider: project}, {Name: CorpusShared, Provider: remote}}
	if got := CandidatesOf(layered, "2N7002"); len(got) != 1 || got[0].GetManufacturer() != "Diodes Incorporated" {
		t.Errorf("a project's entry for the part: %v; want it alone", got)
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

// A part number with an entry per maker resolves per entry (agni issue 2503). Acme's entry states VIN
// and Beta's does not, so the run asking for VIN reads Acme's from the corpus and is told Beta's needs
// a person, with the part's datasheet named.
func TestAResolutionNamesTheMakerWhoseEntryItDescribes(t *testing.T) {
	ctx := context.Background()
	acme := "mpn: \"REG-1\"\nmanufacturer: \"Acme\"\ndevice_class: \"regulator\"\ndocs { id: \"ds\" title: \"ACME REG-1 datasheet Rev A\" }\nparameters { name: \"Input\" symbol: \"VIN\" limit_kind: LIMIT_KIND_ABSOLUTE_MAX value { max: 6 } unit: \"V\" prov { doc_ref: \"ds\" page: 1 method: \"hand\" confidence: 1 } }\n"
	beta := "mpn: \"REG-1\"\nmanufacturer: \"Beta\"\ndevice_class: \"regulator\"\n"
	d, err := NewDirFetcher(corpusFS(map[string]string{"a.textproto": acme, "b.textproto": beta}))
	if err != nil {
		t.Fatal(err)
	}
	listing := NewIndexListing(fstest.MapFS{IndexFile: {Data: []byte("documents:\n  - pdf: reg1.pdf\n    source_url: https://example.com/reg1.pdf\n    variants: [REG-1]\n")}}, "")
	_, _, res, err := Listed{Fetcher: d, Listing: listing}.Resolve(ctx, []string{"REG-1"}, []string{"VIN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 {
		t.Fatalf("resolutions = %v; want one per maker's entry", res)
	}
	remote := NewRemote(Listed{Fetcher: d, Listing: listing}, time.Minute)
	if err := remote.PrefetchSymbols(ctx, []string{"REG-1"}, []string{"VIN"}); err != nil {
		t.Fatal(err)
	}
	if x := remote.Resolution("REG-1", "VIN", "Acme"); x.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE || x.GetManufacturer() != "Acme" {
		t.Errorf("Acme's VIN = %v; want answered from its entry", x)
	}
	x := remote.Resolution("REG-1", "VIN", "Beta")
	if x.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON || x.GetManufacturer() != "Beta" || x.GetDocument() != "https://example.com/reg1.pdf" {
		t.Errorf("Beta's VIN = %v; want it to need a person, naming Beta and the datasheet", x)
	}
}
