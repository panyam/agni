package main

import (
	"bytes"
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
)

// countingBoards is the server's loader, counting the boards it parses.
type countingBoards struct {
	*osLoader
	parsed atomic.Int32
}

func (c *countingBoards) Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error) {
	c.parsed.Add(1)
	return c.osLoader.Board(ctx, uri)
}

// A server that opened a design parsed its board once for its viewers. The design's seed borrows that
// board rather than parsing it again, and holds the board's bytes back, which on Jetson cut about
// 315 MiB from the seed's peak (agni issue 2129). The seed it builds is the one a seed built from
// the bytes would be, entry for entry, so a browser restores it alike.
func TestASeedBorrowsTheServersBoardAndBuildsTheSameSeed(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	ms := []mounts.Mount{mountset.Folder("tut", root)}
	// The mount names each file as agni serve's own loader names it, within the mount.
	ws := servedAPIFor(t, ms, ms).Workspace
	version := func() string { return "v1" }
	ctx := context.Background()

	fromBytes, err := newSeeds(ws, tableOf(ms), version).get(ctx, "tut", "boards/gateway", "v1")
	if err != nil || len(fromBytes) == 0 {
		t.Fatalf("the seed from the bytes: %d bytes, %v", len(fromBytes), err)
	}

	host := &countingBoards{osLoader: &osLoader{mounts: tableOf(ms), loader: newLoader()}}
	loader := service.NewCachingLoader(host, service.NewDesignCache(64))
	if _, err := loader.Board(ctx, mounts.URI{Mount: "tut", Path: "boards/gateway/gateway.kicad_pcb"}); err != nil {
		t.Fatal(err)
	}
	s := newSeeds(ws, tableOf(ms), version).lendingBoards(loader)
	borrowed, err := s.get(ctx, "tut", "boards/gateway", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if n := s.borrowed.Load(); n != 1 {
		t.Fatalf("%d seeds built on the borrowed board, want 1; the seed read the board's bytes", n)
	}
	if n := host.parsed.Load(); n != 1 {
		t.Errorf("the server parsed the board %d times for its viewer and the seed, want once", n)
	}
	if !bytes.Equal(borrowed, fromBytes) {
		t.Errorf("the seed on the borrowed board is %d bytes, and differs from the %d-byte seed built from the bytes", len(borrowed), len(fromBytes))
	}
}

// A server with no board to lend still builds the seed. The seed's engine finds the board file held
// back, its read fails, and the seed is built again from the bytes.
func TestASeedWithNoBoardToBorrowBuildsFromTheBytes(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	ms := []mounts.Mount{mountset.Folder("tut", root)}
	ws := servedAPIFor(t, ms, ms).Workspace
	version := func() string { return "v1" }
	ctx := context.Background()

	fromBytes, err := newSeeds(ws, tableOf(ms), version).get(ctx, "tut", "boards/gateway", "v1")
	if err != nil {
		t.Fatal(err)
	}
	// A loader with no cache keeps no board, so it has none to lend.
	nothingKept := service.NewCachingLoader(&osLoader{mounts: tableOf(ms), loader: newLoader()}, nil)
	s := newSeeds(ws, tableOf(ms), version).lendingBoards(nothingKept)
	seed, err := s.get(ctx, "tut", "boards/gateway", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if n := s.borrowed.Load(); n != 0 {
		t.Errorf("%d seeds counted as built on a borrowed board, with no board to borrow", n)
	}
	if !bytes.Equal(seed, fromBytes) {
		t.Errorf("the seed is %d bytes, and differs from the %d-byte seed built from the bytes", len(seed), len(fromBytes))
	}
}
