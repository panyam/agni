package service

import (
	"context"
	"testing"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// digestResolver resolves config and reports a digest for what it read. A resolver must do that for
// an overlay built on it to be identifiable. digest is the value it reports, and empty models a
// resolver that does not report one.
type digestResolver struct{ digest string }

func (r digestResolver) ResolveConfig(context.Context, *webapi.AnalysisConfig, string) (ResolvedConfig, error) {
	return ResolvedConfig{Profiles: true, Digest: r.digest}, nil
}

// idFor composes an overlay the way the service does and returns its identity, failing the test on a
// composition error so a caller can compare values directly.
func idFor(t *testing.T, p *webapi.Project, d *webapi.Design, req *webapi.OverlayConfig, resolver ConfigResolver, base string) (string, bool) {
	t.Helper()
	o, err := OverlayFor(context.Background(), resolver, nil, p, d, req, base)
	if err != nil {
		t.Fatalf("OverlayFor: %v", err)
	}
	return o.Identity()
}

func project(name string) *webapi.Project { return &webapi.Project{Name: name} }

// Equal inputs compose to one identity. Without this the rest of the file proves nothing, since a
// scheme that returned a fresh value every call would pass every "it changed" assertion below.
func TestOverlayIdentityIsStableForEqualInputs(t *testing.T) {
	a, okA := idFor(t, project("projects/p"), nil, nil, nil, "house")
	b, okB := idFor(t, project("projects/p"), nil, nil, nil, "house")
	if !okA || !okB {
		t.Fatalf("identity refused for a fully identifiable overlay: %v %v", okA, okB)
	}
	if a != b {
		t.Errorf("two compositions of one configuration gave %q and %q, want one value", a, b)
	}
	if a == "" {
		t.Error("identity is empty, which a caller could mistake for a key")
	}
}

// Every input has to move it. A cache would ignore an input that does not, and a run configured one
// way would then be answered with work done under another.
func TestEveryOverlayInputMovesTheIdentity(t *testing.T) {
	baseline, ok := idFor(t, project("projects/p"), &webapi.Design{Name: "d"},
		&webapi.OverlayConfig{}, digestResolver{digest: "sha256:cfg"}, "house")
	if !ok {
		t.Fatal("baseline identity refused")
	}
	for _, tc := range []struct {
		name string
		id   func() (string, bool)
	}{
		{"the base convention", func() (string, bool) {
			return idFor(t, project("projects/p"), &webapi.Design{Name: "d"},
				&webapi.OverlayConfig{}, digestResolver{digest: "sha256:cfg"}, "OTHER")
		}},
		{"the project", func() (string, bool) {
			return idFor(t, project("projects/OTHER"), &webapi.Design{Name: "d"},
				&webapi.OverlayConfig{}, digestResolver{digest: "sha256:cfg"}, "house")
		}},
		{"the design", func() (string, bool) {
			return idFor(t, project("projects/p"), &webapi.Design{Name: "OTHER"},
				&webapi.OverlayConfig{}, digestResolver{digest: "sha256:cfg"}, "house")
		}},
		{"the request", func() (string, bool) {
			return idFor(t, project("projects/p"), &webapi.Design{Name: "d"},
				&webapi.OverlayConfig{IgnoreProject: false, Config: &webapi.AnalysisConfig{ProfileUris: []string{"mount://m/profiles"}}},
				digestResolver{digest: "sha256:cfg"}, "house")
		}},
		// The one that is not a proto. Config a resolver READ changes the run without changing any
		// message the request or the descriptor carries, and a digest makes it visible.
		{"the bytes the resolver read", func() (string, bool) {
			return idFor(t, project("projects/p"), &webapi.Design{Name: "d"},
				&webapi.OverlayConfig{}, digestResolver{digest: "sha256:DIFFERENT"}, "house")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.id()
			if !ok {
				t.Fatal("identity refused")
			}
			if got == baseline {
				t.Errorf("changing %s left the identity at %q, so a cache keyed on it would reuse work done under different configuration", tc.name, got)
			}
		})
	}
}

// A resolver that does not say what it read leaves the overlay unidentifiable, and unidentifiable
// has to read as a refusal rather than as an empty key, or every such overlay would share
// one cache entry.
func TestOverlayWithoutAConfigDigestRefusesToIdentify(t *testing.T) {
	got, ok := idFor(t, project("projects/p"), nil, nil, digestResolver{digest: ""}, "house")
	if ok {
		t.Errorf("identity = %q, want a refusal: the resolver never said what it read", got)
	}
	if got != "" {
		t.Errorf("a refused identity returned %q, want the empty string", got)
	}
}

// An overlay nobody composed has no inputs to hash. An embedder passes a hand-built one as a
// deployment default, and it must not answer as though it were identified.
func TestHandBuiltOverlayRefusesToIdentify(t *testing.T) {
	if got, ok := (Overlay{}).Identity(); ok {
		t.Errorf("a hand-built overlay identified as %q, want a refusal", got)
	}
}

// A design's, project's or pack's output-only fields say when or for whom it was stored, not what a
// read of it reads, so they leave the identity alone (agni issue 2293). A view folder rebuilt from
// the same blobs gives the design a new update_time, and without this every stored answer missed.
func TestOutputOnlyFieldsLeaveTheIdentity(t *testing.T) {
	cfg := digestResolver{digest: "sha256:cfg"}
	id := func(p *webapi.Project, d *webapi.Design, packs ...*webapi.PackRecord) string {
		t.Helper()
		o, err := overlayFor(context.Background(), cfg, nil, p, d, packs, &webapi.OverlayConfig{}, "house")
		if err != nil {
			t.Fatal(err)
		}
		v, ok := o.Identity()
		if !ok {
			t.Fatal("identity refused")
		}
		return v
	}
	pack := func() *webapi.PackRecord {
		return &webapi.PackRecord{Name: "packs/house", Uri: "mount://packs/house", Hash: "sha256:h"}
	}
	baseline := id(project("projects/p"), &webapi.Design{Name: "designs/d", Uri: "mount://uploads/d/1/x.kicad_sch"}, pack())

	stored := &webapi.Design{
		Name: "designs/d", Uri: "mount://uploads/d/1/x.kicad_sch",
		UpdateTime: timestamppb.Now(), ReadOnly: true, Revision: 3, Predecessor: "designs/c",
		Related:       []*webapi.RelatedDesign{{Design: "designs/pwr", Kind: webapi.RelatedKind_RELATED_KIND_INCORPORATES}},
		AccessSources: []string{"github://hw/board"}, RoutingKey: "12345",
	}
	withDesigns := project("projects/p")
	withDesigns.Designs = []string{"designs/d", "designs/e"}
	synced := pack()
	synced.UpdateTime = timestamppb.Now()
	synced.Source = &webapi.ArtifactSource{Mount: "packs", ReadTime: timestamppb.Now()}
	if got := id(withDesigns, stored, synced); got != baseline {
		t.Errorf("output-only fields moved the identity from %s to %s", baseline, got)
	}

	moved := pack()
	moved.Hash = "sha256:other"
	if got := id(project("projects/p"), &webapi.Design{Name: "designs/d", Uri: "mount://uploads/d/1/x.kicad_sch"}, moved); got == baseline {
		t.Error("a pack whose files changed kept the identity; its hash has to move it")
	}
}
