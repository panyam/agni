package corpusdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/datasheet/corpus"
	"github.com/panyam/agni/datasheet/folder"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// Import loads the corpus folder fsys holds into an empty store: its specs, its drafts, its listing
// and what it derived. The folder must load whole, as LoadSet loads it, and its index, when it has
// one, must match its specs, so a folder edited behind `agnids index` is refused rather than half
// imported. The store's generation starts at the folder's, so a reader that cached the folder knows
// to ask again only after the next publish.
func (c *Corpus) Import(ctx context.Context, fsys fs.FS) error {
	empty, err := c.Empty(ctx)
	if err != nil {
		return err
	}
	if !empty {
		return ErrNotEmpty
	}
	rows, err := folderListing(fsys)
	if err != nil {
		return err
	}
	prev, err := corpus.Read(fsys)
	if err != nil && !errors.Is(err, corpus.ErrNoIndex) {
		return err
	}
	built, changed, err := corpus.Refresh(fsys, prev)
	if err != nil {
		return err
	}
	if prev != nil && changed {
		return fmt.Errorf("%w; run `agnids index` over the folder first:\n  %s", corpus.ErrStale, strings.Join(corpus.Diff(prev, built), "\n  "))
	}
	drafts, err := folderDrafts(fsys)
	if err != nil {
		return err
	}
	// Everything is read and checked above, so a refusal writes nothing.
	for _, e := range built.Entries {
		data, err := fs.ReadFile(fsys, e.File)
		if err != nil {
			return err
		}
		if err := c.putSpec(ctx, specRecord{MPN: e.MPN, Manufacturer: e.Manufacturer, File: e.File, Hash: e.Hash, Text: string(data)}); err != nil {
			return err
		}
	}
	for key, data := range drafts {
		if err := c.st.Put(ctx, key, data); err != nil {
			return err
		}
	}
	for i, r := range rows {
		if err := c.putRow(ctx, i, r.GetPdf(), r); err != nil {
			return err
		}
	}
	if err := c.importDerived(ctx, fsys); err != nil {
		return err
	}
	return c.st.Put(ctx, generationKey, formatGeneration(max(built.Generation, 1)))
}

// folderListing reads and checks a folder's index.yaml, none when it has none.
func folderListing(fsys fs.FS) ([]*parampb.Datasheet, error) {
	data, err := fs.ReadFile(fsys, folder.IndexFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := folder.ParseIndex(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", folder.IndexFile, err)
	}
	if err := folder.CheckListing(rows); err != nil {
		return nil, fmt.Errorf("%s: %w", folder.IndexFile, err)
	}
	return rows, nil
}

// folderDrafts reads each draft file, byte for byte so its version is unchanged, by the record it
// goes in.
func folderDrafts(fsys fs.FS) (map[string][]byte, error) {
	entries, err := fs.ReadDir(fsys, corpus.DraftsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	from := map[string]string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), corpus.DraftSuffix) {
			continue
		}
		file := path.Join(corpus.DraftsDir, e.Name())
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, err
		}
		d, err := parseDraft(file, data)
		if err != nil {
			return nil, err
		}
		key := draftKey(d.GetMpn(), d.GetSpec().GetManufacturer())
		if other, ok := from[key]; ok {
			return nil, fmt.Errorf("%s and %s hold drafts for one part number and maker; remove one", other, file)
		}
		from[key] = file
		out[key] = data
	}
	return out, nil
}

// importDerived puts every file under the folder's derived/ at the same path.
func (c *Corpus) importDerived(ctx context.Context, fsys fs.FS) error {
	err := fs.WalkDir(fsys, derivedDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		return c.WriteDerived(ctx, p, data)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// putRow writes listing row r at position pos.
func (c *Corpus) putRow(ctx context.Context, pos int, pdf string, r *parampb.Datasheet) error {
	row, err := protojson.Marshal(r)
	if err != nil {
		return err
	}
	b, err := json.Marshal(listingRecord{Pos: pos, Row: row})
	if err != nil {
		return err
	}
	return c.st.Put(ctx, path.Join(listingDir, seg(pdf)), b)
}

// Export writes the corpus as the folder Import reads, through write: each spec at its file, the
// index at the store's generation, each draft at corpus.DraftFile's path, the listing as index.yaml
// when it has rows, and every derived file at its path.
func (c *Corpus) Export(ctx context.Context, write func(p string, data []byte) error) error {
	recs, err := c.specRecords(ctx)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if err := write(r.File, []byte(r.Text)); err != nil {
			return err
		}
	}
	ix, err := corpus.Build(specsFS(recs))
	if err != nil {
		return err
	}
	if ix.Generation, err = c.Generation(ctx); err != nil {
		return err
	}
	b, err := ix.Marshal()
	if err != nil {
		return err
	}
	if err := write(corpus.IndexFile, b); err != nil {
		return err
	}
	if err := c.exportDrafts(ctx, write); err != nil {
		return err
	}
	rows, err := c.Datasheets(ctx)
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		text, err := folder.MarshalIndex(rows)
		if err != nil {
			return err
		}
		if err := write(folder.IndexFile, text); err != nil {
			return err
		}
	}
	return c.exportDerived(ctx, derivedDir, write)
}

// exportDrafts writes each draft's bytes at the file a folder keeps it in.
func (c *Corpus) exportDrafts(ctx context.Context, write func(string, []byte) error) error {
	parts, err := c.st.List(ctx, draftsDir)
	if err != nil {
		return err
	}
	for _, p := range parts {
		if !p.Dir {
			continue
		}
		dir := path.Join(draftsDir, p.Name)
		es, err := c.st.List(ctx, dir)
		if err != nil {
			return err
		}
		for _, e := range es {
			if e.Dir {
				continue
			}
			key := path.Join(dir, e.Name)
			data, err := c.st.Get(ctx, key)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			d, err := parseDraft(key, data)
			if err != nil {
				return err
			}
			if err := write(corpus.DraftFile(d.GetMpn(), d.GetSpec().GetManufacturer()), data); err != nil {
				return err
			}
		}
	}
	return nil
}

// exportDerived writes every derived record under dir at its path.
func (c *Corpus) exportDerived(ctx context.Context, dir string, write func(string, []byte) error) error {
	es, err := c.st.List(ctx, dir)
	if err != nil {
		return err
	}
	for _, e := range es {
		p := path.Join(dir, e.Name)
		if e.Dir {
			if err := c.exportDerived(ctx, p, write); err != nil {
				return err
			}
			continue
		}
		data, err := c.st.Get(ctx, p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := write(p, data); err != nil {
			return err
		}
	}
	return nil
}
