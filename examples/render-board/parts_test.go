package main

import (
	"context"
	"io"
	"testing"
)

// The parts step serves the bundled board's largest part to a fetch with its token, as its brotli
// copy to one that accepts br, and to no fetch without a token (agni issue 2237).
func TestThePartsStepServesAPartOnlyWithItsToken(t *testing.T) {
	got, err := serveParts(context.Background(), io.Discard, "../common/boards", "demo-board.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	want := []partFetch{{status: 200, encoding: "plain"}, {status: 200, encoding: "br"}, {status: 403, encoding: "plain"}}
	if len(got) != len(want) {
		t.Fatalf("%d fetches, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].status != w.status || got[i].encoding != w.encoding {
			t.Errorf("the fetch %s got %d %s, want %d %s", got[i].what, got[i].status, got[i].encoding, w.status, w.encoding)
		}
	}
	if got[1].bytes >= got[0].bytes {
		t.Errorf("the br copy is %d bytes, the part %d; want the copy smaller", got[1].bytes, got[0].bytes)
	}
}
