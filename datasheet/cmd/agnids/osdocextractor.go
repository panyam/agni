package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/datasheet/doc"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
)

// osDocExtractor is the OS-backed dsservice.DocExtractor. It shells out to the doc-IR producer named
// by --pdf2doc (pdf2doc/docling) to write a datasheet's doc-IR into the corpus store (see derived),
// and an empty command disables extraction. Docling is external and CI-excluded, so the engine never
// bundles it. It runs the configured argv inside the boundary, with the resolved PDF and output paths
// appended, so the datasheet bytes never leave (C16).
type osDocExtractor struct {
	derived derived
	cmd     []string // producer argv (cmd[0] is the executable); empty = extraction disabled
}

// Available reports whether a producer command is configured, so the service offers the
// "Extract (first pass)" action only on a server started with --pdf2doc.
func (e *osDocExtractor) Available() bool { return len(e.cmd) > 0 }

// Extract runs the producer over the datasheet at uri, writes its doc-IR into the corpus store once
// it validates, and returns the parsed Document. A doc-IR that fails validation is not kept. The
// source PDF resolves inside the mount through
// mountset.Table.Resolve. A server with no corpus returns dsservice.ErrNoCorpus. A non-zero exit, an
// unreadable output, or an invalid doc-IR is an error, and the service maps it to Internal.
func (e *osDocExtractor) Extract(ctx context.Context, uri mounts.URI) (*docpb.Document, error) {
	pdfAbs, err := e.derived.resolve(ctx, uri)
	if err != nil {
		return nil, err
	}
	dir, err := e.derived.dir(ctx, uri)
	if err != nil {
		return nil, err
	}
	// pdf2doc writes a file, and the corpus may be a bucket, so it writes into a folder of its own
	// and the doc-IR is copied into the corpus once it validates.
	scratch, err := os.MkdirTemp("", "agnids-pdf2doc-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(scratch)
	outAbs := filepath.Join(scratch, docFile)
	args := append(append([]string{}, e.cmd[1:]...), pdfAbs, "-o", outAbs)
	if out, err := exec.CommandContext(ctx, e.cmd[0], args...).CombinedOutput(); err != nil { // #nosec G204 -- runs the configured pdf2doc over paths mountset.Table.Resolve admitted
		return nil, fmt.Errorf("pdf2doc %q: %v: %s", e.cmd[0], err, strings.TrimSpace(string(out)))
	}
	data, err := os.ReadFile(outAbs) // #nosec G304 -- outAbs is in this call's own temp folder
	if err != nil {
		return nil, err
	}
	d, err := doc.Load(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if err := doc.Validate(d); err != nil {
		return nil, fmt.Errorf("produced doc-IR failed validation: %w", err)
	}
	if err := e.derived.write(ctx, path.Join(dir, docFile), data); err != nil {
		return nil, err
	}
	return d, nil
}
