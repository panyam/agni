package service_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// cappedFilesSvc serves root as mount "m", listing designs against a cap of max bytes.
func cappedFilesSvc(t *testing.T, root string, max int64) *service.WorkspaceService {
	t.Helper()
	m := fshost.Mount{Name: "m", FS: os.DirFS(root)}
	host := fshost.New(m)
	resolver := &service.ProjectResolver{
		Store:               projects.NewFSStore(projects.Tree{Mount: m.Name, FS: m.FS}),
		Config:              &fshost.ConfigResolver{Mounts: []fshost.Mount{m}},
		DesignFilesMaxBytes: max,
	}
	return service.NewWorkspaceService(host.Workspace()).WithDesignFiles(resolver, host.Workspace())
}

// A design over the cap is an answer, flagged, with no files, rather than resource_exhausted, which
// the browser read as HTTP 429 (agni issue 1998). The cap is the host's own, and the answer names it.
func TestADesignOverTheCapIsListedAsOverIt(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	uri := "mount://m/boards/gateway"
	under := listDesignFiles(t, cappedFilesSvc(t, root, 0), uri)
	if under.GetOverCap() || len(under.GetFiles()) == 0 || under.GetMaxBytes() != service.DesignFilesMaxBytes {
		t.Fatalf("control: under the default cap the listing is over %v with %d files and cap %d", under.GetOverCap(), len(under.GetFiles()), under.GetMaxBytes())
	}
	over := listDesignFiles(t, cappedFilesSvc(t, root, 1000), uri)
	if !over.GetOverCap() || len(over.GetFiles()) != 0 || over.GetMaxBytes() != 1000 || over.GetTotalSize() <= 1000 {
		t.Errorf("under a 1000-byte cap the listing is over %v with %d files, cap %d and %d bytes; want over, no files, cap 1000 and past it",
			over.GetOverCap(), len(over.GetFiles()), over.GetMaxBytes(), over.GetTotalSize())
	}
}

// A design sent as files is held to the host's cap too.
func TestASentDesignIsHeldToTheHostsCap(t *testing.T) {
	r := &service.ProjectResolver{DesignFilesMaxBytes: 1000, Uploads: func(string, map[string][]byte) (service.CacheableLoader, *service.ProjectResolver) { return nil, nil }}
	svc := service.NewSnapshotService(nil, r, nil, "")
	_, err := svc.Ingest(context.Background(), &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://up/d.edn", Files: []*webapi.SnapshotFile{{Path: "d.edn", Sha256: "sha256:00", Size: 2000}}}})
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte("over the 1000")) {
		t.Errorf("a 2000-byte sent design against a 1000-byte cap gave %v; want it refused naming the cap", err)
	}
}
