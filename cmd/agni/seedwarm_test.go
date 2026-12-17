package main

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/mountset"
)

// countingLister counts the listings the seeds make, and holds each until release is closed.
type countingLister struct {
	next    designLister
	n       atomic.Int32
	release chan struct{}
}

func (c *countingLister) ListDesignFiles(ctx context.Context, req *webapi.ListDesignFilesRequest) (*webapi.ListDesignFilesResponse, error) {
	c.n.Add(1)
	if c.release != nil {
		<-c.release
	}
	return c.next.ListDesignFiles(ctx, req)
}

func tutorialSeeds(t *testing.T) (*seeds, *countingLister) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	ms := []mounts.Mount{mountset.Folder("tut", root)}
	ws := servedAPIFor(t, nil, ms).Workspace
	s := newSeeds(ws, tableOf(ms), func() string { return "v1" })
	lister := &countingLister{next: ws}
	s.ws = lister
	return s, lister
}

func waitKept(t *testing.T, s *seeds) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		s.mu.Lock()
		n := len(s.kept)
		s.mu.Unlock()
		if n == 1 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("no seed was built")
		}
	}
}

// A listing's answer holds the files a seed is built over, so warming the seed from it lists the
// design no second time (agni issue 2724). Every listing used to run a second one in the background.
func TestAListingWarmsTheSeedFromItsOwnAnswer(t *testing.T) {
	s, lister := tutorialSeeds(t)
	req := &webapi.ListDesignFilesRequest{Uri: "mount://tut/boards/gateway"}
	listed, err := lister.next.ListDesignFiles(context.Background(), req)
	if err != nil || len(listed.GetFiles()) == 0 {
		t.Fatalf("the gateway lists %d files: %v", len(listed.GetFiles()), err)
	}
	hook := warmSeeds(s)(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return connect.NewResponse(listed), nil
	})
	if _, err := hook(context.Background(), connect.NewRequest(req)); err != nil {
		t.Fatal(err)
	}
	waitKept(t, s)
	if n := lister.n.Load(); n != 0 {
		t.Errorf("warming from a listing listed the design %d more times, want 0", n)
	}
}

// A page's open names its design in several requests in a row. While one warm of a design is under
// way, another for the same design starts nothing (agni issue 2724).
func TestAWarmUnderWayForADesignStartsNoOther(t *testing.T) {
	s, lister := tutorialSeeds(t)
	lister.release = make(chan struct{})
	s.warm("tut", "boards/gateway")
	s.warm("tut", "boards/gateway")
	s.warm("tut", "boards/gateway")
	deadline := time.Now().Add(5 * time.Second)
	for lister.n.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	if n := lister.n.Load(); n != 1 {
		t.Errorf("three warms while one was under way listed the design %d times, want 1", n)
	}
	close(lister.release)
	waitKept(t, s)
	// The warm keeps its seed before it clears its mark, so the test waits for both. A warm made in
	// between finds the first still under way, and rightly lists nothing.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		s.mu.Lock()
		under := len(s.warming)
		s.mu.Unlock()
		if under == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the first warm never finished")
		}
	}

	// Once the first is done, a later warm lists again, since the files may have moved.
	s.warm("tut", "boards/gateway")
	for deadline := time.Now().Add(5 * time.Second); lister.n.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	if n := lister.n.Load(); n != 2 {
		t.Errorf("a warm after the first finished listed %d times in all, want 2", n)
	}
}
