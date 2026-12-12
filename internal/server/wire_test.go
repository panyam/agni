package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/service"
)

// A client of a registered server gets the service's answer, and a service error arrives with the
// Connect code ConnectError gives it (agni issue 2448). TestAdapterRoundTrip calls an adapter
// directly; this test goes through API.Register and HTTP, as a client does.
func TestAServiceErrorReachesTheClientCoded(t *testing.T) {
	serve := func(ws memWS) webapiconnect.WorkspaceServiceClient {
		mux := http.NewServeMux()
		API{Workspace: service.NewWorkspaceService(ws)}.Register(mux)
		srv := httptest.NewServer(mux)
		t.Cleanup(srv.Close)
		return webapiconnect.NewWorkspaceServiceClient(http.DefaultClient, srv.URL)
	}
	ctx := context.Background()

	resp, err := serve(memWS{}).ListMounts(ctx, connect.NewRequest(&webapi.ListMountsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if got := resp.Msg.GetMounts(); len(got) != 1 || got[0].GetName() != "m" {
		t.Fatalf("mounts = %+v, want [m]", got)
	}

	_, err = serve(memWS{err: errors.New("boom")}).ListDir(ctx, connect.NewRequest(&webapi.ListDirRequest{Uri: "mount://m"}))
	if connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("ListDir on a failing workspace = %v, want NOT_FOUND", err)
	}
	_, err = serve(memWS{}).ListDir(ctx, connect.NewRequest(&webapi.ListDirRequest{Uri: "mount://m/../../etc"}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("ListDir escaping its mount = %v, want INVALID_ARGUMENT", err)
	}
}
