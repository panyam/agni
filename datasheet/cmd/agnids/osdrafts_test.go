package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/datasheet/folder"
	"github.com/panyam/goapplib/storage/mounts"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/datasheet/corpus"
	"github.com/panyam/agni/datasheet/dsservice"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/service"
)

func draftFor(mpn string, docs ...string) *dsapi.Draft {
	return &dsapi.Draft{Mpn: mpn, Spec: &parampb.PartSpec{Mpn: mpn}, DocumentUris: docs}
}

// Save is compare-and-swap on the draft's MPN. A first save asserts absence, a later one must send
// the version it read, and Get gives back that version.
func TestOSDraftStoreCAS(t *testing.T) {
	st := newOSDraftStore(t.TempDir())
	ctx := context.Background()

	if d, found, err := st.Get(ctx, "LM1117", ""); err != nil || found || d != nil {
		t.Fatalf("absent => %v %v %v", d, found, err)
	}
	if _, err := st.Save(ctx, draftFor("LM1117"), "stale"); !errors.Is(err, dsservice.ErrConflict) {
		t.Fatalf("first save with a non-empty base should conflict, got %v", err)
	}
	v1, err := st.Save(ctx, draftFor("LM1117", "mount://ds/ti/LM1117.pdf"), "")
	if err != nil || v1 == "" {
		t.Fatalf("first save: %q %v", v1, err)
	}
	got, found, err := st.Get(ctx, "lm1117", "")
	if err != nil || !found || got.GetMpn() != "LM1117" || got.GetVersion() != v1 {
		t.Fatalf("readback (case-insensitive): found=%v draft=%v err=%v; want version %q", found, got, err, v1)
	}
	if _, err := st.Save(ctx, draftFor("LM1117"), ""); !errors.Is(err, dsservice.ErrConflict) {
		t.Fatalf("an empty base against an existing draft should conflict, got %v", err)
	}
	if v2, err := st.Save(ctx, draftFor("LM1117"), v1); err != nil || v2 == v1 {
		t.Fatalf("cas update: %q %v", v2, err)
	}
	if _, err := os.Stat(filepath.Join(st.c.Dir(), "drafts", "LM1117.draft.json")); err != nil {
		t.Fatalf("draft not under the corpus's drafts/: %v", err)
	}
}

// Opening a datasheet finds every draft citing it, in MPN order, and none that cite another.
func TestOSDraftStoreListsADocumentsDrafts(t *testing.T) {
	st := newOSDraftStore(t.TempDir())
	ctx := context.Background()
	family := "mount://ds/ti/lm1117-family.pdf"
	for _, d := range []*dsapi.Draft{draftFor("LM1117-5.0", family), draftFor("LM1117-3.3", family), draftFor("TXB0104", "mount://ds/ti/txb.pdf")} {
		if _, err := st.Save(ctx, d, ""); err != nil {
			t.Fatal(err)
		}
	}
	ds, err := st.ListByDocument(ctx, family)
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 2 || ds[0].GetMpn() != "LM1117-3.3" || ds[1].GetMpn() != "LM1117-5.0" {
		t.Errorf("drafts citing the family datasheet = %v", ds)
	}
	// No document lists every draft, as the workbench's landing page asks (agni issue 2578).
	every, err := st.ListByDocument(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	var mpns []string
	for _, d := range every {
		mpns = append(mpns, d.GetMpn())
	}
	if strings.Join(mpns, " ") != "LM1117-3.3 LM1117-5.0 TXB0104" {
		t.Errorf("every draft = %v, want all three in MPN order", mpns)
	}
}

// Two MPNs can share a file name once unsafe characters are replaced, and they are still different
// drafts. The second is refused rather than overwriting the first, and neither reads as the other.
func TestOSDraftStoreKeepsCollidingMPNsApart(t *testing.T) {
	st := newOSDraftStore(t.TempDir())
	ctx := context.Background()
	if _, err := st.Save(ctx, draftFor("A/B"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Save(ctx, draftFor("A_B"), ""); err == nil {
		t.Fatal("a draft whose file name collides with another MPN's was saved over it")
	}
	if _, found, _ := st.Get(ctx, "A_B", ""); found {
		t.Error("A_B read A/B's draft")
	}
}

// Publishing validates the draft and writes the published spec and index; a draft that fails is
// refused with its problems and nothing is written.
func TestOSDraftStorePublishes(t *testing.T) {
	dir := draftCorpus(t)
	if _, err := runAgnids(t, "index", dir); err != nil {
		t.Fatal(err)
	}
	st := newOSDraftStore(dir)
	ctx := context.Background()
	p, err := st.Publish(ctx, "ACME-LDO-1V8", "")
	if err != nil || p.Generation != 2 || p.Replaced {
		t.Fatalf("Publish = %+v, %v; want generation 2, not a replacement", p, err)
	}
	set, err := folder.LoadSet(os.DirFS(dir))
	if err != nil || set.Lookup("ACME-LDO-1V8") == nil {
		t.Fatalf("the published spec does not load: %v", err)
	}

	if _, err := st.Save(ctx, &dsapi.Draft{Mpn: "EMPTY-PART", Spec: unprovenanced("EMPTY-PART")}, ""); err != nil {
		t.Fatal(err)
	}
	_, err = st.Publish(ctx, "EMPTY-PART", "")
	var refused *dsservice.PublishRefused
	if !errors.As(err, &refused) || len(refused.Problems) == 0 {
		t.Fatalf("an empty draft published: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "EMPTY-PART.textproto")); !errors.Is(err, os.ErrNotExist) {
		t.Error("a refused publish wrote a spec")
	}
	if _, err := st.Publish(ctx, "NO-SUCH-DRAFT", ""); err == nil {
		t.Error("publishing an MPN with no draft succeeded")
	}
}

// unprovenanced is a draft spec that Validate rejects. It holds a parameter with no provenance, and
// corpus's own refusal tests use the same shape. A spec holding only an MPN validates, so it cannot
// stand in.
func unprovenanced(mpn string) *parampb.PartSpec {
	s := &parampb.PartSpec{}
	if err := protojson.Unmarshal([]byte(`{"mpn": "`+mpn+`", "parameters": [{"name": "VIN",
		"limitKind": "LIMIT_KIND_ABSOLUTE_MAX", "value": {"max": 5}, "unit": "V"}]}`), s); err != nil {
		panic(err)
	}
	return s
}

// Two workbenches over one corpus each read the index's version before they write it, so the second
// to publish, holding a version the first moved, gets a conflict rather than writing over the
// first's index (agni issue 2481). Over a bucket the guard is the object's version, over a folder
// the file's hash under the folder driver's lock.
func TestAPublicationOverAMovedIndexIsAConflict(t *testing.T) {
	dir := draftCorpus(t)
	if _, err := runAgnids(t, "index", dir); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	c, err := openCorpusURL(ctx, dir, true)
	if err != nil {
		t.Fatal(err)
	}
	stale, err := versionOrNone(ctx, c, corpus.IndexFile)
	if err != nil || stale == "" {
		t.Fatalf("the indexed corpus's index version = %q, %v; want one", stale, err)
	}
	fsys, err := c.FS(ctx)
	if err != nil {
		t.Fatal(err)
	}
	before, err := readIndex(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newDraftStore(c).Publish(ctx, "ACME-LDO-1V8", ""); err != nil {
		t.Fatal(err)
	}
	if err := writeIndex(ctx, c, before, stale); !errors.Is(err, mounts.ErrConflict) {
		t.Errorf("writing the index over a version another publication moved = %v; want a conflict", err)
	}
	after, err := readIndex(fsys)
	if err != nil || after.Generation <= before.Generation {
		t.Errorf("the index after the refused write is at generation %d, %v; want the publication's, past %d", after.Generation, err, before.Generation)
	}
}

// A listing the workbench writes reaches a read server, and moves the generation the read server
// answers at, so an engine caching resolutions asks again (agni issue 2516).
func TestAWrittenListingMovesTheGeneration(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store := newOSDraftStore(dir)
	read, err := folder.NewDirFetcher(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	before, err := read.Generation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := []*parampb.Datasheet{{Pdf: "ti/LM1117.pdf", Variants: []string{"LM1117"}}}
	gen, err := store.PutListing(ctx, rows)
	if err != nil {
		t.Fatal(err)
	}
	after, err := read.Generation(ctx)
	if err != nil || after != gen || after <= before {
		t.Errorf("the read server's generation went %d -> %d (%v); want it to move to %d", before, after, err, gen)
	}
	listed, err := folder.NewIndexListing(os.DirFS(dir), "").Datasheets(ctx)
	if err != nil || len(listed) != 1 || listed[0].GetVariants()[0] != "LM1117" {
		t.Errorf("the corpus lists %v, %v; want the one row written", listed, err)
	}
	again, err := store.PutListing(ctx, rows)
	if err != nil || again != gen+1 {
		t.Errorf("a second write = %d, %v; want generation %d", again, err, gen+1)
	}
}

// A second maker's entry for a part number goes through the workbench as its own draft and its own
// published file, and each maker's draft republishes in place (agni issue 2503).
func TestTwoMakersDraftsForOnePartNumberPublishApart(t *testing.T) {
	dir := draftCorpus(t)
	if _, err := runAgnids(t, "index", dir); err != nil {
		t.Fatal(err)
	}
	st := newOSDraftStore(dir)
	ctx := context.Background()
	first, found, err := st.Get(ctx, "ACME-LDO-1V8", "")
	if err != nil || !found || first.GetSpec().GetManufacturer() == "" {
		t.Fatalf("the first maker's draft = %v, %v, %v; want one that names its maker", first, found, err)
	}
	if _, err := st.Publish(ctx, "ACME-LDO-1V8", ""); err != nil {
		t.Fatal(err)
	}

	second := proto.Clone(first.GetSpec()).(*parampb.PartSpec)
	second.Manufacturer = "Second Source Co"
	if _, err := st.Save(ctx, &dsapi.Draft{Mpn: "ACME-LDO-1V8", Spec: second}, ""); err != nil {
		t.Fatalf("a second maker's first save: %v", err)
	}
	if _, _, err := st.Get(ctx, "acme-ldo-1v8", ""); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("Get naming no maker over two makers' drafts = %v; want an invalid argument", err)
	}
	if d, found, err := st.Get(ctx, "ACME-LDO-1V8", "Second Source"); err != nil || !found || d.GetSpec().GetManufacturer() != "Second Source Co" {
		t.Fatalf("Get naming Second Source = %v, %v, %v; want its draft", d, found, err)
	}
	if _, err := st.Publish(ctx, "ACME-LDO-1V8", "Second Source Co"); err != nil {
		t.Fatalf("publishing the second maker's draft: %v", err)
	}
	set, err := folder.LoadSet(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	if got := set.Candidates("ACME-LDO-1V8"); len(got) != 2 {
		t.Fatalf("the corpus holds %d entries for ACME-LDO-1V8; want both makers'", len(got))
	}
	p, err := st.Publish(ctx, "ACME-LDO-1V8", first.GetSpec().GetManufacturer())
	if err != nil || !p.Replaced {
		t.Errorf("republishing the first maker's draft = %+v, %v; want it to replace its own entry", p, err)
	}
	if set, err = folder.LoadSet(os.DirFS(dir)); err != nil || len(set.Candidates("ACME-LDO-1V8")) != 2 {
		t.Errorf("after the republish the corpus loads %v with %d entries; want still two", err, len(set.Candidates("ACME-LDO-1V8")))
	}
}

// Start draft saves a draft naming no maker, under the MPN alone. The maker typed after it saves
// into that same draft against its version, and every later save follows on, so the draft ends up
// naming its maker where it started. A plain draft that names another maker is still that maker's
// (agni issue 2633).
func TestADraftStartedWithNoMakerTakesTheMakerItIsGiven(t *testing.T) {
	st := newOSDraftStore(t.TempDir())
	ctx := context.Background()
	v1, err := st.Save(ctx, draftFor("TXB0104"), "")
	if err != nil {
		t.Fatal(err)
	}
	named := draftFor("TXB0104")
	named.Spec.Manufacturer = "Texas Instruments"
	v2, err := st.Save(ctx, named, v1)
	if err != nil {
		t.Fatalf("saving the maker onto the draft Start draft made = %v; want it saved", err)
	}
	if _, err := st.Save(ctx, named, v2); err != nil {
		t.Fatalf("the next save naming the maker = %v; want it saved", err)
	}
	for _, maker := range []string{"", "texas instruments", "Texas Instruments"} {
		if d, found, err := st.Get(ctx, "TXB0104", maker); err != nil || !found || d.GetSpec().GetManufacturer() != "Texas Instruments" {
			t.Errorf("Get(TXB0104, %q) = %v, %v, %v; want the draft naming Texas Instruments", maker, d, found, err)
		}
	}
	entries, err := os.ReadDir(filepath.Join(st.c.Dir(), "drafts"))
	if err != nil || len(entries) != 1 || entries[0].Name() != "TXB0104.draft.json" {
		t.Errorf("drafts/ holds %v, %v; want the one draft, still in TXB0104.draft.json", entries, err)
	}

	other := draftFor("TXB0104")
	other.Spec.Manufacturer = "Nexperia"
	if _, err := st.Save(ctx, other, ""); err != nil {
		t.Fatalf("another maker's first save = %v; want a draft of its own", err)
	}
	if d, found, err := st.Get(ctx, "TXB0104", "Nexperia"); err != nil || !found || d.GetSpec().GetManufacturer() != "Nexperia" {
		t.Errorf("Get naming Nexperia = %v, %v, %v; want its own draft", d, found, err)
	}
}
