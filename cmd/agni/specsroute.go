package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
)

// specsPrefix is the route a page reads a datasheet folder's snapshot from. agni site writes the same
// path, so the browser engine asks one address on a server and on a static site.
const specsPrefix = "/specs/"

// specsPath is where the snapshot of the datasheet folder at u is served, relative to the app's base.
func specsPath(u mounts.URI) string {
	return strings.TrimPrefix(specsPrefix, "/") + u.Mount + "/" + u.Path + ".json"
}

// specsHandler answers GET /specs/<mount>/<folder>.json with the ListPartSpecs answer of the
// datasheet service agni runs over that folder (agni issue 2542). Imagine a page checking the
// tutorial in the browser. Its project names file://./params, and no agnids runs in a browser. So
// the page asks the server, which lists the folder's service as it does for its own runs, and the
// page reads the answer as a snapshot of that service.
//
// It answers only a folder holding a PartSpec textproto, so a client can start a service only over a
// folder the server would start one over for a check. The folder's files are under /raw/ already, so
// the answer exposes nothing new. A folder whose service does not start or list is a 502 that names
// why.
func specsHandler(ms *mountset.Table, guard *service.AccessGuard, list func(ctx context.Context, uri string) (*parampb.ListPartSpecsResponse, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, ok := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, specsPrefix), ".json")
		mount, p, _ := strings.Cut(rest, "/")
		u, err := mounts.NewURI(mount, p)
		if !ok || err != nil || p == "" {
			http.NotFound(w, r)
			return
		}
		if err := guard.URI(r.Context(), u); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		abs, err := ms.Resolve(u)
		if err != nil || !holdsSpecs(abs) {
			http.NotFound(w, r)
			return
		}
		snap, err := list(r.Context(), fileurl.FromPath(abs))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		b, err := protojson.Marshal(snap)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// A seeded part changes the answer with no change to the URL, so a page always asks again.
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
}

// holdsSpecs reports whether dir is a folder with a PartSpec textproto directly in it.
func holdsSpecs(dir string) bool {
	matches, err := filepath.Glob(filepath.Join(dir, "*.textproto"))
	if err != nil || len(matches) == 0 {
		return false
	}
	st, err := os.Stat(dir)
	return err == nil && st.IsDir()
}
