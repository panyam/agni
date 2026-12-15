package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sync"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/datasheet/corpusdb"
	"github.com/panyam/agni/datasheet/doccache"
	"github.com/panyam/agni/datasheet/dsservice"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
)

// derivedDir is the corpus folder that holds what the workbench derives from a datasheet.
const derivedDir = "derived"

// derived places what the workbench derives from a datasheet PDF, its doc-IR and its annotations,
// in the corpus store under derived/<sha256 of the PDF>/ (agni issue 1734). The PDF stays in its
// mount, and nothing is written there. So a mount can be read-only, and the same PDF in two mounts
// shares one doc-IR. The corpus is a folder or a bucket, so a workbench in a cluster keeps what it
// derived across a restart, and every process reading the corpus sees it (agni issue 2516). A doc-IR or annotations written beside the PDF by `make pdf2doc` or an older
// agnids are still read when the store has none.
type derived struct {
	mounts *mountset.Table
	// guard refuses a caller who can't read a private mount's repo, and is nil on a server that
	// doesn't ask (agni issue 1778).
	guard *service.AccessGuard
	// corpus is the corpus folder or bucket. With kept nil too, the server has no corpus, so nothing
	// derived can be written.
	corpus *storeurl.Corpus
	// kept is the corpus in --store (agni issue 2537). It holds the derived files when it is set.
	kept *corpusdb.Corpus
	// datasheets keeps pushed datasheets, whose pages are parts (agni issue 2577). Nil, or one with
	// no stores, holds none.
	datasheets *dsservice.DatasheetStore
	// docs keeps parsed doc-IRs, keyed by their bytes, so a datasheet's requests share one parse
	// (agni issue 2617). Nil parses on every read.
	docs *doccache.Cache
	// pdfs remembers each PDF's hash by its path, size and modification time, so a request needn't
	// read the whole PDF again to find its derived folder. Nil hashes on every call.
	pdfs *pdfHashes
}

// maxPDFHashes bounds what pdfHashes remembers. Past it the map starts over, which costs one more
// hash for each PDF and nothing else.
const maxPDFHashes = 4096

// pdfHashes maps a PDF file's stamp to its hex SHA-256.
type pdfHashes struct {
	mu sync.Mutex
	m  map[pdfStamp]string
}

// pdfStamp names a file's content as far as the file system tells: a write changes its size or its
// modification time.
type pdfStamp struct {
	path      string
	size, mod int64
}

func newPDFHashes() *pdfHashes { return &pdfHashes{m: map[pdfStamp]string{}} }

func (h *pdfHashes) get(k pdfStamp) (string, bool) {
	if h == nil {
		return "", false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	v, ok := h.m[k]
	return v, ok
}

func (h *pdfHashes) put(k pdfStamp, v string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.m) >= maxPDFHashes {
		h.m = map[pdfStamp]string{}
	}
	h.m[k] = v
}

// dir returns the corpus path of the derived folder for the datasheet at uri. It hashes the PDF, so a PDF the mount
// lacks is service.ErrNotFound. A server with no corpus returns dsservice.ErrNoCorpus.
func (d derived) dir(ctx context.Context, uri mounts.URI) (string, error) {
	if !d.stored() {
		return "", dsservice.ErrNoCorpus
	}
	id, err := d.hash(ctx, uri)
	if err != nil {
		return "", err
	}
	return path.Join(derivedDir, id), nil
}

// hash is the hex SHA-256 of the PDF at uri, which keys what is derived from it and names it as a
// pushed datasheet.
func (d derived) hash(ctx context.Context, uri mounts.URI) (string, error) {
	pdf, err := d.resolve(ctx, uri)
	if err != nil {
		return "", err
	}
	f, err := os.Open(pdf) // #nosec G304 -- pdf comes from mountset.Resolve, which keeps it inside the mount
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("%w: no datasheet at %s", service.ErrNotFound, uri)
		}
		return "", err
	}
	defer f.Close()
	var stamp pdfStamp
	if st, err := f.Stat(); err == nil {
		stamp = pdfStamp{path: pdf, size: st.Size(), mod: st.ModTime().UnixNano()}
		if id, ok := d.pdfs.get(stamp); ok {
			return id, nil
		}
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	id := hex.EncodeToString(h.Sum(nil))
	if stamp.path != "" {
		d.pdfs.put(stamp, id)
	}
	return id, nil
}

// stored reports whether the server has a corpus to keep derived files in.
func (d derived) stored() bool { return d.kept != nil || d.corpus != nil }

// read returns the corpus file at p, or nil when there is none.
func (d derived) read(ctx context.Context, p string) ([]byte, error) {
	if d.kept != nil {
		return d.kept.ReadDerived(ctx, p)
	}
	fsys, err := d.corpus.FS(ctx)
	if err != nil {
		return nil, err
	}
	data, err := fs.ReadFile(fsys, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// list returns the names of the files in the corpus folder p, none when there is no such folder.
func (d derived) list(ctx context.Context, p string) ([]string, error) {
	if d.kept != nil {
		return d.kept.ListDerived(ctx, p)
	}
	fsys, err := d.corpus.FS(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(fsys, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// write puts data at the corpus path p, over whatever is there. Each derived file has one writer,
// the extraction or the annotation's author, so it needs no guard.
func (d derived) write(ctx context.Context, p string, data []byte) error {
	if d.kept != nil {
		return d.kept.WriteDerived(ctx, p, data)
	}
	_, err := d.corpus.Put(ctx, p, data, mounts.AnyVersion)
	return err
}

// resolve maps uri to its host path once the caller may read its mount.
func (d derived) resolve(ctx context.Context, uri mounts.URI) (string, error) {
	if err := d.guard.URI(ctx, uri); err != nil {
		return "", err
	}
	return d.mounts.Resolve(uri)
}

// legacy resolves a file an older layout derived beside the PDF, such as LM1117.doc.textproto
// beside LM1117.pdf. It is only read.
func (d derived) legacy(ctx context.Context, uri mounts.URI, derive func(string) string) (string, error) {
	if err := d.guard.URI(ctx, uri); err != nil {
		return "", err
	}
	return resolveSibling(d.mounts, uri, derive)
}
