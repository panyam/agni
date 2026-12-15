package service

import (
	"context"
	"errors"
	"testing"
	"time"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// waitOp polls ops until the operation named leaves QUEUED and RUNNING, or a few seconds pass.
func waitOp(t *testing.T, ops OperationStore, name string) *webapi.Operation {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; {
		op, err := ops.Get(context.Background(), name)
		if err != nil {
			t.Fatal(err)
		}
		if finished(op) || time.Now().After(deadline) {
			return op
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// PrepareSnapshot ingests a definition and makes its parts in the background, answering an
// operation that ends DONE and names the snapshot. A second call for the same definition while it
// is queued or running answers the same operation. A prepare that fails ends FAILED with its error
// (agni issue 2628).
func TestPrepareSnapshotPreparesADefinitionInTheBackground(t *testing.T) {
	ctx := context.Background()
	release := make(chan struct{})
	var prepared []string
	failing := false
	snaps := NewQueryService(fakeLoader{design: &ir.Design{}}, nil, nil).Snapshots()
	snaps.PreparesWith(func(ctx context.Context, name string) error {
		<-release
		prepared = append(prepared, name)
		if failing {
			return errors.New("the board does not read")
		}
		return nil
	})
	ops := NewMemoryOperations()
	snaps.PreparesOnRequest(ctx, ops, nil)
	def := &webapi.Snapshot{Uri: "mount://m/demo_netlist.edn"}

	first, err := snaps.PrepareSnapshot(ctx, &webapi.PrepareSnapshotRequest{Snapshot: def})
	if err != nil || first.GetKind() != "prepare-snapshot" || first.GetName() == "" {
		t.Fatalf("PrepareSnapshot = %v, %v; want a prepare-snapshot operation", first, err)
	}
	again, err := snaps.PrepareSnapshot(ctx, &webapi.PrepareSnapshotRequest{Snapshot: def})
	if err != nil || again.GetName() != first.GetName() {
		t.Errorf("a second PrepareSnapshot while the first waits = %v, %v; want %s", again, err, first.GetName())
	}
	close(release)
	done := waitOp(t, ops, first.GetName())
	if done.GetState() != webapi.OperationState_OPERATION_STATE_DONE || done.GetSnapshot() == "" || done.GetDoneTime() == nil {
		t.Fatalf("the operation = %v; want DONE naming its snapshot", done)
	}
	if len(prepared) != 1 || prepared[0] != done.GetSnapshot() {
		t.Errorf("prepared %v; want %s once", prepared, done.GetSnapshot())
	}

	failing = true
	later, err := snaps.PrepareSnapshot(ctx, &webapi.PrepareSnapshotRequest{Snapshot: def})
	if err != nil || later.GetName() == first.GetName() {
		t.Fatalf("PrepareSnapshot after the first finished = %v, %v; want a new operation", later, err)
	}
	if failed := waitOp(t, ops, later.GetName()); failed.GetState() != webapi.OperationState_OPERATION_STATE_FAILED || failed.GetError() != "the board does not read" {
		t.Errorf("the failing operation = %v; want FAILED with the prepare's error", failed)
	}
}

// A host that prepares nothing on request, and a call naming no definition, are refused.
func TestPrepareSnapshotRefusesWhatItCannotPrepare(t *testing.T) {
	ctx := context.Background()
	plain := NewQueryService(fakeLoader{design: &ir.Design{}}, nil, nil).Snapshots()
	if _, err := plain.PrepareSnapshot(ctx, &webapi.PrepareSnapshotRequest{Snapshot: &webapi.Snapshot{Uri: "mount://m/x.edn"}}); !errors.Is(err, ErrUnimplemented) {
		t.Errorf("PrepareSnapshot on a host that prepares nothing = %v; want Unimplemented", err)
	}
	plain.PreparesWith(func(context.Context, string) error { return nil }).PreparesOnRequest(ctx, NewMemoryOperations(), nil)
	if _, err := plain.PrepareSnapshot(ctx, &webapi.PrepareSnapshotRequest{}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("PrepareSnapshot naming no definition = %v; want INVALID_ARGUMENT", err)
	}
}
