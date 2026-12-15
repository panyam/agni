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

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/datasheet/corpusdb"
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
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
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
