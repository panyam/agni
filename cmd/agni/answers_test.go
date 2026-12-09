package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// boardLayers are the design cache's layers an open of a design with a board builds or restores: the
// derived design, the board read, and the board's packed rows, layers and keys. The parse is built
// under the derived design, so a server that restores the derived design never reads the parse, and
// tallies reports it apart.
var boardLayers = []string{"design", "board", "packedboardrows", "packedboardread", "packedboardkeys"}

// answersServer is one runViewer over --answers-store, its design cache and preparer, and a stop.
type answersServer struct {
	url   string
	cache *service.DesignCache
	prep  *service.Preparer
	stop  func()
}

// serveAnswers starts runViewer with o, and returns once it answers. stop closes its listener and
// waits for runViewer to return, as a server stopped and started again would.
func serveAnswers(t *testing.T, o viewerOpts) *answersServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &answersServer{}
	o.listener = ln
	if o.designCache == 0 {
		o.designCache = defaultDesignCache
	}
	o.prepared = func(c *service.DesignCache, p *service.Preparer) { s.cache, s.prep = c, p }
	cmd := rootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	done := make(chan error, 1)
	go func() { done <- runViewer(cmd, o) }()
	stopped := false
	s.stop = func() {
		if !stopped {
			stopped = true
			ln.Close()
			<-done
		}
	}
	t.Cleanup(s.stop)
	s.url = "http://" + ln.Addr().String()
	client := http.Client{Timeout: time.Second}
	for range 200 {
		select {
		case err := <-done:
			done <- err
			t.Fatalf("runViewer stopped before answering: %v", err)
		default:
		}
		if resp, err := client.Get(s.url + "/healthz"); err == nil {
			resp.Body.Close()
			return s
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("%s never answered", s.url)
	return nil
}

// openBoard opens a design as the viewer does on the server engine: an ingest that reads the board,
// then the board's catalog. It returns the catalog's geometry key.
func (s *answersServer) openBoard(t *testing.T, def *webapi.Snapshot) string {
	t.Helper()
	ctx := context.Background()
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
	view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
	snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: def, ReadBoard: true}))
	if err != nil {
		t.Fatalf("Ingest %v: %v", def, err)
	}
	cat, err := view.GetBoardCatalog(ctx, connect.NewRequest(&webapi.GetBoardCatalogRequest{Snapshot: snap.Msg.GetName()}))
	if err != nil {
		t.Fatalf("GetBoardCatalog: %v", err)
	}
	if len(cat.Msg.GetBoardLayers()) == 0 || cat.Msg.GetGeometryKey() == "" {
		t.Fatalf("GetBoardCatalog = %v; want the board's rows and a geometry key", cat.Msg)
	}
	return cat.Msg.GetGeometryKey()
}

// tallies reads the cache's built and restored counts for each of boardLayers.
func (s *answersServer) tallies() (built, restored map[string]int64) {
	built, restored = map[string]int64{}, map[string]int64{}
	for _, l := range append([]string{"parse"}, boardLayers...) {
		built[l], restored[l] = s.cache.Tally(l)
	}
	return built, restored
}

// openAnswers opens --answers-store over a folder.
func openAnswers(t *testing.T, dir string) storeurl.Answers {
	t.Helper()
	a, err := storeurl.OpenAnswers(context.Background(), "file:///"+filepath.ToSlash(dir))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// countEntries counts the entries an answers folder holds.
func countEntries(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return n
}

func tutorialMount(t *testing.T) []mounts.Mount {
	t.Helper()
	abs, err := filepath.Abs("../../examples/tutorial-project")
	if err != nil {
		t.Fatal(err)
	}
	return []mounts.Mount{mountset.Folder("tut", abs)}
}

// A server with --answers-store opens a design and stops. A second server over the same store opens
// it and restores the parse, the board and the packed board from the store rather than building them
// (agni issue 2045).
func TestASecondServerRestoresTheBoardAnswersTheFirstBuilt(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "answers")
	gateway := &webapi.Snapshot{Uri: "mount://tut/boards/gateway"}
	o := viewerOpts{extraMounts: tutorialMount(t), answers: openAnswers(t, dir), answersVersion: "test-1"}

	first := serveAnswers(t, o)
	key := first.openBoard(t, gateway)
	built, restored := first.tallies()
	for _, l := range append([]string{"parse"}, boardLayers...) {
		if built[l] != 1 || restored[l] != 0 {
			t.Errorf("the first server's %s: built %d, restored %d; want it built once, from an empty store", l, built[l], restored[l])
		}
	}
	if n := countEntries(t, dir); n < len(boardLayers) {
		t.Fatalf("the answers store holds %d entries after the first open; want at least %d", n, len(boardLayers))
	}
	first.stop()

	second := serveAnswers(t, o)
	if got := second.openBoard(t, gateway); got != key {
		t.Errorf("the second server's geometry key = %s, want the first's %s", got, key)
	}
	built, restored = second.tallies()
	for _, l := range boardLayers {
		if built[l] != 0 || restored[l] != 1 {
			t.Errorf("the second server's %s: built %d, restored %d; want it restored once from the store and never built", l, built[l], restored[l])
		}
	}
	if built["parse"] != 0 {
		t.Errorf("the second server parsed the design %d times; want none, since it restored the derived design", built["parse"])
	}
}

// A new release stores its answers under its own version, so a server of another version over the
// same store builds every answer again rather than restoring the older one's (agni issue 2045).
func TestANewReleaseDoesNotRestoreAnOlderReleasesAnswers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "answers")
	gateway := &webapi.Snapshot{Uri: "mount://tut/boards/gateway"}
	old := serveAnswers(t, viewerOpts{extraMounts: tutorialMount(t), answers: openAnswers(t, dir), answersVersion: "test-1"})
	old.openBoard(t, gateway)
	old.stop()
	held := countEntries(t, dir)
	if held < len(boardLayers) {
		t.Fatalf("the older release left %d entries; want at least %d, or this test proves nothing", held, len(boardLayers))
	}

	next := serveAnswers(t, viewerOpts{extraMounts: tutorialMount(t), answers: openAnswers(t, dir), answersVersion: "test-2"})
	next.openBoard(t, gateway)
	built, restored := next.tallies()
	for _, l := range boardLayers {
		if built[l] != 1 || restored[l] != 0 {
			t.Errorf("the new release's %s: built %d, restored %d; want it built, since the store holds only the older release's", l, built[l], restored[l])
		}
	}
	if n := countEntries(t, dir); n < 2*held {
		t.Errorf("the store holds %d entries after the new release's open; want its own beside the older %d", n, held)
	}
}

// A design written to --store is prepared in the background, so the store holds its board answers
// before anyone opens it, and the server keeps none of it (agni issue 1827). Its first open on that
// server restores them and builds nothing, and a second server over the same store restores them
// too (agni issue 2045).
func TestAWrittenDesignIsPreparedBeforeItsFirstOpen(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dir := filepath.Join(root, "answers")
	o := viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		answers: openAnswers(t, dir), answersVersion: "test-1",
	}
	srv := serveAnswers(t, o)
	if srv.prep == nil {
		t.Fatal("a server with --answers-store made no preparer")
	}
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	var files []*webapi.SnapshotFile
	var contents [][]byte
	for _, name := range []string{"gateway.edn", "gateway.kicad_pcb"} {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", name))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		files = append(files, &webapi.SnapshotFile{Path: name, Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))})
		contents = append(contents, b)
	}
	if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: contents})); err != nil {
		t.Fatal(err)
	}
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	if n := countEntries(t, dir); n != 0 {
		t.Fatalf("the store holds %d entries before the design has files; want none", n)
	}
	if _, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/netlist", Files: files[:1]}, AllowMissing: true},
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: files[1:]}, AllowMissing: true},
	}})); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(60 * time.Second)
	for srv.prep.Settled() < 1 {
		if time.Now().After(deadline) {
			t.Fatal("the written design was not prepared within 60s")
		}
		time.Sleep(20 * time.Millisecond)
	}
	built, _ := srv.tallies()
	for _, l := range append([]string{"parse"}, boardLayers...) {
		if built[l] != 1 {
			t.Errorf("after the write settled, %s was built %d times; want once, by the background prepare", l, built[l])
		}
	}
	if n := countEntries(t, dir); n < len(boardLayers) {
		t.Fatalf("the answers store holds %d entries after the write settled; want at least %d", n, len(boardLayers))
	}
	if k := srv.cache.Kept(nil); k.Design != nil || k.Board != nil {
		t.Errorf("after preparing, the server keeps the design (%v) or its board (%v); want both dropped, so only the replica that serves it holds it", k.Design != nil, k.Board != nil)
	}

	design := &webapi.Snapshot{Design: "designs/gateway"}
	key := srv.openBoard(t, design)
	again, restoredAgain := srv.tallies()
	for _, l := range append([]string{"parse"}, boardLayers...) {
		if again[l] != built[l] {
			t.Errorf("the first open built %s %d more times; want it answered from what the prepare kept", l, again[l]-built[l])
		}
	}
	for _, l := range boardLayers {
		if restoredAgain[l] != 1 {
			t.Errorf("the first open restored %s %d times; want once, from the store the prepare filled", l, restoredAgain[l])
		}
	}
	srv.stop()

	replica := serveAnswers(t, o)
	if got := replica.openBoard(t, design); got != key {
		t.Errorf("the replica's geometry key = %s, want %s", got, key)
	}
	built, restored := replica.tallies()
	for _, l := range boardLayers {
		if built[l] != 0 || restored[l] != 1 {
			t.Errorf("the replica's %s: built %d, restored %d; want it restored from the store and never built", l, built[l], restored[l])
		}
	}
	if built["parse"] != 0 {
		t.Errorf("the replica parsed the design %d times; want none, since it restored the derived design", built["parse"])
	}
}

// storeGateway writes the tutorial's gateway as the stored design designs/gateway, with its netlist
// and board, and waits for srv to prepare it.
func storeGateway(t *testing.T, srv *answersServer) {
	t.Helper()
	ctx := context.Background()
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	var files []*webapi.SnapshotFile
	var contents [][]byte
	for _, name := range []string{"gateway.edn", "gateway.kicad_pcb"} {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", name))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		files = append(files, &webapi.SnapshotFile{Path: name, Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))})
		contents = append(contents, b)
	}
	if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: contents})); err != nil {
		t.Fatal(err)
	}
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	if _, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/netlist", Files: files[:1]}, AllowMissing: true},
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: files[1:]}, AllowMissing: true},
	}})); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(60 * time.Second)
	for srv.prep.Settled() < 1 {
		if time.Now().After(deadline) {
			t.Fatal("the written design was not prepared within 60s")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// A server that lost its view folders, as a new pod over a bucket --uploads does, rebuilds them from
// the blobs and restores what the first server stored rather than building it again (agni issue
// 2293). The rebuilt view gives the design a new update_time, which must not move its answers' keys.
func TestARebuiltViewRestoresTheAnswersTheFirstServerStored(t *testing.T) {
	root := t.TempDir()
	o := viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		answers: openAnswers(t, filepath.Join(root, "answers")), answersVersion: "test-1",
	}
	first := serveAnswers(t, o)
	storeGateway(t, first)
	design := &webapi.Snapshot{Design: "designs/gateway"}
	key := first.openBoard(t, design)
	first.stop()

	views := filepath.Join(root, "uploads", "designs")
	if _, err := os.Stat(views); err != nil {
		t.Fatalf("the uploads folder keeps no views at %s: %v", views, err)
	}
	if err := os.RemoveAll(views); err != nil {
		t.Fatal(err)
	}
	second := serveAnswers(t, o)
	if got := second.openBoard(t, design); got != key {
		t.Errorf("the second server's geometry key = %s, want the first's %s", got, key)
	}
	built, restored := second.tallies()
	for _, l := range boardLayers {
		if built[l] != 0 || restored[l] != 1 {
			t.Errorf("after rebuilding the view, %s was built %d and restored %d times; want it restored once and never built", l, built[l], restored[l])
		}
	}
}
