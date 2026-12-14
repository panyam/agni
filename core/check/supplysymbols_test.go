package check

import (
	"testing"

	"github.com/panyam/agni/core/param"
)

// The rail rules declare SupplySymbols, and RecommendedOperatingLimits and SupplyAbsMaxLimits match
// supplySymbols. The two must name the same set, or a run asks for a symbol the rules never read, or
// a seeded part reads as needs-data (agni issue 1207).
func TestSupplySymbolsCoverTheAliasSet(t *testing.T) {
	declared := map[string]bool{}
	for _, s := range SupplySymbols() {
		n := param.SymbolKey(s)
		if declared[n] {
			t.Errorf("%q is declared twice after normalization (%q)", s, n)
		}
		declared[n] = true
	}
	matched := map[string]bool{}
	for sym := range supplySymbols {
		matched[param.SymbolKey(sym)] = true
		if !declared[param.SymbolKey(sym)] {
			t.Errorf("the supply extractors match %q but SupplySymbols does not declare it", sym)
		}
	}
	for _, s := range SupplySymbols() {
		if !matched[param.SymbolKey(s)] {
			t.Errorf("SupplySymbols declares %q, which no supply extractor matches", s)
		}
	}
	if len(declared) != len(matched) || len(declared) == 0 {
		t.Errorf("declared %d symbols and the extractors match %d", len(declared), len(matched))
	}
}
