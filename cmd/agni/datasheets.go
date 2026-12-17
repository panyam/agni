package main

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/datasheets"
	"github.com/panyam/agni/internal/fileurl"
)

// agnidsPath is --agnids, the binary a folder's datasheet service runs. Empty asks
// datasheets.FindAgnids.
var agnidsPath string

var (
	dsPoolOnce sync.Once
	dsPool     *datasheets.Pool
)

// datasheetPool is the one pool of datasheet services this process reads (agni issue 2523). Every
// project and flag naming one service shares its client, and a folder's agnids starts once. main
// closes it on the way out.
func datasheetPool() *datasheets.Pool {
	dsPoolOnce.Do(func() {
		dsPool = datasheets.NewPool(datasheets.Options{Agnids: agnidsPath, Token: os.Getenv(envToken), MaxAge: paramsMaxAge})
	})
	return dsPool
}

// closeDatasheets stops every local datasheet service this process started.
func closeDatasheets() {
	if dsPool != nil {
		_ = dsPool.Close()
	}
}

// osDatasheets opens a config's datasheet services for a host that reads its mounts from disk. A
// folder arrives as a mount:// URI, and resolve turns it into a host folder for agnids. A nil resolve
// serves no folder, as a server reading files a client uploaded, so each folder is left out and
// noted (agni issue 2523).
func osDatasheets(resolve func(mounts.URI) (string, error)) func(context.Context, string, []string, func(string)) (param.ParamProvider, error) {
	return func(ctx context.Context, _ string, uris []string, note func(string)) (param.ParamProvider, error) {
		var mapped []string
		for _, u := range uris {
			if !strings.HasPrefix(u, mounts.Scheme) {
				mapped = append(mapped, u)
				continue
			}
			if resolve == nil {
				note(u)
				continue
			}
			mu, err := mounts.ParseURI(u)
			if err != nil {
				return nil, err
			}
			host, err := resolve(mu)
			if err != nil {
				return nil, fmt.Errorf("datasheets %s: %w", u, err)
			}
			mapped = append(mapped, fileurl.FromPath(host))
		}
		return datasheetPool().Layer(ctx, param.CorpusProject, mapped)
	}
}

// datasheetNotesOut receives the lines for datasheet services a run leaves out, each once.
var (
	datasheetNotesOut  io.Writer = os.Stderr
	datasheetNotesSeen sync.Map
)

// noteDatasheets prints a left-out datasheet service's line once per process.
func noteDatasheets(line string) {
	if _, seen := datasheetNotesSeen.LoadOrStore(line, true); !seen {
		fmt.Fprintln(datasheetNotesOut, line)
	}
}

// datasheetsFlagHelp is the --datasheets help every command shares.
const datasheetsFlagHelp = "a datasheet service to read part facts from (repeatable): an http:// or https:// URL, or a folder of PartSpec textprotos, which agni serves with agnids. Services named here merge by parameter, so a later one fills a value an earlier one lacks for a part, and the earlier one's value wins where both have it. A design's project lists its own under datasheets:, and those merge the same way. A part the project's services have is read from them alone, ahead of these"

// flagDatasheets opens the services --datasheets names, as the shared corpus a run layers its
// project's under (agni issue 2523). A value with no scheme is a folder on this machine. Two or more
// services merge by parameter, the first one's value winning, so a workbench fills what a seeded
// folder lacks (agni issue 2706). It returns the corpus, nil for no values, and each service, so a
// server can watch their generations.
func flagDatasheets(ctx context.Context, values []string) (param.ParamProvider, []datasheets.Service, error) {
	if len(values) == 0 {
		return nil, nil, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var members []param.ParamProvider
	var services []datasheets.Service
	for _, v := range values {
		uri := strings.TrimSpace(v)
		if uri == "" {
			continue
		}
		if !strings.Contains(uri, "://") {
			abs, err := filepath.Abs(uri)
			if err != nil {
				return nil, nil, err
			}
			uri = fileurl.FromPath(abs)
		}
		svc, err := datasheetPool().Open(ctx, uri)
		if err != nil {
			return nil, nil, fmt.Errorf("--datasheets %s: %w", v, err)
		}
		services = append(services, svc)
		members = append(members, svc)
	}
	switch len(members) {
	case 0:
		return nil, nil, nil
	case 1:
		return members[0], services, nil
	}
	return param.Layered{{Name: param.CorpusShared, Provider: param.Merge(members...)}}, services, nil
}

// speclibCorpus reads every spec the services --datasheets names publish, for query --speclib (agni
// issue 2523). A part more than one service publishes merges by parameter, per maker, the first
// service's value winning, as a design's run reads them (agni issue 2706). It returns them with a
// name for the corpus: each folder's base name or each service's host.
func speclibCorpus(ctx context.Context, values []string) (param.ParamSet, string, error) {
	byMPN := map[string][]*parampb.PartSpec{}
	var order []string
	var names []string
	for _, v := range values {
		uri := strings.TrimSpace(v)
		name := filepath.Base(uri)
		if u, err := url.Parse(uri); err == nil && u.Host != "" {
			name = u.Host
		}
		if !strings.Contains(uri, "://") {
			abs, err := filepath.Abs(uri)
			if err != nil {
				return nil, "", err
			}
			uri = fileurl.FromPath(abs)
		}
		specs, err := datasheetPool().List(ctx, uri)
		if err != nil {
			return nil, "", fmt.Errorf("--datasheets %s: %w", v, err)
		}
		for _, s := range specs {
			k := param.MPNKey(s.GetMpn())
			if _, seen := byMPN[k]; !seen {
				order = append(order, k)
			}
			byMPN[k] = append(byMPN[k], s)
		}
		names = append(names, name)
	}
	set := param.ParamSet{}
	for _, k := range order {
		for _, s := range param.MergeEntries(byMPN[k]) {
			set.Seed(s)
		}
	}
	return set, strings.Join(names, ", "), nil
}
