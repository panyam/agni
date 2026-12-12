package main

import (
	"context"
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

func second[T any](_ T, err error) error { return err }
