package formats

import (
	"bytes"
	"path"
	"path/filepath"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/bom"
)

// ReadBom reads a design's bill of materials file under the project's column mapping, for the
// design's BOM tier (ir.Design.bom, agni issue 373). It reads through ReadFile, so a host tracking
// what a read touched sees the BOM, and a kept read goes stale when the BOM changes. Each line's
// provenance names the file by its base name, as a reader's locators do, on every OS.
func (l *Loader) ReadBom(name string, m *configpb.BomMapping) ([]*ir.BomLine, error) {
	data, err := l.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return bom.Read(bytes.NewReader(data), path.Base(filepath.ToSlash(name)), m)
}
