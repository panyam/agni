package main

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/mounts/github/githubtest"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/grants"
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

// A design whose design.yaml extends the repo's project imports with the project kept as a lexicon
// and a rule set, and bob, with no GitHub connection, opens and checks it under them (agni issues
// 2071, 2451, 2692).
func TestAnImportKeepsTheProjectItsDesignExtends(t *testing.T) {
	old := authgate.CacheTTL
	authgate.CacheTTL = time.Millisecond
	t.Cleanup(func() { authgate.CacheTTL = old })
	gh := githubtest.New(t)
	repo := gh.AddRepo("acme", "boards", true, map[string]string{
		"project.yaml":            "name: acme\ntitle: Acme boards\nconventions:\n  lexicon:\n    net:\n      rail:\n        patterns: [\"^PWR_\"]\n",
		"designs/bb/design.yaml":  "name: bb\nextends: ../../project.yaml\ntitle: Baseboard\nentry: bb.kicad_sch\n",
		"designs/bb/bb.kicad_sch": "(kicad_sch)",
	})
	const aliceGitHub = "ghp_alice_reads_acme"
	gh.AddToken(aliceGitHub)
	repo.Grant(aliceGitHub)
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
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}

	t.Setenv(envToken, tokens["alice"])
	must(runCobra(t, connectionsCmd(), "add", "alice-gh", "--mine", "--github-token", "env:AGNI_TEST_ALICE_GITHUB", "--remote", url))
	if out := must(runDesigns(t, url, "import", "bb", "acme/boards", "--folder", "designs/bb")); !strings.HasPrefix(out, "designs/bb\tadded\n") {
		t.Fatalf("alice's import = %q; want designs/bb added", out)
	}

	t.Setenv(envToken, tokens["bob"])
	d, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, url, bearer(tokens["bob"])).GetDesign(context.Background(), &webapi.GetDesignRequest{Name: "designs/bb"})
	if err != nil || d.GetReadConfig().GetLexicon() != "lexicons/acme" || len(d.GetAccessSources()) != 0 {
		t.Errorf("bob's GetDesign bb = %v, %v; want the design under lexicons/acme, guarded by nothing", d, err)
	}
	if out, err := runCobra(t, ruleSetsCmd(), "get", "acme", "--remote", url); err != nil || strings.Contains(out, "opens for who can read") {
		t.Errorf("bob's rulesets get acme = %q, %v; want the project's rule set, open to him", out, err)
	}
	must(runAgni(t, "check", "designs/bb", "--remote", url))

	// A commit that changes only the project leaves the design's files as they were, and a re-import
	// still moves the rule set to it (agni issues 2076, 2451).
	repo.Commit("main", map[string]string{"project.yaml": "name: acme\ntitle: Acme boards, rev 2\nconventions:\n  name: acme-rev2\n"}, nil)
	t.Setenv(envToken, tokens["alice"])
	if out := must(runDesigns(t, url, "import", "bb", "acme/boards", "--folder", "designs/bb")); !strings.HasPrefix(out, "designs/bb\tunchanged\n") {
		t.Errorf("alice's re-import after a project-only commit = %q; want designs/bb unchanged", out)
	}
	set, err := webapiconnect.NewRuleSetServiceClient(http.DefaultClient, url, bearer(tokens["bob"])).GetRuleSet(context.Background(), &webapi.GetRuleSetRequest{Name: "rulesets/acme"})
	if err != nil || set.GetTitle() != "Acme boards, rev 2" || set.GetConfig().GetNamingNamespace() != "acme-rev2" {
		t.Errorf("bob's GetRuleSet acme after the re-import = %v, %v; want the title and conventions the new commit gives", set, err)
	}
}

// bob holds an operator's grant on the repo and no GitHub connection. The grant lets him read the
// repo's mounts, and his import says it gives no import (agni issue 2071).
func TestAGrantSaysItGivesNoImport(t *testing.T) {
	old := authgate.CacheTTL
	authgate.CacheTTL = time.Millisecond
	t.Cleanup(func() { authgate.CacheTTL = old })
	gh, _ := privateGitHubRepo(t)
	t.Setenv("AGNI_TEST_CONNECTIONS_KEY", strings.Repeat("5e", 32))
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	out, err := runCobra(t, tokenCmd(), "create", "bob", "--store", testStoreURL(t, store))
	if err != nil {
		t.Fatalf("agni token create bob: %v", err)
	}
	bob, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	parsed, err := grants.ParseAll([]string{"github://acme/board=bob"})
	if err != nil {
		t.Fatal(err)
	}
	url := serveViewer(t, viewerOpts{store: testStore(t, store), uploadsDir: filepath.Join(dir, "uploads"), auth: authgate.Tokens,
		connectionsKey: "env:AGNI_TEST_CONNECTIONS_KEY", githubAPI: gh.URL, githubRaw: gh.RawURL(), grants: parsed})

	t.Setenv(envToken, bob)
	out, err = runDesigns(t, url, "import", "bb", "acme/board", "--folder", "hw")
	if err == nil || !strings.Contains(err.Error(), "an operator's grant lets you read github://acme/board, but an import reads it through a GitHub connection of your own") {
		t.Errorf("bob's import under a grant = %q, %v; want it to say the grant gives no import", out, err)
	}
}

// A push to the branch a design was imported from marks the design with the new commit and reads
// nothing, since no one's GitHub connection is in play. A push to another branch marks nothing.
// Importing again reads the new commit and clears the mark (agni issue 2076).
func TestAPushMarksAnImportAndAReimportClearsIt(t *testing.T) {
	gh, repo := privateGitHubRepo(t)
	const aliceGitHub = "ghp_alice_reads_acme"
	repo.Grant(aliceGitHub)
	t.Setenv("AGNI_TEST_ALICE_GITHUB", aliceGitHub)
	t.Setenv("AGNI_TEST_CONNECTIONS_KEY", strings.Repeat("5e", 32))
	dir := t.TempDir()
	secret := []byte("hook-secret")
	var f *follower
	store := filepath.Join(dir, "store")
	out, err := runCobra(t, tokenCmd(), "create", "alice", "--store", testStoreURL(t, store))
	if err != nil {
		t.Fatalf("agni token create alice: %v", err)
	}
	alice, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
	t.Setenv(envToken, alice)
	url := serveViewer(t, viewerOpts{store: testStore(t, store), uploadsDir: filepath.Join(dir, "uploads"), auth: authgate.Tokens,
		connectionsKey: "env:AGNI_TEST_CONNECTIONS_KEY", githubAPI: gh.URL, githubRaw: gh.RawURL(),
		webhookSecret: secret, follow: func(fl *follower) { f = fl }})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	push := func(branch string) {
		t.Helper()
		resp, err := http.DefaultClient.Do(repo.PushRequest(url+githubHookPath, secret, branch))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		f.wg.Wait()
		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("a signed push to %s = %d; want 202", branch, resp.StatusCode)
		}
	}

	must(runCobra(t, connectionsCmd(), "add", "alice-gh", "--mine", "--github-token", "env:AGNI_TEST_ALICE_GITHUB", "--remote", url))
	first := repo.Head("main")
	must(runDesigns(t, url, "import", "bb", "acme/board@main", "--folder", "hw"))
	repo.Commit("dev", map[string]string{"hw/power.kicad_sch": "(kicad_sch (version 1))"}, nil)
	push("dev")
	if arts := must(runDesigns(t, url, "artifacts", "bb")); strings.Contains(arts, "newer at the source") {
		t.Errorf("after a push to dev, designs artifacts bb =\n%s\nwant no mark, since bb was imported from main", arts)
	}
	next := repo.Commit("main", map[string]string{"hw/power.kicad_sch": "(kicad_sch (version 2))"}, nil)
	push("main")
	arts := must(runDesigns(t, url, "artifacts", "bb"))
	if !strings.Contains(arts, "imported from github://acme/board@main at "+first) || !strings.Contains(arts, "newer at the source: "+next) {
		t.Errorf("after a push to main, designs artifacts bb =\n%s\nwant it still at %s, marked with %s", arts, first, next)
	}
	must(runDesigns(t, url, "import", "bb", "acme/board@main", "--folder", "hw"))
	if arts := must(runDesigns(t, url, "artifacts", "bb")); !strings.Contains(arts, "at "+next) || strings.Contains(arts, "newer at the source") {
		t.Errorf("after importing again, designs artifacts bb =\n%s\nwant it at %s with no mark", arts, next)
	}
}
