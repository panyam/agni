package mcpauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/panyam/oneauth/admin"
	"github.com/panyam/oneauth/apiauth"
	"github.com/panyam/oneauth/core"
	"github.com/panyam/oneauth/httpauth"

	"github.com/panyam/agni/internal/records"
)

// The paths the authorization server answers on. Each checks its own credential, so the gate in
// front of agni passes them through: a client registers and redeems with no person signed in, and
// /authorize reads the person's session itself.
const (
	MetadataPath  = "/.well-known/oauth-authorization-server"
	RegisterPath  = "/apps/dcr"
	AuthorizePath = "/authorize"
	TokenPath     = "/oauth/token" // #nosec G101 -- the token endpoint's path, not a credential
	RevokePath    = "/oauth/revoke"
)

// ClaimsClaim is the access token's claim holding the person's sign-in claims, such as
// "oidc:group:hw", so a grant on a group opens a design to an MCP client as it does to the viewer.
const ClaimsClaim = "agni_claims"

// AccessExpiry is how long an access token lives. A client refreshes it, and a revoked one is
// refused at once through the store's blacklist.
const AccessExpiry = 15 * time.Minute

// RefreshExpiry is how long a sign-in lasts. Each refresh replaces the refresh token and keeps
// the first one's deadline, so a client signs in again this long after the person approved it
// (agni issue 2272).
const RefreshExpiry = 30 * 24 * time.Hour

// Config is what the authorization server needs from agni.
type Config struct {
	// PublicURL is the server's URL as a client reaches it, with no trailing slash. It is the issuer.
	PublicURL string
	// Resource is the URL of the one resource a token opens, <PublicURL>/mcp. Every access token's
	// audience is Resource.
	Resource string
	// SigningKey signs the access tokens, HS256. Replicas given one key accept each other's tokens.
	SigningKey []byte
	// Stores keep what outlives a request.
	Stores *Stores
	// SignedIn returns the person signed in on r's session and their sign-in claims, or "" when no
	// one is. /authorize sends a person who isn't to LoginPath.
	SignedIn func(r *http.Request) (subject string, claims []string)
	// LoginPath is agni's sign-in page. It returns the person to its next query parameter.
	LoginPath string
	// HTTPS reports whether r reached the server over HTTPS, for the consent form's cookie.
	HTTPS func(r *http.Request) bool
}

// Server is agni's OAuth authorization server for /mcp.
type Server struct {
	cfg      Config
	oa       *apiauth.OneAuth
	claims   records.Store
	revoked  core.TokenBlacklist
	metadata *apiauth.ASServerMetadata
}

// New builds the server. It mounts nothing until Mount.
func New(cfg Config) (*Server, error) {
	if cfg.PublicURL == "" || cfg.Resource == "" || len(cfg.SigningKey) < 32 || cfg.Stores == nil || cfg.SignedIn == nil {
		return nil, errors.New("mcpauth: a public URL, a resource, a signing key of 32 bytes or more, stores and SignedIn are required")
	}
	s := &Server{cfg: cfg, claims: records.Sub(cfg.Stores.Records, "claims"), revoked: cfg.Stores.Revoked()}
	s.oa = apiauth.NewOneAuth(apiauth.OneAuthConfig{
		AppStore:                  cfg.Stores.Apps,
		AuthorizationCodeStore:    cfg.Stores.Codes,
		KeyStore:                  cfg.Stores.Keys,
		RefreshStore:              cfg.Stores.Refresh,
		Blacklist:                 s.revoked,
		SigningKey:                cfg.SigningKey,
		SigningAlg:                "HS256",
		Issuer:                    cfg.PublicURL,
		Audience:                  cfg.Resource,
		AllowedResources:          []string{cfg.Resource},
		AccessExpiry:              AccessExpiry,
		RefreshExpiry:             RefreshExpiry,
		ClientIDMetadataDocuments: true,
		AcceptedAudiences:         []string{cfg.PublicURL, cfg.PublicURL + TokenPath, cfg.PublicURL + RevokePath},
		CustomClaims:              s.customClaims,
	})
	s.metadata = &apiauth.ASServerMetadata{
		Issuer:                            cfg.PublicURL,
		AuthorizationEndpoint:             cfg.PublicURL + AuthorizePath,
		TokenEndpoint:                     cfg.PublicURL + TokenPath,
		RegistrationEndpoint:              cfg.PublicURL + RegisterPath,
		RevocationEndpoint:                cfg.PublicURL + RevokePath,
		ResponseTypesSupported:            []string{"code"},
		GrantTypesSupported:               []string{apiauth.AuthorizationCodeGrantType, "refresh_token"},
		CodeChallengeMethodsSupported:     []string{"S256"},
		TokenEndpointAuthMethods:          []string{"none", "client_secret_basic", "client_secret_post"},
		ClientIDMetadataDocumentSupported: true,
	}
	iss := true
	s.metadata.AuthorizationResponseIssParameterSupported = &iss
	return s, nil
}

// Paths are the path prefixes the server answers on, which the gate in front of agni passes through.
func (s *Server) Paths() []string {
	return []string{MetadataPath, "/.well-known/openid-configuration", RegisterPath, AuthorizePath, TokenPath, RevokePath}
}

// Mount puts the server's routes on mux: the metadata (RFC 8414), registration (RFC 7591),
// /authorize with PKCE and a consent page, /oauth/token and /oauth/revoke (RFC 7009).
func (s *Server) Mount(mux *http.ServeMux) {
	apiauth.MountASMetadata(mux, s.metadata)
	// Registration is open, as Claude Code and Cursor register themselves. No admin route is mounted,
	// so NoAuth admits registration alone. A client still gets nothing until a person signs in and
	// approves it.
	reg := admin.NewAppRegistrarWithStore(s.cfg.Stores.Keys, admin.NewNoAuth(), s.cfg.Stores.Apps)
	reg.IssuerBaseURL = s.cfg.PublicURL
	dcr := httpauth.LimitBody(httpauth.DefaultMaxBodySize)(reg.Handler())
	mux.Handle(RegisterPath, dcr)
	mux.Handle(RegisterPath+"/", dcr)
	// The consent form's CSRF cookie is Secure on a request that came over HTTPS, so there is one
	// middleware for each. Both bind a token to the signed-in person, under a secret every replica
	// shares.
	session := func(r *http.Request) string { sub, _ := s.cfg.SignedIn(r); return sub }
	secret := derive(s.cfg.SigningKey, "consent csrf")
	overHTTPS := &httpauth.CSRFMiddleware{Secret: secret, SessionID: session, Secure: true}
	overHTTP := &httpauth.CSRFMiddleware{Secret: secret, SessionID: session}
	apiauth.MountAuthorize(mux, apiauth.AuthorizeMountConfig{
		OneAuth:              s.oa,
		IssuerURL:            s.cfg.PublicURL,
		EmitIssParameter:     true,
		ConsentStore:         s.cfg.Stores.Consent,
		SubjectFromRequest:   s.subject,
		CSRFTokenFromRequest: httpauth.CSRFToken,
		LoginRedirectURL:     s.cfg.LoginPath,
		LoginNextParam:       "next",
		BrowserMiddleware: func(next http.Handler) http.Handler {
			secure, plain := overHTTPS.Protect(next), overHTTP.Protect(next)
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if s.cfg.HTTPS != nil && s.cfg.HTTPS(r) {
					secure.ServeHTTP(w, r)
					return
				}
				plain.ServeHTTP(w, r)
			})
		},
	})
	mux.Handle("POST "+TokenPath, apiauth.NewTokenEndpointHandler(s.oa))
	mux.Handle("POST "+RevokePath, s.oa.RevocationHTTPHandler())
}

// Validator checks the access tokens the server mints: the signature, the issuer and the blacklist.
// The gate's /mcp middleware uses it with Resource as the audience.
func (s *Server) Validator() apiauth.TokenValidator { return s.oa.Validator }

// Revoked is the blacklist the server and /mcp share.
func (s *Server) Revoked() core.TokenBlacklist { return s.revoked }

// subject is the person signed in on r's session. It keeps their sign-in claims under their
// subject, so the token /token mints after this consent carries them (see customClaims).
func (s *Server) subject(r *http.Request) string {
	sub, claims := s.cfg.SignedIn(r)
	if sub == "" {
		return ""
	}
	if body, err := json.Marshal(claims); err == nil {
		_ = s.claims.Put(r.Context(), claimsKey(sub), body)
	}
	return sub
}

// customClaims puts the person's sign-in claims in an access token, as they were at their last
// sign-in through /authorize. A refresh carries the same claims until they sign in again, as a
// token from agni token create keeps its claims for its life.
func (s *Server) customClaims(subject string, _ []string) (map[string]any, error) {
	body, err := s.claims.Get(context.Background(), claimsKey(subject))
	if err != nil {
		return nil, nil
	}
	var claims []string
	if json.Unmarshal(body, &claims) != nil || len(claims) == 0 {
		return nil, nil
	}
	return map[string]any{ClaimsClaim: claims}, nil
}

// derive is a key for another use of key, named by label, so the consent form's CSRF secret is no
// token's signing key.
func derive(key []byte, label string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(label))
	return m.Sum(nil)
}

func claimsKey(subject string) string { return recordKey(subject) + ".json" }

// String names the server for a startup line.
func (s *Server) String() string {
	return fmt.Sprintf("an OAuth authorization server for %s at %s", s.cfg.Resource, strings.TrimSuffix(s.cfg.PublicURL, "/")+MetadataPath)
}
