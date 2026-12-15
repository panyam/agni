package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/yamlpb"
	"github.com/panyam/agni/stdlib/rules/intent"
	"github.com/panyam/goapplib/storage/mounts"
)

// declared is what a top-level design.yaml among a design's files declares. Push, the viewer's
// upload, add and link all read it here, so a stored design keeps what its folder declares however
// it arrived (agni issue 1887). internal/projects parses a design.yaml strictly where one is read in
// place. This reads loosely, as ProposeDesigns does, and a key that does not decode gives that key's
// zero value. service cannot import internal/projects, since projects imports service.
type declared struct {
	// found is true when the files hold a design.yaml that parses.
	found bool
	// entry and companions are cleaned paths relative to the folder. entry is "" when none is named.
	entry      string
	companions []string
	// symbols are the symbol folders named under `symbols:`, cleaned. A folder outside the files,
	// such as ../shared/symbols, can't be among them and is left out.
	symbols []string
	// params are the PartSpec folders named under `params:`, cleaned the same way (agni issue 1922).
	params []string
	// flatten is the flatten_hierarchy the descriptor sets, nil when it has no such line. A stored
	// design keeps its own value when the line is absent, as it keeps its intent.
	flatten *bool
	// intentNode is the raw intent: section. Intent binds it.
	intentNode yaml.Node
	// bom is the bill of materials file named under `bom:`, cleaned, "" when none is named (agni issue
	// 2106). A BOM outside the files can't be among them and is left out.
	bom string
	// bomMappingNode is the raw bom_mapping: section. BomMapping binds it.
	bomMappingNode yaml.Node
	// extends is the path the descriptor names under `extends:`, as written, "" when it names none.
	extends string
}

// extendsLeftOut returns d's extends when files does not hold the file it names, so a read of the
// files alone goes without that project's config (agni issue 2607). It returns "" when d names no
// extends or files holds it.
func (d declared) extendsLeftOut(files []string) string {
	if d.extends == "" {
		return ""
	}
	target, err := mounts.CleanPath(d.extends)
	if err == nil && target != "" && slices.Contains(files, target) {
		return ""
	}
	return d.extends
}

// readDeclared reads the design.yaml among files. No design.yaml, or one that does not parse, gives
// the zero value. Only a failed read is an error.
func readDeclared(files []string, read func(string) ([]byte, error)) (declared, error) {
	if !slices.Contains(files, DesignDescriptorName) {
		return declared{}, nil
	}
	raw, err := read(DesignDescriptorName)
	if err != nil {
		return declared{}, err
	}
	var y struct {
		Entry      yaml.Node `yaml:"entry"`
		Companions yaml.Node `yaml:"companions"`
		Symbols    yaml.Node `yaml:"symbols"`
		Params     yaml.Node `yaml:"params"`
		Flatten    yaml.Node `yaml:"flatten_hierarchy"`
		Intent     yaml.Node `yaml:"intent"`
		Bom        yaml.Node `yaml:"bom"`
		BomMapping yaml.Node `yaml:"bom_mapping"`
		Extends    string    `yaml:"extends"`
	}
	if yaml.Unmarshal(raw, &y) != nil {
		return declared{}, nil
	}
	clean := func(p string) string { return path.Clean(strings.ReplaceAll(p, "\\", "/")) }
	out := declared{found: true, intentNode: y.Intent, bomMappingNode: y.BomMapping, extends: strings.TrimSpace(y.Extends)}
	var bom string
	if y.Bom.Decode(&bom) == nil && bom != "" {
		if c, err := mounts.CleanPath(bom); err == nil && c != "" {
			out.bom = c
		}
	}
	var entry string
	if y.Entry.Decode(&entry) == nil && entry != "" {
		out.entry = clean(entry)
		var companions []string
		if y.Companions.Decode(&companions) == nil {
			for _, c := range companions {
				out.companions = append(out.companions, clean(c))
			}
		}
	}
	for _, tier := range []struct {
		node yaml.Node
		into *[]string
	}{{y.Symbols, &out.symbols}, {y.Params, &out.params}} {
		var dirs []string
		if tier.node.Decode(&dirs) != nil {
			continue
		}
		for _, dir := range dirs {
			if c, err := mounts.CleanPath(dir); err == nil && c != "" {
				*tier.into = append(*tier.into, c)
			}
		}
	}
	var flatten bool
	if !y.Flatten.IsZero() && y.Flatten.Decode(&flatten) == nil {
		out.flatten = &flatten
	}
	return out, nil
}

// Intent binds the descriptor's intent: section, nil when it has none. A section that does not bind
// is INVALID_ARGUMENT, since keeping the design without it would check the board as if it declared
// nothing.
func (d declared) Intent() (*configpb.DesignIntent, error) {
	if d.intentNode.IsZero() || d.intentNode.Tag == "!!null" {
		return nil, nil
	}
	in, err := intent.DecodeSection(&d.intentNode)
	if err != nil {
		return nil, fmt.Errorf("%w: %s's intent: %v", ErrInvalidArgument, DesignDescriptorName, err)
	}
	return in, nil
}

// BomMapping binds the descriptor's bom_mapping: section, nil when it has none. A section that does
// not bind is INVALID_ARGUMENT, since keeping the design without it would read its BOM under the
// project's columns.
func (d declared) BomMapping() (*configpb.BomMapping, error) {
	if d.bomMappingNode.IsZero() || d.bomMappingNode.Tag == "!!null" {
		return nil, nil
	}
	m := &configpb.BomMapping{}
	if err := yamlpb.Decode(&d.bomMappingNode, m); err != nil {
		return nil, fmt.Errorf("%w: %s's bom_mapping: %v", ErrInvalidArgument, DesignDescriptorName, err)
	}
	return m, nil
}

// bomWrite returns the artifact that keeps the BOM the descriptor names, `bom`, typed
// ARTIFACT_TYPE_BOM and holding the one file under its base name (agni issue 2106). read returns the
// file's contents by its path relative to the descriptor. ok is false when the descriptor names no
// BOM. A BOM it names that read can't find is INVALID_ARGUMENT, since the design would read without
// it.
func (d declared) bomWrite(read func(rel string) ([]byte, error)) (w ArtifactWrite, contents []byte, ok bool, err error) {
	if d.bom == "" {
		return ArtifactWrite{}, nil, false, nil
	}
	b, err := read(d.bom)
	if err != nil {
		return ArtifactWrite{}, nil, false, fmt.Errorf("%w: %s names the bom %q, and the design's files do not hold it: %v", ErrInvalidArgument, DesignDescriptorName, d.bom, err)
	}
	sum := sha256.Sum256(b)
	f := &webapi.SnapshotFile{Path: path.Base(d.bom), Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}
	return ArtifactWrite{ID: BomArtifactID, Type: webapi.ArtifactType_ARTIFACT_TYPE_BOM, AllowMissing: true, Files: []*webapi.SnapshotFile{f}}, b, true, nil
}

// dropsBom reports whether the descriptor names no BOM, so a stored design drops one an earlier write
// kept (agni issue 2114). Files with no design.yaml say nothing about a BOM, and drop none.
func (d declared) dropsBom() bool { return d.found && d.bom == "" }

// BomArtifactID is the id of the artifact that keeps a stored design's bill of materials.
const BomArtifactID = "bom"

// keep applies what the descriptor declares to a stored design's record. An intent, a
// flatten_hierarchy line or a bom_mapping it doesn't have leaves the record's own, so a value set
// with UpdateDesign or a bootstrap entry stays.
func (d declared) keep(r *DesignRecord, in *configpb.DesignIntent, bomMapping *configpb.BomMapping) {
	if in != nil {
		r.Intent = in
	}
	if bomMapping != nil {
		r.BomMapping = bomMapping
	}
	if d.flatten != nil {
		r.FlattenHierarchy = *d.flatten
	}
}
