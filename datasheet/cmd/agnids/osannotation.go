package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/datasheet/dsservice"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
)

// annotationsDirSuffix names the per-datasheet directory holding one region-annotation file per
// author, so LM1117.pdf pairs with LM1117.annotations/ and author "alice" writes
// LM1117.annotations/alice.json. One file per author means Save never contends and Get is a plain
// directory union (WS13-011).
const annotationsDirSuffix = ".annotations"

// osAnnotationStore is the OS-backed dsservice.AnnotationStore. It writes per-author
// region-annotation overlays into the corpus store, in an annotations folder under the datasheet's
// derived folder (see derived). It follows the stores' shared I/O discipline of a per-file lock and
// protojson, with two differences. There is NO compare-and-swap, since each author owns their file.
// And Get UNIONS every author's file for one datasheet. Anyone who can read the datasheet sees every
// overlay, because the author is a namespace and not an authentication.
type osAnnotationStore struct {
	derived derived
	locks   sync.Map // corpus author-file path -> *sync.Mutex
}

// annotationsFolder is the annotations' folder inside a datasheet's derived folder.
const annotationsFolder = "annotations"

func (s *osAnnotationStore) lockFor(abs string) *sync.Mutex {
	m, _ := s.locks.LoadOrStore(abs, &sync.Mutex{})
	return m.(*sync.Mutex)
}

// annotationsDir maps a datasheet source path to its per-author annotation directory:
// foo/LM1117.pdf -> foo/LM1117.annotations.
func annotationsDir(path string) string {
	return strings.TrimSuffix(path, filepath.Ext(path)) + annotationsDirSuffix
}

// safeAuthor maps a client-supplied author id to a single filename component, keeping [A-Za-z0-9_-]
// and replacing everything else with '_', so an author cannot traverse out of its datasheet's
// annotation directory (mountset.Table.Resolve is the containment backstop). Distinct exotic authors may
// collide after mapping.
func safeAuthor(author string) string {
	var b strings.Builder
	for _, r := range author {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "_"
	}
	return b.String()
}

// Get returns every author's overlay for the datasheet, ordered by author for a stable union. It
// reads the store, then the folder an older agnids wrote beside the PDF, and an author's overlay in
// the store wins over the same author's beside the PDF. For a datasheet nobody has annotated, Get
// returns (nil, nil). That is a normal state.
func (s *osAnnotationStore) Get(ctx context.Context, uri mounts.URI) ([]*dsapi.AnnotationSet, error) {
	id := ""
	if s.derived.stored() {
		var err error
		if id, err = s.derived.hash(ctx, uri); err != nil {
			return nil, err
		}
	}
	return s.get(ctx, id, &uri)
}

// GetDatasheet implements dsservice.DatasheetAnnotations: the overlays of the PDF whose hash is id,
// which a mounted copy of it reads too (agni issue 2595). A server with no corpus has none.
func (s *osAnnotationStore) GetDatasheet(ctx context.Context, id string) ([]*dsapi.AnnotationSet, error) {
	if !s.derived.stored() {
		return nil, nil
	}
	return s.get(ctx, id, nil)
}

// SaveDatasheet implements dsservice.DatasheetAnnotations, as Save does for a mounted PDF.
func (s *osAnnotationStore) SaveDatasheet(ctx context.Context, id, author string, set *dsapi.AnnotationSet) error {
	if !s.derived.stored() {
		return dsservice.ErrNoCorpus
	}
	return s.save(ctx, path.Join(derivedDir, id), author, set)
}

// get reads the overlays kept under the corpus's derived folder for id, when id is set, then those
// an older agnids wrote beside the PDF at uri, when uri is set.
func (s *osAnnotationStore) get(ctx context.Context, id string, uri *mounts.URI) ([]*dsapi.AnnotationSet, error) {
	byFile := map[string]*dsapi.AnnotationSet{}
	add := func(name string, data []byte) error {
		set := &dsapi.AnnotationSet{}
		if err := protojson.Unmarshal(data, set); err != nil {
			return err
		}
		byFile[name] = set
		return nil
	}
	if id != "" {
		folder := path.Join(derivedDir, id, annotationsFolder)
		names, err := s.derived.list(ctx, folder)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			if !strings.HasSuffix(name, ".json") {
				continue
			}
			data, err := s.derived.read(ctx, path.Join(folder, name))
			if err != nil {
				return nil, err
			}
			if data == nil {
				continue
			}
			if err := add(name, data); err != nil {
				return nil, err
			}
		}
	}
	var old string
	var entries []os.DirEntry
	if uri != nil {
		var err error
		if old, err = s.derived.legacy(ctx, *uri, annotationsDir); err != nil {
			return nil, err
		}
		if entries, err = os.ReadDir(old); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || byFile[e.Name()] != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(old, e.Name())) // #nosec G304 -- reads the annotation folder an older agnids wrote beside the PDF, inside the mount
		if err != nil {
			return nil, err
		}
		if err := add(e.Name(), data); err != nil {
			return nil, err
		}
	}
	var sets []*dsapi.AnnotationSet
	for _, set := range byFile {
		sets = append(sets, set)
	}
	sort.Slice(sets, func(i, j int) bool { return sets[i].GetAuthor() < sets[j].GetAuthor() })
	return sets, nil
}

// Save writes one author's overlay into the store, overwriting just that author's file. A server with no corpus returns dsservice.ErrNoCorpus. The
// per-file lock only serializes one author's concurrent writes, and there is no compare-and-swap.
func (s *osAnnotationStore) Save(ctx context.Context, uri mounts.URI, author string, set *dsapi.AnnotationSet) error {
	dir, err := s.derived.dir(ctx, uri)
	if err != nil {
		return err
	}
	return s.save(ctx, dir, author, set)
}

// save writes author's overlay under the derived folder dir.
func (s *osAnnotationStore) save(ctx context.Context, dir, author string, set *dsapi.AnnotationSet) error {
	file := path.Join(dir, annotationsFolder, safeAuthor(author)+".json")
	lock := s.lockFor(file)
	lock.Lock()
	defer lock.Unlock()
	out, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(set)
	if err != nil {
		return err
	}
	return s.derived.write(ctx, file, out)
}
