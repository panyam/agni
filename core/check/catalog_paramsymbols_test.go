package check

import (
	"reflect"
	"testing"
)

// A symbol two rules declare, in two spellings, is asked for once, in the first rule's spelling.
func TestCatalogParamSymbolsOncePerKey(t *testing.T) {
	noop := func(r *Rule) *Rule { r.Severity, r.Summary = "info", "s"; return r }
	c := CatalogWith(NewSource("t", []*Rule{
		noop(&Rule{Name: "a", ParamSymbols: []string{"VIN", "VCC"}}),
		noop(&Rule{Name: "b", ParamSymbols: []string{"V_IN", "IOUT"}}),
		noop(&Rule{Name: "c"}),
	}))
	got := c.ParamSymbols()
	if want := []string{"VIN", "VCC", "IOUT"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ParamSymbols = %v, want %v", got, want)
	}
}
