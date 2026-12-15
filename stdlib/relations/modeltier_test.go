package relations

import (
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/param"
)

// tierModel has a row in every tier: a capacitor's datasheet rating, a board's copper and the
// sheets that draw it.
func tierModel() check.Model {
	set := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	m := check.NewModel(capDesign("+10V", "DEMO-CAP-6V3"), check.WithParamProvider(set), check.WithBoard(drcBoard()))
	return check.WithDrawing(m, oneSheet("/Power"))
}

// oneSheet is a drawing that draws everything on one sheet.
type oneSheet string

func (s oneSheet) SheetsOf(check.Entity) []string { return []string{string(s)} }

// TestModelTiersMatchTheCatalog holds each tier's rows to the relations the catalog files under its
// Kind, and the tiers together to Facts. A projector filed under the wrong tier would hide its rows
// from a query that reads them, since the engine projects only the tier the relation's Kind names.
func TestModelTiersMatchTheCatalog(t *testing.T) {
	m := tierModel()
	kindOf := map[string]string{}
	for _, info := range builtinCatalog {
		kindOf[info.Name] = info.Kind
	}
	var union []facts.Row
	for _, kind := range []string{facts.KindNetlist, facts.KindDatasheet, facts.KindBoard, facts.KindDrawing} {
		rows := mustTier(m, kind)
		if len(rows) == 0 {
			t.Errorf("tier %s projects no row on the fixture, so it proves nothing", kind)
		}
		for _, r := range rows {
			if kindOf[r.Relation] != kind {
				t.Errorf("%s is projected in tier %s, and the catalog files it under %q", r.Relation, kind, kindOf[r.Relation])
			}
		}
		union = append(union, rows...)
	}
	sortFacts(union)
	all := mustFacts(m)
	if len(union) != len(all) {
		t.Fatalf("the tiers project %d rows and Facts %d", len(union), len(all))
	}
	for i := range all {
		if all[i].Relation != union[i].Relation || all[i].Subject != union[i].Subject || all[i].Object != union[i].Object || all[i].Value != union[i].Value {
			t.Errorf("row %d: tiers %+v, Facts %+v", i, union[i], all[i])
		}
	}
}

// TestTheNetlistTierReadsNoGatedTier checks that a query over netlist relations reads neither the
// datasheet tier nor the board tier, so a Go rule reading a library member over them declares
// only what it reads (agni issue 739).
func TestTheNetlistTierReadsNoGatedTier(t *testing.T) {
	rec := check.NewRecordingModel(tierModel())
	mustTier(rec, facts.KindNetlist)
	if got := rec.Read(); slices.Contains(got, check.TierParam) || slices.Contains(got, check.TierBoard) {
		t.Errorf("projecting the netlist tier read %v", got)
	}
	rec.Reset()
	mustFacts(rec)
	if got := rec.Read(); !slices.Contains(got, check.TierParam) || !slices.Contains(got, check.TierBoard) {
		t.Errorf("the whole base read %v, want both gated tiers, so the check above can fail", got)
	}
}

// A tier's rows are copied once into a slice of the exact size, so the base keeps no regrown spare
// capacity (agni issue 2138).
func TestAModelTierIsSizedExactly(t *testing.T) {
	m := tierModel()
	for _, kind := range []string{facts.KindNetlist, facts.KindDatasheet, facts.KindBoard, facts.KindDrawing} {
		rows := mustTier(m, kind)
		if len(rows) < 2 {
			t.Fatalf("tier %s projects %d rows on the fixture, too few to regrow", kind, len(rows))
		}
		if cap(rows) != len(rows) {
			t.Errorf("tier %s returned %d rows in a slice of capacity %d, want exactly %d", kind, len(rows), cap(rows), len(rows))
		}
	}
}
