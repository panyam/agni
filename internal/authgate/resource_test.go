package authgate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/panyam/oneauth/core"

	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/service"
)

// A client that calls /mcp with no token learns where to sign in from the refusal (RFC 9728), while
// a Connect route keeps its own refusal and a token from agni token create still opens /mcp (agni
// issue 2271).
func TestARefusedMCPCallNamesTheProtectedResourceMetadata(t *testing.T) {
	keys := keysOutlivingTheTest(t)
	made, err := keys.CreateAPIKey(context.Background(), &core.CreateAPIKeyRequest{Subject: "local:bob", Name: "bob"})
	if err != nil {
		t.Fatal(err)
	}
	var caller string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller = service.CallerFrom(r.Context()).Subject
		w.WriteHeader(http.StatusTeapot)
	})
	h := New(keys, nil).WithResource(Resource{Path: "/mcp", PublicURL: "https://agni.example.com"}).Wrap(next)
	do := func(method, path, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := do(http.MethodPost, "/mcp", "")
	const meta = "https://agni.example.com/.well-known/oauth-protected-resource/mcp"
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Header().Get("WWW-Authenticate"), `resource_metadata="`+meta+`"`) {
		t.Errorf("POST /mcp with no token: %d, WWW-Authenticate %q; want 401 naming %s", w.Code, w.Header().Get("WWW-Authenticate"), meta)
	}

	w = do(http.MethodGet, "/.well-known/oauth-protected-resource/mcp", "")
	var doc struct {
		Resource             string   `json:"resource"`
		AuthorizationServers []string `json:"authorization_servers"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &doc) != nil {
		t.Fatalf("GET the metadata with no token: %d %s, want 200 and JSON", w.Code, w.Body)
	}
	if doc.Resource != "https://agni.example.com/mcp" || len(doc.AuthorizationServers) != 1 || doc.AuthorizationServers[0] != "https://agni.example.com" {
		t.Errorf("the metadata names resource %q and authorization servers %v, want the /mcp URL and the server", doc.Resource, doc.AuthorizationServers)
	}

	w = do(http.MethodPost, "/agni.v1.DesignService/ListDesigns", "")
	if w.Code != http.StatusUnauthorized || strings.Contains(w.Header().Get("WWW-Authenticate"), "resource_metadata") || !strings.Contains(w.Body.String(), `"code":"unauthenticated"`) {
		t.Errorf("a Connect call with no token: %d, WWW-Authenticate %q, body %s; want the Connect refusal with no resource_metadata", w.Code, w.Header().Get("WWW-Authenticate"), w.Body)
	}

	if w = do(http.MethodPost, "/mcp", made.FullKey); w.Code != http.StatusTeapot || caller != "local:bob" {
		t.Errorf("POST /mcp with bob's token: %d as %q, want it through as local:bob", w.Code, caller)
	}
}

// keysOutlivingTheTest is a token store in a folder of its own. The middleware's key cache records a
// key's use from a goroutine the test can't wait on, so a t.TempDir can still be taking that write
// when it is removed. The cleanup here retries until the write has finished.
func keysOutlivingTheTest(t *testing.T) Keys {
	t.Helper()
	if recordstest.Backend() != "" && recordstest.Backend() != "file" {
		return testKeys(t)
	}
	dir, err := os.MkdirTemp("", "authgate-keys-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for i := 0; i < 50 && os.RemoveAll(dir) != nil; i++ {
			time.Sleep(20 * time.Millisecond)
		}
	})
	return Store(dir)
}
