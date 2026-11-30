package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
)

// `agni query --remote --format html` titles its page with the name the server gives itself, since
// the page shows that server's answer, and a server with no brand leaves it agni's (agni issue 1988).
func TestARemoteQueryPageCarriesTheServersBrand(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	design := filepath.Join(root, "boards", "gateway")
	for _, tc := range []struct{ brand, want string }{{"Acme EDA", "<title>Acme EDA query"}, {"", "<title>agni query"}} {
		mux := servedMuxFor(t, []mounts.Mount{mountset.Folder("tut", root)}, nil)
		path, info := webapiconnect.NewServerServiceHandler(server.NewServerInfo(&service.ServerInfoService{Version: "v0", Brand: tc.brand}))
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, path) {
				info.ServeHTTP(w, r)
				return
			}
			mux.ServeHTTP(w, r)
		}))
		page := runCLI(t, queryCmd(), design, "component.class(?C, ?K)", "--format", "html", "--remote", srv.URL)
		srv.Close()
		if !strings.Contains(page, tc.want) {
			t.Errorf("brand %q: the page lacks %q:\n%.300s", tc.brand, tc.want, page)
		}
	}
}
