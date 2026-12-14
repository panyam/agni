package main

import (
	"context"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/paramclient"
)

// The stub serves a project's params folder over PartSpecService, and the client agni serve
// --params-url uses reads it back: a seeded part answers, an unseeded one is absent, and a folder
// without an index is at generation 1 (agni issue 2474).
func TestParamsServeAnswersPartSpecService(t *testing.T) {
	h, _, err := partSpecHandler("file://../../examples/properties-project/params")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := paramclient.New(srv.URL, "")
	specs, gen, err := c.BatchGet(context.Background(), []string{"syn-buck-3v3", "NOT-SEEDED"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || specs[0].GetMpn() != "SYN-BUCK-3V3" || gen != 1 {
		t.Errorf("BatchGet = %d specs at generation %d, want SYN-BUCK-3V3 alone at 1", len(specs), gen)
	}
	if g, err := c.Generation(context.Background()); err != nil || g != 1 {
		t.Errorf("Generation = %d, %v, want 1", g, err)
	}
}

// A bucket URL is refused by name, since this stub reads folders only.
func TestParamsServeRefusesABucket(t *testing.T) {
	_, _, err := partSpecHandler("s3://corpus/specs")
	if err == nil || !strings.Contains(err.Error(), "2481") {
		t.Errorf("an s3:// source = %v, want a refusal naming agni issue 2481", err)
	}
}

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
			data = []byte(strings.Replace(string(data), "\nparams: [params]\n", "\n", 1))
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

// agni serve --params-url pointed at agni params serve over the properties project's params folder
// gives rev 1 the same counting claims as the project's own params: folder. The copy has no params
// folder, so its datasheet claims come through the stub (agni issue 2474).
func TestParamsURLOverTheStubMatchesTheProjectsParams(t *testing.T) {
	h, _, err := partSpecHandler("../../examples/properties-project/params")
	if err != nil {
		t.Fatal(err)
	}
	stub := httptest.NewServer(h)
	defer stub.Close()
	bare := copyWithoutParams(t)
	args := []string{"--claims", "counts", "--format", "csv"}

	if own := runRoot(t, append([]string{"explain", filepath.Join(bare, "boards/rev-1")}, args...)...); strings.Contains(own, "datasheet:") {
		t.Fatalf("the copy without params lists a datasheet claim, so the stub would prove nothing:\n%s", own)
	}
	want := sortedLines(runRoot(t, append([]string{"explain", "../../examples/properties-project/boards/rev-1"}, args...)...))
	served := serveViewer(t, viewerOpts{paramsURL: stub.URL, uploadsDir: t.TempDir(), uploadMaxBytes: 1 << 26})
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
