package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/datasheet/doc"
	"github.com/panyam/agni/datasheet/doccache"
	"github.com/panyam/agni/datasheet/docparts"
	"github.com/panyam/agni/datasheet/dsservice"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/service"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
)

// docSiblingSuffix is the extension of a doc-IR an older layout wrote beside its PDF, so LM1117.pdf
// paired with LM1117.doc.textproto. `make pdf2doc` still writes one, and the loader reads it when the
// store has none.
const docSiblingSuffix = ".doc.textproto"

// docFile is the doc-IR's name inside a datasheet's derived folder. It is textproto, named .txtpb
// rather than .textproto, because param's corpus walk reads every *.textproto under the corpus as a
// PartSpec, and one doc-IR read that way would stop the whole corpus loading.
const docFile = "doc.txtpb"

// osDocLoader is the OS-backed dsservice.DocLoader. It reads a datasheet's doc-IR from the corpus
// store, or from beside the PDF when the store has none, and parses it with doc.Load. A datasheet
// with no doc-IR yet is not an error, and the service reports it as extracted=false.
type osDocLoader struct {
	derived derived
}

// Document reads the doc-IR for the datasheet at uri. mountset.Table.Resolve classifies an unknown mount or
// a path escaping the mount, as service.ErrNotFound or ErrInvalidPath. No doc-IR returns (nil, nil).
// An unparseable one returns a parse error, and the service classifies it as invalid.
//
// It reads the corpus's derived doc-IR first, so an existing corpus and the workbench's Extract read
// as before. Then a pushed datasheet of the same PDF, joined from its page parts (agni issue 2577).
// Then the doc-IR an older layout wrote beside the PDF. Each source's parse is kept in the derived
// docs cache, so the document it answers may be shared with other requests and is not to be changed.
func (l *osDocLoader) Document(ctx context.Context, uri mounts.URI) (*docpb.Document, error) {
	if d, err := l.corpusDocument(ctx, uri); d != nil || err != nil {
		return d, err
	}
	if l.derived.datasheets != nil {
		id, err := l.derived.hash(ctx, uri)
		if err != nil {
			return nil, err
		}
		if d, err := l.derived.datasheets.Document(ctx, id); d != nil || err != nil {
			return d, err
		}
	}
	return l.sibling(ctx, uri)
}

// Stored answers the pushed datasheet the workbench reads uri's pages from, with its pages_present,
// and the doc-IR's header with no pages, when no doc-IR in the corpus comes first (agni issue 2577).
// It answers nil when there is none. Some of its pages may not be read yet.
func (l *osDocLoader) Stored(ctx context.Context, uri mounts.URI) (*dsapi.Datasheet, *docpb.Document, error) {
	if l.derived.datasheets == nil {
		return nil, nil, nil
	}
	if d, err := l.corpusDocument(ctx, uri); d != nil || err != nil {
		return nil, nil, err
	}
	id, err := l.derived.hash(ctx, uri)
	if err != nil {
		return nil, nil, err
	}
	rec, cat, err := l.derived.datasheets.Catalog(ctx, id)
	if errors.Is(err, service.ErrNotFound) || errors.Is(err, dsservice.ErrNoDatasheetStore) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return rec, docparts.Header(cat), nil
}

// corpusDocument is the doc-IR the corpus derived for uri, or nil.
func (l *osDocLoader) corpusDocument(ctx context.Context, uri mounts.URI) (*docpb.Document, error) {
	if !l.derived.stored() {
		return nil, nil
	}
	id, err := l.derived.hash(ctx, uri)
	if err != nil {
		return nil, err
	}
	return l.corpusDocumentOf(ctx, id)
}

// DatasheetDocument implements dsservice.DatasheetLoader: the doc-IR the corpus derived from the PDF
// whose hash is id, as Extract wrote it through any mount, then the pushed datasheet's pages joined
// (agni issue 2595).
func (l *osDocLoader) DatasheetDocument(ctx context.Context, id string) (*docpb.Document, error) {
	if d, err := l.corpusDocumentOf(ctx, id); d != nil || err != nil {
		return d, err
	}
	if l.derived.datasheets == nil {
		return nil, nil
	}
	return l.derived.datasheets.Document(ctx, id)
}

// DatasheetStored implements dsservice.DatasheetLoader, as Stored does for a mounted PDF.
func (l *osDocLoader) DatasheetStored(ctx context.Context, id string) (*dsapi.Datasheet, *docpb.Document, error) {
	if l.derived.datasheets == nil {
		return nil, nil, dsservice.ErrNoDatasheetStore
	}
	if d, err := l.corpusDocumentOf(ctx, id); d != nil || err != nil {
		return nil, nil, err
	}
	rec, cat, err := l.derived.datasheets.Catalog(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return rec, docparts.Header(cat), nil
}

// corpusDocumentOf is the doc-IR the corpus derived from the PDF whose hash is id, or nil.
func (l *osDocLoader) corpusDocumentOf(ctx context.Context, id string) (*docpb.Document, error) {
	if !l.derived.stored() {
		return nil, nil
	}
	data, err := l.derived.read(ctx, path.Join(derivedDir, id, docFile))
	if err != nil || data == nil {
		return nil, err
	}
	return l.derived.docs.Get(doccache.BytesKey("corpus", data), func() (*docpb.Document, error) {
		return doc.Load(bytes.NewReader(data))
	})
}

// sibling is the doc-IR an older layout wrote beside the PDF, or nil.
func (l *osDocLoader) sibling(ctx context.Context, uri mounts.URI) (*docpb.Document, error) {
	abs, err := l.derived.legacy(ctx, uri, docSibling)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(abs) // #nosec G304 -- abs comes from resolveSibling, which resolves inside the mount
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // not yet extracted
	}
	if err != nil {
		return nil, err
	}
	return l.derived.docs.Get(doccache.BytesKey("sibling", data), func() (*docpb.Document, error) {
		return doc.Load(bytes.NewReader(data))
	})
}

// docSibling maps a datasheet source path to its doc-IR sibling, the same directory and stem with
// docSiblingSuffix.
func docSibling(path string) string {
	return strings.TrimSuffix(path, filepath.Ext(path)) + docSiblingSuffix
}
