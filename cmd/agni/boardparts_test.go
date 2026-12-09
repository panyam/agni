package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A served board lists its parts with GetBoardParts, and each part fetches at /parts/{key} as the
// bytes its key hashes, decoding to the chunk GetBoardLayers answers (agni issue 2196). The answer is
// immutable under its key, so a second fetch naming the ETag gets 304.
func TestAServedBoardsPartsFetchByKey(t *testing.T) {
	s := serveAnswers(t, viewerOpts{extraMounts: tutorialMount(t)})
	ctx := context.Background()
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
	view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
	snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://tut/boards/gateway"}, ReadBoard: true}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := view.GetBoardParts(ctx, connect.NewRequest(&webapi.GetBoardPartsRequest{Snapshot: snap.Msg.GetName()}))
	if err != nil {
		t.Fatal(err)
	}
	cat := resp.Msg.GetCatalog()
	if len(cat.GetLayers()) < 4 {
		t.Fatalf("the gateway's catalog lists %d layers, want its copper, silk and more", len(cat.GetLayers()))
	}
	get := func(key string, header http.Header) *http.Response {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, s.url+"/parts/"+key, nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range header {
			req.Header[k] = v
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.Body.Close() })
		return r
	}

	fetched := 0
	for _, lp := range cat.GetLayers() {
		ref := lp.GetGeometry()
		if ref == nil {
			continue
		}
		r := get(ref.GetHash(), nil)
		if r.StatusCode != http.StatusOK {
			t.Fatalf("GET part %s: %s", ref.GetHash(), r.Status)
		}
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		if "sha256:"+hex.EncodeToString(sum[:]) != ref.GetHash() || int64(len(b)) != ref.GetSize() || r.Header.Get("Content-Length") != strconv.FormatInt(ref.GetSize(), 10) {
			t.Errorf("%s: %d bytes hashing to %x, Content-Length %s; want %d bytes hashing to its key", lp.GetLayer(), len(b), sum, r.Header.Get("Content-Length"), ref.GetSize())
		}
		if !strings.Contains(r.Header.Get("Cache-Control"), "immutable") || r.Header.Get("ETag") != `"`+ref.GetHash()+`"` {
			t.Errorf("%s: Cache-Control %q, ETag %q; want immutable under its key", lp.GetLayer(), r.Header.Get("Cache-Control"), r.Header.Get("ETag"))
		}
		var got geom.PackedSheet
		if err := proto.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		layers, err := view.GetBoardLayers(ctx, connect.NewRequest(&webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{lp.GetLayer()}}))
		if err != nil {
			t.Fatal(err)
		}
		if len(layers.Msg.GetLayerSheets()) != 1 || !proto.Equal(&got, layers.Msg.GetLayerSheets()[0]) {
			t.Errorf("%s: the fetched part differs from GetBoardLayers' chunk", lp.GetLayer())
		}
		if again := get(ref.GetHash(), http.Header{"If-None-Match": {r.Header.Get("ETag")}}); again.StatusCode != http.StatusNotModified {
			t.Errorf("%s: a fetch naming its ETag = %s, want 304", lp.GetLayer(), again.Status)
		}
		fetched++
	}
	if fetched < 4 {
		t.Errorf("fetched %d geometry parts, want one per drawn layer", fetched)
	}
	for key, want := range map[string]int{
		"sha256:" + strings.Repeat("ab", 32): http.StatusNotFound,
		"not-a-key":                          http.StatusBadRequest,
		"sha256:" + strings.Repeat("AB", 32): http.StatusBadRequest,
		strings.Repeat("ab", 32):             http.StatusBadRequest,
	} {
		if r := get(key, nil); r.StatusCode != want {
			t.Errorf("GET /parts/%s = %s, want %d", key, r.Status, want)
		}
	}
}
