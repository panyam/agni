// Package docpartstest makes a synthetic datasheet for tests of pushed datasheets (agni issue 2577):
// a small PDF made here, and a doc-IR of its pages keyed by its hash. Nothing in it is read from a
// real datasheet (C16).
package docpartstest

import (
	"bytes"
	"fmt"

	"github.com/panyam/agni/datasheet/doc"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	"github.com/panyam/goapplib/storage/blobs"
)

// PDF is a PDF of n letter-sized pages, each printing its title and its page number. pdf.js opens
// it, so a workbench test or an exercise can render it.
func PDF(title string, n int) []byte {
	var b bytes.Buffer
	var offsets []int
	obj := func(body string) {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	b.WriteString("%PDF-1.4\n")
	// 1 is the catalog, 2 the page tree, 3 the font, and each page then takes two objects.
	kids := ""
	for i := range n {
		kids += fmt.Sprintf("%d 0 R ", 4+2*i)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, n))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	for i := range n {
		text := fmt.Sprintf("BT /F1 24 Tf 72 700 Td (%s page %d) Tj ET", title, i+1)
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", 5+2*i))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(text), text))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return b.Bytes()
}

// Doc is a doc-IR of pdf's n pages, as pdf2doc would write one, keyed by pdf's hash. Each page holds
// a heading text block and a one-row table, at PDF points.
func Doc(pdf []byte, title string, n int) *docpb.Document {
	d := &docpb.Document{
		ContentHash:  string(blobs.HashOf(pdf)),
		SourceFormat: "pdf",
		Title:        title,
		Producer:     "docpartstest/1",
		PageCount:    int32(n), // #nosec G115 -- a test asks for a few pages
	}
	for i := range n {
		p := int32(i + 1)
		d.Pages = append(d.Pages, Page(p, fmt.Sprintf("%s page %d", title, p)))
	}
	return d
}

// Page is one page of Doc's shape.
func Page(n int32, heading string) *docpb.Page {
	pg := &docpb.Page{
		Number: n, Width: 612, Height: 792,
		TextBlocks: []*docpb.TextBlock{{Id: fmt.Sprintf("p%d.x1", n), Text: heading, Kind: "heading", Bbox: &docpb.BBox{X: 72, Y: 72, Width: 300, Height: 24}}},
		Tables: []*docpb.Table{{
			Id: fmt.Sprintf("p%d.t1", n), Title: "Electrical Characteristics", Rows: 1, Cols: 2, Confidence: 1,
			Bbox:  &docpb.BBox{X: 72, Y: 120, Width: 400, Height: 40},
			Cells: []*docpb.Cell{{Row: 0, Col: 0, Text: "VCCA"}, {Row: 0, Col: 1, Text: "1.2 to 3.6 V"}},
		}},
	}
	for _, t := range pg.Tables {
		t.ContentHash = doc.TableHash(t)
	}
	return pg
}
