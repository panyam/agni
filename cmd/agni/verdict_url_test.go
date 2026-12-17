package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/panyam/agni/internal/projects"
)

// urlBaseFlag is a server address nothing answers on, so a link is built and left unverified as on
// CI. A local agni serve on :8080, as make serve starts, answered the old base and failed these
// tests with "serves no mount named" (agni issue 2212).
const urlBaseFlag = "http://127.0.0.1:1"

// withMount declares a mount for one test.
//
// Two things have to be undone, and the second one causes the failures. --mount is a root
// PERSISTENT flag, so the variable is set directly rather than passed to a check command built on
// its own. And the mount TABLE is parsed once per process behind a sync.Once. That is right for a
// CLI serving one invocation. It is wrong inside a test binary, where every test shares the process.
// Without the reset
// these tests pass alone and fail in the package run, because whichever test resolves a mount first
// fixes the table for all of them.
func withMount(t *testing.T) {
	t.Helper()
	freshWorkspace(t)
	cliMountSpecs = []string{"demo=testdata/conformance"}
}

// freshWorkspace gives one test the mount table of a fresh CLI process. That table has no --mount
// and is not yet parsed, so the test's arguments mint their own mounts. It restores the previous
// table after. Some tests print a design's path within a mount, and those tests need it. An earlier
// test's table changes that path (`review/can-broken.edn` for `can-broken.edn`), and in agni issue
// 869 the change read as a scoring difference.
func freshWorkspace(t *testing.T) {
	t.Helper()
	prevSpecs, prevVal, prevErr := cliMountSpecs, cliWSVal, cliWSErr
	cliMountSpecs = nil
	cliWSOnce, cliWSVal, cliWSErr = sync.Once{}, nil, nil
	t.Cleanup(func() {
		cliMountSpecs, cliWSVal, cliWSErr = prevSpecs, prevVal, prevErr
		cliWSOnce = sync.Once{}
	})
}

// mountedShowcase runs the showcase board through a named mount. A link needs one, because the
// viewer's path is /mounts/<mount>/<path>/view and a CLI reading a loose file has no mount to put
// there.
func mountedShowcase(t *testing.T, args ...string) string {
	t.Helper()
	withMount(t)
	return runCheck(t, append([]string{
		"--verdicts", "--server", urlBaseFlag, "mount://demo/showcase.fires.kicad_sch",
	}, args...)...)
}

// A row for a registered design carries a URL that opens that verdict's proof (agni issue 392,
// acceptance 1). The id is already in the row. The CLI did not know what to put in front of it.
func TestVerdictRowsCarryAProofURL(t *testing.T) {
	for _, tc := range []struct{ name, out string }{
		{"text", mountedShowcase(t)},
		{"csv", mountedShowcase(t, "--format", "csv")},
	} {
		if !strings.Contains(tc.out, urlBaseFlag+"/mounts/demo/showcase.fires.kicad_sch/view?verdict=") {
			t.Errorf("%s: no verdict link in:\n%s", tc.name, tc.out)
		}
		// The link also carries the hash, so a stale link can be told apart from a live one. The id
		// alone cannot tell them apart.
		if !strings.Contains(tc.out, "hash=sha256") {
			t.Errorf("%s: the link carries no content hash, so nothing downstream can detect a stale one", tc.name)
		}
	}
}

// A row for a loose file carries NO URL rather than a broken one (acceptance 2). A bare path is
// minted a mount locally, and that name means nothing on a server the operator did not start with it,
// so a link built from it resolves nowhere. Silence is the correct answer.
func TestALooseFileCarriesNoURL(t *testing.T) {
	text := runCheck(t, "--verdicts", "--server", urlBaseFlag, "testdata/conformance/showcase.fires.kicad_sch")
	if strings.Contains(text, urlBaseFlag) {
		t.Errorf("a loose file has no mount the server would recognise, so it must emit no link:\n%s", text)
	}
	csv := runCheck(t, "--verdicts", "--format", "csv", "--server", urlBaseFlag,
		"testdata/conformance/showcase.fires.kicad_sch")
	if strings.Contains(csv, urlBaseFlag) {
		t.Errorf("same for the csv, whose url column stays empty:\n%s", csv)
	}
	// The COLUMN still exists, so a consumer binding to the header does not have to know whether the
	// run happened to be linkable.
	if !strings.HasPrefix(csv, strings.Join(verdictCSVColumns, ",")) {
		t.Error("the url column must be present even when every cell is empty")
	}
}

// Without --url-base there is no link anywhere, in any format. The operator names the viewer or
// nothing is guessed on their behalf.
func TestNoURLBaseMeansNoLinks(t *testing.T) {
	withMount(t)
	out := runCheck(t, "--verdicts", "mount://demo/showcase.fires.kicad_sch")
	if strings.Contains(out, "http://") {
		t.Errorf("a link was assembled with no --url-base to build it from:\n%s", out)
	}
}

// The three renderers compose one link, so a row in a terminal, a cell in a spreadsheet and an anchor
// on the page all address the same verdict. They read it from different places. Two of them read
// Row.URL. The csv makes a per-row call, because it emits in the run's order rather than the
// report's. Two spellings of the link can drift apart through that split.
func TestEveryFormatComposesTheSameLink(t *testing.T) {
	text, csv, html := mountedShowcase(t), mountedShowcase(t, "--format", "csv"), mountedShowcase(t, "--format", "html")
	const want = urlBaseFlag + "/mounts/demo/showcase.fires.kicad_sch/view?verdict=esd-protection%3A%28net%3A%2FUSB_D%2B%29"
	for name, out := range map[string]string{"text": text, "csv": csv, "html": html} {
		if !strings.Contains(out, want) {
			t.Errorf("%s does not carry the shared link form %q", name, want)
		}
	}
}

// Per agni issue 459, a link depends on whether the mount is real, not on how the design was
// spelled. Both forms address the same file through the same declared mount, so both are equally
// followable and both must be emitted.
func TestAPlainPathThroughADeclaredMountIsLinkable(t *testing.T) {
	withMount(t)
	plain := runCheck(t, "--verdicts", "--format", "csv", "--server", urlBaseFlag,
		"testdata/conformance/showcase.fires.kicad_sch")
	if !strings.Contains(plain, urlBaseFlag+"/mounts/demo/showcase.fires.kicad_sch/view?verdict=") {
		t.Fatalf("a plain path under a declared mount must be linkable:\n%s", plain)
	}

	spelled := runCheck(t, "--verdicts", "--format", "csv", "--server", urlBaseFlag,
		"mount://demo/showcase.fires.kicad_sch")
	if plain != spelled {
		t.Errorf("the two spellings address one design and must produce identical output.\nplain:\n%s\nspelled:\n%s", plain, spelled)
	}
}

// The widening above must keep the refusal. A mount this run MINTED still gets no link, because its
// name means nothing on a server the operator did not start with it.
func TestAMintedMountIsStillNotLinkable(t *testing.T) {
	// No withMount, so nothing is declared and the argument is minted a mount of its own.
	csv := runCheck(t, "--verdicts", "--format", "csv", "--server", urlBaseFlag,
		"testdata/conformance/showcase.fires.kicad_sch")
	if strings.Contains(csv, urlBaseFlag) {
		t.Errorf("a minted mount resolves on nobody's server, so it must emit no link:\n%s", csv)
	}
	// Spelling it mount:// does not rescue it. An undeclared mount name is refused at URI resolution,
	// well before a link could be composed from it, so the two routes to a link agree that DECLARED is
	// the requirement.
	cmd := checkCmd()
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"--verdicts", "--server", urlBaseFlag, "mount://demo/showcase.fires.kicad_sch"})
	err := cmd.Execute()
	if err == nil {
		t.Fatal("a mount:// URI naming an undeclared mount must be refused")
	}
	if !strings.Contains(err.Error(), "not declared") {
		t.Errorf("the refusal should say the mount was not declared, got %v", err)
	}
}

// Declared separates the two tables the workspace keeps. inDeclared searches Mounts(), so it would
// answer yes to a minted mount as well. The predicate reads the field directly for that reason.
func TestWorkspaceDeclaredSeparatesNamedFromMinted(t *testing.T) {
	withMount(t)
	ws, err := workspace()
	if err != nil {
		t.Fatalf("workspace: %v", err)
	}
	if !ws.Declared("demo") {
		t.Error("demo was passed as --mount and must read as declared")
	}
	if ws.Declared(mintedMountName) {
		t.Error("files is the name mint invents; it must never read as declared")
	}
	if ws.Declared("never-named") {
		t.Error("an unknown name is not declared")
	}

	// Minting one does not promote it.
	if _, err := ws.URI("testdata/conformance/showcase.passes.kicad_sch"); err != nil {
		t.Fatalf("URI: %v", err)
	}
	for _, m := range ws.Mounts() {
		if m.Name != "demo" && ws.Declared(m.Name) {
			t.Errorf("mount %q was minted and must not read as declared", m.Name)
		}
	}
}

// A nil workspace yields no link rather than a panic. The caller ignores workspace()'s error. A
// failure there is reported by whichever call needed the workspace for real work. Every other
// unlinkable case fails closed too.
func TestLinkTargetIsNilSafe(t *testing.T) {
	got, why := linkTarget(nil, "mount://demo/x.edn", false)
	if got != "" {
		t.Errorf("linkTarget(nil) = %q, want no link", got)
	}
	if why == "" {
		t.Error("linkTarget(nil) gave no reason; refusing to link has to say why (the silence this replaced)")
	}
}

// Every refusal carries a reason, and the note on stderr depends on it. If any path can
// return ("", "") the operator gets "no verdict links were emitted: " with nothing after the colon.
func TestLinkTargetAlwaysExplainsARefusal(t *testing.T) {
	ws, err := newCLIWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	for _, uri := range []string{"", "not a uri", "mount://undeclared/x.edn", "mount://demo/"} {
		got, why := linkTarget(ws, uri, false)
		if got != "" {
			t.Errorf("linkTarget(%q) = %q, want no link", uri, got)
			continue
		}
		if why == "" {
			t.Errorf("linkTarget(%q) refused with no reason", uri)
		}
	}
}

// TestDesignContentHashIsTheEntryForBothForms covers the &hash= parameter of a verdict link. With it
// the viewer can say the link was computed against different bytes than the ones now on disk. That
// parameter went missing on the design-FOLDER form. The tutorial teaches that form, and `agni open`
// prints it. Hashing the caller's argument opened a directory and failed the read with EISDIR. The
// code reported that the same way it reports a genuinely unhashable file. So the file form carried
// a hash and the folder form silently did not, and the staleness signal was absent on most runs.
//
// Both forms name the same design, so both must hash the same entry.
func TestDesignContentHashIsTheEntryForBothForms(t *testing.T) {
	dir := designFolder(t)
	ws, err := workspace()
	if err != nil {
		t.Fatal(err)
	}
	ll := &localLoader{loader: newLoader()}
	ctx := context.Background()

	folderURI, err := ws.URI(dir)
	if err != nil {
		t.Fatal(err)
	}
	entryURI, err := ws.URI(filepath.Join(dir, "gateway.edn"))
	if err != nil {
		t.Fatal(err)
	}

	folder := designContentHash(ctx, ll, folderURI.String())
	entry := designContentHash(ctx, ll, entryURI.String())

	if entry == "" {
		t.Fatal("the entry file hashed to nothing, so this test cannot tell a fix from a no-op")
	}
	if folder == "" {
		t.Error("the design FOLDER hashed to nothing: hashing the argument rather than the resolved entry drops &hash= from every link on this form")
	}
	if folder != entry {
		t.Errorf("folder hash %q != entry hash %q; both name the same design and must carry one revision identity", folder, entry)
	}
}

// distinctDesignFolder is designFolder with the files carrying DIFFERENT bytes, so a link naming the
// wrong artifact is observable. The shared helper writes "x" to every file, which makes the entry and
// its companions hash identically and would let the defect below pass unseen.
func distinctDesignFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "gateway.edn"), "the netlist, which is what analysis reads")
	write(t, filepath.Join(dir, "gateway.kicad_sch"), "a drawing of the same board, different bytes")
	write(t, filepath.Join(dir, projects.DesignDescriptor), `
name: gateway
entry: gateway.edn
companions:
  - gateway.kicad_sch
`)
	return dir
}

// withDeclaredMount declares a mount rooted at dir, since a link is only promised for a mount the
// operator NAMED and a minted one refuses before a path is ever composed.
func withDeclaredMount(t *testing.T, dir string) {
	t.Helper()
	prevSpecs, prevVal, prevErr := cliMountSpecs, cliWSVal, cliWSErr
	cliMountSpecs = []string{"demo=" + dir}
	cliWSOnce, cliWSVal, cliWSErr = sync.Once{}, nil, nil
	t.Cleanup(func() {
		cliMountSpecs, cliWSVal, cliWSErr = prevSpecs, prevVal, prevErr
		cliWSOnce = sync.Once{}
	})
}

// TestVerdictLinkTargetNamesTheResolvedEntry pins the link's PATH to the resolved entry. It used to
// come from the caller's argument while its hash came from the resolved entry, and the difference
// has no symptom until the argument is not the entry (agni issue 489).
//
// A design FOLDER produced /mounts/<mount>/<dir>/view, which the viewer's URL space reads as the
// FILE at <dir>. GetSummary refuses it and the page loads nothing, on the form the tutorial teaches.
// A declared COMPANION produced its own path carrying the entry's hash, so the viewer compared two
// different files and drew the stale-link banner over a design that was in sync.
func TestVerdictLinkTargetNamesTheResolvedEntry(t *testing.T) {
	dir := distinctDesignFolder(t)
	withDeclaredMount(t, dir)
	ws, err := workspace()
	if err != nil {
		t.Fatal(err)
	}
	ll := &localLoader{loader: newLoader()}
	ctx := context.Background()

	for _, tc := range []struct{ name, arg string }{
		{"design folder", "mount://demo"},
		{"declared companion", "mount://demo/gateway.kicad_sch"},
		{"the entry itself", "mount://demo/gateway.edn"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, hash, why := verdictLinkTarget(ctx, ws, ll, tc.arg, false)
			if path == "" {
				t.Fatalf("no link for %q: %s", tc.arg, why)
			}
			if want := "demo/gateway.edn"; path != want {
				t.Errorf("path = %q, want %q: every form names the design, so every form must link to the artifact analysis read", path, want)
			}
			if hash == "" {
				t.Fatal("no hash, so this test cannot tell a fix from a no-op")
			}
		})
	}
}

// TestVerdictLinkPathAndHashNameOneArtifact is the invariant behind the fix rather than a third
// case of it. The two halves are resolved together now, so no argument form can produce a path and
// a hash that describe different files. A regression here is a false stale-link banner. That is
// worse than the silence before the banner existed, because it discredits the one mechanism built
// to catch a real mismatch.
func TestVerdictLinkPathAndHashNameOneArtifact(t *testing.T) {
	dir := distinctDesignFolder(t)
	withDeclaredMount(t, dir)
	ws, err := workspace()
	if err != nil {
		t.Fatal(err)
	}
	ll := &localLoader{loader: newLoader()}
	ctx := context.Background()

	// The entry and the companion are one design, so they carry one identity (agni issue 1498), and
	// that identity moves when the companion does.
	entry := hashSource(filepath.Join(dir, "gateway.edn"))
	if entry == "" || hashSource(filepath.Join(dir, "gateway.kicad_sch")) != entry {
		t.Fatalf("the entry and the companion hash %q and %q, want one identity", entry, hashSource(filepath.Join(dir, "gateway.kicad_sch")))
	}

	var hashes []string
	for _, arg := range []string{"mount://demo", "mount://demo/gateway.kicad_sch", "mount://demo/gateway.edn"} {
		path, hash, why := verdictLinkTarget(ctx, ws, ll, arg, false)
		if path == "" {
			t.Fatalf("no link for %q: %s", arg, why)
		}
		// The path is "<mount>/<rel>", and the mount is rooted at dir.
		rel := strings.TrimPrefix(path, "demo/")
		if want := hashSource(filepath.Join(dir, rel)); hash != want {
			t.Errorf("%s: link points at %q but carries the hash of a different file (%q != %q)", arg, rel, hash, want)
		}
		hashes = append(hashes, hash)
	}
	for i, h := range hashes {
		if h != entry {
			t.Errorf("spelling %d carries %q, want the design's identity %q", i, h, entry)
		}
	}

	companion := filepath.Join(dir, "gateway.kicad_sch")
	b, err := os.ReadFile(companion)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(companion, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, hash, _ := verdictLinkTarget(ctx, ws, ll, "mount://demo", false); hash == entry {
		t.Errorf("editing the companion left the link's hash at %q", hash)
	}
}
