package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
)

// specsRelayHandler answers GET /specs-relay?project=projects/{p}&url={service} with the
// ListPartSpecs answer of the datasheet service at url (agni issue 2684). Imagine a page checking a
// team's design in the browser. Its project names https://team.example/datasheets, and the page holds
// no token for it. So the page asks the server, which lists the service with the team's token as it
// does for its own runs, and the page reads the answer as a snapshot of that service.
//
// The server holds the team's token, so it dials only a URL that the named project's config names
// under datasheets, its extends chain included, and only for a caller who may read the project's
// folder. Anything else is answered without a dial. A request missing either parameter, or naming a
// URL that is not http(s), is a 400. A project the server does not have, or one that does not name
// the URL, is a 404, which the page reads as no relay. A caller who may not read the project is a
// 403, and a service that does not list is a 502 that names why.
func specsRelayHandler(store service.ProjectStore, guard *service.AccessGuard, list func(ctx context.Context, uri string) (*parampb.ListPartSpecsResponse, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, svc := r.URL.Query().Get("project"), r.URL.Query().Get("url")
		if name == "" || svc == "" {
			http.Error(w, "specs-relay takes project=projects/{p} and url={datasheet service}", http.StatusBadRequest)
			return
		}
		if u, err := url.Parse(svc); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			http.Error(w, "url must be a datasheet service's http(s) URL", http.StatusBadRequest)
			return
		}
		if _, ok := service.ProjectID(name); !ok || store == nil {
			http.NotFound(w, r)
			return
		}
		p, err := store.Project(r.Context(), name)
		if errors.Is(err, service.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		at, err := mounts.ParseURI(p.GetUri())
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if err := guard.URI(r.Context(), at); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		cfg, err := service.ResolveExtends(r.Context(), store, p)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		named := slices.ContainsFunc(cfg.GetDatasheetUris(), func(u string) bool { return strings.TrimSpace(u) == svc })
		if !named {
			http.NotFound(w, r)
			return
		}
		snap, err := list(r.Context(), svc)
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
		// A publish changes the answer with no change to the URL, so a page always asks again.
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
}

// specsRelayPattern is the mux pattern the relay is served under.
const specsRelayPattern = "GET /" + wasmengine.SpecsRelayRoute
