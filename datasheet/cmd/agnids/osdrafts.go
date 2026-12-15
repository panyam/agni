package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/folder"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/datasheet/corpus"
	"github.com/panyam/agni/datasheet/dsservice"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// draftStore is the dsservice.DraftStore over a corpus store, a folder or a bucket prefix (agni
// issues 749, 2481). It holds both entity types. Drafts live under drafts/, keyed by MPN.
// `agnids publish` and PublishDraft write the published specs and the index, and PartSpecService
// reads them.
//
// Every write is guarded by the version the store last read (storeurl.Corpus), so two agnids over
// one corpus cannot clobber a draft or the index: the second write returns a conflict. A per-file
// lock in this process keeps its own writers from racing each other to that check.
type draftStore struct {
	c       *storeurl.Corpus
	locks   sync.Map // path -> *sync.Mutex
	publish sync.Mutex
}

func newDraftStore(c *storeurl.Corpus) *draftStore { return &draftStore{c: c} }

func (s *draftStore) lockFor(p string) *sync.Mutex {
	m, _ := s.locks.LoadOrStore(p, &sync.Mutex{})
	return m.(*sync.Mutex)
}

func (s *draftStore) fs(ctx context.Context) (fs.FS, error) { return s.c.FS(ctx) }

// Get implements dsservice.DraftStore. Two MPNs can share a file name once unsafe characters are
// replaced ("A/B" and "A_B"), so a file holding a different MPN is not this one's draft.
func (s *draftStore) Get(ctx context.Context, mpn, maker string) (*dsapi.Draft, bool, error) {
	fsys, err := s.fs(ctx)
	if err != nil {
		return nil, false, err
	}
	_, d, err := locateDraft(fsys, mpn, maker)
	return d, d != nil, err
}

// takesMaker says whether d, a draft under its MPN alone, is maker's draft: it names maker, or it
// names no maker yet and takes this one (agni issue 2633).
func takesMaker(d *dsapi.Draft, maker string) bool {
	have := d.GetSpec().GetManufacturer()
	return strings.TrimSpace(have) == "" || param.SameMaker(have, maker)
}

// locateDraft finds mpn's draft from maker and the file it is in (agni issue 2503). A maker's draft
// is in the file its key names, or in the MPN's own file when an older agnids wrote it there. With no
// maker named it is the draft naming none, else the part number's only draft. Several makers' drafts
// with none named is an invalid argument, since which one is meant is the caller's to say. With no
// draft it returns the file a new one goes in, and a nil draft.
func locateDraft(fsys fs.FS, mpn, maker string) (string, *dsapi.Draft, error) {
	read := func(p string) (*dsapi.Draft, error) {
		d, found, err := corpus.ReadDraft(fsys, p)
		if err != nil || !found || !strings.EqualFold(d.GetMpn(), mpn) {
			return nil, err
		}
		return d, nil
	}
	plain := corpus.DraftFile(mpn, "")
	if maker != "" {
		p := corpus.DraftFile(mpn, maker)
		if d, err := read(p); d != nil || err != nil {
			return p, d, err
		}
		// A draft under the MPN alone is the maker's when it names that maker, or names none yet,
		// as Start draft leaves it, so the maker a later save names lands in it (agni issue 2633).
		d, err := read(plain)
		if d != nil && takesMaker(d, maker) {
			return plain, d, nil
		}
		return p, nil, err
	}
	if d, err := read(plain); d != nil || err != nil {
		return plain, d, err
	}
	entries, err := fs.ReadDir(fsys, corpus.DraftsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return plain, nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	prefix := strings.TrimSuffix(path.Base(plain), corpus.DraftSuffix) + "."
	var file string
	var found *dsapi.Draft
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), prefix) || !strings.HasSuffix(e.Name(), corpus.DraftSuffix) {
			continue
		}
		p := path.Join(corpus.DraftsDir, e.Name())
		d, err := read(p)
		if err != nil {
			return "", nil, err
		}
		if d == nil {
			continue
		}
		if found != nil {
			return "", nil, fmt.Errorf("%w: %q has drafts from %s and %s; name the manufacturer", service.ErrInvalidArgument, mpn, found.GetSpec().GetManufacturer(), d.GetSpec().GetManufacturer())
		}
		file, found = p, d
	}
	if found == nil {
		return plain, nil, nil
	}
	return file, found, nil
}

// ListByDocument implements dsservice.DraftStore. An empty documentURI lists every draft.
func (s *draftStore) ListByDocument(ctx context.Context, documentURI string) ([]*dsapi.Draft, error) {
	fsys, err := s.fs(ctx)
	if err != nil {
		return nil, err
	}
	all, err := corpus.Drafts(fsys)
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

// Save implements dsservice.DraftStore. It reads the current draft and requires its version to
// equal baseVersion, then writes it guarded by the file's version in the store. An empty
// baseVersion means "expected absent".
func (s *draftStore) Save(ctx context.Context, d *dsapi.Draft, baseVersion string) (string, error) {
	fsys, err := s.fs(ctx)
	if err != nil {
		return "", err
	}
	// A maker's draft keeps the file it was found in, so one written under the MPN alone stays there.
	p, _, err := locateDraft(fsys, d.GetMpn(), d.GetSpec().GetManufacturer())
	if err != nil {
		return "", err
	}
	lock := s.lockFor(p)
	lock.Lock()
	defer lock.Unlock()

	cur, found, err := corpus.ReadDraft(fsys, p)
	if err != nil {
		return "", err
	}
	if found && !strings.EqualFold(cur.GetMpn(), d.GetMpn()) {
		return "", fmt.Errorf("%w: %s already holds the draft for %q, whose file name %q shares", service.ErrInvalidArgument, path.Base(p), cur.GetMpn(), d.GetMpn())
	}
	curVersion := ""
	if found {
		curVersion = cur.GetVersion()
	}
	if curVersion != baseVersion {
		return "", dsservice.ErrConflict
	}
	guard, err := s.versionOf(ctx, p)
	if err != nil {
		return "", err
	}
	stored := proto.Clone(d).(*dsapi.Draft)
	stored.Version = ""
	out, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(stored)
	if err != nil {
		return "", err
	}
	if _, err := s.c.Put(ctx, p, out, guard); err != nil {
		if errors.Is(err, mounts.ErrConflict) {
			return "", dsservice.ErrConflict
		}
		return "", err
	}
	return corpus.VersionOf(out), nil
}

// versionOf is the store's version of the file at p, or "" when there is none, as a guarded Put
// takes it.
func (s *draftStore) versionOf(ctx context.Context, p string) (mounts.FileVersion, error) {
	v, err := s.c.Stat(ctx, p)
	if errors.Is(err, mounts.ErrNotFound) {
		return "", nil
	}
	return v, err
}

// Publish implements dsservice.DraftStore.
func (s *draftStore) Publish(ctx context.Context, mpn, maker string) (*dsservice.Published, error) {
	d, found, err := s.Get(ctx, mpn, maker)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w: no draft for %q", service.ErrNotFound, mpn)
	}
	s.publish.Lock()
	defer s.publish.Unlock()
	p, err := publishSpec(ctx, s.c, d.GetSpec())
	var pe *corpus.PromoteError
	if errors.As(err, &pe) {
		return nil, &dsservice.PublishRefused{Reason: pe.Reason, Problems: pe.Problems}
	}
	if err != nil {
		return nil, err
	}
	return &dsservice.Published{Replaced: p.Replaces, Generation: p.Index.Generation}, nil
}

// publishSpec writes a validated spec into the corpus and records it in the index. Both PublishDraft
// and `agnids publish` use this sequence. corpus.PromoteSpec decides what to write.
func publishSpec(ctx context.Context, c *storeurl.Corpus, spec *parampb.PartSpec) (*corpus.Promoted, error) {
	return writePromoted(ctx, c, func(fsys fs.FS, prev *corpus.Index) (*corpus.Promoted, error) {
		return corpus.PromoteSpec(spec, fsys, prev)
	})
}

// writePromoted asks decide what to write into the corpus, and writes the spec. Then it re-loads the
// corpus. If the corpus no longer loads, it restores what was there, so a publication cannot leave a
// corpus that fails every check. Only after the load succeeds does it write the index, guarded by the
// version it read, so a publication another writer made meanwhile is a conflict rather than lost.
func writePromoted(ctx context.Context, c *storeurl.Corpus, decide func(fs.FS, *corpus.Index) (*corpus.Promoted, error)) (*corpus.Promoted, error) {
	fsys, err := c.FS(ctx)
	if err != nil {
		return nil, err
	}
	indexVersion, err := versionOrNone(ctx, c, corpus.IndexFile)
	if err != nil {
		return nil, err
	}
	prev, err := readIndex(fsys)
	if err != nil {
		return nil, err
	}
	p, err := decide(fsys, prev)
	if err != nil {
		return nil, err
	}
	prevText, prevErr := fs.ReadFile(fsys, p.File)
	if _, err := c.Put(ctx, p.File, p.Text, mounts.AnyVersion); err != nil {
		return nil, err
	}
	if _, err := folder.LoadSet(fsys); err != nil {
		if prevErr == nil {
			_, _ = c.Put(context.WithoutCancel(ctx), p.File, prevText, mounts.AnyVersion)
		} else {
			_ = c.Delete(context.WithoutCancel(ctx), p.File, mounts.AnyVersion)
		}
		return nil, fmt.Errorf("the corpus stopped loading after writing %s, so it was put back: %w", p.File, err)
	}
	if err := writeIndex(ctx, c, p.Index, indexVersion); err != nil {
		return nil, fmt.Errorf("%s was written but the index was not, so run `agnids index %s`: %w", p.File, c, err)
	}
	return p, nil
}

// PutListing writes rows as the corpus's index.yaml over whatever is there, then moves the generation in
// the corpus index, guarded by the version it read, so a server caching resolutions asks again
// (agni issue 2516). It holds the publish lock, so a publication and a listing never race on the
// index.
func (s *draftStore) PutListing(ctx context.Context, rows []*parampb.Datasheet) (uint64, error) {
	text, err := folder.MarshalIndex(rows)
	if err != nil {
		return 0, err
	}
	s.publish.Lock()
	defer s.publish.Unlock()
	fsys, err := s.c.FS(ctx)
	if err != nil {
		return 0, err
	}
	indexVersion, err := versionOrNone(ctx, s.c, corpus.IndexFile)
	if err != nil {
		return 0, err
	}
	prev, err := readIndex(fsys)
	if err != nil {
		return 0, err
	}
	if _, err := s.c.Put(ctx, folder.IndexFile, text, mounts.AnyVersion); err != nil {
		return 0, err
	}
	// A read server answers an unindexed corpus at folder.UnindexedGeneration, so the first index
	// starts past it.
	ix := &corpus.Index{Generation: folder.UnindexedGeneration + 1}
	if prev != nil {
		ix = &corpus.Index{Generation: prev.Generation + 1, Entries: prev.Entries}
	}
	if err := writeIndex(ctx, s.c, ix, indexVersion); err != nil {
		return 0, fmt.Errorf("%s was written but the generation did not move, so run `agnids index %s`: %w", folder.IndexFile, s.c, err)
	}
	return ix.Generation, nil
}

// versionOrNone is the store's version of the file at p, or "" when there is none.
func versionOrNone(ctx context.Context, c *storeurl.Corpus, p string) (mounts.FileVersion, error) {
	v, err := c.Stat(ctx, p)
	if errors.Is(err, mounts.ErrNotFound) {
		return "", nil
	}
	return v, err
}

// writeIndex writes the index into the corpus, if the index is still at ifMatch ("" for none yet).
func writeIndex(ctx context.Context, c *storeurl.Corpus, ix *corpus.Index, ifMatch mounts.FileVersion) error {
	b, err := ix.Marshal()
	if err != nil {
		return err
	}
	_, err = c.Put(ctx, corpus.IndexFile, b, ifMatch)
	return err
}
