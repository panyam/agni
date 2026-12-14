package builtin

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
)

// A model is shared by the requests that read one design at once, as a check and a report do, so no
// rule may reorder or edit the nets and components it reads (agni issue 2325). One that sorts the
// model's own slice gives every rule after it, in any request, a different order to read.
func TestNoRuleReordersTheModelsNetsOrComponents(t *testing.T) {
	d := masqueradeDesign()
	slices.Reverse(d.Nets)
	slices.Reverse(d.Components)
	m := check.NewModel(d)
	netNames := func() []string {
		var out []string
		for _, n := range m.Nets() {
			out = append(out, n.GetName())
		}
		return out
	}
	refs := func() []string {
		var out []string
		for _, c := range m.Components() {
			out = append(out, c.GetRefDes())
		}
		return out
	}
	nets, comps := netNames(), refs()
	if slices.IsSorted(nets) || len(nets) < 3 {
		t.Fatalf("the design's nets %v are already in name order, so a sort would go unseen", nets)
	}
	ran := 0
	for _, r := range check.DefaultCatalog().Rules() {
		if ok, _ := check.Available(r, m); !ok {
			continue
		}
		ran++
		r.Findings(context.Background(), m)
		if got := netNames(); !slices.Equal(got, nets) {
			t.Errorf("%s reordered the model's nets: %v, was %v", r.Name, got, nets)
			nets = got
		}
		if got := refs(); !slices.Equal(got, comps) {
			t.Errorf("%s reordered the model's components: %v, was %v", r.Name, got, comps)
			comps = got
		}
	}
	if ran < 10 {
		t.Fatalf("only %d rules ran on the design, so this guards little", ran)
	}
}

