package report

import (
	"bytes"
	"strings"
	"testing"
)

// A run that left a datasheet service out says which on the page, since the reader opens the report
// long after the CLI's stderr is gone, and the same run with nothing left out says nothing (agni
// issue 2536).
func TestAReportNamesTheDatasheetServicesARunLeftOut(t *testing.T) {
	if got := DatasheetsNote(nil); got != "" {
		t.Errorf("DatasheetsNote(nil) = %q; want nothing (the control)", got)
	}
	note := DatasheetsNote([]string{"file://./params", "mount://m/sheets"})
	for _, want := range []string{"file://./params", "mount://m/sheets", "no datasheet facts"} {
		if !strings.Contains(note, want) {
			t.Errorf("DatasheetsNote = %q; want it to say %q", note, want)
		}
	}
	var page, list bytes.Buffer
	if err := HTML(&page, Report{Design: "d", DatasheetsNote: note}); err != nil {
		t.Fatal(err)
	}
	if err := ChecklistHTML(&list, Checklist{Design: "d", DatasheetsNote: note}); err != nil {
		t.Fatal(err)
	}
	for name, html := range map[string]string{"report": page.String(), "checklist": list.String()} {
		if !strings.Contains(html, "file://./params") {
			t.Errorf("the %s page leaves the note out", name)
		}
	}
	page.Reset()
	if err := HTML(&page, Report{Design: "d"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page.String(), "no datasheet facts") {
		t.Error("a page with no left-out service still carries the note")
	}
}
