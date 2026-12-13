package main

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goapplib/storage/mounts/github/githubtest"

	"github.com/panyam/agni/mountset"
)

// tutorialRules is the tutorial project's rules as a repo holds them: project.yaml and the folders it
// names, at the repo's root.
func tutorialRules(t *testing.T) map[string]string {
	t.Helper()
	root := "../../examples/tutorial-project"
	out := map[string]string{}
	for _, top := range []string{"project.yaml", "profiles", "params", "lib", "queries"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p) // #nosec G304 -- a fixture under examples/
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			out[filepath.ToSlash(rel)] = string(b)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// withStrictRule adds a second house naming rule to a project.yaml, one that also flags CLK nets.
func withStrictRule(t *testing.T, projectYAML string) string {
	t.Helper()
	const anchor = "  rules:\n"
	if !strings.Contains(projectYAML, anchor) {
		t.Fatalf("project.yaml has no conventions rules to add to")
	}
	return strings.Replace(projectYAML, anchor, anchor+"    - name: strict-net-naming\n      severity: warning\n      why: \"a stricter house style\"\n      allow: [\"^(PMIC|CAN[0-9]+|I2C|MCU|GND)\"]\n", 1)
}

// A rule set linked from a repo on main moves when GitHub reports a push to main, the next check runs
// the rule the push added, and each report names the commit its rule set was read at. A rule set
// pinned at a commit stays, and the mount can't be deleted under the rule sets (agni issues 1801,
// 2451).
func TestAPushMovesALinkedRuleSetAndTheReportNamesItsCommit(t *testing.T) {
	gh := githubtest.New(t)
	files := tutorialRules(t)
	repo := gh.AddRepo("acme", "rules", false, files)
	c1 := repo.Head("main")
	dir := t.TempDir()
	secret := []byte("hook-secret")
	var f *follower
	url := serveViewer(t, viewerOpts{
		store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"), githubAPI: gh.URL, githubRaw: gh.RawURL(),
		webhookSecret: secret, follow: func(fl *follower) { f = fl }, uploadMaxBytes: 1 << 26,
	})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	project := tutorialProject(t)
	must(runDesigns(t, url, "push", filepath.Join(project, "boards", "gw"), "--id", "gw", "--yes"))
	must(runMounts(t, "add", "rules", repo.Source(), "--remote", url))

	out := must(runRuleSets(t, url, "link", "house", "rules@main"))
	if !strings.Contains(out, "rulesets/house\t") || !strings.Contains(out, "from rules@main at "+c1+", followed") || !strings.Contains(out, "profiles: profiles") {
		t.Errorf("rulesets link house rules@main =\n%s\nwant the rule set from main at its head, followed, with its profiles", out)
	}
	out = must(runRuleSets(t, url, "link", "pinned", "rules@"+c1))
	if !strings.Contains(out, "from rules@"+c1+", pinned") {
		t.Errorf("rulesets link at a commit =\n%s\nwant it pinned", out)
	}
	before := findingKeys(t, "check", "designs/gw", "--rule-set", "house", "--remote", url)
	if !hasRulePrefix(before, "gateway/signal-net-naming") || hasRulePrefix(before, "gateway/strict-net-naming") {
		t.Fatalf("check under the linked rule set before the push = %v; want the house rule and not the new one", before)
	}
	if out := must(runReports(t, url, "create", "gw", "--rule-set", "house")); !strings.Contains(out, "rulesets/house at "+c1[:12]) {
		t.Errorf("reports create gw --rule-set house =\n%s\nwant it to name the rule set's commit", out)
	}

	files["project.yaml"] = withStrictRule(t, files["project.yaml"])
	c2 := repo.Commit("main", map[string]string{"project.yaml": files["project.yaml"]}, nil)
	resp, err := http.DefaultClient.Do(repo.PushRequest(url+githubHookPath, secret, "main"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	f.wg.Wait()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("a signed push = %d; want 202", resp.StatusCode)
	}
	if out := must(runRuleSets(t, url, "get", "house")); !strings.Contains(out, "at "+c2+", followed") {
		t.Errorf("after a push of %s to main, rulesets get house =\n%s\nwant the rule set at it", c2, out)
	}
	if out := must(runRuleSets(t, url, "get", "pinned")); !strings.Contains(out, "from rules@"+c1+", pinned") {
		t.Errorf("after the push, rulesets get pinned =\n%s\nwant it left at %s", out, c1)
	}
	after := findingKeys(t, "check", "designs/gw", "--rule-set", "house", "--remote", url)
	if !hasRulePrefix(after, "gateway/strict-net-naming") {
		t.Errorf("check under the linked rule set after the push = %v; want the rule the push added", after)
	}
	if out := must(runReports(t, url, "create", "gw", "--rule-set", "house")); !strings.Contains(out, "rulesets/house at "+c2[:12]) {
		t.Errorf("reports create after the push =\n%s\nwant it to name the new commit", out)
	}
	if out := must(runReports(t, url, "list", "gw")); !strings.Contains(out, "rulesets/house changed since; rulesets/house at "+c1[:12]) {
		t.Errorf("reports list gw =\n%s\nwant the first report to say its rule set changed, at %s", out, c1[:12])
	}
	if out := must(runRuleSets(t, url, "sync", "house")); !strings.Contains(out, "rulesets/house\tunchanged\t"+c2[:12]+" -> "+c2[:12]) {
		t.Errorf("rulesets sync house with main unmoved = %q; want unchanged", out)
	}

	if out, err := runRuleSets(t, url, "push", project, "--id", "house"); err == nil || !strings.Contains(err.Error(), "UnlinkRuleSet") {
		t.Errorf("rulesets push over a linked rule set = %q, %v; want a refusal saying to unlink", out, err)
	}
	if out, err := runMounts(t, "rm", "rules", "--remote", url); err == nil || !strings.Contains(err.Error(), "rulesets/house, rulesets/pinned") {
		t.Errorf("mounts rm with rulesets linked = %q, %v; want a refusal naming both", out, err)
	}
	if out := must(runRuleSets(t, url, "unlink", "house")); strings.Contains(out, "from rules") {
		t.Errorf("rulesets unlink house = %q; want no source", out)
	}
}

// A rule set linked from a folder that keeps its boards beside project.yaml reads what `rulesets
// push` sends. The boards count against no size cap, and a board edited beside the rule set leaves it
// unchanged on sync (agni issues 1871, 2451).
func TestALinkedRuleSetBesideItsBoardsReadsWhatPushSends(t *testing.T) {
	lab := t.TempDir()
	rules := tutorialRules(t)
	size := 0
	for _, c := range rules {
		size += len(c)
	}
	writeFiles(t, lab, rules)
	writeFiles(t, lab, map[string]string{"boards/gw/gw.tgz": strings.Repeat("x", 8192)})
	// The cap holds the rule set's files and not the folder, as 256 MB holds a project and not the
	// boards beside it.
	was := mounts.DefaultLimits
	mounts.DefaultLimits.MaxBytes = int64(size + 4096)
	t.Cleanup(func() { mounts.DefaultLimits = was })
	dir := t.TempDir()
	url := serveViewer(t, viewerOpts{
		store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"),
		extraMounts: []mounts.Mount{mountset.Folder("lab", lab)}, uploadMaxBytes: 1 << 26,
	})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	// filesAndHash reads the file count and content hash off a rule set's first printed line.
	filesAndHash := func(out string) string {
		f := strings.Split(strings.SplitN(out, "\n", 2)[0], "\t")
		if len(f) < 4 {
			t.Fatalf("rule set line %q has no file count and hash", out)
		}
		return f[2] + " " + f[3]
	}
	linked := must(runRuleSets(t, url, "link", "house", "lab"))
	pushed := must(runRuleSets(t, url, "push", lab, "--id", "pushed"))
	if filesAndHash(linked) != filesAndHash(pushed) {
		t.Errorf("rulesets link house lab =\n%s\nrulesets push =\n%s\nwant the same files and hash", linked, pushed)
	}
	if byDescriptor := must(runRuleSets(t, url, "link", "named", "lab/project.yaml")); filesAndHash(byDescriptor) != filesAndHash(pushed) {
		t.Errorf("rulesets link named lab/project.yaml =\n%s\nwant the files and hash push sends", byDescriptor)
	}

	writeFiles(t, lab, map[string]string{"boards/gw/gw.tgz": strings.Repeat("y", 100)})
	if out := must(runRuleSets(t, url, "sync", "house")); !strings.Contains(out, "rulesets/house\tunchanged\t") {
		t.Errorf("rulesets sync house after a board edit = %q; want rulesets/house unchanged", out)
	}
	writeFiles(t, lab, map[string]string{"project.yaml": withStrictRule(t, rules["project.yaml"])})
	if out := must(runRuleSets(t, url, "sync", "house")); !strings.Contains(out, "rulesets/house\tchanged\t") {
		t.Errorf("rulesets sync house after a project.yaml edit = %q; want rulesets/house changed", out)
	}
}
