package main

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// osProjectConfig is the OS-backed service.ConfigResolver: fshost.ConfigResolver over each mount's
// files (mountset.Table.FS). The CLI's loader reads the host filesystem, so it spells symbol libraries
// as host paths. A server's loader reads the served tree (servedHost), so with served set they are
// spelled as paths in that tree.
type osProjectConfig struct {
	mounts *mountset.Table
	served bool
}

// ResolveConfig loads what an AnalysisConfig's URIs point at. See fshost.ConfigResolver.
func (c *osProjectConfig) ResolveConfig(ctx context.Context, cfg *webapi.AnalysisConfig, namespace string) (service.ResolvedConfig, error) {
	list := c.mounts.List()
	ms := make([]fshost.Mount, 0, len(list))
	for _, m := range list {
		ms = append(ms, fshost.Mount{Name: m.Name, FS: c.mounts.FS(m)})
	}
	r := &fshost.ConfigResolver{Mounts: ms, Datasheets: osDatasheets(c.mounts.Resolve), Note: noteDatasheets}
	if !c.served {
		r.SymbolPath = func(u mounts.URI) (string, error) { return c.mounts.Resolve(u) }
	}
	return r.ResolveConfig(ctx, cfg, namespace)
}

// dir resolves a project-config URI to a host directory inside its mount.
func (c *osProjectConfig) dir(uri string) (string, error) {
	u, err := mounts.ParseURI(uri)
	if err != nil {
		return "", err
	}
	return c.mounts.Resolve(u)
}

// refuseProfilePathTheProjectOwns rejects a --profile-path naming a profiles directory that the
// design's own project already composes.
//
// The flag would load the project's own profiles a SECOND time under a second source name. The
// namespaces differ, so nothing collides and both copies run, reporting every profile finding twice.
// On the tutorial board that turned 15 findings into 18 and 201 considered subjects into 213 (agni
// issue 450). It refuses rather than dropping the duplicate, as --conventions does (see
// service/overlay.go).
//
// It returns nil for a design in NO project, a project declaring no profiles, or a flag naming
// somewhere else. It also returns nil when the project fails to resolve. Whichever call needs the
// project reports that failure.
func refuseProfilePathTheProjectOwns(ctx context.Context, designArg, profilePath string) error {
	_, p, err := cliResolveProject(ctx, designArg)
	if err != nil || p == nil {
		return nil
	}
	flagDir, err := filepath.Abs(profilePath)
	if err != nil {
		return nil
	}
	ws, err := workspace()
	if err != nil {
		return nil
	}
	cfg := &osProjectConfig{mounts: mountset.NewTable(ws.Mounts()...)}
	for _, uri := range p.GetConfig().GetProfileUris() {
		owned, err := cfg.dir(uri)
		if err != nil {
			continue
		}
		if filepath.Clean(owned) != filepath.Clean(flagDir) {
			continue
		}
		return fmt.Errorf("--profile-path %s names the profiles project %q already composes, so passing it would load them twice and report every profile finding twice; drop the flag",
			profilePath, p.GetName())
	}
	return nil
}
