// Package paramtest gives the root module's tests a folder of PartSpec textprotos as a datasheet
// service's store. agni reads datasheet facts only through a service, and the folder readers live in
// the datasheet module, which the root never imports (agni issue 2536, C34). Only tests use it.
package paramtest

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// LoadDir reads every *.textproto in fsys, validates each, and seeds it by MPN, an entry per maker
// (ParamSet.Seed). A file that does not parse or validate fails the load, by name.
func LoadDir(fsys fs.FS) (param.ParamSet, error) {
	set := param.ParamSet{}
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".textproto") {
			return err
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		spec, err := param.Load(bytes.NewReader(data))
		if err == nil {
			err = param.Validate(spec)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		set.Seed(spec)
		return nil
	})
	return set, err
}

// Folder is a param.Fetcher over a folder of specs, read once, at generation 1.
type Folder struct{ set param.ParamSet }

// NewFolder loads fsys as LoadDir does.
func NewFolder(fsys fs.FS) (*Folder, error) {
	set, err := LoadDir(fsys)
	if err != nil {
		return nil, err
	}
	return &Folder{set: set}, nil
}

// BatchGet returns every maker's entry for each MPN the folder holds, as ParamSet.Candidates matches.
func (f *Folder) BatchGet(_ context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	var out []*parampb.PartSpec
	for _, m := range mpns {
		out = append(out, f.set.Candidates(m)...)
	}
	return out, 1, nil
}

// List returns every spec the folder holds.
func (f *Folder) List(context.Context) ([]*parampb.PartSpec, uint64, error) {
	return f.set.AllSpecs(), 1, nil
}

// Generation is always 1, since the folder is read once.
func (f *Folder) Generation(context.Context) (uint64, error) { return 1, nil }
