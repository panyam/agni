package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

func runConfig(t *testing.T, url string, args ...string) (string, error) {
	t.Helper()
	return runKept(t, configCmd(), url, args...)
}

// appendFile adds text to the file at rel under dir, making it when it is missing.
func appendFile(t *testing.T, dir, rel, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) // #nosec G304 -- a test's own temp folder
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// agni config push writes each section of a project.yaml into its own resource, named after the
// project, and a second push of the same file changes nothing (agni issues 2677, 2678).
func TestConfigPushWritesEachSectionIntoItsResource(t *testing.T) {
	ctx := context.Background()
	project := tutorialProject(t)
	appendFile(t, project, "project.yaml", "\nbom_mapping:\n  ref_des_column: Ref\n  mpn_column: MPN\n"+
		"approved_parts:\n  - part_number: P-100\n    sources:\n      - {mpn: TCAN1042, manufacturer: TI}\n"+
		"symbols: [symbols]\n")
	appendFile(t, project, "symbols/power.kicad_sym", "(kicad_symbol_lib (version 20211014))\n")
	srv := designServerReading(t, t.TempDir(), t.TempDir(), filepath.Join(project, "params"))

	out, err := runConfig(t, srv.URL, "push", project)
	if err != nil {
		t.Fatalf("config push: %v\n%s", err, out)
	}
	for _, want := range []string{
		"symbol pack\tsymbolPacks/gateway\tkept, 1 symbols",
		"lexicon\tlexicons/gateway\tcreated",
		"BOM mapping\tbomMappings/gateway\tcreated",
		"part list\tpartLists/gateway\tcreated",
		"module\tmodules/house\tcreated",
		"rule set\trulesets/gateway\tkept",
	} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("config push printed\n%s\nwant a line %q", out, want)
		}
	}
	lexicons := webapiconnect.NewLexiconServiceClient(http.DefaultClient, srv.URL)
	lex, err := lexicons.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: "lexicons/gateway"})
	if err != nil || len(lex.GetLexicon().GetNet().GetRail().GetPatterns()) != 1 {
		t.Errorf("lexicons/gateway = %v, %v; want the project's one rail pattern", lex, err)
	}
	m, err := webapiconnect.NewBomMappingServiceClient(http.DefaultClient, srv.URL).GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: "bomMappings/gateway"})
	if err != nil || m.GetMapping().GetMpnColumn() != "MPN" {
		t.Errorf("bomMappings/gateway = %v, %v; want mpn_column MPN", m, err)
	}
	parts, err := webapiconnect.NewPartListServiceClient(http.DefaultClient, srv.URL).ListApprovedParts(ctx, &webapi.ListApprovedPartsRequest{Parent: "partLists/gateway"})
	if err != nil || len(parts.GetApprovedParts()) != 1 || parts.GetApprovedParts()[0].GetPart().GetPartNumber() != "P-100" {
		t.Errorf("partLists/gateway's parts = %v, %v; want P-100 alone", parts, err)
	}

	again, err := runConfig(t, srv.URL, "push", project)
	if err != nil {
		t.Fatalf("config push again: %v\n%s", err, again)
	}
	for _, want := range []string{"lexicons/gateway\tunchanged", "bomMappings/gateway\tunchanged", "partLists/gateway\tunchanged", "modules/house\tunchanged"} {
		if !strings.Contains(again, want+"\n") {
			t.Errorf("a second push of the same file printed\n%s\nwant %q", again, want)
		}
	}

	b, err := os.ReadFile(filepath.Join(project, "project.yaml")) // #nosec G304 -- the test's copy
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "project.yaml"), []byte(strings.Replace(string(b), `patterns: ["_[0-9]+V[0-9]$"]`, `patterns: ["_[0-9]+V[0-9]$", "^VBAT$"]`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := runConfig(t, srv.URL, "push", project); err != nil || !strings.Contains(out, "lexicon\tlexicons/gateway\tupdated\n") {
		t.Fatalf("config push after a lexicon change = %q, %v; want lexicons/gateway updated", out, err)
	}
	if lex, err := lexicons.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: "lexicons/gateway"}); err != nil || len(lex.GetLexicon().GetNet().GetRail().GetPatterns()) != 2 {
		t.Errorf("lexicons/gateway after the update = %v, %v; want both rail patterns", lex, err)
	}
}

// agni projects config and agni designs config set the references a read and a check use, change
// only the fields given, and clear one given empty (agni issue 2678).
func TestProjectsAndDesignsConfigSetEachFieldGiven(t *testing.T) {
	srv := designServerReading(t, t.TempDir(), t.TempDir(), t.TempDir())
	if out, err := runProjects(t, srv.URL, "create", "lab"); err != nil {
		t.Fatalf("projects create: %v\n%s", err, out)
	}
	out, err := runProjects(t, srv.URL, "config", "lab", "--lexicon", "gateway", "--symbol-pack", "a,b", "--rule-set", "gateway")
	want := "projects/lab\tlexicon\tlexicons/gateway\nprojects/lab\tsymbol pack\tsymbolPacks/a\nprojects/lab\tsymbol pack\tsymbolPacks/b\nprojects/lab\trule set\trulesets/gateway\n"
	if err != nil || out != want {
		t.Fatalf("projects config = %q, %v; want\n%s", out, err, want)
	}
	if out, err := runProjects(t, srv.URL, "config", "lab", "--bom-mapping", "team", "--symbol-pack="); err != nil || out != "projects/lab\tlexicon\tlexicons/gateway\nprojects/lab\tbom mapping\tbomMappings/team\nprojects/lab\trule set\trulesets/gateway\n" {
		t.Errorf("projects config adding a mapping and clearing the packs = %q, %v; want the lexicon and rule set kept", out, err)
	}
	if out, err := runProjects(t, srv.URL, "config", "lab", "--lexicon", "rulesets/x"); err == nil {
		t.Errorf("projects config with a rule set as the lexicon = %q; want it refused", out)
	}

	if out, err := runDesigns(t, srv.URL, "create", "d1"); err != nil {
		t.Fatalf("designs create: %v\n%s", err, out)
	}
	if out, err := runDesigns(t, srv.URL, "config", "d1", "--part-list", "approved"); err != nil || out != "designs/d1\tpart list\tpartLists/approved\n" {
		t.Errorf("designs config --part-list = %q, %v; want the part list", out, err)
	}
	if out, err := runDesigns(t, srv.URL, "config", "d1", "--part-list="); err != nil || out != "" {
		t.Errorf("designs config --part-list= = %q, %v; want nothing left", out, err)
	}
}
