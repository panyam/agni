package main

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/service"
)

// Freezing a revision keeps its ship report and pins the lexicon it reads under. A frozen revision
// takes no artifact write. A later rule change reaches it, and GetShipDelta names the new findings
// and the rule set that brought them. Its next revision follows the lexicon's latest version again
// (agni issues 2434, 2692).
func TestAFrozenRevisionKeepsItsShipReportAndFollowsItsRules(t *testing.T) {
	ctx := context.Background()
	store, uploads := t.TempDir(), t.TempDir()
	srv := designServer(t, store, uploads)
	project := tutorialProject(t)
	pushProject(t, srv.URL, project)
	sets := webapiconnect.NewRuleSetServiceClient(http.DefaultClient, srv.URL)
	lexicons := webapiconnect.NewLexiconServiceClient(http.DefaultClient, srv.URL)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	strict := func(pattern string) *webapi.RuleSet {
		return &webapi.RuleSet{Name: "rulesets/strict", Config: &webapi.RuleSetConfig{NamingNamespace: "strict",
			NamingRules: []*configpb.NamingRule{{Name: "no-pmic", Severity: "warning", Why: "a test convention", Allow: []string{pattern}}}}}
	}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "strict", RuleSet: strict("^(CAN|PMIC|VDD|GND|SPI|I2C|USB|LED|DSUB)")}); err != nil {
		t.Fatal(err)
	}
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	lex, err := lexicons.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: "lexicons/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	pinned := "lexicons/gateway@" + service.PackVersion(lex.GetHash())

	if _, err := designs.GetShipDelta(ctx, &webapi.GetShipDeltaRequest{Name: "designs/gw"}); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("GetShipDelta before a freeze = %v; want FAILED_PRECONDITION", err)
	}
	d, err := designs.FreezeDesign(ctx, &webapi.FreezeDesignRequest{Name: "designs/gw", RuleSets: []string{"rulesets/strict"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(d.GetShipReport(), "designs/gw/reports/") || d.GetFreezeTime() == nil || d.GetReadConfig().GetLexicon() != pinned {
		t.Fatalf("frozen gw = ship report %q, freeze time %v, read config %v; want a ship report, a time and the lexicon %s", d.GetShipReport(), d.GetFreezeTime(), d.GetReadConfig(), pinned)
	}
	ship, err := designs.GetReport(ctx, &webapi.GetReportRequest{Name: d.GetShipReport()})
	if err != nil || !slices.Equal(ship.GetRuleSets(), []string{"rulesets/gateway", "rulesets/strict"}) || !slices.Equal(readConfigNames(ship.GetReadConfig()), []string{"lexicons/gateway"}) {
		t.Fatalf("the ship report = %v, %v; want it under lexicons/gateway, then rulesets/gateway and rulesets/strict", ship, err)
	}
	if _, err := designs.FreezeDesign(ctx, &webapi.FreezeDesignRequest{Name: "designs/gw"}); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("a second freeze = %v; want FAILED_PRECONDITION", err)
	}

	// The frozen design takes no artifact write and keeps its read config, and its title still changes.
	if _, err := designs.DeleteArtifact(ctx, &webapi.DeleteArtifactRequest{Name: "designs/gw/artifacts/" + slices.Sorted(slices.Values(artifactIDs(t, designs, "designs/gw")))[0]}); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("DeleteArtifact on a frozen design = %v; want FAILED_PRECONDITION", err)
	}
	if _, err := designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/gw", ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/gateway"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("changing a frozen design's read config = %v; want FAILED_PRECONDITION", err)
	}
	if r, err := designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/gw", Title: "Gateway as shipped"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}}); err != nil || r.GetTitle() != "Gateway as shipped" {
		t.Errorf("retitling a frozen design = %v, %v; want the new title", r, err)
	}

	delta, err := designs.GetShipDelta(ctx, &webapi.GetShipDeltaRequest{Name: "designs/gw"})
	if err != nil || len(delta.GetRuleSetChanges()) != 0 || len(delta.GetNewFindings()) != 0 || len(delta.GetResolvedFindings()) != 0 || !strings.Contains(delta.GetSummary(), ", 0 new findings since") {
		t.Fatalf("GetShipDelta with nothing changed = %v, %v; want no changes and 0 new findings", delta, err)
	}

	// Narrowing strict's allowed names turns some nets into findings.
	if _, err := sets.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: strict("^CAN"), UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}}); err != nil {
		t.Fatal(err)
	}
	delta, err = designs.GetShipDelta(ctx, &webapi.GetShipDeltaRequest{Name: "designs/gw"})
	if err != nil {
		t.Fatal(err)
	}
	if len(delta.GetRuleSetChanges()) != 1 || delta.GetRuleSetChanges()[0].GetRuleSet() != "rulesets/strict" || delta.GetRuleSetChanges()[0].GetShippedVersion() == delta.GetRuleSetChanges()[0].GetCurrentVersion() {
		t.Errorf("rule set changes = %v; want rulesets/strict moved", delta.GetRuleSetChanges())
	}
	if len(delta.GetNewFindings()) == 0 {
		t.Fatalf("new findings = none; want the nets ^CAN no longer allows. Summary %q", delta.GetSummary())
	}
	for _, f := range delta.GetNewFindings() {
		if !strings.HasPrefix(f.GetFinding().GetRule(), "strict/") || !slices.Equal(f.GetRuleSets(), []string{"rulesets/strict"}) {
			t.Errorf("new finding %s on %s names %v; want a strict/ rule brought by rulesets/strict", f.GetFinding().GetRule(), f.GetFinding().GetSubject().GetRef(), f.GetRuleSets())
		}
	}
	if !strings.HasPrefix(delta.GetSummary(), "ship report under rulesets/gateway@") || !strings.HasSuffix(delta.GetSummary(), ", from rulesets/strict changes") {
		t.Errorf("summary = %q; want the ship report's rule sets and rulesets/strict named as the change", delta.GetSummary())
	}

	// The pinned lexicon version reads by its name, and a new revision follows the latest again.
	if got, err := lexicons.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: pinned}); err != nil || got.GetName() != pinned {
		t.Errorf("GetLexicon(%s) = %v, %v; want the pinned version", pinned, got, err)
	}
	next, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Title: "gw rev 2", Series: d.GetSeries(), Predecessor: "designs/gw"}})
	if err != nil || next.GetReadConfig().GetLexicon() != "lexicons/gateway" || next.GetShipReport() != "" {
		t.Errorf("the next revision = read config %v, ship report %q, %v; want lexicons/gateway unpinned and no ship report", next.GetReadConfig(), next.GetShipReport(), err)
	}

	// The freeze and its pinned view survive a restart.
	restarted := designServer(t, store, uploads)
	again := webapiconnect.NewDesignServiceClient(http.DefaultClient, restarted.URL)
	if g, err := again.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gw"}); err != nil || g.GetShipReport() != d.GetShipReport() || g.GetReadConfig().GetLexicon() != pinned {
		t.Errorf("gw after a restart = %v, %v; want it frozen as before", g, err)
	}
	if delta, err := again.GetShipDelta(ctx, &webapi.GetShipDeltaRequest{Name: "designs/gw"}); err != nil || len(delta.GetNewFindings()) == 0 {
		t.Errorf("GetShipDelta after a restart = %v, %v; want the new findings again", delta, err)
	}
}

// artifactIDs lists a design's artifact ids.
func artifactIDs(t *testing.T, designs webapiconnect.DesignServiceClient, name string) []string {
	t.Helper()
	resp, err := designs.ListArtifacts(context.Background(), &webapi.ListArtifactsRequest{Parent: name})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, a := range resp.GetArtifacts() {
		out = append(out, strings.TrimPrefix(a.GetName(), name+"/artifacts/"))
	}
	return out
}

// A freeze can keep a report already run on the design, as long as the design hasn't changed since
// it ran. A report on another design, or one run on earlier files, is refused (agni issue 2434).
func TestAFreezeKeepsANamedReportOnlyWhileItIsCurrent(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	project := tutorialProject(t)
	pushProject(t, srv.URL, project)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	for _, id := range []string{"gw", "other"} {
		if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", id, "--new-series", "--yes"); err != nil {
			t.Fatalf("designs push %s: %v\n%s", id, err, out)
		}
	}
	other, err := designs.CreateReport(ctx, &webapi.CreateReportRequest{Parent: "designs/other", Report: &webapi.Report{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := designs.FreezeDesign(ctx, &webapi.FreezeDesignRequest{Name: "designs/gw", Report: other.GetName()}); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("freezing gw with a report on other = %v; want FAILED_PRECONDITION", err)
	}
	early, err := designs.CreateReport(ctx, &webapi.CreateReportRequest{Parent: "designs/gw", Report: &webapi.Report{}})
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runDesigns(t, srv.URL, "replace", "gw", "netlist", gatewayRevB); err != nil {
		t.Fatalf("designs replace: %v\n%s", err, out)
	}
	if _, err := designs.FreezeDesign(ctx, &webapi.FreezeDesignRequest{Name: "designs/gw", Report: early.GetName()}); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("freezing gw with a report on earlier files = %v; want FAILED_PRECONDITION", err)
	}
	current, err := designs.CreateReport(ctx, &webapi.CreateReportRequest{Parent: "designs/gw", Report: &webapi.Report{}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := designs.FreezeDesign(ctx, &webapi.FreezeDesignRequest{Name: "designs/gw", Report: current.GetName()})
	if err != nil || d.GetShipReport() != current.GetName() {
		t.Errorf("freezing gw with its current report = %v, %v; want that report kept as the ship report", d, err)
	}
	if out, err := runDesigns(t, srv.URL, "replace", "gw", "netlist", gatewayRevB); err == nil {
		t.Errorf("designs replace on a frozen design = %q; want it refused", out)
	}
}

// agni designs freeze marks a revision as shipped, and since-shipped prints the summary and a line
// per new finding with the rule set that brought it (agni issue 2434).
func TestDesignsFreezeAndSinceShipped(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	project := tutorialProject(t)
	pushProject(t, srv.URL, project)
	sets := webapiconnect.NewRuleSetServiceClient(http.DefaultClient, srv.URL)
	strict := func(pattern string) *webapi.RuleSet {
		return &webapi.RuleSet{Name: "rulesets/strict", Config: &webapi.RuleSetConfig{NamingNamespace: "strict",
			NamingRules: []*configpb.NamingRule{{Name: "no-pmic", Severity: "warning", Why: "a test convention", Allow: []string{pattern}}}}}
	}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "strict", RuleSet: strict("^(CAN|PMIC|VDD|GND|SPI|I2C|USB|LED|DSUB)")}); err != nil {
		t.Fatal(err)
	}
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	if out, err := runDesigns(t, srv.URL, "since-shipped", "gw"); err == nil {
		t.Errorf("since-shipped before a freeze = %q; want an error", out)
	}
	out, err := runDesigns(t, srv.URL, "freeze", "gw", "--rule-set", "strict")
	if err != nil || !strings.Contains(out, "frozen with designs/gw/reports/") || !strings.Contains(out, "reads under lexicons/gateway@") {
		t.Fatalf("designs freeze = %q, %v; want gw frozen with its ship report, reading a pinned lexicon", out, err)
	}
	if out, err := runDesigns(t, srv.URL, "get", "gw"); err != nil || !strings.Contains(out, "frozen with") {
		t.Errorf("designs get on a frozen design = %q, %v; want it marked frozen", out, err)
	}
	if _, err := sets.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: strict("^CAN"), UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}}); err != nil {
		t.Fatal(err)
	}
	out, err = runDesigns(t, srv.URL, "since-shipped", "gw")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if err != nil || !strings.HasSuffix(lines[0], "from rulesets/strict changes") || !strings.HasPrefix(lines[1], "changed\trulesets/strict\t") {
		t.Fatalf("designs since-shipped = %q, %v; want the summary, then rulesets/strict as changed", out, err)
	}
	news := 0
	for _, l := range lines[2:] {
		if strings.HasPrefix(l, "new\tstrict/") && strings.HasSuffix(l, "\tfrom rulesets/strict") {
			news++
		}
	}
	if news == 0 {
		t.Errorf("designs since-shipped = %q; want a line per new finding, from rulesets/strict", out)
	}
}
