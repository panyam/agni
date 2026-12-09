package authgate

import (
	"net/http"
	"strings"

	"github.com/panyam/oneauth/apiauth"
	"github.com/panyam/oneauth/core"
)

// ProtectedResourcePrefix starts the path of a protected resource's metadata document (RFC 9728 §3).
// The resource's own path follows it, so /mcp's is /.well-known/oauth-protected-resource/mcp.
const ProtectedResourcePrefix = "/.well-known/oauth-protected-resource"

// Resource is a path the gate guards as an OAuth protected resource (agni issue 2271), as the MCP
// authorization spec asks of /mcp. A refused call there gets a challenge naming the resource's
// metadata document, which names the resource and agni as its authorization server, so an MCP
// client finds where to sign in. The gate serves that document to anyone.
type Resource struct {
	// Path is the resource's path, such as /mcp. The gate guards it and everything under it.
	Path string
	// PublicURL is the server's URL as a client reaches it, such as https://agni.example.com, with no
	// trailing slash. The resource is PublicURL+Path, and the authorization server is PublicURL.
	PublicURL string
	// Tokens, when set, checks the access tokens agni's authorization server mints (agni issue 2272).
	// The resource then takes one whose audience is its URL, as well as a token from agni token create.
	Tokens apiauth.TokenValidator
	// Revoked refuses an access token revoked before it expires.
	Revoked core.TokenBlacklist
}

// URL is the resource's identifier: the URL a client calls, and the audience a token for it carries.
func (r Resource) URL() string { return r.PublicURL + r.Path }

// MetadataPath is where the gate serves the resource's metadata document.
func (r Resource) MetadataPath() string { return ProtectedResourcePrefix + r.Path }

func (r Resource) covers(path string) bool {
	return path == r.Path || strings.HasPrefix(path, r.Path+"/")
}

// resourceGuard is a Resource and the middleware that checks its calls. The middleware takes the
// same tokens as the rest of the gate. Its refusals are OAuth's own, a JSON error and a challenge
// naming the metadata, where the rest of the gate answers in Connect's form.
type resourceGuard struct {
	Resource
	mw       *apiauth.APIMiddleware
	metadata http.Handler
}

// WithResource guards r as an OAuth protected resource. Calls under r.Path go through a middleware of
// their own, whose refusals name r's metadata document, and the gate serves that document with no
// token. Every other path keeps the gate's usual refusal.
func (g *Gate) WithResource(r Resource) *Gate {
	r.PublicURL = strings.TrimSuffix(r.PublicURL, "/")
	mw := &apiauth.APIMiddleware{
		APIKeyStore:         g.store,
		APIKeyCache:         &apiauth.APIKeyCacheConfig{TTL: CacheTTL},
		ResourceMetadataURL: r.PublicURL + r.MetadataPath(),
		Validator:           r.Tokens,
		JWTIssuer:           r.PublicURL,
		JWTAudience:         r.URL(),
		Blacklist:           r.Revoked,
	}
	g.resources = append(g.resources, &resourceGuard{
		Resource: r,
		mw:       mw,
		metadata: apiauth.NewProtectedResourceHandler(&apiauth.ProtectedResourceMetadata{
			Resource:               r.URL(),
			AuthorizationServers:   []string{r.PublicURL},
			BearerMethodsSupported: []string{"header"},
		}),
	})
	return g
}

// ClaimsClaim is the access token claim that carries a person's sign-in claims, as agni's
// authorization server mints it (agni issue 2272).
const ClaimsClaim = "agni_claims"

// tokenClaims are the sign-in claims an access token carries in ClaimsClaim, or nil for a token
// that carries none, such as one from agni token create.
func tokenClaims(custom map[string]any) []string {
	l, _ := custom[ClaimsClaim].([]any)
	var out []string
	for _, v := range l {
		if c, ok := v.(string); ok {
			out = append(out, c)
		}
	}
	return out
}

// SignedIn is the person signed in on r's session cookie, and their sign-in claims, or "" when no
// one is. agni's authorization server reads it at /authorize, which the gate passes through.
func (g *Gate) SignedIn(r *http.Request) (string, []string) {
	c, err := r.Cookie(SessionCookie)
	if err != nil || c.Value == "" {
		return "", nil
	}
	got, err := g.store.ValidateAPIKey(r.Context(), &core.ValidateAPIKeyRequest{FullKey: c.Value})
	if err != nil || got.APIKey == nil {
		return "", nil
	}
	return got.APIKey.Subject, Claims(got.APIKey.Scopes)
}
