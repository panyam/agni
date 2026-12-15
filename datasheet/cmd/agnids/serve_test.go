package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/goapplib/storage/mounts/github/githubtest"
)

func writeEmpty(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// agnids refuses to start without the workbench's three files, naming the missing one and how to
// build it, so a wrong --web-dir fails at startup rather than as a broken page.
func TestCheckWorkbenchAssets(t *testing.T) {
	dir := t.TempDir()
	if err := checkWorkbenchAssets(dir); err == nil || !strings.Contains(err.Error(), "DatasheetsPage.html") {
		t.Errorf("missing datasheets page should name DatasheetsPage.html, got %v", err)
	}
	writeEmpty(t, filepath.Join(dir, "templates", "DatasheetsPage.html"))
	if err := checkWorkbenchAssets(dir); err == nil || !strings.Contains(err.Error(), "datasheets.js") || !strings.Contains(err.Error(), "pnpm build") {
		t.Errorf("missing datasheets bundle should name datasheets.js and hint pnpm build, got %v", err)
	}
	writeEmpty(t, filepath.Join(dir, "static", "datasheets.js"))
	if err := checkWorkbenchAssets(dir); err == nil || !strings.Contains(err.Error(), "pdf.worker.js") {
		t.Errorf("missing pdf.js worker should name pdf.worker.js, got %v", err)
	}
	writeEmpty(t, filepath.Join(dir, "static", "pdf.worker.js"))
	if err := checkWorkbenchAssets(dir); err != nil {
		t.Errorf("a complete workbench should pass, got %v", err)
	}
	if err := checkWorkbenchAssets("../../web"); err != nil {
		t.Errorf("datasheet/web should carry the workbench, got %v", err)
	}
}

// TestWorkbenchServesItsWholePage drives agnids' real routes: the page shell, the folder tree over
// its own API, a raw PDF, the root redirect and the liveness probe. agnids can be hosted alone
// because the tree goes through DatasheetService rather than the engine's WorkspaceService.
func TestWorkbenchServesItsWholePage(t *testing.T) {
	root := t.TempDir()
	writeEmpty(t, filepath.Join(root, "ti", "LM1117.pdf"))
	ms, err := mountset.Parse([]string{"ds=" + root})
	if err != nil {
		t.Fatal(err)
	}
	mux := newWorkbenchMux(tableOf(ms), workbenchAccess{}, filepath.Join("..", "..", "web"), nil, "", "", nil)
	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	page := do("GET", "/datasheets/", "")
	if page.Code != 200 {
		t.Fatalf("GET /datasheets/ = %d", page.Code)
	}
	for _, want := range []string{`id="ds-tree"`, `id="ds-view"`, `data-component="ds-tree"`, "/static/datasheets.js", "Agni datasheets"} {
		if !strings.Contains(page.Body.String(), want) {
			t.Errorf("workbench page missing %q", want)
		}
	}
	// The folder tree comes from the engine's own WorkspaceService, which agnids serves over its
	// mounts (agni issue 1734).
	tree := do("POST", "/agni.v1.webapi.WorkspaceService/ListDir", `{"uri":"mount://ds/ti"}`)
	if tree.Code != 200 || !strings.Contains(tree.Body.String(), "LM1117.pdf") {
		t.Errorf("WorkspaceService.ListDir = %d %s, want LM1117.pdf listed", tree.Code, tree.Body.String())
	}
	mountsResp := do("POST", "/agni.v1.webapi.WorkspaceService/ListMounts", `{}`)
	if mountsResp.Code != 200 || !strings.Contains(mountsResp.Body.String(), `"ds"`) {
		t.Errorf("WorkspaceService.ListMounts = %d %s, want the ds mount", mountsResp.Code, mountsResp.Body.String())
	}
	if one := do("POST", "/agni.v1.webapi.WorkspaceService/GetMount", `{"name":"ds"}`); one.Code != 200 || !strings.Contains(one.Body.String(), `"mount://ds"`) {
		t.Errorf("WorkspaceService.GetMount = %d %s, want the ds mount", one.Code, one.Body.String())
	}
	// A review's unmet item links here, and the page asks the listing for the part's document
	// (agni issue 261).
	if r := do("GET", "/datasheets/resolve/RP2040/IOVDD", ""); r.Code != 200 || !strings.Contains(r.Body.String(), `id="ds-resolve"`) {
		t.Errorf("GET /datasheets/resolve/RP2040/IOVDD = %d, want the workbench page with its resolve bar", r.Code)
	}
	if old := do("GET", "/datasheets/files/ds/ti/LM1117.pdf?page=2", ""); old.Code != 301 || old.Header().Get("Location") != "/datasheets/mounts/ds/ti/LM1117.pdf?page=2" {
		t.Errorf("GET /datasheets/files/... = %d -> %q, want 301 to /datasheets/mounts/ds/ti/LM1117.pdf?page=2", old.Code, old.Header().Get("Location"))
	}
	if raw := do("GET", "/datasheets/raw/ds/ti/LM1117.pdf", ""); raw.Code != 200 || raw.Body.String() != "x" {
		t.Errorf("raw PDF = %d %q", raw.Code, raw.Body.String())
	}
	if home := do("GET", "/", ""); home.Code != 302 || home.Header().Get("Location") != "/datasheets/" {
		t.Errorf("GET / = %d -> %q, want a redirect to the workbench", home.Code, home.Header().Get("Location"))
	}
	if h := do("GET", "/healthz", ""); h.Code != 200 {
		t.Errorf("/healthz = %d", h.Code)
	}
}

// TestWorkbenchAnswersUnderDatasheets drives every route the page uses under /datasheets/, so an
// ingress can send that one prefix to agnids on the viewer's own host (agni issue 2528). The viewer
// serves WorkspaceService and /static/ at the root too, so the page must not use those there. The
// root routes stay for agnids hosted alone.
func TestWorkbenchAnswersUnderDatasheets(t *testing.T) {
	root := t.TempDir()
	writeEmpty(t, filepath.Join(root, "ti", "LM1117.pdf"))
	ms, err := mountset.Parse([]string{"ds=" + root})
	if err != nil {
		t.Fatal(err)
	}
	mux := newWorkbenchMux(tableOf(ms), workbenchAccess{}, filepath.Join("..", "..", "web"), nil, "", t.TempDir(), nil)
	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	page := do("GET", "/datasheets/", "")
	if !strings.Contains(page.Body.String(), `src="/datasheets/static/datasheets.js"`) {
		t.Errorf("the page loads its bundle from outside /datasheets/:\n%s", page.Body.String())
	}
	for _, p := range []string{"/datasheets/static/datasheets.js", "/datasheets/static/pdf.worker.js"} {
		if rec := do("GET", p, ""); rec.Code != 200 {
			t.Errorf("GET %s = %d, want 200", p, rec.Code)
		}
	}
	calls := map[string]string{
		"/datasheets/api/agni.v1.webapi.WorkspaceService/ListDir":              `{"uri":"mount://ds/ti"}`,
		"/datasheets/api/agni.v1.dsapi.DatasheetService/ListDrafts":            `{}`,
		"/datasheets/api/agni.v1.param.PartSpecService/GetGeneration":          `{}`,
		"/datasheets/api/agni.v1.param.DatasheetListingService/ListDatasheets": `{}`,
	}
	for p, body := range calls {
		rec := do("POST", p, body)
		if rec.Code == 404 {
			t.Errorf("POST %s = 404; the service does not answer under /datasheets/api/", p)
		}
	}
	if h := do("GET", "/datasheets/healthz", ""); h.Code != 200 || h.Body.String() != "ok\n" {
		t.Errorf("GET /datasheets/healthz = %d %q, want the liveness probe", h.Code, h.Body.String())
	}
	if tree := do("POST", "/datasheets/api/agni.v1.webapi.WorkspaceService/ListDir", `{"uri":"mount://ds/ti"}`); tree.Code != 200 || !strings.Contains(tree.Body.String(), "LM1117.pdf") {
		t.Errorf("WorkspaceService.ListDir under /datasheets/api/ = %d %s, want LM1117.pdf listed", tree.Code, tree.Body.String())
	}
}

// The workbench is hosted apart from the viewer, and "/" on agnids is the workbench itself, so the
// heading links home only when --viewer-url says where the viewer is.
func TestWorkbenchHeadingLinksTheViewerOnlyWhenConfigured(t *testing.T) {
	page := func(viewer string) string {
		mux := newWorkbenchMux(nil, workbenchAccess{}, filepath.Join("..", "..", "web"), nil, viewer, "", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/datasheets/", nil))
		if rec.Code != 200 {
			t.Fatalf("GET /datasheets/ = %d", rec.Code)
		}
		return rec.Body.String()
	}
	if with := page("http://viewer:8080"); !strings.Contains(with, `<a class="ld-home" href="http://viewer:8080/">Agni</a>`) {
		t.Error("with --viewer-url, the heading does not link to the viewer")
	}
	if without := page(""); strings.Contains(without, `class="ld-home"`) || !strings.Contains(without, `Agni / <a class="ds-landing-link" href="/datasheets/">Datasheets</a>`) {
		t.Error("without --viewer-url, the heading should be plain text, since / on agnids is the workbench")
	}
}

// TestMountRootExposesEachFolder pins the image's zero-flag path. Every subdirectory of
// --mount-root is a mount named after itself, and a plain file beside them is not. An explicit
// --mount of the same name wins over the discovered one.
func TestMountRootExposesEachFolder(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"ti", "adi"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "README"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()

	ms, err := serveMounts([]string{"ti=" + elsewhere}, root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, m := range ms {
		got[m.Name] = m.Source
	}
	if len(got) != 2 {
		t.Fatalf("mounts = %v, want exactly ti and adi", got)
	}
	if got["adi"] != filepath.Join(root, "adi") {
		t.Errorf("adi = %q, want the discovered %q", got["adi"], filepath.Join(root, "adi"))
	}
	if got["ti"] != elsewhere {
		t.Errorf("ti = %q, want the explicit --mount %q to win", got["ti"], elsewhere)
	}
}

// TestAgnidsCarriesTheImageCommands pins two subcommands that the agnids image uses. The release
// workflow checks `version` against the tag, and HEALTHCHECK runs `healthcheck`.
func TestAgnidsCarriesTheImageCommands(t *testing.T) {
	root := rootCmd()
	for _, name := range []string{"version", "healthcheck"} {
		if c, _, err := root.Find([]string{name}); err != nil || c.Name() != name {
			t.Errorf("agnids has no %q subcommand", name)
		}
	}
	if root.Version == "" {
		t.Error("root Version is empty, so --version is not registered")
	}
}

func TestWorkbenchServesAMountAgniServeMadeAtRuntime(t *testing.T) {
	root, store, uploads := t.TempDir(), t.TempDir(), t.TempDir()
	table, err := serveTable([]string{"ds=" + root}, "", openStore(t, store), uploads, tableAccess{})
	if err != nil {
		t.Fatal(err)
	}
	mux := newWorkbenchMux(table, workbenchAccess{}, "", nil, "", "", nil)
	call := func(rpc, body string) string {
		req := httptest.NewRequest("POST", "/agni.v1.webapi.WorkspaceService/"+rpc, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec.Body.String()
	}
	// agni serve snapshots a repo into the shared uploads and writes its record to the shared store
	// after agnids started. agnids sees the record within the registry's one-second recheck.
	gh := githubtest.New(t)
	gh.AddRepo("ti", "datasheets", false, map[string]string{"ti/TPS62.pdf": "%PDF-1.4"})
	serve, err := mountset.Open(serveConfig(t, openStore(t, store), mountset.Config{Uploads: uploads, GitHubAPI: gh.URL}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := serve.CreateMount(t.Context(), "vendor", "github://ti/datasheets", "", ""); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 40; i++ {
		if _, ok := table.Find("vendor"); ok {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got := call("ListMounts", `{}`); !strings.Contains(got, `"vendor"`) || !strings.Contains(got, "MOUNT_KIND_GITHUB") {
		t.Fatalf("ListMounts = %s; want the runtime GitHub mount beside ds", got)
	}
	if got := call("ListDir", `{"uri":"mount://vendor/ti"}`); !strings.Contains(got, "TPS62.pdf") {
		t.Fatalf("ListDir mount://vendor/ti = %s; want the snapshot's PDF", got)
	}
	if got := call("CreateMount", `{"name":"x","source":"github://a/b"}`); !strings.Contains(got, "failed_precondition") {
		t.Fatalf("CreateMount on agnids = %s; want failed_precondition, since agnids only reads mounts", got)
	}
}

// openStore opens a store over the folder dir in the backend AGNI_TEST_RECORDS names: the folder
// itself, sqlite in it, or a postgres schema or Datastore namespace named for it (agni issue 1823).
// The test closes it when it ends.
func openStore(t *testing.T, dir string) *storeurl.Store {
	t.Helper()
	st, _, err := storeurl.Open(recordstest.StoreURL(t, dir), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// storeTokens is the --auth token store of the store openStore opens over dir.
func storeTokens(t *testing.T, dir string) authgate.Keys {
	t.Helper()
	k, err := openStore(t, dir).Tokens()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// serveConfig fills cfg the way agni serve does over st: folders under a file:// store, or the
// store's own GORM or Datastore stores.
func serveConfig(t *testing.T, st *storeurl.Store, cfg mountset.Config) mountset.Config {
	t.Helper()
	stores, err := st.TableStores()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Stores = stores
	if st.Dir != "" {
		cfg.Records = filepath.Join(st.Dir, mountset.RecordsDir)
		cfg.Connections = filepath.Join(st.Dir, mountset.ConnectionsDir)
		cfg.UserTokens = filepath.Join(st.Dir, mountset.UserTokensDir)
	}
	return cfg
}
