package main

import (
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/encoding/protojson"
)

// creditNotes checks the file and returns, for each pass that names a part in its proof, whether
// its witness carries the fitted note.
func creditNotes(t *testing.T, file string) (passes, noted int) {
	t.Helper()
	var resp webapi.CheckDesignResponse
	if err := protojson.Unmarshal([]byte(runCheck(t, "--verdicts", "--format", "json", file)), &resp); err != nil {
		t.Fatal(err)
	}
	for _, v := range resp.GetVerdicts() {
		if !strings.HasSuffix(v.GetOutcome().String(), "PASS") {
			continue
		}
		credits := false
		for _, c := range v.GetContext() {
			credits = credits || c.GetSubject().GetKind() == "component"
		}
		if !credits {
			continue
		}
		passes++
		for _, term := range v.GetWitness().GetTerms() {
			if term.GetLabel() == "fitted" && strings.Contains(term.GetValue(), "no do-not-populate flag") {
				noted++
			}
		}
	}
	return passes, noted
}

// TestAnEDIFCreditPassNotesAnAssumedFit is agni issue 1944. EDIF carries no do-not-populate flag,
// so a pass that credits a load capacitor says it assumes the capacitor is fitted. A KiCad schematic
// carries the flag, so its credit passes say nothing of the kind. Both stay passes.
func TestAnEDIFCreditPassNotesAnAssumedFit(t *testing.T) {
	freshWorkspace(t)
	passes, noted := creditNotes(t, "testdata/conformance/crystal.passes.edn")
	if passes < 2 || noted < 2 {
		t.Errorf("EDIF crystal: %d credit passes, %d noted; want at least 2 of each", passes, noted)
	}
	passes, noted = creditNotes(t, "testdata/conformance/reach.passes.kicad_sch")
	if passes < 1 {
		t.Fatalf("KiCad reach: %d credit passes, want at least 1", passes)
	}
	if noted != 0 {
		t.Errorf("KiCad reach: %d of %d credit passes carry the fitted note, want none", noted, passes)
	}
}
