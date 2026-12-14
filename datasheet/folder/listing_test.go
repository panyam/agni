package folder

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/core/param"

	"google.golang.org/protobuf/proto"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// index is an index.yaml in the corpus tooling's shape, keys the message lacks included.
const index = `version: 1
generator: "genindex.py"
documents:
  - pdf: adi/MAX20403/MAX20403.pdf
    vendor: adi
    filed_under: MAX20403
    doc_ir: adi/MAX20403/MAX20403.doc.textproto
    content_hash: sha256:aaaa
    kind: datasheet
    pages: 32
    revised: MARCH 2023
    title: MAX20403 synchronous buck converter
    has_electrical: true
    source_url: https://example.com/max20403.pdf
    access: public
    download_method: direct
    covers: [MAX20403, MAX20404]
    variants: [MAX20403AFLA/VY, MAX20403AFLB/VY]
  - pdf: adi/MAX20403/MAX20403-errata.pdf
    vendor: adi
    kind: errata
    source_url: https://example.com/max20403-errata.pdf
    covers: [MAX20403]
    variants: [MAX20403AFLA/VY]
    duplicate_of: []
issues: []
`

func listingOf(t *testing.T, yaml, mount string) *IndexListing {
	t.Helper()
	return NewIndexListing(fstest.MapFS{IndexFile: {Data: []byte(yaml)}}, mount)
}

func TestAnIndexListsADatasheetByOrderingCodeAlone(t *testing.T) {
	rows, err := listingOf(t, index, "").Datasheets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d; want 2", len(rows))
	}
	first := rows[0]
	if first.GetPages() != 32 || !first.GetHasElectrical() || len(first.GetCovers()) != 2 || first.GetDocIr() == "" {
		t.Errorf("the first row lost a column: %v", first)
	}
	if got := param.ListedFor(rows, " max20403afla/vy "); len(got) != 2 {
		t.Errorf("rows for MAX20403AFLA/VY = %d; want both, matched as MPNKey matches", len(got))
	}
	if got := param.ListedFor(rows, "MAX20403AFLB/VY"); len(got) != 1 || got[0].GetPdf() != first.GetPdf() {
		t.Errorf("rows for MAX20403AFLB/VY = %v; want the datasheet alone", got)
	}
	if got := param.ListedFor(rows, "MAX20404"); len(got) != 0 {
		t.Errorf("a designation the sheet covers listed %d rows; want none, since covers never match", len(got))
	}
}

// A server with no PDFs names where to download the sheet. A server that mounts them names the copy.
func TestARowsDocumentIsTheMountedCopyElseItsSource(t *testing.T) {
	ctx := context.Background()
	bare, err := listingOf(t, index, "").Datasheets(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := bare[0].GetDocument(); got != "https://example.com/max20403.pdf" {
		t.Errorf("document with no mount = %q; want the source_url", got)
	}
	mounted, err := listingOf(t, index, "datasheets").Datasheets(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := mounted[0].GetDocument(); got != "mount://datasheets/adi/MAX20403/MAX20403.pdf" {
		t.Errorf("document with a mount = %q; want the mount URI", got)
	}
}

func TestAListingThatCannotBeReadIsAnError(t *testing.T) {
	ctx := context.Background()
	if rows, err := NewIndexListing(fstest.MapFS{}, "").Datasheets(ctx); err != nil || len(rows) != 0 {
		t.Errorf("no index = %d rows, %v; want none and no error", len(rows), err)
	}
	for name, bad := range map[string]string{
		"not yaml":    "documents: [",
		"no pdf":      "documents:\n  - vendor: adi\n",
		"wrong shape": "documents:\n  - pdf: a.pdf\n    pages: many\n",
	} {
		if _, err := listingOf(t, bad, "").Datasheets(ctx); err == nil || !strings.Contains(err.Error(), IndexFile) {
			t.Errorf("%s: err = %v; want an error naming %s", name, err, IndexFile)
		}
	}
}

// A part with no published spec and a listed datasheet needs a person, who is told which sheet to
// read. Without the listing the same part is unresolved.
func TestAListedPartWithNoSpecNeedsAPersonWithItsDatasheet(t *testing.T) {
	ctx := context.Background()
	published := corpusOf("LM1117")
	published.specs["LM1117"].Parameters = []*parampb.Parameter{{Symbol: "VIN"}}
	asked := []string{"MAX20403AFLA/VY", "LM1117", "NOPE-1"}

	_, _, bare, err := param.Listed{Fetcher: published}.Resolve(ctx, asked, []string{"VIN"})
	if err != nil {
		t.Fatal(err)
	}
	if got := sourceOf(bare, "MAX20403AFLA/VY"); got != parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED {
		t.Fatalf("with no listing MAX20403AFLA/VY = %v; want UNRESOLVED (the control)", got)
	}

	_, _, res, err := param.Listed{Fetcher: published, Listing: listingOf(t, index, "")}.Resolve(ctx, asked, []string{"VIN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 3 {
		t.Fatalf("resolutions = %d; want one per part", len(res))
	}
	want := map[string]struct {
		source parampb.ResolutionSource
		doc    string
	}{
		"MAX20403AFLA/VY": {parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, "https://example.com/max20403.pdf"},
		"LM1117":          {parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE, ""},
		"NOPE-1":          {parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED, ""},
	}
	for _, r := range res {
		w := want[r.GetMpn()]
		if r.GetSource() != w.source || r.GetDocument() != w.doc {
			t.Errorf("%s = %v naming %q; want %v naming %q", r.GetMpn(), r.GetSource(), r.GetDocument(), w.source, w.doc)
		}
	}
}

func TestAListingThatCannotBeReadFailsTheResolve(t *testing.T) {
	_, _, _, err := param.Listed{Fetcher: corpusOf(), Listing: listingOf(t, "documents: [", "")}.Resolve(context.Background(), []string{"LM1117"}, []string{"VIN"})
	if err == nil {
		t.Error("a broken index resolved; want an error, so it never reads as an empty listing")
	}
}

func sourceOf(res []*parampb.Resolution, mpn string) parampb.ResolutionSource {
	for _, r := range res {
		if r.GetMpn() == mpn {
			return r.GetSource()
		}
	}
	return parampb.ResolutionSource_RESOLUTION_SOURCE_UNSPECIFIED
}

// An erratum listed ahead of the datasheet still leaves the datasheet as the part's document.
func TestAPartsDocumentIsItsDatasheetBeforeAnErratum(t *testing.T) {
	const errataFirst = `documents:
  - pdf: errata.pdf
    kind: errata
    source_url: https://example.com/errata.pdf
    variants: [ACME-1]
  - pdf: sheet.pdf
    kind: datasheet
    source_url: https://example.com/sheet.pdf
    variants: [ACME-1]
`
	docs, err := param.DocumentsFor(context.Background(), listingOf(t, errataFirst, ""), []string{"acme-1"})
	if err != nil {
		t.Fatal(err)
	}
	if got := docs["ACME-1"]; got != "https://example.com/sheet.pdf" {
		t.Errorf("ACME-1's document = %q; want the datasheet", got)
	}
}

// The rows a writer sends come back from the file a store keeps, every column, and the document a
// server sets is not kept.
func TestAListingRoundTripsThroughIndexYAML(t *testing.T) {
	rows, err := ParseIndex([]byte(index))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d; want 2", len(rows))
	}
	rows[0].Document = "mount://somewhere/else.pdf"
	text, err := MarshalIndex(rows)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseIndex(text)
	if err != nil {
		t.Fatalf("ParseIndex(MarshalIndex) = %v\n%s", err, text)
	}
	rows[0].Document = ""
	if len(back) != len(rows) {
		t.Fatalf("read back %d rows; want %d", len(back), len(rows))
	}
	for i := range rows {
		if !proto.Equal(back[i], rows[i]) {
			t.Errorf("row %d read back as %v; want %v", i+1, back[i], rows[i])
		}
	}
}

func TestAListingWithAnUnkeyedRowIsRefused(t *testing.T) {
	ok := []*parampb.Datasheet{{Pdf: "a.pdf"}, {Pdf: "b.pdf"}}
	if err := CheckListing(ok); err != nil {
		t.Fatalf("two distinct rows = %v; want them taken (the control)", err)
	}
	for name, rows := range map[string][]*parampb.Datasheet{
		"no pdf": {{Pdf: "a.pdf"}, {Vendor: "ti"}},
		"twice":  {{Pdf: "ti/a.pdf"}, {Pdf: "ti/./a.pdf"}},
	} {
		if err := CheckListing(rows); err == nil {
			t.Errorf("%s: taken; want refused", name)
		}
	}
}

// A date the tooling writes unquoted reads as the text it printed, not as a timestamp YAML made of it.
func TestAnUnquotedDateInTheIndexReadsAsItsText(t *testing.T) {
	rows, err := ParseIndex([]byte("documents:\n  - pdf: a.pdf\n    revised: 2020-08-27\n    pages: 32\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := rows[0].GetRevised(); got != "2020-08-27" {
		t.Errorf("revised = %q; want 2020-08-27", got)
	}
	text, err := MarshalIndex(rows)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), "pages: 32\n") {
		t.Errorf("pages was written as\n%s\nwant pages: 32", text)
	}
}

// fakeCorpus answers from specs keyed by upper-cased MPN, at generation 1.
type fakeCorpus struct{ specs map[string]*parampb.PartSpec }

func (f *fakeCorpus) BatchGet(_ context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	var out []*parampb.PartSpec
	for _, m := range mpns {
		if s, ok := f.specs[strings.ToUpper(m)]; ok {
			out = append(out, s)
		}
	}
	return out, 1, nil
}

func (f *fakeCorpus) Generation(context.Context) (uint64, error) { return 1, nil }

func corpusOf(mpns ...string) *fakeCorpus {
	f := &fakeCorpus{specs: map[string]*parampb.PartSpec{}}
	for _, m := range mpns {
		f.specs[m] = &parampb.PartSpec{Mpn: m}
	}
	return f
}
