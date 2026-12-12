package main

import (
	"regexp"
	"strings"
	"testing"
)

func runSeries(t *testing.T, url string, args ...string) (string, error) {
	t.Helper()
	return runSub(t, seriesCmd(), url, args...)
}

// A person makes a project and series by title, finds them again by title, and is told which
// records a title names when it names two (agni issue 2432).
func TestTheSeriesCommandTakesNamesIDsAndTitles(t *testing.T) {
	url := storeServer(t, t.TempDir()).URL
	out, err := runProjects(t, url, "create", "--title", "MotherBoard")
	project := strings.TrimSpace(out)
	if err != nil || !regexp.MustCompile(`^projects/p[a-z2-7]{7}$`).MatchString(project) {
		t.Fatalf("projects create with no id = %q, %v; want an assigned name", out, err)
	}
	out, err = runSeries(t, url, "create", "--title", "DV0", "--project", "MotherBoard")
	if err != nil || !strings.Contains(out, "\"DV0\"\t"+project+"\t@0") {
		t.Fatalf("series create by the project's title = %q, %v; want DV0 in %s", out, err, project)
	}
	dv0 := strings.Fields(out)[0]
	if out, err := runSeries(t, url, "rename", "DV0", "DV0 EVT"); err != nil || !strings.HasPrefix(out, dv0+"\t\"DV0 EVT\"") {
		t.Errorf("series rename by title = %q, %v; want %s titled DV0 EVT", out, err, dv0)
	}
	if out, err := runSeries(t, url, "get", strings.TrimPrefix(dv0, "series/")); err != nil || !strings.HasPrefix(out, dv0) {
		t.Errorf("series get by id = %q, %v", out, err)
	}
	if _, err := runSeries(t, url, "create", "--title", "DV0 EVT", "--project", project); err != nil {
		t.Fatal(err)
	}
	if _, err := runSeries(t, url, "get", "DV0 EVT"); err == nil || !strings.Contains(err.Error(), "names 2 of them") || !strings.Contains(err.Error(), dv0) {
		t.Errorf("series get by a title two series hold = %v; want a refusal naming both", err)
	}
	if out, err := runSeries(t, url, "list", "--project", "MotherBoard"); err != nil || strings.Count(out, "\n") != 2 {
		t.Errorf("series list --project = %q, %v; want both series", out, err)
	}
	if _, err := runSeries(t, url, "archive", dv0); err != nil {
		t.Fatal(err)
	}
	if out, _ := runSeries(t, url, "list"); strings.Contains(out, dv0) {
		t.Errorf("series list after archiving %s = %q; want it left out", dv0, out)
	}
	if out, _ := runSeries(t, url, "list", "--archived"); !strings.Contains(out, dv0+"\t") || !strings.Contains(out, "archived") {
		t.Errorf("series list --archived = %q; want %s marked archived", out, dv0)
	}
	if _, err := runSeries(t, url, "rm", dv0); err != nil {
		t.Errorf("series rm of an empty series = %v", err)
	}
	if out, err := runProjects(t, url, "get", "MotherBoard"); err != nil || !strings.HasPrefix(out, project) {
		t.Errorf("projects get by title = %q, %v", out, err)
	}
	if _, err := runSeries(t, url, "get", "no such"); err == nil || !strings.Contains(err.Error(), "no series has that name, id or title") {
		t.Errorf("series get of a title nothing holds = %v", err)
	}
}
