package main

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A draft of the gateway library is tried over every stored design that attaches it: the operation
// finishes, and the draft keeps the claims its new assignment adds on gw (agni issue 2422).
func TestTryPackDraftReadsEveryAttachedDesign(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	project := tutorialProject(t)
	pushProject(t, srv.URL, project)
	if out, err := runDesigns(t, srv.URL, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	drafts := webapiconnect.NewPackDraftServiceClient(http.DefaultClient, srv.URL)
	ops := webapiconnect.NewOperationServiceClient(http.DefaultClient, srv.URL)
	probe := &configpb.Assignment{Name: "probe", Match: []string{"^CAN"}, Sets: map[string]string{"bus": "CAN"}}
	d, err := drafts.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: "libraries/gateway", DraftId: "probe",
		Draft: &webapi.PackDraft{Operations: []*webapi.PackOperation{{Op: &webapi.PackOperation_PutAssignment{PutAssignment: probe}}}}})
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
	done, err := ops.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: op.GetName()})
	for err == nil && done.GetState() == webapi.OperationState_OPERATION_STATE_RUNNING {
		done, err = ops.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: op.GetName()})
	}
	if err != nil || done.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Fatalf("operation ended %v: %v %s", done.GetState(), err, done.GetError())
	}
	got, err := drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: d.GetName()})
	if err != nil {
		t.Fatal(err)
	}
	try := got.GetLastTry()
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
