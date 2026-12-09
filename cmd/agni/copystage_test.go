package main

import (
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/service"
)

// The parts and the answer cache share one stage. At the answer cache's level the parts use its "br"
// encoder, so a worker never swaps. At another level the parts get an encoder of their own beside it
// (agni issue 2279).
func TestThePartsShareTheAnswerCachesEncoderOnlyAtItsLevel(t *testing.T) {
	for _, c := range []struct {
		level    int
		encoding string
		names    []string
	}{
		{service.DefaultPartCopyLevel, "br", []string{"br"}},
		{11, service.PartCopyEncoding, []string{"br", service.PartCopyEncoding}},
	} {
		stage, encoding := copyStage(2, c.level)
		var names []string
		for _, e := range stage.Encoders() {
			names = append(names, e.Name)
		}
		if encoding != c.encoding || !slices.Equal(names, c.names) || stage.Stats().Workers != 2 {
			t.Errorf("copyStage(2, %d) = encoders %v, parts on %q, %d workers; want %v, parts on %q, 2 workers", c.level, names, encoding, stage.Stats().Workers, c.names, c.encoding)
		}
	}
}

// --part-copy-level takes a brotli quality, from 0 to 11.
func TestServeRefusesAPartCopyLevelBrotliLacks(t *testing.T) {
	for _, level := range []string{"-1", "12"} {
		cmd := rootCmd()
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs([]string{"serve", "--addr", "192.0.2.1:0", "--part-copy-level", level})
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "want a brotli quality from 0 to 11") {
			t.Errorf("serve --part-copy-level %s = %v; want a refusal naming the range", level, err)
		}
	}
}
