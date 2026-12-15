package corpusdb

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/dsservice"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// backends runs f against each store a corpus is kept in: a folder and sqlite. open returns a new
// handle on the same records each call, as a second process would have.
func backends(t *testing.T, f func(t *testing.T, open func() records.Store)) {
	t.Run("folder", func(t *testing.T) {
		dir := t.TempDir()
		f(t, func() records.Store {
			s, err := records.NewDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			return records.Sub(s, Kind)
		})
	})
	t.Run("sqlite", func(t *testing.T) {
		db := filepath.Join(t.TempDir(), "agni.db")
		f(t, func() records.Store { return records.Sub(recordstest.NewSQL(t, db), Kind) })
	})
}

// partsOf holds each test's parts store, so every handle a test opens on one store shares its parts,
// as processes sharing --answers-store do.
var partsOf sync.Map // test name -> blobs.Store

func openCorpus(t *testing.T, st records.Store) *Corpus {
	t.Helper()
	c, err := Open(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	parts, _ := partsOf.LoadOrStore(t.Name(), blobs.NewMemory())
	return c.WithParts(parts.(blobs.Store), nil)
}

func fixture(t *testing.T, name string) *parampb.PartSpec {
	t.Helper()
	b, err := os.ReadFile("../../core/param/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	s, err := param.Load(strings.NewReader(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAPublishReachesAnotherProcessAtANewGeneration(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		writer, reader := openCorpus(t, open()), openCorpus(t, open())
		before, err := reader.Generation(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got, _, err := reader.BatchGet(ctx, []string{"LM1117"}); err != nil || len(got) != 0 {
			t.Fatalf("an empty corpus answered %d specs, %v", len(got), err)
		}
		p, err := writer.PublishSpec(ctx, fixture(t, "lm1117.textproto"))
		if err != nil {
			t.Fatal(err)
		}
		if p.File != "LM1117.textproto" {
			t.Errorf("published to %q, want LM1117.textproto", p.File)
		}
		got, gen, err := reader.BatchGet(ctx, []string{"lm1117"})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].GetMpn() != "LM1117" {
			t.Fatalf("the reader got %d specs after the publish, want LM1117", len(got))
		}
		if gen <= before || gen != p.Index.Generation {
			t.Errorf("the reader answered at generation %d, from %d before; the publish said %d", gen, before, p.Index.Generation)
		}
		all, _, err := reader.List(ctx)
		if err != nil || len(all) != 1 {
			t.Errorf("List = %d specs, %v; want 1", len(all), err)
		}
	})
}

func TestARepublishReplacesTheSpecAndMovesTheGeneration(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		c := openCorpus(t, open())
		first, err := c.PublishSpec(ctx, fixture(t, "lm1117.textproto"))
		if err != nil {
			t.Fatal(err)
		}
		spec := fixture(t, "lm1117.textproto")
		spec.DeviceClass = "regulator"
		second, err := c.PublishSpec(ctx, spec)
		if err != nil {
			t.Fatal(err)
		}
		if !second.Replaces || second.Index.Generation <= first.Index.Generation {
			t.Errorf("Replaces = %v at generation %d after %d; want a replacement at a later one", second.Replaces, second.Index.Generation, first.Index.Generation)
		}
		got, _, err := openCorpus(t, open()).BatchGet(ctx, []string{"LM1117"})
		if err != nil || len(got) != 1 || got[0].GetDeviceClass() != "regulator" {
			t.Fatalf("after the republish BatchGet = %v, %v; want the one regulator spec", got, err)
		}
	})
}

func TestAnInvalidSpecIsRefusedAndNothingMoves(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		c := openCorpus(t, open())
		before, _ := c.Generation(ctx)
		draft := &dsapi.Draft{Mpn: "LM1117", Spec: &parampb.PartSpec{Manufacturer: "Texas Instruments"}}
		if _, err := c.Save(ctx, draft, ""); err != nil {
			t.Fatal(err)
		}
		_, err := c.Publish(ctx, "LM1117", "")
		var refused *dsservice.PublishRefused
		if !errors.As(err, &refused) {
			t.Fatalf("an empty spec published: %v", err)
		}
		if after, _ := c.Generation(ctx); after != before {
			t.Errorf("a refused publish moved the generation from %d to %d", before, after)
		}
	})
}

// A publish that crashed after writing its spec leaves the spec stamped at the current generation.
// A reader that cached the corpus at that generation would never see the spec, so Open moves the
// generation past it.
func TestOpenMovesTheGenerationPastACrashedPublish(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		st := open()
		c := openCorpus(t, st)
		if _, err := c.PublishSpec(ctx, fixture(t, "lm1117.textproto")); err != nil {
			t.Fatal(err)
		}
		gen, _ := c.Generation(ctx)
		text, err := os.ReadFile("../../core/param/testdata/bss138.textproto")
		if err != nil {
			t.Fatal(err)
		}
		spec := fixture(t, "bss138.textproto")
		if err := c.putSpec(ctx, specRecord{MPN: spec.GetMpn(), File: "BSS138.textproto", Generation: gen, Text: string(text)}); err != nil {
			t.Fatal(err)
		}
		reopened := openCorpus(t, open())
		if after, _ := reopened.Generation(ctx); after <= gen {
			t.Errorf("the generation stayed at %d with a spec stamped %d", after, gen)
		}
	})
}

func TestDraftsSaveWithAVersionAndRefuseAStaleOne(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		a, b := openCorpus(t, open()), openCorpus(t, open())
		d := &dsapi.Draft{Mpn: "LM1117-3.3/NOPB", DocumentUris: []string{"ds/lm1117.pdf"}, Spec: fixture(t, "lm1117.textproto")}
		v1, err := a.Save(ctx, d, "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := b.Save(ctx, d, ""); !errors.Is(err, dsservice.ErrConflict) {
			t.Errorf("a second create of one draft = %v, want ErrConflict", err)
		}
		got, found, err := b.Get(ctx, "lm1117-3.3/nopb", "")
		if err != nil || !found || got.GetVersion() != v1 {
			t.Fatalf("Get = %v, %v, %v; want the draft at %s", got, found, err, v1)
		}
		d.DocumentUris = append(d.DocumentUris, "ds/other.pdf")
		if _, err := b.Save(ctx, d, v1); err != nil {
			t.Fatal(err)
		}
		if _, err := a.Save(ctx, d, v1); !errors.Is(err, dsservice.ErrConflict) {
			t.Errorf("a save from a stale version = %v, want ErrConflict", err)
		}
		listed, err := a.ListByDocument(ctx, "ds/other.pdf")
		if err != nil || len(listed) != 1 {
			t.Errorf("ListByDocument = %d drafts, %v; want 1", len(listed), err)
		}
	})
}

func TestTwoMakersDraftsNeedAMakerNamed(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		c := openCorpus(t, open())
		for _, maker := range []string{"Texas Instruments", "Diodes Inc."} {
			spec := fixture(t, "lm1117.textproto")
			spec.Manufacturer = maker
			if _, err := c.Save(ctx, &dsapi.Draft{Mpn: "LM1117", Spec: spec}, ""); err != nil {
				t.Fatal(err)
			}
		}
		if _, _, err := c.Get(ctx, "LM1117", ""); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("Get with no maker over two makers' drafts = %v, want ErrInvalidArgument", err)
		}
		d, found, err := c.Get(ctx, "LM1117", "Diodes Incorporated")
		if err != nil || !found || d.GetSpec().GetManufacturer() != "Diodes Inc." {
			t.Errorf("Get naming Diodes = %v, %v, %v", d.GetSpec().GetManufacturer(), found, err)
		}
	})
}

func TestTheListingKeepsItsOrderAndDropsRowsLeftOut(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		c := openCorpus(t, open())
		rows := []*parampb.Datasheet{
			{Pdf: "ti/z.pdf", Variants: []string{"LM1117"}},
			{Pdf: "ti/a.pdf", Variants: []string{"TPS62130"}},
			{Pdf: "on/m.pdf"},
		}
		g1, err := c.PutListing(ctx, rows)
		if err != nil {
			t.Fatal(err)
		}
		got, err := c.Datasheets(ctx)
		if err != nil || len(got) != 3 || got[0].GetPdf() != "ti/z.pdf" || got[2].GetPdf() != "on/m.pdf" {
			t.Fatalf("Datasheets = %v, %v; want the three rows in their order", got, err)
		}
		g2, err := c.PutListing(ctx, rows[1:2])
		if err != nil {
			t.Fatal(err)
		}
		if g2 <= g1 {
			t.Errorf("the second listing left the generation at %d after %d", g2, g1)
		}
		got, err = openCorpus(t, open()).Datasheets(ctx)
		if err != nil || len(got) != 1 || got[0].GetPdf() != "ti/a.pdf" {
			t.Errorf("after a listing of one row Datasheets = %v, %v", got, err)
		}
	})
}

func TestDerivedFilesStayUnderDerived(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		c := openCorpus(t, open())
		const dir = "derived/0123abcd"
		if got, err := c.ReadDerived(ctx, dir+"/doc.txtpb"); err != nil || got != nil {
			t.Fatalf("an absent derived file read as %q, %v", got, err)
		}
		if err := c.WriteDerived(ctx, dir+"/doc.txtpb", []byte("pages {}")); err != nil {
			t.Fatal(err)
		}
		if err := c.WriteDerived(ctx, dir+"/annotations/alice.json", []byte("{}")); err != nil {
			t.Fatal(err)
		}
		if got, err := c.ReadDerived(ctx, dir+"/doc.txtpb"); err != nil || string(got) != "pages {}" {
			t.Errorf("ReadDerived = %q, %v", got, err)
		}
		names, err := c.ListDerived(ctx, dir+"/annotations")
		if err != nil || len(names) != 1 || names[0] != "alice.json" {
			t.Errorf("ListDerived = %v, %v; want alice.json", names, err)
		}
		if err := c.WriteDerived(ctx, "specs/x", nil); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("a write outside derived/ = %v, want ErrInvalidArgument", err)
		}
	})
}

func TestSegKeepsAPartNumberOneSegment(t *testing.T) {
	for in, want := range map[string]string{
		"LM1117-3.3/NOPB": "LM1117-3.3%2FNOPB",
		".hidden":         "%2Ehidden",
		"TEXAS INSTR":     "TEXAS%20INSTR",
		"":                "%",
	} {
		if got := seg(in); got != want {
			t.Errorf("seg(%q) = %q, want %q", in, got, want)
		}
		if err := records.CheckKey("drafts/" + seg(in)); err != nil {
			t.Errorf("seg(%q) is not a key segment: %v", in, err)
		}
	}
}

// A doc-IR goes in the parts store, and its record holds only the part's hash, with a blob reference
// so agni serve's sweep keeps the part. An annotation stays in its record. With no parts store a
// doc-IR is refused rather than written into the records store.
func TestADocIRIsAPartAndItsRecordHoldsOnlyTheHash(t *testing.T) {
	ctx := t.Context()
	root, err := records.NewDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	parts := blobs.NewMemory()
	refs := service.BlobRefsIn(storeurl.ServiceRecords{Store: records.Sub(root, service.BlobRefsKind)})
	c, err := Open(ctx, records.Sub(root, Kind))
	if err != nil {
		t.Fatal(err)
	}
	c.WithParts(parts, refs)
	docIR := []byte(strings.Repeat("pages { blocks { text: \"VIN 25 V\" } }\n", 2000))
	const doc = "derived/0123abcd/doc.txtpb"
	if err := c.WriteDerived(ctx, doc, docIR); err != nil {
		t.Fatal(err)
	}
	rec, err := root.Get(ctx, Kind+"/"+doc)
	if err != nil {
		t.Fatal(err)
	}
	h := blobs.HashOf(docIR)
	if len(rec) > 200 || !strings.Contains(string(rec), string(h)) {
		t.Errorf("the doc-IR's record is %d bytes, %.80q; want only its part's hash", len(rec), rec)
	}
	if ok, _ := parts.Has(ctx, h); !ok {
		t.Error("the doc-IR is not in the parts store")
	}
	if r, err := refs.Get(ctx, Kind+"/"+doc); err != nil || len(r.GetParts()) != 1 || r.GetParts()[0] != string(h) {
		t.Errorf("the doc-IR's blob reference = %v, %v; want its part, so the sweep keeps it", r, err)
	}
	if got, err := c.ReadDerived(ctx, doc); err != nil || string(got) != string(docIR) {
		t.Errorf("ReadDerived gave %d bytes, %v; want the doc-IR back", len(got), err)
	}
	const note = "derived/0123abcd/annotations/alice.json"
	if err := c.WriteDerived(ctx, note, []byte(`{"regions":[]}`)); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.ReadDerived(ctx, note); string(got) != `{"regions":[]}` {
		t.Errorf("the annotation read back as %q", got)
	}

	bare, err := Open(ctx, records.Sub(root, Kind))
	if err != nil {
		t.Fatal(err)
	}
	if err := bare.WriteDerived(ctx, "derived/0123abcd/other.txtpb", docIR); !errors.Is(err, ErrNoParts) {
		t.Errorf("a doc-IR with no parts store = %v, want ErrNoParts", err)
	}
}

// A draft started with no maker takes the maker a later save names, against its own version, and
// stays at its key. A draft naming another maker stays that maker's (agni issue 2633).
func TestADraftStartedWithNoMakerTakesTheMakerItIsGiven(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		c := openCorpus(t, open())
		spec := fixture(t, "lm1117.textproto")
		spec.Manufacturer = ""
		v1, err := c.Save(ctx, &dsapi.Draft{Mpn: "LM1117", Spec: spec}, "")
		if err != nil {
			t.Fatal(err)
		}
		named := proto.Clone(spec).(*parampb.PartSpec)
		named.Manufacturer = "Texas Instruments"
		v2, err := c.Save(ctx, &dsapi.Draft{Mpn: "LM1117", Spec: named}, v1)
		if err != nil {
			t.Fatalf("saving the maker onto the draft = %v; want it saved", err)
		}
		if _, err := c.Save(ctx, &dsapi.Draft{Mpn: "LM1117", Spec: named}, v2); err != nil {
			t.Fatalf("the next save naming the maker = %v; want it saved", err)
		}
		for _, maker := range []string{"", "Texas Instruments"} {
			if d, found, err := c.Get(ctx, "LM1117", maker); err != nil || !found || d.GetSpec().GetManufacturer() != "Texas Instruments" {
				t.Errorf("Get(LM1117, %q) = %v, %v, %v; want the draft naming Texas Instruments", maker, d.GetSpec().GetManufacturer(), found, err)
			}
		}
		other := proto.Clone(spec).(*parampb.PartSpec)
		other.Manufacturer = "Diodes Inc."
		if _, err := c.Save(ctx, &dsapi.Draft{Mpn: "LM1117", Spec: other}, ""); err != nil {
			t.Fatalf("another maker's first save = %v; want a draft of its own", err)
		}
	})
}
