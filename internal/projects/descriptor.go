// Package projects is the filesystem-backed implementation of service.ProjectStore. It discovers
// the `project.yaml` and `design.yaml` descriptors (agni issue 170). A `design.yaml` names a
// design, and a `project.yaml` holds the config a team shares across a set of designs.
//
// It is ONE implementation of that port. Tree walking, descriptor file names and
// design-folder-relative paths are facts about storing projects in directories. A database-backed
// store would not share them. So the port lives in `service/`, and nothing above it imports this
// package.
//
// The descriptors parse straight into the wire types (`webapi.Project`, `webapi.Design`), with no
// third Go shape between the YAML and the proto, because the proto is the contract (CONSTRAINTS
// C2).
package projects

import (
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/core/pack"
	"github.com/panyam/agni/core/review"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/yamlpb"
	"github.com/panyam/agni/service"
	"github.com/panyam/agni/stdlib/rules/intent"
	"github.com/panyam/goapplib/storage/mounts"
)

// The two descriptor file names, confined to this package for the reason in the package doc.
const (
	ProjectDescriptor = "project.yaml"
	DesignDescriptor  = "design.yaml"
)

// descriptorYAML is the on-disk SHAPE of both descriptors, giving the YAML decoder field tags. A
// project and a design share one schema (agni issue 1136), and the file's name says which role it
// plays. A design names the files it reads (entry, companions), and a project names
// none. It is not a model of either. Parsed values become the proto, and nothing outside this file
// sees this type.
type descriptorYAML struct {
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
	// Extends names the project descriptor that this one layers over, as a path relative to this
	// descriptor or a mount:// URI. A design names its project and a project names shared config.
	Extends string `yaml:"extends,omitempty"`
	// Conventions, Checklists and Intent are written inline, each bound to its proto
	// (config.NamingConvention, checks.ReviewManifest, config.DesignIntent), so the file and the wire
	// share one schema.
	Conventions yaml.Node `yaml:"conventions,omitempty"`
	Checklists  yaml.Node `yaml:"checklists,omitempty"`
	Intent      yaml.Node `yaml:"intent,omitempty"`
	// The file tiers, each a list of files or directories, as paths relative to this descriptor or
	// mount:// URIs. Nothing is found by its folder's name, so a tier is in the run only when this
	// list names it.
	Profiles []string `yaml:"profiles,omitempty"`
	// Datasheets are the datasheet services the run reads part facts from, first answer wins: an
	// http:// or https:// service, or file:// and a folder relative to this descriptor, which agni
	// serves with agnids (agni issue 2523).
	Datasheets []string `yaml:"datasheets,omitempty"`
	// Params is read only to refuse it. agni reads no folder of PartSpecs itself, and the refusal
	// names the datasheets: entry that replaces it (agni issue 2523).
	Params  []string `yaml:"params,omitempty"`
	Symbols []string `yaml:"symbols,omitempty"`
	Lib     []string `yaml:"lib,omitempty"`
	Queries []string `yaml:"queries,omitempty"`
	Rules   []string `yaml:"rules,omitempty"`
	// The design's own files, relative to its folder.
	Entry      string   `yaml:"entry,omitempty"`
	Companions []string `yaml:"companions,omitempty"`
	// Series groups the designs that are versions of one board (webapi.Design.series, agni 1692).
	Series string `yaml:"series,omitempty"`
	// Predecessor names the design this one was made from, for agni designs push to send as a new
	// revision's predecessor (agni issue 2432). A read on this machine leaves it alone.
	Predecessor string `yaml:"predecessor,omitempty"`
	// Revisions is read only to refuse it where it sits. A later version is a design of its own, in its
	// own folder, and an old descriptor would otherwise fail as an unknown key with no hint.
	Revisions yaml.Node `yaml:"revisions,omitempty"`
	// FlattenHierarchy reads the design's netlist whole, walking into every hierarchical block
	// (webapi.Design.flatten_hierarchy, agni issue 1102).
	FlattenHierarchy bool `yaml:"flatten_hierarchy,omitempty"`
	// Bom names the design's bill of materials file, relative to its folder (webapi.Design.bom_uri,
	// agni issue 373). BomMapping says how a BOM's columns read, as house style, so a project usually
	// declares it and a design may override it (config.BomMapping).
	Bom        string    `yaml:"bom,omitempty"`
	BomMapping yaml.Node `yaml:"bom_mapping,omitempty"`
	// ApprovedParts lists the parts the team approves, each with the maker parts it may be built with
	// (ir.ApprovedPart, agni issue 2503). project.yaml imports them, and the server keeps them.
	ApprovedParts yaml.Node `yaml:"approved_parts,omitempty"`
	// EdgeClasses, GroupKinds and Asserts say what to check, bound to their protos in
	// config/packs.proto (agni 2491). They load and are checked, and nothing evaluates them yet.
	EdgeClasses yaml.Node `yaml:"edge_classes,omitempty"`
	GroupKinds  yaml.Node `yaml:"group_kinds,omitempty"`
	Asserts     yaml.Node `yaml:"asserts,omitempty"`
}

// Sources holds a descriptor's references outside itself, as written. They are the descriptor it
// extends and the files of each tier, each a descriptor-relative path or a mount:// URI. Only the
// store knows where the descriptor sits, so the store resolves them, and there a source naming
// nothing is an error.
type Sources struct {
	Extends  string
	Profiles []string
	// Datasheets are written as in the descriptor: an http(s) URL, or file:// and a relative folder.
	Datasheets []string
	Symbols    []string
	Lib        []string
	Queries    []string
	Rules      []string
	// ChecklistDirs are the checklists written as a folder of item files (agni issue 1812). The
	// config holds each one's name until ResolveChecklistDirs reads its folder.
	ChecklistDirs []ChecklistDir
}

func (y descriptorYAML) sources() Sources {
	return Sources{
		Extends: strings.TrimSpace(y.Extends), Profiles: y.Profiles, Datasheets: y.Datasheets,
		Symbols: y.Symbols, Lib: y.Lib, Queries: y.Queries, Rules: y.Rules,
	}
}

// idPattern matches a valid project or design id. It narrows the AIP-122 resource-id shape to ids
// that are safe in a resource name and comparable without case folding. An id is a path segment in
// "projects/{p}" and "designs/{d}", so a slash would make one name parse as two resources. Two ids
// differing only by case would collide on a case-insensitive filesystem.
var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// ParseProject reads a `project.yaml`. It returns the declared id, the wire message and the
// project's sources, and the store resolves those sources.
//
// The id comes back SEPARATELY rather than as `Project.name`, because a bare id is not a resource
// name and only the store knows where the descriptor was reached.
//
// An unknown field is an ERROR, so a misspelled key in a hand-written descriptor fails loudly rather
// than silently configuring nothing. A design's own keys are refused too, naming where they go.
func ParseProject(r io.Reader) (id string, p *webapi.Project, src Sources, err error) {
	y, cfg, src, err := parseDescriptor(r, ProjectDescriptor)
	if err != nil {
		return "", nil, Sources{}, err
	}
	for key, set := range map[string]bool{"entry": y.Entry != "", "companions": len(y.Companions) > 0, "series": y.Series != "", "flatten_hierarchy": y.FlattenHierarchy, "bom": y.Bom != ""} {
		if set {
			return "", nil, Sources{}, fmt.Errorf("%s: %s names a design's files, so it belongs in that design's %s", ProjectDescriptor, key, DesignDescriptor)
		}
	}
	// Config is always non-nil, even for a project that declares nothing, so callers need no nil
	// check and an absent tier is an empty field.
	return y.Name, &webapi.Project{Title: orName(y.Title, y.Name), Config: cfg}, src, nil
}

// ParseDesign reads a `design.yaml`. It returns the declared id, the wire message and the design's
// sources. Like ParseProject, it returns the id separately and refuses an unknown field.
//
// `entry_uri` and `companion_uris` come back holding DESIGN-FOLDER-RELATIVE NAMES, not URIs. The
// store turns them into URIs when it locates the design, and nothing outside this package observes
// the intermediate state.
//
// An entry or companion that escapes the design folder is rejected here, not where a loader would
// open it. The error then names the descriptor, and the operator knows which file to fix.
func ParseDesign(r io.Reader) (id string, d *webapi.Design, src Sources, err error) {
	y, cfg, src, err := parseDescriptor(r, DesignDescriptor)
	if err != nil {
		return "", nil, Sources{}, err
	}
	fail := func(err error) (string, *webapi.Design, Sources, error) {
		return "", nil, Sources{}, fmt.Errorf("%s: %w", DesignDescriptor, err)
	}
	if y.Entry == "" {
		return fail(fmt.Errorf("entry is required (name the file analysis should read; a companion view is declared under companions instead)"))
	}
	if err := validRel("entry", y.Entry); err != nil {
		return fail(err)
	}
	entry := CleanRel(y.Entry)
	out := &webapi.Design{Title: orName(y.Title, y.Name), EntryUri: entry, FlattenHierarchy: y.FlattenHierarchy, Config: cfg}
	seen := map[string]bool{entry: true}
	for _, c := range y.Companions {
		if err := validRel("companions", c); err != nil {
			return fail(err)
		}
		clean := CleanRel(c)
		if seen[clean] {
			// A file that is both entry and companion would make the redirect point at itself.
			return fail(fmt.Errorf("%q is listed twice (a file is either the entry or a companion, not both)", c))
		}
		seen[clean] = true
		out.CompanionUris = append(out.CompanionUris, clean)
	}
	if err := oneOfEach(append([]string{entry}, out.CompanionUris...)); err != nil {
		return fail(err)
	}
	if y.Bom != "" {
		if err := validRel("bom", y.Bom); err != nil {
			return fail(err)
		}
		if out.BomUri = CleanRel(y.Bom); seen[out.BomUri] {
			// A BOM is neither the analysis source nor a view of the design (C21).
			return fail(fmt.Errorf("bom %q is also the entry or a companion (a BOM is its own file)", y.Bom))
		}
	}
	out.Series = y.Series
	return y.Name, out, src, nil
}

// parseDescriptor decodes either descriptor and reads the sections both may carry. The inline
// sections are bound to their protos here, so the store hands them on as values and no reader of the
// design opens this file again. The sources are checked for shape only, since whether one names
// anything depends on where the descriptor sits.
func parseDescriptor(r io.Reader, file string) (descriptorYAML, *webapi.AnalysisConfig, Sources, error) {
	var y descriptorYAML
	fail := func(err error) (descriptorYAML, *webapi.AnalysisConfig, Sources, error) {
		return descriptorYAML{}, nil, Sources{}, fmt.Errorf("%s: %w", file, err)
	}
	if err := decodeStrict(r, &y); err != nil {
		return fail(err)
	}
	if !y.Revisions.IsZero() {
		return fail(fmt.Errorf("line %d: revisions is no longer read; give each revision its own folder (agni 1692), with its own %s naming the same series", y.Revisions.Line, DesignDescriptor))
	}
	if len(y.Params) > 0 {
		fix := make([]string, len(y.Params))
		for i, p := range y.Params {
			fix[i] = DatasheetFolderRef(p)
		}
		return fail(fmt.Errorf("params is no longer read: agni reads datasheet facts only through a datasheet service, and starts one over a folder you name under datasheets, so write datasheets: [%s] (agni issue 2523)", strings.Join(fix, ", ")))
	}
	if err := validID("name", y.Name); err != nil {
		return fail(err)
	}
	cfg := &webapi.AnalysisConfig{}
	var err error
	if cfg.Conventions, err = parseConventions(&y.Conventions); err != nil {
		return fail(err)
	}
	var dirs []ChecklistDir
	if cfg.Checklists, dirs, err = parseChecklists(&y.Checklists); err != nil {
		return fail(err)
	}
	if !y.Intent.IsZero() && y.Intent.Tag != "!!null" {
		if cfg.Intent, err = intent.DecodeSection(&y.Intent); err != nil {
			return fail(err)
		}
	}
	if !y.BomMapping.IsZero() && y.BomMapping.Tag != "!!null" {
		cfg.Bom = &configpb.BomMapping{}
		if err := yamlpb.Decode(&y.BomMapping, cfg.Bom); err != nil {
			return fail(fmt.Errorf("bom_mapping: %w", err))
		}
	}
	if !y.ApprovedParts.IsZero() && y.ApprovedParts.Tag != "!!null" {
		if y.ApprovedParts.Kind != yaml.SequenceNode {
			return fail(fmt.Errorf("approved_parts: want a list of {part_number, sources}"))
		}
		for i, n := range y.ApprovedParts.Content {
			ap := &ir.ApprovedPart{}
			if err := yamlpb.Decode(n, ap); err != nil {
				return fail(fmt.Errorf("approved_parts[%d]: %w", i, err))
			}
			if ap.GetPartNumber() == "" || len(ap.GetSources()) == 0 {
				return fail(fmt.Errorf("approved_parts[%d]: an entry names its part_number and at least one source", i))
			}
			cfg.ApprovedParts = append(cfg.ApprovedParts, ap)
		}
	}
	if err := parsePackChecks(&y, cfg); err != nil {
		return fail(err)
	}
	src := y.sources()
	src.ChecklistDirs = dirs
	if src.Extends != "" {
		if err := validSource("extends", src.Extends); err != nil {
			return fail(err)
		}
		if path.Base(CleanRel(src.Extends)) != ProjectDescriptor {
			return fail(fmt.Errorf("extends %q must name a %s, the descriptor this one layers on", src.Extends, ProjectDescriptor))
		}
	}
	for _, ref := range src.Datasheets {
		if err := validDatasheet(ref); err != nil {
			return fail(err)
		}
	}
	for field, refs := range map[string][]string{"profiles": src.Profiles, "symbols": src.Symbols, "lib": src.Lib, "queries": src.Queries, "rules": src.Rules} {
		for _, ref := range refs {
			if err := validSource(field, ref); err != nil {
				return fail(err)
			}
		}
	}
	return y, cfg, src, nil
}

// parseConventions binds a descriptor's conventions section to its proto. An absent section is nil,
// meaning the vocabulary the descriptor inherits, or the engine's.
func parseConventions(n *yaml.Node) (*configpb.NamingConvention, error) {
	if n.IsZero() || n.Tag == "!!null" {
		return nil, nil
	}
	conv := &configpb.NamingConvention{}
	if err := yamlpb.Decode(n, conv); err != nil {
		return nil, fmt.Errorf("conventions: %w", err)
	}
	return conv, nil
}

// parseChecklists reads a descriptor's checklists section. The section maps a name to a review
// manifest. parseChecklists keeps the written order, since the first checklist is the default. Each
// manifest is validated here, so a malformed checklist fails the load and names the checklist.
//
// A manifest's YAML uses the review package's authoring form. That form spells an item's binding
// flat, and the proto nests it. So review.Load reads each manifest and the result is converted,
// rather than bound to the proto.
//
// A checklist may name items_dir, a folder of item files, in place of areas (agni issue 1812). Its
// entry then holds the name alone, and the ChecklistDir returned for it says where the items are.
// ResolveChecklistDirs reads them, since only the caller can read the descriptor's folder.
func parseChecklists(n *yaml.Node) ([]*webapi.NamedChecklist, []ChecklistDir, error) {
	if n.IsZero() || n.Tag == "!!null" {
		return nil, nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("line %d: checklists must map a name to a checklist, as checklists: {review: {areas: [...]}}", n.Line)
	}
	var out []*webapi.NamedChecklist
	var dirs []ChecklistDir
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		name := strings.TrimSpace(k.Value)
		if k.Kind != yaml.ScalarNode || name == "" {
			return nil, nil, fmt.Errorf("line %d: a checklist needs a name", k.Line)
		}
		if seen[name] {
			return nil, nil, fmt.Errorf("line %d: checklist %q is declared twice", k.Line, name)
		}
		seen[name] = true
		if v.Kind != yaml.MappingNode {
			return nil, nil, fmt.Errorf("line %d: checklist %q must be a checklist (name, areas)", v.Line, name)
		}
		if dir, ok, err := itemsDir(name, v); err != nil {
			return nil, nil, err
		} else if ok {
			var head struct {
				Name string `yaml:"name"`
			}
			_ = v.Decode(&head)
			dirs = append(dirs, ChecklistDir{Index: len(out), Name: name, Dir: dir})
			out = append(out, &webapi.NamedChecklist{Name: name, Manifest: service.ManifestProto(review.Manifest{Name: head.Name})})
			continue
		}
		b, err := yaml.Marshal(v)
		if err != nil {
			return nil, nil, fmt.Errorf("checklist %q: %w", name, err)
		}
		man, err := review.Load(strings.NewReader(string(b)))
		if err != nil {
			return nil, nil, fmt.Errorf("checklist %q (line %d): %w", name, v.Line, err)
		}
		out = append(out, &webapi.NamedChecklist{Name: name, Manifest: service.ManifestProto(man)})
	}
	return out, dirs, nil
}

// itemsDir reads a checklist's items_dir, cleaned, and reports whether it has one. A checklist with
// items_dir holds only a name beside it, and the folder must sit inside the descriptor's folder.
func itemsDir(name string, v *yaml.Node) (string, bool, error) {
	var dir string
	found := false
	other := -1
	for j := 0; j+1 < len(v.Content); j += 2 {
		switch v.Content[j].Value {
		case "items_dir":
			found, dir = true, v.Content[j+1].Value
		case "name":
		default:
			if other < 0 {
				other = j
			}
		}
	}
	if !found {
		return "", false, nil
	}
	if other >= 0 {
		k := v.Content[other]
		return "", false, fmt.Errorf("line %d: checklist %q names items_dir, so its items come from that folder; remove %s, or drop items_dir and list the areas here", k.Line, name, k.Value)
	}
	if err := validRel(fmt.Sprintf("checklist %q items_dir", name), dir); err != nil {
		return "", false, err
	}
	return CleanRel(dir), true, nil
}

// CleanRel normalizes a descriptor-relative file name for comparison (forward slashes, no `./`, no
// trailing slash). It is exported because the store joins on this rule. A second definition of
// "clean" would stop a companion being recognised as one.
func CleanRel(rel string) string {
	return path.Clean(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"))
}

func orName(title, name string) string {
	if title != "" {
		return title
	}
	return name
}

// decodeStrict decodes YAML with unknown fields rejected.
func decodeStrict(r io.Reader, out any) error {
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		if err == io.EOF {
			return fmt.Errorf("is empty")
		}
		return err
	}
	return nil
}

// validID checks one declared id against idPattern, with a message that says what is allowed rather
// than echoing the regexp.
func validID(field, id string) error {
	if id == "" {
		return fmt.Errorf("%s is required", field)
	}
	if !idPattern.MatchString(id) {
		return fmt.Errorf("%s %q is not a valid id: lowercase letters, digits, '-', '_' and '.', starting with a letter or digit", field, id)
	}
	return nil
}

// validRel checks that a descriptor's file reference is inside the descriptor's own folder. It
// rejects an absolute path and one climbing out with `..`. A descriptor is read on behalf of
// whoever mounted the folder, and its author may never have had access to a path outside it, so it
// must not name one.
func validRel(field, rel string) error {
	clean := CleanRel(rel)
	switch {
	case rel == "" || clean == "." || clean == "":
		return fmt.Errorf("%s is empty", field)
	case path.IsAbs(clean) || strings.HasPrefix(rel, "/"):
		return fmt.Errorf("%s %q must be relative to the design folder, not absolute", field, rel)
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return fmt.Errorf("%s %q must stay inside the design folder", field, rel)
	}
	return nil
}

// validSource checks the shape of one source in a descriptor. A source is a mount:// URI or a path
// relative to the descriptor. A relative path may climb with `..`, since the containment boundary
// is the mount and mounts.URI.Join refuses a path that leaves it.
func validSource(field, ref string) error {
	ref = strings.TrimSpace(ref)
	switch {
	case ref == "":
		return fmt.Errorf("%s names an empty path", field)
	case strings.HasPrefix(ref, mounts.Scheme):
		if _, err := mounts.ParseURI(ref); err != nil {
			return fmt.Errorf("%s %q: %w", field, ref, err)
		}
		return nil
	case strings.Contains(ref, "://"):
		return fmt.Errorf("%s %q: a source is a path relative to the descriptor or a %s URI", field, ref, mounts.Scheme)
	case path.IsAbs(CleanRel(ref)) || strings.HasPrefix(ref, "/"):
		return fmt.Errorf("%s %q must be relative to the descriptor, not absolute", field, ref)
	}
	return nil
}

// DatasheetFolderScheme starts a datasheets entry naming a folder beside the descriptor, as in
// file://./params. Any other entry is an http:// or https:// datasheet service.
const DatasheetFolderScheme = "file://"

// DatasheetFolderRef is the datasheets entry for a folder at rel beside the descriptor, as
// file://./params or file://../shared/params.
func DatasheetFolderRef(rel string) string {
	rel = CleanRel(rel)
	if !strings.HasPrefix(rel, ".") {
		rel = "./" + rel
	}
	return DatasheetFolderScheme + rel
}

// DatasheetFolder returns the descriptor-relative folder a datasheets entry names, and false for a
// service URL.
func DatasheetFolder(ref string) (string, bool) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(ref), DatasheetFolderScheme)
	if !ok {
		return "", false
	}
	return rest, true
}

// validDatasheet checks a datasheets entry's shape: an http:// or https:// URL with a host, or
// file:// and a path relative to the descriptor.
func validDatasheet(ref string) error {
	if dir, ok := DatasheetFolder(ref); ok {
		if strings.Contains(dir, "://") {
			return fmt.Errorf("datasheets %q: a folder is file:// and a path relative to the descriptor, as file://./params", ref)
		}
		return validSource("datasheets", dir)
	}
	u, err := url.Parse(strings.TrimSpace(ref))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("datasheets %q: name a datasheet service as http:// or https://, or a folder beside the descriptor as file://./params", ref)
	}
	return nil
}

// WriteProject writes a `project.yaml`, the write half of ParseProject. It lives here so the
// descriptor SHAPE has one definition, and TestDescriptorRoundTrip pins the two halves together.
//
// src names the project's parent and its file tiers, as ParseProject returns them. A scaffolder
// appends the conventions and checklists sections. Their content is prose for an operator to edit,
// and this writer has no value of its own to put there.
//
// header is prose written as a YAML comment above the document, "" for none.
func WriteProject(w io.Writer, header, id, title string, src Sources) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("project id %q must match %s", id, idPattern)
	}
	y := descriptorYAML{Name: id, Title: title}
	y.setSources(src)
	return writeDescriptor(w, header, y)
}

// WriteDesign writes a `design.yaml`, the write half of ParseDesign.
//
// entry and companions are descriptor-relative names. WriteDesign checks and cleans them as
// ParseDesign does, so a caller cannot write a descriptor that ParseDesign would reject. src.Extends names the
// design's project, "" for a design in none.
func WriteDesign(w io.Writer, header, id, title, entry string, companions []string, src Sources) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("design id %q must match %s", id, idPattern)
	}
	if entry == "" {
		return fmt.Errorf("design %q needs an entry", id)
	}
	if err := validRel("entry", entry); err != nil {
		return err
	}
	y := descriptorYAML{Name: id, Title: title, Entry: CleanRel(entry)}
	for _, c := range companions {
		if err := validRel("companions", c); err != nil {
			return err
		}
		y.Companions = append(y.Companions, CleanRel(c))
	}
	y.setSources(src)
	return writeDescriptor(w, header, y)
}

func (y *descriptorYAML) setSources(src Sources) {
	y.Extends = src.Extends
	y.Profiles, y.Datasheets, y.Symbols, y.Lib, y.Queries, y.Rules = src.Profiles, src.Datasheets, src.Symbols, src.Lib, src.Queries, src.Rules
}

// writeDescriptor emits the optional comment header then the marshalled document.
func writeDescriptor(w io.Writer, header string, doc any) error {
	if header != "" {
		for line := range strings.SplitSeq(strings.TrimRight(header, "\n"), "\n") {
			var err error
			if line == "" {
				_, err = fmt.Fprintln(w, "#")
			} else {
				_, err = fmt.Fprintln(w, "# "+line)
			}
			if err != nil {
				return err
			}
		}
	}
	b, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// parsePackChecks binds a descriptor's edge_classes, group_kinds and asserts sections into cfg, then
// checks them together, since an assert names kinds and edge classes beside it (agni 2491).
func parsePackChecks(y *descriptorYAML, cfg *webapi.AnalysisConfig) error {
	doc := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, f := range []struct {
		key  string
		node *yaml.Node
	}{{"edge_classes", &y.EdgeClasses}, {"group_kinds", &y.GroupKinds}, {"asserts", &y.Asserts}} {
		if f.node.IsZero() || f.node.Tag == "!!null" {
			continue
		}
		doc.Content = append(doc.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: f.key, Line: f.node.Line}, f.node)
	}
	if len(doc.Content) == 0 {
		return nil
	}
	if err := yamlpb.Decode(doc, cfg); err != nil {
		return err
	}
	return pack.Checks{EdgeClasses: cfg.GetEdgeClasses(), GroupKinds: cfg.GetGroupKinds(), Asserts: cfg.GetAsserts()}.Validate()
}
