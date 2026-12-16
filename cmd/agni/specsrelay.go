package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
)

// specsRelayHandler answers GET /specs-relay?project=projects/{p}&url={service}, or
// ?design={mount URI of a design's folder}&url={service}, with the ListPartSpecs answer of the
// datasheet service at url (agni issues 2684 and 2696). Imagine a page checking a
// team's design in the browser. Its project names https://team.example/datasheets, and the page holds
// no token for it. So the page asks the server, which lists the service with the team's token as it
// does for its own runs, and the page reads the answer as a snapshot of that service.
//
// The server holds the team's token, so it dials only a URL that the named config names under
// datasheets, and only for a caller who may read its folder. A project's config counts its extends
// chain. A design's is the config a run on it reads, its project's with its own on top
// (service.DesignConfig). Anything else is answered without a dial. A request missing url, naming
// neither project nor design, or naming a URL that is not http(s), is a 400. A project or design the
// server does not have, or one that does not name the URL, is a 404, which the page reads as no
// relay. A caller who may not read the folder is a 403, and a service that does not list is a 502
// that names why.
func specsRelayHandler(store service.ProjectStore, guard *service.AccessGuard, list func(ctx context.Context, uri string) (*parampb.ListPartSpecsResponse, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		name, design, svc := q.Get("project"), q.Get("design"), q.Get("url")
		if (name == "") == (design == "") || svc == "" {
			http.Error(w, "specs-relay takes url={datasheet service} and one of project=projects/{p} or design={mount URI}", http.StatusBadRequest)
			return
		}
		if u, err := url.Parse(svc); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			http.Error(w, "url must be a datasheet service's http(s) URL", http.StatusBadRequest)
			return
		}
		if store == nil {
			http.NotFound(w, r)
			return
		}
		var cfg *webapi.AnalysisConfig
		var status int
		var err error
		if design != "" {
			cfg, status, err = relayDesignConfig(r.Context(), store, guard, design)
		} else {
			cfg, status, err = relayProjectConfig(r.Context(), store, guard, name)
		}
		if status == http.StatusNotFound {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), status)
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

// relayProjectConfig finds the project named name, and answers its config with what it inherits,
// after the guard lets the caller read the project's folder. A status of 404 says the server has no
// such project, with a nil error, and 403 that the caller may not read it.
func relayProjectConfig(ctx context.Context, store service.ProjectStore, guard *service.AccessGuard, name string) (*webapi.AnalysisConfig, int, error) {
	if _, ok := service.ProjectID(name); !ok {
		return nil, http.StatusNotFound, nil
	}
	p, err := store.Project(ctx, name)
	if errors.Is(err, service.ErrNotFound) {
		return nil, http.StatusNotFound, nil
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	at, err := mounts.ParseURI(p.GetUri())
	if err != nil {
		return nil, http.StatusNotFound, nil
	}
	if err := guard.URI(ctx, at); err != nil {
		return nil, http.StatusForbidden, err
	}
	cfg, err := service.ResolveExtends(ctx, store, p)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return cfg, http.StatusOK, nil
}

// relayDesignConfig finds the design whose folder is the mount URI design, and answers the config a
// run on it reads, after the guard lets the caller read that folder. A status of 404 says no design
// holds that URI, with a nil error, and 403 that the caller may not read it.
func relayDesignConfig(ctx context.Context, store service.ProjectStore, guard *service.AccessGuard, design string) (*webapi.AnalysisConfig, int, error) {
	at, err := mounts.ParseURI(design)
	if err != nil {
		return nil, http.StatusNotFound, nil
	}
	if err := guard.URI(ctx, at); err != nil {
		return nil, http.StatusForbidden, err
	}
	d, p, err := store.ResolveDesign(ctx, at)
	if errors.Is(err, service.ErrNotFound) || (err == nil && d == nil) {
		return nil, http.StatusNotFound, nil
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	cfg, err := service.DesignConfig(ctx, store, p, d)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return cfg, http.StatusOK, nil
}
