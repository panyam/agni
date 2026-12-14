package folder

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// The tests here read a corpus kept as files, so they live beside the folder readers. core/param's
// maker_test.go tests the maker rules over hand-built sets (agni issues 2503, 2536).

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

// Every maker's entry reaches a server's client, and a project's entries for a part number stand in
// for the shared corpus's.
func TestEveryMakersEntryCrossesTheServiceAndTheLayers(t *testing.T) {
	ctx := context.Background()
	d, err := NewDirFetcher(corpusFS(map[string]string{"a.textproto": spec2N7002("onsemi"), "b.textproto": spec2N7002("Nexperia")}))
	if err != nil {
		t.Fatal(err)
	}
	remote := param.NewRemote(d, time.Minute)
	if err := remote.Prefetch(ctx, []string{"2N7002"}); err != nil {
		t.Fatal(err)
	}
	if got := param.CandidatesOf(remote, "2N7002"); len(got) != 2 {
		t.Fatalf("the Remote holds %d entries; want both makers'", len(got))
	}
	shared := param.Layered{{Name: param.CorpusShared, Provider: remote}}
	if got := param.CandidatesOf(param.Asking(shared, []string{"VDS"}), "2N7002"); len(got) != 2 {
		t.Errorf("through the layers and the asking wrapper: %d entries; want 2", len(got))
	}
	project := param.ParamSet{"2N7002": {Mpn: "2N7002", Manufacturer: "Diodes Incorporated"}}
	layered := param.Layered{{Name: param.CorpusProject, Provider: project}, {Name: param.CorpusShared, Provider: remote}}
	if got := param.CandidatesOf(layered, "2N7002"); len(got) != 1 || got[0].GetManufacturer() != "Diodes Incorporated" {
		t.Errorf("a project's entry for the part: %v; want it alone", got)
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
	_, _, res, err := param.Listed{Fetcher: d, Listing: listing}.Resolve(ctx, []string{"REG-1"}, []string{"VIN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 {
		t.Fatalf("resolutions = %v; want one per maker's entry", res)
	}
	remote := param.NewRemote(param.Listed{Fetcher: d, Listing: listing}, time.Minute)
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
