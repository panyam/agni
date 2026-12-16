package service

import (
	"context"
	"slices"
	"strconv"

	"google.golang.org/protobuf/proto"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// bomTableColumns are the columns of a try's bom table, after its snapshot column. field is mpn,
// manufacturer, quantity or part_number for a value that changed, line for a designator one read
// lists and the other does not, and read for a mapping the BOM does not read under (agni issue 2648).
var bomTableColumns = []*webapi.TableColumn{{Name: "ref_des"}, {Name: "field"}, {Name: "before"}, {Name: "after"}}

// draftBomMapping returns the mapping a draft's operations put, and false when they put none. The
// last PutBomMapping wins, and an empty one maps no BOM, as applyLibrary applies them.
func draftBomMapping(ops []*webapi.PackOperation) (*configpb.BomMapping, bool) {
	var m *configpb.BomMapping
	put := false
	for _, op := range ops {
		if v := op.GetPutBomMapping(); v != nil {
			put, m = true, nil
			if proto.Size(v) > 0 {
				m = v
			}
		}
	}
	return m, put
}

// compareBom reads the snapshot's BOM under its own mapping and under the draft's, and returns how
// each designator's line changed. It returns nil when the snapshot reads no BOM, or reads it under
// a mapping some other resource supplies, since then the draft changes nothing the BOM reads. A
// mapping the BOM does not read under is one read row, so one bad mapping leaves the try going.
func compareBom(ctx context.Context, ld Loader, snap Snap, packName string, draft *configpb.BomMapping) *webapi.Table {
	o := snap.Overlay
	if o.Bom.IsZero() || o.BomMappingFrom != packName {
		return nil
	}
	t := &webapi.Table{Name: "bom", Columns: bomTableColumns}
	row := func(cells ...string) { t.Rows = append(t.Rows, &webapi.TableRow{Cells: cells}) }
	before, err := ld.Bom(ctx, o.Bom, o.BomMapping)
	if err != nil {
		row("", "read", err.Error(), "")
		return t
	}
	after, err := ld.Bom(ctx, o.Bom, draft)
	if err != nil {
		row("", "read", "", err.Error())
		return t
	}
	b, a := bomByRef(before), bomByRef(after)
	refs := make([]string, 0, len(b)+len(a))
	for r := range b {
		refs = append(refs, r)
	}
	for r := range a {
		if _, ok := b[r]; !ok {
			refs = append(refs, r)
		}
	}
	slices.Sort(refs)
	for _, r := range refs {
		x, y := b[r], a[r]
		switch {
		case x == nil:
			row(r, "line", "", "listed")
		case y == nil:
			row(r, "line", "listed", "")
		default:
			for _, f := range bomFields(x, y) {
				row(r, f[0], f[1], f[2])
			}
		}
	}
	return t
}

// bomByRef keys lines by each designator they list. A designator two lines list keeps its first.
func bomByRef(lines []*ir.BomLine) map[string]*ir.BomLine {
	out := map[string]*ir.BomLine{}
	for _, l := range lines {
		for _, r := range l.GetRefDes() {
			if _, ok := out[r]; !ok {
				out[r] = l
			}
		}
	}
	return out
}

// bomFields returns each field x and y differ in, as field, before and after. A quantity of 0 is a
// line with no quantity, and shows as empty.
func bomFields(x, y *ir.BomLine) [][3]string {
	qty := func(l *ir.BomLine) string {
		if l.GetQuantity() == 0 {
			return ""
		}
		return strconv.Itoa(int(l.GetQuantity()))
	}
	var out [][3]string
	for _, f := range [][3]string{
		{"mpn", x.GetMpn(), y.GetMpn()},
		{"manufacturer", x.GetManufacturer(), y.GetManufacturer()},
		{"quantity", qty(x), qty(y)},
		{"part_number", x.GetPartNumber(), y.GetPartNumber()},
	} {
		if f[1] != f[2] {
			out = append(out, f)
		}
	}
	return out
}
