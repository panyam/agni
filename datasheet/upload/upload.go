// Package upload keeps a datasheet on a server as per-page parts (agni issue 2577). An Uploader does
// two things. Create makes the datasheet from its PDF's hash and page count, which it reads with no
// pdf2doc, and sends the PDF unless asked not to. Push reads a range of the PDF's pages with an
// Extractor, a run at a time, splits each run into page parts as it goes, sends a PartsSink the parts
// it lacks, and names each page through a RecordSink. A 600-page PDF is never one doc-IR in memory,
// progress is reported per run, and pushes of disjoint ranges run at once.
//
// `agnids datasheets create` and `agnids push` run it on a person's machine with sinks over the
// server's rpcs (Remote). A server can run the same Uploader with sinks that write its own stores.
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
	"github.com/panyam/agni/datasheet/pdfpages"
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
	// PutPDF keeps a datasheet's PDF, whose bytes hash to contentHash.
	PutPDF(ctx context.Context, contentHash string, pdf []byte) error
}

// RecordSink keeps datasheets and their page records.
type RecordSink interface {
	// Create makes the datasheet rec describes, or answers the one its content hash already names.
	Create(ctx context.Context, rec *dsapi.Datasheet) (*dsapi.Datasheet, error)
	// Get answers the datasheet name, or an error wrapping ErrNotFound.
	Get(ctx context.Context, name string) (*dsapi.Datasheet, error)
	// PutPages names pages of the datasheet parent, read from the PDF of contentHash by producer.
	PutPages(ctx context.Context, parent, contentHash, producer string, pages []*dsapi.DocumentPage) (*dsapi.BatchCreateDatasheetPagesResponse, error)
}

// ErrNotFound is a RecordSink's answer for a datasheet it lacks.
var ErrNotFound = errors.New("no such datasheet")

// ErrWrongPDF is a push of a PDF other than the datasheet's.
var ErrWrongPDF = errors.New("the PDF is not the datasheet's")

// Progress is how a push stands, reported after each run and once at the end.
type Progress struct {
	// PagesRead of PagesToRead pages have been read.
	PagesRead, PagesToRead int
	// PartsSent parts were sent, and PartsKept the sink held already.
	PartsSent, PartsKept int
	// Created pages were recorded, Unchanged already named the same part, and Kept already named
	// another part, which stays.
	Created, Unchanged, Kept int
	// Done is set on the last report.
	Done bool
}

// Uploader keeps datasheets through its sinks. Extract is needed to Push alone.
type Uploader struct {
	Extract Extractor
	Parts   PartsSink
	Records RecordSink
	// RunPages is how many pages to read at a time, DefaultRunPages when 0.
	RunPages int
	// Progress, when set, hears how a push stands.
	Progress func(Progress)
}

// CreateRequest says what datasheet to create. Datasheet carries what a person says of the document:
// its title, maker, covers, variants and source URL.
type CreateRequest struct {
	PDF       string
	Datasheet *dsapi.Datasheet
	// NoPDF leaves the PDF off the sink, for a vendor whose licence forbids keeping it.
	NoPDF bool
}

// Create makes the datasheet for req's PDF from its hash and its page count, and sends the PDF unless
// req says not to. It answers the datasheet, the one already there when the PDF was created before.
func (u *Uploader) Create(ctx context.Context, req CreateRequest) (*dsapi.Datasheet, error) {
	pdf, err := os.ReadFile(req.PDF) // #nosec G304 -- the PDF the person named on the command line
	if err != nil {
		return nil, err
	}
	n, err := pdfpages.Count(pdf)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", req.PDF, err)
	}
	rec := &dsapi.Datasheet{}
	if req.Datasheet != nil {
		rec = req.Datasheet
	}
	rec.ContentHash, rec.PageCount = string(blobs.HashOf(pdf)), int32(n) // #nosec G115 -- a PDF's page count
	out, err := u.Records.Create(ctx, rec)
	if err != nil || req.NoPDF || out.GetPdfStored() {
		return out, err
	}
	if err := u.Parts.PutPDF(ctx, rec.GetContentHash(), pdf); err != nil {
		return nil, fmt.Errorf("the PDF: %w", err)
	}
	return u.Records.Get(ctx, out.GetName())
}

// PushRequest says what to push: pages First to Last of the PDF of the datasheet Name. Zero for
// either reaches the PDF's first or last page.
type PushRequest struct {
	Name        string
	PDF         string
	First, Last int
}

// Push reads the request's pages a run at a time and names each in the datasheet, sending the parts
// the sink lacks. Pushing a range again sends and changes nothing. It answers the datasheet after the
// last run, and refuses a datasheet the sink lacks and a PDF other than the datasheet's.
func (u *Uploader) Push(ctx context.Context, req PushRequest) (*dsapi.Datasheet, error) {
	rec, err := u.Records.Get(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	contentHash, err := hashFile(req.PDF)
	if err != nil {
		return nil, err
	}
	if contentHash != rec.GetContentHash() {
		return nil, fmt.Errorf("%w: %s hashes to %s, and %s is %s", ErrWrongPDF, req.PDF, contentHash, rec.GetName(), rec.GetContentHash())
	}
	first, last := req.First, req.Last
	if first == 0 {
		first = 1
	}
	if last == 0 || last > int(rec.GetPageCount()) {
		last = int(rec.GetPageCount())
	}
	if first < 1 || first > last {
		return nil, fmt.Errorf("pages %d to %d: %s has pages 1 to %d", req.First, req.Last, rec.GetName(), rec.GetPageCount())
	}
	run := u.RunPages
	if run <= 0 {
		run = DefaultRunPages
	}
	st := Progress{PagesToRead: last - first + 1}
	report := func() {
		if u.Progress != nil {
			u.Progress(st)
		}
	}
	for from := first; from <= last; from += run {
		to := min(from+run-1, last)
		d, err := u.Extract.Extract(ctx, req.PDF, from, to)
		if err != nil {
			return nil, fmt.Errorf("pages %d to %d: %w", from, to, err)
		}
		if err := checkRun(d, contentHash, from, to); err != nil {
			return nil, fmt.Errorf("pages %d to %d: %w", from, to, err)
		}
		parts, refs, err := docparts.Pages(d)
		if err != nil {
			return nil, err
		}
		if err := u.send(ctx, parts, &st); err != nil {
			return nil, err
		}
		resp, err := u.Records.PutPages(ctx, rec.GetName(), contentHash, d.GetProducer(), refs)
		if err != nil {
			return nil, err
		}
		st.Created += len(resp.GetCreated())
		st.Unchanged += len(resp.GetUnchanged())
		st.Kept += len(resp.GetKept())
		rec = resp.GetDatasheet()
		st.PagesRead += len(d.GetPages())
		report()
	}
	st.Done = true
	report()
	return rec, nil
}

func hashFile(path string) (string, error) {
	b, err := os.ReadFile(path) // #nosec G304 -- the PDF the person named on the command line
	if err != nil {
		return "", err
	}
	return string(blobs.HashOf(b)), nil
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
