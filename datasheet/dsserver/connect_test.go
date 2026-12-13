package dsserver

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/service"
)

// missingGeneration answers GetGeneration with a service sentinel, and leaves BatchGetPartSpecs to
// the generated Unimplemented stub.
type missingGeneration struct {
	paramconnect.UnimplementedPartSpecServiceHandler
}

func (missingGeneration) GetGeneration(context.Context, *parampb.GetGenerationRequest) (*parampb.GetGenerationResponse, error) {
	return nil, fmt.Errorf("no corpus generation: %w", service.ErrNotFound)
}

// A service error reaches a client with the code toConnectErr gives it, and an Unimplemented stub's
// error keeps its own code (agni issue 2448).
func TestCodedErrorsCodesAServiceError(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle(paramconnect.NewPartSpecServiceHandler(missingGeneration{}, CodedErrors()))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := paramconnect.NewPartSpecServiceClient(http.DefaultClient, srv.URL)

	if _, err := c.GetGeneration(context.Background(), &parampb.GetGenerationRequest{}); connect.CodeOf(err) != connect.CodeNotFound {
		t.Errorf("GetGeneration = %v, want NOT_FOUND", err)
	}
	if _, err := c.BatchGetPartSpecs(context.Background(), &parampb.BatchGetPartSpecsRequest{}); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Errorf("BatchGetPartSpecs = %v, want UNIMPLEMENTED", err)
	}
}
