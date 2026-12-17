package service

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/stdlib/lib"
)

// A library held every kind a read changes the model with in one record, and a design named its
// libraries in order. Each kind is a resource of its own since agni issue 2677, and agni issue 2692
// converts what a server still keeps as libraries. Imagine a server whose project lab names library
// lab, and lab holds a lexicon, a BOM mapping and two symbol folders. At start, the server makes
// lexicons/lab, bomMappings/lab, symbolPacks/lab and symbolPacks/lab-2, and sets project lab's
// read config to name them. Then it deletes library lab, so the next start finds nothing to convert.

// LibraryConversion is what ConvertLibraries reads and writes.
type LibraryConversion struct {
	// Libraries is the store the server kept libraries in, and Blobs reads their files.
	Libraries KeptStore
	Blobs     BlobSource
	// Each kind's keeper takes the records a library converts into.
	Lexicons, BomMappings, PartLists, SymbolPacks, Modules *KeptService
	// Designs and Projects are rewritten to name the new records by kind.
	Designs  *DesignService
	Projects *ProjectService
	// Log says what the conversion did and what it could not carry over.
	Log func(format string, args ...any)
}

// converted is what one library became: a reference per kind it held.
type converted struct {
	lexicon, bomMapping, partList string
	symbolPacks, modules          []string
}

// ConvertLibraries converts each library the store keeps into the kinds a read config names, points
// each design and project that named it at them, and deletes the library. A record a library would
// convert into that exists already is left as it is and logged. A linked library converts into
// records with no link, and is logged, since a team follows its repo by running agni config push.
// A library's module docs have no home, so they are logged and dropped. It returns how many
// libraries it converted.
func ConvertLibraries(ctx context.Context, c LibraryConversion) (int, error) {
	if c.Libraries == nil {
		return 0, nil
	}
	libs, err := c.Libraries.Records(ctx)
	if err != nil || len(libs) == 0 {
		return 0, err
	}
	if c.Log == nil {
		c.Log = func(string, ...any) {}
	}
	src := newKeptService(librariesKind, c.Libraries, c.Blobs)
	out := map[string]converted{}
	for _, l := range libs {
		conv, err := c.library(ctx, src, l)
		if err != nil {
			return 0, fmt.Errorf("converting %s: %w", l.GetName(), err)
		}
		out[l.GetName()] = conv
	}
	if err := c.projects(ctx, out); err != nil {
		return 0, err
	}
	if err := c.designs(ctx, out); err != nil {
		return 0, err
	}
	for _, l := range libs {
		id, _ := librariesKind.id(l.GetName())
		if err := c.Libraries.DeleteRecord(ctx, id); err != nil && !errors.Is(err, ErrNotFound) {
			return 0, fmt.Errorf("deleting %s after converting it: %w", l.GetName(), err)
		}
	}
	return len(libs), nil
}

// library converts one library into a record per kind it holds.
func (c LibraryConversion) library(ctx context.Context, src *KeptService, l *storepb.KeptRecord) (converted, error) {
	var out converted
	id, _ := librariesKind.id(l.GetName())
	cfg := libraryConfigOf(l.GetConfig())
	if l.GetSource() != nil {
		c.Log("note: %s was linked to %s; its records are copies with no link, and agni config push follows the repo", l.GetName(), path.Join(l.GetSource().GetMount(), l.GetSource().GetPath()))
	}
	keep := func(k *KeptService, kind, recID string, rec *storepb.KeptRecord) (string, error) {
		name := k.kind.prefix + recID
		if _, err := k.Kept(ctx, name); err == nil {
			c.Log("note: %s exists, so %s's %s is not copied into it", name, l.GetName(), kind)
			return name, nil
		} else if !errors.Is(err, ErrNotFound) {
			return "", err
		}
		rec.Title = l.GetTitle()
		if _, err := k.create(ctx, recID, rec); err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		c.Log("note: made %s from %s", name, l.GetName())
		return name, nil
	}
	var err error
	if cfg.GetLexicon() != nil && c.Lexicons != nil {
		if out.lexicon, err = keep(c.Lexicons, "lexicon", id, lexiconsKind.record("", "", &webapi.LibraryConfig{Lexicon: cfg.GetLexicon()})); err != nil {
			return out, err
		}
	}
	if cfg.GetBom() != nil && c.BomMappings != nil {
		if out.bomMapping, err = keep(c.BomMappings, "BOM mapping", id, bomMappingsKind.record("", "", &webapi.LibraryConfig{Bom: cfg.GetBom()})); err != nil {
			return out, err
		}
	}
	if len(cfg.GetApprovedParts()) > 0 && c.PartLists != nil {
		if out.partList, err = keep(c.PartLists, "approved parts", id, partListsKind.record("", "", &webapi.LibraryConfig{ApprovedParts: cfg.GetApprovedParts()})); err != nil {
			return out, err
		}
	}
	if c.SymbolPacks != nil {
		for i, folder := range cfg.GetSymbolPathUris() {
			packID := id
			if i > 0 {
				packID = fmt.Sprintf("%s-%d", id, i+1)
			}
			rec := &storepb.KeptRecord{Config: &webapi.AnalysisConfig{}}
			if strings.Contains(folder, "://") {
				rec.Config = symbolPackRecord(&webapi.SymbolPackConfig{Folder: folder})
			} else {
				rec.Files = filesUnder(l.GetFiles(), folder, func(key string) bool { return validSymbolKey(key) == nil })
			}
			name, err := keep(c.SymbolPacks, "symbols "+folder, packID, rec)
			if err != nil {
				return out, err
			}
			out.symbolPacks = append(out.symbolPacks, name)
		}
	}
	if c.Modules != nil {
		mods, err := c.modulesOf(ctx, src, l, cfg)
		if err != nil {
			return out, err
		}
		for _, m := range mods {
			name, err := keep(c.Modules, "module "+m.GetPath(), m.GetPath(), &storepb.KeptRecord{Config: moduleRecord(&webapi.ModuleConfig{Path: m.GetPath(), Language: m.GetLanguage(), Text: m.GetText()})})
			if err != nil {
				return out, err
			}
			out.modules = append(out.modules, name)
		}
	}
	return out, nil
}

// modulesOf is every module a library holds: the ones it keeps as values, and the .dl files in each
// of its own lib folders. A lib folder on a mount stays out, and so do a module's docs, each logged.
func (c LibraryConversion) modulesOf(ctx context.Context, src *KeptService, l *storepb.KeptRecord, cfg *webapi.LibraryConfig) ([]*webapi.LibraryModule, error) {
	mods := slices.Clone(cfg.GetLibraryModules())
	for _, folder := range cfg.GetLibraryUris() {
		if strings.Contains(folder, "://") {
			c.Log("note: %s's lib %s is on a mount, so it converts into no module; agni config push keeps it", l.GetName(), folder)
			continue
		}
		fsys := fstest.MapFS{}
		for _, f := range filesUnder(l.GetFiles(), folder, func(string) bool { return true }) {
			b, ok := src.blobs(ctx, f.GetSha256())
			if !ok {
				return nil, fmt.Errorf("%s's %s/%s: contents %s are missing", l.GetName(), folder, f.GetPath(), f.GetSha256())
			}
			fsys[f.GetPath()] = &fstest.MapFile{Data: b}
		}
		read, docs, err := lib.Read(fsys)
		if err != nil {
			return nil, fmt.Errorf("%s's lib %s: %w", l.GetName(), folder, err)
		}
		if len(docs) > 0 {
			c.Log("note: %s's lib %s holds %d module docs, which a module on the server does not keep", l.GetName(), folder, len(docs))
		}
		for _, m := range read {
			mods = append(mods, &webapi.LibraryModule{Path: m.Path, Text: m.Text})
		}
	}
	if len(cfg.GetLibraryDocs()) > 0 {
		c.Log("note: %s holds %d module docs, which a module on the server does not keep", l.GetName(), len(cfg.GetLibraryDocs()))
	}
	return mods, nil
}

// filesUnder is each of files under folder that want accepts, keyed by its path under folder.
func filesUnder(files []*webapi.SnapshotFile, folder string, want func(key string) bool) []*webapi.SnapshotFile {
	prefix := path.Clean(folder) + "/"
	if prefix == "./" {
		prefix = ""
	}
	var out []*webapi.SnapshotFile
	for _, f := range files {
		key, ok := strings.CutPrefix(f.GetPath(), prefix)
		if !ok || !want(key) {
			continue
		}
		out = append(out, &webapi.SnapshotFile{Path: key, Sha256: f.GetSha256(), Size: f.GetSize()})
	}
	return out
}

// configsFor is the read config and the modules a list of libraries reads as, in the order they
// layered: a later library's lexicon, BOM mapping or part list replaces an earlier one's, and symbol
// packs and modules gather in order. A library the server no longer keeps adds nothing.
func configsFor(libs []string, out map[string]converted) (*webapi.ReadConfig, []string) {
	rc := &webapi.ReadConfig{}
	var mods []string
	for _, n := range libs {
		base, _ := SplitVersion(n)
		c, ok := out[base]
		if !ok {
			continue
		}
		if c.lexicon != "" {
			rc.Lexicon = c.lexicon
		}
		if c.bomMapping != "" {
			rc.BomMapping = c.bomMapping
		}
		if c.partList != "" {
			rc.PartList = c.partList
		}
		rc.SymbolPacks = appendNew(rc.SymbolPacks, c.symbolPacks...)
		mods = appendNew(mods, c.modules...)
	}
	return rc, mods
}

// projects points each project that named default libraries at what they became. A field the
// project's read config sets already keeps its value, since it layered after the libraries.
func (c LibraryConversion) projects(ctx context.Context, out map[string]converted) error {
	if c.Projects == nil || c.Projects.records == nil {
		return nil
	}
	ps, err := c.Projects.records.List(ctx)
	if err != nil {
		return err
	}
	for _, p := range ps {
		libs := p.GetDefaultLibraries()
		if len(libs) == 0 {
			continue
		}
		id, _ := ProjectID(p.GetName())
		if _, err := c.Projects.records.Update(ctx, id, func(p *webapi.Project) error {
			rc, mods := configsFor(libs, out)
			p.ReadConfig = nilIfEmptyRead(layerReadConfig(rc, p.GetReadConfig()))
			p.CheckConfig = withModules(p.GetCheckConfig(), mods)
			p.DefaultLibraries = nil
			return nil
		}); err != nil {
			return fmt.Errorf("pointing %s at its converted libraries: %w", p.GetName(), err)
		}
		c.Log("note: %s reads under %s in place of %s", p.GetName(), strings.Join(refsOf(configsFor(libs, out)), ", "), strings.Join(libs, ", "))
	}
	return nil
}

// designs points each design that named libraries at what they became. A design's symbol packs and
// modules replace its project's as a whole list, so a design that adds either of its own starts its
// list from its project's libraries, as the layering did. A frozen design names its libraries at a
// version, and each converted record holds the library's latest content, so it is logged.
func (c LibraryConversion) designs(ctx context.Context, out map[string]converted) error {
	if c.Designs == nil {
		return nil
	}
	ds, _, err := c.Designs.catalog.Designs(ctx)
	if err != nil {
		return err
	}
	projectLibs := map[string][]string{}
	if c.Projects != nil && c.Projects.records != nil {
		ps, err := c.Projects.records.List(ctx)
		if err != nil {
			return err
		}
		for _, p := range ps {
			projectLibs[p.GetName()] = p.GetDefaultLibraries()
		}
	}
	for _, d := range ds {
		if d.GetReadOnly() || len(d.GetLibraries()) == 0 {
			continue
		}
		own := d.GetLibraries()
		frozen := d.GetShipReport() != ""
		project, err := c.Designs.projectOf(ctx, d)
		if err != nil {
			return err
		}
		if _, err := c.Designs.catalog.UpdateDesign(ctx, d.GetName(), func(rec *DesignRecord) {
			rc, mods := configsFor(own, out)
			if len(rc.GetSymbolPacks()) > 0 || len(mods) > 0 {
				all, allMods := configsFor(append(slices.Clone(projectLibs[project]), own...), out)
				if len(rc.GetSymbolPacks()) > 0 {
					rc.SymbolPacks = all.GetSymbolPacks()
				}
				if len(mods) > 0 {
					mods = allMods
				}
			}
			rec.ReadConfig = nilIfEmptyRead(layerReadConfig(rc, rec.ReadConfig))
			rec.CheckConfig = withModules(rec.CheckConfig, mods)
			rec.Libraries = nil
		}); err != nil {
			return fmt.Errorf("pointing %s at its converted libraries: %w", d.GetName(), err)
		}
		if frozen {
			c.Log("note: %s was frozen under %s; it now reads their latest content", d.GetName(), strings.Join(own, ", "))
		}
	}
	return nil
}

// withModules adds mods to c's modules, keeping c's own first.
func withModules(c *webapi.CheckConfig, mods []string) *webapi.CheckConfig {
	if len(mods) == 0 {
		return c
	}
	out := &webapi.CheckConfig{RuleSets: slices.Clone(c.GetRuleSets()), Modules: appendNew(slices.Clone(c.GetModules()), mods...)}
	return out
}

// refsOf lists a read config's references and the modules beside it, for a log line.
func refsOf(rc *webapi.ReadConfig, mods []string) []string {
	return append(readConfigRefs(rc), mods...)
}
