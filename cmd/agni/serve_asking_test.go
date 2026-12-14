package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// askedResolver records the symbols each Resolve asked for.
type askedResolver struct{ asked [][]string }

func (a *askedResolver) BatchGet(context.Context, []string) ([]*parampb.PartSpec, uint64, error) {
	return nil, 1, nil
}
func (a *askedResolver) Generation(context.Context) (uint64, error) { return 1, nil }
func (a *askedResolver) Resolve(_ context.Context, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error) {
	a.asked = append(a.asked, symbols)
	return nil, 1, param.StoredResolutions(nil, mpns, symbols), nil
}

// The provider serve hands its query service asks a resolving corpus for the symbols the catalog's
// rules declare, as the check and review services' model builds do, so a query over a datasheet
// relation resolves what a check would (agni issue 1207).
func TestServeQueriesAskTheCorpusForTheCatalogsSymbols(t *testing.T) {
	r := &askedResolver{}
	_, _, specs, err := serveRuleServices(nil, nil, param.NewRemote(r, time.Minute), "", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, ok := specs.(param.Prefetcher)
	if !ok {
		t.Fatalf("the query service's specs %T cannot prefetch", specs)
	}
	if err := p.Prefetch(context.Background(), []string{"LM1117"}); err != nil {
		t.Fatal(err)
	}
	if len(r.asked) != 1 || !slices.Contains(r.asked[0], "VIN") {
		t.Errorf("asked %v, want one resolve naming VIN", r.asked)
	}
}
