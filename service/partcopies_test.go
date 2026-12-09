package service

import (
	"context"
	"testing"

	"github.com/panyam/goapplib/compress"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// Building a board's parts writes every brotli copy through the service's stage, so one worker sets
// up one encoder for the whole build rather than one per part (agni issue 2258). Each copy still
// decodes to its part, which openPart checks.
func TestABoardsPartsShareOneEncoder(t *testing.T) {
	svc, snap := jetsonPartsService(t)
	stage := compress.NewStage(compress.StageOptions{Workers: 1, Encoders: []compress.Encoder{PartCopyEncoder()}})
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
