package stackup

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/num"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// SidecarSuffix names a supplied stackup table beside its board file: the board's own name with
// this appended, such as jetson.kicad_pcb.stackup.csv (agni issue 2030).
const SidecarSuffix = ".stackup.csv"

// Columns are a stackup table's columns, in the order WriteTable writes them. A table names its
// columns in a header row, in any order, and may leave any out but layer.
var Columns = []string{"layer", "kind", "thickness_mm", "material", "type", "epsilon_r", "loss_tangent"}

// Row is one row of a supplied stackup table. An empty cell is a value the table does not give.
type Row struct {
	Line                               int
	Layer, Kind, Material, Type        string
	ThicknessMm, EpsilonR, LossTangent *float64
}

// ReadTable reads a stackup table: a header row naming its columns, then one row per layer. A
// thickness is in millimetres. A column it does not know, a row with no layer, or a number it cannot
// read is an error naming the line, since a table read in part would leave a reader trusting values
// that never arrived.
func ReadTable(r io.Reader) ([]Row, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	head, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		h = strings.ToLower(strings.TrimSpace(h))
		known := false
		for _, c := range Columns {
			known = known || c == h
		}
		if !known {
			return nil, fmt.Errorf("line 1: column %q is not one of %s", h, strings.Join(Columns, ", "))
		}
		col[h] = i
	}
	if _, ok := col["layer"]; !ok {
		return nil, fmt.Errorf("line 1: the header names no layer column")
	}
	var rows []Row
	for line := 2; ; line++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		cell := func(name string) string {
			if i, ok := col[name]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if strings.Join(rec, "") == "" {
			continue
		}
		row := Row{Line: line, Layer: cell("layer"), Kind: strings.ToLower(cell("kind")), Material: cell("material"), Type: cell("type")}
		if row.Layer == "" {
			return nil, fmt.Errorf("line %d: the row names no layer", line)
		}
		for name, to := range map[string]**float64{"thickness_mm": &row.ThicknessMm, "epsilon_r": &row.EpsilonR, "loss_tangent": &row.LossTangent} {
			v := cell(name)
			if v == "" {
				continue
			}
			f, err := strconv.ParseFloat(v, 64)
			if err != nil || f < 0 || math.IsInf(f, 0) || math.IsNaN(f) {
				return nil, fmt.Errorf("line %d: %s %q is not a number of zero or more", line, name, v)
			}
			*to = &f
		}
		rows = append(rows, row)
	}
}

// Supply fills the values b's stack leaves empty from rows, and marks each in its layer's supplied
// field (agni issue 2030). A value the file states stays as the file states it. When the table gives
// a different one, a read note on b says which value stood. source names the table in those notes.
//
// A row finds its layer by the stack's row name, then without case. Rows sharing a name, such as a
// KiCad dielectric's sublayers, match the stack's rows of that name in order. A row naming no layer
// of the stack is an error, since a misspelt layer would otherwise supply nothing and say nothing. A board
// whose file states no stack takes the table's rows as its whole stack, in the table's order, and
// then each row needs its kind.
func Supply(b *geom.BoardGeometry, rows []Row, source string) error {
	if len(rows) == 0 {
		return nil
	}
	unit := b.GetUnitNm()
	if unit <= 0 {
		unit = 1
	}
	if b.Stackup == nil {
		b.Stackup = &geom.Stackup{}
	}
	s := b.Stackup
	if len(s.GetLayers()) == 0 {
		drawn := map[string]bool{}
		for _, l := range b.GetLayers() {
			drawn[l.GetName()] = true
		}
		for _, r := range rows {
			if r.Kind == "" {
				return fmt.Errorf("%s line %d: the board's file states no stack, so each row needs its kind", source, r.Line)
			}
			l := &geom.StackLayer{Name: r.Layer, Kind: r.Kind}
			if drawn[r.Layer] {
				l.Layer = r.Layer
			}
			fill(l, r, unit, source, b)
			l.Supplied = []string{"row"}
			s.Layers = append(s.Layers, l)
		}
		return nil
	}
	seen := map[string]int{}
	for _, r := range rows {
		nth := seen[strings.ToLower(r.Layer)]
		seen[strings.ToLower(r.Layer)]++
		l := find(s, r.Layer, nth)
		if l == nil && nth > 0 {
			return fmt.Errorf("%s line %d: the board's stack has only %d layer(s) named %q", source, r.Line, nth, r.Layer)
		}
		if l == nil {
			return fmt.Errorf("%s line %d: the board's stack has no layer %q", source, r.Line, r.Layer)
		}
		if r.Kind != "" && r.Kind != l.GetKind() {
			return fmt.Errorf("%s line %d: names %s a %s layer, and the board's file says %s", source, r.Line, r.Layer, r.Kind, l.GetKind())
		}
		fill(l, r, unit, source, b)
	}
	return nil
}

// fill sets each value of l the file left empty from r, and notes each value r gives that the file
// already states differently.
func fill(l *geom.StackLayer, r Row, unit int64, source string, b *geom.BoardGeometry) {
	stood := func(field, given, kept string) {
		b.ReadNotes = append(b.ReadNotes, &geom.ReadNote{File: source, Line: num.Int32(r.Line), Field: r.Layer + " " + field, Value: given,
			Reason: "the board's file states " + kept + ", and that value stands"})
	}
	if r.ThicknessMm != nil {
		v := int64(math.Round(*r.ThicknessMm * 1e6 / float64(unit)))
		switch {
		case l.Thickness == nil:
			l.Thickness = &v
			l.Supplied = append(l.Supplied, "thickness")
		case l.GetThickness() != v:
			stood("thickness", strconv.FormatFloat(*r.ThicknessMm, 'f', -1, 64)+" mm", MM(l.GetThickness(), unit)+" mm")
		}
	}
	for _, t := range []struct {
		field string
		have  *string
		given string
	}{{"material", &l.Material, r.Material}, {"dielectric_type", &l.DielectricType, r.Type}} {
		switch {
		case t.given == "":
		case *t.have == "":
			*t.have = t.given
			l.Supplied = append(l.Supplied, t.field)
		case *t.have != t.given:
			stood(t.field, t.given, *t.have)
		}
	}
	for _, t := range []struct {
		field string
		have  **float64
		given *float64
	}{{"epsilon_r", &l.EpsilonR, r.EpsilonR}, {"loss_tangent", &l.LossTangent, r.LossTangent}} {
		switch {
		case t.given == nil:
		case *t.have == nil:
			v := *t.given
			*t.have = &v
			l.Supplied = append(l.Supplied, t.field)
		case **t.have != *t.given:
			stood(t.field, strconv.FormatFloat(*t.given, 'f', -1, 64), strconv.FormatFloat(**t.have, 'f', -1, 64))
		}
	}
}

// find is the nth stack row named name, counting from 0, or nil. A KiCad stack names each sublayer
// of one dielectric alike, as two rows called "dielectric 1", so a table's rows match the stack's in
// order. Names compare exactly when any row matches exactly, and without case otherwise.
func find(s *geom.Stackup, name string, nth int) *geom.StackLayer {
	for _, same := range []func(string) bool{
		func(n string) bool { return n == name },
		func(n string) bool { return strings.EqualFold(n, name) },
	} {
		var hits []*geom.StackLayer
		for _, l := range s.GetLayers() {
			if same(l.GetName()) {
				hits = append(hits, l)
			}
		}
		if len(hits) > 0 {
			if nth < len(hits) {
				return hits[nth]
			}
			return nil
		}
	}
	return nil
}

// WriteTable writes s as a stackup table in Columns' order, one row per layer, with an empty cell
// for each value the stack lacks. A designer fills the empty cells from the fab's stackup sheet and
// saves the file beside the board as SidecarSuffix names.
func WriteTable(w io.Writer, s *geom.Stackup, unitNm int64) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(Columns); err != nil {
		return err
	}
	num := func(v *float64) string {
		if v == nil {
			return ""
		}
		return strconv.FormatFloat(*v, 'f', -1, 64)
	}
	for _, l := range s.GetLayers() {
		thick := ""
		if l.Thickness != nil {
			thick = MM(l.GetThickness(), unitNm)
		}
		if err := cw.Write([]string{l.GetName(), l.GetKind(), thick, l.GetMaterial(), l.GetDielectricType(), num(l.EpsilonR), num(l.LossTangent)}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
