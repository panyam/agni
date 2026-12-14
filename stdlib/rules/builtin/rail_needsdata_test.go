package builtin

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/review"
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
