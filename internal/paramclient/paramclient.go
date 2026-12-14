// Package paramclient reaches a published PartSpec corpus over the contract's PartSpecService, as a
// param.Fetcher (agni issue 749). It is only the transport adapter. param.Remote wraps it and holds
// the caching, the generation check, and the rule that an unreachable corpus is an error rather
// than an unseeded part.
package paramclient

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"connectrpc.com/connect"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
)

// timeout bounds one call. A design's batch is a few hundred part numbers, so a corpus that needs
// longer than this is better reported as unreachable than left to hang a check.
const timeout = 30 * time.Second

// Client is a param.Fetcher over a PartSpecService at a base URL, such as a running `agnids serve`.
type Client struct {
	rpc paramconnect.PartSpecServiceClient
}

// New returns a Client for the PartSpecService served at baseURL. A non-empty token goes on every
// call as a bearer token, for an agnids started with --auth tokens (agni issue 1765).
func New(baseURL, token string) *Client {
	var opts []connect.ClientOption
	if token != "" {
		opts = append(opts, connect.WithInterceptors(connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
			return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
				req.Header().Set("Authorization", "Bearer "+token)
				return next(ctx, req)
			}
		})))
	}
	return &Client{rpc: paramconnect.NewPartSpecServiceClient(&http.Client{Timeout: timeout}, baseURL, opts...)}
}

// BatchGet implements param.Fetcher.
func (c *Client) BatchGet(ctx context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	resp, err := c.rpc.BatchGetPartSpecs(ctx, &parampb.BatchGetPartSpecsRequest{Mpns: mpns})
	if err != nil {
		return nil, 0, err
	}
	return resp.GetSpecs(), resp.GetGeneration(), nil
}

// Resolve implements param.Resolver through ResolvePartSpecs (agni issue 1207). A server built before
// that rpc answers Unimplemented, and Resolve then answers from BatchGetPartSpecs, so every pair the
// published specs do not state reads as unresolved.
func (c *Client) Resolve(ctx context.Context, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error) {
	resp, err := c.rpc.ResolvePartSpecs(ctx, &parampb.ResolvePartSpecsRequest{Mpns: mpns, Symbols: symbols})
	if connect.CodeOf(err) == connect.CodeUnimplemented {
		return param.ResolveStored(ctx, c, mpns, symbols)
	}
	if err != nil {
		return nil, 0, nil, err
	}
	return resp.GetSpecs(), resp.GetGeneration(), resp.GetResolutions(), nil
}

var _ param.Resolver = (*Client)(nil)

// Generation implements param.Fetcher.
func (c *Client) Generation(ctx context.Context) (uint64, error) {
	resp, err := c.rpc.GetGeneration(ctx, &parampb.GetGenerationRequest{})
	if err != nil {
		return 0, err
	}
	return resp.GetGeneration(), nil
}

// listTries bounds how many times List starts again when the corpus moves under it.
const listTries = 3

// List implements param.Lister through ListPartSpecs, page by page (agni issue 2523). A generation
// that moves between pages starts the listing again, so the answer is one generation's corpus, and
// a corpus still moving after a few tries is an error. A server that cannot list answers
// Unimplemented, which List returns.
func (c *Client) List(ctx context.Context) ([]*parampb.PartSpec, uint64, error) {
	for range listTries {
		var out []*parampb.PartSpec
		var gen uint64
		token, moved := "", false
		for first := true; first || token != ""; first = false {
			resp, err := c.rpc.ListPartSpecs(ctx, &parampb.ListPartSpecsRequest{PageToken: token})
			if err != nil {
				return nil, 0, err
			}
			if !first && resp.GetGeneration() != gen {
				moved = true
				break
			}
			gen, token = resp.GetGeneration(), resp.GetNextPageToken()
			out = append(out, resp.GetSpecs()...)
		}
		if !moved {
			return out, gen, nil
		}
	}
	return nil, 0, fmt.Errorf("the corpus moved while it was listed, %d times in a row", listTries)
}

var _ param.Lister = (*Client)(nil)
