package agni_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// protos/protokit/core/v1/options.proto is a copy of protokit's, so the client generators and the C++
// client's protoc find it beside agni's protos (agni issue 2314). Go code imports protokit's own
// generated package for it, which registers the descriptor from protokit's copy. A copy that drifts
// from the protokit version go.mod pins would give the two languages different annotations.
func TestProtokitOptionsMatchThePinnedModule(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}} {{.Version}}", "github.com/panyam/protokit").Output()
	if err != nil {
		t.Fatalf("go list github.com/panyam/protokit: %v", err)
	}
	dir, version, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	const rel = "protos/protokit/core/v1/options.proto"
	want, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(rel)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from protokit %s's copy; copy it again from %s and regenerate",
			rel, version, filepath.Join(dir, rel))
	}
}
