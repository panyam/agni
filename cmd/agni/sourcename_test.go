package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// A server names a finding's file by its path in the mount that serves it, for a mount no --mount
// flag declared too, such as one --mount-root found or a caller composed (agni issue 2691). The CLI's
// workspace holds only the flags' mounts, and naming through it gave such a file its base name alone.
func TestServedSourceFileIsMountRelativeForAnUndeclaredMount(t *testing.T) {
	freshWorkspace(t)
	s := serveAnswers(t, viewerOpts{extraMounts: wireMount(t)})
	addr := s.url[len("http://"):]
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if got := callConnectJSON(t, ctx, addr, wireCalls[1]); got.Error != nil {
		t.Fatalf("ingest: %+v", got.Error)
	}
	got := callConnectJSON(t, ctx, addr, wireCalls[3])
	if got.Error != nil {
		t.Fatalf("check: %+v", got.Error)
	}
	var rep struct {
		Findings []struct {
			Provenance struct {
				SourceFile string `json:"sourceFile"`
			} `json:"provenance"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(got.Response, &rep); err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, f := range rep.Findings {
		files = append(files, f.Provenance.SourceFile)
	}
	if len(files) == 0 {
		t.Fatalf("the check found nothing, so its names prove nothing: %.300s", got.Response)
	}
	for _, f := range files {
		if f != "boards/jetson-cut/jetson-cut.kicad_sch" {
			t.Errorf("a finding names %q, want boards/jetson-cut/jetson-cut.kicad_sch, its path in the mount", f)
		}
	}
}
