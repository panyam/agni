package service

import (
	"context"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/readers/formats"
)

// wiresLoader is a sizedLoader whose geometry read records the design its Loader was handed to
// take the net solve from.
type wiresLoader struct {
	sizedLoader
	wiresFrom []bool
}

func (l *wiresLoader) Geometry(ctx context.Context, _ mounts.URI, _ string, _ bool, opts ...ReadOption) (*geom.SchematicGeometry, error) {
	l.wiresFrom = append(l.wiresFrom, LoaderIn(ctx, &formats.Loader{}, opts...).WiresFrom != nil)
	return &geom.SchematicGeometry{}, nil
}

// A cached geometry read hands the host's Loader the design's kept parse, so the read takes the net
// solve from it. Before the design is read there is no parse, and the geometry read gets none and
// reads nothing more to find one (agni issue 2136).
func TestAGeometryReadTakesTheKeptParsesSolve(t *testing.T) {
	host := &wiresLoader{sizedLoader: sizedLoader{input: 1, design: sizedDesign(10)}}
	l := NewCachingLoader(host, NewDesignCache(10))
	ctx := context.Background()
	uri := mounts.URI{Mount: "m", Path: "d.kicad_sch"}
	if _, err := l.Geometry(ctx, uri, "faithful", false); err != nil {
		t.Fatal(err)
	}
	if host.reads != 0 {
		t.Errorf("a geometry read with no kept parse read the design %d times", host.reads)
	}
	if _, err := l.Design(ctx, uri); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Geometry(ctx, uri, "faithful", false); err != nil {
		t.Fatal(err)
	}
	if want := []bool{false, true}; len(host.wiresFrom) != 2 || host.wiresFrom[0] != want[0] || host.wiresFrom[1] != want[1] {
		t.Errorf("the geometry reads were handed a parse %v, want %v", host.wiresFrom, want)
	}
}
