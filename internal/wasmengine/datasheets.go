package wasmengine

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
)

// SpecsFetcher fetches the snapshot of the datasheet service over the folder at u, as the host that
// served the page answers it at specs/<mount>/<folder>.json (agni issue 2542). It returns
// ErrNoSpecs when the host has no snapshot for the folder.
type SpecsFetcher func(ctx context.Context, u mounts.URI) ([]byte, error)

// ErrNoSpecs is a SpecsFetcher's answer for a folder its host has no snapshot of, such as a folder
// in a dropped zip. The engine leaves that folder out and says so, as it does for a service URL.
var ErrNoSpecs = errors.New("the page's host has no snapshot of this datasheet folder")

// SpecsPath is where the snapshot of the folder at u sits, relative to the app's base. agni serve
// answers it, and agni site writes it.
func SpecsPath(u mounts.URI) string {
	segs := strings.Split(u.Path, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return "specs/" + url.PathEscape(u.Mount) + "/" + strings.Join(segs, "/") + ".json"
}

// SpecsRelayRoute is the route, relative to the app's base, where agni serve relays the snapshot of
// a datasheet service a project names by URL (agni issue 2684). agni site writes nothing there, so a
// static page's worker reads a 404 and leaves the service out.
const SpecsRelayRoute = "specs-relay"

// SpecsRelayPath is where the snapshot of the datasheet service at serviceURL sits, relative to the
// app's base, for the project named project ("projects/{p}"). The server relays it only when that
// project's config names serviceURL under datasheets.
func SpecsRelayPath(project, serviceURL string) string {
	q := url.Values{"project": {project}, "url": {serviceURL}}
	return SpecsRelayRoute + "?" + q.Encode()
}

// AppBase is the app's base URL, read from the address the worker script was served at. Both agni
// serve and agni site serve the script from the base's static/ folder, so the base is everything
// before it. It returns "" for an address with no static/ folder, and the engine then reads no
// snapshot.
func AppBase(workerURL string) string {
	i := strings.LastIndex(workerURL, "/static/")
	if i < 0 {
		return ""
	}
	return workerURL[:i+1]
}

// snapshotDatasheets opens a config's datasheet services for the browser engine. A folder reads as a
// snapshot of the service the page's host runs over it. A service URL is left out with the note,
// since a page cannot be handed the team's token, and so is a folder the host has no snapshot of.
// The layers answer in order, first seed wins, as datasheets.Pool.Layer composes them on a server.
func snapshotDatasheets(fetch SpecsFetcher) func(context.Context, string, []string, func(string)) (param.ParamProvider, error) {
	return func(ctx context.Context, _ string, uris []string, note func(string)) (param.ParamProvider, error) {
		var out param.Layered
		for _, uri := range uris {
			if !strings.HasPrefix(uri, mounts.Scheme) {
				note(uri)
				continue
			}
			u, err := mounts.ParseURI(uri)
			if err != nil {
				return nil, err
			}
			b, err := fetch(ctx, u)
			if errors.Is(err, ErrNoSpecs) {
				note(uri)
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("datasheets %s: %w", uri, err)
			}
			var snap parampb.ListPartSpecsResponse
			if err := protojson.Unmarshal(b, &snap); err != nil {
				return nil, fmt.Errorf("datasheets %s: the snapshot does not parse: %w", uri, err)
			}
			r := param.OnLookup{Remote: param.NewRemote(param.NewSnapshot(&snap), 0)}
			out = append(out, param.Layer{Name: param.CorpusProject, Provider: r})
		}
		switch len(out) {
		case 0:
			return nil, nil
		case 1:
			return out[0].Provider, nil
		}
		return out, nil
	}
}
