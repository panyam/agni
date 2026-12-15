package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"

	skmw "github.com/panyam/servicekit/middleware"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/service"
)

// The ways /mcp may check its callers (agni issue 2273), as --mcp-auth names them.
const (
	// mcpAuthOAuth signs each client in through agni's authorization server, the default with --auth.
	mcpAuthOAuth = "oauth"
	// mcpAuthNone serves /mcp with no sign-in, to the networks --trusted-network names.
	mcpAuthNone = "none"
)

// openMCPCaller is who a call to an open /mcp acts as on a server with --auth. A grant names it as it
// names a person, such as --grant github://acme/board=mcp:open, so the operator says which sources
// open MCP reads.
const openMCPCaller = "mcp:open"

// checkMCPAuth settles --mcp-auth against --auth, --addr and --trusted-network, and returns the mode
// /mcp runs in. Empty takes oauth with --auth and none without it. A /mcp anyone on the network could
// call with no sign-in refuses to start: it needs --trusted-network unless the server listens on
// localhost alone.
func checkMCPAuth(mode, auth, addr string, networks []string) (string, []netip.Prefix, error) {
	if mode == "" {
		mode = mcpAuthNone
		if auth != "" {
			mode = mcpAuthOAuth
		}
	}
	nets := make([]netip.Prefix, 0, len(networks))
	for _, n := range networks {
		p, err := netip.ParsePrefix(n)
		if err != nil {
			return "", nil, fmt.Errorf("--trusted-network %q: want a CIDR such as 10.0.0.0/8", n)
		}
		nets = append(nets, p.Masked())
	}
	switch mode {
	case mcpAuthOAuth:
		if auth == "" {
			return "", nil, fmt.Errorf("--mcp-auth %s signs MCP clients in, so it needs --auth %s", mcpAuthOAuth, authgate.Tokens)
		}
		if len(nets) > 0 {
			return "", nil, fmt.Errorf("--trusted-network opens /mcp to a network, so it goes with --mcp-auth %s", mcpAuthNone)
		}
	case mcpAuthNone:
		if len(nets) == 0 && errors.Is(skmw.CheckPlaintext(addr, false, nil), skmw.ErrPlaintextCredentials) {
			return "", nil, fmt.Errorf("/mcp would answer anyone who reaches %s, with no sign-in; name the networks that may call it with --trusted-network, such as --trusted-network 10.0.0.0/8 (0.0.0.0/0 for every address), sign MCP clients in with --auth %s, or listen on localhost only", addr, authgate.Tokens)
		}
	default:
		return "", nil, fmt.Errorf("--mcp-auth takes %s or %s, not %q", mcpAuthOAuth, mcpAuthNone, mode)
	}
	return mode, nets, nil
}

// openMCP guards an /mcp that signs no one in. A call from outside nets gets 403, reading the
// caller's address through proxies. With signedIn, the server signs people in elsewhere, and a call
// here acts as openMCPCaller, so grants decide what it reads. No nets admits every address.
func openMCP(next http.Handler, nets []netip.Prefix, proxies skmw.TrustedProxies, signedIn bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(nets) > 0 && !inNetworks(proxies.ClientIP(r), nets) {
			http.Error(w, "this server's /mcp answers only the networks --trusted-network names", http.StatusForbidden)
			return
		}
		if signedIn {
			r = r.WithContext(service.WithCaller(r.Context(), service.Caller{Subject: openMCPCaller}))
		}
		next.ServeHTTP(w, r)
	})
}

func inNetworks(ip string, nets []netip.Prefix) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, n := range nets {
		if n.Contains(a) {
			return true
		}
	}
	return false
}

// mcpLinkBase is where an MCP answer's viewer links point: the server's public URL when it has one,
// since behind an ingress the address it listens on is the pod's own, else that address.
func mcpLinkBase(publicURL, listening string) string {
	if publicURL != "" {
		return strings.TrimSuffix(publicURL, "/")
	}
	return strings.TrimSuffix(listening, "/")
}
