package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"sync/atomic"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/encoding/protojson"
)

// countedCorpus serves the tutorial's params folder as a datasheet service URL and counts the
// requests it gets, so a test can tell a relay that dialled it from one that did not.
func countedCorpus(t *testing.T) (string, *atomic.Int64) {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project", "params"))
	if err != nil {
		t.Fatal(err)
	}
	inner := folderCorpus(t, dir)
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		inner.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &hits
}

// relayProject writes a project named relay that names datasheets, and returns the store over it.
func relayProject(t *testing.T, datasheets ...string) service.ProjectStore {
	t.Helper()
	dir := t.TempDir()
	yaml := "name: relay\ndatasheets:\n"
	for _, d := range datasheets {
		yaml += "  - " + d + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "project.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return projects.NewFSStore(projects.Tree{Mount: "m", FS: os.DirFS(dir)})
}

func relayGet(t *testing.T, h http.Handler, path string) (int, []byte) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+path, nil))
	b, _ := io.ReadAll(rec.Body)
	return rec.Code, b
}

// TestSpecsRelayListsAServiceTheProjectNames checks that the relay answers a datasheet service URL the
// project names with what the service lists (agni issue 2684).
func TestSpecsRelayListsAServiceTheProjectNames(t *testing.T) {
	named, hits := countedCorpus(t)
	h := specsRelayHandler(relayProject(t, named), nil, datasheetPool().Snapshot)

	code, body := relayGet(t, h, wasmengine.SpecsRelayPath("projects/relay", named))
	if code != http.StatusOK {
		t.Fatalf("relay of a named service: %d %s", code, body)
	}
	var snap parampb.ListPartSpecsResponse
	if err := protojson.Unmarshal(body, &snap); err != nil {
		t.Fatalf("the answer is not a ListPartSpecsResponse: %v", err)
	}
	var mpns []string
	for _, s := range snap.GetSpecs() {
		mpns = append(mpns, s.GetMpn())
	}
	sort.Strings(mpns)
	if len(mpns) != 2 || mpns[0] != "ACME-BUCK-3V3" || mpns[1] != "ACME-LDO-1V8" {
		t.Errorf("listed %v, want the tutorial's two parts [ACME-BUCK-3V3 ACME-LDO-1V8]", mpns)
	}
	if hits.Load() == 0 {
		t.Error("the relay answered without dialling the service")
	}
}

// TestSpecsRelayDialsNothingTheProjectDoesNotName checks that the server, which holds the team's
// token, never dials a URL on a caller's say-so. The named service is dialled, as a positive control
// for the counter, and the unnamed one never is.
func TestSpecsRelayDialsNothingTheProjectDoesNotName(t *testing.T) {
	named, namedHits := countedCorpus(t)
	other, otherHits := countedCorpus(t)
	store := relayProject(t, named)
	h := specsRelayHandler(store, nil, datasheetPool().Snapshot)

	if code, body := relayGet(t, h, wasmengine.SpecsRelayPath("projects/relay", named)); code != http.StatusOK {
		t.Fatalf("relay of a named service: %d %s", code, body)
	}
	if namedHits.Load() == 0 {
		t.Fatal("the named service was never dialled, so the counts below prove nothing")
	}

	for _, c := range []struct {
		why, path string
		want      int
	}{
		{"a URL the project does not name", wasmengine.SpecsRelayPath("projects/relay", other), http.StatusNotFound},
		{"a project the server does not have", wasmengine.SpecsRelayPath("projects/nope", other), http.StatusNotFound},
		{"a design's name in place of a project's", wasmengine.SpecsRelayPath("designs/relay", other), http.StatusNotFound},
		{"a project name that escapes its tree", wasmengine.SpecsRelayPath("projects/../relay", other), http.StatusNotFound},
		{"a file:// folder", wasmengine.SpecsRelayPath("projects/relay", "file:///etc"), http.StatusBadRequest},
		{"no url", wasmengine.SpecsRelayRoute + "?project=projects/relay", http.StatusBadRequest},
		{"no project", wasmengine.SpecsRelayRoute + "?url=" + other, http.StatusBadRequest},
	} {
		if code, body := relayGet(t, h, c.path); code != c.want {
			t.Errorf("%s: %d %s, want %d", c.why, code, body, c.want)
		}
	}

	before := namedHits.Load()
	deny := service.NewAccessGuard(denyMount{"m"}, "")
	if code, body := relayGet(t, specsRelayHandler(store, deny, datasheetPool().Snapshot), wasmengine.SpecsRelayPath("projects/relay", named)); code != http.StatusForbidden {
		t.Errorf("a caller who may not read the project: %d %s, want 403", code, body)
	}
	if n := namedHits.Load() - before; n != 0 {
		t.Errorf("the relay dialled the service %d times for a caller who may not read the project", n)
	}
	if n := otherHits.Load(); n != 0 {
		t.Errorf("the relay dialled a service no project named %d times", n)
	}
}

// denyMount is a SourceAccess that guards one mount and lets no caller read it.
type denyMount struct{ mount string }

func (d denyMount) Guarding(mount string) string {
	if mount == d.mount {
		return "github://acme/private"
	}
	return ""
}

func (denyMount) CanRead(context.Context, string) error { return service.ErrPermissionDenied }

// relayDesign writes a project named relay that names projectURL, and a design under it at
// boards/x that names designURL itself, and returns the store over both.
func relayDesign(t *testing.T, projectURL, designURL string) service.ProjectStore {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"project.yaml":         "name: relay\ndatasheets:\n  - " + projectURL + "\n",
		"boards/x/design.yaml": "name: x\nextends: ../../project.yaml\nentry: x.edn\ndatasheets:\n  - " + designURL + "\n",
		"boards/x/x.edn":       "",
	}
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return projects.NewFSStore(projects.Tree{Mount: "m", FS: os.DirFS(dir)})
}

// TestSpecsRelayListsAServiceTheDesignNames checks that the relay answers, for a design, a URL its
// own config names and one its project names, and dials nothing else (agni issue 2696).
func TestSpecsRelayListsAServiceTheDesignNames(t *testing.T) {
	fromProject, projectHits := countedCorpus(t)
	own, ownHits := countedCorpus(t)
	other, otherHits := countedCorpus(t)
	store := relayDesign(t, fromProject, own)
	h := specsRelayHandler(store, nil, datasheetPool().Snapshot)
	const design = "mount://m/boards/x"

	for _, u := range []string{own, fromProject} {
		code, body := relayGet(t, h, wasmengine.SpecsRelayDesignPath(design, u))
		if code != http.StatusOK {
			t.Fatalf("relay of %s for the design: %d %s", u, code, body)
		}
		var snap parampb.ListPartSpecsResponse
		if err := protojson.Unmarshal(body, &snap); err != nil || len(snap.GetSpecs()) != 2 {
			t.Errorf("relay of %s for the design: %d specs (%v), want the tutorial's two", u, len(snap.GetSpecs()), err)
		}
	}
	if ownHits.Load() == 0 || projectHits.Load() == 0 {
		t.Fatalf("dialled the design's service %d times and the project's %d, want both, so the counts below prove nothing", ownHits.Load(), projectHits.Load())
	}

	before := ownHits.Load()
	for _, c := range []struct {
		why, path string
		want      int
	}{
		{"a URL neither the design nor its project names", wasmengine.SpecsRelayDesignPath(design, other), http.StatusNotFound},
		{"the design's own URL asked for the project alone", wasmengine.SpecsRelayPath("projects/relay", own), http.StatusNotFound},
		{"a folder holding no design", wasmengine.SpecsRelayDesignPath("mount://m/elsewhere", own), http.StatusNotFound},
		{"a mount the server does not have", wasmengine.SpecsRelayDesignPath("mount://nope/boards/x", own), http.StatusNotFound},
		{"both a project and a design", wasmengine.SpecsRelayDesignPath(design, own) + "&project=projects/relay", http.StatusBadRequest},
	} {
		if code, body := relayGet(t, h, c.path); code != c.want {
			t.Errorf("%s: %d %s, want %d", c.why, code, body, c.want)
		}
	}
	deny := service.NewAccessGuard(denyMount{"m"}, "")
	if code, body := relayGet(t, specsRelayHandler(store, deny, datasheetPool().Snapshot), wasmengine.SpecsRelayDesignPath(design, own)); code != http.StatusForbidden {
		t.Errorf("a caller who may not read the design: %d %s, want 403", code, body)
	}
	if n := ownHits.Load() - before; n != 0 {
		t.Errorf("the relay dialled the design's service %d times after the positive control", n)
	}
	if n := otherHits.Load(); n != 0 {
		t.Errorf("the relay dialled a service nothing named %d times", n)
	}
}
