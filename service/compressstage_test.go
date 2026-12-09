package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/andybalholm/brotli"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

func unbrotli(t *testing.T, b []byte) []byte {
	t.Helper()
	out, err := io.ReadAll(brotli.NewReader(bytes.NewReader(b)))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A worker reuses its encoder for every job that comes while it is busy, and drops it once none has
// come for its idle spell (agni issue 2258). The next job after that sets one up again.
func TestACompressStageReusesItsEncoderAndDropsItWhenIdle(t *testing.T) {
	s := NewCompressStage(1, partCopyLevel)
	s.idle = 50 * time.Millisecond
	t.Cleanup(s.Close)
	ctx := context.Background()
	for i := range 8 {
		in := bytes.Repeat([]byte(fmt.Sprintf("part %d ", i)), 1000+i)
		out, err := s.Compress(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(unbrotli(t, out), in) {
			t.Fatalf("copy %d does not decode to its input", i)
		}
	}
	if n := s.made.Load(); n != 1 {
		t.Errorf("eight copies in a row set up %d encoders, want one", n)
	}
	deadline := time.Now().Add(5 * time.Second)
	for s.held.Load() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("an idle stage still holds %d encoders", s.held.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := s.Compress(ctx, []byte("again")); err != nil {
		t.Fatal(err)
	}
	if n := s.made.Load(); n != 2 {
		t.Errorf("a copy after the idle spell set up %d encoders in all, want a second one", n)
	}
}

// However many callers send copies at once, a stage holds no more encoders than its workers.
func TestACompressStageHoldsNoMoreEncodersThanWorkers(t *testing.T) {
	s := NewCompressStage(2, partCopyLevel)
	t.Cleanup(s.Close)
	ctx := context.Background()
	var wg sync.WaitGroup
	var most int64
	var mu sync.Mutex
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			mu.Lock()
			most = max(most, s.held.Load())
			mu.Unlock()
		}
	}()
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Compress(ctx, bytes.Repeat([]byte{byte(i)}, 200_000)); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	close(stop)
	mu.Lock()
	defer mu.Unlock()
	if most > 2 || most == 0 {
		t.Errorf("sixteen callers at once had the stage hold up to %d encoders, want one or two", most)
	}
	if n := s.made.Load(); n > 2 {
		t.Errorf("sixteen copies back to back set up %d encoders, want at most two", n)
	}
}

// Building a board's parts writes every brotli copy through the service's stage, so one worker sets
// up one encoder for the whole build rather than one per part (agni issue 2258). Each copy still
// decodes to its part, which openPart checks.
func TestABoardsPartsShareOneEncoder(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	stage := NewCompressStage(1, partCopyLevel)
	t.Cleanup(stage.Close)
	svc.WithCompressStage(stage)
	resp, err := svc.GetParts(context.Background(), &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	copies := 0
	for _, ref := range catalogRefs(resp.GetBoard()) {
		if len(ref.GetEncodings()) > 0 {
			copies++
		}
		openPart(t, svc, ref)
	}
	if copies < 10 {
		t.Fatalf("the board has %d parts with a brotli copy, want its layers' and more, so this test checks little", copies)
	}
	if n := stage.made.Load(); n != 1 {
		t.Errorf("%d copies set up %d encoders, want one", copies, n)
	}
}
