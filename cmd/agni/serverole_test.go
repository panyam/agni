package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/datasheets"
)

// An ingest process and a serve process share one --store and one --answers-store (agni issue
// 2331). Ingest takes the write and prepares the design. Serve refuses writes, answers the design's
// operation and manifest, and opens the board from the parts ingest made. With the answers store
// emptied, a fresh serve process answers FAILED_PRECONDITION where a both-role process would build them again.
func TestTheServeRoleReadsWhatTheIngestRolePrepared(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	start := func(role string) *answersServer {
		return serveAnswers(t, viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: "test-1",
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role,
		})
	}
	ingest, serve := start(roleIngest), start(roleServe)

	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	served := webapiconnect.NewDesignServiceClient(http.DefaultClient, serve.url)
	_, err = served.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})
	if connect.CodeOf(err) != connect.CodeFailedPrecondition || !strings.Contains(err.Error(), "--role serve") {
		t.Errorf("CreateDesign on the serve role = %v; want FAILED_PRECONDITION naming the role", err)
	}
	_, err = webapiconnect.NewSnapshotServiceClient(http.DefaultClient, serve.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}})
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("UploadBlobs on the serve role = %v; want FAILED_PRECONDITION", err)
	}

	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, ingest.url)
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, ingest.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}}); err != nil {
		t.Fatal(err)
	}
	if _, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}}); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	resp, err := designs.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	op, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, serve.url).WaitOperation(ctx, &webapi.WaitOperationRequest{Name: resp.GetOperation(), TimeoutMs: 30_000})
	if err != nil || op.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Fatalf("the serve role's WaitOperation(%q) = %v, %v; want the ingest role's operation, done", resp.GetOperation(), op, err)
	}
	m, err := served.GetPartsManifest(ctx, &webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"})
	if err != nil || m.GetOperation() != op.GetName() {
		t.Fatalf("the serve role's manifest = %v, %v; want the one naming %s", m, err, op.GetName())
	}
	gateway := &webapi.Snapshot{Design: "designs/gateway"}
	serve.openBoard(t, gateway)
	if built, _ := serve.tallies(); built["parse"] != 0 {
		t.Errorf("the serve role parsed the board %d times; want it read from parts alone", built["parse"])
	}

	if err := os.RemoveAll(answersDir); err != nil {
		t.Fatal(err)
	}
	fresh := start(roleServe)
	snap, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, fresh.url).Ingest(ctx, &webapi.IngestRequest{Snapshot: gateway, ReadBoard: true})
	if err == nil {
		_, err = webapiconnect.NewDesignViewServiceClient(http.DefaultClient, fresh.url).GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()})
	}
	var ce *connect.Error
	if !errors.As(err, &ce) || ce.Code() != connect.CodeFailedPrecondition || !strings.Contains(err.Error(), "aren't prepared") {
		t.Errorf("a fresh serve role opening a design whose parts are gone = %v; want FAILED_PRECONDITION saying they aren't prepared", err)
	}
	// The refusal names the snapshot and the parts it lacked, so a viewer can offer to prepare it
	// (agni issue 2628).
	if !hasPartsUnprepared(ce, snap.GetName(), "board") {
		t.Errorf("the refusal's details = %v; want PartsUnprepared for %s's board", ce.Details(), snap.GetName())
	}
	start(roleBoth).openBoard(t, gateway)
}

func TestCheckRole(t *testing.T) {
	for _, c := range []struct {
		role                          string
		store, answers, parts, writes bool
		want                          string
	}{
		{role: "both", want: ""},
		{role: "ingest", store: true, answers: true, parts: true, writes: true, want: ""},
		{role: "serve", store: true, answers: true, parts: true, want: ""},
		{role: "serve", store: true, parts: false, want: ""},
		{role: "reader", store: true, answers: true, want: "want ingest, serve or both"},
		{role: "serve", answers: true, parts: true, want: "needs --store"},
		{role: "ingest", store: true, parts: true, want: "needs --answers-store"},
		{role: "serve", store: true, answers: true, parts: true, writes: true, want: "belong on the ingest role"},
	} {
		err := checkRole(c.role, c.store, c.answers, c.parts, c.writes)
		if (c.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("checkRole(%+v) = %v; want %q", c, err, c.want)
		}
	}
}

// The chart routes server.HookPaths to the ingest role, so they must be where agni serve takes its
// webhooks.
func TestHookPathsAreWhereServeTakesWebhooks(t *testing.T) {
	if want := []string{githubHookPath, graphHookPath, azureHookPath}; !slices.Equal(server.HookPaths, want) {
		t.Errorf("server.HookPaths = %v; want %v", server.HookPaths, want)
	}
}

// staleInputs hands out each manifest with its entries' inputs changed, as a manifest written before
// the design's last write would read.
type staleInputs struct{ service.ManifestStore }

func (s staleInputs) Get(ctx context.Context, design string) (*webapi.PartsManifest, string, error) {
	m, v, err := s.ManifestStore.Get(ctx, design)
	if m != nil {
		m = proto.Clone(m).(*webapi.PartsManifest)
		for _, e := range m.GetEntries() {
			e.Inputs = "stale-" + e.GetInputs()
		}
	}
	return m, v, err
}

// Imagine a deployment upgrades both roles to a new build whose board producer didn't change
// (agni issue 2380). The answers store keys the cache by build, so the new serve role finds no
// catalog there, and the ingest backfill sees a manifest already done. The serve role reads the
// catalog the manifest names instead, from the parts store, and opens the board without building
// it. A manifest made from an older version of the design still answers FAILED_PRECONDITION.
func TestANewBuildsServeRoleReadsTheCatalogAnOlderIngestPrepared(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	start := func(role, build string, wrap func(service.ManifestStore) service.ManifestStore) *answersServer {
		return serveAnswers(t, viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: build,
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role, wrapManifests: wrap,
		})
	}
	ingest := start(roleIngest, "build-1", nil)
	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, ingest.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}}); err != nil {
		t.Fatal(err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, ingest.url)
	if _, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}}); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	resp, err := designs.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	op, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, ingest.url).WaitOperation(ctx, &webapi.WaitOperationRequest{Name: resp.GetOperation(), TimeoutMs: 30_000})
	if err != nil || op.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Fatalf("build-1's preparation = %v, %v; want it done", op, err)
	}
	ingest.stop()

	gateway := &webapi.Snapshot{Design: "designs/gateway"}
	next := start(roleServe, "build-2", nil)
	key := next.openBoard(t, gateway)
	layers, err := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, next.url).GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: key, Layers: []string{"F.Cu"}})
	if err != nil || len(layers.GetLayerSheets()) == 0 {
		t.Errorf("build-2's serve role GetBoardLayers = %v; want the layers from build-1's parts", err)
	}
	if built, _ := next.tallies(); built["parse"] != 0 {
		t.Errorf("build-2's serve role parsed the board %d times; want the catalog read from the parts build-1 made", built["parse"])
	}

	stale := start(roleServe, "build-3", func(m service.ManifestStore) service.ManifestStore { return staleInputs{m} })
	snap, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, stale.url).Ingest(ctx, &webapi.IngestRequest{Snapshot: gateway, ReadBoard: true})
	if err == nil {
		_, err = webapiconnect.NewDesignViewServiceClient(http.DefaultClient, stale.url).GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()})
	}
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("a serve role whose manifest was made from an older design = %v; want FAILED_PRECONDITION, not that manifest's catalog", err)
	}
}

// A serve process given --ingest-url passes each write and webhook on to the ingest role, so a route
// that sends every path to the serve pods still lands writes, as a platform's own chart does (agni
// issue 2372). Without --ingest-url a write is still refused.
func TestTheServeRoleProxiesWritesToTheIngestURL(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	start := func(role, ingestURL string, hookSecret []byte) *answersServer {
		return serveAnswers(t, viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: "test-1",
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role, ingestURL: ingestURL, webhookSecret: hookSecret,
		})
	}
	ingest := start(roleIngest, "", []byte("hook-secret"))
	serve := start(roleServe, ingest.url, nil)

	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, serve.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}}); err != nil {
		t.Fatalf("UploadBlobs through the serve role = %v; want it passed on to ingest", err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, serve.url)
	if _, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}}); err != nil {
		t.Fatalf("CreateDesign through the serve role = %v; want it passed on to ingest", err)
	}
	sum := sha256.Sum256(b)
	resp, err := designs.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	op, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, serve.url).WaitOperation(ctx, &webapi.WaitOperationRequest{Name: resp.GetOperation(), TimeoutMs: 30_000})
	if err != nil || op.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Fatalf("the preparation of a write sent through the serve role = %v, %v; want ingest's, done", op, err)
	}
	serve.openBoard(t, &webapi.Snapshot{Design: "designs/gateway"})

	hook, err := http.Post(serve.url+"/hooks/github", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	hook.Body.Close()
	if hook.StatusCode != http.StatusUnauthorized {
		t.Errorf("an unsigned webhook to the serve role answered %d; want the ingest role's handler, which refuses it with 401", hook.StatusCode)
	}

	plain := start(roleServe, "", nil)
	_, err = webapiconnect.NewDesignServiceClient(http.DefaultClient, plain.url).CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "other", Design: &webapi.Design{Title: "Other"}})
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("CreateDesign on a serve role with no --ingest-url = %v; want FAILED_PRECONDITION", err)
	}
}

// hiddenManifests hands out no manifest until shown, as a serve pod sees a store whose designs a new
// build's ingest hasn't prepared yet.
type hiddenManifests struct {
	service.ManifestStore
	shown *atomic.Bool
}

func (h hiddenManifests) Get(ctx context.Context, design string) (*webapi.PartsManifest, string, error) {
	if !h.shown.Load() {
		return nil, "", nil
	}
	return h.ManifestStore.Get(ctx, design)
}

// A serve pod stays unready until every stored design is prepared for this build, so a rolling
// upgrade keeps the old pods serving meanwhile (agni issue 2373). A design with no files has nothing
// to prepare. --ready-wait bounds the wait, and 0 turns it off.
func TestTheServeRoleIsReadyOnceItsBuildsPartsExist(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	opts := func(role string) viewerOpts {
		return viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: "test-1",
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role, readyEvery: 20 * time.Millisecond,
		}
	}
	ingest := serveAnswers(t, opts(roleIngest))
	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, ingest.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}}); err != nil {
		t.Fatal(err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, ingest.url)
	for _, id := range []string{"gateway", "empty"} {
		if _, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: id, Design: &webapi.Design{Title: id}}); err != nil {
			t.Fatal(err)
		}
	}
	sum := sha256.Sum256(b)
	resp, err := designs.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, ingest.url).WaitOperation(ctx, &webapi.WaitOperationRequest{Name: resp.GetOperation(), TimeoutMs: 30_000}); err != nil {
		t.Fatal(err)
	}

	shown := &atomic.Bool{}
	o := opts(roleServe)
	o.readyWait = time.Hour
	o.wrapManifests = func(m service.ManifestStore) service.ManifestStore { return hiddenManifests{m, shown} }
	serve := serveAnswers(t, o)
	time.Sleep(100 * time.Millisecond)
	if code, body := readyz(t, serve.url); code != http.StatusServiceUnavailable || !strings.Contains(body, "1 of 2 designs") {
		t.Errorf("/readyz before gateway's parts exist = %d %q; want 503 counting 1 of 2 designs not prepared", code, body)
	}
	shown.Store(true)
	deadline := time.Now().Add(5 * time.Second)
	for code, _ := readyz(t, serve.url); code != http.StatusOK; code, _ = readyz(t, serve.url) {
		if time.Now().After(deadline) {
			t.Fatalf("/readyz after gateway's parts exist = %d; want 200", code)
		}
		time.Sleep(20 * time.Millisecond)
	}

	for _, wait := range []time.Duration{50 * time.Millisecond, 0} {
		o := opts(roleServe)
		o.readyWait = wait
		o.wrapManifests = func(m service.ManifestStore) service.ManifestStore { return hiddenManifests{m, &atomic.Bool{}} }
		s := serveAnswers(t, o)
		time.Sleep(200 * time.Millisecond)
		if code, body := readyz(t, s.url); code != http.StatusOK {
			t.Errorf("/readyz with --ready-wait %s past, gateway unprepared = %d %q; want 200", wait, code, body)
		}
	}
}

// Two serve replicas over one store answer one viewer, and a route with no design affinity sends its
// catalog to one and its layers and keys to the other. The second finds the snapshot the key came
// from in the store, so the viewer needs no affinity to open the board (agni issue 2382).
func TestAnyServeReplicaAnswersABoardKeyAnotherHandedOut(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	start := func(role string) *answersServer {
		return serveAnswers(t, viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: "test-1",
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role,
		})
	}
	ingest := start(roleIngest)
	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, ingest.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}}); err != nil {
		t.Fatal(err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, ingest.url)
	if _, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}}); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	resp, err := designs.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, ingest.url).WaitOperation(ctx, &webapi.WaitOperationRequest{Name: resp.GetOperation(), TimeoutMs: 30_000}); err != nil {
		t.Fatal(err)
	}

	a, b2 := start(roleServe), start(roleServe)
	snap, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, a.url).Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: "designs/gateway"}, ReadBoard: true})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, a.url).GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()})
	if err != nil {
		t.Fatal(err)
	}
	view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, b2.url)
	layers, err := view.GetBoardLayers(ctx, &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{"F.Cu"}})
	if err != nil || len(layers.GetLayerSheets()) == 0 {
		t.Errorf("the second replica's GetBoardLayers for the first's geometry key = %v; want the layers", err)
	}
	if _, err := view.GetBoardKeys(ctx, &webapi.GetBoardKeysRequest{KeysKey: cat.GetKeysKey(), Layers: []string{"F.Cu"}}); err != nil {
		t.Errorf("the second replica's GetBoardKeys for the first's keys key = %v; want the keys", err)
	}
}

// Imagine a team pushes a board into a project, and then attaches a rule set to the project, as
// deploy/team's seed does (agni issue 2476). Ingest prepared the board before the rule set was
// attached. A rule set says what to check for and leaves the board's parts as they were, so the serve
// role still opens the board from the parts ingest made.
func TestAttachingARuleSetToAProjectKeepsItsPreparedBoardServed(t *testing.T) {
	ctx := context.Background()
	lab := preparedInProject(t)
	sets := webapiconnect.NewRuleSetServiceClient(http.DefaultClient, lab.ingest.url)
	strict := &webapi.RuleSet{Config: &webapi.RuleSetConfig{NamingNamespace: "strict", NamingRules: []*configpb.NamingRule{{Name: "can-first", Severity: "warning", Why: "a test convention", Allow: []string{"^CAN"}}}}}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "strict", RuleSet: strict}); err != nil {
		t.Fatal(err)
	}
	lab.attach(t, "rulesets/strict")
	lab.checkFinds(t, "strict/can-first")
	lab.serve.openBoard(t, &webapi.Snapshot{Design: "designs/gateway"})
	if built, _ := lab.serve.tallies(); built["parse"] != 0 {
		t.Errorf("the serve role parsed the board %d times; want it read from the parts ingest made", built["parse"])
	}
}

// A rule set's datasheet services set the classes a board's bodies carry, so attaching one that
// names a service changes the board's parts (agni issues 2476, 2523). Ingest hears the project change
// and prepares the design again, and the serve role then checks it under the rule set. Attaching a
// rule set with no datasheets queues nothing.
func TestIngestPreparesADesignAgainWhenItsProjectGainsARuleSetWithDatasheets(t *testing.T) {
	ctx := context.Background()
	lab := preparedInProject(t)
	before := lab.operations(t)
	if len(before) == 0 {
		t.Fatal("the design has no operation after its write; want the one that prepared it")
	}
	sets := webapiconnect.NewRuleSetServiceClient(http.DefaultClient, lab.ingest.url)
	strict := &webapi.RuleSet{Config: &webapi.RuleSetConfig{NamingNamespace: "strict", NamingRules: []*configpb.NamingRule{{Name: "can-first", Severity: "warning", Why: "a test convention", Allow: []string{"^CAN"}}}}}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "strict", RuleSet: strict}); err != nil {
		t.Fatal(err)
	}
	lab.attach(t, "rulesets/strict")
	time.Sleep(3 * recheckQuiet)
	if got := lab.operations(t); len(got) != len(before) {
		t.Errorf("after attaching a rule set with no datasheets the design has %d operations; want %d, nothing queued", len(got), len(before))
	}

	project := tutorialProject(t)
	pushProject(t, lab.ingest.url, project)
	url, stop, err := datasheets.Start(ctx, os.Getenv(datasheets.EnvAgnids), filepath.Join(project, "params"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stop() })
	sheets := &webapi.RuleSet{Config: &webapi.RuleSetConfig{DatasheetUris: []string{url}}}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "sheets", RuleSet: sheets}); err != nil {
		t.Fatal(err)
	}
	lab.attach(t, "rulesets/sheets", "rulesets/strict", "rulesets/gateway")
	deadline := time.Now().Add(30 * time.Second)
	for {
		ops := lab.operations(t)
		if len(ops) > len(before) && ops[0].GetState() == webapi.OperationState_OPERATION_STATE_DONE {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("after attaching a rule set with datasheets the design's operations are %v; want a new one, done", ops)
		}
		time.Sleep(50 * time.Millisecond)
	}
	lab.checkFinds(t, "gateway/")
}

// lab is a board ingest has prepared in projects/lab, as series/dv0's first revision, with an
// ingest and a serve role over one store.
type lab struct {
	ingest, serve *answersServer
	project       string
}

func preparedInProject(t *testing.T) *lab {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	start := func(role string) *answersServer {
		return serveAnswers(t, viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: "test-1",
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role,
		})
	}
	l := &lab{ingest: start(roleIngest), serve: start(roleServe)}
	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	projects := webapiconnect.NewProjectServiceClient(http.DefaultClient, l.ingest.url)
	p, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{ProjectId: "lab", Project: &webapi.Project{Title: "Lab"}})
	if err != nil {
		t.Fatal(err)
	}
	l.project = p.GetName()
	s, err := projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{SeriesId: "dv0", Series: &webapi.Series{Title: "DV0", Project: p.GetName()}})
	if err != nil {
		t.Fatal(err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, l.ingest.url)
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, l.ingest.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}}); err != nil {
		t.Fatal(err)
	}
	if _, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway", Series: s.GetName()}}); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	resp, err := designs.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	ops := webapiconnect.NewOperationServiceClient(http.DefaultClient, l.ingest.url)
	if op, err := ops.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: resp.GetOperation(), TimeoutMs: 30_000}); err != nil || op.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Fatalf("WaitOperation(%q) = %v, %v; want the board prepared", resp.GetOperation(), op, err)
	}
	return l
}

// attach makes sets the project's default rule sets.
func (l *lab) attach(t *testing.T, sets ...string) {
	t.Helper()
	projects := webapiconnect.NewProjectServiceClient(http.DefaultClient, l.ingest.url)
	if _, err := projects.UpdateProject(context.Background(), &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: l.project, DefaultRuleSets: sets}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_rule_sets"}}}); err != nil {
		t.Fatal(err)
	}
}

// operations are designs/gateway's operations, newest first.
func (l *lab) operations(t *testing.T) []*webapi.Operation {
	t.Helper()
	resp, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, l.ingest.url).ListOperations(context.Background(), &webapi.ListOperationsRequest{Filter: `design = "designs/gateway"`})
	if err != nil {
		t.Fatal(err)
	}
	return resp.GetOperations()
}

// checkFinds checks designs/gateway on the serve role and wants a finding whose rule starts with
// rule.
func (l *lab) checkFinds(t *testing.T, rule string) {
	t.Helper()
	ctx := context.Background()
	snap, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, l.serve.url).Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: "designs/gateway"}, ReadBoard: true})
	if err != nil {
		t.Fatal(err)
	}
	check, err := webapiconnect.NewCheckServiceClient(http.DefaultClient, l.serve.url).CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap.GetName()})
	if err != nil {
		t.Fatalf("a check of the prepared board on the serve role = %v; want it answered", err)
	}
	if !slices.ContainsFunc(check.GetFindings(), func(f *checkspb.Finding) bool { return strings.HasPrefix(f.GetRule(), rule) }) {
		t.Errorf("the check's %d findings hold none from %s; want the project's rule set applied", len(check.GetFindings()), rule)
	}
}

// hasPartsUnprepared says whether ce carries a PartsUnprepared detail for snapshot's producer parts.
func hasPartsUnprepared(ce *connect.Error, snapshot, producer string) bool {
	for _, d := range ce.Details() {
		v, err := d.Value()
		if pu, ok := v.(*webapi.PartsUnprepared); err == nil && ok && pu.GetSnapshot() == snapshot && pu.GetProducer() == producer {
			return true
		}
	}
	return false
}

// A serve replica refuses a board nobody prepared with a PartsUnprepared detail. With --ingest-url it
// lists prepare_on_demand and passes PrepareSnapshot on to ingest, whose operation ends DONE, and the
// serve replica then opens the board from the parts ingest made. Without --ingest-url it lists no
// such feature and refuses the call (agni issue 2628).
func TestAServeReplicaPreparesASnapshotThroughIngest(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	start := func(role, ingestURL string) *answersServer {
		return serveAnswers(t, viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: "test-1",
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role, ingestURL: ingestURL,
		})
	}
	ingest := start(roleIngest, "")
	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, ingest.url).UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{b}}); err != nil {
		t.Fatal(err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, ingest.url)
	if _, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}}); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	resp, err := designs.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, ingest.url).WaitOperation(ctx, &webapi.WaitOperationRequest{Name: resp.GetOperation(), TimeoutMs: 30_000}); err != nil {
		t.Fatal(err)
	}
	// With the answers store emptied while ingest runs on, nothing holds the board's parts, as for an
	// older revision ingest never prepared. A restarted ingest would prepare the design again.
	if err := os.RemoveAll(answersDir); err != nil {
		t.Fatal(err)
	}
	gateway := &webapi.Snapshot{Design: "designs/gateway"}
	features := func(s *answersServer) []string {
		info, err := webapiconnect.NewServerServiceClient(http.DefaultClient, s.url).GetServerInfo(ctx, &webapi.GetServerInfoRequest{})
		if err != nil {
			t.Fatal(err)
		}
		return info.GetFeatures()
	}

	alone := start(roleServe, "")
	if slices.Contains(features(alone), "prepare_on_demand") {
		t.Errorf("a serve replica with no --ingest-url lists prepare_on_demand")
	}
	if _, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, alone.url).PrepareSnapshot(ctx, &webapi.PrepareSnapshotRequest{Snapshot: gateway}); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("PrepareSnapshot on a serve replica with no --ingest-url = %v; want FAILED_PRECONDITION", err)
	}

	serve := start(roleServe, ingest.url)
	if !slices.Contains(features(serve), "prepare_on_demand") {
		t.Errorf("a serve replica with --ingest-url lists %v; want prepare_on_demand", features(serve))
	}
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, serve.url)
	snap, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: gateway, ReadBoard: true})
	if err != nil {
		t.Fatal(err)
	}
	_, err = webapiconnect.NewDesignViewServiceClient(http.DefaultClient, serve.url).GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()})
	var ce *connect.Error
	if !errors.As(err, &ce) || !hasPartsUnprepared(ce, snap.GetName(), "board") {
		t.Fatalf("the serve replica's board before preparing = %v; want a PartsUnprepared refusal", err)
	}

	op, err := snaps.PrepareSnapshot(ctx, &webapi.PrepareSnapshotRequest{Snapshot: gateway})
	if err != nil || op.GetKind() != "prepare-snapshot" {
		t.Fatalf("PrepareSnapshot through the serve replica = %v, %v; want ingest's prepare-snapshot operation", op, err)
	}
	done, err := webapiconnect.NewOperationServiceClient(http.DefaultClient, serve.url).WaitOperation(ctx, &webapi.WaitOperationRequest{Name: op.GetName(), TimeoutMs: 30_000})
	if err != nil || done.GetState() != webapi.OperationState_OPERATION_STATE_DONE {
		t.Fatalf("the serve replica's WaitOperation(%s) = %v, %v; want DONE", op.GetName(), done, err)
	}
	serve.openBoard(t, gateway)
	if built, _ := serve.tallies(); built["parse"] != 0 {
		t.Errorf("the serve replica parsed the board %d times; want it read from the parts ingest made", built["parse"])
	}
}
