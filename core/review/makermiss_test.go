package review

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
)

// A needs-data cell names the cause when a part's maker matches no entry (agni issue 2551), and
// keeps "no spec" when the datasheets lack the part number.
func TestANeedsDataCellNamesAMakerMiss(t *testing.T) {
	got := unmetSummary([]check.UnmetDependency{
		{MPN: "AC1234-X", Symbol: "PPM", SpecAbsent: true, PartMaker: "Acme Semi", DatasheetMakers: []string{"Acme Semiconductor"}},
		{MPN: "ZZ9", Symbol: "PPM", SpecAbsent: true},
	})
	want := "seed PPM on AC1234-X (no entry from this part's maker, Acme Semi; the datasheets have Acme Semiconductor), PPM on ZZ9 (no spec)"
	if got != want {
		t.Errorf("unmetSummary = %q\nwant            %q", got, want)
	}
	if strings.Count(got, "no spec") != 1 {
		t.Errorf("%q says no spec %d times; want once, for ZZ9", got, strings.Count(got, "no spec"))
	}
}
