package datalog

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/readers/formats"
)

// On the fixture, U1's own number differs from its cell's and fails. U2 takes the cell's and U3
// states it in lower case, so both pass. Every part has both numbers, so all three are considered
// (agni issue 2584).
func TestSymbolPartMismatchFlagsTheSwappedPartAlone(t *testing.T) {
	d, err := (&formats.Loader{}).ReadDesign("../../../readers/edif/testdata/symbol-left-behind.eds")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]check.Outcome{}
	for _, v := range symbolPartMismatch.Eval(context.Background(), check.NewModel(d)) {
		got[check.EntityRef(v.Subjects[0])] = v.Outcome
	}
	wantOutcomes(t, got, map[string]check.Outcome{"U1": check.Fail, "U2": check.Pass, "U3": check.Pass})
}
