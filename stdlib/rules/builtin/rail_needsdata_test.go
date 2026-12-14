package builtin

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/review"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// The rail rules declare the supply alias set, so a review item bound to one reads needs-data when
// nothing on the design states a supply value (agni issue 1207). Before, a part with no spec made
// the item computed-n/a ("no subject"), though the part has a supply pin. A spec with no supply row
// made it inconclusive. Neither said a datasheet value was what the check lacked.
func TestRailItemsNeedDataWhenNoPartStatesASupplyValue(t *testing.T) {
	man := review.Manifest{Name: "t", Areas: []review.Area{{Name: "A", Items: []review.Item{
		{ID: "abs", Title: "abs max", Binding: review.Binding{Rule: "supply-exceeds-abs-max"}},
		{ID: "rec", Title: "recommended", Binding: review.Binding{Rule: "rail-nominal-out-of-recommended"}},
	}}}}
	run := func(set param.ParamSet) map[string]review.Outcome {
		m := check.NewModel(supplyDesign("+3V3", false, "ACME-33"), check.WithParamProvider(set))
		rep, err := review.Run(context.Background(), review.RunParams{Model: m, Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]review.Outcome{}
		for _, it := range rep.Areas[0].Items {
			got[it.Item.ID] = it.Outcome
		}
		return got
	}

	for name, set := range map[string]param.ParamSet{
		"no spec":            {},
		"spec without a row": {"ACME-33": {Mpn: "ACME-33", Parameters: []*parampb.Parameter{{Symbol: "IQ"}}}},
	} {
		got := run(set)
		if len(got) != 2 {
			t.Fatalf("%s: %d items, want 2", name, len(got))
		}
		for id, o := range got {
			if o != review.NeedsData {
				t.Errorf("%s, %s: got %s, want needs-data", name, id, o)
			}
		}
	}

	// A seeded recommended range in range passes the recommended item.
	if got := run(param.ParamSet{"ACME-33": ldoRecommendedSpec("ACME-33", 3.0, 3.6)})["rec"]; got != review.Pass {
		t.Errorf("recommended item with VDD 3.0..3.6 seeded on +3V3: got %s, want pass", got)
	}
}

// resolvingSet is a seeded folder whose shared corpus also says how it answered each part, as a
// resolving PartSpecService does.
type resolvingSet struct {
	param.ParamSet
	res map[string]*parampb.Resolution // by MPN
}

func (r resolvingSet) Resolution(mpn, symbol, _ string) *parampb.Resolution { return r.res[mpn] }

// twoLDODesign puts U1 (ACME-33) and U2 (AMS1117) on +3V3, with R1 beside them, and J1, a connector
// whose library types its pin power_in. R1 and J1 have MPNs and no specs.
func twoLDODesign(dnp ...string) *ir.Design {
	d := supplyDesign("+3V3", false, "ACME-33")
	u2 := proto.Clone(d.Components[0]).(*ir.Component)
	u2.RefDes, u2.Mpn = "U2", "AMS1117"
	d.Components = append(d.Components, u2, &ir.Component{
		RefDes: "R1", Mpn: "RC0603", Attributes: map[string]string{}, Prov: &ir.Provenance{SourceFile: "t"},
	})
	j1 := proto.Clone(d.Components[0]).(*ir.Component)
	j1.RefDes, j1.Mpn = "J1", "CONN-2"
	d.Components = append(d.Components, j1)
	d.Nets[0].Connections = append(d.Nets[0].Connections,
		&ir.Connection{ComponentRef: "U2", PinRef: "1"}, &ir.Connection{ComponentRef: "J1", PinRef: "1"})
	for _, c := range d.Components {
		if slices.Contains(dnp, c.RefDes) {
			c.Attributes = map[string]string{"dnp": "yes"}
		}
	}
	return d
}

// U1 is judged and passes. U2 has no datasheet value, so the item still passes and names U2 as what
// it could not judge, with the document a person should open. R1 has no supply pin, and J1 is a
// connector, which draws no supply, so neither is named (agni issue 1207).
func TestARailItemNamesThePartsItCouldNotJudge(t *testing.T) {
	provider := resolvingSet{
		ParamSet: param.ParamSet{"ACME-33": ldoRecommendedSpec("ACME-33", 3.0, 3.6)},
		res: map[string]*parampb.Resolution{"AMS1117": {
			Mpn: "AMS1117", Source: parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, Document: "datasheets://ams1117.pdf",
		}},
	}
	man := review.Manifest{Name: "t", Areas: []review.Area{{Name: "A", Items: []review.Item{
		{ID: "rec", Title: "recommended", Binding: review.Binding{Rule: "rail-nominal-out-of-recommended"}},
	}}}}
	run := func(d *ir.Design) review.ItemResult {
		m := check.NewModel(d, check.WithParamProvider(provider))
		rep, err := review.Run(context.Background(), review.RunParams{Model: m, Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"})
		if err != nil {
			t.Fatal(err)
		}
		return rep.Areas[0].Items[0]
	}

	got := run(twoLDODesign())
	if got.Outcome != review.Pass {
		t.Fatalf("outcome = %s (%s), want pass from U1", got.Outcome, got.Note)
	}
	want := []check.UnmetDependency{{
		MPN: "AMS1117", Symbol: strings.Join(check.SupplySymbols(), "/"), SpecAbsent: true,
		Source: parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, Document: "datasheets://ams1117.pdf",
	}}
	if !reflect.DeepEqual(got.Unmet, want) {
		t.Errorf("unmet = %+v\nwant %+v", got.Unmet, want)
	}

	// A part that will not be assembled needs no datasheet value.
	if got := run(twoLDODesign("U2")); got.Outcome != review.Pass || len(got.Unmet) != 0 {
		t.Errorf("U2 do-not-populate: got %s with unmet %+v, want pass with none", got.Outcome, got.Unmet)
	}
}
