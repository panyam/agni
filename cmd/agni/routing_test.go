package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// gatewayMount mounts the tutorial project as tut for this test, and returns it with the gateway's
// netlist URI.
func gatewayMount(t *testing.T) (mounts.Mount, string) {
	t.Helper()
	freshWorkspace(t)
	cliMountSpecs = []string{"tut=" + filepath.Join("..", "..", "examples", "tutorial-project")}
	ws, err := workspace()
	if err != nil {
		t.Fatal(err)
	}
	src, err := newDesignResolver(ws).Resolve(context.Background(), "mount://tut/boards/gateway")
	if err != nil {
		t.Fatal(err)
	}
	m, ok := mountset.Find(ws.Mounts(), "tut")
	if !ok {
		t.Fatal("no mount tut")
	}
	return m, src.NetlistURI
}

// routingKeyOf ingests uri on the server at base and returns the snapshot's routing key.
func routingKeyOf(t *testing.T, base, uri string) string {
	t.Helper()
	c := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, base)
	resp, err := c.Ingest(t.Context(), connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: uri}}))
	if err != nil {
		t.Fatalf("ingest %s on %s: %v", uri, base, err)
	}
	return resp.Msg.GetRoutingKey()
}

// TestReplicasGiveEveryNameOfADesignOneRoutingKey is agni issue 1827's routing acceptance. Two
// servers given one key, asked about one design by its folder, its netlist and its board, issue one
// key. That key is the design's number in --diagnostics, and the viewer page for the design's
// schematic carries it. A server given another key issues another.
func TestReplicasGiveEveryNameOfADesignOneRoutingKey(t *testing.T) {
	m, netlist := gatewayMount(t)
	key := []byte("replica-key")
	serve := func(k []byte) *profileServer {
		srv, err := startServing(m, viewerOpts{diagnostics: &diagnosticsConfig{keys: service.NewDesignKeys(k)}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(srv.stop)
		return srv
	}
	a, b, other := serve(key), serve(key), serve([]byte("another-key"))

	want := routingKeyOf(t, a.url, "mount://tut/boards/gateway")
	if want == "" {
		t.Fatal("Ingest issued no routing key")
	}
	for _, c := range []struct{ server, uri string }{
		{b.url, "mount://tut/boards/gateway"},
		{b.url, netlist},
		{b.url, "mount://tut/boards/gateway/gateway.kicad_pcb"},
		{a.url, "mount://tut/boards/gateway/gateway.kicad_sch"},
	} {
		if got := routingKeyOf(t, c.server, c.uri); got != want {
			t.Errorf("%s on %s: routing key %q, want %q", c.uri, c.server, got, want)
		}
	}
	if got := routingKeyOf(t, other.url, "mount://tut/boards/gateway"); got == want {
		t.Errorf("a server with another key issued the same routing key %q", got)
	}
	if n := strconv.FormatUint(service.NewDesignKeys(key).Number(netlist), 10); n != want {
		t.Errorf("the routing key %q is not the design's --diagnostics number %s", want, n)
	}

	mux := http.NewServeMux()
	registerPages(newPageApp(filepath.Join("..", "..", "web"), &serveApp{designKey: pageDesignKeys(cliProjects(), service.NewDesignKeys(key))}), mux)
	for _, page := range []string{"/mounts/tut/boards/gateway/gateway.kicad_sch/view", "/mounts/tut/boards/gateway/gateway.kicad_pcb/load"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, page, nil))
		if attr := `data-design-key="` + want + `"`; !strings.Contains(rec.Body.String(), attr) {
			got := regexp.MustCompile(`data-design-key="[^"]*"`).FindString(rec.Body.String())
			t.Errorf("GET %s: the shell carries %q, want %s", page, got, attr)
		}
	}
}

// TestARemoteCommandSendsItsDesignsRoutingKey checks that `agni check --remote` learns the design's
// routing key from its first Ingest, which reads no board, and sends it on every request after.
func TestARemoteCommandSendsItsDesignsRoutingKey(t *testing.T) {
	m, _ := gatewayMount(t)
	srv, err := startServing(m, viewerOpts{uploadMaxBytes: 1 << 30, diagnostics: &diagnosticsConfig{keys: service.NewDesignKeys([]byte("k"))}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.stop)
	target, err := url.Parse(srv.url)
	if err != nil {
		t.Fatal(err)
	}
	type seen struct{ path, design string }
	var mu sync.Mutex
	var calls []seen
	proxy := httputil.NewSingleHostReverseProxy(target)
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, seen{r.URL.Path, r.Header.Get(service.RoutingHeader)})
		mu.Unlock()
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(front.Close)

	design, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project", "boards", "gateway"))
	if err != nil {
		t.Fatal(err)
	}
	runCLI(t, checkCmd(), design, "--remote", front.URL)

	mu.Lock()
	defer mu.Unlock()
	ingests, keyed := 0, ""
	for i, c := range calls {
		if strings.HasSuffix(c.path, "/Ingest") && c.design != "" {
			ingests++
		}
		if keyed == "" && c.design != "" {
			keyed = c.design
			if i == 0 || !strings.HasSuffix(calls[i-1].path, "/DeleteSnapshot") {
				t.Errorf("the key was first sent on call %d, %s, not right after the first ingest's snapshot was deleted: %v", i, c.path, calls)
			}
		}
		if keyed != "" && c.design != keyed {
			t.Errorf("call %d, %s, sent %q after the command learned %q", i, c.path, c.design, keyed)
		}
	}
	if keyed == "" {
		t.Fatalf("no request sent a routing key: %v", calls)
	}
	if ingests != 1 {
		t.Errorf("%d ingests sent the key, want 1, where the key routes the command: %v", ingests, calls)
	}
	checked := false
	for _, c := range calls {
		checked = checked || (strings.HasSuffix(c.path, "/CheckDesign") && c.design == keyed)
	}
	if !checked {
		t.Errorf("the command never sent CheckDesign with its key: %v", calls)
	}
}

// testDesignKeys numbers designs on every test server that keys them alike.
var testDesignKeys = service.NewDesignKeys([]byte("test-replicas"))

// A stored design keeps its routing key when its files change, though its entry moves to a new
// folder, and a snapshot and a page naming it get the same key (agni issue 1827).
func TestAStoredDesignKeepsItsRoutingKeyAcrossEdits(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	if out, err := runDesigns(t, srv.URL, "push", gatewayFolder(t, gatewayRevA), "--new-series", "--id", "gw"); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	got, err := designs.GetDesign(ctx, connect.NewRequest(&webapi.GetDesignRequest{Name: "designs/gw"}))
	if err != nil {
		t.Fatal(err)
	}
	want := got.Msg.GetRoutingKey()
	if want == "" {
		t.Fatal("GetDesign issued no routing key")
	}
	listed, err := designs.ListDesigns(ctx, connect.NewRequest(&webapi.ListDesignsRequest{}))
	if err != nil || len(listed.Msg.GetDesigns()) != 1 || listed.Msg.GetDesigns()[0].GetRoutingKey() != want {
		t.Errorf("ListDesigns = %v, %v; want gw with routing key %q", listed, err, want)
	}
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.URL)
	first, err := ingestByName(ctx, snaps, "designs/gw")
	if err != nil || first.GetRoutingKey() != want {
		t.Fatalf("ingest by name = %v, %v; want routing key %q", first, err, want)
	}
	if out, err := runDesigns(t, srv.URL, "replace", "gw", "netlist", gatewayRevB); err != nil {
		t.Fatalf("put: %v\n%s", err, out)
	}
	moved, err := ingestByName(ctx, snaps, "designs/gw")
	if err != nil {
		t.Fatal(err)
	}
	if moved.GetTiers().GetNetlistUri() == first.GetTiers().GetNetlistUri() {
		t.Fatalf("the netlist stayed at %s after a put, so this test shows nothing", moved.GetTiers().GetNetlistUri())
	}
	if moved.GetRoutingKey() != want {
		t.Errorf("after replacing the netlist the routing key is %q, want %q", moved.GetRoutingKey(), want)
	}
	page := pageDesignKeys(nil, testDesignKeys)(ctx, mounts.URI{Mount: "uploads", Path: "x/gateway.edn"}, "designs/gw")
	if page != want {
		t.Errorf("a page naming designs/gw carries %q, want %q", page, want)
	}
}
