package bom

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// maxXlsxPart caps how much of one workbook part is decompressed, so a small zip that inflates to
// gigabytes cannot exhaust memory. A BOM sheet is far smaller.
const maxXlsxPart = 64 << 20

// xlsxRecords reads the first sheet of an Office Open XML workbook into records. It follows the
// workbook's first sheet entry through its relationship to the sheet's part. A cell takes its
// shared string, its inline string or its value as written, which for a formula is the value the
// spreadsheet last calculated. A row's line is the sheet's row number.
func xlsxRecords(data []byte, name string) ([]record, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("bom: %s is not an xlsx workbook: %w", name, err)
	}
	parts := map[string]*zip.File{}
	for _, f := range zr.File {
		parts[strings.TrimPrefix(f.Name, "/")] = f
	}
	sheet, err := xlsxFirstSheet(parts)
	if err != nil {
		return nil, fmt.Errorf("bom: %s: %w", name, err)
	}
	shared, err := xlsxSharedStrings(parts)
	if err != nil {
		return nil, fmt.Errorf("bom: %s: %w", name, err)
	}
	var ws struct {
		Rows []struct {
			R     int `xml:"r,attr"`
			Cells []struct {
				R  string  `xml:"r,attr"`
				T  string  `xml:"t,attr"`
				V  *string `xml:"v"`
				Is xlsxRun `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := xlsxDecode(parts, sheet, &ws); err != nil {
		return nil, fmt.Errorf("bom: %s: %w", name, err)
	}
	var out []record
	for i, row := range ws.Rows {
		line := row.R
		if line == 0 {
			line = i + 1
		}
		var cells []string
		for j, c := range row.Cells {
			col := j
			if c.R != "" {
				if n, ok := xlsxColumn(c.R); ok {
					col = n
				}
			}
			var v string
			switch {
			case c.T == "inlineStr":
				v = c.Is.text()
			case c.V == nil:
			case c.T == "s":
				k, err := strconv.Atoi(strings.TrimSpace(*c.V))
				if err != nil || k < 0 || k >= len(shared) {
					return nil, fmt.Errorf("bom: %s: cell %s names shared string %q, and the workbook has %d", name, c.R, *c.V, len(shared))
				}
				v = shared[k]
			default:
				v = *c.V
			}
			for len(cells) <= col {
				cells = append(cells, "")
			}
			cells[col] = v
		}
		out = append(out, record{line: line, cells: cells})
	}
	return out, nil
}

// xlsxRun is a shared or inline string: plain text in t, or rich text as runs each with its own t.
// A phonetic reading (rPh) is not part of the text.
type xlsxRun struct {
	T    *string `xml:"t"`
	Runs []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (r xlsxRun) text() string {
	if r.T != nil {
		return *r.T
	}
	var b strings.Builder
	for _, run := range r.Runs {
		b.WriteString(run.T)
	}
	return b.String()
}

// xlsxFirstSheet returns the part name of the workbook's first sheet, in the order the workbook
// lists its sheets, which is the tab order a spreadsheet shows.
func xlsxFirstSheet(parts map[string]*zip.File) (string, error) {
	var wb struct {
		Sheets []struct {
			ID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := xlsxDecode(parts, "xl/workbook.xml", &wb); err != nil {
		return "", err
	}
	if len(wb.Sheets) == 0 {
		return "", errors.New("the workbook has no sheets")
	}
	var rels struct {
		Rels []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := xlsxDecode(parts, "xl/_rels/workbook.xml.rels", &rels); err != nil {
		return "", err
	}
	for _, r := range rels.Rels {
		if r.ID != wb.Sheets[0].ID {
			continue
		}
		if strings.HasPrefix(r.Target, "/") {
			return strings.TrimPrefix(r.Target, "/"), nil
		}
		return path.Join("xl", r.Target), nil
	}
	return "", fmt.Errorf("the workbook's first sheet names relationship %q, which it does not hold", wb.Sheets[0].ID)
}

// xlsxSharedStrings returns the workbook's shared string table, or nil when it has none.
func xlsxSharedStrings(parts map[string]*zip.File) ([]string, error) {
	if parts["xl/sharedStrings.xml"] == nil {
		return nil, nil
	}
	var sst struct {
		Items []xlsxRun `xml:"si"`
	}
	if err := xlsxDecode(parts, "xl/sharedStrings.xml", &sst); err != nil {
		return nil, err
	}
	out := make([]string, len(sst.Items))
	for i, it := range sst.Items {
		out[i] = it.text()
	}
	return out, nil
}

func xlsxDecode(parts map[string]*zip.File, name string, v any) error {
	f := parts[name]
	if f == nil {
		return fmt.Errorf("the workbook has no %s", name)
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxXlsxPart+1))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if len(data) > maxXlsxPart {
		return fmt.Errorf("%s inflates past %d bytes", name, maxXlsxPart)
	}
	if err := xml.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// xlsxColumn returns the zero-based column of a cell reference such as "C12".
func xlsxColumn(ref string) (int, bool) {
	n := 0
	i := 0
	for ; i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z'; i++ {
		n = n*26 + int(ref[i]-'A'+1)
		if n > 1<<14 {
			return 0, false
		}
	}
	if i == 0 {
		return 0, false
	}
	return n - 1, true
}
