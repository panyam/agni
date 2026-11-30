package builtin

import (
	"slices"
	"sort"
	"testing"

	"github.com/panyam/agni/core/check"
)

// fittedRecorder records whether a rule asked Model.IsFitted.
type fittedRecorder struct {
	check.Model
	asked bool
}

func (f *fittedRecorder) IsFitted(refDes string) bool {
	f.asked = true
	return f.Model.IsFitted(refDes)
}

// TestARuleThatAsksIsFittedReadsDNP holds every built-in rule that asks Model.IsFitted to declare
// component.dnp in its Reads (agni issue 1944). The run notes a credit pass as assuming a part is
// fitted on a read with no do-not-populate flag, and it finds those rules by that declaration, so a
// rule that credits parts without it would pass silently on such a read.
//
// One-directional, like TestReadsAreDeclared, since a rule that returns early on this fixture never
// reaches IsFitted. The count guard holds the fixture to reaching enough rules to mean something.
func TestARuleThatAsksIsFittedReadsDNP(t *testing.T) {
	var asked []string
	for _, r := range rules {
		rec := &fittedRecorder{Model: auditModel()}
		check.RunBackground(rec, []*check.Rule{r})
		if !rec.asked {
			continue
		}
		asked = append(asked, r.Name)
		if !slices.Contains(r.Reads, "component.dnp") {
			t.Errorf("%s asks Model.IsFitted but does not read component.dnp", r.Name)
		}
	}
	sort.Strings(asked)
	if len(asked) < 5 {
		t.Fatalf("only %d rules asked IsFitted on the audit fixture, want at least 5: %v", len(asked), asked)
	}
	t.Logf("rules that ask IsFitted: %v", asked)
}
