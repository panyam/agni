package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/jaala/ns"
)

// LibraryModule is one module of a project's own derived relations, as a ConfigResolver read it. It
// holds the module path that its members register under, the module's language and text, and Source.
// Source says where the module was read from, and an error names it so a reader can find the file.
type LibraryModule struct {
	Path     string
	Language string
	Text     string
	Source   string
}

// Registry returns the query vocabulary for this overlay's queries. That is the process default,
// plus the project's own library when it has one (agni issue 773). An overlay with no library gets
// facts.DefaultRegistry itself, so nothing changes for a project that declares none.
//
// A library is composed once per distinct content and cached, because a server answers many queries
// over one project and composing checks every module. An error names the module's file. If the
// shipped vocabulary already defines a member's path, the member is refused by name before
// composition. The vocabulary's own message for that names the path and not the file that caused it.
func (o Overlay) Registry() (*facts.Registry, error) {
	if len(o.Library) == 0 && len(o.LibraryDocs) == 0 {
		return facts.DefaultRegistry(), nil
	}
	key := libraryKey(o.Library, o.LibraryDocs)
	if v, ok := libraryCache.Load(key); ok {
		e := v.(libraryEntry)
		return e.reg, e.err
	}
	reg, err := composeLibrary(o.Library, o.LibraryDocs)
	libraryCache.Store(key, libraryEntry{reg, err})
	return reg, err
}

// libraryCache holds every library composition this process has made, keyed on the library's content
// (libraryKey). A project edited on disk has new content and so a new key; the number of distinct
// libraries a server sees is small, so entries are not evicted.
var libraryCache sync.Map

type libraryEntry struct {
	reg *facts.Registry
	err error
}

func libraryKey(mods []LibraryModule, docs map[string]string) string {
	h := sha256.New()
	for _, m := range mods {
		fmt.Fprintf(h, "%q %q %q\n", m.Path, m.Language, m.Text)
	}
	for _, p := range slices.Sorted(maps.Keys(docs)) {
		fmt.Fprintf(h, "doc %q %q\n", p, docs[p])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func composeLibrary(mods []LibraryModule, docs map[string]string) (*facts.Registry, error) {
	base := facts.DefaultRegistry().Vocabulary()
	definedBy := map[string]string{} // member path -> the module source that defines it, across the library
	ms := make([]ns.Module, 0, len(mods))
	seen := map[string]bool{}
	for _, m := range mods {
		// A module can reach a query twice, when --lib names a project's lib/ or a request sends it
		// inline. It counts as one module. Two DIFFERENT definitions of one member are still refused
		// below.
		if k := m.Path + "\x00" + m.Language + "\x00" + m.Text; seen[k] {
			continue
		} else {
			seen[k] = true
		}
		names, err := query.ModuleMembers(m.Text)
		if err != nil {
			return nil, fmt.Errorf("library module %s: %w", m.Source, err)
		}
		for _, n := range names {
			p := n
			if m.Path != "" {
				p = m.Path + "." + n
			}
			if base.Has(p) {
				return nil, fmt.Errorf("library module %s defines %s, which agni already defines; a library may add members to a module but not replace one", m.Source, p)
			}
			if prev, ok := definedBy[p]; ok {
				return nil, fmt.Errorf("library modules %s and %s both define %s", prev, m.Source, p)
			}
			definedBy[p] = m.Source
		}
		ms = append(ms, ns.Module{Path: m.Path, Language: m.Language, Text: m.Text, Origin: m.Source})
	}
	opts := append(facts.Registered(), facts.WithModules(ms...))
	if len(docs) > 0 {
		opts = append(opts, facts.WithDocs(docs))
	}
	reg, err := facts.NewRegistry(opts...)
	if err != nil {
		// Each module's Origin is its source, so the fact layer's error names the file to fix.
		return nil, fmt.Errorf("library: %w", err)
	}
	return reg, nil
}

// inlineLibrary reads the library modules and pages a config carries as values (agni issue 788). An
// empty language is datalog, and an empty source names the module after the request it came in.
func inlineLibrary(cfg *webapi.AnalysisConfig) ([]LibraryModule, map[string]string) {
	var mods []LibraryModule
	for _, m := range cfg.GetLibraryModules() {
		lm := LibraryModule{Path: m.GetPath(), Language: m.GetLanguage(), Text: m.GetText(), Source: m.GetSource()}
		if lm.Language == "" {
			lm.Language = datalogLanguage
		}
		if lm.Source == "" {
			lm.Source = "request:" + lm.Path
		}
		mods = append(mods, lm)
	}
	var docs map[string]string
	if d := cfg.GetLibraryDocs(); len(d) > 0 {
		docs = maps.Clone(d)
	}
	return mods, docs
}

// datalogLanguage is the module language agni registers. A module naming no language is in it.
const datalogLanguage = "datalog"

// mergeDocs layers b's pages over a's without changing either.
func mergeDocs(a, b map[string]string) map[string]string {
	if len(b) == 0 {
		return a
	}
	out := maps.Clone(a)
	if out == nil {
		out = map[string]string{}
	}
	maps.Copy(out, b)
	return out
}

// LibraryWarnings lints the overlay's own library modules (agni issue 1963). Each warning's message
// starts with the module's source, so it names the file to fix. A module that does not parse is
// skipped here, since Registry refuses it with the parse error. It is nil for an overlay with no
// library.
func (o Overlay) LibraryWarnings() []*webapi.QueryWarning {
	var out []*webapi.QueryWarning
	for _, m := range o.Library {
		ws, err := query.LintModule(m.Text)
		if err != nil {
			continue
		}
		for _, w := range ws {
			out = append(out, &webapi.QueryWarning{Rule: w.Rule, Message: m.Source + ": " + w.Message})
		}
	}
	return out
}
