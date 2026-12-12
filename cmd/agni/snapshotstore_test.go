package main

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/proto"
)

// The state directory's store keeps a definition across instances, as across a restart, and forgets
// one on delete (agni issue 1639).
func TestOSSnapshotStoreKeepsADefinitionAcrossInstances(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "snapshots")
	ctx := context.Background()
	st, err := newOSSnapshotStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	def := &webapi.Snapshot{Uri: "mount://tut/boards/gateway", AsNamed: true, Refresh: true}
	if err := st.Put(ctx, "snapshots/abc", def); err != nil {
		t.Fatal(err)
	}
	again, err := newOSSnapshotStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := again.Get(ctx, "snapshots/abc")
	if err != nil || !proto.Equal(got, def) {
		t.Fatalf("a second store over the directory read %v (%v), want %v", got, err, def)
	}
	if !again.Persistent() {
		t.Error("the state directory's store says it ends with the process")
	}
	if err := again.Delete(ctx, "snapshots/abc"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Get(ctx, "snapshots/abc"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a deleted definition answered %v, want not found", err)
	}
}

// A name that is no snapshot's, or would reach outside the directory, names nothing.
func TestOSSnapshotStoreRefusesNamesOutsideItsDirectory(t *testing.T) {
	st, err := newOSSnapshotStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, name := range []string{"snapshots/../x", "snapshots/a/b", "snapshots/", "snapshots/.hidden", "reviews/x", `snapshots/a\b`} {
		if err := st.Put(ctx, name, &webapi.Snapshot{}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("Put(%q) = %v, want invalid_argument", name, err)
		}
		if _, err := st.Get(ctx, name); !errors.Is(err, service.ErrNotFound) {
			t.Errorf("Get(%q) = %v, want not found", name, err)
		}
	}
}

// List names the definitions whose names start with a prefix, as the board-key sweep asks for
// snapshots/k- (agni issue 2395).
func TestTheSnapshotStoreListsNamesByPrefix(t *testing.T) {
	ctx := context.Background()
	s, err := newOSSnapshotStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"snapshots/k-geometry-aa", "snapshots/k-keys-bb", "snapshots/d-1234"} {
		if err := s.Put(ctx, n, &webapi.Snapshot{Design: "designs/gw"}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.List(ctx, "snapshots/k-")
	slices.Sort(got)
	if err != nil || !slices.Equal(got, []string{"snapshots/k-geometry-aa", "snapshots/k-keys-bb"}) {
		t.Errorf("List(snapshots/k-) = %v, %v; want the two k- names", got, err)
	}
}

// A server that writes sweeps the board-key records whose stored design is gone, at start (agni
// issue 2395). One for a design it still holds stays.
func TestAServerSweepsTheKeyRecordsOfDeletedDesigns(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "store")
	seed := testStore(t, dir)
	recs, err := storeRecords(seed, storeSnapshotsDir)
	if err != nil {
		t.Fatal(err)
	}
	snaps := &osSnapshotStore{recs: recs}
	if err := snaps.Put(ctx, "snapshots/k-geometry-gone", &webapi.Snapshot{Design: "designs/gone"}); err != nil {
		t.Fatal(err)
	}
	serveViewer(t, viewerOpts{store: testStore(t, dir), uploadsDir: filepath.Join(t.TempDir(), "uploads")})
	deadline := time.Now().Add(5 * time.Second)
	for {
		left, err := snaps.List(ctx, "snapshots/k-")
		if err != nil {
			t.Fatal(err)
		}
		if len(left) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("after start the store still holds %v; want the record of the deleted design swept", left)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
