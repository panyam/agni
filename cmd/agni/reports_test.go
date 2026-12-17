package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// reportKeys is a report's findings as findingKeys writes a check's, sorted.
func reportKeys(r *webapi.Report) []string {
	var keys []string
	for _, f := range r.GetResults().GetFindings() {
		keys = append(keys, f.GetRule()+"|"+f.GetSubject().GetKind()+":"+f.GetSubject().GetRef()+"|"+f.GetSeverity())
	}
	slices.Sort(keys)
	return keys
}

// Two reports on one design against two packs are both kept, each with its own findings. Replacing
// the design's files marks both as run on earlier files, changing one pack marks only its report,
// and all of it is there after a restart (agni issue 1704). The report under the project's pack holds
// the findings agni check gives on the folder.
func TestReportsKeepEachRunAndSayWhatChanged(t *testing.T) {
	ctx := context.Background()
	store, uploads := t.TempDir(), t.TempDir()
	project := tutorialProject(t)
	srv := designServerReading(t, store, uploads, filepath.Join(project, "params"))
	pushProject(t, srv.URL, project)
	sets := webapiconnect.NewRuleSetServiceClient(http.DefaultClient, srv.URL)
	strict := func(pattern string) *webapi.RuleSet {
		return &webapi.RuleSet{Name: "rulesets/strict", Config: &webapi.RuleSetConfig{NamingNamespace: "strict",
			NamingRules: []*configpb.NamingRule{{Name: "no-pmic", Severity: "warning", Why: "a test convention", Allow: []string{pattern}}}}}
	}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "strict", RuleSet: strict("^CAN")}); err != nil {
		t.Fatal(err)
	}
	design := filepath.Join(project, "boards", "gw")
	if out, err := runDesigns(t, srv.URL, "push", design, "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}

	out, err := runReports(t, srv.URL, "create", "designs/gw", "--rule-set", "gateway", "--id", "under-gateway")
	if err != nil || !strings.Contains(out, "designs/gw/reports/under-gateway\tlexicons/gateway,modules/house,rulesets/gateway\t") || !strings.HasSuffix(strings.TrimSpace(out), "current") {
		t.Fatalf("reports create --rule-set gateway = %q, %v; want the report named, under the lexicon, the module and the rule set once, current", out, err)
	}
	// The push put gw in the project that checks under rulesets/gateway, so a report under strict
	// alone has to leave the project's out. The design still reads under its lexicon (agni issues
	// 2433, 2451, 2692).
	if out, err := runReports(t, srv.URL, "create", "gw", "--rule-set", "strict", "--ignore-default-rule-sets", "--id", "under-strict"); err != nil || !strings.Contains(out, "\tlexicons/gateway,modules/house,rulesets/strict\t") {
		t.Fatalf("reports create --rule-set strict --ignore-default-rule-sets = %q, %v; want it under the lexicon, the module and strict alone", out, err)
	}
	if out, err := runReports(t, srv.URL, "create", "gw", "--rule-set", "strict", "--id", "layered"); err != nil || !strings.Contains(out, "lexicons/gateway,modules/house,rulesets/gateway,rulesets/strict") {
		t.Fatalf("reports create --rule-set strict = %q, %v; want it under the lexicon, the module, the project's rulesets/gateway, then rulesets/strict", out, err)
	}

	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	list := func(designs webapiconnect.DesignServiceClient) map[string]*webapi.Report {
		t.Helper()
		resp, err := designs.ListReports(ctx, &webapi.ListReportsRequest{Parent: "designs/gw", View: webapi.ReportView_REPORT_VIEW_FULL})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]*webapi.Report{}
		for _, r := range resp.GetReports() {
			out[strings.TrimPrefix(r.GetName(), "designs/gw/reports/")] = r
		}
		return out
	}
	got := list(designs)
	gw, st, both := got["under-gateway"], got["under-strict"], got["layered"]
	if len(got) != 3 || gw == nil || st == nil || both == nil {
		t.Fatalf("reports = %v; want under-gateway, under-strict and layered", got)
	}
	// A later rule set's naming rules replace an earlier one's, and profiles accumulate, so the
	// layered report holds strict's naming rules and gateway's profiles.
	if !hasRulePrefix(reportKeys(both), "strict/no-pmic") || hasRulePrefix(reportKeys(both), "gateway/") || !hasRulePrefix(reportKeys(both), "gateway-profiles/") || len(both.GetRuleSetHashes()) != 2 {
		t.Errorf("the layered report = %d rule set hashes, findings %v; want strict's naming rules, gateway's profiles and both hashes", len(both.GetRuleSetHashes()), reportKeys(both))
	}
	if _, err := designs.DeleteReport(ctx, &webapi.DeleteReportRequest{Name: both.GetName()}); err != nil {
		t.Fatal(err)
	}
	delete(got, "layered")
	if local := findingKeys(t, "check", design); !slices.Equal(reportKeys(gw), local) {
		t.Errorf("the report under rulesets/gateway = %d findings, check on the folder = %d; want the same set\nonly in the report: %v\nonly on the folder: %v",
			len(reportKeys(gw)), len(local), minus(reportKeys(gw), local), minus(local, reportKeys(gw)))
	}
	if !hasRulePrefix(reportKeys(st), "strict/no-pmic") || hasRulePrefix(reportKeys(st), "gateway/") || hasRulePrefix(reportKeys(gw), "strict/") {
		t.Errorf("each report holds its own rule set's naming findings; got gateway %v, strict %v", reportKeys(gw), reportKeys(st))
	}
	for _, r := range got {
		if r.GetDesignChanged() || len(r.GetRuleSetsChanged()) > 0 || len(r.GetReadConfigChanged()) > 0 || len(r.GetModulesChanged()) > 0 || r.GetDesignHash() == "" || len(r.GetRuleSetHashes()) != 1 || len(readConfigRefs(r.GetReadConfig())) != 1 || len(r.GetModules()) != 1 {
			t.Errorf("%s = changed %v %v %v %v, hashes %q, read config %v, modules %v, rule set hashes %v; want current, with the versions it ran on", r.GetName(), r.GetDesignChanged(), r.GetReadConfigChanged(), r.GetModulesChanged(), r.GetRuleSetsChanged(), r.GetDesignHash(), r.GetReadConfig(), r.GetModules(), r.GetRuleSetHashes())
		}
	}

	if _, err := sets.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: strict("^(CAN|PMIC)"), UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}}); err != nil {
		t.Fatal(err)
	}
	got = list(designs)
	if !slices.Equal(got["under-strict"].GetRuleSetsChanged(), []string{"rulesets/strict"}) || len(got["under-gateway"].GetRuleSetsChanged()) != 0 || len(got["under-strict"].GetReadConfigChanged()) != 0 {
		t.Errorf("after rulesets/strict changed, rule_sets_changed = %v and %v, read_config_changed %v; want rulesets/strict on its report alone",
			got["under-strict"].GetRuleSetsChanged(), got["under-gateway"].GetRuleSetsChanged(), got["under-strict"].GetReadConfigChanged())
	}

	// A module the push kept from the project's lib folder changes through a committed draft, and
	// every report that loaded it says so (agni issue 2692).
	mods := webapiconnect.NewModuleServiceClient(http.DefaultClient, srv.URL)
	house, err := mods.GetModule(ctx, &webapi.GetModuleRequest{Name: "modules/house"})
	if err != nil {
		t.Fatal(err)
	}
	const draft = "modules/house/drafts/edit"
	edited := &webapi.ModuleConfig{Path: "house", Text: house.GetConfig().GetText() + "\nanother_rail(?n: net) :- net.rail(?n);\n"}
	if _, err := mods.UpdateModule(ctx, &webapi.UpdateModuleRequest{Module: &webapi.Module{Name: "modules/house", Config: edited}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}, Draft: draft}); err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewPackDraftServiceClient(http.DefaultClient, srv.URL).CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: draft}); err != nil {
		t.Fatal(err)
	}
	got = list(designs)
	for _, name := range []string{"under-strict", "under-gateway"} {
		if r := got[name]; !slices.Equal(r.GetModulesChanged(), []string{"modules/house"}) || len(r.GetReadConfigChanged()) != 0 {
			t.Errorf("after modules/house changed, %s has modules_changed %v and read_config_changed %v; want modules/house alone", name, r.GetModulesChanged(), r.GetReadConfigChanged())
		}
	}

	if out, err := runDesigns(t, srv.URL, "replace", "gw", "netlist", gatewayRevB); err != nil {
		t.Fatalf("designs replace: %v\n%s", err, out)
	}
	restarted := designServer(t, store, uploads)
	again := list(webapiconnect.NewDesignServiceClient(http.DefaultClient, restarted.URL))
	if len(again) != 2 {
		t.Fatalf("after a restart, reports = %v; want both", again)
	}
	for id, r := range again {
		if !r.GetDesignChanged() {
			t.Errorf("after the netlist was replaced, %s says it ran on the current files; want design_changed", id)
		}
		if len(r.GetResults().GetFindings()) == 0 {
			t.Errorf("after a restart, %s has no findings; want the run as kept", id)
		}
	}
	if out, err := runReports(t, restarted.URL, "list", "gw"); err != nil || strings.Count(out, "run on earlier design files") != 2 {
		t.Errorf("reports list after the change = %q, %v; want both marked as run on earlier design files", out, err)
	}
}

// A report naming a project applies the project's default rule sets first, and a rule set the
// request also names applies once (agni issues 1704, 2451).
func TestAReportAppliesItsProjectsDefaultRuleSets(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	project := tutorialProject(t)
	pushProject(t, srv.URL, project)
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	projects := webapiconnect.NewProjectServiceClient(http.DefaultClient, srv.URL)
	if _, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{ProjectId: "lab"}); err != nil {
		t.Fatal(err)
	}
	if out, err := runProjects(t, srv.URL, "add", "lab", "gw"); err != nil || !strings.HasPrefix(out, "projects/lab\tseries/") {
		t.Fatalf("projects add = %q, %v; want gw's series moved into projects/lab", out, err)
	}
	if out, err := runProjects(t, srv.URL, "rulesets", "lab", "gateway"); err != nil || !strings.Contains(out, "projects/lab\trulesets/gateway") {
		t.Fatalf("projects rulesets = %q, %v; want rulesets/gateway listed", out, err)
	}
	if out, err := runProjects(t, srv.URL, "get", "lab"); err != nil || !strings.Contains(out, "  series\tseries/") || !strings.Contains(out, "  rule set\trulesets/gateway\n") {
		t.Errorf("projects get = %q, %v; want gw's series and its default rule set", out, err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	resp, err := designs.CreateReport(ctx, &webapi.CreateReportRequest{Parent: "designs/gw", Project: "projects/lab", Report: &webapi.Report{RuleSets: []string{"rulesets/gateway"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r := resp; !slices.Equal(r.GetRuleSets(), []string{"rulesets/gateway"}) || r.GetProject() != "projects/lab" || !hasRulePrefix(reportKeys(r), "gateway/") {
		t.Errorf("report = rule sets %v, project %q, findings %v; want rulesets/gateway once, from projects/lab, its naming rules applied", r.GetRuleSets(), r.GetProject(), reportKeys(r))
	}
	for name, req := range map[string]*webapi.CreateReportRequest{
		"a mounted design":            {Parent: "designs/none"},
		"a missing rule set":          {Parent: "designs/gw", Report: &webapi.Report{RuleSets: []string{"rulesets/none"}}},
		"a bad rule set name":         {Parent: "designs/gw", Report: &webapi.Report{RuleSets: []string{"projects/lab"}}},
		"a lexicon named as rule set": {Parent: "designs/gw", Report: &webapi.Report{RuleSets: []string{"lexicons/gateway"}}},
	} {
		if _, err := designs.CreateReport(ctx, req); err == nil {
			t.Errorf("CreateReport with %s succeeded; want it refused", name)
		}
	}
	if _, err := designs.ListReports(ctx, &webapi.ListReportsRequest{Parent: "designs/gw", Filter: `project = "projects/lab"`}); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Errorf("ListReports with a filter = %v; want INVALID_ARGUMENT, as none is implemented", err)
	}
	if _, err := designs.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: "designs/gw"}); err != nil {
		t.Fatal(err)
	}
	if left, err := designs.ListReports(ctx, &webapi.ListReportsRequest{Parent: "designs/gw"}); err != nil || len(left.GetReports()) != 0 {
		t.Errorf("after DeleteDesign, reports = %v, %v; want none", left, err)
	}
}

// A listing leaves each report's run out and says how many findings it holds, and a get, or a
// listing that asks for the full view, sends the run (agni issue 1753).
func TestAReportListingLeavesTheRunOut(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(tutorialProject(t), "boards", "gw"), "--id", "gw", "--no-project", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	if out, err := runReports(t, srv.URL, "create", "designs/gw", "--id", "r"); err != nil {
		t.Fatalf("reports create: %v\n%s", err, out)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	full, err := designs.GetReport(ctx, &webapi.GetReportRequest{Name: "designs/gw/reports/r"})
	if err != nil {
		t.Fatal(err)
	}
	n := len(full.GetResults().GetFindings())
	if n == 0 || int(full.GetFindingCount()) != n || len(full.GetResults().GetVerdicts()) == 0 {
		t.Fatalf("GetReport = %d findings, count %d, %d verdicts; want the whole run, counted", n, full.GetFindingCount(), len(full.GetResults().GetVerdicts()))
	}
	list, err := designs.ListReports(ctx, &webapi.ListReportsRequest{Parent: "designs/gw"})
	if err != nil || len(list.GetReports()) != 1 {
		t.Fatalf("ListReports = %v, %v; want one report", list, err)
	}
	if r := list.GetReports()[0]; r.GetResults() != nil || int(r.GetFindingCount()) != n {
		t.Errorf("a listed report = results %v, count %d; want no results and the count %d", r.GetResults() != nil, r.GetFindingCount(), n)
	}
	basic, err := designs.GetReport(ctx, &webapi.GetReportRequest{Name: "designs/gw/reports/r", View: webapi.ReportView_REPORT_VIEW_BASIC})
	if err != nil || basic.GetResults() != nil || int(basic.GetFindingCount()) != n {
		t.Errorf("GetReport BASIC = results %v, count %d, %v; want no results and the count", basic.GetResults() != nil, basic.GetFindingCount(), err)
	}
	if out, err := runReports(t, srv.URL, "list", "gw"); err != nil || !strings.Contains(out, fmt.Sprintf("\t%d findings\t", n)) {
		t.Errorf("reports list = %q, %v; want the count %d", out, err, n)
	}
}

func runReports(t *testing.T, url string, args ...string) (string, error) {
	t.Helper()
	return runSub(t, reportsCmd(), url, args...)
}

func runProjects(t *testing.T, url string, args ...string) (string, error) {
	t.Helper()
	return runSub(t, projectsCmd(), url, args...)
}

// runSub runs one remote subcommand group with args and --remote url, returning what it printed.
func runSub(t *testing.T, cmd *cobra.Command, url string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append(args, "--remote", url))
	err := cmd.ExecuteContext(context.Background())
	return out.String(), err
}

// agni projects config sets the read config every design in a project reads under, and a report of
// one of its designs reads under it where the design's own names nothing. Clearing a field leaves the
// design's own (agni issues 2607, 2692).
func TestAReportReadsUnderItsProjectsReadConfig(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	project := tutorialProject(t)
	pushProject(t, srv.URL, project)
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	projects := webapiconnect.NewProjectServiceClient(http.DefaultClient, srv.URL)
	if _, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{ProjectId: "lab"}); err != nil {
		t.Fatal(err)
	}
	if out, err := runProjects(t, srv.URL, "add", "lab", "gw"); err != nil {
		t.Fatalf("projects add = %q, %v", out, err)
	}
	mappings := webapiconnect.NewBomMappingServiceClient(http.DefaultClient, srv.URL)
	if _, err := mappings.CreateBomMapping(ctx, &webapi.CreateBomMappingRequest{BomMappingId: "extra", BomMapping: &webapi.BomMapping{Title: "Extra",
		Mapping: &configpb.BomMapping{RefDesColumn: "Ref Des", MpnColumn: "Manufacturer PN"}}}); err != nil {
		t.Fatal(err)
	}
	if out, err := runProjects(t, srv.URL, "config", "lab", "--bom-mapping", "extra"); err != nil || !strings.Contains(out, "projects/lab\tbom mapping\tbomMappings/extra\n") {
		t.Fatalf("projects config --bom-mapping extra = %q, %v; want bomMappings/extra listed", out, err)
	}
	if out, err := runProjects(t, srv.URL, "get", "lab"); err != nil || !strings.Contains(out, "  bom mapping\tbomMappings/extra\n") {
		t.Errorf("projects get = %q, %v; want its BOM mapping", out, err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	report := func() []string {
		t.Helper()
		r, err := designs.CreateReport(ctx, &webapi.CreateReportRequest{Parent: "designs/gw"})
		if err != nil {
			t.Fatal(err)
		}
		return readConfigNames(r.GetReadConfig())
	}
	if got := report(); !slices.Equal(got, []string{"lexicons/gateway", "bomMappings/extra"}) {
		t.Errorf("a report's read config = %v; want gw's own lexicon and the project's BOM mapping", got)
	}
	if out, err := runProjects(t, srv.URL, "config", "lab", "--bom-mapping", ""); err != nil || strings.Contains(out, "bomMappings/extra") {
		t.Fatalf("clearing the project's BOM mapping = %q, %v; want it gone", out, err)
	}
	if got := report(); !slices.Equal(got, []string{"lexicons/gateway"}) {
		t.Errorf("a report's read config once the project names no BOM mapping = %v; want gw's own lexicon alone", got)
	}
}

// A snapshot of a stored design's entry, named by its path, reads the design by name, so a serve
// replica finds the parts ingest prepared for it (agni issue 2627). Another file of the design still
// reads by its path.
func TestIngestingADesignsEntryPathNamesTheDesign(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	project := tutorialProject(t)
	pushProject(t, srv.URL, project)
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	d, err := designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gw"})
	if err != nil || d.GetEntryUri() == "" {
		t.Fatalf("GetDesign(designs/gw) = %v, %v; want an entry", d, err)
	}
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.URL)
	got, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: d.GetEntryUri()}})
	if err != nil || got.GetDesign() != "designs/gw" || got.GetUri() != "" {
		t.Errorf("ingesting %s = design %q, uri %q, %v; want designs/gw and no uri", d.GetEntryUri(), got.GetDesign(), got.GetUri(), err)
	}
	// The board is another artifact of the design, beside the entry's in the design's view.
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gw"})
	if err != nil {
		t.Fatal(err)
	}
	board := ""
	for _, a := range arts.GetArtifacts() {
		for _, f := range a.GetFiles() {
			if strings.HasSuffix(f.GetPath(), ".kicad_pcb") {
				view := d.GetEntryUri()[:strings.LastIndex(d.GetEntryUri(), "/")]
				view = view[:strings.LastIndex(view, "/")]
				board = view + "/" + path.Base(a.GetName()) + "/" + f.GetPath()
			}
		}
	}
	if board == "" {
		t.Fatalf("designs/gw holds no board among %v", arts.GetArtifacts())
	}
	got, err = snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: board}})
	if err != nil || got.GetDesign() != "" || got.GetUri() != board {
		t.Errorf("ingesting the design's board %s = design %q, uri %q, %v; want it read by its path", board, got.GetDesign(), got.GetUri(), err)
	}
}
