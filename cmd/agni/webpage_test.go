package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

func TestViewerPageRendersShell(t *testing.T) {
	// newPageApp joins dir + "/templates"; "../../web" resolves to the repo's web/templates
	// relative to this package (cmd/agni), the go-test working directory.
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	// A work-page URL, not "/", which serves the landing page, so the viewer shell is reached by
	// addressing a design (WS9-049).
	const workURL = "/mounts/corpus/boards/b.kicad_sch/view"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, workURL, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200; body:\n%s", workURL, rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="compare-picker"`,          // WS9-049 phase 3: the compare picker modal
		`id="compare-tree"`,            // its file-tree island hole
		`id="view"`,                    // canvas region
		`id="dock"`,                    // WS9-021: dockview mounts here
		`id="panel-park"`,              // WS9-021: server-rendered holes park here
		`data-dock-panel="properties"`, // agni issue 902: the Properties hole the dock adopts, which replaced Details
		`data-dock-panel="checks"`,     // WS9: the merged checks panel hole (findings + report)
		`data-component`,               // islands mount by this marker
		`id="sheet-tabs"`,              // WS9-049: hole for the visited-sheet tab strip
		"/static/app.js",               // the bundle reference
		"Agni viewer",                  // page title from Load
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered page missing %q", want)
		}
	}
	// The Files dock panel is retired (WS9-049 phase 3). The test checks for its HOLE. The dock
	// adopts panels by finding a data-dock-panel element, so a stale hole would let a saved layout
	// bring the panel back even with the registry entry deleted.
	for _, deny := range []string{
		`data-dock-panel="files"`,
		`id="file-tree"`,
	} {
		if strings.Contains(body, deny) {
			t.Errorf("rendered page still contains retired Files panel markup %q", deny)
		}
	}
}

// TestWorkPageServesDesignsSpace asserts that the WS9-049 work-page URL space renders the shell. It
// also asserts that the shell renders because /mounts/ is registered, not because the root pattern
// catches everything. Only the pattern check can fail, since "/" is a catch-all. A 200 alone would
// pass even with no /mounts/ registration at all. Phase 2 hangs the browse page off this same
// pattern, and the /view suffix splits the two, since a ServeMux pattern cannot put a wildcard
// segment before a literal one.
func TestWorkPageServesDesignsSpace(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	for _, path := range []string{
		"/mounts/",                               // the space root
		"/mounts/corpus/",                        // a mount root (folder form)
		"/mounts/corpus/boards/b.kicad_sch/view", // a design (work page)
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if _, pattern := mux.Handler(req); pattern != "/mounts/" {
			t.Errorf("GET %s matched pattern %q, want %q", path, pattern, "/mounts/")
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, rec.Code)
		}
	}
}

// TestDesignsSpaceSplitsBrowseFromWork is the phase-2 contract: one registered pattern, two
// different shells, chosen by the /view suffix. Each case asserts BOTH that the expected shell
// rendered and that the other one did not. Both pages descend from BasePage and share a lot of
// markup, so a one-sided check would pass even if the dispatcher sent every request to the same
// page.
// "/" is the landing page rather than the design browser, and it is also the catch-all. A URL that
// matches no other pattern then reaches a page offering the destinations instead of an empty tree.
// The browser did not move, so the same test asserts /mounts/ serves it.
func TestRootServesLandingPage(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	for _, path := range []string{"/", "/not-a-page"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, rec.Code)
		}
		body := rec.Body.String()
		// Both destinations are plain server-rendered links, so the page routes with no JavaScript.
		for _, want := range []string{`href="/designs/"`, `href="/mounts/"`, `id="landing-recents"`, "/static/landing.js"} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s missing %q", path, want)
			}
		}
		// The browser's own markers must be absent, or "/" is still serving the tree.
		for _, deny := range []string{`id="browse-tree"`, "/static/browse.js", "/static/app.js"} {
			if strings.Contains(body, deny) {
				t.Errorf("GET %s unexpectedly contains %q (landing page is serving another shell)", path, deny)
			}
		}
	}
}

// Every page a person can open offers a way back to the landing page. This is a cross-page
// omission test, and it is written that way because the omission is invisible from inside any one
// page. The viewer shipped with no route out of itself. People share design URLs, so the viewer is
// the page most likely to be somebody's first (PR 318 deferred it, this closes it).
//
// A page is checked for the crumb's own markup rather than a bare href="/", which any stylesheet or
// icon reference would satisfy.
func TestEveryPageOffersAWayHome(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	for _, path := range []string{
		"/mounts/",                          // the folder browser
		"/mounts/m/boards/b.kicad_sch/view", // a design's work page
		"/mounts/m/boards/b.kicad_sch/load", // its Load page (agni issue 1072)
		"/mounts/local/load/",               // where files are dropped
		"/designs/",                         // the designs the server holds (agni issue 1719)
		"/designs/bb-1.1.3",                 // one of them
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `class="ld-home" href="/"`) {
			t.Errorf("GET %s has no link back to the landing page", path)
		}
	}
}

func TestDesignsSpaceSplitsBrowseFromWork(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	// browse markers / work markers. The bundle reference is the sharpest discriminator, since a page
	// loading app.js IS the viewer, whatever else it renders.
	browseMarkers := []string{`id="browse-tree"`, `id="browse-preview"`, "/static/browse.js"}
	workMarkers := []string{`id="dock"`, `id="panel-park"`, "/static/app.js"}
	// The Load page (agni issue 1072) reads a design, or takes dropped files, before the viewer opens.
	loadMarkers := []string{`id="load-steps"`, `id="saved-drops"`, "/static/load.js"}

	for _, tc := range []struct {
		path       string
		want, deny []string
	}{
		{"/mounts/", browseMarkers, workMarkers},               // the space root
		{"/mounts/corpus/", browseMarkers, workMarkers},        // a mount root
		{"/mounts/corpus/boards/", browseMarkers, workMarkers}, // a subfolder
		{"/mounts/corpus/b.kicad_sch/view", workMarkers, browseMarkers},
		{"/mounts/corpus/boards/b.kicad_sch/view?sheet=root", workMarkers, browseMarkers},
		{"/mounts/corpus/b.kicad_sch/load", loadMarkers, append(workMarkers, browseMarkers...)},
		{"/mounts/corpus/boards/b.kicad_sch/load?verdict=x&rule=r", loadMarkers, append(workMarkers, browseMarkers...)},
		{"/mounts/local/load/", loadMarkers, append(workMarkers, browseMarkers...)},
		// The suffix is matched as a whole segment, so a folder named loads is still a folder.
		{"/mounts/corpus/loads/", browseMarkers, append(workMarkers, loadMarkers...)},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", tc.path, rec.Code)
			continue
		}
		body := rec.Body.String()
		for _, want := range tc.want {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s missing %q", tc.path, want)
			}
		}
		for _, deny := range tc.deny {
			if strings.Contains(body, deny) {
				t.Errorf("GET %s unexpectedly contains %q (wrong page served)", tc.path, deny)
			}
		}
	}
}

// TestBrowsePageOmitsAnalysisChrome pins the ticket's structural promise that the browse preview is
// read-only, so the page must not ship the viewer's analysis surfaces. These are template-level
// holes. The islands resolve their holes by id at boot and bail when they are missing, so without
// the holes the presenter, WebGL canvas and checks machinery never mount.
func TestBrowsePageOmitsAnalysisChrome(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mounts/", nil))

	body := rec.Body.String()
	for _, deny := range []string{
		`id="view"`,     // the WebGL canvas
		`id="controls"`, // the render-mode / layout control bar
		`id="findings"`, // the checks panel
		`id="rules"`,    // the rule catalog
		`id="query-panel"`,
		`id="diff-bar"`,   // the comparison chrome (phase 3 initiates a diff, it does not host one)
		`id="sheet-tabs"`, // sheet navigation belongs to the work page
	} {
		if strings.Contains(body, deny) {
			t.Errorf("browse page unexpectedly contains %q", deny)
		}
	}
}

// TestOldDesignsLinksRedirectToMounts pins that a mount-browser or viewer link from when /designs/
// held them still resolves (agni issue 1719), in one hop to /mounts/ (agni issue 1734). It lands on
// the same file and sheet, and the knobs in the query carry over verbatim. A one-segment
// /designs/<id> is a design's page.
func TestOldDesignsLinksRedirectToMounts(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	for _, tc := range []struct{ from, want string }{
		{"/designs/corpus/boards/b.kicad_sch/view", "/mounts/corpus/boards/b.kicad_sch/view"},
		{"/designs/corpus/b.eds/view?sheet=root&mode=svg", "/mounts/corpus/b.eds/view?sheet=root&mode=svg"},
		{"/designs/corpus/b.kicad_sch/load?verdict=x", "/mounts/corpus/b.kicad_sch/load?verdict=x"},
		{"/designs/corpus/boards/", "/mounts/corpus/boards/"},
		{"/designs/corpus/", "/mounts/corpus/"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.from, nil))
		if rec.Code != http.StatusMovedPermanently {
			t.Errorf("GET %s = %d, want 301", tc.from, rec.Code)
			continue
		}
		if got := rec.Header().Get("Location"); got != tc.want {
			t.Errorf("GET %s redirected to %q, want %q", tc.from, got, tc.want)
		}
	}
}

// TestOldFilesLinksRedirectToMounts pins that a link from when the mount browser lived at /files/
// still resolves (agni issue 1734), on the same path and query under /mounts/.
func TestOldFilesLinksRedirectToMounts(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)

	for _, tc := range []struct{ from, want string }{
		{"/files/corpus/boards/b.kicad_sch/view", "/mounts/corpus/boards/b.kicad_sch/view"},
		{"/files/corpus/b.eds/view?sheet=root&mode=svg", "/mounts/corpus/b.eds/view?sheet=root&mode=svg"},
		{"/files/corpus/b.kicad_sch/load?verdict=x", "/mounts/corpus/b.kicad_sch/load?verdict=x"},
		{"/files/local/load/", "/mounts/local/load/"},
		{"/files/corpus/", "/mounts/corpus/"},
		{"/files/", "/mounts/"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.from, nil))
		if rec.Code != http.StatusMovedPermanently {
			t.Errorf("GET %s = %d, want 301", tc.from, rec.Code)
			continue
		}
		if got := rec.Header().Get("Location"); got != tc.want {
			t.Errorf("GET %s redirected to %q, want %q", tc.from, got, tc.want)
		}
	}
}

// The workbench is a separate service, so the landing page links it only when `--workbench-url` says
// where it is, and then at that address (agni issue 744). Without one, a Datasheets card would open a
// page this server does not have.
func TestLandingLinksTheWorkbenchOnlyWhenConfigured(t *testing.T) {
	render := func(url string) string {
		mux := http.NewServeMux()
		registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{datasheetsURL: url}), mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / = %d", rec.Code)
		}
		return rec.Body.String()
	}
	with := render("http://ds:8090")
	for _, want := range []string{`id="ld-datasheets"`, `href="http://ds:8090/datasheets/"`, `data-datasheets-url="http://ds:8090"`} {
		if !strings.Contains(with, want) {
			t.Errorf("with --workbench-url, landing page missing %q", want)
		}
	}
	if without := render(""); strings.Contains(without, `id="ld-datasheets"`) || strings.Contains(without, `href="/datasheets/"`) {
		t.Error("without --workbench-url, the landing page still links a workbench this server does not serve")
	}
}

// A workbench URL that names the /datasheets/ path, as a person writes the address they open, links
// the same page as the bare host (agni issue 2562). Before, the card went to /datasheets/datasheets/.
func TestAWorkbenchURLThatNamesItsPathLinksOnce(t *testing.T) {
	for in, want := range map[string]string{
		"https://agni.example.com":             "https://agni.example.com",
		"https://agni.example.com/":            "https://agni.example.com",
		"https://agni.example.com/datasheets":  "https://agni.example.com",
		"https://agni.example.com/datasheets/": "https://agni.example.com",
		"http://ds:8090":                       "http://ds:8090",
		"":                                     "",
	} {
		if got := workbenchBase(in); got != want {
			t.Errorf("workbenchBase(%q) = %q; want %q", in, got, want)
		}
	}
}

// TestViewerPageCarriesItsEngine checks that `--engine` reaches the shell the bundle reads, and that
// a server given none tells the page to use its own engine (agni issue 853).
func TestViewerPageCarriesItsEngine(t *testing.T) {
	for _, c := range []struct{ engine, want string }{{"", engineServer}, {engineWasm, engineWasm}} {
		mux := http.NewServeMux()
		registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{engine: c.engine}), mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mounts/tut/boards/gateway/view", nil))
		if want := `data-engine="` + c.want + `"`; !strings.Contains(rec.Body.String(), want) {
			t.Errorf("engine %q: the shell does not carry %s", c.engine, want)
		}
	}
	// The browser engine's size limit travels the same way, defaulting to the measured one (agni 852).
	for _, c := range []struct{ max, want int64 }{{0, defaultWasmMaxBytes}, {1000, 1000}} {
		mux := http.NewServeMux()
		registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{wasmMaxBytes: c.max}), mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mounts/tut/boards/gateway/view", nil))
		if want := fmt.Sprintf(`data-wasm-max-bytes="%d"`, c.want); !strings.Contains(rec.Body.String(), want) {
			t.Errorf("--wasm-max-bytes %d: the shell does not carry %s", c.max, want)
		}
	}
}

// The viewer's parts panel links each part and citation to the workbench, so the shell hands it the
// workbench's address (agni issue 1212).
func TestViewerPageGivesThePartsPanelTheWorkbench(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{datasheetsURL: "http://ds:8090"}), mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mounts/tut/boards/gateway/view", nil))
	if want := `id="parts-panel" data-component="parts" data-datasheets-url="http://ds:8090"`; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("the shell does not carry %s", want)
	}
}

// TestViewerPageCarriesItsBoardLayers checks that `--board-layers all` reaches the shell, so boards
// open with every layer, and that the default leaves the page to open the side in view (agni issue
// 2185).
func TestViewerPageCarriesItsBoardLayers(t *testing.T) {
	for _, c := range []struct{ flag, want string }{{"", `data-board-layers=""`}, {"side", `data-board-layers=""`}, {"all", `data-board-layers="all"`}} {
		mux := http.NewServeMux()
		registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{boardLayers: c.flag}), mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mounts/tut/boards/gateway/view", nil))
		if !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("--board-layers %q: the shell does not carry %s", c.flag, c.want)
		}
	}
}

// TestViewerPageNamesItsSignedInPersonAndGroups checks that the shell names the caller and their
// sign-in claims, so the acknowledge form can offer a mark to them alone or to a group, and names
// nobody on a server with no sign-in (agni issue 2398).
func TestViewerPageNamesItsSignedInPersonAndGroups(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)
	for _, c := range []struct {
		caller service.Caller
		want   []string
	}{
		{service.Caller{}, []string{`data-person=""`, `data-groups=""`}},
		{service.Caller{Subject: "carol", Claims: []string{"oidc:group:hw", "github:org:acme"}}, []string{`data-person="carol"`, `data-groups="oidc:group:hw github:org:acme"`}},
	} {
		req := httptest.NewRequest(http.MethodGet, "/mounts/tut/boards/gateway/view", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req.WithContext(service.WithCaller(req.Context(), c.caller)))
		for _, w := range c.want {
			if !strings.Contains(rec.Body.String(), w) {
				t.Errorf("caller %q: the shell does not carry %s", c.caller.Subject, w)
			}
		}
	}
}

func TestServeRefusesAnUnknownBoardLayers(t *testing.T) {
	cmd := rootCmd()
	cmd.SetArgs([]string{"serve", "--board-layers", "front", "--addr", "192.0.2.1:0"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "--board-layers") {
		t.Fatalf("serve --board-layers front: %v", err)
	}
}

// /designs/ and every design under it serve the designs shell, whose bundle reads which from the URL
// (agni issue 1719). The folder browser serves /mounts/.
func TestLibrarySpaceServesTheLibraryPage(t *testing.T) {
	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{}), mux)
	for _, tc := range []struct {
		path       string
		want, deny []string
	}{
		{"/designs/", []string{`id="library"`, "/static/library.js"}, []string{"/static/browse.js", "/static/landing.js", "/static/app.js"}},
		{"/designs/bb-1.1.3", []string{`id="library"`, "/static/library.js"}, []string{"/static/browse.js", "/static/landing.js", "/static/app.js"}},
		{"/mounts/", []string{"/static/browse.js"}, []string{"/static/library.js"}},
		// The projects and packs pages share the shell (agni issue 1697).
		{"/projects/", []string{`id="library"`, "/static/library.js", "<title>Agni projects"}, []string{"/static/browse.js", "/static/app.js"}},
		{"/projects/bench", []string{`id="library"`, "/static/library.js"}, []string{"/static/browse.js", "/static/app.js"}},
		{"/rulesets/jetson", []string{`id="library"`, "/static/library.js", "<title>Agni rule sets"}, []string{"/static/browse.js", "/static/app.js"}},
		{"/series/s4qd2m7x", []string{`id="library"`, "/static/library.js", "<title>Agni series"}, []string{"/static/browse.js", "/static/app.js"}},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", tc.path, rec.Code)
		}
		body := rec.Body.String()
		for _, w := range tc.want {
			if !strings.Contains(body, w) {
				t.Errorf("GET %s missing %q", tc.path, w)
			}
		}
		for _, d := range tc.deny {
			if strings.Contains(body, d) {
				t.Errorf("GET %s unexpectedly contains %q", tc.path, d)
			}
		}
	}
}

// fakeDesigns answers one design by name, as the server's design catalog does.
type fakeDesigns map[string]*webapi.Design

func (f fakeDesigns) Design(_ context.Context, name string) (*webapi.Design, error) {
	if d, ok := f[name]; ok {
		return d, nil
	}
	return nil, fmt.Errorf("%w: no design %s", service.ErrNotFound, name)
}

// /designs/<id>/view opens the design's current entry in the viewer, named so the page reads it by
// name, with the packs the link asked for kept (agni issue 1697). An older mount-browser link still
// moves to /mounts/.
func TestADesignsViewLinkOpensItsCurrentEntry(t *testing.T) {
	mux := http.NewServeMux()
	designs := fakeDesigns{
		"designs/bb-1.1.3": {Name: "designs/bb-1.1.3", EntryUri: "mount://uploads/bb-1.1.3/1da1d231f2dc/schematic/jetson agx.kicad_sch"},
		"designs/empty":    {Name: "designs/empty"},
	}
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{designs: designs}), mux)
	for _, tc := range []struct {
		path string
		code int
		to   string
	}{
		{"/designs/bb-1.1.3/view?ruleset=jetson&ruleset=house", http.StatusFound, "/mounts/uploads/bb-1.1.3/1da1d231f2dc/schematic/jetson%20agx.kicad_sch/view?design=designs%2Fbb-1.1.3&ruleset=jetson&ruleset=house"},
		{"/designs/none/view", http.StatusNotFound, ""},
		{"/designs/empty/view", http.StatusNotFound, ""},
		{"/designs/tut/gateway/gateway.edn/view", http.StatusMovedPermanently, "/mounts/tut/gateway/gateway.edn/view"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.code || rec.Header().Get("Location") != tc.to {
			t.Errorf("GET %s = %d to %q; want %d to %q", tc.path, rec.Code, rec.Header().Get("Location"), tc.code, tc.to)
		}
	}
}

// A link to a stored design's file under the uploads mount, with no design=, reads the design by
// name, so its packs apply as they do when ingest prepares it (agni issue 2385). Without them, a serve
// replica looks for the design's parts under a key nothing writes.
func TestAnUploadsFileLinkReadsItsDesignByName(t *testing.T) {
	mux := http.NewServeMux()
	designs := fakeDesigns{"designs/bb-1.1.3": {Name: "designs/bb-1.1.3", EntryUri: "mount://uploads/bb-1.1.3/1da1d231f2dc/schematic/jetson agx.kicad_sch"}}
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{designs: designs}), mux)
	for _, tc := range []struct {
		path string
		code int
		to   string
	}{
		{"/mounts/uploads/bb-1.1.3/1da1d231f2dc/schematic/jetson%20agx.kicad_sch/view?sheet=2", http.StatusFound, "/mounts/uploads/bb-1.1.3/1da1d231f2dc/schematic/jetson%20agx.kicad_sch/view?design=designs%2Fbb-1.1.3&sheet=2"},
		{"/mounts/uploads/bb-1.1.3/1da1d231f2dc/schematic/jetson%20agx.kicad_sch/view?design=designs%2Fbb-1.1.3", http.StatusOK, ""},
		{"/mounts/uploads/gone/1da1d231f2dc/schematic/x.kicad_sch/view", http.StatusOK, ""},
		{"/mounts/tut/gateway/gateway.edn/view", http.StatusOK, ""},
		{"/mounts/uploads/bb-1.1.3/1da1d231f2dc/", http.StatusOK, ""},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.code || rec.Header().Get("Location") != tc.to {
			t.Errorf("GET %s = %d to %q; want %d to %q", tc.path, rec.Code, rec.Header().Get("Location"), tc.code, tc.to)
		}
	}
}

// A --role serve replica answers only from parts prepared for a design by name, so a file opened from
// its mounts never opens there (agni issue 2621). Its pages offer no way into the mounts, and the
// mounts browser says where designs open. The default role, the control, keeps every link.
func TestAServeOnlyReplicaOffersNoFiles(t *testing.T) {
	pages := map[string][]string{
		"/":                                 {`id="ld-files"`},
		"/mounts/m/boards/b.kicad_sch/view": {`href="/mounts/">Files</a>`},
		"/mounts/m/boards/b.kicad_sch/load": {`href="/mounts/">Files</a>`},
		"/designs/":                         {`data-files="true"`},
		"/mounts/":                          {`id="browse-tree"`, "/static/browse.js"},
		"/mounts/m/boards/":                 {`id="browse-tree"`},
	}
	get := func(app *serveApp, path string) string {
		t.Helper()
		mux := http.NewServeMux()
		registerPages(newPageApp(filepath.Join("..", "..", "web"), app), mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, rec.Code)
		}
		return rec.Body.String()
	}
	checked := 0
	for path, marks := range pages {
		local, serve := get(&serveApp{}, path), get(&serveApp{servesOnlyPrepared: true}, path)
		for _, m := range marks {
			if !strings.Contains(local, m) {
				t.Errorf("GET %s on the default role lacks %q", path, m)
			}
			if strings.Contains(serve, m) {
				t.Errorf("GET %s on a serve-only replica still has %q", path, m)
			}
			checked++
		}
		if strings.Contains(serve, `href="/mounts/"`) {
			t.Errorf("GET %s on a serve-only replica links to /mounts/", path)
		}
	}
	if checked != 7 {
		t.Fatalf("checked %d marks, want 7", checked)
	}
	for _, path := range []string{"/mounts/", "/mounts/m/boards/"} {
		body := get(&serveApp{servesOnlyPrepared: true}, path)
		if !strings.Contains(body, `data-testid="files-off"`) || !strings.Contains(body, `<a href="/designs/">Designs</a>`) {
			t.Errorf("GET %s on a serve-only replica = no note pointing at Designs:\n%s", path, body)
		}
	}
	if strings.Contains(get(&serveApp{}, "/mounts/"), `data-testid="files-off"`) {
		t.Errorf("the default role's mounts browser shows the serve-only note")
	}
}
