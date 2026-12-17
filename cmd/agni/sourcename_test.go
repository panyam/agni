package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/goapplib/storage/mounts"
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

// A server names a file in a GitHub mount by its path in the repo, for a mount snapshotted whole and
// for a lazy one, and naming it builds no other mount's view (agni issue 2704). Before, the file
// fell to the CLI's workspace, which holds no runtime mount, and kept its base name alone.
func TestServedSourceFileIsRepoRelativeForAGitHubMount(t *testing.T) {
	freshWorkspace(t)
	for _, tc := range []struct {
		name   string
		limits mounts.Limits
	}{{"whole", mounts.Limits{}}, {"lazy", mounts.Limits{MaxBytes: 70}}} {
		t.Run(tc.name, func(t *testing.T) {
			gh, _ := jetsonRepo(t)
			dir := t.TempDir()
			uploads := filepath.Join(dir, "uploads")
			s := startRuntimeMounts(t, filepath.Join(dir, "store"), uploads, gh.URL, tc.limits)
			ctx := context.Background()
			for _, name := range []string{"jetson", "other"} {
				if _, err := s.ws.CreateMount(ctx, &webapi.CreateMountRequest{Name: name, Source: "github://antmicro/jetson-orin-baseboard"}); err != nil {
					t.Fatal(err)
				}
			}
			other := filepath.Join(uploads, mountset.SnapshotsDir, "other")
			if err := os.RemoveAll(other); err != nil {
				t.Fatal(err)
			}
			d, err := servedHost(s.table, nil).Design(ctx, mounts.URI{Mount: "jetson", Path: "hw/board.kicad_sch"})
			if err != nil {
				t.Fatal(err)
			}
			if got := d.GetProv().GetSourceFile(); got != "hw/board.kicad_sch" {
				t.Errorf("the design names its file %q; want hw/board.kicad_sch", got)
			}
			if _, err := os.Stat(other); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("naming a file in jetson built other's view: %v", err)
			}
			// Positive control: resolving a file in other does build its view.
			if _, err := s.table.Resolve(mounts.URI{Mount: "other", Path: "hw/board.kicad_sch"}); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(other); err != nil {
				t.Fatalf("resolving a file in other left no view: %v", err)
			}
		})
	}
}
