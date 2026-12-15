package review

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
)

// A markdown report names the parts an item's rules lacked a value for on a fail and a pass too, as
// the review table and the viewer do, since a rule that skipped an unseeded part says nothing of it
// otherwise (agni issue 2507).
func TestDetailNamesUnmetPartsOnAPassAndAFail(t *testing.T) {
	unmet := []check.UnmetDependency{{MPN: "GRM155R61H104KE14D", Symbol: "VDC/VR/VRATED/WV", SpecAbsent: true}}
	fail := ItemResult{Outcome: Fail, Unmet: unmet, Findings: []check.Finding{{Rule: "cap-voltage", Subject: check.Entity{Kind: check.KindComponent, Ref: "C7"}, Message: "rated 6.3V below 10V"}}}
	pass := ItemResult{Outcome: Pass, Unmet: unmet}
	pass.Item.Note = "derated 50%"
	for name, it := range map[string]ItemResult{"fail": fail, "pass": pass} {
		if got := detail(it); !strings.Contains(got, "seed VDC/VR/VRATED/WV on GRM155R61H104KE14D") {
			t.Errorf("%s detail = %q; want the unmet part named", name, got)
		}
	}
	if got := detail(fail); !strings.HasPrefix(got, "cap-voltage: ") {
		t.Errorf("fail detail = %q; want its findings first", got)
	}
	if got := detail(pass); !strings.HasPrefix(got, "derated 50%") {
		t.Errorf("pass detail = %q; want the item's note first", got)
	}
	if got := detail(ItemResult{Outcome: Pass}); got != "" {
		t.Errorf("a pass with nothing unmet = %q; want empty", got)
	}
}
