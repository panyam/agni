package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"testing"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A series renamed on one server reads back from the next one under the same name and new title
// (agni issue 2429).
func TestAServerKeepsASeriesAcrossARestart(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	projectsClient := webapiconnect.NewProjectServiceClient(http.DefaultClient, storeServer(t, dir).URL)
	p, err := projectsClient.CreateProject(ctx, connect.NewRequest(&webapi.CreateProjectRequest{Project: &webapi.Project{Title: "MotherBoard"}}))
	if err != nil {
		t.Fatal(err)
	}
	s, err := projectsClient.CreateSeries(ctx, connect.NewRequest(&webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "DV0", Project: p.Msg.GetName()}}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projectsClient.UpdateSeries(ctx, connect.NewRequest(&webapi.UpdateSeriesRequest{Series: &webapi.Series{Name: s.Msg.GetName(), Title: "DV0 EVT"}})); err != nil {
		t.Fatal(err)
	}
	projectsClient = webapiconnect.NewProjectServiceClient(http.DefaultClient, storeServer(t, dir).URL)
	got, err := projectsClient.GetSeries(ctx, connect.NewRequest(&webapi.GetSeriesRequest{Name: s.Msg.GetName()}))
	if err != nil || got.Msg.GetTitle() != "DV0 EVT" || got.Msg.GetProject() != p.Msg.GetName() {
		t.Errorf("the series after a restart = %v, %v; want DV0 EVT in %s", got, err, p.Msg.GetName())
	}
	if err := second(projectsClient.DeleteProject(ctx, connect.NewRequest(&webapi.DeleteProjectRequest{Name: p.Msg.GetName()}))); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Errorf("deleting the project its series names = %v, want FAILED_PRECONDITION", err)
	}
}

// A revision is ingested by its series name, and its predecessor by its own, which is how a client
// gets two snapshots to diff (agni issue 2430).
func TestARevisionIsIngestedByItsSeriesName(t *testing.T) {
	ctx := context.Background()
	srv := storeServer(t, t.TempDir())
	projectsClient := webapiconnect.NewProjectServiceClient(http.DefaultClient, srv.URL)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.URL)
	s, err := projectsClient.CreateSeries(ctx, connect.NewRequest(&webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "DV0"}}))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rev := 1; rev <= 2; rev++ {
		body := fmt.Sprintf("$PACKAGES\n'RES' ! 'R0603' ;  R1 R%d\n$NETS\n'A' ;  R1.1 R%d.1\n'B' ;  R1.2 R%d.2\n$END\n", rev+1, rev+1, rev+1)
		sum := sha256.Sum256([]byte(body))
		if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{[]byte(body)}})); err != nil {
			t.Fatal(err)
		}
		d, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{Design: &webapi.Design{Series: s.Msg.GetName()}}))
		if err != nil {
			t.Fatal(err)
		}
		file := &webapi.SnapshotFile{Path: "mb.tel", Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(body))}
		if _, err := designs.ImportDesignFiles(ctx, connect.NewRequest(&webapi.ImportDesignFilesRequest{Parent: d.Msg.GetName(), Files: []*webapi.SnapshotFile{file}})); err != nil {
			t.Fatal(err)
		}
		names = append(names, d.Msg.GetName())
	}
	two, err := designs.GetDesign(ctx, connect.NewRequest(&webapi.GetDesignRequest{Name: s.Msg.GetName() + "@2"}))
	if err != nil || two.Msg.GetName() != names[1] || two.Msg.GetPredecessor() != names[0] {
		t.Fatalf("%s@2 = %v, %v; want %s after %s", s.Msg.GetName(), two, err, names[1], names[0])
	}
	var read []string
	for _, n := range []string{two.Msg.GetPredecessor(), s.Msg.GetName() + "@2"} {
		snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: n}}))
		if err != nil {
			t.Fatalf("Ingest(%s): %v", n, err)
		}
		read = append(read, snap.Msg.GetTiers().GetNetlistUri())
	}
	if read[0] == "" || read[0] == read[1] {
		t.Errorf("the snapshots of @1 and @2 read %q and %q, want each revision's own netlist", read[0], read[1])
	}
}

func second[T any](_ T, err error) error { return err }
