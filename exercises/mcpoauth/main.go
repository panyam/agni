// Command mcpoauth is mission #2276's exercise, `make -C exercises mcp-oauth` (agni issue 2270). An
// MCP client connects to `agni serve --mcp --auth tokens` and signs in through agni, which signs the
// person in through an OIDC issuer standing in for Entra. It prints a step table and writes it to
// -out. A step whose ticket hasn't landed waits on it, and any step that runs and fails fails the
// exercise.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	agni := flag.String("agni", "bin/agni", "the agni binary to serve")
	mount := flag.String("mount", "tut=examples/tutorial-project", "the mount the server reads, name=path")
	out := flag.String("out", "", "a directory to write mcp-oauth.md into")
	flag.Parse()
	rows, err := exercise(*agni, *mount)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mcpoauth:", err)
		os.Exit(1)
	}
	report := "## MCP sign-in exercise (mission #2276)\n\n" + table(rows) + "\n"
	fmt.Print(report)
	if *out != "" {
		if err := os.MkdirAll(*out, 0o750); err == nil {
			_ = os.WriteFile(filepath.Join(*out, "mcp-oauth.md"), []byte(report), 0o600)
		}
	}
	for _, r := range rows {
		if r.status == "fail" {
			os.Exit(1)
		}
	}
}

type row struct{ step, status, detail string }

func table(rows []row) string {
	var b strings.Builder
	b.WriteString("| Step | Status | Detail |\n| --- | --- | --- |\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", r.step, r.status, strings.ReplaceAll(r.detail, "|", "\\|"))
	}
	return b.String()
}

func waits(step, ticket, what string) row {
	return row{step, "waits", "waits on " + ticket + ": " + what}
}

func exercise(agni, mount string) ([]row, error) {
	name, dir, ok := strings.Cut(mount, "=")
	if !ok {
		return nil, fmt.Errorf("-mount %q is not name=path", mount)
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if agni, err = filepath.Abs(agni); err != nil {
		return nil, err
	}
	s, err := serve(agni, name+"="+root)
	if err != nil {
		return nil, err
	}
	defer s.stop()
	return []row{
		refusal(s),
		waits("2. sign in", "#2272", "the client registers through DCR and signs in with PKCE through agni and the fake Entra"),
		waits("3. tools answer", "#2272", "designs, check and query answer on a granted board, and an ungranted design doesn't list"),
		waits("4. refresh and revoke", "#2272", "a refresh token works after the access token expires, and a revoked person is refused"),
		waits("5. open on localhost", "#2273", "with --mcp-auth none the tools answer with no token"),
	}, nil
}

// server is one agni serve the exercise started.
type server struct {
	url  string
	stop func()
}

func serve(agni, mount string) (*server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	addr := ln.Addr().String()
	ln.Close()
	url := "http://" + addr
	state, err := os.MkdirTemp("", "agni-mcp-oauth-")
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(agni, "serve", "--addr", addr, "--mcp", "--auth", "tokens", // #nosec G204 -- the agni binary this exercise was pointed at
		"--store", "file://"+filepath.ToSlash(filepath.Join(state, "store")), "--mount", mount, "--public-url", url)
	// Run from the empty state folder, so serve finds no web/ and serves the API alone: the sign-in
	// pages come from the auth gate, not the viewer bundle.
	cmd.Dir = state
	cmd.Env = append(os.Environ(), "HOME="+state)
	logf, err := os.Create(filepath.Join(state, "serve.log"))
	if err != nil {
		return nil, err
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	stop := func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		logf.Close()
		_ = os.RemoveAll(state)
	}
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if r, err := http.Get(url + "/healthz"); err == nil {
			r.Body.Close()
			if r.StatusCode == http.StatusOK {
				return &server{url: url, stop: stop}, nil
			}
		}
	}
	stop()
	return nil, fmt.Errorf("agni serve didn't answer /healthz at %s within 30s", url)
}

// refusal is step 1. A call with no token gets 401, and the challenge names the protected resource
// metadata, which names /mcp as the resource and agni as its authorization server (RFC 9728).
func refusal(s *server) row {
	const step = "1. refused, with where to sign in"
	req, _ := http.NewRequest(http.MethodPost, s.url+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return row{step, "fail", err.Error()}
	}
	r.Body.Close()
	challenge := r.Header.Get("WWW-Authenticate")
	if r.StatusCode != http.StatusUnauthorized {
		return row{step, "fail", fmt.Sprintf("POST /mcp with no token answered %s, want 401", r.Status)}
	}
	meta := param(challenge, "resource_metadata")
	if meta == "" {
		return row{step, "fail", fmt.Sprintf("the 401's WWW-Authenticate is %q, with no resource_metadata", challenge)}
	}
	m, err := http.Get(meta)
	if err != nil {
		return row{step, "fail", err.Error()}
	}
	defer m.Body.Close()
	body, _ := io.ReadAll(m.Body)
	if m.StatusCode != http.StatusOK {
		return row{step, "fail", fmt.Sprintf("GET %s answered %s", meta, m.Status)}
	}
	var doc struct {
		Resource             string   `json:"resource"`
		AuthorizationServers []string `json:"authorization_servers"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return row{step, "fail", fmt.Sprintf("%s: %v", meta, err)}
	}
	if doc.Resource != s.url+"/mcp" || len(doc.AuthorizationServers) == 0 || doc.AuthorizationServers[0] != s.url {
		return row{step, "fail", fmt.Sprintf("%s names resource %q and authorization servers %v, want %s/mcp and %s", meta, doc.Resource, doc.AuthorizationServers, s.url, s.url)}
	}
	return row{step, "ok", fmt.Sprintf("401 naming %s, which names %s as the resource and %s as its authorization server", meta, doc.Resource, doc.AuthorizationServers[0])}
}

// param reads one auth-param from a WWW-Authenticate value, quoted or not.
func param(header, name string) string {
	i := strings.Index(header, name+"=")
	if i < 0 {
		return ""
	}
	v := header[i+len(name)+1:]
	if strings.HasPrefix(v, `"`) {
		v = v[1:]
		if j := strings.Index(v, `"`); j >= 0 {
			return v[:j]
		}
		return v
	}
	if j := strings.IndexAny(v, ", "); j >= 0 {
		return v[:j]
	}
	return v
}
