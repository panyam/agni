// Package agnidstest builds the agnids binary for a test that starts a datasheet service over a
// folder (agni issue 2523). It builds from the datasheet module in this checkout, so a test runs the
// agnids its tree holds, never one on the PATH.
package agnidstest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Build compiles agnids into dir and returns its path. The datasheet module is found from this
// file's own place in the checkout, so any test package can call it.
func Build(dir string) (string, error) {
	_, self, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("agnidstest: no caller to find the checkout from")
	}
	module := filepath.Join(filepath.Dir(self), "..", "..", "..", "datasheet")
	// Windows runs only a .exe (agni issue 2582). datasheets.ExeName says the same, and importing it
	// here would make a cycle with datasheets' own tests.
	name := "agnids"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	out := filepath.Join(dir, name)
	build := exec.Command("go", "build", "-o", out, "./cmd/agnids") // #nosec G204 -- go itself, building this checkout's agnids into a test folder
	build.Dir = module
	if b, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building agnids in %s: %v\n%s", module, err, b)
	}
	return out, nil
}

// Setenv builds agnids into a new temporary folder and names it in $AGNI_AGNIDS for the process, so
// agni's datasheet pool finds it. It returns a cleanup that removes the folder. A TestMain calls it
// before m.Run.
func Setenv() (func(), error) {
	dir, err := os.MkdirTemp("", "agnids-")
	if err != nil {
		return nil, err
	}
	bin, err := Build(dir)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	if err := os.Setenv("AGNI_AGNIDS", bin); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return func() { _ = os.RemoveAll(dir) }, nil
}
