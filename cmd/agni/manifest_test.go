package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/service"
)

// A design written to --store with wait_prepared is made into parts before the write answers, and
// its manifest names a done catalog for the board and for the sheets (agni issue 2240). Writing the
// same files again makes nothing. Changing the board alone makes the board's parts again and leaves
// the sheets' as they were.
func TestAWrittenDesignIsMadeIntoPartsOnce(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		parts: true,
	})
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	fileOf := func(name string, b []byte) *webapi.SnapshotFile {
		if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{b}})); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		return &webapi.SnapshotFile{Path: name, Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	schematic, board := read("gateway.kicad_sch"), read("gateway.kicad_pcb")
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	write := func(board []byte) {
		t.Helper()
		if _, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", WaitPrepared: true, Requests: []*webapi.UpdateArtifactRequest{
			{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/schematic", Files: []*webapi.SnapshotFile{fileOf("gateway.kicad_sch", schematic)}}, AllowMissing: true},
			{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{fileOf("gateway.kicad_pcb", board)}}, AllowMissing: true},
		}})); err != nil {
			t.Fatal(err)
		}
	}
	manifest := func() map[string]*webapi.PartsEntry {
		t.Helper()
		m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]*webapi.PartsEntry{}
		for _, e := range m.Msg.GetEntries() {
			out[e.GetProducer()] = e
		}
		return out
	}

	write(board)
	first := manifest()
	for _, p := range []string{"board", "sheets"} {
		e := first[p]
		if e.GetState() != webapi.PartsState_PARTS_STATE_DONE || e.GetCatalog() == nil || e.GetParts() == 0 || e.GetBuilding() != nil {
			t.Fatalf("when the write answered, the %s entry is %v, want a done catalog of parts", p, e)
		}
	}

	write(board)
	again := manifest()
	for _, p := range []string{"board", "sheets"} {
		if !again[p].GetBuilt().AsTime().Equal(first[p].GetBuilt().AsTime()) {
			t.Errorf("writing the same files built the %s parts again", p)
		}
	}

	write(append(append([]byte{}, board...), '\n'))
	moved := manifest()
	if moved["board"].GetInputs() == first["board"].GetInputs() || moved["board"].GetBuilt().AsTime().Equal(first["board"].GetBuilt().AsTime()) {
		t.Error("a new board file left the board's entry as it was, want it made again")
	}
	if moved["sheets"].GetInputs() != first["sheets"].GetInputs() || !moved["sheets"].GetBuilt().AsTime().Equal(first["sheets"].GetBuilt().AsTime()) {
		t.Error("a new board file made the sheets' parts again, want them left as they were")
	}
}

// A design's parts are a resource (agni issue 2265). ListParts names every part the manifest's
// catalogs count, GetPart answers each by name, and raw_uri fetches bytes of the part's hash. A
// write that changes the board keeps every part's name, and moves the update time only of the
// parts whose bytes changed.
func TestADesignsPartsListAndKeepTheirNames(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		parts: true,
	})
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	fileOf := func(name string, b []byte) *webapi.SnapshotFile {
		if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{b}})); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		return &webapi.SnapshotFile{Path: name, Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	schematic, board := read("gateway.kicad_sch"), read("gateway.kicad_pcb")
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	write := func(board []byte) {
		t.Helper()
		if _, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", WaitPrepared: true, Requests: []*webapi.UpdateArtifactRequest{
			{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/schematic", Files: []*webapi.SnapshotFile{fileOf("gateway.kicad_sch", schematic)}}, AllowMissing: true},
			{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{fileOf("gateway.kicad_pcb", board)}}, AllowMissing: true},
		}})); err != nil {
			t.Fatal(err)
		}
	}
	list := func() map[string]*webapi.Part {
		t.Helper()
		out := map[string]*webapi.Part{}
		token := ""
		for {
			resp, err := designs.ListParts(ctx, connect.NewRequest(&webapi.ListPartsRequest{Parent: "designs/gateway", PageSize: 7, PageToken: token}))
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range resp.Msg.GetParts() {
				out[p.GetProducer()+"|"+p.GetItem()] = p
			}
			if token = resp.Msg.GetNextPageToken(); token == "" {
				return out
			}
		}
	}

	write(board)
	m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
	if err != nil {
		t.Fatal(err)
	}
	counted := 0
	for _, e := range m.Msg.GetEntries() {
		counted += int(e.GetParts())
	}
	first := list()
	if counted == 0 || len(first) != counted {
		t.Fatalf("ListParts names %d parts over pages of 7; the manifest's catalogs count %d", len(first), counted)
	}
	geometry := first["board|F.Cu/geometry"]
	if geometry == nil {
		t.Fatalf("no part for the board's F.Cu geometry among %d", len(first))
	}
	got, err := designs.GetPart(ctx, connect.NewRequest(&webapi.GetPartRequest{Name: geometry.GetName()}))
	if err != nil {
		t.Fatal(err)
	}
	if got.Msg.GetEtag() != geometry.GetRef().GetHash() || got.Msg.GetName() != geometry.GetName() {
		t.Errorf("GetPart = %v; want the part ListParts named", got.Msg)
	}
	resp, err := http.Get(srv.url + geometry.GetRawUri())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	sum := sha256.Sum256(b)
	if resp.StatusCode != http.StatusOK || "sha256:"+hex.EncodeToString(sum[:]) != geometry.GetRef().GetHash() {
		t.Errorf("raw_uri %s answered %d with %d bytes; want the bytes of %s", geometry.GetRawUri(), resp.StatusCode, len(b), geometry.GetRef().GetHash())
	}
	// The part's name redirects to its bytes, and the redirect is not kept, since the name stays as
	// its bytes change.
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	rawURL := srv.url + "/" + geometry.GetName() + "/raw"
	r, err := noFollow.Get(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusFound || r.Header.Get("Location") != geometry.GetRawUri() || r.Header.Get("Cache-Control") != "no-cache" {
		t.Errorf("GET %s = %d to %q, Cache-Control %q; want 302 to %q, no-cache", rawURL, r.StatusCode, r.Header.Get("Location"), r.Header.Get("Cache-Control"), geometry.GetRawUri())
	}
	followed, err := http.Get(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	fb, _ := io.ReadAll(followed.Body)
	followed.Body.Close()
	if fsum := sha256.Sum256(fb); "sha256:"+hex.EncodeToString(fsum[:]) != geometry.GetRef().GetHash() {
		t.Errorf("following %s gave %d bytes of another hash", rawURL, len(fb))
	}
	if r, err := noFollow.Get(srv.url + "/designs/gateway/parts/nosuchpart/raw"); err != nil || r.StatusCode != http.StatusNotFound {
		t.Errorf("the raw link of a part the design lacks = %v, %v; want 404", r, err)
	}
	if _, err := designs.GetPart(ctx, connect.NewRequest(&webapi.GetPartRequest{Name: "designs/gateway/parts/nosuchpart"})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("GetPart of a part the design lacks = %v; want NOT_FOUND", err)
	}

	write(append(append([]byte{}, board...), '\n'))
	rebuilt, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range rebuilt.Msg.GetEntries() {
		for _, f := range m.Msg.GetEntries() {
			if e.GetProducer() == "board" && f.GetProducer() == "board" && e.GetBuilt().AsTime().Equal(f.GetBuilt().AsTime()) {
				t.Fatal("the new board file built no new board parts, so the names below were not checked across a build")
			}
		}
	}
	again := list()
	changed := 0
	for k, p := range first {
		q := again[k]
		if q == nil || q.GetName() != p.GetName() || !q.GetCreateTime().AsTime().Equal(p.GetCreateTime().AsTime()) {
			t.Errorf("after a new board file, %s is %v; want its name %s and create time", k, q, p.GetName())
			continue
		}
		if q.GetEtag() != p.GetEtag() {
			changed++
		} else if !q.GetUpdateTime().AsTime().Equal(p.GetUpdateTime().AsTime()) {
			t.Errorf("%s kept its bytes and moved its update time", k)
		}
	}
	t.Logf("a trailing newline in the board changed %d of %d parts", changed, len(first))
}

// racingManifests stands in for another server preparing the same design: just before this
// server's first write of a design's manifest, it writes one of its own.
type racingManifests struct {
	service.ManifestStore
	raced atomic.Bool
}

func (r *racingManifests) Put(ctx context.Context, design string, m *webapi.PartsManifest, version string) (string, error) {
	if r.raced.CompareAndSwap(false, true) {
		other := &webapi.PartsManifest{Name: m.GetName(), Generation: 99}
		if _, err := r.ManifestStore.Put(ctx, design, other, version); err != nil {
			return "", err
		}
	}
	return r.ManifestStore.Put(ctx, design, m, version)
}

// Two servers preparing one design both read its manifest, and only the first write lands (agni
// issue 2265). The second finds the manifest moved, leaves the design to the first, and its write
// still answers, since the design's files are stored. Here the other server writes first, so this
// one's first manifest never lands, and anything written after builds on the other's.
func TestAPrepareLeavesADesignToAServerThatWroteItsManifestFirst(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	race := &racingManifests{}
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		answers: openAnswers(t, filepath.Join(root, "answers")), answersVersion: "test-1",
		parts: true, partsURL: "file:///" + filepath.ToSlash(filepath.Join(root, "answers")),
		wrapManifests: func(m service.ManifestStore) service.ManifestStore {
			race.ManifestStore = m
			return race
		},
	})
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{b}})); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	if _, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", WaitPrepared: true, Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}}}, AllowMissing: true},
	}})); err != nil {
		t.Fatalf("the write answered %v; a prepare that lost its manifest's race still stores the design", err)
	}
	if !race.raced.Load() {
		t.Fatal("the server never wrote a manifest, so nothing raced")
	}
	m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
	if err != nil {
		t.Fatal(err)
	}
	// Every write after the other server's lands on its version, so the generation counts on from
	// 99. A store that fires the design's change again may prepare it once more, on top of 99. A write
	// on the version this server first read would start again from where it left off, below 99.
	if m.Msg.GetGeneration() < 99 {
		t.Errorf("the manifest is at generation %d; want 99 or later, counted on from the other server's write", m.Msg.GetGeneration())
	}
}

// A write that starts preparation names its operation, which ends DONE with every producer
// finished and the manifest generation it left. The design's manifest names it, ListOperations finds
// it by design, and the next write starts another (agni issue 2318).
func TestAWritesPreparationIsAnOperation(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		parts: true,
	})
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	operations := webapiconnect.NewOperationServiceClient(http.DefaultClient, srv.url)
	b, err := os.ReadFile("../../examples/tutorial-project/boards/gateway/gateway.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	write := func(board []byte) string {
		t.Helper()
		if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{board}})); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(board)
		resp, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", WaitPrepared: true, Requests: []*webapi.UpdateArtifactRequest{
			{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{{Path: "gateway.kicad_pcb", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(board))}}}, AllowMissing: true},
		}}))
		if err != nil {
			t.Fatal(err)
		}
		return resp.Msg.GetOperation()
	}
	first := write(b)
	if first == "" {
		t.Fatal("the write named no operation")
	}
	op, err := operations.WaitOperation(ctx, connect.NewRequest(&webapi.WaitOperationRequest{Name: first, TimeoutMs: 30_000}))
	if err != nil {
		t.Fatal(err)
	}
	o := op.Msg
	if o.GetState() != webapi.OperationState_OPERATION_STATE_DONE || o.GetDesign() != "designs/gateway" || o.GetProducers() == 0 || o.GetProducersDone() != o.GetProducers() || o.GetGeneration() == 0 || o.GetDoneTime() == nil {
		t.Errorf("the write's operation = %v; want DONE on designs/gateway, every producer finished, a generation and a done time", o)
	}
	m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
	if err != nil {
		t.Fatal(err)
	}
	if m.Msg.GetOperation() != first || m.Msg.GetGeneration() != o.GetGeneration() {
		t.Errorf("the manifest names %q at generation %d; want %s at %d", m.Msg.GetOperation(), m.Msg.GetGeneration(), first, o.GetGeneration())
	}
	second := write(append(append([]byte{}, b...), '\n'))
	if second == "" || second == first {
		t.Errorf("a second write named %q; want an operation of its own, not %s", second, first)
	}
	list, err := operations.ListOperations(ctx, connect.NewRequest(&webapi.ListOperationsRequest{Filter: `design = "designs/gateway"`}))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, op := range list.Msg.GetOperations() {
		names = append(names, op.GetName())
	}
	if len(names) != 2 || names[0] != second || names[1] != first {
		t.Errorf("designs/gateway's operations = %v; want the second write's, then the first's", names)
	}
	out, err := runAgni(t, "operations", "list", "--design", "gateway", "--remote", srv.url)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, first+" designs/gateway done") || !strings.Contains(out, second+" designs/gateway") {
		t.Errorf("agni operations list printed %q; want each write's operation, the first done", out)
	}
	if out, err := runAgni(t, "operations", "wait", second, "--remote", srv.url); err != nil || !strings.Contains(out, second+" designs/gateway done") {
		t.Errorf("agni operations wait = %q, %v; want the second write's operation done", out, err)
	}
}
