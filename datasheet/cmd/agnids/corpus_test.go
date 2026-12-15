package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/datasheet/folder"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/corpus"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
)

// draftCorpus copies the tutorial project's params and turns ACME-LDO-1V8's published spec into a
// DRAFT in the corpus's store. A transcription is in that state before anyone publishes it. It
// returns the corpus directory.
func draftCorpus(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "params")
	if err := os.CopyFS(dir, os.DirFS("../../../examples/tutorial-project/params")); err != nil {
		t.Fatal(err)
	}
	published := filepath.Join(dir, "acme-ldo-1v8.textproto")
	b, err := os.ReadFile(published)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := param.Load(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(published); err != nil {
		t.Fatal(err)
	}
	d := &dsapi.Draft{Mpn: spec.GetMpn(), Spec: spec, DocumentUris: []string{"mount://ds/acme/ldo.pdf"}}
	if _, err := newOSDraftStore(dir).Save(context.Background(), d, ""); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runAgnids(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := rootCmd()
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(new(bytes.Buffer))
	err := cmd.Execute()
	return out.String(), err
}

// A draft is not seeded until it is published. Publishing writes the spec where LoadSet finds it, and
// every check reads through LoadSet. Publishing also records the spec in the index and keeps the
// draft.
func TestPublishedDraftIsSeededAndIndexed(t *testing.T) {
	dir := draftCorpus(t)
	if set, err := folder.LoadSet(os.DirFS(dir)); err != nil || set.Lookup("ACME-LDO-1V8") != nil {
		t.Fatalf("before publishing: err %v, or the draft was seeded", err)
	}
	out, err := runAgnids(t, "publish", "acme-ldo-1v8", "--corpus", dir)
	if err != nil || !strings.Contains(out, "published acme-ldo-1v8") || !strings.Contains(out, "index generation 2") {
		t.Fatalf("publish: %q, %v", out, err)
	}
	set, err := folder.LoadSet(os.DirFS(dir))
	if err != nil || set.Lookup("ACME-LDO-1V8") == nil {
		t.Fatalf("after publishing LoadSet does not seed the part: %v", err)
	}
	ix, err := corpus.Read(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	if e, ok := ix.Lookup("ACME-LDO-1V8"); !ok || e.File != "ACME-LDO-1V8.textproto" || len(ix.Entries) != 2 {
		t.Errorf("index after publishing = %+v", ix)
	}
	if _, found, _ := newOSDraftStore(dir).Get(context.Background(), "ACME-LDO-1V8", ""); !found {
		t.Error("publishing removed the draft, which is the start of the next edit")
	}
	if out, err := runAgnids(t, "publish", "ACME-LDO-1V8", "--corpus", dir); err != nil || !strings.Contains(out, "republished") {
		t.Errorf("publishing again: %q, %v", out, err)
	}
	if out, err := runAgnids(t, "index", dir, "--check"); err != nil {
		t.Errorf("index --check after publishing: %q, %v", out, err)
	}
}

// A refusal writes nothing, neither a spec nor an index. So a failed publish cannot leave behind a
// corpus that fails to load.
func TestRefusedPublishWritesNothing(t *testing.T) {
	dir := draftCorpus(t)
	empty := &dsapi.Draft{Mpn: "SEEDED-EMPTY", Spec: unprovenanced("SEEDED-EMPTY")}
	if _, err := newOSDraftStore(dir).Save(context.Background(), empty, ""); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadDir(dir)
	_, err := runAgnids(t, "publish", "SEEDED-EMPTY", "--corpus", dir)
	if err == nil || !strings.Contains(err.Error(), "not ready for the corpus") {
		t.Fatalf("an empty draft was not refused: %v", err)
	}
	after, _ := os.ReadDir(dir)
	if len(after) != len(before) {
		t.Errorf("a refused publish changed the corpus: %d entries before, %d after", len(before), len(after))
	}
}

// A corpus repository's CI runs --check. A missing or a stale index fails and says what to run, and a
// rebuild makes it pass.
// A corpus's listing is checked when its index is: a listing a server could not key fails the rebuild,
// names the problem, and writes no index. Without a listing, or with a good one, the rebuild runs
// (agni issue 2536).
func TestIndexRefusesAListingItCannotKey(t *testing.T) {
	dir := draftCorpus(t)
	good := "documents:\n  - pdf: acme/ldo.pdf\n    variants: [ACME-LDO-1V8]\n"
	twice := good + "  - pdf: acme/./ldo.pdf\n    variants: [ACME-LDO-1V8]\n"
	listing := filepath.Join(dir, folder.IndexFile)
	index := filepath.Join(dir, corpus.IndexFile)
	for name, yaml := range map[string]string{"no pdf": "documents:\n  - kind: datasheet\n", "a pdf listed twice": twice, "not yaml": "documents: ["} {
		if err := os.WriteFile(listing, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := runAgnids(t, "index", dir); err == nil || !strings.Contains(err.Error(), folder.IndexFile) {
			t.Errorf("%s: index = %v; want a refusal naming %s", name, err, folder.IndexFile)
		}
		if _, err := os.Stat(index); !os.IsNotExist(err) {
			t.Fatalf("%s: the refused rebuild wrote %s", name, corpus.IndexFile)
		}
	}
	if err := os.WriteFile(listing, []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := runAgnids(t, "index", dir); err != nil || !strings.Contains(out, "generation 2") {
		t.Errorf("with a good listing, index = %q, %v; want generation 2 (the control)", out, err)
	}
}

func TestIndexCheckCatchesAHandEdit(t *testing.T) {
	dir := draftCorpus(t)
	if _, err := runAgnids(t, "index", dir, "--check"); err == nil || !strings.Contains(err.Error(), "has no "+corpus.IndexFile) {
		t.Fatalf("an unindexed corpus passed --check: %v", err)
	}
	if out, err := runAgnids(t, "index", dir); err != nil || !strings.Contains(out, "generation 2") {
		t.Fatalf("index: %q, %v", out, err)
	}
	spec := filepath.Join(dir, "acme-buck-3v3.textproto")
	b, err := os.ReadFile(spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spec, append(b, []byte("\n# reviewed by hand\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = runAgnids(t, "index", dir, "--check")
	if err == nil || !strings.Contains(err.Error(), "changed ACME-BUCK-3V3") {
		t.Fatalf("--check missed a hand edit: %v", err)
	}
	if out, err := runAgnids(t, "index", dir); err != nil || !strings.Contains(out, "generation 3") {
		t.Fatalf("rebuild after the edit: %q, %v", out, err)
	}
	if _, err := runAgnids(t, "index", dir, "--check"); err != nil {
		t.Errorf("--check after a rebuild: %v", err)
	}
}

const pinMuxFixture = "../../../cmd/agni/testdata/pin-mux"

// muxCorpus returns an indexed corpus that publishes the KW47 spec with no alternates on its pins.
// It also returns the pin-mux reference that supplies those alternates.
func muxCorpus(t *testing.T) (dir, mux string) {
	t.Helper()
	dir = filepath.Join(t.TempDir(), "params")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(pinMuxFixture, "kw47.textproto"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "kw47.textproto"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runAgnids(t, "index", dir); err != nil {
		t.Fatal(err)
	}
	return dir, filepath.Join(pinMuxFixture, "kw47.pin_mux.yaml")
}

// Merging a mux table rewrites the file that already seeds the MPN, whatever its name. The corpus
// still holds one file per MPN, and the index records the new content.
func TestMergeMuxRewritesThePublishedSpec(t *testing.T) {
	dir, mux := muxCorpus(t)
	out, err := runAgnids(t, "merge-mux", mux, "--corpus", dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "merged into kw47.textproto for KW47; index generation 3") {
		t.Errorf("output: %q", out)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.textproto"))
	if len(files) != 1 {
		t.Fatalf("the corpus must still hold one spec file, got %v", files)
	}
	set, err := folder.LoadSet(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range set.Lookup("KW47").GetPins() {
		if len(p.Alternates) == 0 {
			t.Errorf("%s has no alternates after the merge", p.Id)
		}
	}
	if _, err := runAgnids(t, "index", dir, "--check"); err != nil {
		t.Errorf("the index must match the merged file: %v", err)
	}
}

// A second table adds to the first table's alternates. With --replace, a revision's alternates
// replace them instead.
func TestMergeMuxJoinsUnlessToldToReplace(t *testing.T) {
	dir, mux := muxCorpus(t)
	if _, err := runAgnids(t, "merge-mux", mux, "--corpus", dir); err != nil {
		t.Fatal(err)
	}
	revised := filepath.Join(t.TempDir(), "kw47-rev-b.pin_mux.yaml")
	if err := os.WriteFile(revised, []byte("mpn: KW47\npins: [{name: PTB3, numbers: [{package_ref: 48qfn, number: '1'}], alternates: [{name: PTB3}, {name: NEW_IN_REV_B}]}]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ptb3 := func() []string {
		t.Helper()
		set, err := folder.LoadSet(os.DirFS(dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range set.Lookup("KW47").GetPins() {
			if p.Id == "ptb3" {
				var out []string
				for _, a := range p.Alternates {
					out = append(out, a.Name)
				}
				return out
			}
		}
		t.Fatal("no ptb3")
		return nil
	}
	if _, err := runAgnids(t, "merge-mux", revised, "--corpus", dir); err != nil {
		t.Fatal(err)
	}
	if got := ptb3(); len(got) != 8 || got[0] != "ADC0_B13" || got[7] != "NEW_IN_REV_B" {
		t.Errorf("a second table joins the first, PTB3 once: %v", got)
	}
	if _, err := runAgnids(t, "merge-mux", revised, "--corpus", dir, "--replace"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(ptb3(), ","); got != "PTB3,NEW_IN_REV_B" {
		t.Errorf("--replace takes the revision's alternates alone, got %s", got)
	}
}

// An MPN the corpus does not seed is published from the reference alone, under SpecFileName.
func TestMergeMuxPublishesAnUnseededPart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "params")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	mux := filepath.Join(t.TempDir(), "kw47.pin_mux.yaml")
	if err := os.WriteFile(mux, []byte(`
mpn: KW47
docs: [{id: rm, title: KW47 Reference Manual Rev. 2}]
pins:
  - {id: ptb3, name: PTB3, alternates: [{name: PTB3}], prov: {doc_ref: rm, page: 58, method: hand, confidence: 1}}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runAgnids(t, "merge-mux", mux, "--corpus", dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "published KW47.textproto for KW47") {
		t.Errorf("output: %q", out)
	}
	if set, err := folder.LoadSet(os.DirFS(dir)); err != nil || set.Lookup("KW47") == nil {
		t.Errorf("the reference must be seeded: %v", err)
	}
}

// When Validate rejects a merge's result, the merge writes nothing and lists the problem.
func TestMergeMuxRefusesAnInvalidResultAndWritesNothing(t *testing.T) {
	dir, _ := muxCorpus(t)
	before, err := os.ReadFile(filepath.Join(dir, "kw47.textproto"))
	if err != nil {
		t.Fatal(err)
	}
	ix, err := os.ReadFile(filepath.Join(dir, corpus.IndexFile))
	if err != nil {
		t.Fatal(err)
	}
	mux := filepath.Join(t.TempDir(), "bad.pin_mux.yaml")
	if err := os.WriteFile(mux, []byte("mpn: KW47\npins: [{id: ptd0, name: PTD0, alternates: [{name: PTD0}]}]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = runAgnids(t, "merge-mux", mux, "--corpus", dir)
	if err == nil || !strings.Contains(err.Error(), "ptd0: no prov") {
		t.Fatalf("want the missing prov named, got %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "kw47.textproto"))
	ixAfter, _ := os.ReadFile(filepath.Join(dir, corpus.IndexFile))
	if !bytes.Equal(before, after) || !bytes.Equal(ix, ixAfter) {
		t.Errorf("a refused merge changed the corpus")
	}
}

// A corpus folder loads into --store and comes back out as the same files.
func TestCorpusImportAndExportRoundTripThroughTheStore(t *testing.T) {
	src := filepath.Join(t.TempDir(), "params")
	if err := os.CopyFS(src, os.DirFS("../../../examples/tutorial-project/params")); err != nil {
		t.Fatal(err)
	}
	if _, err := runAgnids(t, "index", src); err != nil {
		t.Fatal(err)
	}
	store := "sqlite://" + filepath.Join(t.TempDir(), "agni.db")
	out, err := runAgnids(t, "corpus", "import", src, "--store", store)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "imported") {
		t.Errorf("import said %q", out)
	}
	if _, err := runAgnids(t, "corpus", "import", src, "--store", store); err == nil {
		t.Error("a second import into one store succeeded")
	}
	dst := filepath.Join(t.TempDir(), "out")
	if _, err := runAgnids(t, "corpus", "export", dst, "--store", store); err != nil {
		t.Fatal(err)
	}
	want, got := treeOf(t, src), treeOf(t, dst)
	if len(want) == 0 {
		t.Fatal("the source corpus has no files")
	}
	for p, data := range want {
		if got[p] != data {
			t.Errorf("%s did not come back unchanged", p)
		}
	}
	if len(got) != len(want) {
		t.Errorf("export wrote %d files, the source has %d", len(got), len(want))
	}
	if _, err := runAgnids(t, "corpus", "export", dst, "--store", store); err == nil {
		t.Error("an export over a folder with files in it succeeded")
	}
}

// treeOf reads every file under dir by its slash path.
func treeOf(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// The folder driver keeps its write locks in .goapplib-locks/.
		if strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
