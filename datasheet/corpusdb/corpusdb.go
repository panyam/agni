// Package corpusdb keeps a datasheet corpus as records in --store (agni issue 2537), beside the
// tokens, accounts and marks a team's install already keeps there. A corpus folder, the layout
// package corpus describes, stays the interchange format: Import loads one and Export writes one
// back.
//
// The corpus's records sit under these keys, each below the store the caller hands in:
//
//	specs/{file}                    one published PartSpec, under the file a folder holds it in
//	generation                      the corpus generation, which every publish and listing moves
//	drafts/{mpn}/{maker}            one workbench draft, "_" for the maker when it names none
//	listing/{pdf}                   one listing row, keyed by its pdf as CheckListing requires
//	derived/{pdf sha256}/{file...}  the doc-IR and annotations derived from one PDF
//
// Each key segment taken from a name is escaped (seg), so a part number with a slash stays one
// segment.
//
// The records store writes one key at a time. So a publish claims the next generation first, then
// writes its spec stamped with that generation, then moves the generation once more. A reader that
// cached its answer at the claimed generation asks again after the second move. A crash before the
// second move leaves a spec stamped at the current generation, and Open moves it past the stamp.
package corpusdb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/corpus"
	"github.com/panyam/agni/datasheet/dsservice"
	"github.com/panyam/agni/datasheet/folder"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// Kind is the --store kind a corpus lives under.
const Kind = "corpus"

const (
	specsDir      = "specs"
	draftsDir     = "drafts"
	listingDir    = "listing"
	derivedDir    = "derived"
	generationKey = "generation"
	noMaker       = "_"
)

// publishAttempts is how often a publish starts over after another writer moved the generation
// between its read and its claim.
const publishAttempts = 8

// ErrNotEmpty is an Import into a store that already holds a corpus.
var ErrNotEmpty = errors.New("the store already holds a corpus")

// Corpus is a datasheet corpus in a records store. It answers PartSpecService as a param.Fetcher and
// param.Lister, the workbench as a dsservice.DraftStore, and the listing as a param.Listing. It is
// safe for concurrent use, and several processes may share one store.
type Corpus struct {
	st records.Store
	// parts and refs keep each derived file but an annotation (WithParts). Nil keeps none.
	parts blobs.Store
	refs  *service.BlobRefStore

	mu    sync.Mutex
	gen   uint64
	set   param.ParamSet
	specs []*parampb.PartSpec
}

// specRecord is a published spec as its record holds it. Text is the spec's textproto, byte for byte
// what a folder holds in File, so Export writes it back unchanged.
type specRecord struct {
	MPN          string `json:"mpn"`
	Manufacturer string `json:"manufacturer,omitempty"`
	File         string `json:"file"`
	Hash         string `json:"hash"`
	// Generation is the generation the publish claimed, or zero for a spec Import loaded.
	Generation uint64 `json:"generation"`
	Text       string `json:"text"`
}

// listingRecord is one listing row and its place in the listing, since rows keep the order they
// were put in.
type listingRecord struct {
	Pos int             `json:"pos"`
	Row json.RawMessage `json:"row"`
}

// Open returns the corpus st holds, st being the store's Kind. It moves the generation past any spec
// a crashed publish stamped, so a reader's cache never outlives that spec.
func Open(ctx context.Context, st records.Store) (*Corpus, error) {
	c := &Corpus{st: st}
	recs, err := c.specRecords(ctx)
	if err != nil {
		return nil, err
	}
	var stamped uint64
	for _, r := range recs {
		stamped = max(stamped, r.Generation)
	}
	if stamped == 0 {
		return c, nil
	}
	err = records.Update(ctx, st, generationKey, func(old []byte, _ bool) ([]byte, error) {
		g, err := parseGeneration(old)
		if err != nil || g > stamped {
			return nil, err
		}
		return formatGeneration(stamped + 1), nil
	})
	return c, err
}

// Empty reports whether the store holds no corpus yet: no generation and no spec.
func (c *Corpus) Empty(ctx context.Context) (bool, error) {
	if _, err := c.st.Get(ctx, generationKey); err == nil {
		return false, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	es, err := c.st.List(ctx, specsDir)
	return len(es) == 0, err
}

// Generation implements param.Fetcher. A corpus nothing was published into is at generation 1, as
// a folder with no index is.
func (c *Corpus) Generation(ctx context.Context) (uint64, error) {
	b, err := c.st.Get(ctx, generationKey)
	if errors.Is(err, fs.ErrNotExist) {
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	return parseGeneration(b)
}

// BatchGet implements param.Fetcher: every maker's spec for each MPN, as a folder answers it.
func (c *Corpus) BatchGet(ctx context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	set, _, gen, err := c.load(ctx)
	if err != nil {
		return nil, 0, err
	}
	var out []*parampb.PartSpec
	seen := map[*parampb.PartSpec]bool{}
	for _, m := range mpns {
		for _, s := range set.Candidates(m) {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out, gen, nil
}

// List implements param.Lister.
func (c *Corpus) List(ctx context.Context) ([]*parampb.PartSpec, uint64, error) {
	_, specs, gen, err := c.load(ctx)
	return specs, gen, err
}

// load returns the published specs as of the current generation, reading them again only when the
// generation moved since the last load.
func (c *Corpus) load(ctx context.Context) (param.ParamSet, []*parampb.PartSpec, uint64, error) {
	gen, err := c.Generation(ctx)
	if err != nil {
		return nil, nil, 0, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.set != nil && c.gen == gen {
		return c.set, c.specs, gen, nil
	}
	recs, err := c.specRecords(ctx)
	if err != nil {
		return nil, nil, 0, err
	}
	set, err := folder.LoadSet(specsFS(recs))
	if err != nil {
		return nil, nil, 0, err
	}
	c.set, c.specs, c.gen = set, set.AllSpecs(), gen
	return c.set, c.specs, gen, nil
}

// specRecords reads every published spec's record.
func (c *Corpus) specRecords(ctx context.Context) ([]specRecord, error) {
	es, err := c.st.List(ctx, specsDir)
	if err != nil {
		return nil, err
	}
	out := make([]specRecord, 0, len(es))
	for _, e := range es {
		if e.Dir {
			continue
		}
		b, err := c.st.Get(ctx, path.Join(specsDir, e.Name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var r specRecord
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, fmt.Errorf("spec record %s: %w", e.Name, err)
		}
		out = append(out, r)
	}
	return out, nil
}

// specsFS is the specs as the folder that would hold them, for the walk package corpus and LoadSet
// make.
func specsFS(recs []specRecord) fstest.MapFS {
	m := fstest.MapFS{}
	for _, r := range recs {
		m[r.File] = &fstest.MapFile{Data: []byte(r.Text)}
	}
	return m
}

// PublishSpec validates spec into the corpus as `agnids publish` and PublishDraft do. A refusal is a
// *corpus.PromoteError.
func (c *Corpus) PublishSpec(ctx context.Context, spec *parampb.PartSpec) (*corpus.Promoted, error) {
	return c.publish(ctx, func(fsys fs.FS, prev *corpus.Index) (*corpus.Promoted, error) {
		return corpus.PromoteSpec(spec, fsys, prev)
	})
}

// MergeMux merges a pin-mux reference into the corpus, as corpus.MergeMux decides it.
func (c *Corpus) MergeMux(ctx context.Context, mux []byte, opts param.PinMuxMerge) (*corpus.Promoted, error) {
	return c.publish(ctx, func(fsys fs.FS, prev *corpus.Index) (*corpus.Promoted, error) {
		return corpus.MergeMux(mux, opts, fsys, prev)
	})
}

// publish asks decide what to write over the specs as they stand, checks that the corpus still
// loads with it, and writes it. The new spec's record is stamped with the generation the publish
// claims, and the generation moves once more after it, as the package comment says.
func (c *Corpus) publish(ctx context.Context, decide func(fs.FS, *corpus.Index) (*corpus.Promoted, error)) (*corpus.Promoted, error) {
	for range publishAttempts {
		before, ver, err := c.st.Read(ctx, generationKey)
		exists := err == nil
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		gen, err := parseGeneration(before)
		if err != nil {
			return nil, err
		}
		recs, err := c.specRecords(ctx)
		if err != nil {
			return nil, err
		}
		fsys := specsFS(recs)
		p, err := decide(fsys, &corpus.Index{Generation: gen})
		if err != nil {
			return nil, err
		}
		after := maps.Clone(fsys)
		after[p.File] = &fstest.MapFile{Data: p.Text}
		if _, err := folder.LoadSet(after); err != nil {
			return nil, fmt.Errorf("the corpus would stop loading with %s, so it was not written: %w", p.File, err)
		}
		claimed := gen + 1
		if exists {
			err = c.st.Replace(ctx, generationKey, formatGeneration(claimed), ver)
		} else {
			err = c.st.Create(ctx, generationKey, formatGeneration(claimed))
		}
		if errors.Is(err, records.ErrConflict) || errors.Is(err, fs.ErrExist) || (exists && errors.Is(err, fs.ErrNotExist)) {
			continue
		}
		if err != nil {
			return nil, err
		}
		rec := specRecord{MPN: p.Spec.GetMpn(), Manufacturer: p.Spec.GetManufacturer(), File: p.File, Hash: corpus.VersionOf(p.Text), Generation: claimed, Text: string(p.Text)}
		if err := c.putSpec(ctx, rec); err != nil {
			return nil, err
		}
		if p.Index.Generation, err = c.bump(ctx); err != nil {
			return nil, fmt.Errorf("%s was written but the generation did not move past it; the next start moves it: %w", p.File, err)
		}
		return p, nil
	}
	return nil, fmt.Errorf("%w: the corpus kept changing while publishing; try again", dsservice.ErrConflict)
}

// putSpec writes a spec's record.
func (c *Corpus) putSpec(ctx context.Context, r specRecord) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return c.st.Put(ctx, path.Join(specsDir, seg(r.File)), b)
}

// bump moves the generation by one and returns it.
func (c *Corpus) bump(ctx context.Context) (uint64, error) {
	var next uint64
	err := records.Update(ctx, c.st, generationKey, func(old []byte, _ bool) ([]byte, error) {
		g, err := parseGeneration(old)
		if err != nil {
			return nil, err
		}
		next = max(g, 1) + 1
		return formatGeneration(next), nil
	})
	return next, err
}

// Get implements dsservice.DraftStore. With a maker it is that maker's draft, or the part number's
// own when it names the same maker. With none it is the draft naming no maker, else the part number's
// only draft. Several makers' drafts with none named is an invalid argument.
func (c *Corpus) Get(ctx context.Context, mpn, maker string) (*dsapi.Draft, bool, error) {
	_, d, err := c.locateDraft(ctx, mpn, maker)
	return d, d != nil, err
}

// locateDraft finds the draft Get means, and the key it is at, or the key a new one goes at.
func (c *Corpus) locateDraft(ctx context.Context, mpn, maker string) (string, *dsapi.Draft, error) {
	plain := draftKey(mpn, "")
	if maker != "" {
		own := draftKey(mpn, maker)
		if d, err := c.readDraft(ctx, own); d != nil || err != nil {
			return own, d, err
		}
		// A draft under the MPN alone is the maker's when it names that maker, or names none yet,
		// as Start draft leaves it, so the maker a later save names lands in it (agni issue 2633).
		d, err := c.readDraft(ctx, plain)
		if have := d.GetSpec().GetManufacturer(); d != nil && (strings.TrimSpace(have) == "" || param.SameMaker(have, maker)) {
			return plain, d, nil
		}
		return own, nil, err
	}
	if d, err := c.readDraft(ctx, plain); d != nil || err != nil {
		return plain, d, err
	}
	dir := path.Dir(plain)
	es, err := c.st.List(ctx, dir)
	if err != nil {
		return "", nil, err
	}
	var key string
	var found *dsapi.Draft
	for _, e := range es {
		if e.Dir {
			continue
		}
		d, err := c.readDraft(ctx, path.Join(dir, e.Name))
		if err != nil {
			return "", nil, err
		}
		if d == nil {
			continue
		}
		if found != nil {
			return "", nil, fmt.Errorf("%w: %q has drafts from %s and %s; name the manufacturer", service.ErrInvalidArgument, mpn, found.GetSpec().GetManufacturer(), d.GetSpec().GetManufacturer())
		}
		key, found = path.Join(dir, e.Name), d
	}
	if found == nil {
		return plain, nil, nil
	}
	return key, found, nil
}

// readDraft reads the draft at key, with its version set, or nil when there is none.
func (c *Corpus) readDraft(ctx context.Context, key string) (*dsapi.Draft, error) {
	b, err := c.st.Get(ctx, key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseDraft(key, b)
}

func parseDraft(key string, b []byte) (*dsapi.Draft, error) {
	d := &dsapi.Draft{}
	if err := protojson.Unmarshal(b, d); err != nil {
		return nil, fmt.Errorf("draft %s: %w", key, err)
	}
	d.Version = corpus.VersionOf(b)
	return d, nil
}

// ListByDocument implements dsservice.DraftStore. An empty documentURI lists every draft.
func (c *Corpus) ListByDocument(ctx context.Context, documentURI string) ([]*dsapi.Draft, error) {
	all, err := c.drafts(ctx)
	if err != nil {
		return nil, err
	}
	var out []*dsapi.Draft
	for _, d := range all {
		if documentURI == "" || slices.Contains(d.GetDocumentUris(), documentURI) {
			out = append(out, d)
		}
	}
	return out, nil
}

// drafts returns every draft, ordered by MPN.
func (c *Corpus) drafts(ctx context.Context) ([]*dsapi.Draft, error) {
	parts, err := c.st.List(ctx, draftsDir)
	if err != nil {
		return nil, err
	}
	var out []*dsapi.Draft
	for _, p := range parts {
		if !p.Dir {
			continue
		}
		dir := path.Join(draftsDir, p.Name)
		es, err := c.st.List(ctx, dir)
		if err != nil {
			return nil, err
		}
		for _, e := range es {
			if e.Dir {
				continue
			}
			d, err := c.readDraft(ctx, path.Join(dir, e.Name))
			if err != nil {
				return nil, err
			}
			if d != nil {
				out = append(out, d)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToUpper(out[i].GetMpn()) < strings.ToUpper(out[j].GetMpn()) })
	return out, nil
}

// Save implements dsservice.DraftStore. The draft's version is the content hash of its record, as a
// folder's draft file has it, and the record's own version guards the write, so two servers saving
// one draft can't both pass the check.
func (c *Corpus) Save(ctx context.Context, d *dsapi.Draft, baseVersion string) (string, error) {
	key, _, err := c.locateDraft(ctx, d.GetMpn(), d.GetSpec().GetManufacturer())
	if err != nil {
		return "", err
	}
	cur, ver, err := c.st.Read(ctx, key)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	curVersion := ""
	if exists {
		curVersion = corpus.VersionOf(cur)
	}
	if curVersion != baseVersion {
		return "", dsservice.ErrConflict
	}
	out, err := marshalDraft(d)
	if err != nil {
		return "", err
	}
	if exists {
		err = c.st.Replace(ctx, key, out, ver)
	} else {
		err = c.st.Create(ctx, key, out)
	}
	if errors.Is(err, records.ErrConflict) || errors.Is(err, fs.ErrExist) || (exists && errors.Is(err, fs.ErrNotExist)) {
		return "", dsservice.ErrConflict
	}
	if err != nil {
		return "", err
	}
	return corpus.VersionOf(out), nil
}

// marshalDraft is a draft's stored bytes, as a folder's draft file holds them: indented protojson
// with no version.
func marshalDraft(d *dsapi.Draft) ([]byte, error) {
	stored := proto.Clone(d).(*dsapi.Draft)
	stored.Version = ""
	return protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(stored)
}

// Publish implements dsservice.DraftStore.
func (c *Corpus) Publish(ctx context.Context, mpn, maker string) (*dsservice.Published, error) {
	d, found, err := c.Get(ctx, mpn, maker)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w: no draft for %q", service.ErrNotFound, mpn)
	}
	p, err := c.PublishSpec(ctx, d.GetSpec())
	var pe *corpus.PromoteError
	if errors.As(err, &pe) {
		return nil, &dsservice.PublishRefused{Reason: pe.Reason, Problems: pe.Problems}
	}
	if err != nil {
		return nil, err
	}
	return &dsservice.Published{Replaced: p.Replaces, Generation: p.Index.Generation}, nil
}

// PutListing implements dsservice.DraftStore. It replaces the listing with rows, then moves the
// generation, so a server caching resolutions asks again.
func (c *Corpus) PutListing(ctx context.Context, rows []*parampb.Datasheet) (uint64, error) {
	if err := folder.CheckListing(rows); err != nil {
		return 0, fmt.Errorf("%w: %w", service.ErrInvalidArgument, err)
	}
	keep := map[string]bool{}
	for i, r := range rows {
		keep[path.Join(listingDir, seg(r.GetPdf()))] = true
		if err := c.putRow(ctx, i, r.GetPdf(), r); err != nil {
			return 0, err
		}
	}
	es, err := c.st.List(ctx, listingDir)
	if err != nil {
		return 0, err
	}
	for _, e := range es {
		if key := path.Join(listingDir, e.Name); !e.Dir && !keep[key] {
			if err := c.st.Delete(ctx, key); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return 0, err
			}
		}
	}
	return c.bump(ctx)
}

// Datasheets implements param.Listing: every row, in the order PutListing was given them.
func (c *Corpus) Datasheets(ctx context.Context) ([]*parampb.Datasheet, error) {
	es, err := c.st.List(ctx, listingDir)
	if err != nil {
		return nil, err
	}
	type placed struct {
		pos int
		row *parampb.Datasheet
	}
	var all []placed
	for _, e := range es {
		if e.Dir {
			continue
		}
		b, err := c.st.Get(ctx, path.Join(listingDir, e.Name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var r listingRecord
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, fmt.Errorf("listing record %s: %w", e.Name, err)
		}
		row := &parampb.Datasheet{}
		if err := protojson.Unmarshal(r.Row, row); err != nil {
			return nil, fmt.Errorf("listing record %s: %w", e.Name, err)
		}
		all = append(all, placed{r.Pos, row})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].pos < all[j].pos })
	out := make([]*parampb.Datasheet, len(all))
	for i, p := range all {
		out[i] = p.row
	}
	return out, nil
}

// ErrNoParts is a doc-IR written to a corpus with no parts store to hold it. A doc-IR runs to
// megabytes, so it never goes in the records store (agni issue 2537).
var ErrNoParts = errors.New("this corpus keeps no doc-IR: start agnids with --answers-store, where a doc-IR goes as a part")

// WithParts keeps each derived file other than an annotation as a part in parts, under its hash, and
// records the part in refs, so agni serve's sweep keeps it. The derived file's record then holds only
// the part's hash.
func (c *Corpus) WithParts(parts blobs.Store, refs *service.BlobRefStore) *Corpus {
	c.parts, c.refs = parts, refs
	return c
}

// derivedRecord is a derived file's record: the part holding its bytes, or, for an annotation, its
// bytes.
type derivedRecord struct {
	Part string `json:"part,omitempty"`
	Data []byte `json:"data,omitempty"`
}

// inRecord says whether the derived file at p stays in its record: an author's annotations, a few
// kilobytes of JSON. Anything else, such as a doc-IR, is a part.
func inRecord(p string) bool { return strings.Contains(p, "/annotations/") }

// ReadDerived returns the derived file at p, such as "derived/<sha>/doc.txtpb", or nil when there is
// none.
func (c *Corpus) ReadDerived(ctx context.Context, p string) ([]byte, error) {
	if err := derivedPath(p); err != nil {
		return nil, err
	}
	b, err := c.st.Get(ctx, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var r derivedRecord
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("derived record %s: %w", p, err)
	}
	if r.Part == "" {
		return r.Data, nil
	}
	if c.parts == nil {
		return nil, ErrNoParts
	}
	h, err := blobs.ParseHash(r.Part)
	if err != nil {
		return nil, fmt.Errorf("derived record %s: %w", p, err)
	}
	rc, err := c.parts.Open(ctx, h)
	if err != nil {
		return nil, fmt.Errorf("%s's part %s: %w", p, r.Part, err)
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// ListDerived returns the names of the files directly in the derived folder p, none when it holds
// none.
func (c *Corpus) ListDerived(ctx context.Context, p string) ([]string, error) {
	if err := derivedPath(p); err != nil {
		return nil, err
	}
	es, err := c.st.List(ctx, p)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range es {
		if !e.Dir {
			names = append(names, e.Name)
		}
	}
	return names, nil
}

// WriteDerived puts data at the derived path p, over whatever is there. An annotation goes in its
// record. Anything else goes in the parts store first, so a doc-IR never reaches the records store,
// and with no parts store it is ErrNoParts.
func (c *Corpus) WriteDerived(ctx context.Context, p string, data []byte) error {
	if err := derivedPath(p); err != nil {
		return err
	}
	r := derivedRecord{Data: data}
	if !inRecord(p) {
		if c.parts == nil {
			return ErrNoParts
		}
		h, err := c.parts.Put(ctx, bytes.NewReader(data))
		if err != nil {
			return err
		}
		if c.refs != nil {
			if err := c.refs.Put(ctx, &storepb.BlobRefs{Owner: Kind + "/" + p, Parts: []string{string(h)}}); err != nil {
				return err
			}
		}
		r = derivedRecord{Part: string(h)}
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return c.st.Put(ctx, p, b)
}

// derivedPath refuses a path outside derived/.
func derivedPath(p string) error {
	if !strings.HasPrefix(p, derivedDir+"/") {
		return fmt.Errorf("%w: %q is not under %s/", service.ErrInvalidArgument, p, derivedDir)
	}
	return records.CheckKey(p)
}

// draftKey is the record a draft for mpn from maker sits at.
func draftKey(mpn, maker string) string {
	m := noMaker
	if k := param.MakerKey(maker); k != "" {
		m = seg(k)
	}
	return path.Join(draftsDir, seg(param.MPNKey(mpn)), m)
}

// seg makes s one record key segment that names it alone: every byte outside [A-Za-z0-9_-.] is
// %XX, and so is a leading dot, which a key may not start a segment with.
func seg(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		ok := ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '-' || ch == '.' && i > 0
		if ok {
			b.WriteByte(ch)
		} else {
			fmt.Fprintf(&b, "%%%02X", ch)
		}
	}
	if b.Len() == 0 {
		return "%"
	}
	return b.String()
}

func parseGeneration(b []byte) (uint64, error) {
	if len(b) == 0 {
		return 0, nil
	}
	g, err := strconv.ParseUint(string(bytes.TrimSpace(b)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("the corpus generation record: %w", err)
	}
	return g, nil
}

func formatGeneration(g uint64) []byte { return []byte(strconv.FormatUint(g, 10)) }

var (
	_ param.Fetcher        = (*Corpus)(nil)
	_ param.Lister         = (*Corpus)(nil)
	_ param.Listing        = (*Corpus)(nil)
	_ dsservice.DraftStore = (*Corpus)(nil)
)
