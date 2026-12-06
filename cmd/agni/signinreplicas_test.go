package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/mounts/github/githubtest"

	"github.com/panyam/agni/internal/authgate"
)

// replicaSignInServers serves two replicas of the viewer behind --auth over one store and one
// uploads folder, each signing people in through a GitHub App on gh that lets acme's members in.
func replicaSignInServers(t *testing.T, gh *githubtest.Server) (a, b string) {
	t.Helper()
	old := authgate.CacheTTL
	authgate.CacheTTL = time.Millisecond
	t.Cleanup(func() { authgate.CacheTTL = old })
	gh.AddApp(appClientID, appSecret)
	t.Setenv("AGNI_TEST_CONNECTIONS_KEY", strings.Repeat("5e", 32))
	t.Setenv("AGNI_CONFIG_DIR", t.TempDir())
	t.Setenv(envToken, "")
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	serve := func() string {
		return serveViewer(t, viewerOpts{store: testStore(t, store), uploadsDir: filepath.Join(dir, "uploads"), auth: authgate.Tokens,
			connectionsKey: "env:AGNI_TEST_CONNECTIONS_KEY", githubAPI: gh.URL, githubRaw: gh.RawURL(),
			githubSignIn: &githubSignIn{clientID: appClientID, clientSecret: appSecret, allow: []string{"org:acme"}}})
	}
	return serve(), serve()
}

func postDevice(t *testing.T, url string, in, out any) int {
	t.Helper()
	body, _ := json.Marshal(in)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 300 && out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	return resp.StatusCode
}

// agni login starts a sign-in with one request and polls for its token with others. Behind several
// replicas the poll can reach a server other than the one that started it, and that server finishes
// the sign-in from the shared store (agni issue 1827). Before, the sign-in lived in the first
// server's memory, and the second answered 404.
func TestAgniLoginFinishesWhenItsPollReachesAnotherReplica(t *testing.T) {
	gh := githubtest.New(t)
	alice := gh.AddUser("alice", "acme")
	a, b := replicaSignInServers(t, gh)

	var start authgate.DeviceStart
	if code := postDevice(t, a+authgate.DevicePath, struct{}{}, &start); code != http.StatusOK || start.Handle == "" {
		t.Fatalf("starting a sign-in on replica a answered %d, %+v", code, start)
	}
	if !alice.Approve(start.UserCode) {
		t.Fatalf("GitHub doesn't know the code %s", start.UserCode)
	}
	var tok authgate.DeviceToken
	deadline := time.Now().Add(20 * time.Second)
	for {
		tok = authgate.DeviceToken{}
		code := postDevice(t, b+authgate.DeviceTokenPath, map[string]string{"handle": start.Handle}, &tok)
		if code == http.StatusOK {
			break
		}
		if code != http.StatusAccepted || time.Now().After(deadline) {
			t.Fatalf("polling replica b for the sign-in replica a started answered %d; want the token", code)
		}
	}
	if tok.Token == "" || tok.Subject != "github:alice" {
		t.Fatalf("replica b answered %+v; want alice's token", tok)
	}
	if code := postDevice(t, a+authgate.DeviceTokenPath, map[string]string{"handle": start.Handle}, nil); code != http.StatusNotFound {
		t.Errorf("polling replica a after b finished the sign-in answered %d; want 404, since a sign-in ends once", code)
	}
}
