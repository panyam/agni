package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// seeds serves /seed/<mount>/<path>, a design's store as a browser worker would write it (agni issue
// 1525). A page analysing the design in the browser puts it into its store before the first read, and
// restores the parsed board rather than fetching and parsing it.
//
// It builds a seed natively over exactly the files ListDesignFiles names, under this binary's
// wasmengine.StoreVersion. The page's worker takes it only under the same version, so a server built
// from another tree than the page's agni.wasm costs one wasted fetch and nothing else. A binary that
// cannot name its version answers 204 with no seed. A built seed is kept per version and file set.
//
// Building Jetson's seed parses its board, about 860 ms, and a first browser-engine visit used to wait
// for it (agni issue 1572). warm starts the build in the background as soon as the server hears of a
// design, so the visit finds it built or under way. A request and a warm for one seed share one build.
type seeds struct {
	ws      designLister
	ms      *mountset.Table
	version func() string
	// boards is the server's own cached loader. A seed borrows the board it keeps rather than parsing
	// the board again (agni issue 2129). Nil parses it.
	boards *service.CachingLoader

	mu       sync.Mutex
	kept     map[string][]byte
	order    []string
	building map[string]*seedBuild
	// warming names the designs a warm is listing or building now, so a page's open, which names its
	// design in several requests, starts one warm (agni issue 2724).
	warming map[string]bool
	// builds counts the seeds built, for a test that one warm and one request build once.
	builds atomic.Int32
	// borrowed counts the seeds built on a borrowed board, for a test that a seed did not read the
	// board's bytes.
	borrowed atomic.Int32
}

// designLister lists a design's files, as service.WorkspaceService does.
type designLister interface {
	ListDesignFiles(ctx context.Context, req *webapi.ListDesignFilesRequest) (*webapi.ListDesignFilesResponse, error)
}

// seedBuild is one build under way, which every caller asking for the same seed waits on.
type seedBuild struct {
	done chan struct{}
	seed []byte
	err  error
}

// errNoDesign says the path names no design this server lists, which the handler answers with 404.
var errNoDesign = errors.New("no such design")

// keptSeeds is how many seeds a server keeps. The oldest goes first when it is full.
const keptSeeds = 4

func newSeeds(ws *service.WorkspaceService, ms *mountset.Table, version func() string) *seeds {
	return &seeds{ws: ws, ms: ms, version: version, kept: map[string][]byte{}, building: map[string]*seedBuild{}, warming: map[string]bool{}}
}

// lendingBoards has the seeds borrow the boards boards keeps, and returns s.
func (s *seeds) lendingBoards(boards *service.CachingLoader) *seeds {
	s.boards = boards
	return s
}

func (s *seeds) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	v := s.version()
	if v == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	mount, p, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/seed/"), "/")
	seed, err := s.get(r.Context(), mount, p, v)
	switch {
	case errors.Is(err, errNoDesign):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case err != nil:
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set(wasmengine.SeedVersionHeader, v)
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(seed))
}

// warm builds a design's seed in the background, when this binary can name its version. It returns at
// once, and a failed build is dropped, since the page that asks for the seed reports its own. A warm
// of a design already under way starts no other.
func (s *seeds) warm(mount, p string) { s.warmListed(mount, p, nil) }

// warmListed is warm over a listing of the design already in hand, such as a ListDesignFiles answer.
// A nil listed lists the design.
func (s *seeds) warmListed(mount, p string, listed *webapi.ListDesignFilesResponse) {
	v := s.version()
	if v == "" {
		return
	}
	u, err := mounts.NewURI(mount, p)
	if err != nil {
		return
	}
	key := u.String()
	s.mu.Lock()
	if s.warming[key] {
		s.mu.Unlock()
		return
	}
	s.warming[key] = true
	s.mu.Unlock()
	go func() {
		defer func() {
			s.mu.Lock()
			delete(s.warming, key)
			s.mu.Unlock()
		}()
		if listed == nil {
			_, _ = s.get(context.Background(), mount, p, v)
			return
		}
		_, _ = s.fromListing(context.Background(), u, listed, v)
	}()
}

// get answers a design's seed under version v from the cache, from a build already under way, or
// from a build of its own.
func (s *seeds) get(ctx context.Context, mount, p, v string) ([]byte, error) {
	u, err := mounts.NewURI(mount, p)
	if err != nil {
		return nil, errNoDesign
	}
	listed, err := s.ws.ListDesignFiles(ctx, &webapi.ListDesignFilesRequest{Uri: u.String()})
	if err != nil {
		return nil, errNoDesign
	}
	return s.fromListing(ctx, u, listed, v)
}

// fromListing is get over listed, the design's files as ListDesignFiles answered them.
func (s *seeds) fromListing(ctx context.Context, u mounts.URI, listed *webapi.ListDesignFilesResponse, v string) ([]byte, error) {
	if listed.GetOverCap() {
		// A design over the cap is never read in the browser, so it has no seed (agni issue 1998).
		return nil, errNoDesign
	}
	id := []string{v, u.String()}
	for _, f := range listed.GetFiles() {
		id = append(id, f.GetPath(), f.GetSha256())
	}
	key := strings.Join(id, "\x00")

	s.mu.Lock()
	if seed, ok := s.kept[key]; ok {
		s.mu.Unlock()
		return seed, nil
	}
	b, ok := s.building[key]
	if !ok {
		b = &seedBuild{done: make(chan struct{})}
		s.building[key] = b
		// The build runs apart from the request that started it, so a page that goes away doesn't
		// cancel it for the next one.
		go s.build(key, b, u, listed.GetFiles(), v)
	}
	s.mu.Unlock()
	select {
	case <-b.done:
		return b.seed, b.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *seeds) build(key string, b *seedBuild, u mounts.URI, listed []*webapi.DesignFile, v string) {
	s.builds.Add(1)
	b.seed, b.err = s.buildSeed(u, listed, v)
	s.mu.Lock()
	delete(s.building, key)
	if b.err == nil {
		s.kept[key] = b.seed
		s.order = append(s.order, key)
		for len(s.order) > keptSeeds {
			delete(s.kept, s.order[0])
			s.order = s.order[1:]
		}
	}
	s.mu.Unlock()
	close(b.done)
}

// buildSeed builds a design's seed. With a board to borrow it holds the board file back and lends the
// engine the board the server keeps, so the server parses the board once for its viewers and the seed
// alike. If that seed's reads open the board file anyway, it builds the seed again from the bytes.
func (s *seeds) buildSeed(u mounts.URI, listed []*webapi.DesignFile, v string) ([]byte, error) {
	if s.boards != nil {
		if seed, ok := s.borrowingSeed(u, listed, v); ok {
			s.borrowed.Add(1)
			return seed, nil
		}
	}
	files, _, err := s.seedFiles(u, listed, "")
	if err != nil {
		return nil, err
	}
	return wasmengine.Seed(context.Background(), u.Mount, u.String(), files, v)
}

// borrowingSeed builds the seed with the board file held back and the board borrowed. It reports
// false when the design lists no board, or the seed could not be built that way.
func (s *seeds) borrowingSeed(u mounts.URI, listed []*webapi.DesignFile, v string) ([]byte, bool) {
	board := ""
	for _, f := range listed {
		if f.GetBoard() {
			board = f.GetPath()
		}
	}
	if board == "" {
		return nil, false
	}
	files, boardAbs, err := s.seedFiles(u, listed, board)
	if err != nil || boardAbs == "" {
		return nil, false
	}
	root := strings.TrimSuffix(boardAbs, filepath.FromSlash(board))
	if root == boardAbs {
		return nil, false
	}
	lend := func(ctx context.Context, bu mounts.URI, fsys fs.FS) (*geom.BoardGeometry, *formats.Touched, bool) {
		if bu.Mount != u.Mount || bu.Path != board {
			return nil, nil, false
		}
		b, t, err := s.boards.KeptBoard(ctx, bu)
		if err != nil || b == nil {
			return nil, nil, false
		}
		rebased, ok := t.Rebase(fsys, func(host string) (string, bool) {
			rel, err := filepath.Rel(root, host)
			if err != nil || !filepath.IsLocal(rel) {
				return "", false
			}
			return path.Join(u.Mount, filepath.ToSlash(rel)), true
		})
		return b, rebased, ok
	}
	seed, err := wasmengine.SeedWith(context.Background(), u.Mount, u.String(), files, v, lend)
	return seed, err == nil
}

// seedFiles reads the listed files for a seed, all but held, which it lists by hash. It returns held's
// host path too.
func (s *seeds) seedFiles(u mounts.URI, listed []*webapi.DesignFile, held string) ([]wasmengine.SeedFile, string, error) {
	files := make([]wasmengine.SeedFile, 0, len(listed))
	heldAbs := ""
	for _, f := range listed {
		fu, err := mounts.NewURI(u.Mount, f.GetPath())
		if err != nil {
			return nil, "", errNoDesign
		}
		abs, err := s.ms.Resolve(fu)
		if err != nil {
			return nil, "", errNoDesign
		}
		if f.GetPath() == held {
			heldAbs = abs
			files = append(files, wasmengine.SeedFile{Path: f.GetPath(), Held: true, SHA256: f.GetSha256(), Size: f.GetSize()})
			continue
		}
		b, err := os.ReadFile(abs) // #nosec G304 G703 -- abs comes from mountset.Resolve, which refuses a path outside its mount
		if err != nil {
			return nil, "", errNoDesign
		}
		files = append(files, wasmengine.SeedFile{Path: f.GetPath(), Bytes: b})
	}
	return files, heldAbs, nil
}

// warmSeeds is a connect interceptor that warms a design's seed whenever a request names the design:
// a page listing its files, as a browser-engine visit does before it asks for the seed, or the server
// reading it, as a server-engine visit does. A teammate's first browser-engine visit then finds the
// seed built.
func warmSeeds(s *seeds) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)
			if err == nil {
				if u, ok := designNamed(req.Any()); ok {
					// A listing's answer holds the files the seed is built over, so the warm lists the
					// design no second time (agni issue 2724).
					listed, _ := resp.Any().(*webapi.ListDesignFilesResponse)
					if len(listed.GetFiles()) == 0 && !listed.GetOverCap() {
						listed = nil
					}
					s.warmListed(u.Mount, u.Path, listed)
				}
			}
			return resp, err
		}
	}
}

// seedHooks is the interceptor list that warms seeds, or none when warm is false. A server that does
// not warm still serves /seed/, and builds a seed when a page asks for it.
func seedHooks(s *seeds, warm bool) []connect.Interceptor {
	if !warm {
		return nil
	}
	return []connect.Interceptor{warmSeeds(s)}
}

// designNamed is the design a request lists or reads. It answers false for any other request, and for
// a design sent as files, which has no seed to warm.
func designNamed(msg any) (mounts.URI, bool) {
	var uri string
	switch m := msg.(type) {
	case *webapi.ListDesignFilesRequest:
		uri = m.GetUri()
	case *webapi.IngestRequest:
		if len(m.GetSnapshot().GetFiles()) > 0 {
			return mounts.URI{}, false
		}
		uri = m.GetSnapshot().GetUri()
	}
	if uri == "" {
		return mounts.URI{}, false
	}
	u, err := mounts.ParseURI(uri)
	return u, err == nil
}
