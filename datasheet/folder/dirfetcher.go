package folder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sync"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// CorpusIndexFile is the index a published corpus keeps beside its specs. DirFetcher reads only its
// generation. The datasheet module writes it, and LoadSet never reads it as a spec.
const CorpusIndexFile = "corpus.index.json"

// DirFetcher is a Fetcher over a folder of PartSpec textprotos, such as a project's params/ or a
// published corpus (agni issue 2474). It stands in for a datasheet service, so `agni serve
// --params-url` and the viewer can run end to end with no datasheet module, and a test can drive
// Remote's demand path against real files.
//
// A folder with a corpus.index.json answers at the index's generation, and DirFetcher reloads the
// specs whenever that generation moves, so a spec published into the folder reaches the next fetch.
// A folder without one answers at generation 1 and is read once.
//
// It counts BatchGet and Generation calls, so a test can tell a cache hit from a fetch.
type DirFetcher struct {
	fsys fs.FS

	mu         sync.Mutex
	gen        uint64
	specs      param.ParamSet
	batchCalls int
	genCalls   int
}

// NewDirFetcher loads fsys once, so a folder that does not load fails here, by file, rather than on
// the first fetch.
func NewDirFetcher(fsys fs.FS) (*DirFetcher, error) {
	d := &DirFetcher{fsys: fsys}
	if err := d.refresh(); err != nil {
		return nil, err
	}
	return d, nil
}

// BatchGet returns the spec for each MPN the folder seeds, matched case-insensitively, at the
// generation it read them at. An MPN with no spec is absent.
func (d *DirFetcher) BatchGet(_ context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.batchCalls++
	if err := d.refresh(); err != nil {
		return nil, 0, err
	}
	var out []*parampb.PartSpec
	for _, m := range mpns {
		out = append(out, d.specs.Candidates(m)...)
	}
	return out, d.gen, nil
}

// List returns every spec the folder seeds, at the generation it read them at.
func (d *DirFetcher) List(context.Context) ([]*parampb.PartSpec, uint64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.refresh(); err != nil {
		return nil, 0, err
	}
	return d.specs.AllSpecs(), d.gen, nil
}

// Generation returns the folder's generation, its index's or UnindexedGeneration without one.
func (d *DirFetcher) Generation(context.Context) (uint64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.genCalls++
	if err := d.refresh(); err != nil {
		return 0, err
	}
	return d.gen, nil
}

// Calls returns how many times BatchGet and Generation were called.
func (d *DirFetcher) Calls() (batch, generation int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.batchCalls, d.genCalls
}

// refresh reads the index's generation, and reloads the specs when it moved or none are loaded yet.
func (d *DirFetcher) refresh() error {
	gen, err := indexGeneration(d.fsys)
	if err != nil {
		return err
	}
	if d.specs != nil && gen == d.gen {
		return nil
	}
	set, err := LoadSet(d.fsys)
	if err != nil {
		return err
	}
	d.specs, d.gen = set, gen
	return nil
}

// UnindexedGeneration is the generation a reader answers for a corpus with no index. The first index
// written into such a corpus starts past it, so a reader's cached answer goes stale (agni issue 2515).
const UnindexedGeneration uint64 = 1

// indexGeneration is the generation in the folder's corpus.index.json, or UnindexedGeneration when it
// has none.
func indexGeneration(fsys fs.FS) (uint64, error) {
	data, err := fs.ReadFile(fsys, CorpusIndexFile)
	if errors.Is(err, fs.ErrNotExist) {
		return UnindexedGeneration, nil
	}
	if err != nil {
		return 0, err
	}
	var ix struct {
		Generation uint64 `json:"generation"`
	}
	if err := json.Unmarshal(data, &ix); err != nil {
		return 0, fmt.Errorf("%s: %w", CorpusIndexFile, err)
	}
	return ix.Generation, nil
}
