package derive

import (
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strings"

	"google.golang.org/protobuf/encoding/prototext"

	"github.com/panyam/agni/core/param"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// LoadRecipes walks fsys for *.textproto Recipes and validates each. A recipe needs a
// name and a compilable doc_title_pattern. Its table rules need patterns that compile,
// limit_kind names that resolve to agni.v1.param.LimitKind values, and symbol rules that
// name a symbol. Its pin-table rules need patterns that compile. Its mux-table
// rules need a layout and at least one function column. The load is all-or-nothing,
// like folder.LoadSet, so a broken recipe fails the load rather than shrinking the corpus.
func LoadRecipes(fsys fs.FS) ([]*derivepb.Recipe, error) {
	var out []*derivepb.Recipe
	err := walkTextprotos(fsys, func(path string, data []byte) error {
		r := &derivepb.Recipe{}
		if err := prototext.Unmarshal(data, r); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if r.Name == "" {
			return fmt.Errorf("%s: recipe has no name", path)
		}
		if _, err := regexp.Compile(r.DocTitlePattern); err != nil {
			return fmt.Errorf("%s: doc_title_pattern: %w", path, err)
		}
		for _, tr := range r.Tables {
			if _, err := compileTableRule(tr); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		for _, pr := range r.PinTables {
			if _, err := compilePinRule(pr); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		for _, mr := range r.MuxTables {
			if _, err := compileMuxRule(mr); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		out = append(out, r)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// LoadPatches walks fsys for *.textproto Patches. A patch must carry a name, its keys
// (doc and table content hashes), and a non-empty note, because an unexplained
// correction cannot be reviewed.
func LoadPatches(fsys fs.FS) ([]*derivepb.Patch, error) {
	var out []*derivepb.Patch
	err := walkTextprotos(fsys, func(path string, data []byte) error {
		p := &derivepb.Patch{}
		if err := prototext.Unmarshal(data, p); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		switch {
		case p.Name == "":
			return fmt.Errorf("%s: patch has no name", path)
		case p.DocContentHash == "" || p.TableContentHash == "":
			return fmt.Errorf("%s: patch %s must pin doc and table content hashes", path, p.Name)
		case p.Note == "":
			return fmt.Errorf("%s: patch %s has no note (an unexplained correction cannot be reviewed)", path, p.Name)
		}
		out = append(out, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// walkTextprotos visits every *.textproto under fsys in walk order.
func walkTextprotos(fsys fs.FS, visit func(path string, data []byte) error) error {
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".textproto") {
			return nil
		}
		f, err := fsys.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			return err
		}
		return visit(path, data)
	})
}

// MarshalManifest renders a RunManifest as textproto for storage beside the derived
// PartSpec (the lockfile of the run).
func MarshalManifest(m *derivepb.RunManifest) ([]byte, error) {
	return prototext.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(m)
}

// MarshalSpec renders a derived PartSpec as textproto. The fixture corpus uses the same
// hand-diffable form. It writes through param.MarshalSpecText, the writer promotion uses too.
func MarshalSpec(s *parampb.PartSpec) ([]byte, error) {
	return param.MarshalSpecText(s)
}
