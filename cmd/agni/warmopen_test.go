package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// packFolder writes the folder at src as a gzipped tar at dst, under the folder's own name.
func packFolder(t *testing.T, src, dst string) {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	base := filepath.Base(src)
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: base + "/" + filepath.ToSlash(rel), Mode: 0o644, Size: int64(len(b))}); err != nil {
			return err
		}
		_, err = tw.Write(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A warm open of a stored design reads none of its files' bytes (agni issue 2724). A design pushed to
// a server keeps its files there, an EDIF netlist as its entry and a packed ODB++ board as its
// companion. The viewer's open lists the design's files, ingests it, and asks for its board's parts.
// The first open reads the files. Then every file's bytes are inverted, at the size and time it had,
// and a second open still answers the same, from what the server kept and from the files' stamps.
//
// v0.20 read the whole folder again on each warm open: every member of the packed board for the
// listing, and a stat walking into the archive for each member a kept part had read.
func TestAWarmOpenOfAStoredDesignReadsNoFileBytes(t *testing.T) {
	folder := t.TempDir()
	edn, err := os.ReadFile(gatewayRevA)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "gateway.edn"), edn, 0o600); err != nil {
		t.Fatal(err)
	}
	packFolder(t, filepath.Join("..", "..", "examples", "common", "boards", "odb", "gateway-layout"), filepath.Join(folder, "odb.tgz"))
	descriptor := "name: gw-odb\nentry: gateway.edn\ncompanions:\n  - odb.tgz\n"
	if err := os.WriteFile(filepath.Join(folder, "design.yaml"), []byte(descriptor), 0o600); err != nil {
		t.Fatal(err)
	}
	store, uploads := t.TempDir(), t.TempDir()
	if out, err := runDesigns(t, designServer(t, store, uploads).URL, "push", folder, "--yes"); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}

	// The server's reads, as agni serve composes them: one mount table, a kept-read cache, and a
	// design's parts prepared when it is ingested.
	ms, err := withUploadsMount(nil, uploads)
	if err != nil {
		t.Fatal(err)
	}
	table := tableOf(ms)
	loader := service.NewCachingLoader(servedHost(table, nil), service.NewDesignCache(64))
	resolver := &service.ProjectResolver{Store: projects.NewFSStore(projectTrees(ms)...), Config: &osProjectConfig{mounts: table, served: true}}
	files := service.NewWorkspaceService(osWorkspace(table)).WithDesignFiles(resolver, osFiles(table))
	view := service.NewDesignViewService(loader, nil, render.DefaultStyle, resolver).ServeFromParts(true)
	snaps := view.Snapshots().PreparesWith(view.PrepareSnapshot)

	// The pushed design's files, as the uploads mount serves them.
	var entry, board string
	views := projects.ViewsRoot(uploads)
	err = filepath.WalkDir(views, func(p string, d fs.DirEntry, err error) error {
		if err != nil || strings.Contains(p, string(filepath.Separator)+".") {
			return err
		}
		rel, _ := filepath.Rel(views, p)
		switch d.Name() {
		case "gateway.edn":
			entry = "mount://" + ms[len(ms)-1].Name + "/" + filepath.ToSlash(rel)
		case "odb.tgz":
			board = "mount://" + ms[len(ms)-1].Name + "/" + filepath.ToSlash(rel)
		}
		return nil
	})
	if err != nil || entry == "" || board == "" {
		t.Fatalf("the pushed design's entry %q and board %q are not under the uploads: %v", entry, board, err)
	}

	type opened struct {
		listed *webapi.ListDesignFilesResponse
		parts  *webapi.GetPartsResponse
	}
	open := func(t *testing.T) opened {
		t.Helper()
		ctx := context.Background()
		listed, err := files.ListDesignFiles(ctx, &webapi.ListDesignFilesRequest{Uri: entry})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		snap, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: entry, BoardUri: board}})
		if err != nil {
			t.Fatalf("ingest: %v", err)
		}
		if !strings.HasSuffix(snap.GetTiers().GetBoardUri(), "/odb.tgz") {
			t.Fatalf("the snapshot's board is %q, want the packed ODB++ companion", snap.GetTiers().GetBoardUri())
		}
		parts, err := view.GetParts(ctx, &webapi.GetPartsRequest{Snapshot: snap.GetName(), Kind: &webapi.GetPartsRequest_Board{Board: &webapi.BoardPartsKind{}}})
		if err != nil {
			t.Fatalf("board parts: %v", err)
		}
		return opened{listed, parts}
	}

	cold := open(t)
	members := 0
	for _, f := range cold.listed.GetFiles() {
		if strings.Contains(f.GetPath(), "/odb.tgz/") {
			members++
		}
	}
	if members == 0 || len(cold.parts.GetBoard().GetLayers()) == 0 {
		t.Fatalf("the cold open listed %d archive members and %d board layers; a warm open reading nothing of nothing proves nothing", members, len(cold.parts.GetBoard().GetLayers()))
	}

	// Every file the server keeps is written again in place with its bytes inverted, at the size and
	// time it had. A stamp sees no change, and a read of any byte sees garbage.
	// A view links its blob, so each file is rewritten once under whichever name the walk meets first.
	var rewritten []os.FileInfo
	err = filepath.WalkDir(uploads, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		st, err := os.Stat(p)
		if err != nil {
			return err
		}
		for _, o := range rewritten {
			if os.SameFile(o, st) {
				return nil
			}
		}
		rewritten = append(rewritten, st)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for i := range b {
			b[i] ^= 0xff
		}
		// WriteFile truncates the file it opens, so a blob's hard links see the new bytes too.
		if err := os.WriteFile(p, b, st.Mode().Perm()); err != nil {
			return err
		}
		return os.Chtimes(p, st.ModTime(), st.ModTime())
	})
	if err != nil {
		t.Fatal(err)
	}

	served, err := os.ReadFile(filepath.Join(views, filepath.FromSlash(strings.TrimPrefix(entry, "mount://"+ms[len(ms)-1].Name+"/"))))
	if err != nil || bytes.Equal(served, edn) {
		t.Fatalf("the served entry still holds its bytes after the rewrite (%v), so this test can't see a read", err)
	}

	warm := open(t)
	if !proto.Equal(warm.listed, cold.listed) {
		var c, w []string
		for _, f := range cold.listed.GetFiles() {
			c = append(c, f.GetPath())
		}
		for _, f := range warm.listed.GetFiles() {
			w = append(w, f.GetPath())
		}
		t.Errorf("the warm open listed the design's files differently:\ncold %v\nwarm %v", c, w)
	}
	if !proto.Equal(warm.parts.GetBoard(), cold.parts.GetBoard()) {
		t.Error("the warm open answered other board parts")
	}
}
