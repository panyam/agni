package service

import (
	"context"
	"errors"
	"testing"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// listed is a param.Lister over a fixed set at a fixed generation.
type listed struct {
	specs []*parampb.PartSpec
	gen   uint64
}

func (l listed) BatchGet(context.Context, []string) ([]*parampb.PartSpec, uint64, error) {
	return nil, l.gen, nil
}
func (l listed) Generation(context.Context) (uint64, error) { return l.gen, nil }
func (l listed) List(context.Context) ([]*parampb.PartSpec, uint64, error) {
	return append([]*parampb.PartSpec(nil), l.specs...), l.gen, nil
}

// unlisted is a param.Fetcher that cannot list its corpus.
type unlisted struct{}

func (unlisted) BatchGet(context.Context, []string) ([]*parampb.PartSpec, uint64, error) {
	return nil, 1, nil
}
func (unlisted) Generation(context.Context) (uint64, error) { return 1, nil }

var _ param.Lister = listed{}

// ListPartSpecs pages through the corpus in order of part number, ignoring case, and every page
// carries the generation (agni issue 2523).
func TestListPartSpecsPagesInOrderOfPartNumber(t *testing.T) {
	svc := NewPartSpecService(listed{gen: 7, specs: []*parampb.PartSpec{{Mpn: "tps1"}, {Mpn: "LM1117"}, {Mpn: "AMS1117"}}})
	var got []string
	token := ""
	pages := 0
	for first := true; first || token != ""; first = false {
		resp, err := svc.ListPartSpecs(context.Background(), &parampb.ListPartSpecsRequest{PageSize: 2, PageToken: token})
		if err != nil {
			t.Fatal(err)
		}
		if resp.GetGeneration() != 7 {
			t.Errorf("page %d at generation %d, want 7", pages, resp.GetGeneration())
		}
		for _, s := range resp.GetSpecs() {
			got = append(got, s.GetMpn())
		}
		token = resp.GetNextPageToken()
		pages++
	}
	if want := []string{"AMS1117", "LM1117", "tps1"}; pages != 2 || len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("%d pages of %v, want 2 pages of %v", pages, got, want)
	}
}

// A store that cannot list its corpus answers ErrUnimplemented, and a token this service did not
// write is an invalid argument.
func TestListPartSpecsRefusesWhatItCannotAnswer(t *testing.T) {
	plain := NewPartSpecService(unlisted{})
	if _, err := plain.ListPartSpecs(context.Background(), &parampb.ListPartSpecsRequest{}); !errors.Is(err, ErrUnimplemented) {
		t.Errorf("a store with no List = %v, want ErrUnimplemented", err)
	}
	svc := NewPartSpecService(listed{gen: 1})
	if _, err := svc.ListPartSpecs(context.Background(), &parampb.ListPartSpecsRequest{PageToken: "%%%"}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("a bad token = %v, want ErrInvalidArgument", err)
	}
}
