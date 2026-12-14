package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/internal/datasheets"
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
func osDatasheets(resolve func(mounts.URI) (string, error)) func(context.Context, []string, func(string)) (param.ParamProvider, error) {
	return func(ctx context.Context, uris []string, note func(string)) (param.ParamProvider, error) {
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
			mapped = append(mapped, "file://"+filepath.ToSlash(host))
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
