package main

import (
	"bytes"
	"context"
	"testing"

	"github.com/panyam/goapplib/compress"

	"github.com/panyam/agni/service"
)

// The profile reads a server's live heap once its compression stage has let its encoders go, as the
// server's own --diagnostics line, read a second later, sees it (agni issue 2258).
func TestTheProfileReadsTheLiveHeapOnceTheStageIsQuiet(t *testing.T) {
	stage := compress.NewStage(compress.StageOptions{Workers: 1, Encoders: []compress.Encoder{service.CopyEncoder()}})
	if _, err := stage.Compress(context.Background(), "br", bytes.Repeat([]byte("part "), 1<<16)); err != nil {
		t.Fatal(err)
	}
	if held := stage.Stats().Held; held != 1 {
		t.Fatalf("the stage holds %d encoders after a copy, want 1, so this test checks nothing", held)
	}
	s := &profileServer{}
	s.stage.Store(stage)
	s.live(0)
	if held := stage.Stats().Held; held != 0 {
		t.Errorf("the profile read the live heap with the stage holding %d encoders", held)
	}
}
