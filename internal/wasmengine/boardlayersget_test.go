package wasmengine

import (
	"context"
	"errors"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/goapplib/wasmhost"
)

// The tests here cover a board's layers asked for by their content key over a GET (agni issue 2044).

func catalog(t *testing.T, c webapiconnect.DesignViewServiceClient, snap string) *webapi.GetBoardCatalogResponse {
	t.Helper()
	resp, err := c.GetBoardCatalog(context.Background(), connect.NewRequest(&webapi.GetBoardCatalogRequest{Snapshot: snap}))
	if err != nil {
		t.Fatal(err)
	}
	return resp.Msg
}

// The key names the board's content: the same files give the same key under another engine and
// another snapshot, and an edited board gives another.
func TestABoardsLayersKeyNamesItsContent(t *testing.T) {
	first := serving(t, gatewayEngine(t, &wasmhost.MemCache{}, "v1", nil))
	c1 := webapiconnect.NewDesignViewServiceClient(first.Client(), first.URL)
	a := catalog(t, c1, snapAt(t, first))
	if len(a.GetLayersKey()) != 64 || len(a.GetBoardLayers()) == 0 {
		t.Fatalf("the catalog answered key %q and %d rows, want a SHA-256 and rows", a.GetLayersKey(), len(a.GetBoardLayers()))
	}
	if b := catalog(t, c1, snapAt(t, first)); b.GetLayersKey() != a.GetLayersKey() {
		t.Errorf("a second snapshot of the same board has key %s, want %s", b.GetLayersKey(), a.GetLayersKey())
	}
	same := serving(t, gatewayEngine(t, nil, "", nil))
	if b := catalog(t, webapiconnect.NewDesignViewServiceClient(same.Client(), same.URL), snapAt(t, same)); b.GetLayersKey() != a.GetLayersKey() {
		t.Errorf("another engine over the same files has key %s, want %s", b.GetLayersKey(), a.GetLayersKey())
	}
	edited := serving(t, gatewayEngine(t, nil, "", func(f map[string][]byte) {
		b := string(f[gatewayBoard])
		end := strings.LastIndex(b, ")")
		f[gatewayBoard] = []byte(b[:end] + "(gr_line (start 1 1) (end 9 9) (layer \"F.SilkS\") (width 0.2))\n" + b[end:])
	}))
	if b := catalog(t, webapiconnect.NewDesignViewServiceClient(edited.Client(), edited.URL), snapAt(t, edited)); b.GetLayersKey() == a.GetLayersKey() {
		t.Errorf("a board with another silk line has the same key %s", b.GetLayersKey())
	}
}

// GetBoardLayers goes as a GET naming the key alone, and marks the answer immutable. A key the host
// never handed out is not found, with nothing for a cache to keep.
func TestBoardLayersAnswerByKeyOverAGet(t *testing.T) {
	srv := serving(t, gatewayEngine(t, nil, "", nil))
	snap := snapAt(t, srv)
	c := webapiconnect.NewDesignViewServiceClient(srv.Client(), srv.URL, connect.WithHTTPGet())
	cat := catalog(t, c, snap)
	ask := func(key string) (*connect.Response[webapi.GetBoardLayersResponse], error) {
		return c.GetBoardLayers(context.Background(), connect.NewRequest(&webapi.GetBoardLayersRequest{LayersKey: key, Layers: []string{"(other)", cat.GetBoardLayers()[0].GetName()}, Stack: true}))
	}
	resp, err := ask(cat.GetLayersKey())
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.GetSheet(context.Background(), connect.NewRequest(&webapi.GetSheetRequest{Snapshot: snap, Sheet: "board", LayersOnly: true}))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Msg.GetLayerSheets()) == 0 || (resp.Msg.GetBoardStack() != nil) != (rows.Msg.GetBoardStack() != nil) {
		t.Fatalf("answered %d chunks and stack %v, want chunks and the stack layers_only answers (%v)", len(resp.Msg.GetLayerSheets()), resp.Msg.GetBoardStack() != nil, rows.Msg.GetBoardStack() != nil)
	}
	if got := resp.Header().Get("Cache-Control"); got != "private, max-age=31536000, immutable" {
		t.Errorf("Cache-Control %q, want private and immutable", got)
	}
	_, err = ask("0000")
	var ce *connect.Error
	if !errors.As(err, &ce) || ce.Code() != connect.CodeNotFound {
		t.Fatalf("a key never handed out answered %v, want NOT_FOUND", err)
	}
	if got := ce.Meta().Get("Cache-Control"); got != "" {
		t.Errorf("a refusal carried Cache-Control %q", got)
	}
}

// A host that never handed out a key does not hold it, so a second engine over the same files answers
// NOT_FOUND until its own catalog hands the key out, and then answers it.
func TestBoardLayersKeyIsHeldOnlyWhereItWasHandedOut(t *testing.T) {
	first := serving(t, gatewayEngine(t, nil, "", nil))
	key := catalog(t, webapiconnect.NewDesignViewServiceClient(first.Client(), first.URL), snapAt(t, first)).GetLayersKey()
	second := serving(t, gatewayEngine(t, nil, "", nil))
	c := webapiconnect.NewDesignViewServiceClient(second.Client(), second.URL, connect.WithHTTPGet())
	req := func() error {
		_, err := c.GetBoardLayers(context.Background(), connect.NewRequest(&webapi.GetBoardLayersRequest{LayersKey: key, Layers: []string{"(other)"}}))
		return err
	}
	if err := req(); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("a key the second engine never handed out answered %v, want NOT_FOUND", err)
	}
	if again := catalog(t, webapiconnect.NewDesignViewServiceClient(second.Client(), second.URL), snapAt(t, second)).GetLayersKey(); again != key {
		t.Fatalf("the second engine's catalog named %s, want the same key %s", again, key)
	}
	if err := req(); err != nil {
		t.Errorf("after its catalog the second engine answered %v", err)
	}
}
