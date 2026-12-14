package constraints

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// repoRoot is two levels up from internal/constraints. Every check here reads the tree rather than
// the package graph alone, so it needs the module root rather than a package path.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root := filepath.Join(wd, "..", "..")
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("go.mod not found at %s: %v", root, err)
	}
	return root
}

// engineSources returns every non-test .go file in the tiers a sweep covers, plus the root package's
// own files. The root is listed explicitly rather than walked, because walking it would pull in
// web/, docsite/ and every example module.
func engineSources(t *testing.T, root string) []string {
	t.Helper()
	out, err := filepath.Glob(filepath.Join(root, "*.go"))
	if err != nil {
		t.Fatalf("glob %s: %v", root, err)
	}
	out = slices.DeleteFunc(out, func(f string) bool { return strings.HasSuffix(f, "_test.go") })
	for _, tier := range []string{"core", "stdlib", "readers", "internal", "cmd", "service", "datasheet", "intake", "mountset", "census"} {
		out = append(out, nonTestSources(t, filepath.Join(root, tier))...)
	}
	return out
}

// nonTestSources returns every .go file under dir that is not a test file.
func nonTestSources(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		out = append(out, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return out
}

// C6: each reader declares its fidelity, in the package doc of the file that owns Read.
//
// The declaration is a comment rather than a type, because it has to say something in prose. It
// names WHICH subset survives the read and what is dropped. A `Fidelity` enum would record the word
// "lossy-bounded" and none of the bound. This test asserts the line exists, and a machine can check
// that half. A review decides whether the stated bound is true.
//
// This test exists because readers/telesis shipped without one in August 2026 and nothing said so.
// The constraint had had no Verify at all since it was written.
func TestC6EveryReaderDeclaresFidelity(t *testing.T) {
	root := repoRoot(t)
	entries, err := os.ReadDir(filepath.Join(root, "readers"))
	if err != nil {
		t.Fatalf("read readers/: %v", err)
	}
	for _, e := range entries {
		// formats is the registry and the loader, not a reader; it parses nothing itself.
		if !e.IsDir() || e.Name() == "formats" {
			continue
		}
		dir := filepath.Join(root, "readers", e.Name())
		found := false
		for _, f := range nonTestSources(t, dir) {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("read %s: %v", f, err)
			}
			if strings.Contains(string(b), "Fidelity:") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("readers/%s declares no fidelity contract (C6): no non-test file carries a "+
				"`// Fidelity: ...` line stating which subset the read preserves", e.Name())
		}
	}
}

// C20: convention interpretation is left-shifted to ingestion, so the check path reads the stamped
// fact rather than re-running name matching per entity per rule.
//
// The sweep looks for the process-wide ACTIVE vocabulary. A rule reaches for that spelling when it
// wants to ask "is this ground" and does not know the model already answers it. That one call holds
// two violations. The convention matching runs in the hot path (C20), and the vocabulary arrives as
// ambient state rather than travelling with the run (C22). Read it off the model instead, through
// m.IsGroundNet, m.IsRailNet or check.NetHasRole. Those trust ir.Net.roles and fall back to THIS
// model's lexicon for an IR that skipped the loader.
//
// This sweep would have caught one call site, stdlib/rules/intent/protections.go. Its groundRefs
// matched ground net names itself. Both left-shift tickets (WS3-071, WS3-072) had merged by then,
// and the constraint's Verify still read "becomes checkable once those land".
func TestC20CheckPathReadsStampedFacts(t *testing.T) {
	root := repoRoot(t)
	// check.ActiveRoleVocab and friends are aliases of the classify originals, so both spellings
	// reach the same package-level state and both have to be named here.
	forbidden := []string{"classify.Active", "check.Active"}
	for _, tier := range []string{"stdlib/rules", "stdlib/relations"} {
		for _, f := range nonTestSources(t, filepath.Join(root, tier)) {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("read %s: %v", f, err)
			}
			rel, _ := filepath.Rel(root, f)
			for _, bad := range forbidden {
				if strings.Contains(string(b), bad) {
					t.Errorf("%s calls %s (C20/C22): the check path reads the role and class facts "+
						"stamped at ingestion, through the model (m.IsGroundNet, m.IsRailNet, "+
						"check.NetHasRole), not the process-wide vocabulary", rel, bad)
				}
			}
		}
	}
}

// C20 again, for core/check itself, where a helper taking a Model has the same reason to ask it.
// BoardSource read the process-wide vocabulary until agni 1284, so a project's convention never
// reached it. The listed files hold the package-level fallbacks for code with no Model in hand. Each
// has to still match, or the sweep could be matching nothing.
func TestC20CheckHelpersAskTheModel(t *testing.T) {
	root := repoRoot(t)
	allowed := map[string]bool{
		"core/check/aliases.go":   false,
		"core/check/guards.go":    false,
		"core/check/query.go":     false,
		"core/check/rolenames.go": false,
	}
	entries, err := filepath.Glob(filepath.Join(root, "core/check/*.go"))
	if err != nil {
		t.Fatalf("glob core/check: %v", err)
	}
	for _, f := range entries {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if !strings.Contains(string(b), "classify.Active") {
			continue
		}
		rel, _ := filepath.Rel(root, f)
		rel = filepath.ToSlash(rel)
		if _, ok := allowed[rel]; !ok {
			t.Errorf("%s reads classify.Active* (C20/C22): a helper with a Model in hand asks it "+
				"(m.IsFeedbackName, m.IsRailNet), so a project's convention reaches the answer", rel)
			continue
		}
		allowed[rel] = true
	}
	for rel, seen := range allowed {
		if !seen {
			t.Errorf("%s no longer reads classify.Active*, so take it off this allowlist", rel)
		}
	}
}

// C12: render style is injectable data, so the render layer carries no bare colour or font literal.
//
// The sweep is narrower than the constraint's prose in two ways, both deliberate. Test files are
// excluded, because a test asserting that a custom style reaches the output has to name a colour to
// assert on. And it matches `font-family=` rather than the bare word, because the renderers pass
// "font-family" to svg.A as an ATTRIBUTE NAME with style.Font as the value. That call obeys the rule
// rather than breaking it. Until the audit, the Verify in CONSTRAINTS.md matched the bare word and
// returned two dozen hits on a clean tree.
func TestC12RenderLayerHasNoStyleLiterals(t *testing.T) {
	root := repoRoot(t)
	for _, f := range nonTestSources(t, filepath.Join(root, "core", "render")) {
		// style.go IS the one source of truth, so the literals belong there.
		if filepath.Base(f) == "style.go" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		rel, _ := filepath.Rel(root, f)
		for i, line := range strings.Split(string(b), "\n") {
			if styleLiteral.MatchString(line) {
				t.Errorf("%s:%d carries a colour or font literal (C12): %q. Resolve it from "+
					"render.Style so the SVG and WebGL paths agree by construction.",
					rel, i+1, strings.TrimSpace(line))
			}
		}
	}
}

var styleLiteral = regexp.MustCompile(`"#[0-9a-fA-F]{3,8}"|font-family=`)

// C24: a datasheet parameter is compared in SI base units, converted in one place, so the RAW unit a
// vendor printed is read only inside core/param.
//
// This is a ratchet rather than a clean sweep, the same shape hack/ir_model_baseline.txt uses for
// C19. A grep can express "nothing reads p.Unit", but the invariant that matters is "nothing
// COMPARES on p.Unit". Both sites below read the printed unit to PUBLISH it. The param.unit relation
// and `agni params` exist to publish it, and neither site compares anything.
//
// A new site failing here is one of two things. If it compares, it is the bug the constraint
// exists for, and the fix is to convert through core/param first. If it displays, add it
// here, and that addition is the review moment the constraint is asking for.
func TestC24RawUnitIsReadOnlyToDisplay(t *testing.T) {
	allowed := map[string]bool{
		// the param.unit relation, holding what the vendor actually printed beside the converted
		// number
		"stdlib/relations/facts.go": true,
		// the parameters table `agni params <mpn>` prints
		"cmd/agni/params.go": true,
		// a proposal carries the unit the vendor printed, unchanged, for the person confirming it
		// to read beside the cited cell (agni issue 261)
		"datasheet/candidate/derived.go": true,
	}
	root := repoRoot(t)
	for _, f := range engineSources(t, root) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		rel := filepath.ToSlash(mustRel(t, root, f))
		// core/param IS the one place, and it reads the raw unit by definition. The conversion to SI
		// base units happens there, and every other tier compares through it.
		if strings.HasPrefix(rel, "core/param/") || allowed[rel] || !rawUnitRead.Match(b) {
			continue
		}
		t.Errorf("%s reads a parameter's printed unit (C24). A COMPARISON converts through "+
			"core/param first; a DISPLAY belongs in this test's allowlist.", rel)
	}
}

var rawUnitRead = regexp.MustCompile(`\bp\.(Unit\b|GetUnit\(\))`)

// C22: an artifact is named by a single URI, so the web API carries no locator the callee resolves.
//
// A `mount` + `path` pair, or a bare `*_path` / `*_ref` field, is a half-resolved locator. The caller
// resolves part of it and the callee finishes it. That shape let a config mean one thing to the CLI
// and another to the service. `ref_des` and `cell_refs` are domain names rather than locators and do
// not match, because the rule is about the exact `_path` / `_ref` suffix.
func TestC22WebAPICarriesNoLocatorPair(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "protos", "agni", "v1", "webapi")
	files, err := filepath.Glob(filepath.Join(dir, "*.proto"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no protos under %s (%v), so this check proves nothing", dir, err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		rel, _ := filepath.Rel(root, f)
		for i, line := range strings.Split(string(b), "\n") {
			code, _, _ := strings.Cut(line, "//")
			if locatorField.MatchString(code) {
				t.Errorf("%s:%d declares a locator field (C22): %q. An artifact travels as one "+
					"`uri` (or `*_uri` where a message names more than one), never as a mount plus a "+
					"path the callee resolves.", rel, i+1, strings.TrimSpace(line))
			}
		}
	}
}

var locatorField = regexp.MustCompile(`^\s*(repeated\s+|optional\s+)?[A-Za-z0-9_.]+\s+[a-z0-9_]*_(path|ref)\s*=\s*[0-9]+`)

// C25: a run's recorded provenance is derived from the resolved overlay, never from the caller's
// flags, so exactly one non-test site builds the RunConfig a results document records.
//
// Test files are excluded because a fixture legitimately builds a document to render
// (core/results/results_test.go); the rule is about who WRITES a run's record.
func TestC25RunConfigHasOneWriter(t *testing.T) {
	assertSoleWriter(t, "checkspb.RunConfig{", "service/projectoverlay.go",
		"the RunConfig a results document records is derived from the resolved overlay (C25), not "+
			"assembled from whatever flags the caller passed")
}

// C28: a recorded locator names the artifact, never the machine that produced it, so the read-time
// rename has one implementation and one call site per read entry point.
//
// Acceptance for the behaviour is TestCheckProvenanceIsMountRelative (cmd/agni), which asserts the
// shape on both the printed and the STORED document. This test guards the structure behind that
// shape. A second implementation elsewhere would let a new output format or a new host publish host
// paths again.
func TestC28SourceRenameHasOneImplementation(t *testing.T) {
	assertSoleWriter(t, "relocateSources", "readers/formats/",
		"the read-time locator rename has one implementation (C28), so a new output format inherits "+
			"it rather than reimplementing it")
}

// assertSoleWriter fails on any non-test file outside prefix that names needle.
func assertSoleWriter(t *testing.T, needle, prefix, why string) {
	t.Helper()
	root := repoRoot(t)
	found := 0
	for _, f := range engineSources(t, root) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if !strings.Contains(string(b), needle) {
			continue
		}
		rel := filepath.ToSlash(mustRel(t, root, f))
		if strings.HasPrefix(rel, prefix) {
			found++
			continue
		}
		t.Errorf("%s names %s: %s", rel, needle, why)
	}
	// The positive control. A rename or a deletion would otherwise leave this reading as clean.
	if found == 0 {
		t.Errorf("no file under %s names %s, so this check proves nothing", prefix, needle)
	}
}

func mustRel(t *testing.T, base, target string) string {
	t.Helper()
	rel, err := filepath.Rel(base, target)
	if err != nil {
		t.Fatalf("rel(%s, %s): %v", base, target, err)
	}
	return rel
}

// Every constraint has a Verify. C6 had none, and that gap let a reader ship without its fidelity
// line.
//
// readers/telesis violated C6 from the day that reader merged. The violation was not subtle. Nobody
// saw it because C6 had no Verify at all, so there was nothing to run and nothing to notice had gone
// stale. Four rules were in that state when the September 2026 audit read them.
//
// A retired constraint is the one exception, and it says so in its heading. Its number is kept
// reserved rather than reused, so a comment or a commit citing it still resolves.
func TestEveryConstraintCarriesAVerify(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "CONSTRAINTS.md"))
	if err != nil {
		t.Fatalf("read CONSTRAINTS.md: %v", err)
	}
	// Split on the headings so each constraint's body is the text up to the next one.
	sections := constraintHeading.Split(string(b), -1)
	headings := constraintHeading.FindAllString(string(b), -1)
	if len(headings) < 20 {
		t.Fatalf("found %d constraint headings, so this check proves nothing", len(headings))
	}
	for i, h := range headings {
		name := strings.TrimSpace(strings.TrimPrefix(h, "\n## "))
		if strings.Contains(name, "MERGED INTO") {
			continue
		}
		if !strings.Contains(sections[i+1], "**Verify:**") {
			t.Errorf("%q carries no **Verify:** line. A rule with nothing to run is not enforceable, "+
				"and it is how C6 was violated from the day telesis landed. Write the "+
				"test, or say in the Verify that this one is a review question and why.", name)
		}
	}
}

var constraintHeading = regexp.MustCompile(`\n## C[0-9]+:[^\n]*`)
