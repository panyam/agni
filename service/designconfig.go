package service

import (
	"context"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// DesignConfig is the whole config a run on design d reads: the project's, with what it inherits
// through extends underneath, and the design's own on top. It is exported for a caller that checks a
// value against that config, as agni serve's datasheet relay does (agni issue 2696), so its answer
// cannot differ from what a run composes. A nil p is a design in no project, whose config is its own.
func DesignConfig(ctx context.Context, store ProjectStore, p *webapi.Project, d *webapi.Design) (*webapi.AnalysisConfig, error) {
	inherited, err := ResolveExtends(ctx, store, p)
	if err != nil {
		return nil, err
	}
	return mergeConfig(inherited, d.GetConfig()), nil
}

type configDesignKey struct{}

// WithConfigDesign says the config a ConfigResolver resolves under ctx is design d's, merged with
// its project's. Imagine the browser engine resolving a design's datasheet URL. Its config arrives
// under the project's namespace, and the host relays a URL only for the design whose config names
// it, so the resolver needs the design too (agni issue 2696).
func WithConfigDesign(ctx context.Context, d *webapi.Design) context.Context {
	return context.WithValue(ctx, configDesignKey{}, d)
}

// ConfigDesign is the design WithConfigDesign named, and nil for a config that is no design's, such
// as a request's or a project's own.
func ConfigDesign(ctx context.Context) *webapi.Design {
	d, _ := ctx.Value(configDesignKey{}).(*webapi.Design)
	return d
}
