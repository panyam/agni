package main

import (
	"os"
	"path/filepath"
	"testing"
)

// --renames keeps the renames agni diff recovered and leaves out the ones it assigned by near match
// (agni issue 1977).
func TestDiffRenamesKeepsOnlyExactRenames(t *testing.T) {
	p := filepath.Join(t.TempDir(), "renames.json")
	body := `{"report": {"nets": [
		{"kind": "renamed", "name": "CLK_IN", "oldName": "XTAL_IN"},
		{"kind": "renamed-approx", "name": "SDA2", "oldName": "SDA"},
		{"kind": "hard", "name": "I2C_SCL"}
	]}}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := diffRenames(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["XTAL_IN"] != "CLK_IN" {
		t.Errorf("renames = %v, want only XTAL_IN -> CLK_IN", got)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte(`[1, 2]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := diffRenames(bad); err == nil {
		t.Error("a file that is not agni diff's JSON was read as renames")
	}
}
