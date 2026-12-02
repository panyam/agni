package main

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/panyam/goapplib/storage/mounts/github/githubtest"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/authgate"
)

// browserConnect runs /connect/github in a browser holding session, as the GitHub user login, and
// returns where it ended and the page's text.
func browserConnect(t *testing.T, gh *githubtest.Server, server, session, login string) (string, string) {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	u, _ := url.Parse(server)
	if session != "" {
		jar.SetCookies(u, []*http.Cookie{{Name: authgate.SessionCookie, Value: session, Path: "/"}})
	}
	gh.SignInAs(login)
	resp, err := (&http.Client{Jar: jar}).Get(server + authgate.ConnectPath + "?next=%2Fdesigns")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.Request.URL.Path, string(body)
}

// A server that signs people in with local accounts, and has a GitHub App with no --github-allow,
// offers no GitHub sign-in. carol signs in with her password, connects GitHub as alice in a browser,
// and imports a repo alice can read through that connection (agni issue 2036).
func TestALocalAccountConnectsGitHubAndImportsThroughIt(t *testing.T) {
	old := authgate.CacheTTL
	authgate.CacheTTL = time.Millisecond
	t.Cleanup(func() { authgate.CacheTTL = old })
	gh, repo := privateGitHubRepo(t)
	gh.AddApp(appClientID, appSecret)
	gh.AddUser("alice", "acme")
	repo.GrantUser("alice")
	t.Setenv("AGNI_TEST_CONNECTIONS_KEY", strings.Repeat("5e", 32))
	t.Setenv("AGNI_CONFIG_DIR", t.TempDir())
	t.Setenv(envToken, "")
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	server := serveViewer(t, viewerOpts{store: testStore(t, store), uploadsDir: filepath.Join(dir, "uploads"), auth: authgate.Tokens, localAccounts: true,
		connectionsKey: "env:AGNI_TEST_CONNECTIONS_KEY", githubAPI: gh.URL, githubRaw: gh.RawURL(),
		githubSignIn: &githubSignIn{clientID: appClientID, clientSecret: appSecret}})
	if out, err := runUsers(t, "carol's password\n", "add", "carol", "--store", testStoreURL(t, store), "--password-stdin"); err != nil {
		t.Fatalf("users add carol: %v\n%s", err, out)
	}

	resp, err := http.Get(server + "/signin")
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(page), authgate.SignInPath) {
		t.Errorf("/signin offers GitHub sign-in with no --github-allow:\n%s", page)
	}
	if path, body := browserConnect(t, gh, server, "", "alice"); path == authgate.ConnectPath+"/callback" {
		t.Errorf("a browser with no session connected GitHub, ending at %s:\n%s", path, body)
	}

	_, session := localSignIn(t, server, "carol", "carol's password")
	if session == "" {
		t.Fatal("carol didn't sign in")
	}
	ws := webapiconnect.NewWorkspaceServiceClient(http.DefaultClient, server, bearer(session))
	if listed, err := ws.ListMounts(context.Background(), connect.NewRequest(&webapi.ListMountsRequest{})); err != nil || listed.Msg.GetSignInUrl() != "" {
		t.Errorf("carol's ListMounts = %v, %v; want no sign_in_url on a server that signs no one in with GitHub", listed, err)
	}
	path, body := browserConnect(t, gh, server, session, "alice")
	if path != authgate.ConnectPath+"/callback" || !strings.Contains(body, "GitHub is connected as <strong>alice</strong>") || !strings.Contains(body, authgate.ConnectedMessage) {
		t.Fatalf("carol's connect ended at %s:\n%s\nwant the callback page saying alice is connected", path, body)
	}

	t.Setenv(envToken, session)
	if out, err := runCobra(t, connectionsCmd(), "ls", "--remote", server); err != nil || !strings.Contains(out, "github-alice\tgithub-user\tsealed, for local:carol\tok") {
		t.Errorf("carol's connections ls = %q, %v; want alice's GitHub kept as carol's connection", out, err)
	}
	if out, err := runDesigns(t, server, "import", "bb", "acme/board", "--folder", "hw"); err != nil || !strings.HasPrefix(out, "designs/bb\tadded\n") {
		t.Errorf("carol's import through her connection = %q, %v; want designs/bb added", out, err)
	}
}

// A server that signs no one in keeps the GitHub connection a browser makes for everyone, so the
// next caller imports through it with no connection of their own (agni issue 2036).
func TestAServerThatSignsNoOneInSharesItsGitHubConnection(t *testing.T) {
	gh, repo := privateGitHubRepo(t)
	gh.AddApp(appClientID, appSecret)
	gh.AddUser("alice", "acme")
	repo.GrantUser("alice")
	t.Setenv("AGNI_TEST_CONNECTIONS_KEY", strings.Repeat("5e", 32))
	t.Setenv("AGNI_CONFIG_DIR", t.TempDir())
	t.Setenv(envToken, "")
	dir := t.TempDir()
	server := serveViewer(t, viewerOpts{store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"),
		connectionsKey: "env:AGNI_TEST_CONNECTIONS_KEY", githubAPI: gh.URL, githubRaw: gh.RawURL(),
		githubSignIn: &githubSignIn{clientID: appClientID, clientSecret: appSecret}})

	out, err := runDesigns(t, server, "import", "bb", "acme/board", "--folder", "hw")
	if err == nil || !strings.Contains(err.Error(), "open "+server+authgate.ConnectPath+" in a browser") {
		t.Errorf("an import before anyone connected GitHub = %q, %v; want it to name %s%s", out, err, server, authgate.ConnectPath)
	}
	if path, body := browserConnect(t, gh, server, "", "alice"); !strings.Contains(body, "GitHub is connected as <strong>alice</strong>") {
		t.Fatalf("the connect ended at %s:\n%s\nwant alice connected", path, body)
	}
	if out, err := runDesigns(t, server, "import", "bb", "acme/board", "--folder", "hw"); err != nil || !strings.HasPrefix(out, "designs/bb\tadded\n") {
		t.Errorf("an import after alice connected = %q, %v; want designs/bb added through her connection", out, err)
	}
}

// A GitHub App with no --github-allow only connects GitHub, so serve takes it with --auth or without,
// and needs --connections-key either way. --github-allow still needs --auth tokens (agni issue 2036).
func TestServeTakesAGitHubAppThatOnlyConnects(t *testing.T) {
	t.Setenv("AGNI_TEST_SECRET", "s")
	t.Setenv("AGNI_TEST_CONNECTIONS_KEY", strings.Repeat("5e", 32))
	t.Setenv("AGNI_CONFIG_DIR", t.TempDir())
	dir := t.TempDir()
	store := "file:///" + strings.TrimPrefix(filepath.ToSlash(filepath.Join(dir, "store")), "/")
	uploads := "file:///" + strings.TrimPrefix(filepath.ToSlash(filepath.Join(dir, "uploads")), "/")
	// 192.0.2.1 can't be bound, so a run that passes the flags fails at listen instead of serving.
	base := []string{"serve", "--store", store, "--uploads", uploads, "--addr", "192.0.2.1:0", "--github-client-id", appClientID, "--github-client-secret", "env:AGNI_TEST_SECRET"}
	key := []string{"--connections-key", "env:AGNI_TEST_CONNECTIONS_KEY"}
	tokens := []string{"--auth", authgate.Tokens}
	join := func(parts ...[]string) []string {
		var out []string
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{join(base, key), "listen"},
		{join(base, key, tokens), "listen"},
		// The enterprise bundle passes an empty --github-allow= when its .env leaves it empty.
		{join(base, key, tokens, []string{"--github-allow="}), "listen"},
		{base, "needs --connections-key"},
		{join(base, key, []string{"--github-allow", "org:acme"}), "--github-allow needs --auth tokens"},
	} {
		cmd := rootCmd()
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(c.args)
		if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("agni %s = %v; want an error saying %q", strings.Join(c.args, " "), err, c.want)
		}
	}
}
