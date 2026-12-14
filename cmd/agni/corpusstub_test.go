package main

import (
	"connectrpc.com/connect"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
)

// corpusStub is a PartSpecService a test publishes to, as a person publishes in the workbench. Each
// publish moves the generation.
type corpusStub struct {
	mu    sync.Mutex
	gen   uint64
	specs map[string]*parampb.PartSpec
	URL   string
}

var _ param.Fetcher = (*corpusStub)(nil)

func newCorpusStub(t *testing.T, specs ...*parampb.PartSpec) *corpusStub {
	t.Helper()
	c := &corpusStub{gen: 1, specs: map[string]*parampb.PartSpec{}}
	for _, s := range specs {
		c.specs[param.MPNKey(s.GetMpn())] = s
	}
	mux := http.NewServeMux()
	mux.Handle(paramconnect.NewPartSpecServiceHandler(service.NewPartSpecService(c), server.CodedErrors()))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c.URL = srv.URL
	return c
}

// publish puts spec in the corpus and moves the generation.
func (c *corpusStub) publish(spec *parampb.PartSpec) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.specs[param.MPNKey(spec.GetMpn())] = spec
	c.gen++
}

func (c *corpusStub) BatchGet(_ context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []*parampb.PartSpec
	for _, m := range mpns {
		if s := c.specs[param.MPNKey(m)]; s != nil {
			out = append(out, s)
		}
	}
	return out, c.gen, nil
}

func (c *corpusStub) Generation(context.Context) (uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gen, nil
}

// boardLayer is what GetBoardCatalog and GetBoardKeys answer for one design: its geometry key, its
// keys key, and the class of each stack body.
type boardLayer struct {
	geometry, keys string
	classes        []string
}

// boardLayerOf reads designs/<id>'s board catalog and its stack's keys from the server at url.
func boardLayerOf(t *testing.T, url, id string) boardLayer {
	t.Helper()
	ctx := context.Background()
	snap, err := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, url).Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: "designs/" + id}, ReadBoard: true})
	if err != nil {
		t.Fatal(err)
	}
	view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, url)
	// The class layer can be made again between the two reads, after a publish, and the keys key the
	// catalog named then answers FailedPrecondition. A client reads the catalog again, and so does this.
	var cat *webapi.GetBoardCatalogResponse
	var keys *webapi.GetBoardKeysResponse
	for attempt := 1; ; attempt++ {
		cat, err = view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()})
		if err != nil {
			t.Fatalf("GetBoardCatalog: %v", err)
		}
		keys, err = view.GetBoardKeys(ctx, &webapi.GetBoardKeysRequest{KeysKey: cat.GetKeysKey(), Stack: true})
		if err == nil {
			break
		}
		if connect.CodeOf(err) != connect.CodeFailedPrecondition || attempt == 3 {
			t.Fatalf("GetBoardKeys, read %d: %v", attempt, err)
		}
	}
	out := boardLayer{geometry: cat.GetGeometryKey(), keys: cat.GetKeysKey()}
	for _, b := range keys.GetStackKeys().GetBodies() {
		out.classes = append(out.classes, b.GetPartClass())
	}
	return out
}

// pushGateway pushes the tutorial's gateway board to url as designs/<id>, with no project, and
// waits for it to be prepared.
func pushGateway(t *testing.T, url, id string) {
	t.Helper()
	gw := filepath.Join(tutorialProject(t), "boards", "gw")
	// The board states no stackup, and a board's stack, which holds each part's body, needs one.
	pcb := filepath.Join(gw, "gateway.kicad_pcb")
	b, err := os.ReadFile(pcb)
	if err != nil {
		t.Fatal(err)
	}
	stackup := "\t(setup (stackup (layer \"F.Cu\" (type \"copper\") (thickness 0.035)) (layer \"dielectric 1\" (type \"core\") (thickness 1.51) (material \"FR4\")) (layer \"B.Cu\" (type \"copper\") (thickness 0.035))))\n"
	i := strings.Index(string(b), "\t(footprint ")
	if i < 0 {
		t.Fatalf("%s has no footprint to put a stackup before", pcb)
	}
	if err := os.WriteFile(pcb, []byte(string(b[:i])+stackup+string(b[i:])), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := runDesigns(t, url, "push", gw, "--id", id, "--no-project", "--yes"); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
}

func count(xs []string, x string) int {
	n := 0
	for _, s := range xs {
		if s == x {
			n++
		}
	}
	return n
}
