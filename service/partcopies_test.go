package service

import (
	"bytes"
	"context"
	"io"
	"math/rand"
	"runtime"
	"testing"

	"github.com/andybalholm/brotli"
	"github.com/panyam/goapplib/compress"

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

func copyStage(workers int) *compress.Stage {
	return compress.NewStage(compress.StageOptions{Workers: workers, Encoders: []compress.Encoder{CopyEncoder()}})
}

// Building a board's parts writes every brotli copy through the service's stage, so one worker sets
// up one encoder for the whole build rather than one per part (agni issue 2258). Each copy still
// decodes to its part, which openPart checks.
func TestABoardsPartsShareOneEncoder(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	stage := copyStage(1)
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
	if n := stage.Stats().Made; n != 1 {
		t.Errorf("%d copies set up %d encoders, want one", copies, n)
	}
}

// A copy's encoder works over a small window, since a brotli encoder at the default window sets up
// about 150 MiB for a 4 MiB part (agni issue 2258). The pour board's largest parts are about 4 MiB,
// so the window sets the stage's peak. Over a 256 KiB window the same copy needs about 14 MiB.
func TestAPartsCopyEncoderStaysSmallOnALargePart(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	in := make([]byte, 4<<20)
	for i := range in {
		in[i] = byte(r.Intn(16))
	}
	stage := copyStage(1)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	out, err := stage.Compress(context.Background(), partEncoding, in)
	if err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if !bytes.Equal(unbrotli(t, out), in) {
		t.Fatal("the copy does not decode to its input")
	}
	if got := float64(after.TotalAlloc-before.TotalAlloc) / (1 << 20); got > 40 {
		t.Errorf("one 4 MiB copy allocated %.1f MiB, want at most 40", got)
	}
}
