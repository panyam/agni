package upload

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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

// memSinks keeps parts, PDFs, datasheets and page records in memory, as a server would.
type memSinks struct {
	parts      map[string][]byte
	pdfs       map[string][]byte
	datasheets map[string]*dsapi.Datasheet
	pages      map[string]map[int32]string
}

func newMemSinks() *memSinks {
	return &memSinks{parts: map[string][]byte{}, pdfs: map[string][]byte{}, datasheets: map[string]*dsapi.Datasheet{}, pages: map[string]map[int32]string{}}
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
	m.datasheets["datasheets/"+strings.TrimPrefix(h, "sha256:")].PdfStored = true
	return nil
}

func (m *memSinks) Create(_ context.Context, rec *dsapi.Datasheet) (*dsapi.Datasheet, error) {
	name := "datasheets/" + strings.TrimPrefix(rec.GetContentHash(), "sha256:")
	if old, ok := m.datasheets[name]; ok {
		return proto.Clone(old).(*dsapi.Datasheet), nil
	}
	rec = proto.Clone(rec).(*dsapi.Datasheet)
	rec.Name = name
	m.datasheets[name] = rec
	m.pages[name] = map[int32]string{}
	return proto.Clone(rec).(*dsapi.Datasheet), nil
}

func (m *memSinks) Get(_ context.Context, name string) (*dsapi.Datasheet, error) {
	rec, ok := m.datasheets[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	out := proto.Clone(rec).(*dsapi.Datasheet)
	out.PagesPresent = int32(len(m.pages[name])) // #nosec G115 -- a test's few pages
	return out, nil
}

func (m *memSinks) PutPages(ctx context.Context, parent, contentHash, _ string, pages []*dsapi.DocumentPage) (*dsapi.BatchCreateDatasheetPagesResponse, error) {
	out := &dsapi.BatchCreateDatasheetPagesResponse{}
	for _, p := range pages {
		switch old, ok := m.pages[parent][p.GetNumber()]; {
		case !ok:
			m.pages[parent][p.GetNumber()] = p.GetPart().GetHash()
			out.Created = append(out.Created, p.GetNumber())
		case old == p.GetPart().GetHash():
			out.Unchanged = append(out.Unchanged, p.GetNumber())
		default:
			out.Kept = append(out.Kept, p.GetNumber())
		}
	}
	var err error
	out.Datasheet, err = m.Get(ctx, parent)
	return out, err
}

func writePDF(t *testing.T, pdf []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "TXB0104.pdf")
	if err := os.WriteFile(p, pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// Create reads the PDF's hash and page count with no pdf2doc, creates the datasheet, and sends the
// PDF once (agni issue 2577).
func TestCreateReadsThePDFAndSendsItOnce(t *testing.T) {
	pdf := docpartstest.PDF("TXB0104", 7)
	path := writePDF(t, pdf)
	sinks := newMemSinks()
	u := &Uploader{Parts: sinks, Records: sinks}
	rec, err := u.Create(context.Background(), CreateRequest{PDF: path, Datasheet: &dsapi.Datasheet{Variants: []string{"TXB0104PWR"}}})
	if err != nil {
		t.Fatal(err)
	}
	want := docpartstest.Doc(pdf, "TXB0104", 7).GetContentHash()
	if rec.GetContentHash() != want || rec.GetPageCount() != 7 || !rec.GetPdfStored() || len(sinks.pdfs) != 1 {
		t.Errorf("create made %v and sent %d PDFs, want %s of 7 pages with its PDF", rec, len(sinks.pdfs), want)
	}
	sinks.pdfs = map[string][]byte{}
	if _, err := u.Create(context.Background(), CreateRequest{PDF: path}); err != nil || len(sinks.pdfs) != 0 {
		t.Errorf("creating it again sent %d PDFs (%v), want none", len(sinks.pdfs), err)
	}
	other := newMemSinks()
	u = &Uploader{Parts: other, Records: other}
	if rec, err := u.Create(context.Background(), CreateRequest{PDF: path, NoPDF: true}); err != nil || rec.GetPdfStored() || len(other.pdfs) != 0 {
		t.Errorf("create with NoPDF answered %v (%v) and sent %d PDFs, want none", rec, err, len(other.pdfs))
	}
}

// Push reads its range a run at a time, sends each run's parts as it goes and names each page.
// Pushing the range again sends nothing, and the datasheet reports its pages present.
func TestPushReadsARangeInRuns(t *testing.T) {
	pdf := docpartstest.PDF("TXB0104", 7)
	whole := docpartstest.Doc(pdf, "TXB0104", 7)
	path := writePDF(t, pdf)
	sinks := newMemSinks()
	u := &Uploader{Parts: sinks, Records: sinks}
	rec, err := u.Create(context.Background(), CreateRequest{PDF: path, NoPDF: true})
	if err != nil {
		t.Fatal(err)
	}
	ex := &fakeExtract{whole: whole}
	var progress []Progress
	u = &Uploader{Extract: ex, Parts: sinks, Records: sinks, RunPages: 3, Progress: func(p Progress) { progress = append(progress, p) }}
	got, err := u.Push(context.Background(), PushRequest{Name: rec.GetName(), PDF: path, First: 2, Last: 6})
	if err != nil {
		t.Fatal(err)
	}
	if runs := strings.Join(ex.runs, " "); runs != "2-4 5-6" {
		t.Errorf("the push read runs %s, want 2-4 5-6", runs)
	}
	if got.GetPagesPresent() != 5 || len(sinks.parts) != 5 {
		t.Errorf("after pages 2 to 6 the datasheet has %d pages and the sink %d parts, want 5 of each", got.GetPagesPresent(), len(sinks.parts))
	}
	if last := progress[len(progress)-1]; !last.Done || last.PagesRead != 5 || last.PagesToRead != 5 || last.PartsSent != 5 || last.Created != 5 {
		t.Errorf("the push reported %+v, want 5 pages read, sent and recorded", last)
	}
	ex.runs, progress = nil, nil
	if _, err := u.Push(context.Background(), PushRequest{Name: rec.GetName(), PDF: path}); err != nil {
		t.Fatal(err)
	}
	if runs := strings.Join(ex.runs, " "); runs != "1-3 4-6 7-7" {
		t.Errorf("a push of every page read runs %s, want 1-3 4-6 7-7", runs)
	}
	if last := progress[len(progress)-1]; last.PartsSent != 2 || last.PartsKept != 5 || last.Created != 2 || last.Unchanged != 5 {
		t.Errorf("a push over the read pages reported %+v, want 2 sent and recorded, 5 held and unchanged", last)
	}
	progress = nil
	if _, err := u.Push(context.Background(), PushRequest{Name: rec.GetName(), PDF: path}); err != nil {
		t.Fatal(err)
	}
	if last := progress[len(progress)-1]; last.PartsSent != 0 || last.Created != 0 || last.Unchanged != 7 {
		t.Errorf("a third push reported %+v, want nothing sent and 7 unchanged", last)
	}
	if !slices.Equal(sortedKeys(sinks.pages[rec.GetName()]), []int32{1, 2, 3, 4, 5, 6, 7}) {
		t.Errorf("the datasheet names pages %v, want 1 to 7", sortedKeys(sinks.pages[rec.GetName()]))
	}
}

func sortedKeys(m map[int32]string) []int32 {
	var out []int32
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Push never creates: a datasheet the sink lacks is refused, and so is a PDF other than its own, and
// a read that drops a page or reads another PDF.
func TestPushRefusesWhatIsNotTheDatasheets(t *testing.T) {
	pdf := docpartstest.PDF("TXB0104", 4)
	path := writePDF(t, pdf)
	sinks := newMemSinks()
	u := &Uploader{Extract: &fakeExtract{whole: docpartstest.Doc(pdf, "TXB0104", 4)}, Parts: sinks, Records: sinks}
	name := "datasheets/" + strings.TrimPrefix(docpartstest.Doc(pdf, "", 4).GetContentHash(), "sha256:")
	if _, err := u.Push(context.Background(), PushRequest{Name: name, PDF: path}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a push before the create answered %v, want ErrNotFound", err)
	}
	if _, err := u.Create(context.Background(), CreateRequest{PDF: path, NoPDF: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Push(context.Background(), PushRequest{Name: name, PDF: writePDF(t, docpartstest.PDF("TXB0108", 4))}); !errors.Is(err, ErrWrongPDF) {
		t.Errorf("a push of another PDF answered %v, want ErrWrongPDF", err)
	}
	for what, ex := range map[string]*fakeExtract{
		"a dropped page": {whole: docpartstest.Doc(pdf, "TXB0104", 4), drop: 3},
		"another PDF":    {whole: docpartstest.Doc([]byte("%PDF- another"), "TXB0104", 4)},
	} {
		u.Extract = ex
		if _, err := u.Push(context.Background(), PushRequest{Name: name, PDF: path, First: 3, Last: 4}); err == nil {
			t.Errorf("%s: the push answered no error", what)
		}
	}
	if len(sinks.pages[name]) != 0 {
		t.Errorf("the refused pushes named pages %v, want none", sinks.pages[name])
	}
}
