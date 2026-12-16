package main

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/service"
)

// A stored lexicon a design's read_config names changes what a read of the design derives, and a
// report on the design records it at the version it read (agni issue 2678).
func TestADesignReadsUnderTheLexiconItsReadConfigNames(t *testing.T) {
	ctx := context.Background()
	store, uploads := t.TempDir(), t.TempDir()
	project := tutorialProject(t)
	srv := designServerReading(t, store, uploads, filepath.Join(project, "params"))
	pushProject(t, srv.URL, project)
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	lexicons := webapiconnect.NewLexiconServiceClient(http.DefaultClient, srv.URL)
	snapshots := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.URL)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	hasZone := func() bool {
		t.Helper()
		snap, err := snapshots.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: "designs/gw"}})
		if err != nil {
			t.Fatal(err)
		}
		//lint:ignore SA1019 the deprecated rpc answers until its removal trigger (agni issue 2420)
		got, err := lexicons.GetEffectiveLexicon(ctx, &webapi.GetEffectiveLexiconRequest{Snapshot: snap.GetName()})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range got.GetConvention().GetLexicon().GetAssign() {
			if a.GetName() == "zone" {
				return true
			}
		}
		return false
	}
	if hasZone() {
		t.Fatalf("gw reads an assignment named zone before any read_config names it; the test needs a name it lacks")
	}
	lex, err := lexicons.CreateLexicon(ctx, &webapi.CreateLexiconRequest{LexiconId: "zones", Lexicon: &webapi.Lexicon{Lexicon: &configpb.NamingLexicon{Assign: []*configpb.Assignment{
		{Name: "zone", Match: []string{"^PMIC_"}, Sets: map[string]string{"role": "rail"}},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/gw", ReadConfig: &webapi.ReadConfig{Lexicon: lex.GetName()}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
		t.Fatal(err)
	}
	if !hasZone() {
		t.Errorf("after gw's read_config named %s, its effective lexicon has no zone assignment; want the stored lexicon's", lex.GetName())
	}
	r, err := designs.CreateReport(ctx, &webapi.CreateReportRequest{Parent: "designs/gw", Report: &webapi.Report{}})
	if err != nil {
		t.Fatal(err)
	}
	if want := lex.GetName() + "@" + service.PackVersion(lex.GetHash()); r.GetReadConfig().GetLexicon() != want {
		t.Errorf("the report's read_config = %v; want lexicon %s", r.GetReadConfig(), want)
	}
	for _, n := range r.GetRuleSets() {
		if n == lex.GetName() {
			t.Errorf("the report lists %s among its rule sets %v; want it in read_config alone", n, r.GetRuleSets())
		}
	}
}
