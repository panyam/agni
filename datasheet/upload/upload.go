// Package upload pushes a datasheet as per-page parts (agni issue 2577). An Uploader reads a PDF
// with an Extractor a run of pages at a time, splits each run into page parts as it goes, and sends
// them to a PartsSink. It then writes the datasheet's record, with the catalog of every page, to a
// RecordSink. So a 600-page PDF is never held as one doc-IR, and progress is reported per run.
//
// `agnids push` runs it on a person's machine with sinks over the server's rpcs (Remote). A server
// can run the same Uploader with sinks that write its own stores.
package upload

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/datasheet/doc"
	"github.com/panyam/agni/datasheet/docparts"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
)

// DefaultRunPages is how many pages the Uploader reads at a time unless told otherwise.
const DefaultRunPages = 20

// Extractor reads pages first to last of the PDF at path into a doc-IR. The Document's page_count is
// the whole PDF's, and its pages are first to last, or fewer when the PDF ends sooner.
type Extractor interface {
	Extract(ctx context.Context, path string, first, last int) (*docpb.Document, error)
}

// PartsSink keeps page parts and a PDF by the hash of their bytes.
type PartsSink interface {
	// Missing answers which of parts the sink lacks, and whether it lacks the PDF named by
	// contentHash. An empty contentHash asks about parts alone.
	Missing(ctx context.Context, parts []string, contentHash string) (missing []string, pdf bool, err error)
	// PutParts keeps parts.
	PutParts(ctx context.Context, parts []docparts.Part) error
	// PutPDF keeps a PDF whose bytes hash to contentHash.
	PutPDF(ctx context.Context, contentHash string, pdf []byte) error
}

// RecordSink writes a datasheet's record from its catalog's bytes. withPDF says the PDF is kept.
type RecordSink interface {
	PutRecord(ctx context.Context, rec *dsapi.StoredDatasheet, catalog []byte, withPDF bool) (*dsapi.StoredDatasheet, error)
}

// Progress is how an upload stands, reported after each run and once the record is written.
type Progress struct {
	// PagesRead of PageCount pages have been read.
	PagesRead, PageCount int
	// PartsSent parts were sent, and PartsKept the sink held already.
	PartsSent, PartsKept int
	// PDFSent is true once the PDF went, and Done once the record is written.
	PDFSent, Done bool
}

// Uploader pushes a datasheet. Extract, Parts and Records are required.
type Uploader struct {
	Extract Extractor
	Parts   PartsSink
	Records RecordSink
	// RunPages is how many pages to read at a time, DefaultRunPages when 0.
	RunPages int
	// Progress, when set, hears how the upload stands.
	Progress func(Progress)
}

// Request says what to push. Datasheet carries what a person says of the document: its title,
// maker, covers, variants and source URL. Its name is set from the PDF's hash.
type Request struct {
	PDF       string
	Datasheet *dsapi.StoredDatasheet
	// NoPDF leaves the PDF off the sink, for a vendor whose licence forbids keeping it.
	NoPDF bool
}

// Upload pushes req's PDF, and answers the record the sink wrote.
func (u *Uploader) Upload(ctx context.Context, req Request) (*dsapi.StoredDatasheet, error) {
	pdf, err := os.ReadFile(req.PDF)
	if err != nil {
		return nil, err
	}
	contentHash := string(blobs.HashOf(pdf))
	run := u.RunPages
	if run <= 0 {
		run = DefaultRunPages
	}
	var st Progress
	report := func() {
		if u.Progress != nil {
			u.Progress(st)
		}
	}
	var header *docpb.Document
	var pages []*dsapi.DocumentPage
	for first := 1; header == nil || first <= int(header.GetPageCount()); first += run {
		last := first + run - 1
		if header != nil {
			last = min(last, int(header.GetPageCount()))
		}
		d, err := u.Extract.Extract(ctx, req.PDF, first, last)
		if err != nil {
			return nil, fmt.Errorf("pages %d to %d: %w", first, last, err)
		}
		if err := checkRun(d, contentHash, first, last); err != nil {
			return nil, fmt.Errorf("pages %d to %d: %w", first, last, err)
		}
		if header == nil {
			header = d
			st.PageCount = int(d.GetPageCount())
		}
		parts, refs, err := docparts.Pages(d)
		if err != nil {
			return nil, err
		}
		if err := u.send(ctx, parts, &st); err != nil {
			return nil, err
		}
		pages = append(pages, refs...)
		st.PagesRead += len(d.GetPages())
		report()
	}
	if !req.NoPDF {
		_, lacks, err := u.Parts.Missing(ctx, nil, contentHash)
		if err != nil {
			return nil, err
		}
		if lacks {
			if err := u.Parts.PutPDF(ctx, contentHash, pdf); err != nil {
				return nil, fmt.Errorf("the PDF: %w", err)
			}
			st.PDFSent = true
		}
	}
	catPart, err := docparts.CatalogPart(docparts.Catalog(header, pages))
	if err != nil {
		return nil, err
	}
	rec := &dsapi.StoredDatasheet{}
	if req.Datasheet != nil {
		rec = req.Datasheet
	}
	rec.Name = "datasheets/" + strings.TrimPrefix(contentHash, "sha256:")
	out, err := u.Records.PutRecord(ctx, rec, catPart.Bytes, !req.NoPDF)
	if err != nil {
		return nil, err
	}
	st.Done = true
	report()
	return out, nil
}

// send puts the parts the sink lacks.
func (u *Uploader) send(ctx context.Context, parts []docparts.Part, st *Progress) error {
	hashes := make([]string, len(parts))
	for i, p := range parts {
		hashes[i] = p.Ref.GetHash()
	}
	missing, _, err := u.Parts.Missing(ctx, hashes, "")
	if err != nil {
		return err
	}
	var put []docparts.Part
	for _, p := range parts {
		if contains(missing, p.Ref.GetHash()) {
			put = append(put, p)
		}
	}
	if len(put) > 0 {
		if err := u.Parts.PutParts(ctx, put); err != nil {
			return err
		}
	}
	st.PartsSent += len(put)
	st.PartsKept += len(parts) - len(put)
	return nil
}

// checkRun checks a run's doc-IR is of this PDF, validates, and holds each page first to last.
func checkRun(d *docpb.Document, contentHash string, first, last int) error {
	if d.GetContentHash() != contentHash {
		return fmt.Errorf("the doc-IR is of %q, not this PDF's %s", d.GetContentHash(), contentHash)
	}
	if err := doc.Validate(d); err != nil {
		return err
	}
	last = min(last, int(d.GetPageCount()))
	if len(d.GetPages()) != last-first+1 {
		return fmt.Errorf("the doc-IR holds %d pages, want %d", len(d.GetPages()), last-first+1)
	}
	for i, pg := range d.GetPages() {
		if int(pg.GetNumber()) != first+i {
			return fmt.Errorf("the doc-IR's page %d is numbered %d", first+i, pg.GetNumber())
		}
	}
	return nil
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// Pdf2Doc is the Extractor that runs pdf2doc, the command Cmd names, such as
// ["python3", "datasheet/tools/pdf2doc/pdf2doc.py"]. agnids serve's Extract runs it too, over a whole
// PDF.
type Pdf2Doc struct{ Cmd []string }

// Extract implements Extractor, running pdf2doc with --pages FIRST-LAST.
func (p Pdf2Doc) Extract(ctx context.Context, path string, first, last int) (*docpb.Document, error) {
	data, err := p.Run(ctx, path, "--pages", fmt.Sprintf("%d-%d", first, last))
	if err != nil {
		return nil, err
	}
	return doc.Load(bytes.NewReader(data))
}

// Run runs pdf2doc over the PDF at path with args, writing into a temp folder of its own, and
// answers the doc-IR's textproto bytes.
func (p Pdf2Doc) Run(ctx context.Context, path string, args ...string) ([]byte, error) {
	if len(p.Cmd) == 0 {
		return nil, errors.New("no pdf2doc command")
	}
	scratch, err := os.MkdirTemp("", "agnids-pdf2doc-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(scratch)
	out := filepath.Join(scratch, "doc.txtpb")
	argv := append(append(append([]string{}, p.Cmd[1:]...), path), args...)
	argv = append(argv, "-o", out)
	if b, err := exec.CommandContext(ctx, p.Cmd[0], argv...).CombinedOutput(); err != nil { // #nosec G204 -- runs the configured pdf2doc over a PDF the caller resolved
		return nil, fmt.Errorf("pdf2doc %q: %v: %s", p.Cmd[0], err, strings.TrimSpace(string(b)))
	}
	return os.ReadFile(out) // #nosec G304 -- out is in this call's own temp folder
}
