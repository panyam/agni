package wasmengine

import (
	"context"
	"errors"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestAppBaseIsEverythingBeforeTheStaticFolder(t *testing.T) {
	for in, want := range map[string]string{
		"http://127.0.0.1:8080/static/agni-worker.js":             "http://127.0.0.1:8080/",
		"https://example.org/agni/demo/static/agni-worker.js":     "https://example.org/agni/demo/",
		"https://example.org/agni/static/x/static/agni-worker.js": "https://example.org/agni/static/x/",
		"blob:https://example.org/1234":                           "",
	} {
		if got := AppBase(in); got != want {
			t.Errorf("AppBase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSpecsPathEscapesEachSegment(t *testing.T) {
	if got := SpecsPath(mounts.URI{Mount: "tut", Path: "lib/my params"}); got != "specs/tut/lib/my%20params.json" {
		t.Errorf("SpecsPath = %q", got)
	}
}

// TestAFolderTheHostHasNoSnapshotOfIsLeftOutAndNoted covers a dropped zip, whose folder no host
// serves, and a service URL on a host with no relay. Both are left out by name, and neither fails
// the run.
func TestAFolderTheHostHasNoSnapshotOfIsLeftOutAndNoted(t *testing.T) {
	open := snapshotDatasheets(func(context.Context, mounts.URI) ([]byte, error) { return nil, ErrNoSpecs }, nil)
	var noted []string
	p, err := open(context.Background(), "projects/p", []string{"mount://local/drop/params", "https://ds.example.org"}, func(u string) { noted = append(noted, u) })
	if err != nil || p != nil {
		t.Fatalf("got %v, %v; want no provider and no error", p, err)
	}
	if len(noted) != 2 {
		t.Errorf("noted %v, want both sources", noted)
	}

	broken := snapshotDatasheets(func(context.Context, mounts.URI) ([]byte, error) { return nil, errors.New("offline") }, nil)
	if _, err := broken(context.Background(), "projects/p", []string{"mount://tut/params"}, func(string) {}); err == nil {
		t.Error("a snapshot the host failed to serve was taken as no datasheets, which reads as a clean design (C24)")
	}
}

// TestAServiceURLReadsAsTheSnapshotTheHostRelays covers a project naming its datasheets by URL (agni
// issue 2684). The page asks its host to relay the service for that project, and reads the answer as
// the run's corpus.
func TestAServiceURLReadsAsTheSnapshotTheHostRelays(t *testing.T) {
	const svc = "https://ds.example.org"
	snap, err := protojson.Marshal(&parampb.ListPartSpecsResponse{Generation: 7, Specs: []*parampb.PartSpec{{Mpn: "ACME-LDO-1V8"}}})
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	relay := func(_ context.Context, path string) ([]byte, error) {
		asked = append(asked, path)
		return snap, nil
	}
	open := snapshotDatasheets(nil, relay)
	var noted []string
	note := func(u string) { noted = append(noted, u) }

	p, err := open(context.Background(), "projects/gateway", []string{svc}, note)
	if err != nil || p == nil {
		t.Fatalf("got %v, %v; want the relayed corpus", p, err)
	}
	if len(noted) != 0 {
		t.Errorf("noted %v as left out, though the host relayed it", noted)
	}
	if len(asked) != 1 || asked[0] != SpecsRelayPath("projects/gateway", svc) {
		t.Errorf("asked the relay %q, want one ask for the project and the URL", asked)
	}
	if got := p.Lookup("ACME-LDO-1V8"); got.GetMpn() != "ACME-LDO-1V8" {
		t.Errorf("Lookup ACME-LDO-1V8 = %v, want the relayed part", got)
	}

	// A design outside a project names its URL with no project for the host to check it against.
	asked = nil
	if p, err := open(context.Background(), "designs/loose", []string{svc}, note); err != nil || p != nil {
		t.Errorf("a design's own URL: got %v, %v; want it left out", p, err)
	}
	if len(asked) != 0 || len(noted) != 1 {
		t.Errorf("a design's own URL: asked %q and noted %q; want no ask and one note", asked, noted)
	}

	none := snapshotDatasheets(nil, func(context.Context, string) ([]byte, error) { return nil, ErrNoSpecs })
	noted = nil
	if p, err := none(context.Background(), "projects/gateway", []string{svc}, note); err != nil || p != nil || len(noted) != 1 {
		t.Errorf("a host with no relay: got %v, %v, noted %q; want the URL left out and noted", p, err, noted)
	}

	down := snapshotDatasheets(nil, func(context.Context, string) ([]byte, error) { return nil, errors.New("status 502") })
	if _, err := down(context.Background(), "projects/gateway", []string{svc}, note); err == nil {
		t.Error("a relay that failed was taken as no datasheets, which reads as a clean design (C24)")
	}
}

// TestADesignsOwnServiceURLReadsAsTheSnapshotTheHostRelays covers a design naming a datasheet URL in
// its own config (agni issue 2696). The run's config is the design's, so the page asks the host to
// relay the URL for the design's folder, in a project or in none.
func TestADesignsOwnServiceURLReadsAsTheSnapshotTheHostRelays(t *testing.T) {
	const svc = "https://ds.example.org"
	snap, err := protojson.Marshal(&parampb.ListPartSpecsResponse{Specs: []*parampb.PartSpec{{Mpn: "ACME-LDO-1V8"}}})
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	open := snapshotDatasheets(nil, func(_ context.Context, path string) ([]byte, error) {
		asked = append(asked, path)
		return snap, nil
	})
	for _, namespace := range []string{"projects/gateway", "designs/loose"} {
		asked = nil
		ctx := service.WithConfigDesign(context.Background(), &webapi.Design{Name: "designs/loose", Uri: "mount://tut/boards/loose"})
		var noted []string
		p, err := open(ctx, namespace, []string{svc}, func(u string) { noted = append(noted, u) })
		if err != nil || p == nil || len(noted) != 0 {
			t.Fatalf("%s: got %v, %v, noted %q; want the relayed corpus", namespace, p, err, noted)
		}
		if want := SpecsRelayDesignPath("mount://tut/boards/loose", svc); len(asked) != 1 || asked[0] != want {
			t.Errorf("%s: asked the relay %q, want one ask %q for the design's folder", namespace, asked, want)
		}
		if got := p.Lookup("ACME-LDO-1V8"); got.GetMpn() != "ACME-LDO-1V8" {
			t.Errorf("%s: Lookup ACME-LDO-1V8 = %v, want the relayed part", namespace, got)
		}
	}
}
