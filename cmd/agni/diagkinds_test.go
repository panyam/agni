package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A server's --diagnostics interval line names what its cache holds by kind (agni issue 2342). After
// a check, a server without parts holds the drawing it placed the findings with, and one with parts
// holds none, since it placed them from the sheets' index part (agni issue 2334).
func TestAnIntervalLineNamesTheDrawingACheckLeftHeld(t *testing.T) {
	ctx := context.Background()
	for _, parts := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "diag.jsonl")
		s := serveAnswers(t, viewerOpts{extraMounts: tutorialMount(t), parts: parts, diagnostics: &diagnosticsConfig{path: path, every: time.Second}})
		snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
		check := webapiconnect.NewCheckServiceClient(http.DefaultClient, s.url)
		snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://tut/boards/gateway"}}))
		if err != nil {
			t.Fatal(err)
		}
		run, err := check.CheckDesign(ctx, connect.NewRequest(&webapi.CheckDesignRequest{Snapshot: snap.Msg.GetName()}))
		if err != nil {
			t.Fatal(err)
		}
		if len(run.Msg.GetFindings()) == 0 {
			t.Fatal("the check found nothing, so nothing was placed on a sheet")
		}
		after := time.Now().Unix()
		var last *feedback.IntervalLine
		for range 60 {
			if last = lastIntervalAfter(t, path, after); last != nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if last == nil {
			t.Fatalf("parts %v: no interval line ended after the check", parts)
		}
		geometry := last.CacheKinds["geometry"]
		if parts && geometry != 0 {
			t.Errorf("with parts, the line says the cache holds %d bytes of drawing after the check; want none", geometry)
		}
		if !parts && geometry == 0 {
			t.Errorf("without parts, the line names no drawing held after the check (kinds %v), so it can't tell one apart", last.CacheKinds)
		}
		s.stop()
	}
}

// lastIntervalAfter is the last interval line in path that ended after since, in whole seconds, or
// nil when none has yet.
func lastIntervalAfter(t *testing.T, path string, since int64) *feedback.IntervalLine {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var last *feedback.IntervalLine
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var l feedback.IntervalLine
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Kind != feedback.DiagInterval || l.Time <= since {
			continue
		}
		last = &l
	}
	return last
}
