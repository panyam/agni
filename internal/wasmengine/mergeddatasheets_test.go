package wasmengine

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
)

// The browser engine merges a project's two datasheet folders by parameter, as a server does (agni
// issue 2706).
func TestTheBrowserEngineMergesTwoFolders(t *testing.T) {
	snaps := map[string]*parampb.ListPartSpecsResponse{
		"seed": {Generation: 1, Specs: []*parampb.PartSpec{{Mpn: "LM1117", Parameters: []*parampb.Parameter{{Symbol: "IOUT", LimitKind: parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING}}}}},
		"wb":   {Generation: 1, Specs: []*parampb.PartSpec{{Mpn: "LM1117", Parameters: []*parampb.Parameter{{Symbol: "UVLO", LimitKind: parampb.LimitKind_LIMIT_KIND_CHARACTERISTIC}}}}},
	}
	fetch := func(_ context.Context, u mounts.URI) ([]byte, error) {
		snap, ok := snaps[u.Path]
		if !ok {
			return nil, ErrNoSpecs
		}
		return protojson.Marshal(snap)
	}
	open := snapshotDatasheets(fetch, nil)
	p, err := open(context.Background(), "projects/p", []string{"mount://d/seed", "mount://d/wb"}, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	spec := p.Lookup("LM1117")
	if have := param.StatedSymbols(spec); len(have) != 2 || !have["IOUT"] || !have["UVLO"] {
		t.Errorf("LM1117 states %v, want IOUT from the first folder and UVLO from the second", have)
	}
	if c := p.(param.CorpusNamer).CorpusOf(spec); c != param.CorpusProject {
		t.Errorf("CorpusOf = %q, want %q", c, param.CorpusProject)
	}
}
