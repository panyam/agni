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
	"github.com/panyam/goapplib/storage/blobs"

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
	svc.WithCompressStage(stage, partEncoding)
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

// On a stage that also holds the answer cache's "br" at level 5, the parts' copies are written by
// the encoder WithCompressStage names, at its own level, and stored as "br" (agni issue 2279).
func TestAPartsCopyIsWrittenAtTheLevelItsEncoderNames(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	stage := compress.NewStage(compress.StageOptions{Workers: 1, Encoders: []compress.Encoder{CopyEncoder(), PartCopyEncoder(11)}})
	svc.WithCompressStage(stage, PartCopyEncoding)
	ctx := context.Background()
	resp, err := svc.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	at11 := compress.NewStage(compress.StageOptions{Workers: 1, Encoders: []compress.Encoder{compress.Brotli(11, partCopyWindow)}})
	at5 := copyStage(1)
	checked := 0
	for _, ref := range catalogRefs(resp.GetBoard()) {
		if len(ref.GetEncodings()) == 0 {
			continue
		}
		raw := readPart(t, svc, ref.GetHash(), "")
		stored := readPart(t, svc, ref.GetHash(), "br")
		want, err := at11.Compress(ctx, "br", raw)
		if err != nil {
			t.Fatal(err)
		}
		fast, err := at5.Compress(ctx, "br", raw)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(want, fast) {
			continue
		}
		if !bytes.Equal(stored, want) {
			t.Errorf("part %s's copy is %d bytes, want the %d level 11 writes (level 5 writes %d)", ref.GetHash(), len(stored), len(want), len(fast))
		}
		checked++
	}
	if checked < 3 {
		t.Fatalf("only %d parts differ between levels 5 and 11, so this test checks little", checked)
	}
}

// readPart reads a part's bytes, or its copy in encoding when that is not empty.
func readPart(t *testing.T, svc *DesignViewService, hash, encoding string) []byte {
	t.Helper()
	ctx := context.Background()
	var rc io.ReadCloser
	var err error
	if encoding == "" {
		rc, err = svc.Parts().Open(ctx, blobs.Hash(hash))
	} else {
		rc, _, err = svc.Parts().OpenEncoded(ctx, blobs.Hash(hash), encoding)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
