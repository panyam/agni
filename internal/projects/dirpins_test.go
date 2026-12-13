package projects

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// A pinned version reads as the pack read when it was pinned, after the pack moves on. It keeps
// its view past the sweep and its files' blobs, and the list of packs leaves it out (agni issue
// 2434).
func TestAPinnedVersionOutlivesThePacksNextVersion(t *testing.T) {
	ctx := context.Background()
	ps, _, l := dirPacks(t)
	cfg := &webapi.AnalysisConfig{ProfileUris: []string{"profiles"}}
	v1 := uploadOf(map[string]string{"profiles/can.yaml": "name: can\n"})
	first, err := ps.CreateRecord(ctx, "house", &storepb.KeptRecord{Config: cfg, Files: v1.files}, v1.source)
	if err != nil {
		t.Fatal(err)
	}
	version := service.PackVersion(first.GetHash())
	pinned, err := ps.Pin(ctx, "house", version)
	if err != nil || pinned.GetName() != first.GetName()+"@"+version || pinned.GetHash() != first.GetHash() || pinned.GetUri() != first.GetUri() {
		t.Fatalf("Pin = %v, %v; want %s@%s with the record's hash and view", pinned, err, first.GetName(), version)
	}
	if again, err := ps.Pin(ctx, "house", version); err != nil || again.GetName() != pinned.GetName() {
		t.Errorf("pinning the same version again = %v, %v; want it as kept", again, err)
	}
	v2 := uploadOf(map[string]string{"profiles/can.yaml": "name: can2\n"})
	next, err := ps.UpdateRecord(ctx, "house", func(p *storepb.KeptRecord) error { p.Files = v2.files; return nil }, v2.source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Pin(ctx, "house", "000000000000"); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("pinning a version the pack doesn't hold = %v; want ErrFailedPrecondition", err)
	}
	if n, err := ps.Sweep(ctx, 0); err != nil || n != 0 {
		t.Errorf("Sweep = %d, %v; want the pinned view kept", n, err)
	}
	got, err := ps.Record(ctx, "house@"+version)
	if err != nil || got.GetHash() != first.GetHash() {
		t.Fatalf("Pack(house@%s) = %v, %v; want the first version", version, got, err)
	}
	view := filepath.Join(ViewsRoot(l.uploads), filepath.FromSlash(strings.TrimPrefix(got.GetUri(), "mount://uploads/")))
	if b, err := os.ReadFile(filepath.Join(view, "profiles", "can.yaml")); err != nil || string(b) != "name: can\n" {
		t.Errorf("the pinned view's file = %q, %v; want the first version's", b, err)
	}
	hashes, err := ps.Hashes(ctx)
	if err != nil || !hashes[v1.files[0].GetSha256()] || !hashes[v2.files[0].GetSha256()] {
		t.Errorf("Hashes = %v, %v; want both versions' files", hashes, err)
	}
	all, err := ps.Records(ctx)
	if err != nil || len(all) != 1 || all[0].GetHash() != next.GetHash() {
		t.Errorf("Packs = %v, %v; want only the pack as it is now", all, err)
	}
	if err := ps.DeleteRecord(ctx, "house"); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Record(ctx, "house@"+version); err != nil {
		t.Errorf("the pinned version after the pack is deleted = %v; want it kept", err)
	}
	if n, err := ps.Sweep(ctx, 0); err != nil || n != 1 {
		t.Errorf("Sweep after the delete = %d, %v; want the current view removed and the pinned one kept", n, err)
	}
	if _, err := os.Stat(filepath.Join(view, "profiles", "can.yaml")); err != nil {
		t.Errorf("the pinned view after the delete and a sweep: %v", err)
	}
}

// A pod that lacks a pinned version's view builds it when the version is read, as it does a pack's.
func TestAReadBuildsAPinnedViewThisPodLacks(t *testing.T) {
	ctx := context.Background()
	ps, _, l := dirPacks(t)
	v1 := uploadOf(map[string]string{"profiles/can.yaml": "name: can\n"})
	first, err := ps.CreateRecord(ctx, "house", &storepb.KeptRecord{Config: &webapi.AnalysisConfig{ProfileUris: []string{"profiles"}}, Files: v1.files}, v1.source)
	if err != nil {
		t.Fatal(err)
	}
	version := service.PackVersion(first.GetHash())
	if _, err := ps.Pin(ctx, "house", version); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(ViewsRoot(l.uploads), filepath.FromSlash(strings.TrimPrefix(first.GetUri(), "mount://uploads/")))
	if err := os.RemoveAll(view); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Record(ctx, "house@"+version); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(view, "profiles", "can.yaml")); err != nil {
		t.Errorf("the pinned view after a read: %v", err)
	}
}
