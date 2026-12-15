package upload

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/datasheet/docparts"
	"github.com/panyam/agni/datasheet/docparts/docpartstest"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
)

// fakeExtract reads pages of a synthetic doc-IR as pdf2doc would read a range, and records each
// range it was asked for.
type fakeExtract struct {
	whole *docpb.Document
	runs  []string
	drop  int32 // a page to leave out, as a broken read would
}

func (f *fakeExtract) Extract(_ context.Context, _ string, first, last int) (*docpb.Document, error) {
	f.runs = append(f.runs, fmt.Sprintf("%d-%d", first, last))
	d := proto.Clone(f.whole).(*docpb.Document)
	d.Pages = nil
	for _, p := range f.whole.GetPages() {
		if int(p.GetNumber()) >= first && int(p.GetNumber()) <= last && p.GetNumber() != f.drop {
			d.Pages = append(d.Pages, p)
		}
	}
	return d, nil
}

// memSinks keeps parts, PDFs and records in memory, as a server would.
type memSinks struct {
	parts   map[string][]byte
	pdfs    map[string][]byte
	records map[string]*dsapi.StoredDatasheet
	catalog []byte
}

func newMemSinks() *memSinks {
	return &memSinks{parts: map[string][]byte{}, pdfs: map[string][]byte{}, records: map[string]*dsapi.StoredDatasheet{}}
}

func (m *memSinks) Missing(_ context.Context, parts []string, contentHash string) ([]string, bool, error) {
	var out []string
	for _, h := range parts {
		if _, ok := m.parts[h]; !ok {
			out = append(out, h)
		}
	}
	_, has := m.pdfs[contentHash]
	return out, contentHash != "" && !has, nil
}

func (m *memSinks) PutParts(_ context.Context, parts []docparts.Part) error {
	for _, p := range parts {
		m.parts[p.Ref.GetHash()] = p.Bytes
	}
	return nil
}

func (m *memSinks) PutPDF(_ context.Context, h string, pdf []byte) error {
	m.pdfs[h] = pdf
	return nil
}

func (m *memSinks) PutRecord(_ context.Context, rec *dsapi.StoredDatasheet, catalog []byte, withPDF bool) (*dsapi.StoredDatasheet, error) {
	rec = proto.Clone(rec).(*dsapi.StoredDatasheet)
	rec.PdfStored = withPDF
	m.records[rec.GetName()], m.catalog = rec, catalog
	return rec, nil
}

func writePDF(t *testing.T, pdf []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "TXB0104.pdf")
	if err := os.WriteFile(p, pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// The Uploader reads a PDF a run of pages at a time and sends each run's parts as it goes, then the
// PDF and the record. The catalog it sends is the one a whole read makes, and joining it gives back
// the doc-IR. A second upload of the same PDF sends nothing (agni issue 2577).
func TestTheUploaderReadsInRunsAndSendsWhatIsMissing(t *testing.T) {
	pdf := docpartstest.PDF("TXB0104", 7)
	whole := docpartstest.Doc(pdf, "TXB0104", 7)
	path := writePDF(t, pdf)
	ex, sinks := &fakeExtract{whole: whole}, newMemSinks()
	var progress []Progress
	u := &Uploader{Extract: ex, Parts: sinks, Records: sinks, RunPages: 3, Progress: func(p Progress) { progress = append(progress, p) }}
	rec, err := u.Upload(context.Background(), Request{PDF: path, Datasheet: &dsapi.StoredDatasheet{Variants: []string{"TXB0104PWR"}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(ex.runs, " "); got != "1-3 4-6 7-7" {
		t.Errorf("the uploader read runs %s, want 1-3 4-6 7-7", got)
	}
	if want := "datasheets/" + strings.TrimPrefix(whole.GetContentHash(), "sha256:"); rec.GetName() != want || !rec.GetPdfStored() {
		t.Errorf("the record is %v, want %s with its PDF", rec, want)
	}
	if len(sinks.parts) != 7 || len(sinks.pdfs) != 1 {
		t.Errorf("the sinks hold %d parts and %d PDFs, want 7 and 1", len(sinks.parts), len(sinks.pdfs))
	}
	_, _, wholeCat, err := docparts.Split(whole)
	if err != nil {
		t.Fatal(err)
	}
	if string(sinks.catalog) != string(wholeCat.Bytes) {
		t.Error("the catalog the uploader sent differs from a whole read's")
	}
	cat, err := docparts.ParseCatalog(sinks.catalog)
	if err != nil {
		t.Fatal(err)
	}
	joined, err := docparts.Join(cat, func(h string) ([]byte, error) { return sinks.parts[h], nil })
	if err != nil || !proto.Equal(joined, whole) {
		t.Errorf("joining what was sent gives %v (%v), want the doc-IR", joined, err)
	}
	if len(progress) != 4 || progress[0].PagesRead != 3 || progress[0].PageCount != 7 || !progress[3].Done || progress[3].PartsSent != 7 || !progress[3].PDFSent {
		t.Errorf("the uploader reported %+v, want 3 runs of 7 pages and then done with 7 parts and the PDF sent", progress)
	}

	progress = nil
	if _, err := u.Upload(context.Background(), Request{PDF: path}); err != nil {
		t.Fatal(err)
	}
	if last := progress[len(progress)-1]; last.PartsSent != 0 || last.PartsKept != 7 || last.PDFSent {
		t.Errorf("a second upload reported %+v, want nothing sent and 7 parts held", last)
	}
}

// With NoPDF the PDF stays here and the record says so.
func TestTheUploaderLeavesThePDFWhenAsked(t *testing.T) {
	pdf := docpartstest.PDF("TXB0104", 2)
	sinks := newMemSinks()
	u := &Uploader{Extract: &fakeExtract{whole: docpartstest.Doc(pdf, "TXB0104", 2)}, Parts: sinks, Records: sinks}
	rec, err := u.Upload(context.Background(), Request{PDF: writePDF(t, pdf), NoPDF: true})
	if err != nil {
		t.Fatal(err)
	}
	if rec.GetPdfStored() || len(sinks.pdfs) != 0 || len(sinks.parts) != 2 {
		t.Errorf("a push with no PDF stored the PDF: %v, with %d PDFs and %d parts sent", rec.GetPdfStored(), len(sinks.pdfs), len(sinks.parts))
	}
}

// A read that drops a page, or reads another PDF, fails before any record is written.
func TestTheUploaderRefusesABrokenRead(t *testing.T) {
	pdf := docpartstest.PDF("TXB0104", 4)
	for name, ex := range map[string]*fakeExtract{
		"a dropped page": {whole: docpartstest.Doc(pdf, "TXB0104", 4), drop: 3},
		"another PDF":    {whole: docpartstest.Doc([]byte("%PDF- another"), "TXB0104", 4)},
	} {
		sinks := newMemSinks()
		u := &Uploader{Extract: ex, Parts: sinks, Records: sinks, RunPages: 2}
		if _, err := u.Upload(context.Background(), Request{PDF: writePDF(t, pdf)}); err == nil || len(sinks.records) != 0 {
			t.Errorf("%s: the upload answered %v with %d records written, want an error and none", name, err, len(sinks.records))
		}
	}
}
