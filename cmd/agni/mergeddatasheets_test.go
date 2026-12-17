package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// specFolder writes one PartSpec textproto into a fresh folder and returns the folder.
func specFolder(t *testing.T, spec string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lm1117.textproto"), []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A seeded folder and a workbench answer one part with different values. A design query reads both:
// the workbench fills what the folder lacks, and the folder wins where both state a value (agni issue
// 2706).
func TestTwoDatasheetServicesAnswerOnePartTogether(t *testing.T) {
	freshWorkspace(t)
	const head = `mpn: "LM1117" manufacturer: "Texas Instruments" device_class: "ldo"
docs { id: "ds" title: "%s" }
`
	seed := specFolder(t, strings.Replace(head, "%s", "Seeded", 1)+
		`parameters { symbol: "IOUT" limit_kind: LIMIT_KIND_RECOMMENDED_OPERATING value { max: 0.8 } unit: "A" prov { doc_ref: "ds" page: 3 method: "hand" confidence: 1 } }`)
	workbench := specFolder(t, strings.Replace(head, "%s", "Published", 1)+
		`parameters { symbol: "UVLO" limit_kind: LIMIT_KIND_RECOMMENDED_OPERATING value { max: 2.6 } unit: "V" prov { doc_ref: "ds" page: 5 method: "hand" confidence: 1 } }
parameters { symbol: "IOUT" limit_kind: LIMIT_KIND_RECOMMENDED_OPERATING value { max: 1.2 } unit: "A" prov { doc_ref: "ds" page: 4 method: "hand" confidence: 1 } }`)

	design := runCLI(t, queryCmd(), "testdata/conformance/regulator.passes.kicad_sch",
		"--datasheets", seed, "--datasheets", workbench,
		`component.mpn(?r, "LM1117"), param.max("LM1117", ?s, ?v) => ?r, ?s, ?v`)
	assertSeedAndWorkbench(t, design)

	// query --speclib reads the same two services with no design, and merges them the same way.
	speclib := runCLI(t, queryCmd(), "--speclib", "--datasheets", seed, "--datasheets", workbench,
		`param.max(?m, ?s, ?v) => ?m, ?s, ?v`)
	assertSeedAndWorkbench(t, speclib)
}

// assertSeedAndWorkbench checks a query table lists IOUT once at the seeded 0.8 and UVLO once.
func assertSeedAndWorkbench(t *testing.T, out string) {
	t.Helper()
	rows := 0
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || (f[1] != "IOUT" && f[1] != "UVLO") {
			continue
		}
		rows++
		if f[1] == "IOUT" && f[2] != "0.8" {
			t.Errorf("IOUT = %s, want the seeded folder's 0.8: %q", f[2], line)
		}
	}
	if !strings.Contains(out, "UVLO") {
		t.Errorf("the workbench's UVLO is missing, so the seeded folder hid it:\n%s", out)
	}
	if rows != 2 {
		t.Errorf("%d IOUT and UVLO rows, want one each:\n%s", rows, out)
	}
}
