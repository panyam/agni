package main

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/service"
)

// --mcp-auth defaults to oauth with --auth and none without it, and refuses an /mcp that anyone on
// the network could call with no sign-in (agni issue 2273).
func TestMCPAuthRefusesAnOpenMCPOnTheNetwork(t *testing.T) {
	for _, c := range []struct {
		name, mode, auth, addr string
		nets                   []string
		want, err              string
	}{
		{"oauth by default with --auth", "", authgate.Tokens, "0.0.0.0:8080", nil, mcpAuthOAuth, ""},
		{"none by default on localhost", "", "", "127.0.0.1:8080", nil, mcpAuthNone, ""},
		{"none on localhost needs no network", mcpAuthNone, authgate.Tokens, "localhost:8080", nil, mcpAuthNone, ""},
		{"none on the network names who may call", mcpAuthNone, authgate.Tokens, "0.0.0.0:8080", []string{"10.0.0.0/8"}, mcpAuthNone, ""},
		{"none on the network with no network", mcpAuthNone, authgate.Tokens, "0.0.0.0:8080", nil, "", "--trusted-network"},
		{"no --auth on the network", "", "", ":8080", nil, "", "--trusted-network"},
		{"oauth with no --auth", mcpAuthOAuth, "", "127.0.0.1:8080", nil, "", "needs --auth tokens"},
		{"a network with oauth", mcpAuthOAuth, authgate.Tokens, "127.0.0.1:8080", []string{"10.0.0.0/8"}, "", "goes with --mcp-auth none"},
		{"a bad network", mcpAuthNone, "", "127.0.0.1:8080", []string{"10.0.0.0"}, "", "want a CIDR"},
		{"a bad mode", "open", "", "127.0.0.1:8080", nil, "", "takes oauth or none"},
	} {
		got, _, err := checkMCPAuth(c.mode, c.auth, c.addr, c.nets)
		switch {
		case c.err == "" && (err != nil || got != c.want):
			t.Errorf("%s: checkMCPAuth = %q, %v; want %q", c.name, got, err, c.want)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%s: checkMCPAuth = %q, %v; want an error naming %q", c.name, got, err, c.err)
		}
	}
}

// An open /mcp answers only the trusted networks, and on a server with --auth a call acts as
// mcp:open, so grants decide what it reads.
func TestAnOpenMCPAnswersItsNetworksAsMCPOpen(t *testing.T) {
	var caller string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller = service.CallerFrom(r.Context()).Subject
		w.WriteHeader(http.StatusTeapot)
	})
	h := openMCP(next, []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}, nil, true)
	for _, c := range []struct {
		peer string
		want int
	}{{"10.1.2.3:5000", http.StatusTeapot}, {"192.0.2.7:5000", http.StatusForbidden}, {"[::ffff:10.9.9.9]:5000", http.StatusTeapot}} {
		caller = ""
		r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		r.RemoteAddr = c.peer
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("a call from %s: %d, want %d", c.peer, w.Code, c.want)
		}
		if w.Code == http.StatusTeapot && caller != openMCPCaller {
			t.Errorf("a call from %s acted as %q, want %s", c.peer, caller, openMCPCaller)
		}
	}
}

// agni serve refuses to start when /mcp would answer the whole network with no sign-in, and says
// which flag to add.
func TestServeRefusesAnOpenMCPOnEveryAddress(t *testing.T) {
	_, err := runCobra(t, serveCmd(), "--mcp", "--addr", "0.0.0.0:0")
	if err == nil || !strings.Contains(err.Error(), "--trusted-network") {
		t.Fatalf("serve --mcp on 0.0.0.0 with no sign-in = %v; want a refusal naming --trusted-network", err)
	}
}

// An MCP answer behind an ingress links to the public URL, not the pod's address.
func TestMCPLinksPointAtThePublicURL(t *testing.T) {
	if got := mcpLinkBase("https://agni.example.com/", "http://localhost:8080"); got != "https://agni.example.com" {
		t.Errorf("with a public URL, links go to %q; want https://agni.example.com", got)
	}
	if got := mcpLinkBase("", "http://localhost:8080/"); got != "http://localhost:8080" {
		t.Errorf("with none, links go to %q; want http://localhost:8080", got)
	}
}
