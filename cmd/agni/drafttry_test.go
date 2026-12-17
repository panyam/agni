package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A draft of the gateway lexicon is tried over every stored design that reads under it: the operation
// finishes, and the draft keeps the claims its new assignment adds on gw (agni issues 2422, 2692).
func TestTryPackDraftReadsEveryAttachedDesign(t *testing.T) {
	tryProbe(t, tutorialProject(t))
}

// A design whose BOM reads under its project's mapping is tried under that mapping too. The second
// read once dropped the mapping, so it read the BOM with no designator column and the try failed
// (agni issues 2638, 2692).
func TestTryPackDraftKeepsTheDesignsBomMapping(t *testing.T) {
	project := tutorialProject(t)
	add := func(path, text string) {
		t.Helper()
		f, err := os.OpenFile(filepath.Join(project, path), os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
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
	add("project.yaml", "\nbom_mapping:\n  ref_des_column: Ref\n  mpn_column: MPN\n")
	add("boards/gw/bom.csv", "Ref,MPN\nU1,TCAN1042\n")
	add("boards/gw/design.yaml", "bom: bom.csv\n")
	tryProbe(t, project)
}

// tryProbe pushes project's sections and its board gw, then tries a draft of the lexicon adding
// assignment probe over gw.
func tryProbe(t *testing.T, project string) {
	t.Helper()
	srv := designServer(t, t.TempDir(), t.TempDir())
	pushProject(t, srv.URL, project)
	pushGW(t, srv.URL, project)
	probe := &configpb.Assignment{Name: "probe", Match: []string{"^CAN"}, Sets: map[string]string{"bus": "CAN"}}
	try := tryDraft(t, srv.URL, "lexicons/gateway", "probe", &webapi.PackOperation{Op: &webapi.PackOperation_PutAssignment{PutAssignment: probe}})
	if !slices.Equal(try.GetDesigns(), []string{"designs/gw"}) || len(try.GetTables()) != 3 {
		t.Fatalf("last try = %v, want gw and three tables", try)
	}
	claims := try.GetTables()[0]
	added := 0
	for _, r := range claims.GetRows() {
		if slices.Contains(r.GetCells(), "assign:probe") {
			added++
		}
	}
	if added == 0 {
		t.Errorf("claim changes hold no claim by assign:probe:\n%v", claims)
	}
}

// pushGW pushes project's board gw as the stored design gw.
func pushGW(t *testing.T, url, project string) {
	t.Helper()
	if out, err := runDesigns(t, url, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
}

// tryDraft makes draft id of parent holding ops, tries it, waits for the try to finish, and returns
// the try the draft keeps.
func tryDraft(t *testing.T, url, parent, id string, ops ...*webapi.PackOperation) *webapi.DraftTry {
	t.Helper()
	ctx := context.Background()
	drafts := webapiconnect.NewPackDraftServiceClient(http.DefaultClient, url)
	opsc := webapiconnect.NewOperationServiceClient(http.DefaultClient, url)
	d, err := drafts.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: parent, DraftId: id, Draft: &webapi.PackDraft{Operations: ops}})
	if err != nil {
		t.Fatal(err)
	}
	op, err := drafts.TryPackDraft(ctx, &webapi.TryPackDraftRequest{Name: d.GetName()})
	if err != nil {
		t.Fatal(err)
	}
	if op.GetKind() != "try-draft" || op.GetDraft() != d.GetName() {
		t.Errorf("operation = %v, want a try-draft of %s", op, d.GetName())
	}
	done, err := opsc.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: op.GetName()})
	for err == nil && done.GetState() == webapi.OperationState_OPERATION_STATE_RUNNING {
		done, err = opsc.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: op.GetName()})
	}
	if err != nil || done.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Fatalf("operation ended %v: %v %s", done.GetState(), err, done.GetError())
	}
	got, err := drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: d.GetName()})
	if err != nil {
		t.Fatal(err)
	}
	return got.GetLastTry()
}

// putBom is a draft operation that puts mapping m.
func putBom(m *configpb.BomMapping) *webapi.PackOperation {
	return &webapi.PackOperation{Op: &webapi.PackOperation_PutBomMapping{PutBomMapping: m}}
}

// bomRows returns the rows of try's bom table without their snapshot cell, each joined by "|", and
// fails when the try has no bom table.
func bomRows(t *testing.T, try *webapi.DraftTry) []string {
	t.Helper()
	for _, tb := range try.GetTables() {
		if tb.GetName() != "bom" {
			continue
		}
		rows := []string{}
		for _, r := range tb.GetRows() {
			if c := r.GetCells(); len(c) > 0 && c[0] != "" {
				rows = append(rows, strings.Join(c[1:], "|"))
			}
		}
		return rows
	}
	t.Fatalf("last try's tables = %v, want a bom table", try.GetTables())
	return nil
}

// gatewayWithBom is tutorialProject with mapping Ref/MPN in its project.yaml and a BOM on gw. The
// BOM's Qty and MPN2 columns are ones the mapping does not read yet.
func gatewayWithBom(t *testing.T) string {
	t.Helper()
	project := tutorialProject(t)
	appendFile(t, project, "project.yaml", "\nbom_mapping:\n  ref_des_column: Ref\n  mpn_column: MPN\n")
	appendFile(t, project, "boards/gw/bom.csv", "Ref,MPN,Qty,MPN2\nU1,TCAN1042,3,TCAN1042V\nU2,TPS62130,1,TPS62130A\n")
	appendFile(t, project, "boards/gw/design.yaml", "bom: bom.csv\n")
	return project
}

// A draft of a BOM mapping is tried by reading each design's BOM under the mapping it has and under
// the draft's. Setting the quantity column gives U1 and U2 their quantities, and renaming the MPN
// column changes both lines' MPNs (agni issue 2648).
func TestTryABomMappingDraftComparesEachDesignsBom(t *testing.T) {
	project := gatewayWithBom(t)
	srv := designServerReading(t, t.TempDir(), t.TempDir(), t.TempDir())
	if out, err := runConfig(t, srv.URL, "push", project); err != nil {
		t.Fatalf("config push: %v\n%s", err, out)
	}
	pushGW(t, srv.URL, project)
	if out, err := runDesigns(t, srv.URL, "config", "gw", "--bom-mapping", "gateway"); err != nil {
		t.Fatalf("designs config: %v\n%s", err, out)
	}
	try := tryDraft(t, srv.URL, "bomMappings/gateway", "qty", putBom(&configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN2", QuantityColumn: "Qty"}))
	want := []string{"U1|mpn|TCAN1042|TCAN1042V", "U1|quantity||3", "U2|mpn|TPS62130|TPS62130A", "U2|quantity||1"}
	if got := bomRows(t, try); !slices.Equal(got, want) {
		t.Errorf("bom rows = %q, want %q", got, want)
	}
}

// A draft of the BOM mapping push kept from the project is tried over the BOM of the pushed design,
// which reads under that mapping (agni issues 2648, 2692).
func TestTryAPushedMappingDraftComparesTheBomItReads(t *testing.T) {
	project := gatewayWithBom(t)
	srv := designServer(t, t.TempDir(), t.TempDir())
	pushProject(t, srv.URL, project)
	pushGW(t, srv.URL, project)
	try := tryDraft(t, srv.URL, "bomMappings/gateway", "qty", putBom(&configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN", QuantityColumn: "Qty"}))
	want := []string{"U1|quantity||3", "U2|quantity||1"}
	if got := bomRows(t, try); !slices.Equal(got, want) {
		t.Errorf("bom rows = %q, want %q", got, want)
	}
}

// A design that names its own bom_mapping reads its BOM under that one, so a draft of its project's
// mapping changes nothing it reads (agni issue 2648).
func TestTryABomMappingDraftPassesOverADesignsOwnMapping(t *testing.T) {
	project := gatewayWithBom(t)
	appendFile(t, project, "boards/gw/design.yaml", "bom_mapping:\n  ref_des_column: Ref\n  mpn_column: MPN\n")
	srv := designServer(t, t.TempDir(), t.TempDir())
	pushProject(t, srv.URL, project)
	pushGW(t, srv.URL, project)
	try := tryDraft(t, srv.URL, "bomMappings/gateway", "qty", putBom(&configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN", QuantityColumn: "Qty"}))
	if got := bomRows(t, try); len(got) != 0 {
		t.Errorf("bom rows = %q, want none", got)
	}
}

// A draft mapping the BOM does not read under is one read row with the reader's error, and the try
// still finishes (agni issue 2648).
func TestTryABomMappingDraftReportsAMappingThatDoesNotRead(t *testing.T) {
	project := gatewayWithBom(t)
	srv := designServer(t, t.TempDir(), t.TempDir())
	pushProject(t, srv.URL, project)
	pushGW(t, srv.URL, project)
	try := tryDraft(t, srv.URL, "bomMappings/gateway", "typo", putBom(&configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "Part"}))
	got := bomRows(t, try)
	if len(got) != 1 || !strings.HasPrefix(got[0], "|read||") || !strings.Contains(got[0], `no mpn column "Part"`) {
		t.Errorf("bom rows = %q, want one read row naming the missing Part column", got)
	}
}
