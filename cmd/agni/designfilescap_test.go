package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
)

// On the server's own host an archive is a folder, and its members count at their unpacked size,
// since the browser fetches each member unpacked (agni issue 1998). A small .tgz that unpacks past
// the cap is over it.
func TestAnArchiveCountsUnpackedAgainstTheCap(t *testing.T) {
	var tgz bytes.Buffer
	gz := gzip.NewWriter(&tgz)
	tw := tar.NewWriter(gz)
	body := bytes.Repeat([]byte("(net "), 4000)
	if err := tw.WriteHeader(&tar.Header{Name: "odb/matrix/matrix", Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "board"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "board", "job.tgz"), tgz.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if tgz.Len() >= 10_000 {
		t.Fatalf("the fixture's archive is %d bytes; it must be smaller than the cap for this test to say anything", tgz.Len())
	}
	ms := []mounts.Mount{mountset.Folder("m", root)}
	table := tableOf(ms)
	list := func(max int64) *webapi.ListDesignFilesResponse {
		t.Helper()
		resolver := &service.ProjectResolver{Store: projects.NewFSStore(projectTrees(ms)...), Config: &osProjectConfig{mounts: table}, DesignFilesMaxBytes: max}
		resp, err := service.NewWorkspaceService(osWorkspace(table)).WithDesignFiles(resolver, osFiles(table)).
			ListDesignFiles(context.Background(), &webapi.ListDesignFilesRequest{Uri: mounts.URI{Mount: "m", Path: "board"}.String()})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	if under := list(1 << 20); under.GetOverCap() || under.GetTotalSize() != int64(len(body)) {
		t.Fatalf("control: under a 1 MB cap the listing is over %v with %d bytes; want %d, the member unpacked", under.GetOverCap(), under.GetTotalSize(), len(body))
	}
	if !list(10_000).GetOverCap() {
		t.Errorf("a %d-byte .tgz of %d unpacked bytes is under a 10000-byte cap; want it over, counted unpacked", tgz.Len(), len(body))
	}
}
