package corpusdb

import (
	"errors"
	"maps"
	"os"
	"path"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/datasheet/corpus"
	"github.com/panyam/agni/datasheet/folder"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/records"
)

// corpusFolder is a corpus folder as agnids leaves one: two specs and their index at generation 7, a
// draft, a listing and a derived doc-IR with an annotation.
func corpusFolder(t *testing.T) fstest.MapFS {
	t.Helper()
	m := fstest.MapFS{}
	for file, fixture := range map[string]string{"LM1117.textproto": "lm1117.textproto", "ti/BSS138.textproto": "bss138.textproto"} {
		b, err := os.ReadFile("../../core/param/testdata/" + fixture)
		if err != nil {
			t.Fatal(err)
		}
		m[file] = &fstest.MapFile{Data: b}
	}
	ix, err := corpus.Build(m)
	if err != nil {
		t.Fatal(err)
	}
	ix.Generation = 7
	b, err := ix.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	m[corpus.IndexFile] = &fstest.MapFile{Data: b}
	spec := fixture(t, "txb0104.textproto")
	draft, err := marshalDraft(&dsapi.Draft{Mpn: spec.GetMpn(), DocumentUris: []string{"ds/txb0104.pdf"}, Spec: spec})
	if err != nil {
		t.Fatal(err)
	}
	m[corpus.DraftFile(spec.GetMpn(), spec.GetManufacturer())] = &fstest.MapFile{Data: draft}
	listing, err := folder.MarshalIndex([]*parampb.Datasheet{
		{Pdf: "ti/lm1117.pdf", Title: "LM1117", Variants: []string{"LM1117"}},
		{Pdf: "ti/bss138.pdf", Variants: []string{"BSS138"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	m[folder.IndexFile] = &fstest.MapFile{Data: listing}
	m["derived/0123abcd/doc.txtpb"] = &fstest.MapFile{Data: []byte("pages {}\n")}
	m["derived/0123abcd/annotations/alice.json"] = &fstest.MapFile{Data: []byte("{}\n")}
	return m
}

func TestExportGivesBackTheFolderImportRead(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		in := corpusFolder(t)
		if err := openCorpus(t, open()).Import(ctx, in); err != nil {
			t.Fatal(err)
		}
		c := openCorpus(t, open())
		if gen, _ := c.Generation(ctx); gen != 7 {
			t.Errorf("the imported corpus is at generation %d, want the folder's 7", gen)
		}
		if got, _, err := c.BatchGet(ctx, []string{"BSS138", "LM1117"}); err != nil || len(got) != 2 {
			t.Errorf("BatchGet after the import = %d specs, %v; want 2", len(got), err)
		}
		out := fstest.MapFS{}
		if err := c.Export(ctx, func(p string, data []byte) error {
			out[p] = &fstest.MapFile{Data: data}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		files := slices.Sorted(maps.Keys(in))
		if got := slices.Sorted(maps.Keys(out)); !slices.Equal(got, files) {
			t.Fatalf("Export wrote %v, want %v", got, files)
		}
		for _, f := range files {
			if string(out[f].Data) != string(in[f].Data) {
				t.Errorf("%s changed on the round trip:\n%s\nwant\n%s", f, out[f].Data, in[f].Data)
			}
		}
	})
}

func TestImportRefusesAStaleIndexAndAStoreWithACorpus(t *testing.T) {
	backends(t, func(t *testing.T, open func() records.Store) {
		ctx := t.Context()
		stale := corpusFolder(t)
		delete(stale, "ti/BSS138.textproto")
		c := openCorpus(t, open())
		if err := c.Import(ctx, stale); !errors.Is(err, corpus.ErrStale) {
			t.Errorf("a folder whose index names a missing spec imported: %v", err)
		}
		if empty, err := c.Empty(ctx); err != nil || !empty {
			t.Errorf("a refused import left the store holding a corpus: empty = %v, %v", empty, err)
		}
		twice := corpusFolder(t)
		for f, data := range twice {
			if path.Dir(f) == corpus.DraftsDir {
				twice[path.Join(corpus.DraftsDir, "copy"+corpus.DraftSuffix)] = data
			}
		}
		if err := c.Import(ctx, twice); err == nil {
			t.Error("a folder with two files for one draft imported")
		}
		if empty, err := c.Empty(ctx); err != nil || !empty {
			t.Errorf("a refused draft left the store holding a corpus: empty = %v, %v", empty, err)
		}
		if err := c.Import(ctx, corpusFolder(t)); err != nil {
			t.Fatal(err)
		}
		if err := c.Import(ctx, corpusFolder(t)); !errors.Is(err, ErrNotEmpty) {
			t.Errorf("a second import = %v, want ErrNotEmpty", err)
		}
	})
}
