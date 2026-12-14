package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/paramtest"

	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
)

// copyWithoutParams copies the properties project into a temp folder with its params folder and its
// params: line removed, so a datasheet claim can only come from the server's corpus.
func copyWithoutParams(t *testing.T) string {
	t.Helper()
	src := "../../examples/properties-project"
	dst := filepath.Join(t.TempDir(), "properties")
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if rel == "params" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if rel == "project.yaml" {
			data = []byte(strings.Replace(string(data), "\ndatasheets: [file://./params]\n", "\n", 1))
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// sortedLines is out's lines in order, for comparing two tables row by row.
func sortedLines(out string) []string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	slices.Sort(lines)
	return lines
}

// agni serve --params-url pointed at a datasheet service over the properties project's params
// folder gives rev 1 the same counting claims as the project's own params: folder. The copy has no
// params folder, so its datasheet claims come through the service (agni issue 2474).
func TestParamsURLOverTheStubMatchesTheProjectsParams(t *testing.T) {
	stub := folderCorpus(t, "../../examples/properties-project/params")
	bare := copyWithoutParams(t)
	args := []string{"--claims", "counts", "--format", "csv"}

	if own := runRoot(t, append([]string{"explain", filepath.Join(bare, "boards/rev-1")}, args...)...); strings.Contains(own, "datasheet:") {
		t.Fatalf("the copy without params lists a datasheet claim, so the stub would prove nothing:\n%s", own)
	}
	want := sortedLines(runRoot(t, append([]string{"explain", "../../examples/properties-project/boards/rev-1"}, args...)...))
	served := serveViewer(t, viewerOpts{datasheets: []string{stub.URL}, uploadsDir: t.TempDir(), uploadMaxBytes: 1 << 26})
	got := sortedLines(runRoot(t, append([]string{"explain", filepath.Join(bare, "boards/rev-1"), "--remote", served}, args...)...))

	datasheet := 0
	for _, l := range want {
		if strings.Contains(l, "datasheet:") {
			datasheet++
		}
	}
	if datasheet < 10 {
		t.Fatalf("the project's own params gave %d datasheet claims, want at least 10", datasheet)
	}
	if !slices.Equal(got, want) {
		t.Errorf("claims through --params-url differ from the project's params\n got: %v\nwant: %v", got, want)
	}
}

// folderCorpus serves the PartSpecs in dir over PartSpecService, as agnids params serve does, so an
// engine test can be a datasheet service's client without the datasheet module.
func folderCorpus(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	store, err := paramtest.NewFolder(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(paramconnect.NewPartSpecServiceHandler(service.NewPartSpecService(store), server.CodedErrors()))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}
