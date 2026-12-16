package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// cliMountSpecs holds the --mount flag values. It is a root PERSISTENT flag, so the same
// `name=path` form works on every subcommand, serve included.
var cliMountSpecs []string

// maxProjectWalk bounds how far above a named file the CLI looks for a project descriptor when it
// has to mint a mount. It stops short of the filesystem root. A stored review is recorded under the
// mount's authority, and a stray `project.yaml` far up someone's home directory must never be it.
const maxProjectWalk = 4

// cliWorkspace is the CLI's mount table. A server is handed its mounts by an operator and the CLI
// is handed a PATH. So this table turns each argument into an artifact URI, and the URI's authority
// names one of this table's mounts.
//
// It has three tiers, most explicit first.
//
//  1. An argument that already IS a URI is taken as written. Its authority must be a mount declared
//     with --mount, so a URI can say which mount you mean but never name a place no mount covers.
//  2. A path inside a DECLARED mount is addressed through it. Point the CLI at the same --mount a
//     server uses and the two produce identical URIs for the same design, so a stored review
//     created either way is directly comparable.
//  3. A path outside every declared mount gets a mount MINTED for it, rooted at the enclosing
//     project when one resolves and at the file's own directory otherwise.
//
// Tier 3 keeps `agni check some/board.edn` working with no configuration. It roots the minted mount
// at the project rather than the filesystem root, and that keeps a host path out of the URI. A URI
// carrying `/Users/<someone>` would be recorded verbatim into every review document of the run.
type cliWorkspace struct {
	mu       sync.Mutex
	declared []mounts.Mount
	minted   []mounts.Mount
}

// newCLIWorkspace parses the --mount flags once. A malformed spec is an error here rather than at
// first use, so a typo fails before any design is read.
func newCLIWorkspace() (*cliWorkspace, error) {
	declared, err := mountset.Parse(cliMountSpecs)
	if err != nil {
		return nil, err
	}
	return &cliWorkspace{declared: declared}, nil
}

// Mounts returns every mount this run can resolve. The declared ones come first, then any minted
// along the way. A declared mount wins a name collision, matching mountset.Merge, since the operator
// typed it and so it states the more specific intent.
func (w *cliWorkspace) Mounts() []mounts.Mount {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append(append([]mounts.Mount{}, w.declared...), w.minted...)
}

// URI turns one command-line argument into an artifact URI, applying the three tiers above.
//
// A path that does not exist is NOT an error here, because the reader already produces the
// not-found message a user knows.
func (w *cliWorkspace) URI(arg string) (mounts.URI, error) {
	if strings.HasPrefix(arg, mounts.Scheme) {
		u, err := mounts.ParseURI(arg)
		if err != nil {
			return mounts.URI{}, err
		}
		if _, ok := mountset.Find(w.Mounts(), u.Mount); !ok {
			return mounts.URI{}, fmt.Errorf("%s names mount %q, which was not declared; pass --mount %s=<path>", arg, u.Mount, u.Mount)
		}
		return u, nil
	}
	abs, err := filepath.Abs(arg)
	if err != nil {
		return mounts.URI{}, err
	}
	if u, ok := w.inDeclared(abs); ok {
		return u, nil
	}
	return w.mint(abs)
}

// Declared reports whether name is a mount the OPERATOR named, through --mount or an agni.yaml, as
// opposed to one this run minted for an argument no declared mount covered.
//
// A server started from the same table resolves a declared name to the same root, while a minted
// one means nothing outside this process. Some callers turn a URI into something an OTHER process
// will follow, and those callers have to know which kind they hold.
//
// It reads w.declared rather than w.Mounts(), which merges in the minted ones and would answer yes
// to both.
func (w *cliWorkspace) Declared(name string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := mountset.Find(w.declared, name)
	return ok
}

// inDeclared addresses an absolute path through a mount that contains it. It searches w.Mounts(), so
// a mount this run already minted counts too, and a second argument under it reuses that mount. The
// longest root wins, so nested mounts resolve to the most specific one rather than to whichever was
// typed first.
func (w *cliWorkspace) inDeclared(abs string) (mounts.URI, bool) {
	var best mounts.Mount
	var bestRel string
	for _, m := range w.Mounts() {
		rel, err := filepath.Rel(m.Source, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		if best.Name == "" || len(m.Source) > len(best.Source) {
			best, bestRel = m, rel
		}
	}
	if best.Name == "" {
		return mounts.URI{}, false
	}
	u, err := mounts.NewURI(best.Name, filepath.ToSlash(bestRel))
	if err != nil {
		return mounts.URI{}, false
	}
	return u, true
}

// mintedMountName names the mount minted for a path with no project above it.
const mintedMountName = "files"

// browserMount is the viewer's own mount for files dropped on a page (BROWSER_MOUNT in
// web/src/wasm/drop.ts). A minted mount never takes that name, or the Load page would read the
// design as a drop and ask for the browser engine.
const browserMount = "local"

// mint creates a mount for a path that no declared mount covers, rooted at the enclosing project
// when one resolves and at the file's own directory otherwise, then addresses the path through it.
//
// Rooting at the PROJECT makes the URI mean something off this machine.
// `mount://gateway/boards/gateway/gateway.edn` says which design of which project, and reads the
// same as the URI a server with that project mounted would produce.
func (w *cliWorkspace) mint(abs string) (mounts.URI, error) {
	root, name, err := projectRootAbove(abs)
	if err != nil {
		return mounts.URI{}, err
	}
	if root == "" {
		root = filepath.Dir(abs)
		if fi, err := os.Stat(abs); err == nil && fi.IsDir() {
			root = abs
		}
		name = mintedMountName
	}
	w.mu.Lock()
	name = w.uniqueNameLocked(name, root)
	w.mu.Unlock()

	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return mounts.URI{}, err
	}
	return mounts.NewURI(name, filepath.ToSlash(rel))
}

// uniqueNameLocked returns the mount name to use for root, reusing an existing mount with the same
// root and otherwise suffixing until the name is free and recording the new mount as minted. The
// caller holds w.mu.
//
// The suffix covers a diff of two designs in different trees that share a project id. Without it
// the two roots would share one authority, and the second design would be unaddressable.
func (w *cliWorkspace) uniqueNameLocked(want, root string) string {
	all := append(append([]mounts.Mount{}, w.declared...), w.minted...)
	for _, m := range all {
		if m.Source == root {
			return m.Name
		}
	}
	name := want
	for n := 2; ; n++ {
		taken := name == browserMount
		for _, m := range all {
			if m.Name == name {
				taken = true
				break
			}
		}
		if !taken {
			break
		}
		name = fmt.Sprintf("%s%d", want, n)
	}
	w.minted = append(w.minted, mountset.Folder(name, root))
	return name
}

// projectRootAbove walks up from a path looking for a project descriptor, returning the folder
// holding it and the project's declared id. It returns ("", "", nil) when there is none within
// maxProjectWalk levels, and an error when one EXISTS and does not parse.
//
// The declared id becomes the mount NAME, so a design's URI is the same whether it was reached
// through the CLI or through a server.
//
// A parse error must never read as "no project here". This function decides where the mount is
// ROOTED. Suppose it answered "none" for a broken descriptor. The mount would be rooted at the
// design's own folder, and the descriptor would sit OUTSIDE the mount, where nothing downstream can
// see it. The run would then compose against the built-in vocabulary and report an
// authoritative-looking answer (agni issue 312). Issue 306 measured 40 findings that the project's
// own lexicon would not have raised, and 95 that it would have. See
// docsite/content/architecture/projects-and-designs.md#resolution-is-an-interface-not-a-path-convention.
func projectRootAbove(abs string) (root, id string, err error) {
	dir := abs
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		dir = filepath.Dir(abs)
	}
	for range maxProjectWalk + 1 {
		f, openErr := os.Open(filepath.Join(dir, projects.ProjectDescriptor)) // #nosec G304 -- reads the project descriptor under a mount root the user declared
		if openErr == nil {
			declared, _, _, parseErr := projects.ParseProject(f)
			f.Close()
			if parseErr != nil {
				// Name the DIRECTORY, since ParseProject already names the descriptor file and the
				// walk can pass several.
				return "", "", fmt.Errorf("%s: %w", dir, parseErr)
			}
			return dir, declared, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", "", nil
}

// cliWS is the workspace for this run, built once on first use.
//
// It is package-level like the flag variables, because a CLI process serves exactly one invocation
// and "the mounts for this run" is process state. Nothing mutates it after the first call. A
// server's loader reads it only for a file outside the server's folder mounts (servedLoader).
// CONSTRAINTS C22 allows that startup-default shape.
var (
	cliWSOnce sync.Once
	cliWSVal  *cliWorkspace
	cliWSErr  error
)

// workspace returns this run's mount table, parsing --mount the first time it is asked.
func workspace() (*cliWorkspace, error) {
	cliWSOnce.Do(func() { cliWSVal, cliWSErr = newCLIWorkspace() })
	return cliWSVal, cliWSErr
}

// cliArgURI turns a command-line argument into an artifact URI string for a request literal.
//
// A path that does not exist is not an error here, per cliWorkspace.URI. A failure to MINT IS
// returned. Minting fails when a governing project descriptor does not parse. Passing the raw
// argument through would leave the service no mount to resolve it against, and the design would
// compose as though it belonged to no project (agni issue 312).
func cliArgURI(arg string) (string, error) {
	if arg == "" {
		// An unsupplied optional flag comes back as "". Without this, filepath.Abs("") resolves to
		// the working directory and an absent --board-path arrives as a URI naming a real folder.
		// The service then reads that as "a board was supplied" and fails on a directory that is
		// not one.
		return "", nil
	}
	ws, err := workspace()
	if err != nil {
		return "", err
	}
	u, err := ws.URI(arg)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// cliProjects is the CLI's project resolver. It uses the filesystem-backed store and config loader
// that a server uses, over the mounts this run has (declared with --mount, or minted per argument).
//
// It goes through the same code as serve. So a design composes the same config whether it is
// checked from the terminal or in the browser, and both agree about what a board was measured
// against.
func cliProjects() *service.ProjectResolver {
	cliResolverOnce.Do(func() {
		cliResolver = &service.ProjectResolver{Store: cliProjectStore{}, Config: cliProjectConfig{}}
	})
	return cliResolver
}

// cliResolver is one resolver for the process. A command ingests a snapshot, and every service that
// the command asks holds that same snapshot (agni issue 1061). Its store and config read the mount
// table at call time, so sharing it shares no stale state.
var (
	cliResolver     *service.ProjectResolver
	cliResolverOnce sync.Once
)

// cliProjectStore and cliProjectConfig read the run's mounts at CALL time rather than holding a
// snapshot.
//
// The CLI mints a mount lazily, when an argument is first turned into a URI, and the services are
// constructed BEFORE the first argument is resolved. A resolver built from `ws.Mounts()` at
// construction holds an empty list forever, and every design silently resolves to no project,
// which looks exactly like a design that has none.
type cliProjectStore struct{}

func (cliProjectStore) store() (*projects.FSStore, error) {
	ws, err := workspace()
	if err != nil {
		return nil, err
	}
	return projects.NewFSStore(projectTrees(ws.Mounts())...).OnUnlisted(noteUnlisted), nil
}

func (c cliProjectStore) Project(ctx context.Context, name string) (*webapi.Project, error) {
	s, err := c.store()
	if err != nil {
		return nil, err
	}
	return s.Project(ctx, name)
}

func (c cliProjectStore) Projects(ctx context.Context) ([]*webapi.Project, error) {
	s, err := c.store()
	if err != nil {
		return nil, err
	}
	return s.Projects(ctx)
}

func (c cliProjectStore) ResolveDesign(ctx context.Context, uri mounts.URI) (*webapi.Design, *webapi.Project, error) {
	s, err := c.store()
	if err != nil {
		return nil, nil, err
	}
	return s.ResolveDesign(ctx, uri)
}

type cliProjectConfig struct{}

func (cliProjectConfig) ResolveConfig(ctx context.Context, cfg *webapi.AnalysisConfig, namespace string) (service.ResolvedConfig, error) {
	ws, err := workspace()
	if err != nil {
		return service.ResolvedConfig{}, err
	}
	return (&osProjectConfig{mounts: mountset.NewTable(ws.Mounts()...)}).ResolveConfig(ctx, cfg, namespace)
}

// withProjectRules splices a design's project rules onto a catalog, for the CLI's own facet
// resolution, and returns the composed Overlay beside it.
//
// The CLI resolves `--rule` and `--tag` to rule NAMES before calling the service, so its local
// catalog has to span the same name space the run will. Without this a project's own rule is
// unselectable (`--rule gateway/signal-net-naming` reports "no rules selected"), and the unfiltered
// case sends the local catalog's full name list as an explicit selection, which silently EXCLUDES
// every project rule from the run.
//
// Both results come from one service.OverlayFor call, so the CLI and the service cannot disagree.
// When the two composed separately, a `--conventions` flag naming a file the project already
// declares produced a duplicate-source error (see service/overlay.go). A caller that writes a
// results document records the Overlay's tiers. Those are the tiers the RUN attached, not the ones
// the caller's own flags named.
//
// A design with no project still gets the request's own config. A descriptor that exists and does
// not parse is an error (see ProjectResolver.Overlay).
func withProjectRules(ctx context.Context, base *check.Catalog, arg string, req *webapi.OverlayConfig) (*check.Catalog, service.Overlay, error) {
	r := cliProjects()
	// Do not return early when no project resolves. The REQUEST's own config still has to reach this
	// catalog, or `--rule <config>/<rule>` selects nothing and the empty selection silently runs the
	// whole catalog instead of the one rule asked for.
	d, p, err := cliResolveProject(ctx, arg)
	if err != nil {
		return nil, service.Overlay{}, err
	}
	ov, err := service.OverlayFor(ctx, r.Config, r.Store, p, d, req, "")
	if err != nil {
		return nil, service.Overlay{}, err
	}
	cat, err := ov.Catalog(base)
	return cat, ov, err
}

// cliResolveProject returns the design and project governing a command-line argument. Both are nil
// when the argument belongs to neither, and it errors only when something that EXISTS fails to
// parse.
//
// Absent config is ordinary, since most files on a mounted folder belong to no project. Malformed
// config is not. If a caller treated the two alike, it would run against the built-in vocabulary
// and report an authoritative-looking answer. So every CLI caller draws the line here (issue 312).
//
// An argument that names no existing path is not an error, and is left to the reader's not-found
// message.
//
// The ErrNotFound case is DEFENSIVE and no test reaches it. A store reports it for a mount it does
// not have. This CLI cannot produce that case. The workspace and the store share one mount list,
// and URI registers the mount before this call names it. The case is kept because ProjectStore is an
// interface, and an unknown mount means nothing to resolve against rather than something broken.
func cliResolveProject(ctx context.Context, arg string) (*webapi.Design, *webapi.Project, error) {
	ws, err := workspace()
	if err != nil {
		return nil, nil, err
	}
	u, err := ws.URI(arg)
	if err != nil {
		return nil, nil, err
	}
	d, p, err := cliProjects().Store.ResolveDesign(ctx, u)
	switch {
	case err == nil:
		return d, p, nil
	case errors.Is(err, service.ErrNotFound):
		return nil, nil, nil
	default:
		return nil, nil, err
	}
}

// cliProjectParent returns the project resource name to store a design's review under. It is empty
// when the design belongs to none.
//
// Empty is a real answer. Reviewing a loose file is the ordinary case on a mounted folder, and such
// a run is stored unparented, since a synthetic parent would assert ownership that does not exist.
// A descriptor that exists and does not parse is an error instead, because the design does belong
// to a project and filing its run under none would record the wrong provenance.
func cliProjectParent(ctx context.Context, arg string) (string, error) {
	_, p, err := cliResolveProject(ctx, arg)
	if err != nil {
		return "", err
	}
	return p.GetName(), nil
}

// cliProjectChecklists reports the checklists a design's project declares, in declared order, and
// the project they came from.
//
// It returns THREE distinguishable states, and the caller has something different to say for each
// one.
//
//	(nil, "")            the design belongs to no project
//	(nil, "projects/x")  it belongs to one, and that project declares no checklist
//	(lists, "projects/x")  it belongs to one that declares these
//
// Collapsing the middle case into the first would tell an operator with a real project to "pass
// --checklist" when the fix is a checklists: section in the project.yaml they already have.
//
// A descriptor that exists and does not PARSE is returned as an error, since the fix there is one
// edit to that descriptor and not --checklist either.
func cliProjectChecklists(ctx context.Context, arg string) ([]*webapi.NamedChecklist, string, error) {
	ws, err := workspace()
	if err != nil {
		return nil, "", err
	}
	u, err := ws.URI(arg)
	if err != nil {
		return nil, "", err
	}
	// ListChecklists and the viewer's picker read this same resolver, so the three cannot disagree
	// about what a project declares, inherited checklists included (agni issues 829, 859).
	return cliProjects().Checklists(ctx, u)
}

// relName returns the name that provenance records for an absolute host path. That name is the
// path within the containing mount, or the base name when no mount contains the path. A relative
// path comes back unchanged apart from slashes.
//
// It is the read-time twin of inDeclared, with the longest root winning, so it agrees with the name
// the browser would see.
//
// Only the TAIL is kept, without the mount name, because a minted mount name is local to this
// process and a stored document carrying it would name something the reader cannot resolve. The
// tail is what `CheckReport.source` promises.
//
// The base-name fallback covers a file outside every mount, such as a symbol library found through
// --symbol-path. It drops the directory so a host path is never published.
func (w *cliWorkspace) relName(abs string) string {
	if !filepath.IsAbs(abs) {
		return filepath.ToSlash(abs)
	}
	roots := make([]string, 0, len(w.Mounts()))
	for _, m := range w.Mounts() {
		roots = append(roots, m.Source)
	}
	if rel, ok := relIn(roots, abs); ok {
		return rel
	}
	return filepath.Base(abs)
}

// relIn returns abs's path within the longest of roots that holds it, with forward slashes, and
// false when none does.
func relIn(roots []string, abs string) (string, bool) {
	best := ""
	bestRel := ""
	for _, root := range roots {
		rel, err := filepath.Rel(root, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		if best == "" || len(root) > len(best) {
			best, bestRel = root, rel
		}
	}
	if best == "" {
		return "", false
	}
	return filepath.ToSlash(bestRel), true
}
