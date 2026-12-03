package bom

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
)

// The example's bom.xlsx is its bom.csv saved from a spreadsheet, with a second sheet after it. Both
// read as the same lines, at the same line numbers, so a finding names the same row in either.
func TestAnXlsxBomReadsAsItsCsvTwin(t *testing.T) {
	dir := filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway")
	m := mapping
	read := func(name string) []string {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		lines, err := Read(f, name, m)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var out []string
		for _, l := range lines {
			if got := l.GetProv().GetSourceFile(); got != name {
				t.Errorf("%s line cites %q", name, got)
			}
			l.Prov.SourceFile = ""
			out = append(out, l.String())
		}
		return out
	}
	csv, xlsx := read("bom.csv"), read("bom.xlsx")
	if len(csv) != 15 {
		t.Fatalf("bom.csv read %d lines, want 15", len(csv))
	}
	if !slices.Equal(csv, xlsx) {
		t.Errorf("bom.xlsx lines:\n%v\nwant bom.csv's:\n%v", xlsx, csv)
	}
}

// writeWorkbook zips parts into an xlsx, for the cell kinds a spreadsheet writes that openpyxl,
// which wrote the example, does not: shared strings, rich text, a formula's cached value, and a
// first sheet that is not the first part.
func writeWorkbook(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range parts {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestXlsxReadsSharedStringsFormulasAndTheFirstSheetInTabOrder(t *testing.T) {
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	data := writeWorkbook(t, map[string]string{
		"xl/workbook.xml": `<workbook ` + ns + `><sheets><sheet name="BOM" sheetId="2" r:id="rId7"/><sheet name="Old" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Target="worksheets/sheet1.xml"/><Relationship Id="rId7" Target="/xl/worksheets/sheet2.xml"/></Relationships>`,
		"xl/sharedStrings.xml": `<sst ` + ns + `><si><t>Ref Des</t></si><si><t>Qty</t></si><si><t>Manufacturer PN</t></si>` +
			`<si><r><t>C1, </t></r><r><rPr><b/></rPr><t>C2</t></r><rPh><t>ignored</t></rPh></si><si><t>GRM188</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet ` + ns + `><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>wrong sheet</t></is></c></row></sheetData></worksheet>`,
		"xl/worksheets/sheet2.xml": `<worksheet ` + ns + `><sheetData>` +
			`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="D1" t="s"><v>2</v></c></row>` +
			`<row r="3"><c r="A3" t="s"><v>3</v></c><c r="B3"><f>1+1</f><v>2</v></c><c r="D3" t="s"><v>4</v></c></row>` +
			`<row r="4"><c r="A4" t="inlineStr"><is><t>U1</t></is></c><c r="D4" t="str"><f>"TPS"&amp;"62130"</f><v>TPS62130</v></c></row>` +
			`</sheetData></worksheet>`,
	})
	m := &configpb.BomMapping{RefDesColumn: "Ref Des", MpnColumn: "Manufacturer PN", QuantityColumn: "Qty"}
	lines, err := Read(bytes.NewReader(data), "bom.xlsx", m)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("read %d lines, want 2: %v", len(lines), lines)
	}
	if l := lines[0]; !slices.Equal(l.GetRefDes(), []string{"C1", "C2"}) || l.GetMpn() != "GRM188" || l.GetQuantity() != 2 || l.GetProv().GetSpan().GetLine() != 3 {
		t.Errorf("C line = %v, want C1 and C2, GRM188, quantity 2, row 3", l)
	}
	if l := lines[1]; !slices.Equal(l.GetRefDes(), []string{"U1"}) || l.GetMpn() != "TPS62130" || l.GetProv().GetSpan().GetLine() != 4 {
		t.Errorf("U line = %v, want U1, TPS62130, row 4", l)
	}
}

func TestXlsxRefusesAFileThatIsNotAWorkbook(t *testing.T) {
	_, err := Read(bytes.NewReader([]byte("Ref Des,Qty,Manufacturer PN,Manufacturer\nR1,1,X,Y\n")), "bom.xlsx", mapping)
	if err == nil || !strings.Contains(err.Error(), "not an xlsx workbook") {
		t.Errorf("a CSV named bom.xlsx read with %v, want an error saying it is not a workbook", err)
	}
}
