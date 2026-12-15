package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goapplib/storage/mounts/github/githubtest"

	"github.com/panyam/agni/mountset"
)

// A push to the branch a linked design follows reaches the design with no one running sync, once
// GitHub's signature checks out. A design set to mark notes the commit instead, and a report from
// before the push says it ran on earlier files (agni issue 1726).
func TestAPushWebhookMovesTheDesign(t *testing.T) {
	gh := githubtest.New(t)
	repo := gh.AddRepo("acme", "board", false, map[string]string{"hw/bb.kicad_sch": v1Sheet})
	dir := t.TempDir()
	secret := []byte("hook-secret")
	var f *follower
	url := serveViewer(t, viewerOpts{
		store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"), githubAPI: gh.URL, githubRaw: gh.RawURL(),
		webhookSecret: secret, follow: func(fl *follower) { f = fl },
	})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	must(runMounts(t, "add", "board", repo.Source(), "--remote", url))
	must(runDesigns(t, url, "create", "bb"))
	must(runDesigns(t, url, "link", "bb", "schematic", "board/hw/bb.kicad_sch@main"))
	must(runReports(t, url, "create", "bb"))
	c2 := repo.Commit("main", map[string]string{"hw/bb.kicad_sch": v2Sheet}, nil)
	send := func(key []byte) int {
		t.Helper()
		resp, err := http.DefaultClient.Do(repo.PushRequest(url+githubHookPath, key, "main"))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		f.wg.Wait()
		return resp.StatusCode
	}

	if code := send([]byte("not-the-secret")); code != http.StatusUnauthorized {
		t.Errorf("a push signed with another secret = %d; want 401", code)
	}
	if arts := must(runDesigns(t, url, "artifacts", "bb")); strings.Contains(arts, c2) {
		t.Errorf("after a badly signed push, designs artifacts bb =\n%s\nwant it still at the first commit", arts)
	}
	if code := send(secret); code != http.StatusAccepted {
		t.Errorf("a signed push = %d; want 202", code)
	}
	if arts := must(runDesigns(t, url, "artifacts", "bb")); !strings.Contains(arts, "at "+c2) {
		t.Errorf("after a push of %s to main, designs artifacts bb =\n%s\nwant the schematic at it", c2, arts)
	}
	if reps := must(runReports(t, url, "list", "bb")); !strings.Contains(reps, "run on earlier design files") {
		t.Errorf("reports list bb after the push =\n%s\nwant the report to say it ran on earlier files", reps)
	}

	if out := must(runDesigns(t, url, "update", "bb", "--on-source-change", "mark")); !strings.Contains(out, "marks a source change") {
		t.Errorf("designs update bb --on-source-change mark = %q; want the design to say it marks", out)
	}
	c3 := repo.Commit("main", map[string]string{"hw/bb.kicad_sch": v1Sheet}, nil)
	send(secret)
	if arts := must(runDesigns(t, url, "artifacts", "bb")); !strings.Contains(arts, "at "+c2) || !strings.Contains(arts, "newer at the source: "+c3) {
		t.Errorf("after a push of %s to a design that marks, designs artifacts bb =\n%s\nwant it at %s with %s newer", c3, arts, c2, c3)
	}

	// A server not given the secret takes no deliveries.
	plain := serveViewer(t, viewerOpts{store: testStore(t, filepath.Join(dir, "store2")), uploadsDir: filepath.Join(dir, "uploads2"), githubAPI: gh.URL, githubRaw: gh.RawURL()})
	resp, err := http.DefaultClient.Do(repo.PushRequest(plain+githubHookPath, secret, "main"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("a push to a server with no --github-webhook-secret = %d; want 404", resp.StatusCode)
	}
}

// A server polling its sources syncs a design linked from a folder once a file in it changes
// (agni issue 1726).
func TestAPollSyncsADesignWhoseFolderChanged(t *testing.T) {
	lab := t.TempDir()
	sheet := filepath.Join(lab, "bb.kicad_sch")
	if err := os.WriteFile(sheet, []byte(v1Sheet), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	url := serveViewer(t, viewerOpts{
		store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"),
		extraMounts: []mounts.Mount{mountset.Folder("lab", lab)}, poll: 20 * time.Millisecond,
	})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	// content is the digest of the schematic's files, which a read of new files changes.
	content := func() string {
		out := must(runDesigns(t, url, "artifacts", "bb"))
		_, rest, _ := strings.Cut(out, "\tcontent ")
		digest, _, _ := strings.Cut(rest, "\t")
		return digest
	}
	must(runDesigns(t, url, "create", "bb"))
	must(runDesigns(t, url, "link", "bb", "schematic", "lab/bb.kicad_sch"))
	before := content()
	if before == "" {
		t.Fatal("designs artifacts bb names no content digest")
	}
	if err := os.WriteFile(sheet, []byte(v2Sheet), 0o600); err != nil {
		t.Fatal(err)
	}
	// A folder's version is its files' times, which a filesystem may round to the second.
	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(sheet, later, later); err != nil {
		t.Fatal(err)
	}
	after := before
	for range 200 {
		if after = content(); after != before {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if after == before {
		t.Errorf("after the folder's sheet changed, the schematic's content is still %s; want a poll to have read the new sheet", after)
	}
}

// agni mounts webhook makes the push webhook on a mount's repo through the mount's connection, signed
// with the server's secret, and a second run updates that hook rather than making another. A push
// GitHub then delivers to the hook moves a design that follows the branch (agni issue 1726).
func TestAMountWebhookIsMadeThroughItsConnection(t *testing.T) {
	gh := githubtest.New(t)
	repo := gh.AddRepo("acme", "board", false, map[string]string{"hw/bb.kicad_sch": v1Sheet})
	repo.HookManagers(secretToken)
	gh.AddToken("ghp_reader")
	dir := t.TempDir()
	secret := []byte("hook-secret")
	var f *follower
	url := serveViewer(t, viewerOpts{
		store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"), githubAPI: gh.URL, githubRaw: gh.RawURL(),
		webhookSecret: secret, follow: func(fl *follower) { f = fl },
	})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	t.Setenv("AGNI_TEST_GITHUB_TOKEN", secretToken)
	t.Setenv("AGNI_TEST_READER_TOKEN", "ghp_reader")
	must(runCobra(t, connectionsCmd(), "add", "admin", "--github-token", "env:AGNI_TEST_GITHUB_TOKEN", "--remote", url))
	must(runCobra(t, connectionsCmd(), "add", "reader", "--github-token", "env:AGNI_TEST_READER_TOKEN", "--remote", url))
	must(runMounts(t, "add", "board", repo.Source(), "--connection", "admin", "--remote", url))
	must(runMounts(t, "add", "readonly", repo.Source(), "--connection", "reader", "--remote", url))
	must(runMounts(t, "add", "open", repo.Source(), "--remote", url))
	hookURL := url + githubHookPath

	out := must(runMounts(t, "webhook", "board", "--url", hookURL, "--remote", url))
	if !strings.Contains(out, "made webhook 1 on "+repo.Source()+", sending push to "+hookURL) {
		t.Errorf("mounts webhook board = %q; want webhook 1 made, sending push to %s", out, hookURL)
	}
	hooks := repo.Hooks()
	if len(hooks) != 1 {
		t.Fatalf("the repo has hooks %+v; want one", hooks)
	}
	if h := hooks[0]; h.URL != hookURL || h.Secret != string(secret) || h.ContentType != "json" || fmt.Sprint(h.Events) != "[push]" || h.Token != secretToken {
		t.Errorf("the hook GitHub made = %+v; want push to %s as JSON, signed with the server's secret, made with the mount's connection's token", h, hookURL)
	}

	out = must(runMounts(t, "webhook", "board", "--url", hookURL, "--remote", url))
	if hooks := repo.Hooks(); !strings.Contains(out, "updated webhook 1") || len(hooks) != 1 {
		t.Errorf("a second mounts webhook board = %q, leaving hooks %+v; want hook 1 updated and no second hook", out, hooks)
	}

	for mount, want := range map[string]string{"readonly": "permission_denied", "open": "failed_precondition"} {
		if out, err := runMounts(t, "webhook", mount, "--url", hookURL, "--remote", url); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("mounts webhook %s = %q, %v; want %s", mount, out, err, want)
		}
	}

	must(runDesigns(t, url, "create", "bb"))
	must(runDesigns(t, url, "link", "bb", "schematic", "board/hw/bb.kicad_sch@main"))
	c2, err := repo.Push("main", map[string]string{"hw/bb.kicad_sch": v2Sheet}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.wg.Wait()
	if arts := must(runDesigns(t, url, "artifacts", "bb")); !strings.Contains(arts, "at "+c2) {
		t.Errorf("after GitHub delivered a push of %s to the hook, designs artifacts bb =\n%s\nwant the schematic at it", c2, arts)
	}

	plain := serveViewer(t, viewerOpts{store: testStore(t, filepath.Join(dir, "store2")), uploadsDir: filepath.Join(dir, "uploads2"), githubAPI: gh.URL, githubRaw: gh.RawURL()})
	must(runCobra(t, connectionsCmd(), "add", "admin", "--github-token", "env:AGNI_TEST_GITHUB_TOKEN", "--remote", plain))
	must(runMounts(t, "add", "board", repo.Source(), "--connection", "admin", "--remote", plain))
	if out, err := runMounts(t, "webhook", "board", "--url", hookURL, "--remote", plain); err == nil || !strings.Contains(err.Error(), "--github-webhook-secret") {
		t.Errorf("mounts webhook on a server with no secret = %q, %v; want it to name --github-webhook-secret", out, err)
	}
}

// Two replicas sharing a store take turns polling through a lease in it, so one of them runs the
// passes and the other skips them (agni issue 1827). Before, each replica polled every source, and
// two could sync one design at once.
func TestReplicasSharingAStorePollOnce(t *testing.T) {
	dir := t.TempDir()
	poll := 100 * time.Millisecond
	var mu sync.Mutex
	turns := make([][]pollTurn, 2)
	var fs []*follower
	for i := range 2 {
		serveViewer(t, viewerOpts{
			store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"),
			poll: poll, follow: func(fl *follower) {
				fl.turns = func(asked, held time.Time) {
					mu.Lock()
					defer mu.Unlock()
					turns[i] = append(turns[i], pollTurn{asked, held})
				}
				fs = append(fs, fl)
			},
		})
	}
	if len(fs) != 2 {
		t.Fatalf("%d servers started a follower, want 2", len(fs))
	}
	// Five passes take about 500 ms at one every 100 ms. A loaded runner, such as GitHub's Windows one,
	// ran 4 in a second, so the test waits for the five, up to 10 s, rather than for a fixed second
	// (agni issue 2604). sharedTerm below still checks that the two never polled in one term.
	deadline := time.Now().Add(10 * time.Second)
	a, b := fs[0].polled.Load(), fs[1].polled.Load()
	for a+b < 5 && time.Now().Before(deadline) {
		time.Sleep(poll)
		a, b = fs[0].polled.Load(), fs[1].polled.Load()
	}
	if a+b < 5 {
		t.Fatalf("the replicas ran %d and %d passes in 10 s at one every 100 ms; want one of them polling", a, b)
	}
	mu.Lock()
	defer mu.Unlock()
	if x, y, ok := sharedTerm(turns[0], turns[1], pollLeaseTerm(poll)); ok {
		t.Errorf("both replicas polled within one lease term: one took its turn between %s and %s, the other between %s and %s",
			x.asked.Format(time.StampMilli), x.held.Format(time.StampMilli), y.asked.Format(time.StampMilli), y.held.Format(time.StampMilli))
	}
}

// pollTurn is one pass a replica ran: the time before it asked for the poll lease and the time
// after it got it.
type pollTurn struct{ asked, held time.Time }

// sharedTerm finds a turn of each replica that the lease must have granted within one term of each
// other. The lease grants a turn at some instant between asked and held, and grants another holder
// a turn only a full term later. So two turns break that promise only when even their farthest
// instants fall within one term. A replica that stalls between asking and polling widens its own
// window, and the check still holds, which the old count of each replica's passes didn't (agni
// issue 2339).
func sharedTerm(a, b []pollTurn, term time.Duration) (pollTurn, pollTurn, bool) {
	for _, x := range a {
		for _, y := range b {
			if x.held.Sub(y.asked) < term && y.held.Sub(x.asked) < term {
				return x, y, true
			}
		}
	}
	return pollTurn{}, pollTurn{}, false
}

func TestSharedTerm(t *testing.T) {
	t0 := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	at := func(ms ...int) []pollTurn {
		var out []pollTurn
		for i := 0; i < len(ms); i += 2 {
			out = append(out, pollTurn{t0.Add(time.Duration(ms[i]) * time.Millisecond), t0.Add(time.Duration(ms[i+1]) * time.Millisecond)})
		}
		return out
	}
	term := 300 * time.Millisecond
	for _, c := range []struct {
		name   string
		a, b   []pollTurn
		shared bool
	}{
		{"one replica polls", at(0, 1, 100, 101, 200, 201), nil, false},
		{"no lease, both poll each interval", at(0, 1, 100, 101), at(50, 51, 150, 151), true},
		{"a handover after the lease ran out", at(0, 1, 100, 101), at(450, 451, 550, 551), false},
		{"a stalled holder, then a handover", at(0, 1, 100, 500), at(420, 421), false},
		{"a handover inside the term", at(0, 1, 100, 101), at(250, 251), true},
	} {
		if _, _, got := sharedTerm(c.a, c.b, term); got != c.shared {
			t.Errorf("%s: sharedTerm says %v, want %v", c.name, got, c.shared)
		}
	}
}
