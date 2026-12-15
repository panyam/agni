package docparts

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/datasheet/doc"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
)

// fixture is the BSS138 doc-IR the doc package's tests read, with attributes, and pages 4 and 5,
// which the fixture leaves out, added with a text block each, so it is a whole document.
func fixture(t *testing.T) *docpb.Document {
	t.Helper()
	f, err := os.Open("../doc/testdata/bss138-docir.textproto")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d, err := doc.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	d.Attributes = map[string]string{"pdf2doc.pages": "1-5", "maker": "onsemi"}
	for n := int32(4); n <= d.GetPageCount(); n++ {
		d.Pages = append(d.Pages, &docpb.Page{Number: n, Width: 612, Height: 792,
			TextBlocks: []*docpb.TextBlock{{Id: fmt.Sprintf("p%d.x1", n), Text: "page text", Bbox: &docpb.BBox{X: 1, Y: 2, Width: 3, Height: 4}}}})
	}
	if err := doc.Validate(d); err != nil {
		t.Fatal(err)
	}
	return d
}

func opener(parts []Part) func(string) ([]byte, error) {
	byHash := map[string][]byte{}
	for _, p := range parts {
		byHash[p.Ref.GetHash()] = p.Bytes
	}
	return func(h string) ([]byte, error) {
		b, ok := byHash[h]
		if !ok {
			return nil, fmt.Errorf("no part %s", h)
		}
		return b, nil
	}
}

// Splitting a Document into page parts and joining them gives back the same Document.
func TestSplitAndJoinRoundTripADocument(t *testing.T) {
	d := fixture(t)
	pages, cat, catPart, err := Split(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 5 || len(cat.GetPages()) != 5 {
		t.Fatalf("split made %d parts and a catalog of %d pages, want 5 of each", len(pages), len(cat.GetPages()))
	}
	for i, p := range pages {
		if !strings.HasPrefix(p.Ref.GetHash(), "sha256:") || len(p.Ref.GetHash()) != len("sha256:")+64 {
			t.Errorf("page %d's part is named %q, want sha256: and 64 hex digits", i+1, p.Ref.GetHash())
		}
		if p.Ref.GetType() != PageType || p.Ref.GetSize() != int64(len(p.Bytes)) {
			t.Errorf("page %d's ref is %v, want type %q and size %d", i+1, p.Ref, PageType, len(p.Bytes))
		}
	}
	if err := CheckPages(cat); err != nil {
		t.Errorf("the catalog of a whole document fails its check: %v", err)
	}
	back, err := ParseCatalog(catPart.Bytes)
	if err != nil || !proto.Equal(back, cat) || catPart.Ref.GetType() != CatalogType {
		t.Fatalf("the catalog part reads back as %v (%v) of type %q, want the catalog", back, err, catPart.Ref.GetType())
	}
	joined, err := Join(back, opener(pages))
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(joined, d) {
		t.Errorf("the joined document differs from the one split:\n got %v\nwant %v", joined, d)
	}
}

// Splitting a Document a run of pages at a time names the same parts and makes the same catalog as
// splitting it whole, so an uploader that reads 20 pages at a time pushes what a whole read would.
func TestSplittingInRunsMakesTheSameCatalog(t *testing.T) {
	d := fixture(t)
	_, whole, wholePart, err := Split(d)
	if err != nil {
		t.Fatal(err)
	}
	var refs []*dsapi.DocumentPage
	var all []Part
	for _, run := range [][]int{{0, 2}, {2, 4}, {4, 5}} {
		part := proto.Clone(d).(*docpb.Document)
		part.Pages = part.Pages[run[0]:run[1]]
		parts, pr, err := Pages(part)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, parts...)
		refs = append(refs, pr...)
	}
	cat := Catalog(d, refs)
	catPart, err := CatalogPart(cat)
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(cat, whole) || catPart.Ref.GetHash() != wholePart.Ref.GetHash() {
		t.Errorf("the catalog made in runs is %s, want the whole split's %s", catPart.Ref.GetHash(), wholePart.Ref.GetHash())
	}
	if len(all) != 5 {
		t.Errorf("the runs made %d parts, want 5", len(all))
	}
}

// Join refuses a part whose bytes don't match its name, and a part that is another page.
func TestJoinRefusesAPartThatIsNotThePageNamed(t *testing.T) {
	d := fixture(t)
	pages, cat, _, err := Split(d)
	if err != nil {
		t.Fatal(err)
	}
	open := opener(pages)
	tampered := func(h string) ([]byte, error) {
		b, err := open(h)
		if h == pages[1].Ref.GetHash() {
			b = append([]byte{}, b...)
			b[len(b)-1] ^= 1
		}
		return b, err
	}
	if _, err := Join(cat, tampered); err == nil || !strings.Contains(err.Error(), "hashes to") {
		t.Errorf("joining a tampered part answered %v, want a hash mismatch", err)
	}
	swapped := proto.Clone(cat).(*dsapi.DocumentCatalog)
	swapped.Pages[0].Part, swapped.Pages[1].Part = swapped.Pages[1].Part, swapped.Pages[0].Part
	if _, err := Join(swapped, open); err == nil || !strings.Contains(err.Error(), "is a part of page") {
		t.Errorf("joining swapped pages answered %v, want a page mismatch", err)
	}
}

// CheckPages refuses a catalog with a page missing, repeated or out of order.
func TestCheckPagesRefusesAGapOrARepeat(t *testing.T) {
	d := fixture(t)
	_, cat, _, err := Split(d)
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(c *dsapi.DocumentCatalog){
		"missing":    func(c *dsapi.DocumentCatalog) { c.Pages = c.Pages[:4] },
		"repeated":   func(c *dsapi.DocumentCatalog) { c.Pages[2] = c.Pages[1] },
		"no pages":   func(c *dsapi.DocumentCatalog) { c.PageCount = 0; c.Pages = nil },
		"wrong kind": func(c *dsapi.DocumentCatalog) { c.Pages[0].Part.Type = CatalogType },
	} {
		c := proto.Clone(cat).(*dsapi.DocumentCatalog)
		edit(c)
		if err := CheckPages(c); err == nil {
			t.Errorf("%s: CheckPages passed", name)
		}
	}
}
