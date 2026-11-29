package main

import (
	"os"
	"regexp"
	"testing"

	"gopkg.in/yaml.v3"
)

// demoShots is testdata/verdict-audit/demo-shots.yaml, the shot list for the demo videos (agni
// issue 1933).
type demoShots struct {
	Videos []struct {
		Name     string   `yaml:"name"`
		Board    string   `yaml:"board"`
		Journeys []string `yaml:"journeys"`
		Verdicts []struct {
			ID      string `yaml:"id"`
			Outcome string `yaml:"outcome"`
			Shows   string `yaml:"shows"`
		} `yaml:"verdicts"`
	} `yaml:"videos"`
}

// TestDemoShotsAreAudited holds every verdict a demo video shows to a row of its board's verdict
// audit. The row has to name no bug and give the outcome the shot list gives. TestVerdictAudit holds
// agni's verdict to that row, so between them a video shows only verdicts someone has checked. A
// journey has to be one web/browser/journeys.ts defines.
func TestDemoShotsAreAudited(t *testing.T) {
	b, err := os.ReadFile("testdata/verdict-audit/demo-shots.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var shots demoShots
	if err := yaml.Unmarshal(b, &shots); err != nil {
		t.Fatal(err)
	}
	journeys, err := os.ReadFile("../../web/browser/journeys.ts")
	if err != nil {
		t.Fatal(err)
	}
	audits := map[string]map[string]auditRow{}
	for _, ab := range auditBoards {
		rows, err := readAudit(ab.file)
		if err != nil {
			t.Fatal(err)
		}
		audits[ab.name] = map[string]auditRow{}
		for _, r := range rows {
			audits[ab.name][r.id] = r
		}
	}
	shown := 0
	for _, v := range shots.Videos {
		audit, ok := audits[v.Board]
		if !ok {
			t.Errorf("video %s: board %q has no verdict audit", v.Name, v.Board)
			continue
		}
		if len(v.Verdicts) == 0 && len(v.Journeys) == 0 {
			t.Errorf("video %s shows no verdict and plays no journey", v.Name)
		}
		for _, j := range v.Journeys {
			if !regexp.MustCompile(`\bname: "` + regexp.QuoteMeta(j) + `",`).Match(journeys) {
				t.Errorf("video %s: web/browser/journeys.ts defines no journey %q", v.Name, j)
			}
		}
		for _, s := range v.Verdicts {
			shown++
			r, ok := audit[s.ID]
			switch {
			case !ok:
				t.Errorf("video %s shows %s, which the %s audit has no row for", v.Name, s.ID, v.Board)
			case r.bug != "":
				t.Errorf("video %s shows %s, and its audit row names bug %s", v.Name, s.ID, r.bug)
			case r.want != s.Outcome:
				t.Errorf("video %s shows %s as %s, and the audit says %s", v.Name, s.ID, s.Outcome, r.want)
			}
			if s.Shows == "" {
				t.Errorf("video %s: %s says nothing about what the viewer sees", v.Name, s.ID)
			}
		}
	}
	if shown < 10 {
		t.Fatalf("the shot list shows %d verdicts, want at least 10", shown)
	}
}
