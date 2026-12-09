// Package authgate asks every caller of an agni server for a token (agni issues 1627 and 1765). agni
// serve and agnids both use it, over the tokens `agni token create` keeps in the shared --store.
package authgate

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	skmw "github.com/panyam/servicekit/middleware"

	"github.com/panyam/oneauth/apiauth"
	"github.com/panyam/oneauth/core"
	"github.com/panyam/oneauth/grpc/connectauth"
	oafs "github.com/panyam/oneauth/stores/fs"

	"github.com/panyam/agni/service"
)

// Tokens is --auth's one value today: callers present a token `agni token create` made (agni
// issue 1627). An identity provider joins it with agni issue 1176.
const Tokens = "tokens"

// StoreDir holds the server's tokens under --store, each as a bcrypt hash and never the
// token itself.
const StoreDir = "tokens"

// SessionCookie carries a browser's token once it signs in at /signin, since a page can't send an
// Authorization header.
const SessionCookie = "agni_session"

// CacheTTL is how long the server trusts a token it has checked before checking it again. A
// revoked token keeps working for up to this long, since `agni token revoke` runs in another
// process and can't clear the server's cache.
var CacheTTL = time.Minute

// Store is the store of the server's tokens, inside the --store folder.
func Store(storeDir string) Keys {
	return oafs.NewFSAPIKeyStore(filepath.Join(storeDir, StoreDir))
}

// Gate refuses every request without a valid token, apart from the health check, the viewer's
// static assets, the sign-in pages, GitHub's push webhook and Graph's notifications. It puts the
// token's subject in the request's context as a service.Caller.
type Gate struct {
	store core.APIKeyStore
	mw    *apiauth.APIMiddleware
	// proxies are the proxies in front of the server that end TLS for it (agni issue 1810). A request
	// they pass on as HTTPS gets Secure cookies, as one the server took over TLS itself does.
	proxies skmw.TrustedProxies
	// github signs people in through a GitHub App, and is set by WithGitHub (agni issue 1772).
	github *githubSignIns
	// oidc signs people in through an OpenID Connect provider, and is set by WithOIDC (agni issue 1811).
	oidc *oidcSignIns
	// devices keeps the device sign-ins agni login starts, in this process unless WithDevices puts
	// them in the store (agni issue 1827).
	devices Devices
	// local signs people in with a local username and password, and is set by WithLocalAccounts (agni
	// issue 1815).
	local *localSignIns
	// brand is what the sign-in page calls this server, set by WithBrand (agni issue 1986).
	brand Brand
	// ownAuth are path prefixes whose handler checks a token of its own, and is set by WithOwnAuth
	// (agni issue 1901).
	ownAuth []string
	// resources are the paths WithResource guards as OAuth protected resources (agni issue 2271).
	resources []*resourceGuard
}

// WithOwnAuth passes every request under each prefix to the wrapped handler unchecked, and copies no
// session cookie into its Authorization header. Use it only for a handler that refuses a request
// without a credential of its own. The viewer rooms' relay is one: it admits a page by the relay
// token that ViewerRoomService minted, and that service sits behind the gate. The relay reads an
// Authorization header before its own token, so the copied session cookie would replace the relay
// token and the relay would refuse every signed-in tab.
func (g *Gate) WithOwnAuth(prefixes ...string) *Gate {
	g.ownAuth = append(g.ownAuth, prefixes...)
	return g
}

// New checks tokens against store. proxies are the proxies that end TLS in front of the server, as
// ParseProxies reads them from --trusted-proxy. Empty trusts no forwarded header, so a cookie is
// Secure only on a request the server took over TLS itself.
func New(store core.APIKeyStore, proxies skmw.TrustedProxies) *Gate {
	g := &Gate{store: store, proxies: proxies, devices: MemoryDevices()}
	g.mw = &apiauth.APIMiddleware{APIKeyStore: store, APIKeyCache: &apiauth.APIKeyCacheConfig{TTL: CacheTTL}}
	rpc := connectauth.OnAuthError(g.mw)
	g.mw.OnAuthError = func(w http.ResponseWriter, r *http.Request, err error) {
		// A person opening a page goes to sign in. A program gets a refusal in its own protocol.
		if r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept"), "text/html") {
			http.Redirect(w, r, "/signin?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		rpc(w, r, err)
	}
	return g
}

// Wrap guards next.
func (g *Gate) Wrap(next http.Handler) http.Handler {
	asCaller := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller := service.Caller{Subject: apiauth.GetSubjectFromAPIContext(r.Context()), Claims: Claims(apiauth.GetScopesFromAPIContext(r.Context()))}
		if c := tokenClaims(apiauth.GetCustomClaimsFromContext(r.Context())); c != nil {
			caller.Claims = c
		}
		next.ServeHTTP(w, r.WithContext(service.WithCaller(r.Context(), caller)))
	})
	checked := g.mw.ValidateToken(asCaller)
	type guarded struct {
		*resourceGuard
		checked http.Handler
	}
	resources := make([]guarded, len(g.resources))
	for i, rg := range g.resources {
		resources[i] = guarded{rg, rg.mw.ValidateToken(asCaller)}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == AnyDevicePath || r.URL.Path == AnyDeviceTokenPath {
			g.anyDevice(w, r)
			return
		}
		if g.github != nil && g.github.serve(g, w, r) {
			return
		}
		if g.oidc != nil && g.oidc.serve(g, w, r) {
			return
		}
		if g.local != nil && r.URL.Path == LocalSignInPath {
			g.local.serve(g, w, r)
			return
		}
		// A provider's routes on a server that doesn't offer it answer 404, so agni login --with names
		// the missing provider rather than meeting the token check.
		for _, p := range []string{SignInPath, OIDCSignInPath, LocalSignInPath} {
			if r.URL.Path == p || strings.HasPrefix(r.URL.Path, p+"/") {
				http.Error(w, "this server doesn't sign people in that way", http.StatusNotFound)
				return
			}
		}
		switch {
		case r.URL.Path == "/signin":
			g.signIn(w, r)
			return
		case r.URL.Path == "/signout":
			g.signOut(w, r)
			return
		case r.URL.Path == "/healthz", r.URL.Path == "/readyz", strings.HasPrefix(r.URL.Path, "/static/"), r.URL.Path == "/hooks/github", r.URL.Path == "/hooks/msgraph", r.URL.Path == "/hooks/azure", r.URL.Path == BrandLogoPath:
			// A load balancer checks health without a token, and the viewer's scripts and styles
			// hold nothing a token protects. GitHub sends a webhook with no token, and its handler
			// checks the delivery's signature instead (agni issue 1726). The sign-in page shows the
			// brand's logo before anyone has signed in.
			next.ServeHTTP(w, r)
			return
		}
		for _, p := range g.ownAuth {
			if strings.HasPrefix(r.URL.Path, p) {
				next.ServeHTTP(w, r)
				return
			}
		}
		for _, rg := range resources {
			if r.URL.Path == rg.MetadataPath() {
				// A client reads where to sign in before it has signed in.
				rg.metadata.ServeHTTP(w, r)
				return
			}
		}
		if r.Header.Get("Authorization") == "" {
			if c, err := r.Cookie(SessionCookie); err == nil && c.Value != "" {
				r = r.Clone(r.Context())
				r.Header.Set("Authorization", "Bearer "+c.Value)
			}
		}
		for _, rg := range resources {
			if rg.covers(r.URL.Path) {
				rg.checked.ServeHTTP(w, r)
				return
			}
		}
		checked.ServeHTTP(w, r)
	})
}

// signInPage is the page a person signs in on (agni issue 1986). Provider buttons come first. The
// username form follows, and the token form, which is mostly for operators and scripts, folds into a
// <details> when another way to sign in is offered. The marks are inline SVG, so the page loads
// nothing from elsewhere. The GitHub button follows GitHub's logo guidelines: the mark, "Sign in with
// GitHub", and GitHub's dark button.
var signInPage = template.Must(template.New("signin").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sign in to {{or .Brand "Agni"}}</title>
<style>
:root { color-scheme: light dark; }
body { font: 15px/1.5 system-ui, sans-serif; max-width: 26rem; margin: 4rem auto; padding: 0 16px; }
input { width: 100%; box-sizing: border-box; padding: .5rem; font: inherit; }
button { margin-top: .75rem; padding: .5rem 1rem; font: inherit; }
.error { color: #c0392b; }
.providers { display: flex; flex-direction: column; gap: .75rem; margin: 1.5rem 0; }
a.provider { display: flex; align-items: center; justify-content: center; gap: .6rem; padding: .65rem 1rem; border-radius: 6px; text-decoration: none; font-weight: 600; }
a.provider svg { width: 20px; height: 20px; flex: none; }
a.github { background: #24292f; color: #fff; border: 1px solid #24292f; }
a.github:hover { background: #32383f; }
a.oidc { background: #fff; color: #1f2328; border: 1px solid #d0d7de; }
a.oidc:hover { background: #f6f8fa; }
details { margin-top: 1.5rem; }
.brand-logo { display: block; max-height: 48px; max-width: 100%; margin-bottom: 1rem; }
.note { color: #57606a; }
summary { cursor: pointer; }
</style></head>
<body>
{{if .Logo}}<img class="brand-logo" src="{{.Logo}}" alt="">{{end}}
<h1>Sign in to {{or .Brand "Agni"}}</h1>
{{if .Note}}<p class="note">{{.Note}}</p>{{end}}
{{if .Error}}<p class="error" role="alert">{{.Error}}</p>{{end}}
{{if or .GitHub .OIDC}}<div class="providers">
{{if .GitHub}}<a class="provider github" href="/signin/github?next={{.Next}}"><svg viewBox="0 0 16 16" aria-hidden="true"><path fill="currentColor" d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0 0 16 8c0-4.42-3.58-8-8-8z"/></svg>Sign in with GitHub</a>{{end}}
{{if .OIDC}}<a class="provider oidc" href="/signin/oidc?next={{.Next}}">{{if eq .OIDCMark "microsoft"}}<svg viewBox="0 0 21 21" aria-hidden="true"><rect x="1" y="1" width="9" height="9" fill="#f25022"/><rect x="11" y="1" width="9" height="9" fill="#7fba00"/><rect x="1" y="11" width="9" height="9" fill="#00a4ef"/><rect x="11" y="11" width="9" height="9" fill="#ffb900"/></svg>{{else if eq .OIDCMark "google"}}<svg viewBox="0 0 18 18" aria-hidden="true"><path fill="#4285F4" d="M17.64 9.2045c0-.6381-.0573-1.2518-.1636-1.8409H9v3.4814h4.8436c-.2086 1.125-.8427 2.0782-1.7959 2.7164v2.2581h2.9087c1.7018-1.5668 2.6836-3.874 2.6836-6.615z"/><path fill="#34A853" d="M9 18c2.43 0 4.4673-.806 5.9564-2.1805l-2.9087-2.2581c-.8059.54-1.8368.859-3.0477.859-2.344 0-4.3282-1.5831-5.036-3.7104H.9574v2.3318C2.4382 15.9832 5.4818 18 9 18z"/><path fill="#FBBC05" d="M3.964 10.71c-.18-.54-.2822-1.1168-.2822-1.71s.1023-1.17.2823-1.71V4.9582H.9573A8.9965 8.9965 0 0 0 0 9c0 1.4523.3477 2.8268.9573 4.0418L3.964 10.71z"/><path fill="#EA4335" d="M9 3.5795c1.3214 0 2.5077.4541 3.4405 1.346l2.5813-2.5814C13.4632.8918 11.426 0 9 0 5.4818 0 2.4382 2.0168.9573 4.9582L3.964 7.29C4.6718 5.1627 6.6559 3.5795 9 3.5795z"/></svg>{{else}}<svg viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><circle cx="5" cy="8" r="3"/><path d="M8 8h7M12.5 8v2.5M15 8v2"/></svg>{{end}}Sign in with {{.OIDC}}</a>{{end}}
</div>{{end}}
{{if .Local}}<form method="post" action="/signin/local">
<input type="hidden" name="next" value="{{.Next}}">
<label for="username">Username</label>
<input id="username" name="username" autocomplete="username" required autofocus>
<label for="password">Password</label>
<input id="password" name="password" type="password" autocomplete="current-password" required>
<button type="submit">Sign in</button>
</form>{{end}}
{{if or .GitHub .OIDC .Local}}<details>
<summary>Sign in with a token</summary>
<p>Paste the token this server's operator gave you, made with <code>agni token create</code>.</p>{{else}}<p>This server asks who you are. Paste the token its operator gave you, made with <code>agni token create</code>.</p>{{end}}
<form method="post" action="/signin">
<input type="hidden" name="next" value="{{.Next}}">
<label for="token">Token</label>
<input id="token" name="token" type="password" autocomplete="off" required{{if not (or .GitHub .OIDC .Local)}} autofocus{{end}}>
<button type="submit">Sign in</button>
</form>
{{if or .GitHub .OIDC .Local}}</details>{{end}}
</body></html>
`))

// signInView is what the sign-in page shows. GitHub offers the GitHub button, a non-empty OIDC
// offers the OIDC provider's button under that label, and Local offers the username and password
// form. OIDCMark picks the OIDC button's mark (see issuerMark).
type signInView struct {
	Next, Error string
	// Brand, Logo and Note are the deployment's own name, logo URL and line of text (see Brand).
	Brand, Logo, Note string
	GitHub      bool
	OIDC        string
	OIDCMark    string
	Local       bool
}

// issuerMark names the mark the OIDC button shows for an issuer: "microsoft" for Microsoft Entra ID,
// "google" for Google, and "" for a neutral key on any other provider.
func issuerMark(issuer string) string {
	u, err := url.Parse(issuer)
	if err != nil {
		return ""
	}
	switch strings.ToLower(u.Hostname()) {
	case "login.microsoftonline.com", "sts.windows.net", "login.microsoft.com":
		return "microsoft"
	case "accounts.google.com":
		return "google"
	}
	return ""
}

// Brand is what a deployment calls its server on the sign-in page (agni issue 1986). Name replaces
// "Agni", Logo is the URL of an image shown above the heading, and Note is one line of text under it,
// such as whose server this is. The zero value is agni's own page.
type Brand struct {
	Name, Logo, Note string
}

// BrandLogoPath is where a server serves the logo a Brand names by file. The gate lets anyone fetch
// it, since the sign-in page shows it before anyone has signed in.
const BrandLogoPath = "/brand/logo"

// WithBrand shows b on the sign-in page, and returns g.
func (g *Gate) WithBrand(b Brand) *Gate {
	g.brand = b
	return g
}

// WithDevices keeps the device sign-ins agni login starts in d, and returns g. A server sharing its
// store with other replicas passes StoreDevices, so the CLI's token poll can reach any of them
// (agni issue 1827). It applies to GitHub and OIDC sign-ins set before or after it.
func (g *Gate) WithDevices(d Devices) *Gate {
	g.devices = d
	return g
}

// branded is v with the gate's brand. A nil gate leaves it agni's own.
func (g *Gate) branded(v signInView) signInView {
	if g != nil {
		v.Brand, v.Logo, v.Note = g.brand.Name, g.brand.Logo, g.brand.Note
	}
	return v
}

// signInView is the sign-in page for this gate's providers, going on to next.
func (g *Gate) signInView(next string) signInView {
	page := g.branded(signInView{Next: next, GitHub: g.github != nil, Local: g.local != nil})
	if g.oidc != nil {
		page.OIDC = g.oidc.cfg.Label
		page.OIDCMark = issuerMark(g.oidc.cfg.Issuer)
	}
	return page
}

// signIn shows the sign-in form, and on a post checks the token and keeps it in a session cookie.
func (g *Gate) signIn(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.FormValue("next"))
	page := g.signInView(next)
	if r.URL.Query().Get("github") == "failed" {
		page.Error = "Signing in with GitHub didn't work. Try again, or paste a token."
	}
	if r.URL.Query().Get("oidc") == "failed" {
		page.Error = "Signing in with " + page.OIDC + " didn't work. Try again, or paste a token."
	}
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		token := strings.TrimSpace(r.PostFormValue("token"))
		if _, err := g.store.ValidateAPIKey(r.Context(), &core.ValidateAPIKeyRequest{FullKey: token}); err == nil {
			// Secure is set whenever the browser reached the server over HTTPS, directly or through a
			// trusted proxy. Otherwise the server listens on localhost only (CheckFlags), where a Secure
			// cookie would never come back.
			http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: token, Path: "/", HttpOnly: true, Secure: g.https(r), SameSite: http.SameSiteStrictMode}) // #nosec G124 -- Secure follows HTTPS, as above
			http.Redirect(w, r, next, http.StatusSeeOther)                                                                                                       // #nosec G710 -- next came through safeNext, so it is a path on this server
			return
		}
		page.Error = "That token isn't one this server knows, or it was revoked."
		w.WriteHeader(http.StatusUnauthorized)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = signInPage.Execute(w, page)
}

// signOut forgets the browser's session and goes back to the sign-in form.
func (g *Gate) signOut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: g.https(r), SameSite: http.SameSiteStrictMode}) // #nosec G124 -- Secure follows HTTPS, as in signIn
	http.Redirect(w, r, "/signin", http.StatusSeeOther)
}

// https says the browser reached the server over HTTPS: the server took the request over TLS, or a
// trusted proxy took it over TLS and says so in X-Forwarded-Proto or Forwarded. A forwarded header
// from any other peer is ignored, so a client can't claim HTTPS for itself.
func (g *Gate) https(r *http.Request) bool { return g.proxies.IsHTTPS(r) }

// safeNext is where a sign-in goes on to: a path on this server, or "/". A full URL or a
// scheme-relative "//host" would send a person off the server.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return "/"
	}
	return next
}

// ParseProxies reads --trusted-proxy, each an address or a CIDR range such as 10.0.0.0/8.
// servicekit's middleware owns the type, so every service on servicekit reads forwarding headers the
// same way (panyam/servicekit#67).
func ParseProxies(entries []string) (skmw.TrustedProxies, error) {
	out, err := skmw.ParseTrustedProxies(entries)
	if err != nil {
		return nil, fmt.Errorf("--trusted-proxy: %w", err)
	}
	return out, nil
}

// CheckFlags refuses a combination of --auth and the TLS flags that would serve tokens badly. A
// server with trusted proxies may serve plain HTTP on any address, since the proxies end TLS in front
// of it (agni issue 1810).
func CheckFlags(auth, store, tlsCert, tlsKey, addr string, proxies skmw.TrustedProxies) error {
	if (tlsCert == "") != (tlsKey == "") {
		return fmt.Errorf("--tls-cert and --tls-key go together; pass both or neither")
	}
	switch auth {
	case "":
		return nil
	case Tokens:
	default:
		return fmt.Errorf("--auth %q: the one kind this build checks is %q", auth, Tokens)
	}
	if store == "" {
		return fmt.Errorf("--auth %s needs --store, where the tokens agni token create makes are kept", Tokens)
	}
	// servicekit's startup check decides, and the refusal names agni's flags.
	switch err := skmw.CheckPlaintext(addr, tlsCert != "", proxies); {
	case errors.Is(err, skmw.ErrPlaintextCredentials):
		return fmt.Errorf("--auth %s on %s would send tokens over the network in the clear; pass --tls-cert and --tls-key, name the proxy that ends TLS in front of the server with --trusted-proxy, or listen on localhost only with --addr localhost:8080", Tokens, addr)
	case err != nil:
		return fmt.Errorf("--addr %q: %w", addr, err)
	}
	return nil
}

// Prune deletes the tokens whose expiry is at or before now, and returns how many it deleted (agni
// issue 1778). Each GitHub sign-in mints a token that expires, so without this the store keeps one
// record per sign-in for good. A token with no expiry, as `agni token create` makes, stays, and so
// does a revoked one, which `agni token ls` still lists.
func Prune(ctx context.Context, store Keys, now time.Time) (int, error) {
	resp, err := store.CleanupExpiredAPIKeys(ctx, &core.CleanupExpiredAPIKeysRequest{Now: now})
	if err != nil {
		return 0, err
	}
	return resp.Removed, nil
}

// List returns every token in the store, newest first, without their hashes.
func List(ctx context.Context, store Keys) ([]*core.APIKey, error) {
	resp, err := store.ListAPIKeys(ctx, &core.ListAPIKeysRequest{})
	if err != nil {
		return nil, err
	}
	out := resp.APIKeys
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
