package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/panyam/mcpkit/client"
	"github.com/panyam/mcpkit/core"
	"github.com/panyam/oneauth/oauth2/oidc/oidctest"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/mcpauth"
)

// TestExerciseMCPOAuth is mission #2276's exercise, `make -C exercises mcp-oauth` (agni issues 2270
// to 2273). An MCP client connects to agni serve --mcp --auth tokens, registers itself, and signs ada
// in through agni, which signs her in through an OIDC issuer standing in for Entra. Her group, hw,
// holds a grant on one private repo's board and not the other's. The test prints one row per step
// and writes the table to $EXERCISE_OUT/mcp-oauth.md when that is set. It fails on a step that ran
// and failed.
func TestExerciseMCPOAuth(t *testing.T) {
	g := newGrantStore(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + ln.Addr().String()
	iss := oidctest.New(t, oidctest.WithClient(oidcClientID, oidcSecret, base+authgate.OIDCSignInPath+"/callback/"))
	iss.AddUser("u-ada", map[string]any{"email": "ada@example.com", "email_verified": true, "groups": []any{"hw"}})
	o := g.opts("github://acme/board=oidc:group:hw")
	o.listener, o.store, o.mcp, o.publicURL = ln, testStore(t, g.store), mcpHTTP, base
	o.oidcSignIn = &oidcSignIn{issuer: iss.URL, clientID: oidcClientID, clientSecret: oidcSecret, allow: []string{"domain:example.com"}}
	server := serveViewer(t, o)
	x := &mcpOAuthRun{t: t, server: strings.TrimSuffix(server, "/"), iss: iss, store: testStoreURL(t, g.store), open: strings.TrimSuffix(g.open, "/")}

	rows := []exerciseRow{x.refusal()}
	signIn := x.signIn()
	rows = append(rows, signIn)
	if signIn.status == "ok" {
		rows = append(rows, x.toolsAnswer(), x.refreshAndRevoke())
	} else {
		rows = append(rows, exerciseRow{"3. tools answer", "fail", "no token, since step 2 failed"}, exerciseRow{"4. refresh and revoke", "fail", "no token, since step 2 failed"})
	}
	rows = append(rows, openMCPStep(t, g))

	report := "## MCP sign-in exercise (mission #2276)\n\n" + exerciseTable(rows) + "\n"
	fmt.Print(report)
	if out := os.Getenv("EXERCISE_OUT"); out != "" {
		if err := os.MkdirAll(out, 0o750); err == nil {
			_ = os.WriteFile(filepath.Join(out, "mcp-oauth.md"), []byte(report), 0o600)
		}
	}
	for _, r := range rows {
		if r.status == "fail" {
			t.Errorf("%s: %s", r.step, r.detail)
		}
	}
}

// openMCPStep is step 5. The same store served with --mcp-auth none on localhost, and a grant to
// mcp:open on one repo, answers an MCP client that sends no token: the granted board reads, and the
// other repo's board is refused (agni issue 2273).
func openMCPStep(t *testing.T, g *grantStore) exerciseRow {
	const step = "5. open on a trusted network"
	o := g.opts("github://acme/board=" + openMCPCaller)
	o.store, o.mcp, o.mcpAuth = testStore(t, g.store), mcpHTTP, mcpAuthNone
	server := strings.TrimSuffix(serveViewer(t, o), "/")
	c := client.NewClient(server+"/mcp", core.Implementation{Name: "mcp-oauth-exercise", Version: "0"})
	if err := c.Connect(context.Background()); err != nil {
		return exerciseRow{step, "fail", "connecting with no token: " + err.Error()}
	}
	defer c.Close()
	listed, err := toolText(c, "designs", map[string]any{})
	if err != nil {
		return exerciseRow{step, "fail", "designs with no token: " + err.Error()}
	}
	path := func(name string) string {
		m := regexp.MustCompile(`(\S+)\s+\(` + name + `\)`).FindStringSubmatch(listed)
		if m == nil {
			return ""
		}
		return m[1]
	}
	if _, err := toolText(c, "design", map[string]any{"design": path("bb")}); err != nil {
		return exerciseRow{step, "fail", fmt.Sprintf("design bb, granted to %s: %v", openMCPCaller, err)}
	}
	oo, err := storedPath(strings.TrimSuffix(g.open, "/"), "oo")
	if err != nil {
		return exerciseRow{step, "fail", err.Error()}
	}
	if _, err := toolText(c, "design", map[string]any{"design": oo}); err == nil || !strings.Contains(err.Error(), "permission denied") {
		return exerciseRow{step, "fail", fmt.Sprintf("design %s, which no grant opens to %s, answered %v; want permission denied", oo, openMCPCaller, err)}
	}
	if path("bb") == "" || path("oo") != "" {
		return exerciseRow{step, "fail", "designs lists " + listed + "; want bb and not oo"}
	}
	return exerciseRow{step, "ok", "with --mcp-auth none on localhost, a client with no token lists and reads bb, granted to " + openMCPCaller + ", and neither lists nor reads oo"}
}

type exerciseRow struct{ step, status, detail string }

func exerciseTable(rows []exerciseRow) string {
	var b strings.Builder
	b.WriteString("| Step | Status | Detail |\n| --- | --- | --- |\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", r.step, r.status, strings.ReplaceAll(r.detail, "|", "\\|"))
	}
	return b.String()
}

// mcpOAuthRun is one run of the exercise against one server, carrying what each step hands the next.
type mcpOAuthRun struct {
	t       *testing.T
	store   string
	open    string
	server  string
	iss     *oidctest.Server
	client  string
	access  string
	refresh string
}

// redirectURI is where the client asks to be sent back with its code. Nothing listens there: the
// browser stops at the redirect and the run reads the code from it, as a native client's loopback
// listener would (RFC 8252).
const redirectURI = "http://127.0.0.1:1/callback"

func (x *mcpOAuthRun) resource() string { return x.server + "/mcp" }

// refusal is step 1. A call with no token gets 401, and the challenge names the protected resource
// metadata, which names /mcp as the resource and agni as its authorization server (RFC 9728).
func (x *mcpOAuthRun) refusal() exerciseRow {
	const step = "1. refused, with where to sign in"
	req, _ := http.NewRequest(http.MethodPost, x.resource(), strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{}}`))
	req.Header.Set("Content-Type", "application/json")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return exerciseRow{step, "fail", err.Error()}
	}
	r.Body.Close()
	challenge := r.Header.Get("WWW-Authenticate")
	meta := challengeParam(challenge, "resource_metadata")
	if r.StatusCode != http.StatusUnauthorized || meta == "" {
		return exerciseRow{step, "fail", fmt.Sprintf("POST /mcp with no token: %s, WWW-Authenticate %q; want 401 naming resource_metadata", r.Status, challenge)}
	}
	var doc struct {
		Resource             string   `json:"resource"`
		AuthorizationServers []string `json:"authorization_servers"`
	}
	if err := getJSON(meta, &doc); err != nil {
		return exerciseRow{step, "fail", err.Error()}
	}
	if doc.Resource != x.resource() || len(doc.AuthorizationServers) == 0 || doc.AuthorizationServers[0] != x.server {
		return exerciseRow{step, "fail", fmt.Sprintf("%s names resource %q and authorization servers %v", meta, doc.Resource, doc.AuthorizationServers)}
	}
	return exerciseRow{step, "ok", fmt.Sprintf("401 naming %s, which names %s and the server as its authorization server", meta, doc.Resource)}
}

// signIn is step 2. The client reads agni's authorization server metadata, registers itself, and
// sends ada through /authorize with PKCE. agni sends her to its sign-in, which sends her to the
// issuer standing in for Entra. She approves the client on agni's consent page, and the client
// redeems the code for a token bound to /mcp.
func (x *mcpOAuthRun) signIn() exerciseRow {
	const step = "2. sign in"
	fail := func(format string, a ...any) exerciseRow { return exerciseRow{step, "fail", fmt.Sprintf(format, a...)} }
	var as struct {
		Authorization string `json:"authorization_endpoint"`
		Token         string `json:"token_endpoint"`
		Registration  string `json:"registration_endpoint"`
	}
	if err := getJSON(x.server+"/.well-known/oauth-authorization-server", &as); err != nil {
		return fail("the authorization server metadata: %v", err)
	}
	if as.Authorization == "" || as.Token == "" || as.Registration == "" {
		return fail("the metadata names authorize %q, token %q, registration %q", as.Authorization, as.Token, as.Registration)
	}
	body, _ := json.Marshal(map[string]any{"client_name": "mcp-oauth exercise", "redirect_uris": []string{redirectURI},
		"grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"}, "token_endpoint_auth_method": "none"})
	r, err := http.Post(as.Registration, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return fail("registering: %v", err)
	}
	reg, _ := io.ReadAll(r.Body)
	r.Body.Close()
	var client struct {
		ID string `json:"client_id"`
	}
	if r.StatusCode != http.StatusCreated || json.Unmarshal(reg, &client) != nil || client.ID == "" {
		return fail("registering through DCR: %s %s", r.Status, reg)
	}
	x.client = client.ID

	verifier := randomString(48)
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{"response_type": {"code"}, "client_id": {x.client}, "redirect_uri": {redirectURI}, "state": {"st-1"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "resource": {x.resource()}}
	authorize := strings.TrimPrefix(as.Authorization, x.server) + "?" + q.Encode()
	jar, _ := cookiejar.New(nil)
	browser := &http.Client{Jar: jar, CheckRedirect: func(req *http.Request, _ []*http.Request) error {
		if strings.HasPrefix(req.URL.String(), redirectURI) {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	x.iss.SignInAs("u-ada")
	r, err = browser.Get(x.server + authgate.OIDCSignInPath + "?next=" + url.QueryEscape(authorize))
	if err != nil {
		return fail("signing in: %v", err)
	}
	page, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if r.StatusCode != http.StatusOK || r.Request.URL.Path != "/authorize" {
		return fail("after signing in ada ended at %s with %s, want agni's consent page", r.Request.URL.Path, r.Status)
	}
	form := url.Values{}
	for _, m := range hiddenInput.FindAllStringSubmatch(string(page), -1) {
		form.Set(m[1], htmlUnescape(m[2]))
	}
	form.Set("action", "approve")
	r, err = browser.PostForm(x.server+"/authorize", form)
	if err != nil {
		return fail("approving: %v", err)
	}
	r.Body.Close()
	back, err := url.Parse(r.Header.Get("Location"))
	if err != nil || back.Query().Get("code") == "" || back.Query().Get("state") != "st-1" {
		return fail("approving answered %s, sending the client to %q; want its redirect with a code and its state", r.Status, r.Header.Get("Location"))
	}
	tok, err := x.token(url.Values{"grant_type": {"authorization_code"}, "code": {back.Query().Get("code")}, "redirect_uri": {redirectURI},
		"client_id": {x.client}, "code_verifier": {verifier}, "resource": {x.resource()}})
	if err != nil {
		return fail("redeeming the code: %v", err)
	}
	x.access, x.refresh = tok.Access, tok.Refresh
	until, err := x.signedInUntil(jwtSubject(tok.Access))
	if err != nil {
		return fail("%v", err)
	}
	if left := time.Until(until); left < mcpauth.RefreshExpiry-time.Hour || left > mcpauth.RefreshExpiry {
		return fail("agni token ls --person says the sign-in lasts until %s, %s from now; want %s", until.Format(time.RFC3339), left.Round(time.Hour), mcpauth.RefreshExpiry)
	}
	return exerciseRow{step, "ok", fmt.Sprintf("registered as %s, ada signed in through the issuer and approved it, and the code bought an access token and a refresh token good until %s", x.client, until.Format(time.DateOnly))}
}

// signedInUntil is when the newest MCP sign-in of sub ends, as agni token ls --person prints it.
func (x *mcpOAuthRun) signedInUntil(sub string) (time.Time, error) {
	out, err := runCobra(x.t, tokenCmd(), "ls", "--person", sub, "--store", x.store)
	if err != nil {
		return time.Time{}, fmt.Errorf("agni token ls --person %s: %v", sub, err)
	}
	m := regexp.MustCompile(`(?m)^mcp\t.*\tuntil (\S+)$`).FindAllStringSubmatch(out, -1)
	if m == nil {
		return time.Time{}, fmt.Errorf("agni token ls --person %s lists no MCP sign-in: %q", sub, out)
	}
	return time.Parse(time.RFC3339, m[len(m)-1][1])
}

// toolsAnswer is step 3. The client calls the tools with ada's token. A design her group hw is
// granted lists and answers. The other private repo's design isn't listed, and asked for by its path
// it is refused, as it is to her in the viewer.
func (x *mcpOAuthRun) toolsAnswer() exerciseRow {
	const step = "3. tools answer"
	fail := func(format string, a ...any) exerciseRow { return exerciseRow{step, "fail", fmt.Sprintf(format, a...)} }
	c, err := x.mcp(x.access)
	if err != nil {
		return fail("%v", err)
	}
	listed, err := toolText(c, "designs", map[string]any{})
	if err != nil {
		return fail("designs: %v", err)
	}
	path := func(name string) string {
		m := regexp.MustCompile(`(\S+)\s+\(` + name + `\)`).FindStringSubmatch(listed)
		if m == nil {
			return ""
		}
		return m[1]
	}
	bb := path("bb")
	if bb == "" || path("oo") != "" {
		return fail("designs lists %q; want bb and not oo", listed)
	}
	if _, err := toolText(c, "design", map[string]any{"design": bb}); err != nil {
		return fail("design %s, which hw is granted: %v", bb, err)
	}
	oo, err := storedPath(x.open, "oo")
	if err != nil {
		return fail("%v", err)
	}
	if out, err := toolText(c, "design", map[string]any{"design": oo}); err == nil || !strings.Contains(err.Error(), "permission denied") {
		return fail("design %s, which no grant opens to ada, answered %q, %v; want permission denied", oo, out, err)
	}
	return exerciseRow{step, "ok", "designs lists bb and not oo; design answers on bb, which ada's group hw is granted through her sign-in, and refuses oo by its path"}
}

// refreshAndRevoke is step 4. The refresh token buys a new access token. Replaying the used refresh
// token is refused, and as theft it ends the whole chain, the new access token too. Then ada signs in
// again, and the client revokes its own tokens with client_id alone, and neither works. She signs
// in a third time, and an operator revokes her with agni token revoke --person: /mcp refuses her
// new access token at once, and her refresh token buys nothing.
func (x *mcpOAuthRun) refreshAndRevoke() exerciseRow {
	const step = "4. refresh and revoke"
	fail := func(format string, a ...any) exerciseRow { return exerciseRow{step, "fail", fmt.Sprintf(format, a...)} }
	next, err := x.token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {x.refresh}, "client_id": {x.client}, "resource": {x.resource()}})
	if err != nil {
		return fail("refreshing: %v", err)
	}
	if err := x.works(next.Access); err != nil {
		return fail("the refreshed access token: %v", err)
	}
	if _, err := x.token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {x.refresh}, "client_id": {x.client}}); err == nil {
		return fail("the first refresh token bought a token again after it rotated")
	}
	if status := x.status(next.Access); status != http.StatusUnauthorized {
		return fail("/mcp with the chain's access token after its refresh token was replayed answered %d, want 401", status)
	}

	if again := x.signIn(); again.status != "ok" {
		return fail("signing ada in again: %s", again.detail)
	}
	if err := x.works(x.access); err != nil {
		return fail("the new session's access token: %v", err)
	}
	for _, tok := range []string{x.refresh, x.access} {
		if err := x.revoke(tok); err != nil {
			return fail("the client revoking its own token with client_id alone: %v", err)
		}
	}
	if _, err := x.token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {x.refresh}, "client_id": {x.client}}); err == nil {
		return fail("the refresh token bought a token after the client revoked it")
	}
	if status := x.status(x.access); status != http.StatusUnauthorized {
		return fail("/mcp with the access token the client revoked answered %d, want 401", status)
	}

	if again := x.signIn(); again.status != "ok" {
		return fail("signing ada in a third time: %s", again.detail)
	}
	if err := x.works(x.access); err != nil {
		return fail("the third session's access token: %v", err)
	}
	sub := jwtSubject(x.access)
	if sub == "" {
		return fail("the access token names no subject")
	}
	out, err := runCobra(x.t, tokenCmd(), "revoke", "--person", sub, "--store", x.store)
	if err != nil {
		return fail("agni token revoke --person %s: %v", sub, err)
	}
	if status := x.status(x.access); status != http.StatusUnauthorized {
		return fail("/mcp with %s's access token after the revoke answered %d, want 401", sub, status)
	}
	if _, err := x.token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {x.refresh}, "client_id": {x.client}}); err == nil {
		return fail("%s's refresh token bought a token after the revoke", sub)
	}
	return exerciseRow{step, "ok", fmt.Sprintf("a refresh bought a working token, and replaying the used one ended the chain; after a second sign-in the client revoked its own tokens and neither worked; after a third, %s, and /mcp refused the access token and the refresh token bought nothing", strings.TrimSpace(out))}
}

// revoke is the client signing itself out at /oauth/revoke. A public client has no secret, so it
// names itself with client_id alone (RFC 7009 section 2.1).
func (x *mcpOAuthRun) revoke(token string) error {
	r, err := http.PostForm(x.server+"/oauth/revoke", url.Values{"token": {token}, "client_id": {x.client}})
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(r.Body)
		return fmt.Errorf("%s %s", r.Status, body)
	}
	return nil
}

// storedPath is the path the tools name a stored design by, such as uploads/oo/<rev>. It asks the
// grant store's setup server, which runs without --auth and so answers for every design, so a step
// can ask for a design the list leaves out.
func storedPath(open, design string) (string, error) {
	r, err := http.Post(open+"/agni.v1.webapi.DesignService/GetDesign", "application/json", strings.NewReader(`{"name":"designs/`+design+`"}`))
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	var d struct {
		URI string `json:"uri"`
	}
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil || !strings.HasPrefix(d.URI, "mount://") {
		return "", fmt.Errorf("GetDesign %s on the setup server answered %s, uri %q, %v", design, r.Status, d.URI, err)
	}
	return strings.TrimPrefix(d.URI, "mount://"), nil
}

// jwtSubject reads the sub claim from a JWT's payload, unverified, to name the person to revoke.
func jwtSubject(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var c struct {
		Sub string `json:"sub"`
	}
	_ = json.Unmarshal(body, &c)
	return c.Sub
}

type tokenAnswer struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

func (x *mcpOAuthRun) token(form url.Values) (*tokenAnswer, error) {
	r, err := http.PostForm(x.server+"/oauth/token", form)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	body, _ := io.ReadAll(r.Body)
	var t tokenAnswer
	if r.StatusCode != http.StatusOK || json.Unmarshal(body, &t) != nil || t.Access == "" {
		return nil, fmt.Errorf("%s %s", r.Status, body)
	}
	return &t, nil
}

func (x *mcpOAuthRun) mcp(token string) (*client.Client, error) {
	c := client.NewClient(x.resource(), core.Implementation{Name: "mcp-oauth-exercise", Version: "0"}, client.WithClientBearerToken(token))
	if err := c.Connect(context.Background()); err != nil {
		return nil, fmt.Errorf("connecting to /mcp: %w", err)
	}
	return c, nil
}

// works calls the designs tool with token, through an MCP client.
func (x *mcpOAuthRun) works(token string) error {
	c, err := x.mcp(token)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = toolText(c, "designs", map[string]any{})
	return err
}

// status is what /mcp answers a call sent with token. A refusal answers 401 before the body is read.
func (x *mcpOAuthRun) status(token string) int {
	req, _ := http.NewRequest(http.MethodPost, x.resource(), strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0
	}
	r.Body.Close()
	return r.StatusCode
}

// toolText is a tool's text reply, or an error for a tool error.
func toolText(c *client.Client, tool string, args map[string]any) (string, error) {
	res, err := c.ToolCallFull(context.Background(), tool, args)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, part := range res.Content {
		b.WriteString(part.Text)
	}
	if res.IsError {
		return "", fmt.Errorf("tool error: %s", b.String())
	}
	return b.String(), nil
}

var hiddenInput = regexp.MustCompile(`<input[^>]*type="hidden"[^>]*name="([^"]+)"[^>]*value="([^"]*)"`)

func htmlUnescape(s string) string {
	return strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&#34;", `"`, "&quot;", `"`, "&#39;", "'").Replace(s)
}

func getJSON(u string, into any) error {
	r, err := http.Get(u)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	body, _ := io.ReadAll(r.Body)
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s %s", u, r.Status, body)
	}
	return json.Unmarshal(body, into)
}

// challengeParam reads one auth-param from a WWW-Authenticate value.
func challengeParam(header, name string) string {
	i := strings.Index(header, name+`="`)
	if i < 0 {
		return ""
	}
	v := header[i+len(name)+2:]
	if j := strings.Index(v, `"`); j >= 0 {
		return v[:j]
	}
	return ""
}

func randomString(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)[:n]
}
