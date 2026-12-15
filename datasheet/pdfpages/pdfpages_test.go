package pdfpages

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"testing"

	"github.com/panyam/agni/datasheet/docparts/docpartstest"
)

// A PDF's page count comes from its page tree, whether the tree is plain or packed in a compressed
// object stream, and an incremental update's later catalog wins (agni issue 2577).
func TestCountReadsThePageTree(t *testing.T) {
	for _, n := range []int{1, 7, 45} {
		if got, err := Count(docpartstest.PDF("SYNTH", n)); err != nil || got != n {
			t.Errorf("a plain PDF of %d pages counts %d (%v)", n, got, err)
		}
	}
	if got, err := Count(packedPDF(t, 12)); err != nil || got != 12 {
		t.Errorf("a PDF whose page tree is in an object stream counts %d (%v), want 12", got, err)
	}
	// An update appends a new page tree and a trailer naming a new catalog.
	updated := append(docpartstest.PDF("SYNTH", 3), []byte("9 0 obj\n<< /Type /Catalog /Pages 10 0 R >>\nendobj\n10 0 obj\n<< /Type /Pages /Kids [] /Count 5 >>\nendobj\ntrailer\n<< /Root 9 0 R >>\n%%EOF\n")...)
	if got, err := Count(updated); err != nil || got != 5 {
		t.Errorf("an updated PDF counts %d (%v), want the update's 5", got, err)
	}
	for name, b := range map[string][]byte{
		"not a PDF":  []byte("hello"),
		"no catalog": []byte("%PDF-1.4\n1 0 obj\n<< /Type /Pages /Count 3 >>\nendobj\n"),
	} {
		if n, err := Count(b); err == nil {
			t.Errorf("%s counts %d pages, want an error", name, n)
		}
	}
}

// A real datasheet, when `make samples-oracle` has fetched one: the RP2040's 615 pages, a PDF 1.5
// file that packs its objects in object streams.
func TestCountReadsARealDatasheet(t *testing.T) {
	b, err := os.ReadFile("../../tools/samples/remote/datasheets/rp2040/RP-008371-DS-2-rp2040-datasheet.pdf")
	if err != nil {
		t.Skipf("no RP2040 datasheet here (make samples-oracle): %v", err)
	}
	if got, err := Count(b); err != nil || got != 615 {
		t.Errorf("the RP2040 datasheet counts %d pages (%v), want 615", got, err)
	}
}

// packedPDF is a PDF 1.5 file whose catalog and page tree sit in a Flate-compressed object stream,
// named by a cross-reference stream's /Root.
func packedPDF(t *testing.T, n int) []byte {
	t.Helper()
	objs := []string{"<< /Type /Catalog /Pages 2 0 R >>", fmt.Sprintf("<< /Type /Pages /Kids [] /Count %d >>", n)}
	header := fmt.Sprintf("1 0 2 %d ", len(objs[0])+1)
	body := header + objs[0] + " " + objs[1]
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	if _, err := w.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.5\n")
	fmt.Fprintf(&b, "3 0 obj\n<< /Type /ObjStm /N 2 /First %d /Filter /FlateDecode /Length %d >>\nstream\n", len(header), z.Len())
	b.Write(z.Bytes())
	b.WriteString("\nendstream\nendobj\n")
	b.WriteString("4 0 obj\n<< /Type /XRef /Root 1 0 R /Size 5 >>\nstream\n\nendstream\nendobj\n%%EOF\n")
	return b.Bytes()
}
