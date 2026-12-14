package main

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/core/review"
)

// The walkthrough's three steps say what they narrate: derive finds VIN rows it cannot compare, the
// check is blocked naming LM1117's datasheet, and the confirmed row makes it fail at 16 V.
func TestTheWalkthroughSaysWhatItNarrates(t *testing.T) {
	rows, err := derivedRows()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || !strings.HasPrefix(rows[1], "VIN") || !strings.HasSuffix(rows[1], "comparable unattended: false") {
		t.Errorf("derived rows = %q, want three with the recommended VIN not comparable", rows)
	}
	blocked, err := reviewRail(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Outcome == review.Pass || blocked.Outcome == review.Fail ||
		!strings.Contains(itemLines(blocked), "unmet:   LM1117 needs VIN/VCC/VDD/VDDA/VBAT/VSUP/V+/IOVDD (NEEDS_PERSON), open "+lm1117Doc) {
		t.Errorf("blocked step printed:\n%s", itemLines(blocked))
	}
	offered, err := proposals()
	if err != nil {
		t.Fatal(err)
	}
	if len(offered) != 2 || !strings.Contains(offered[1], `RECOMMENDED_OPERATING max 15 V, page 4, p4.t2 row 2 column 2, quoting "15"`) {
		t.Errorf("propose step printed %q", offered)
	}
	judged, err := reviewRail(fstest.MapFS{"lm1117.textproto": {Data: []byte(confirmedLM1117)}})
	if err != nil {
		t.Fatal(err)
	}
	if judged.Outcome != review.Fail || !strings.Contains(itemLines(judged), "exceeds recommended maximum 15V") {
		t.Errorf("confirmed step printed:\n%s", itemLines(judged))
	}
}
