package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/panyam/agni/internal/authgate"
)

// alice imports a private repo at a tag through her own GitHub connection. bob has no connection
// and no grant, and opens and checks the design, with no request reaching GitHub while he reads it.
// alice imports the next tag into the same design, and the design keeps both commits as revisions,
// each naming the repo, the ref and the commit (agni issue 2036).
func TestAnImportOpensForEveryoneAndKeepsEachCommit(t *testing.T) {
	old := authgate.CacheTTL
	authgate.CacheTTL = time.Millisecond
	t.Cleanup(func() { authgate.CacheTTL = old })

	gh, repo := privateGitHubRepo(t)
	const aliceGitHub = "ghp_alice_reads_acme"
	repo.Grant(aliceGitHub)
	revB := repo.Head("main")
	repo.Tag("rev-b", revB, false)
	revC := repo.Commit("main", map[string]string{"hw/power.kicad_sch": "(kicad_sch (version 20231120))"}, nil)
	repo.Tag("rev-c", revC, false)
	t.Setenv("AGNI_TEST_ALICE_GITHUB", aliceGitHub)
	t.Setenv("AGNI_TEST_CONNECTIONS_KEY", strings.Repeat("5e", 32))
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	tokens := map[string]string{}
	for _, who := range []string{"alice", "bob"} {
		out, err := runCobra(t, tokenCmd(), "create", who, "--store", testStoreURL(t, store))
		if err != nil {
			t.Fatalf("agni token create %s: %v", who, err)
		}
		tokens[who], _, _ = strings.Cut(strings.TrimSpace(out), "\n")
	}
	url := serveViewer(t, viewerOpts{store: testStore(t, store), uploadsDir: filepath.Join(dir, "uploads"), auth: authgate.Tokens,
		connectionsKey: "env:AGNI_TEST_CONNECTIONS_KEY", githubAPI: gh.URL, githubRaw: gh.RawURL()})
	as := func(who string) { t.Setenv(envToken, tokens[who]) }
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}

	as("bob")
	out, err := runDesigns(t, url, "import", "bb", "acme/board@rev-b", "--folder", "hw")
	if err == nil || !strings.Contains(err.Error(), "failed_precondition") || !strings.Contains(err.Error(), "no GitHub connection of yours reads github://acme/board") {
		t.Errorf("bob's import with no connection = %q, %v; want failed_precondition naming the repo", out, err)
	}

	as("alice")
	must(runCobra(t, connectionsCmd(), "add", "alice-gh", "--mine", "--github-token", "env:AGNI_TEST_ALICE_GITHUB", "--remote", url))
	out = must(runDesigns(t, url, "import", "bb", "acme/board@rev-b", "--folder", "hw"))
	if !strings.HasPrefix(out, "designs/bb\tadded\n") || !strings.Contains(out, "imported from github://acme/board@rev-b at "+revB+" by alice") {
		t.Errorf("alice's import at rev-b = %q; want designs/bb added, its revision naming the repo, rev-b, %s and alice", out, revB)
	}

	as("bob")
	before := len(gh.Requests())
	if got := must(runDesigns(t, url, "get", "bb")); strings.Contains(got, "opens for who can read") {
		t.Errorf("bob's designs get bb = %q; want an import that opens for everyone", got)
	}
	must(runAgni(t, "check", "designs/bb", "--remote", url))
	if after := len(gh.Requests()); after != before {
		t.Errorf("bob's get and check of designs/bb made %d requests to GitHub; want none", after-before)
	}
	if got := must(runMounts(t, "ls", "--remote", url)); strings.Contains(got, "import-") {
		t.Errorf("bob's mounts ls = %q; want no import's mount", got)
	}

	as("alice")
	out = must(runDesigns(t, url, "import", "bb", "acme/board@rev-c", "--folder", "hw"))
	if !strings.HasPrefix(out, "designs/bb\tupdated\n") || !strings.Contains(out, "at "+revC) {
		t.Errorf("alice's import at rev-c = %q; want designs/bb updated at %s", out, revC)
	}
	revs := must(runDesigns(t, url, "revisions", "bb"))
	if n := strings.Count(revs, "\n"); n != 2 || !strings.Contains(revs, "imported from github://acme/board@rev-b at "+revB) || !strings.Contains(revs, "imported from github://acme/board@rev-c at "+revC) {
		t.Errorf("designs revisions bb = %q; want two, one imported at rev-b's commit and one at rev-c's", revs)
	}
	if out = must(runDesigns(t, url, "import", "bb", "acme/board@rev-c", "--folder", "hw")); !strings.HasPrefix(out, "designs/bb\tunchanged\n") {
		t.Errorf("alice's second import at rev-c = %q; want designs/bb unchanged", out)
	}
}
