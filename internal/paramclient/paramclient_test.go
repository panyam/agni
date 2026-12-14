package paramclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/panyam/agni/internal/paramtest"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/service"
)

// beforeResolve is a PartSpecService built before ResolvePartSpecs existed: it answers the two
// older rpcs, and the generated stub answers Unimplemented for the third.
type beforeResolve struct {
	paramconnect.UnimplementedPartSpecServiceHandler
	svc *service.PartSpecService
}

func (b beforeResolve) BatchGetPartSpecs(ctx context.Context, req *parampb.BatchGetPartSpecsRequest) (*parampb.BatchGetPartSpecsResponse, error) {
	return b.svc.BatchGetPartSpecs(ctx, req)
}

func (b beforeResolve) GetGeneration(ctx context.Context, req *parampb.GetGenerationRequest) (*parampb.GetGenerationResponse, error) {
	return b.svc.GetGeneration(ctx, req)
}

func serve(t *testing.T, h paramconnect.PartSpecServiceHandler) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(paramconnect.NewPartSpecServiceHandler(h))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return New(srv.URL, "")
}

// Resolve reaches ResolvePartSpecs, and over a server that predates it, answers the same pairs from
// BatchGetPartSpecs, so an older corpus still names what it cannot answer (agni issue 1207).
func TestResolveAnswersOverANewAndAnOldServer(t *testing.T) {
	d, err := paramtest.NewFolder(os.DirFS("../../core/param/testdata"))
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewPartSpecService(d)
	for name, c := range map[string]*Client{"new": serve(t, svc), "old": serve(t, beforeResolve{svc: svc})} {
		specs, _, res, err := c.Resolve(context.Background(), []string{"LM1117", "AMS1117"}, []string{"VIN"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(specs) != 1 || len(res) != 2 {
			t.Fatalf("%s: %d specs and %d resolutions, want 1 and 2", name, len(specs), len(res))
		}
		for _, x := range res {
			want := parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED
			if x.GetMpn() == "LM1117" {
				want = parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE
			}
			if x.GetSource() != want {
				t.Errorf("%s: %s/%s = %v, want %v", name, x.GetMpn(), x.GetSymbol(), x.GetSource(), want)
			}
		}
	}
}
