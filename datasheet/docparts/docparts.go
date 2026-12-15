// Package docparts keeps a doc-IR Document as parts, as a design is kept (agni issue 2577). Each
// page is one part, a doc.Page message's bytes named by their SHA-256. A DocumentCatalog holds the
// Document's header and its pages' refs in order. Split and Join round-trip a Document exactly, and
// Pages splits one run of pages at a time, so a long PDF is never held whole. A catalog may name
// some of the pages, as a datasheet with some pages read does.
package docparts

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/blobs"
)

// Part is one part's bytes and the ref that names them.
type Part struct {
	Ref   *webapi.PartRef
	Bytes []byte
}

// PageType is the media type of a page part.
var PageType = service.PartType(string((&docpb.Page{}).ProtoReflect().Descriptor().FullName()))

// Pages makes one part per page of d, in d's order, and the DocumentPage naming each.
func Pages(d *docpb.Document) ([]Part, []*dsapi.DocumentPage, error) {
	parts := make([]Part, 0, len(d.GetPages()))
	refs := make([]*dsapi.DocumentPage, 0, len(d.GetPages()))
	for _, pg := range d.GetPages() {
		ref, b, err := service.MakePart(pg)
		if err != nil {
			return nil, nil, fmt.Errorf("page %d: %w", pg.GetNumber(), err)
		}
		parts = append(parts, Part{Ref: ref, Bytes: b})
		refs = append(refs, &dsapi.DocumentPage{Number: pg.GetNumber(), Part: ref})
	}
	return parts, refs, nil
}

// Catalog is the catalog of a Document with header's fields and pages, in the order given.
// header's own pages are ignored.
func Catalog(header *docpb.Document, pages []*dsapi.DocumentPage) *dsapi.DocumentCatalog {
	return &dsapi.DocumentCatalog{
		ContentHash:  header.GetContentHash(),
		SourceFormat: header.GetSourceFormat(),
		Title:        header.GetTitle(),
		Producer:     header.GetProducer(),
		PageCount:    header.GetPageCount(),
		Attributes:   header.GetAttributes(),
		Pages:        pages,
	}
}

// Split turns d into its page parts and its catalog.
func Split(d *docpb.Document) ([]Part, *dsapi.DocumentCatalog, error) {
	pages, refs, err := Pages(d)
	if err != nil {
		return nil, nil, err
	}
	return pages, Catalog(d, refs), nil
}

// Join reads cat's pages through open and answers the Document they make. A part whose bytes don't
// hash to its ref, or that isn't a page of the number the catalog gives it, is an error.
func Join(cat *dsapi.DocumentCatalog, open func(hash string) ([]byte, error)) (*docpb.Document, error) {
	d := Header(cat)
	for _, p := range cat.GetPages() {
		b, err := open(p.GetPart().GetHash())
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", p.GetNumber(), err)
		}
		pg, err := ParsePage(p.GetPart(), b)
		if err != nil {
			return nil, err
		}
		if pg.GetNumber() != p.GetNumber() {
			return nil, fmt.Errorf("the catalog's page %d is a part of page %d", p.GetNumber(), pg.GetNumber())
		}
		d.Pages = append(d.Pages, pg)
	}
	return d, nil
}

// Header is the Document cat holds, with no pages.
func Header(cat *dsapi.DocumentCatalog) *docpb.Document {
	return &docpb.Document{
		ContentHash:  cat.GetContentHash(),
		SourceFormat: cat.GetSourceFormat(),
		Title:        cat.GetTitle(),
		Producer:     cat.GetProducer(),
		PageCount:    cat.GetPageCount(),
		Attributes:   cat.GetAttributes(),
	}
}

// ParsePage checks that b hashes to ref and parses it as a page.
func ParsePage(ref *webapi.PartRef, b []byte) (*docpb.Page, error) {
	if h := string(blobs.HashOf(b)); h != ref.GetHash() {
		return nil, fmt.Errorf("a part named %s hashes to %s", ref.GetHash(), h)
	}
	pg := &docpb.Page{}
	if err := proto.Unmarshal(b, pg); err != nil {
		return nil, fmt.Errorf("part %s is not a page: %w", ref.GetHash(), err)
	}
	return pg, nil
}
