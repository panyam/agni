// Package bom reads a team's bill of materials, a CSV, TSV or `.xlsx` file, into ir.BomLine (agni issue 373).
// The project's config.BomMapping names which columns hold the designators, part number,
// manufacturer and quantity, since a BOM has no standard layout.
//
// A BOM supplies part ATTRIBUTES onto components the netlist already established, keyed by designator
// (CONSTRAINTS C21). It never adds, removes or renames one, so this package reads lines and nothing
// joins them here. The bom-* rules reconcile them against the netlist.
//
// Fidelity: lossy-bounded. Each row with designators becomes one BomLine with its designators, part
// number, manufacturer and quantity, and every other non-empty column kept by its header in
// attributes. A row with an empty designator cell, such as a subtotal or a blank line, is dropped.
// Spreadsheet formatting is not read. An `.xlsx` workbook reads its first sheet only, and a formula
// cell reads as the value the spreadsheet last calculated for it.
package bom

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strconv"
	"strings"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// DefaultSeparators split several designators in one cell when the mapping names none. Whitespace
// always splits as well.
const DefaultSeparators = ",;|"

// ErrNoRefDesColumn is returned when the mapping names no designator column, or the file has no
// column of that name. Either way no line could be keyed, and an empty BOM would read as one that
// orders nothing.
var ErrNoRefDesColumn = errors.New("bom: no designator column")

// Read parses a BOM file into lines, in file order. name is the file's name, recorded as each line's
// provenance and used to choose the parser. An `.xlsx` workbook reads its first sheet, a `.tsv` or
// `.txt` file splits on tabs, and anything else splits on commas. A line's number is its row in the
// file or the sheet, counting the header as 1. A column the mapping names that the header lacks is an error, since a misspelled column
// would otherwise read as a BOM with no part numbers.
func Read(r io.Reader, name string, m *configpb.BomMapping) ([]*ir.BomLine, error) {
	if m.GetRefDesColumn() == "" {
		return nil, fmt.Errorf("%w: the project's bom mapping names no ref_des_column", ErrNoRefDesColumn)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var rows []record
	if strings.ToLower(path.Ext(name)) == ".xlsx" {
		rows, err = xlsxRecords(data, name)
	} else {
		rows, err = csvRecords(data, name)
	}
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%w: %s is empty", ErrNoRefDesColumn, name)
	}
	header := rows[0].cells
	col := map[string]int{}
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	find := func(what, header string) (int, error) {
		if header == "" {
			return -1, nil
		}
		if i, ok := col[strings.ToLower(strings.TrimSpace(header))]; ok {
			return i, nil
		}
		return -1, fmt.Errorf("bom: %s has no %s column %q", name, what, header)
	}
	refCol, err := find("ref_des", m.GetRefDesColumn())
	if err != nil {
		return nil, fmt.Errorf("%w: %s has no column %q", ErrNoRefDesColumn, name, m.GetRefDesColumn())
	}
	mpnCol, err := find("mpn", m.GetMpnColumn())
	if err != nil {
		return nil, err
	}
	mfrCol, err := find("manufacturer", m.GetManufacturerColumn())
	if err != nil {
		return nil, err
	}
	qtyCol, err := find("quantity", m.GetQuantityColumn())
	if err != nil {
		return nil, err
	}
	pnCol, err := find("part_number", m.GetPartNumberColumn())
	if err != nil {
		return nil, err
	}
	seps := m.GetRefDesSeparators()
	if seps == "" {
		seps = DefaultSeparators
	}
	var out []*ir.BomLine
	for _, rec := range rows[1:] {
		row, line := rec.cells, rec.line
		refs := SplitRefDes(cell(row, refCol), seps, m.GetExpandRanges())
		if len(refs) == 0 {
			continue
		}
		bl := &ir.BomLine{
			RefDes:       refs,
			Mpn:          cell(row, mpnCol),
			Manufacturer: cell(row, mfrCol),
			PartNumber:   cell(row, pnCol),
			Prov:         &ir.Provenance{SourceFile: name, Span: &ir.Span{Line: int32(line)}}, // #nosec G115 -- a line or row number
		}
		if q := cell(row, qtyCol); q != "" {
			if n, err := strconv.ParseFloat(q, 64); err == nil && n >= 0 && n == float64(int32(n)) {
				bl.Quantity = int32(n)
			}
		}
		for i, v := range row {
			if i == refCol || i == mpnCol || i == mfrCol || i == qtyCol || i == pnCol || i >= len(header) {
				continue
			}
			if v = strings.TrimSpace(v); v != "" && strings.TrimSpace(header[i]) != "" {
				if bl.Attributes == nil {
					bl.Attributes = map[string]string{}
				}
				bl.Attributes[strings.TrimSpace(header[i])] = v
			}
		}
		out = append(out, bl)
	}
	return out, nil
}

// record is one row of a BOM file, with its line number in the file or its row number in the sheet.
type record struct {
	line  int
	cells []string
}

// csvRecords splits a CSV or TSV file into records, dropping a spreadsheet's UTF-8 byte order mark.
func csvRecords(data []byte, name string) ([]record, error) {
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	cr := csv.NewReader(bytes.NewReader(data))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	if ext := strings.ToLower(path.Ext(name)); ext == ".tsv" || ext == ".txt" {
		cr.Comma = '\t'
	}
	var out []record
	for {
		row, err := cr.Read()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("bom: %s: %w", name, err)
		}
		line, _ := cr.FieldPos(0)
		out = append(out, record{line: line, cells: row})
	}
}

func cell(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

// rangePattern matches a designator range such as R1-R4, with one prefix on both ends.
var rangePattern = regexp.MustCompile(`^([A-Za-z_]+)(\d+)-([A-Za-z_]+)(\d+)$`)

// maxRange caps one range's expansion, so a typo such as R1-R100000 cannot invent a board's worth of
// parts.
const maxRange = 1000

// SplitRefDes splits one BOM cell into designators, on whitespace and each separator character.
// With expand set, a token like R1-R4 whose two ends share a prefix becomes R1, R2, R3 and R4. A
// range with differing prefixes, a reversed range or one past maxRange stays one token as written.
func SplitRefDes(s, seps string, expand bool) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || strings.ContainsRune(seps, r)
	})
	var out []string
	for _, f := range fields {
		if expand {
			if m := rangePattern.FindStringSubmatch(f); m != nil && m[1] == m[3] {
				lo, _ := strconv.Atoi(m[2])
				hi, _ := strconv.Atoi(m[4])
				if lo <= hi && hi-lo < maxRange {
					for n := lo; n <= hi; n++ {
						out = append(out, m[1]+strconv.Itoa(n))
					}
					continue
				}
			}
		}
		out = append(out, f)
	}
	return out
}
