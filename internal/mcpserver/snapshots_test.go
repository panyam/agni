package mcpserver

import (
	"context"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// blockingIngester holds an ingest of slow until release closes, and answers any other at once.
type blockingIngester struct {
	slow    string
	release chan struct{}
	mu      sync.Mutex
	ingests map[string]int
}

func (b *blockingIngester) Ingest(_ context.Context, req *webapi.IngestRequest) (*webapi.Snapshot, error) {
	uri := req.GetSnapshot().GetUri()
	if uri == b.slow {
		<-b.release
	}
	b.mu.Lock()
	b.ingests[uri]++
	b.mu.Unlock()
	return &webapi.Snapshot{Name: "snapshots/" + uri, Uri: uri}, nil
}

func (b *blockingIngester) DeleteSnapshot(context.Context, *webapi.DeleteSnapshotRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// A design being read holds up questions about itself and no other, and two questions about one
// design still read it once (agni issue 1121).
func TestReadingOneDesignDoesNotHoldUpAnother(t *testing.T) {
	a, _ := mounts.ParseURI("mount://m/a.edn")
	b, _ := mounts.ParseURI("mount://m/b.edn")
	ing := &blockingIngester{slow: a.String(), release: make(chan struct{}), ingests: map[string]int{}}
	d := newDesigns(ing)

	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := d.snapshot(context.Background(), a); err != nil {
				t.Error(err)
			}
		}()
	}
	done := make(chan error, 1)
	go func() {
		time.Sleep(20 * time.Millisecond) // let both questions about a start reading it
		_, err := d.snapshot(context.Background(), b)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		close(ing.release)
		t.Fatal("a question about b waited for a's read")
	}
	close(ing.release)
	wg.Wait()
	if n := ing.ingests[a.String()]; n != 1 {
		t.Errorf("a was ingested %d times for two questions, want once", n)
	}
}

// recordingIngester keeps the snapshot definition each ingest asked for.
type recordingIngester struct{ asked []*webapi.Snapshot }

func (r *recordingIngester) Ingest(_ context.Context, req *webapi.IngestRequest) (*webapi.Snapshot, error) {
	r.asked = append(r.asked, req.GetSnapshot())
	return &webapi.Snapshot{Name: "snapshots/x"}, nil
}

func (r *recordingIngester) DeleteSnapshot(context.Context, *webapi.DeleteSnapshotRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// A stored design named designs/{design} reads by its name, so it reads under its project and with
// the parts the server prepared, and a file in a mount still reads by its path.
func TestAStoredDesignReadsByItsName(t *testing.T) {
	r := &recordingIngester{}
	d := newDesigns(r)
	for _, name := range []string{"designs/jetson@3", "uploads/jetson/abc/board.kicad_sch"} {
		u, err := designURI(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.snapshot(context.Background(), u); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.asked) != 2 {
		t.Fatalf("ingested %d times; want 2", len(r.asked))
	}
	if got := r.asked[0]; got.GetDesign() != "designs/jetson@3" || got.GetUri() != "" {
		t.Errorf("designs/jetson@3 ingested as design %q, uri %q; want design designs/jetson@3 and no uri", got.GetDesign(), got.GetUri())
	}
	if got := r.asked[1]; got.GetDesign() != "" || got.GetUri() != "mount://uploads/jetson/abc/board.kicad_sch" {
		t.Errorf("a mount path ingested as design %q, uri %q; want its mount:// uri", got.GetDesign(), got.GetUri())
	}
}
