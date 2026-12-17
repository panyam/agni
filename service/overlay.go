//lint:file-ignore SA1019 a config stored before agni issue 2523 may name params folders, which pass through here so the resolver refuses them by name.

package service

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/check/naming"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/query"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/stdlib/profiles"
	"github.com/panyam/agni/stdlib/rulefiles"
	"github.com/panyam/agni/stdlib/rules/intent"
)

// Overlay is one request's composed catalog configuration. It holds the rule sources to splice onto
// the service's catalog, and the naming lexicon to stamp on the request's design reads. Every
// surface that accepts overlay config composes it here, so they all compose identically (WS3-102).
//
// A convention holds rules AND a lexicon, and the two go to different places. Rules extend the
// catalog. The lexicon has to reach the READ, because net roles are resolved once at ingestion.
// Doing only the catalog half compiles the naming rules and leaves every OTHER rule blind to the
// project's rail names.
type Overlay struct {
	Sources []check.RuleSource
	Lexicon *classify.Lexicon
	// Specs is the datasheet corpus this run checks part limits against, nil when there is none. It
	// is composed together with the rule sources, so a run cannot check one team's rules against
	// another team's data.
	Specs param.ParamProvider
	// SymbolPaths are the symbol-library directories this run's config named, added to the read.
	SymbolPaths []string
	// DatasheetsLeftOut names each datasheet service the run's config named and the host could not
	// open, from the project and the request both (agni issue 2536).
	DatasheetsLeftOut []string
	// Profiles and Intent record whether this overlay's Sources include a project's interface profiles
	// and a design's intent declaration. ResolvedConfig says why the overlay records these flags
	// rather than deriving them from Sources.
	Profiles bool
	Intent   bool
	// DesignIntent is the declared intent itself, nil when none was declared. Its rules are already in
	// Sources. The overlay keeps the value too, because part of it is for the MODEL rather than for a
	// rule. The model reads which connectors are internal from it (agni issue 831).
	DesignIntent *configpb.DesignIntent
	// InterfaceProfiles are the profile VALUES behind the profile source in Sources. They come from a
	// project's own profiles/ and from any profiles a request's config names. Running a profile needs
	// only its compiled rules. Two surfaces read a profile itself, the coverage panel and a review's
	// interface-presence gate, and these values let them see the profiles the run's rules came from
	// (agni issue 833).
	InterfaceProfiles []profiles.Profile
	// Library and LibraryDocs are the project's own derived relations and their pages, composed into
	// a query vocabulary by Registry.
	Library     []LibraryModule
	LibraryDocs map[string]string
	// Rules are the project's own Datalog check rules, read but not compiled (agni issue 1713).
	// Catalog compiles them against Registry, so a rule can call the project's library.
	Rules []ProjectRules
	// FlattenHierarchy reads the design's hierarchical netlist as its whole schematic (agni issue
	// 718). The snapshot chooses it, not a project's config. It sits on the overlay because every
	// read and every cache key already goes through ReadOptions and Identity. Set it with
	// WithFlattenHierarchy, which folds it into the identity.
	FlattenHierarchy bool
	// Bom is the design's bill of materials (webapi.Design.bom_uri), zero when it declares none, and
	// BomMapping is how its columns read, from the project's `bom_mapping:` section (agni issue 373). Every
	// design read under this overlay fills its BOM tier from them. Both are in the identity already,
	// through the design and its merged config.
	Bom        mounts.URI
	BomMapping *configpb.BomMapping
	// BomMappingFrom names the library that supplied BomMapping, "" when the design or its project
	// declares it, so a BOM that fails to read under it says whose mapping it was (agni issue 2646).
	BomMappingFrom string
	// ApprovedParts are the parts the design's project, packs and request approve, each with the
	// maker parts it may be built with (agni issue 2503). A design read under this overlay carries
	// them. They are in the identity through the merged config, the packs and the request.
	ApprovedParts []*ir.ApprovedPart
	// BoardProject is the first `.kicad_pcb` among the design's declared companions, zero when there
	// is none (agni issue 1107). A design read under this overlay takes that board's `.kicad_pro`
	// rules and net classes when its entry declares none. It is in the identity through the design.
	BoardProject mounts.URI
	// Convention is the convention this overlay's Lexicon was built from. It is nil when the read uses
	// the built-ins or the server's startup default. ConventionSource says which tier it came from.
	// Together they let a reader of the lexicon tell a built-in pattern from a project's (agni 1266).
	Convention       *configpb.NamingConvention
	ConventionSource webapi.LexiconSource
	// conventionName is the source name of the convention THIS overlay carries, from a project or the
	// deployment default. A request-supplied convention replaces it by name (WS3-124).
	conventionName string
	// id accumulates the inputs this overlay was composed FROM, and Identity hashes them.
	// overlayidentity.go says why Identity hashes the inputs rather than the composed value.
	id *overlayID
	// baseConvention is the catalog source name of the SERVER's startup convention (`--conventions`),
	// empty when the caller composed no such default. Catalog drops it before splicing this request's
	// own, so a request-supplied convention overrides rather than stacks (WS3-124).
	//
	// Whoever built the base catalog supplies it, since only they know which source came from the
	// startup flag. The zero value replaces nothing, which is right for the CLI, whose catalog has no
	// startup convention.
	baseConvention string
}

// ComposeOverlay resolves an OverlayConfig into engine inputs. A nil or empty config yields a zero
// Overlay, which changes nothing, so a request that names no overlay behaves exactly as before.
//
// baseConvention is the catalog source name of the SERVER's startup convention, which this request's
// own convention replaces (WS3-124). Pass "" when the caller composed no such default, and nothing is
// replaced. It is a required parameter rather than an optional wither so that a call site forgetting
// it fails to compile instead of silently stacking conventions (WS3-102, WS3-109).
//
// It performs no I/O, since the config arrives as a value. An invalid convention is an ERROR, never a
// skip, because an operator who silently got the built-ins would read the clean report as a clean
// design. A pattern that will not compile is invalid, and so is an unknown component class.
func ComposeOverlay(cfg *webapi.OverlayConfig, baseConvention string) (Overlay, error) {
	o := Overlay{baseConvention: baseConvention}
	// Library modules sent as values compose with no I/O, like the convention below (agni issue 788).
	o.Library, o.LibraryDocs = inlineLibrary(cfg.GetConfig())
	conv := cfg.GetConfig().GetConventions()
	if conv == nil {
		return o, nil
	}
	lex, err := naming.BuildLexicon(conv)
	if err != nil {
		return Overlay{}, err
	}
	o.Lexicon = lex
	// Convention RULES are optional. A config carrying only a lexicon teaches the engine a project's
	// rail names without adding any naming rule.
	if len(conv.GetRules()) > 0 {
		src, err := naming.Source(conv)
		if err != nil {
			return Overlay{}, err
		}
		o.Sources = append(o.Sources, src)
	}
	return o, nil
}

// Catalog splices this overlay's rule sources ONTO base, returning base unchanged when the overlay
// carries none.
//
// It extends base rather than rebuilding a catalog (WS3-107). check.CatalogWith keeps the built-ins
// but drops base. For a review, base holds the --profile-path and --intent-path sources, so with
// CatalogWith one naming rule in a convention disabled every interface profile and the whole intent
// tier. Measured on one design, 19 items went pass -> needs-design-intent and 16 went pass ->
// not-automated.
//
// A request's convention REPLACES the server's startup one rather than stacking on it (WS3-124).
// Catalog composition tags every rule with its source name (check.KeySource), so the replacement
// drops the rules tagged with baseConvention's name and nothing else. The built-ins and the profile
// and intent sources are not the request's to remove. A caller naming no base convention keeps the
// additive behaviour, and the CLI is one such caller.
//
// A name collision returns an error rather than panicking, since the sources come from a REQUEST.
func (o Overlay) Catalog(base *check.Catalog) (*check.Catalog, error) {
	if len(o.Sources) == 0 && len(o.Rules) == 0 {
		return base, nil
	}
	if o.baseConvention != "" {
		base = base.Without(check.Facets{Tags: map[string][]string{check.KeySource: {o.baseConvention}}})
	}
	sources := o.Sources
	if len(o.Rules) > 0 {
		compiled, err := o.ruleSources()
		if err != nil {
			return nil, err
		}
		sources = append(slices.Clone(sources), compiled...)
	}
	out, err := base.With(sources...)
	if err != nil {
		return nil, o.explainCollision(err)
	}
	return out, nil
}

// ProjectRules are the rule files one config tier named, kept as definitions until a catalog is
// composed. Source is the catalog source name, so a rule shows as `<source>/<rule>`.
type ProjectRules struct {
	Source string
	Defs   []rulefiles.Def
}

// ruleSources compiles the overlay's project rules against its vocabulary. A rule that does not
// compile is an invalid-argument error naming its file, since the file is the config's to fix.
func (o Overlay) ruleSources() ([]check.RuleSource, error) {
	reg, err := o.Registry()
	if err != nil {
		return nil, err
	}
	var out []check.RuleSource
	for _, pr := range o.Rules {
		src, err := rulefiles.Source(pr.Defs, reg, pr.Source)
		if err != nil {
			return nil, fmt.Errorf("%w: project rules: %v", ErrInvalidArgument, err)
		}
		out = append(out, src)
	}
	return out, nil
}

// explainCollision adds to a duplicate-source error that the other source may have come from a
// server flag. The caller sees only their own convention, so the bare error reads as though they
// sent it twice.
func (o Overlay) explainCollision(err error) error {
	if !strings.Contains(err.Error(), "duplicate rule source") {
		return err
	}
	return fmt.Errorf("%w (a source of that name is already composed into this server's catalog, "+
		"from --conventions or --profile-path; rename the convention, or name it exactly as the "+
		"server's --conventions to replace it)", err)
}

// ProfileIndex returns the interface profiles this run's rules came from, keyed by name. It starts
// from base, which holds the built-ins and a deployment's --profile-path, already composed. This
// overlay's own profiles REPLACE a base profile of the same name, as their compiled source
// supersedes its rules. A surface reading a profile rather than running it uses this, so it never
// describes an interface by a definition the run did not check (agni issue 833). base is not
// modified.
func (o Overlay) ProfileIndex(base map[string][]profiles.Profile) map[string][]profiles.Profile {
	out := make(map[string][]profiles.Profile, len(base))
	for name, ps := range base {
		out[name] = ps
	}
	if base == nil {
		for _, p := range profiles.Profiles {
			out[p.Name] = append(out[p.Name], p)
		}
	}
	replaced := map[string]bool{}
	for _, p := range o.InterfaceProfiles {
		if !replaced[p.Name] {
			out[p.Name] = nil
			replaced[p.Name] = true
		}
		out[p.Name] = append(out[p.Name], p)
	}
	return out
}

// ReadOptions returns the options the overlay adds to each design READ. It adds the naming lexicon,
// the symbol paths, the datasheet device-class lookup, the design intent and the flatten choice,
// each only when present.
func (o Overlay) ReadOptions() []ReadOption {
	var opts []ReadOption
	if o.Lexicon != nil {
		opts = append(opts, WithLexicon(o.Lexicon))
	}
	if len(o.SymbolPaths) > 0 {
		opts = append(opts, WithSymbolPaths(o.SymbolPaths))
	}
	if o.Specs != nil {
		opts = append(opts, WithDeviceClasses(DeviceClassLookup(o.Specs)))
	}
	if o.DesignIntent != nil {
		opts = append(opts, WithDesignIntent(o.DesignIntent))
	}
	if o.FlattenHierarchy {
		opts = append(opts, WithFlattenHierarchy())
	}
	if !o.Bom.IsZero() {
		opts = append(opts, WithBom(o.Bom, o.BomMapping, o.BomMappingFrom))
	}
	if len(o.ApprovedParts) > 0 {
		opts = append(opts, WithApprovedParts(o.ApprovedParts))
	}
	if !o.BoardProject.IsZero() {
		opts = append(opts, WithBoardProject(o.BoardProject))
	}
	// Last, naming every option above, so a read under these options can be cached (agni issue
	// 895). An overlay that cannot identify itself adds nothing and its reads are never cached.
	if id, ok := o.Identity(); ok && id != "" {
		opts = append(opts, WithIdentity(id, len(opts)))
	}
	return opts
}

// WithFlattenHierarchy returns o with its design reads flattening a hierarchical netlist when on is
// set, and o unchanged otherwise. The choice joins the identity, so a cache never serves a flattened
// read for an unflattened one. An overlay that cannot identify itself is still unidentifiable
// afterwards. A zero overlay gains an identity naming the choice alone.
func (o Overlay) WithFlattenHierarchy(on bool) Overlay {
	if !on || o.FlattenHierarchy {
		return o
	}
	switch {
	case o.id != nil:
		o.id = &overlayID{parts: slices.Clone(o.id.parts)}
	case o.isZero():
		o.id = &overlayID{}
	}
	o.FlattenHierarchy = true
	o.id.add("flatten_hierarchy", []byte{1})
	return o
}

// DeviceClassLookup adapts a param provider for the ingestion class pass. That pass asks the provider
// one question, the device_class a seeded spec states for an MPN. readers/formats takes this
// function and never the provider, so the datasheet layer is kept out of the readers.
//
// A nil provider returns a nil function rather than panicking later. A caller that composed no corpus
// holds a nil interface, which looks the same as an empty corpus at the call site.
//
// A corpus fetched over a network is left out (agni issue 2501). It answers only the MPNs some
// earlier request prefetched, so a read under it would class a part or not by which request came
// first, and the cache would keep whichever it got. A model takes that corpus's classes after it
// prefetches the design's parts (check.WithParamProvider), and the board's class layer does the same
// (boardPartClasses), so a read here holds only what answers the same on every call.
func DeviceClassLookup(specs param.ParamProvider) func(mpn, maker string) string {
	specs = localSpecs(specs)
	if specs == nil {
		return nil
	}
	return func(mpn, maker string) string {
		if mpn == "" {
			return ""
		}
		return param.ClassFor(specs, mpn, maker, nil)
	}
}

// localSpecs is specs with every layer or merged member that has to fetch before it answers left
// out, or nil when none is left. A layer that fetches on lookup from a service on this machine stays (param.Immediate).
func localSpecs(specs param.ParamProvider) param.ParamProvider {
	switch v := specs.(type) {
	case nil:
		return nil
	case param.Layered:
		var out param.Layered
		for _, layer := range v {
			if p := localSpecs(layer.Provider); p != nil {
				out = append(out, param.Layer{Name: layer.Name, Provider: p})
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case *param.Merged:
		var keep []param.ParamProvider
		for _, m := range v.Members() {
			if p := localSpecs(m); p != nil {
				keep = append(keep, p)
			}
		}
		return param.Merge(keep...)
	case param.Immediate:
		return v
	case param.Prefetcher:
		return nil
	}
	return specs
}

// ConfigResolver turns the ref-shaped tiers of an AnalysisConfig into engine inputs for a run. This
// port keeps file I/O out of a service (C13). A config names its profiles and parameters as URIs, and
// only an adapter can read them.
//
// It resolves ANY AnalysisConfig, a request's as well as a project's, so the two cannot drift apart.
// Which config is being resolved shows up only as the namespace. A tier the config does not name is a
// ZERO VALUE, never an error, because most configs declare only some tiers.
type ConfigResolver interface {
	// ResolveConfig loads what cfg's URIs point at.
	//
	// namespace is the catalog source name a profile set is registered under. The caller passes it
	// because a project's config is namespaced by its id and a request's has no id, and two projects on
	// one server would otherwise contribute rule sources of the same name.
	ResolveConfig(ctx context.Context, cfg *webapi.AnalysisConfig, namespace string) (ResolvedConfig, error)
}

// ResolvedConfig is what one AnalysisConfig contributes to a run, as engine values.
type ResolvedConfig struct {
	// Sources are the catalog extensions it supplies: interface profiles, a design's intent.
	Sources []check.RuleSource
	// Specs is the seeded datasheet corpus, nil when there is none. A nil provider is legal and means
	// the datasheet-backed rules read needs-data rather than failing.
	Specs param.ParamProvider
	// SymbolPaths are the resolved symbol-library directories, as host paths the reader can search.
	SymbolPaths []string
	// DatasheetsLeftOut names each datasheet service the config named and this host could not open.
	// The run reads no facts from them, and its provenance names them (agni issue 2536).
	DatasheetsLeftOut []string
	// Profiles and Intent record WHICH tiers the Sources came from, since a compiled interface profile
	// and a compiled intent declaration are both just rules in a catalog. A results document states
	// which tiers were attached. See
	// docsite/content/architecture/checks-contract.md#provenance-is-read-off-the-resolved-overlay.
	Profiles bool
	Intent   bool
	// InterfaceProfiles are the profile values compiled into Sources, nil when the config names none.
	// See Overlay.InterfaceProfiles.
	InterfaceProfiles []profiles.Profile
	// Library is the project's own derived relations (agni issue 773), one module per file of a
	// library directory, and LibraryDocs their optional reference pages keyed by member path. A query
	// run under this config reads them through Overlay.Registry.
	Library     []LibraryModule
	LibraryDocs map[string]string
	// Rules are the project's own check rules, one entry per catalog source (agni issue 1713).
	Rules []ProjectRules
	// QuerySets are the project's query sets (agni issue 745), one per file of a query-set
	// directory, in file order. Only ListQuerySets reads them.
	QuerySets []NamedQuerySet
	// Digest identifies the BYTES this resolution read, so an overlay composed from it can say
	// whether two runs saw the same config. Empty means this resolver does not report one. That is
	// legal, and it leaves the overlay with no identity (see Overlay.Identity).
	Digest string
}

// configNeedsResolver reports whether cfg names anything only an adapter can read.
//
// A host with no resolver can still honour a config carrying only a resolved convention, because
// that composes with no I/O. The engine in WASM is one such host, and so is a service built without a
// resolver. A config naming a URI is an error there, on the same terms GetNamingConvention refuses a
// stored convention, because dropping the tier would report a clean run against config that never
// loaded.
func configNeedsResolver(cfg *webapi.AnalysisConfig) bool {
	return len(cfg.GetProfileUris()) > 0 || len(cfg.GetParamUris()) > 0 || len(cfg.GetDatasheetUris()) > 0 ||
		len(cfg.GetSymbolPathUris()) > 0 || len(cfg.GetLibraryUris()) > 0 || len(cfg.GetQuerySetUris()) > 0 || len(cfg.GetRuleUris()) > 0
}

// NamedQuerySet is one query set a project keeps: its name (the file's stem), the set, and the file
// it was read from.
type NamedQuerySet struct {
	Name   string
	Source string
	Set    query.QuerySet
}

// OverlayFor composes the engine inputs for one design: the project's config where the design
// resolves to one, and nothing but the request's where it does not.
//
// A design that resolves to NO project gets no project config, so it cannot be checked against
// another project's rules (#180). The motivating bug is on
// docsite/content/architecture/projects-and-designs.md#three-tiers-of-configuration.
//
// baseConvention is as on ComposeOverlay. A REQUEST's own overlay wins over the project's.
func OverlayFor(ctx context.Context, resolver ConfigResolver, store ProjectStore, p *webapi.Project, d *webapi.Design, req *webapi.OverlayConfig, baseConvention string) (Overlay, error) {
	return overlayFor(ctx, resolver, store, p, d, nil, req, baseConvention)
}

// overlayFor is OverlayFor with packs layered between the design's config and the request's (agni
// issue 1704). Each pack is a tier of its own, applied in order the way a request's config is: its
// convention and intent replace what came before, its params replace the corpus, and its profiles,
// symbols and library accumulate. Its profiles register under the pack's name, as a project's do.
func overlayFor(ctx context.Context, resolver ConfigResolver, store ProjectStore, p *webapi.Project, d *webapi.Design, packs []*storepb.KeptRecord, req *webapi.OverlayConfig, baseConvention string) (Overlay, error) {
	// Seeded with every input this call can see. What a resolver reads is folded in below, where it is
	// read, because only the resolver knows what it opened.
	id := &overlayID{}
	id.add("base-convention", []byte(baseConvention))
	id.addProto("request", req)
	id.addProto("project", projectInput(p))
	id.addProto("design", designInput(d))
	for _, pk := range packs {
		id.addProto("pack", packInput(pk))
	}
	if p == nil && d == nil {
		base, err := layerPacks(ctx, resolver, packs, Overlay{}, baseConvention, id)
		if err != nil {
			return Overlay{}, err
		}
		return overlayWithRequest(ctx, resolver, req, base, baseConvention, id, requestNamespace, false)
	}
	// A design in no project still has config of its own, its symbol library and its intent. They
	// compose here exactly as they do under a project, with nothing inherited (agni issue 887). A
	// design dropped into the browser rarely comes with a project.yaml.
	//
	// The project's config and the design's intent resolve TOGETHER, as one AnalysisConfig, so a run
	// cannot compose one design's intent against another's profiles. What the project inherits is
	// layered in first, so `merged` is its whole config and not only its own descriptor's.
	merged, err := DesignConfig(ctx, store, p, d)
	if err != nil {
		return Overlay{}, err
	}
	// The INHERITED config comes from another project's descriptor through `extends`. Neither the
	// request proto nor the project proto holds it, so the identity names it here.
	id.addProto("inherited-config", merged)
	var o Overlay
	o.ApprovedParts = merged.GetApprovedParts()
	if resolver != nil {
		cfg, err := resolver.ResolveConfig(WithConfigDesign(ctx, d), merged, configNamespace(p, d))
		if err != nil {
			return Overlay{}, err
		}
		o.Sources, o.Specs, o.Profiles, o.Intent = cfg.Sources, cfg.Specs, cfg.Profiles, cfg.Intent
		o.InterfaceProfiles = cfg.InterfaceProfiles
		o.SymbolPaths = cfg.SymbolPaths
		o.DatasheetsLeftOut = cfg.DatasheetsLeftOut
		o.Library, o.LibraryDocs = cfg.Library, cfg.LibraryDocs
		o.Rules = cfg.Rules
		id.addDigest("project-config", cfg.Digest)
	} else if configNeedsResolver(merged) {
		return Overlay{}, fmt.Errorf("%w: %s declares config this deployment cannot resolve (no config resolver wired)", ErrInvalidArgument, configNamespace(p, d))
	}
	// The design's intent arrives as a value and compiles here, with no I/O, on any host.
	if src, err := intentSource(merged, d.GetName()); err != nil {
		return Overlay{}, err
	} else if src != nil {
		o.Sources = append(o.Sources, src)
		o.Intent = true
		o.DesignIntent = merged.GetIntent()
	}
	// The convention arrives resolved, so its lexicon and rules compose with no I/O. The design's own
	// replaces its project's, as a nearer link of an extends chain does.
	if conv := merged.GetConventions(); conv != nil {
		projectOv, err := ComposeOverlay(&webapi.OverlayConfig{Config: &webapi.AnalysisConfig{Conventions: conv}}, baseConvention)
		if err != nil {
			return Overlay{}, err
		}
		o.Lexicon = projectOv.Lexicon
		o.Sources = append(o.Sources, projectOv.Sources...)
		o.conventionName = conv.GetName()
		if o.Lexicon != nil {
			o.Convention, o.ConventionSource = conv, webapi.LexiconSource_LEXICON_SOURCE_PROJECT
			// The design's own convention replaces its project's in mergeConfig, so a convention on the
			// design's descriptor is the design's.
			if d.GetConfig().GetConventions() != nil {
				o.ConventionSource = webapi.LexiconSource_LEXICON_SOURCE_DESIGN
			}
		}
	}
	// The design's BOM reads under the nearest bom mapping (agni issue 373). The design and the merged
	// config are both in the identity above.
	if u := d.GetBomUri(); u != "" {
		bu, err := mounts.ParseURI(u)
		if err != nil {
			return Overlay{}, fmt.Errorf("%w: %s's bom %q: %v", ErrInvalidArgument, d.GetName(), u, err)
		}
		o.Bom, o.BomMapping = bu, merged.GetBom()
	}
	if o.BoardProject, err = kicadBoardCompanion(d); err != nil {
		return Overlay{}, err
	}
	o.baseConvention = baseConvention
	o, err = layerPacks(ctx, resolver, packs, o, baseConvention, id)
	if err != nil {
		return Overlay{}, err
	}
	// A stored design reads its BOM under its packs' mapping, since push keeps the project it extends
	// as a pack (agni issue 2106). The design's own bom_mapping still wins, as it wins over its
	// project's in a folder.
	if !o.Bom.IsZero() && d.GetConfig().GetBom() == nil {
		for _, pk := range packs {
			if m := pk.GetConfig().GetBom(); m != nil {
				o.BomMapping, o.BomMappingFrom = m, pk.GetName()
			}
		}
	}
	return overlayWithRequest(ctx, resolver, req, o, baseConvention, id, requestNamespace, false)
}

// layerPacks layers each pack over base in order, each under its own name.
//
// A pack's naming convention layers field by field over the one before it: its lexicon replaces the
// lexicon, and its name and rules replace the rules. So a pack that teaches the design's names and a
// later one that checks them both apply.
func layerPacks(ctx context.Context, resolver ConfigResolver, packs []*storepb.KeptRecord, base Overlay, baseConvention string, id *overlayID) (Overlay, error) {
	conv := base.Convention
	for _, pk := range packs {
		cfg, err := keptConfigURIs(pk)
		if err != nil {
			return Overlay{}, err
		}
		if c := cfg.GetConventions(); c != nil {
			conv = layerConvention(conv, c)
			cfg.Conventions = conv
		}
		if base, err = overlayWithRequest(ctx, resolver, &webapi.OverlayConfig{Config: cfg}, base, baseConvention, id, pk.GetName(), true); err != nil {
			return Overlay{}, fmt.Errorf("%s: %w", pk.GetName(), err)
		}
	}
	return base, nil
}

// layerConvention layers next over prev: next's lexicon replaces prev's when next has one, and next's
// name and rules replace prev's when next has either. A nil prev takes next as it is.
func layerConvention(prev, next *configpb.NamingConvention) *configpb.NamingConvention {
	if prev == nil {
		return next
	}
	out := &configpb.NamingConvention{Name: prev.GetName(), Lexicon: prev.GetLexicon(), Rules: prev.GetRules()}
	if next.GetLexicon() != nil {
		out.Lexicon = next.GetLexicon()
	}
	if next.GetName() != "" || len(next.GetRules()) > 0 {
		out.Name, out.Rules = next.GetName(), next.GetRules()
	}
	return out
}

// projectNamespace is the catalog source name a project's profiles are registered under.
//
// It is the project's resource name so that two projects on one server do not collide.
func projectNamespace(p *webapi.Project) string { return p.GetName() }

// configNamespace is the namespace a design's composed config resolves under: its project's, or the
// design's own resource name when it is in no project.
func configNamespace(p *webapi.Project, d *webapi.Design) string {
	if p != nil {
		return projectNamespace(p)
	}
	return d.GetName()
}

// requestNamespace is the source name a REQUEST's profiles are registered under.
//
// It must differ from any project's, because a request's profiles layer ON TOP of the project's and
// two sources sharing a name would collide. A reader seeing `request-profiles/…` in a catalog
// snapshot knows the rule came from the call and not from the project.
const requestNamespace = "request"

// mergeConfig layers b over a, field by field.
//
// It layers field by field because a design names only what it adds to its project, so a
// whole-message replace would make a design declaring intent drop its project's profiles. The file
// tiers accumulate, checklists layer by name, and the convention and the intent are replaced by the
// nearer declaration, since two naming vocabularies or two architectures cannot both be in effect.
func mergeConfig(a, b *webapi.AnalysisConfig) *webapi.AnalysisConfig {
	out := &webapi.AnalysisConfig{
		Conventions:    a.GetConventions(),
		ProfileUris:    append(append([]string{}, a.GetProfileUris()...), b.GetProfileUris()...),
		ParamUris:      append(append([]string{}, a.GetParamUris()...), b.GetParamUris()...),
		DatasheetUris:  append(append([]string{}, a.GetDatasheetUris()...), b.GetDatasheetUris()...),
		SymbolPathUris: append(append([]string{}, a.GetSymbolPathUris()...), b.GetSymbolPathUris()...),
		LibraryUris:    append(append([]string{}, a.GetLibraryUris()...), b.GetLibraryUris()...),
		QuerySetUris:   append(append([]string{}, a.GetQuerySetUris()...), b.GetQuerySetUris()...),
		RuleUris:       append(append([]string{}, a.GetRuleUris()...), b.GetRuleUris()...),
		Checklists:     mergeChecklists(a.GetChecklists(), b.GetChecklists()),
		Intent:         a.GetIntent(),
		Bom:            a.GetBom(),
		ApprovedParts:  layerApproved(a.GetApprovedParts(), b.GetApprovedParts(), true),
	}
	if b.GetConventions() != nil {
		out.Conventions = b.GetConventions()
	}
	if b.GetBom() != nil {
		out.Bom = b.GetBom()
	}
	if b.GetIntent() != nil {
		out.Intent = b.GetIntent()
	}
	// A nearer layer's edge class or group kind replaces a further one of the same name, and its
	// assert replaces one of the same name in place (agni 2491).
	out.EdgeClasses = mergeByName(a.GetEdgeClasses(), b.GetEdgeClasses())
	out.GroupKinds = mergeByName(a.GetGroupKinds(), b.GetGroupKinds())
	out.Asserts = mergeAsserts(a.GetAsserts(), b.GetAsserts())
	return out
}

// layerApproved layers add's approved parts over base's by part number. With addWins, an entry of
// add replaces base's entry of the same part number. Without it, add only fills the part numbers base
// lacks. base's order is kept and add's new entries follow.
func layerApproved(base, add []*ir.ApprovedPart, addWins bool) []*ir.ApprovedPart {
	if len(add) == 0 {
		return base
	}
	out := slices.Clone(base)
	at := map[string]int{}
	for i, ap := range out {
		at[param.MPNKey(ap.GetPartNumber())] = i
	}
	for _, ap := range add {
		k := param.MPNKey(ap.GetPartNumber())
		if i, ok := at[k]; ok {
			if addWins {
				out[i] = ap
			}
			continue
		}
		at[k] = len(out)
		out = append(out, ap)
	}
	return out
}

// mergeByName layers b's entries over a's, or returns nil when neither has any.
func mergeByName[V any](a, b map[string]V) map[string]V {
	if len(a)+len(b) == 0 {
		return nil
	}
	out := make(map[string]V, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

// mergeAsserts layers b's asserts over a's by name, as mergeChecklists layers checklists.
func mergeAsserts(a, b []*configpb.Assert) []*configpb.Assert {
	out := append([]*configpb.Assert{}, a...)
	for _, x := range b {
		if i := slices.IndexFunc(out, func(y *configpb.Assert) bool { return y.GetName() == x.GetName() }); i >= 0 {
			out[i] = x
			continue
		}
		out = append(out, x)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// mergeChecklists layers b's checklists over a's by name. One of the same name replaces the earlier
// in place, so an inherited default is still first unless the nearer project redeclares it, and a new
// name is appended after the ones inherited.
func mergeChecklists(a, b []*webapi.NamedChecklist) []*webapi.NamedChecklist {
	out := append([]*webapi.NamedChecklist{}, a...)
	for _, c := range b {
		replaced := false
		for i := range out {
			if out[i].GetName() == c.GetName() {
				out[i], replaced = c, true
				break
			}
		}
		if !replaced {
			out = append(out, c)
		}
	}
	return out
}

// intentSource compiles a config's declared intent into its rule source, nil when it declares none.
// name labels the declaration in findings, and is the design's resource name where a project store
// supplied the intent.
//
// An invalid declaration is an ERROR, never a skip. Imagine a design's intent silently failed to
// compile. Every intent-bound checklist item would then read needs-design-intent, and the design
// would look as if it never declared any intent.
func intentSource(cfg *webapi.AnalysisConfig, name string) (check.RuleSource, error) {
	di := cfg.GetIntent()
	if di == nil {
		return nil, nil
	}
	if name == "" {
		name = "request"
	}
	decl, err := intent.FromProto(path.Base(name), di)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	return intent.Source("intent", decl), nil
}

// overlayWithRequest lets a request's own config override whatever it was layered on. namespace
// names the tier's profile source, requestNamespace for a request and the pack's name for a pack.
// A pack's tier is chained: one sending no convention keeps whether the tiers under it dropped the
// server's convention, where a request sending none brings the server's back.
func overlayWithRequest(ctx context.Context, resolver ConfigResolver, req *webapi.OverlayConfig, base Overlay, baseConvention string, id *overlayID, namespace string, chained bool) (Overlay, error) {
	reqOv, err := ComposeOverlay(req, baseConvention)
	if err != nil {
		return Overlay{}, err
	}
	// The request's REF-shaped tiers resolve through the same port a project's do and layer ON TOP of
	// what the project contributed. A convention is different and replaces, below, because it answers
	// for the whole naming vocabulary.
	reqCfg := req.GetConfig()
	var reqResolved ResolvedConfig
	if configNeedsResolver(reqCfg) {
		if resolver == nil {
			return Overlay{}, fmt.Errorf("%w: this deployment cannot resolve config refs (profiles, parameters, intent); send a resolved convention or run against a host that can", ErrInvalidArgument)
		}
		reqResolved, err = resolver.ResolveConfig(ctx, reqCfg, namespace)
		if err != nil {
			return Overlay{}, err
		}
		id.addDigest(namespace+"-config", reqResolved.Digest)
	}
	reqIntent, err := intentSource(reqCfg, "")
	if err != nil {
		return Overlay{}, err
	}
	if reqIntent != nil {
		reqOv.Sources = append(reqOv.Sources, reqIntent)
	}
	// Every tier a request can contribute must appear in this guard. If a tier is missing from it, a
	// request carrying ONLY that tier has it silently dropped. Symbol paths usually arrive that way,
	// alone.
	if reqOv.Lexicon == nil && len(reqOv.Sources) == 0 && len(reqResolved.Sources) == 0 &&
		reqResolved.Specs == nil && len(reqResolved.SymbolPaths) == 0 && len(reqResolved.Library) == 0 &&
		len(reqResolved.DatasheetsLeftOut) == 0 && len(reqCfg.GetApprovedParts()) == 0 &&
		len(reqOv.Library) == 0 && len(reqOv.LibraryDocs) == 0 {
		base.id = id
		return base, nil
	}
	// A request convention REPLACES whatever this overlay already carried, project or deployment
	// (WS3-124), lexicon and rules alike.
	out := base
	if reqOv.Lexicon != nil {
		out.Lexicon = reqOv.Lexicon
		out.Convention, out.ConventionSource = reqCfg.GetConventions(), webapi.LexiconSource_LEXICON_SOURCE_REQUEST
		if chained {
			out.ConventionSource = webapi.LexiconSource_LEXICON_SOURCE_LIBRARY
		}
	}
	// Replacement is by source NAME. Keeping both would run two vocabularies at once, and when they
	// are the same file (--conventions naming the one the project already declares) it would be a
	// duplicate-source error.
	kept := make([]check.RuleSource, 0, len(base.Sources))
	for _, src := range base.Sources {
		if base.conventionName != "" && src.Name() == base.conventionName {
			continue
		}
		// A request's intent REPLACES the design's, as a convention does, because a design has one
		// intended architecture. Keeping both would compile two sources named intent, which the
		// catalog refuses.
		if reqIntent != nil && src.Name() == intent.SourceName {
			continue
		}
		kept = append(kept, src)
	}
	if reqIntent != nil {
		out.DesignIntent = reqCfg.GetIntent()
	}
	out.Sources = append(append(kept, reqResolved.Sources...), reqOv.Sources...)
	// A request corpus WINS over the project's rather than merging, so one team's transcribed limits
	// never decide another's pass/fail.
	if reqResolved.Specs != nil {
		out.Specs = reqResolved.Specs
	}
	// Symbol paths ACCUMULATE, since a request naming a library adds somewhere to look.
	out.SymbolPaths = append(append([]string{}, out.SymbolPaths...), reqResolved.SymbolPaths...)
	// So do the datasheet services left out, since the run reads facts from none of them.
	out.DatasheetsLeftOut = append(append([]string{}, out.DatasheetsLeftOut...), reqResolved.DatasheetsLeftOut...)
	// A request's library modules ACCUMULATE too, and a path both define is refused when Registry
	// composes them, as any two definers of one path are.
	out.Library = append(append(append([]LibraryModule{}, out.Library...), reqResolved.Library...), reqOv.Library...)
	out.LibraryDocs = mergeDocs(mergeDocs(out.LibraryDocs, reqResolved.LibraryDocs), reqOv.LibraryDocs)
	out.Rules = append(slices.Clone(out.Rules), reqResolved.Rules...)
	// A request's approved parts replace the design's of the same part number. A pack's fill only the
	// part numbers the project and design leave, since a library is house style the project refines.
	out.ApprovedParts = layerApproved(out.ApprovedParts, reqCfg.GetApprovedParts(), !chained)
	out.Profiles = out.Profiles || reqResolved.Profiles
	out.InterfaceProfiles = append(append([]profiles.Profile{}, out.InterfaceProfiles...), reqResolved.InterfaceProfiles...)
	out.Intent = out.Intent || reqResolved.Intent || reqIntent != nil
	out.conventionName = req.GetConfig().GetConventions().GetName()
	if chained && req.GetConfig().GetConventions() == nil {
		// A later tier's convention must still find this one's source to replace it.
		out.conventionName = base.conventionName
	}
	// Set the base convention's NAME explicitly, since Overlay.Catalog drops the sources tagged with it.
	// Inheriting whatever the base overlay held would leave the server's convention running alongside the
	// request's (WS3-124). Only a request that SENDS a convention replaces the server's. One carrying
	// only intent, profiles or library modules keeps it, or its rules would vanish from a run that
	// never asked to change the naming vocabulary.
	out.baseConvention = ""
	if req.GetConfig().GetConventions() != nil {
		out.baseConvention = baseConvention
	} else if chained {
		out.baseConvention = base.baseConvention
	}
	out.id = id
	return out, nil
}

// kicadBoardCompanion returns the first `.kicad_pcb` among d's declared companions, or the zero URI
// when d declares none (agni issue 1107). A board named only by --board-path is not a companion, so
// it brings no project.
func kicadBoardCompanion(d *webapi.Design) (mounts.URI, error) {
	for _, c := range d.GetCompanionUris() {
		if !strings.EqualFold(path.Ext(c), ".kicad_pcb") {
			continue
		}
		u, err := mounts.ParseURI(c)
		if err != nil {
			return mounts.URI{}, fmt.Errorf("%w: %s's companion %q: %v", ErrInvalidArgument, d.GetName(), c, err)
		}
		return u, nil
	}
	return mounts.URI{}, nil
}

// designInput is d without the output-only fields that say when, for whom or on which replica the
// design was stored, so the identity moves only with what a read of it reads (agni issue 2293). A
// view folder rebuilt from the same blobs gives a new update_time, and replicas with different
// diagnostics keys give different routing keys, and either would miss every stored answer. A
// design's revision, predecessor and related links say where it sits among other designs, and no
// read of it reads them (agni issue 2430). Nil stays nil.
func designInput(d *webapi.Design) *webapi.Design {
	if d == nil {
		return nil
	}
	d = proto.CloneOf(d)
	d.UpdateTime, d.ReadOnly, d.AccessSources, d.RoutingKey = nil, false, nil, ""
	d.Revision, d.Predecessor, d.Related = 0, "", nil
	return d
}

// projectInput is p as a run reads it.
func projectInput(p *webapi.Project) *webapi.Project {
	if p == nil {
		return nil
	}
	return proto.CloneOf(p)
}

// packInput is pk without when it changed and where it was read from. Its hash, files and uri stay,
// since they say what a read of it reads.
func packInput(pk *storepb.KeptRecord) *storepb.KeptRecord {
	if pk == nil {
		return nil
	}
	pk = proto.CloneOf(pk)
	pk.UpdateTime, pk.Source = nil, nil
	return pk
}
