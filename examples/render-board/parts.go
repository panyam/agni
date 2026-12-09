package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
)

// partFetch is one fetch of a part: what it sent, the status it got and the encoding it came in.
type partFetch struct {
	what     string
	status   int
	encoding string
	bytes    int64
}

// serveParts serves the board at dir/file the way `agni serve` does with its parts in a folder (agni
// issue 2237): it lists the board's parts with GetBoardParts, then fetches the largest from
// /parts/{hash} with its token, once as plain bytes and once as the brotli copy, and once with no
// token. It prints the catalog and each fetch to w, and returns the fetches.
func serveParts(ctx context.Context, w io.Writer, dir, file string) ([]partFetch, error) {
	tmp, err := os.MkdirTemp("", "agni-render-board-parts-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	parts, err := blobs.NewDir(filepath.Join(tmp, "blobs"))
	if err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	// The snapshot and design view services over one mounted folder, as the browser engine builds them.
	m := fshost.Mount{Name: "boards", FS: os.DirFS(dir)}
	host := service.NewCachingLoader(fshost.New(m), service.NewDesignCache(64))
	resolver := &service.ProjectResolver{Store: projects.NewFSStore(projects.Tree{Mount: m.Name, FS: m.FS}), Config: &fshost.ConfigResolver{Mounts: []fshost.Mount{m}}}
	snaps := service.NewSnapshotService(host, resolver, nil, "")
	view := service.NewDesignViewService(host, nil, render.DefaultStyle, resolver).WithParts(parts).WithPartTokens(key, time.Hour).ServeFromParts(true)
	mux := http.NewServeMux()
	server.API{Snapshot: snaps, DesignView: view, PartTokenKey: key}.Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	snap, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://boards/" + file}, ReadBoard: true})
	if err != nil {
		return nil, err
	}
	resp, err := view.GetBoardParts(ctx, &webapi.GetBoardPartsRequest{Snapshot: snap.GetName()})
	if err != nil {
		return nil, err
	}
	cat := resp.GetCatalog()
	fmt.Fprintf(w, "GetBoardParts lists %d layers and a token for each of its %d parts:\n", len(cat.GetLayers()), len(resp.GetTokens()))
	for _, lp := range cat.GetLayers() {
		if g := lp.GetGeometry(); g != nil {
			fmt.Fprintf(w, "  %-10s geometry %6d bytes  %s…\n", lp.GetLayer(), g.GetSize(), g.GetHash()[:19])
		}
	}

	// The largest geometry part, which has a brotli copy once it passes 1 KiB. The server writes the
	// copies just after the catalog answers, so the step waits for this one.
	var ref *webapi.PartRef
	for _, lp := range cat.GetLayers() {
		if g := lp.GetGeometry(); g != nil && (ref == nil || g.GetSize() > ref.GetSize()) {
			ref = g
		}
	}
	for deadline := time.Now().Add(5 * time.Second); len(ref.GetEncodings()) > 0 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if rc, _, err := parts.OpenEncoded(ctx, blobs.Hash(ref.GetHash()), "br"); err == nil {
			rc.Close()
			break
		}
	}
	var out []partFetch
	for _, f := range []struct {
		what, token, accept string
	}{
		{"with its token", resp.GetTokens()[ref.GetHash()], ""},
		{"with its token, accepting br", resp.GetTokens()[ref.GetHash()], "br"},
		{"with no token", "", ""},
	} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+server.PartsPath+ref.GetHash()+"?t="+f.token, nil)
		if err != nil {
			return nil, err
		}
		// A transport that asks for no encoding itself leaves a br answer as it came.
		req.Header.Set("Accept-Encoding", f.accept)
		r, err := (&http.Client{Transport: &http.Transport{DisableCompression: true}}).Do(req)
		if err != nil {
			return nil, err
		}
		n, _ := io.Copy(io.Discard, r.Body)
		r.Body.Close()
		enc := r.Header.Get("Content-Encoding")
		if enc == "" {
			enc = "plain"
		}
		fmt.Fprintf(w, "GET /parts/%s… %-28s %s, %d bytes %s\n", ref.GetHash()[:15], f.what, r.Status, n, enc)
		out = append(out, partFetch{what: f.what, status: r.StatusCode, encoding: enc, bytes: n})
	}
	return out, nil
}
