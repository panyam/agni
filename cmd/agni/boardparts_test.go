package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/andybalholm/brotli"
	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// boardKind asks GetParts for the board's catalog.
var boardKind = &webapi.GetPartsRequest_Board{Board: &webapi.BoardPartsKind{}}

// A served board lists its parts with GetParts, and each part fetches at /parts/{key}?t={token}
// as the bytes its key hashes, decoding to the chunk GetBoardLayers answers (agni issues 2196 and
// 2237). The answer is immutable under its key, so a second fetch naming the ETag gets 304. A browser
// that accepts brotli gets the copy the server wrote beside the part. A fetch with no token, or with
// another part's, is refused.
func TestAServedBoardsPartsFetchByKey(t *testing.T) {
	s := serveAnswers(t, viewerOpts{extraMounts: tutorialMount(t)})
	ctx := context.Background()
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
	view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
	snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://tut/boards/gateway"}, ReadBoard: true}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := view.GetParts(ctx, connect.NewRequest(&webapi.GetPartsRequest{Snapshot: snap.Msg.GetName(), Kind: boardKind}))
	if err != nil {
		t.Fatal(err)
	}
	cat := resp.Msg.GetBoard()
	if len(cat.GetLayers()) < 4 {
		t.Fatalf("the gateway's catalog lists %d layers, want its copper, silk and more", len(cat.GetLayers()))
	}
	tokens := resp.Msg.GetTokens()
	get := func(key, token string, header http.Header) *http.Response {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, s.url+"/parts/"+key+"?t="+token, nil)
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

	fetched, encoded := 0, 0
	for _, lp := range cat.GetLayers() {
		ref := lp.GetGeometry()
		if ref == nil {
			continue
		}
		r := get(ref.GetHash(), tokens[ref.GetHash()], nil)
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
		if again := get(ref.GetHash(), tokens[ref.GetHash()], http.Header{"If-None-Match": {r.Header.Get("ETag")}}); again.StatusCode != http.StatusNotModified {
			t.Errorf("%s: a fetch naming its ETag = %s, want 304", lp.GetLayer(), again.Status)
		}
		if len(ref.GetEncodings()) > 0 {
			br := get(ref.GetHash(), tokens[ref.GetHash()], http.Header{"Accept-Encoding": {"br"}})
			plain, err := io.ReadAll(brotli.NewReader(br.Body))
			if br.Header.Get("Content-Encoding") != "br" || err != nil || !bytes.Equal(plain, b) {
				t.Errorf("%s: a fetch that accepts br got Content-Encoding %q decoding to %d bytes (%v); want the br copy of its %d bytes", lp.GetLayer(), br.Header.Get("Content-Encoding"), len(plain), err, len(b))
			}
			encoded++
		}
		if r := get(ref.GetHash(), "", nil); r.StatusCode != http.StatusForbidden {
			t.Errorf("%s: a fetch with no token = %s, want 403", lp.GetLayer(), r.Status)
		}
		fetched++
	}
	if fetched < 4 || encoded == 0 {
		t.Errorf("fetched %d geometry parts, %d of them as br; want one per drawn layer, and some large enough for a br copy", fetched, encoded)
	}
	anyToken := tokens[cat.GetLayers()[0].GetGeometry().GetHash()]
	for key, want := range map[string]int{
		"sha256:" + strings.Repeat("ab", 32): http.StatusForbidden,
		"not-a-key":                          http.StatusBadRequest,
		"sha256:" + strings.Repeat("AB", 32): http.StatusBadRequest,
		strings.Repeat("ab", 32):             http.StatusBadRequest,
	} {
		if r := get(key, anyToken, nil); r.StatusCode != want {
			t.Errorf("GET /parts/%s with another part's token = %s, want %d", key, r.Status, want)
		}
	}
}

// A server serving from parts over --answers-store writes the board's parts and catalog beside its
// answers, and drops the packed board (agni issue 2237). A second server over the same store answers
// GetParts from the persisted catalog, and sends its parts from the folder, without packing the
// board or restoring the pack.
func TestASecondServerServesTheBoardsPartsWithoutPackingIt(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "answers")
	gateway := &webapi.Snapshot{Uri: "mount://tut/boards/gateway"}
	o := viewerOpts{extraMounts: tutorialMount(t), answers: openAnswers(t, dir), answersVersion: "test-1", parts: true, partsURL: "file:///" + filepath.ToSlash(dir)}
	ctx := context.Background()
	open := func(s *answersServer) *webapi.GetPartsResponse {
		t.Helper()
		snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
		view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
		snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: gateway, ReadBoard: true}))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := view.GetParts(ctx, connect.NewRequest(&webapi.GetPartsRequest{Snapshot: snap.Msg.GetName(), Kind: boardKind}))
		if err != nil {
			t.Fatal(err)
		}
		return resp.Msg
	}
	packed := []string{"packedboardread", "packedboardkeys", "packedboardrows"}

	first := serveAnswers(t, o)
	cat := open(first).GetBoard()
	for _, h := range first.cache.HeldByKind() {
		if slices.Contains(packed, h.Kind) {
			t.Errorf("the first server still holds %d %s entries once its parts are written; want the packed board dropped", h.Entries, h.Kind)
		}
	}
	first.stop()

	second := serveAnswers(t, o)
	resp := open(second)
	if !proto.Equal(resp.GetBoard(), cat) {
		t.Fatal("the second server's catalog differs from the first's")
	}
	for _, l := range packed {
		if built, restored := second.cache.Tally(l); built != 0 || restored != 0 {
			t.Errorf("the second server's %s: built %d, restored %d; want neither, since the parts answer", l, built, restored)
		}
	}
	if built, restored := second.cache.Tally("boardparts"); built != 0 || restored != 1 {
		t.Errorf("the second server's catalog: built %d, restored %d; want it restored once", built, restored)
	}
	served := 0
	for _, ref := range []*webapi.PartRef{cat.GetLayers()[0].GetGeometry(), cat.GetOutline(), cat.GetFootprints()} {
		r, err := http.Get(second.url + "/parts/" + ref.GetHash() + "?t=" + resp.GetTokens()[ref.GetHash()])
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r.Body)
		r.Body.Close()
		sum := sha256.Sum256(b)
		if r.StatusCode != http.StatusOK || err != nil || "sha256:"+hex.EncodeToString(sum[:]) != ref.GetHash() {
			t.Errorf("the second server's part %s: %s, %d bytes hashing to %x (%v)", ref.GetHash(), r.Status, len(b), sum, err)
			continue
		}
		served++
	}
	if served != 3 {
		t.Errorf("the second server sent %d of 3 parts", served)
	}
}

// Replicas behind a router with no sticky routing each answer some of a viewer's requests, so a part
// token one mints has to pass on another (agni issue 2247). Two servers given one
// --diagnostics-key-file sign part tokens alike, and two servers with no key file do not.
func TestAPartTokenFromOneReplicaPassesOnAnotherWithTheSameKeyFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "answers")
	keyFile := filepath.Join(t.TempDir(), "diagnostics.key")
	if err := os.WriteFile(keyFile, []byte("a key the replicas share\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gateway := &webapi.Snapshot{Uri: "mount://tut/boards/gateway"}
	ctx := context.Background()
	fetchAcross := func(keyFile string) int {
		t.Helper()
		var keys *diagnosticsConfig
		if keyFile != "" {
			var err error
			if keys, err = diagnosticsOpts("", 0, keyFile); err != nil {
				t.Fatal(err)
			}
		}
		o := viewerOpts{extraMounts: tutorialMount(t), answers: openAnswers(t, dir), answersVersion: "test-1", parts: true, partsURL: "file:///" + filepath.ToSlash(dir), diagnostics: keys}
		a, b := serveAnswers(t, o), serveAnswers(t, o)
		snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, a.url)
		view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, a.url)
		snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: gateway, ReadBoard: true}))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := view.GetParts(ctx, connect.NewRequest(&webapi.GetPartsRequest{Snapshot: snap.Msg.GetName(), Kind: boardKind}))
		if err != nil {
			t.Fatal(err)
		}
		h := resp.Msg.GetBoard().GetOutline().GetHash()
		r, err := http.Get(b.url + "/parts/" + h + "?t=" + resp.Msg.GetTokens()[h])
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	if got := fetchAcross(keyFile); got != http.StatusOK {
		t.Errorf("a part fetched from the second replica with the first's token, one key file: %d, want 200", got)
	}
	if got := fetchAcross(""); got != http.StatusForbidden {
		t.Errorf("the same fetch with no key file: %d, want 403, since each process draws its own key", got)
	}
}
