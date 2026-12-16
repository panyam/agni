package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// KeptStore keeps the packs a server holds (agni issue 1704). A pack is an AnalysisConfig, the shape
// `project.yaml` binds to, plus the files its relative paths name. Like DesignStore it is a port. The
// folder adapter is `internal/projects.DirKept`, and a database adapter would write rows and blobs.
//
// Each method returns packs with name, uri, hash and update_time set. A pack's uri is the folder its
// files are read from, so config's relative paths resolve against it, and it is empty for a pack with
// no files.
//
// Errors:
//   - ErrInvalidArgument: a malformed id, or a file path that leaves the pack.
//   - ErrAlreadyExists: a create whose id is taken.
//   - ErrNotFound: a pack this store does not keep.
//   - ErrFailedPrecondition: a pack with files on a store that keeps no files.
//   - *BlobsMissingError: files whose contents neither blobs nor the store holds.
type KeptStore interface {
	// Pack returns one pack by id.
	Record(ctx context.Context, id string) (*storepb.KeptRecord, error)
	// Packs returns every pack, ordered by name.
	Records(ctx context.Context) ([]*storepb.KeptRecord, error)
	// CreatePack keeps a new pack from p's title, config and files.
	CreateRecord(ctx context.Context, id string, p *storepb.KeptRecord, blobs BlobSource) (*storepb.KeptRecord, error)
	// UpdatePack changes a pack. update edits a copy of the pack, and the store keeps the copy's
	// title, config and files. A store shared by several servers runs update again on the newer pack
	// when another one wrote it in between (agni issue 1823), so update must keep no side effects.
	UpdateRecord(ctx context.Context, id string, update func(*storepb.KeptRecord) error, blobs BlobSource) (*storepb.KeptRecord, error)
	// DeleteRecord removes a record. Its pinned versions stay.
	DeleteRecord(ctx context.Context, id string) error
	// Pin keeps the version of record id named version, the start of its hash, as "{id}@{version}",
	// past the startup sweep (agni issue 2434). The record must hold that version now, or it is
	// ErrFailedPrecondition; a version already pinned is returned as kept. Record reads a version by
	// "{id}@{version}", and Records lists none.
	Pin(ctx context.Context, id, version string) (*storepb.KeptRecord, error)
}

// keptKind is what a KeptService keeps: libraries, rule sets, or the packs they replace (agni issue
// 2451). Each kind is a project folder's config plus the files it names, kept, hashed, linked and
// synced the same way. They differ in their names and in which part of project.yaml they keep.
type keptKind struct {
	// prefix starts each resource name, "libraries/", and pattern shows the whole name in an error,
	// "libraries/{library}".
	prefix, pattern string
	// noun and nouns name one and several in messages, "library" and "libraries", and rpc names the
	// kind in its RPCs, "Library" as in UnlinkLibrary.
	noun, nouns, rpc string
	// viewsDir is the folder under the uploads mount that holds this kind's files, "@libraries".
	viewsDir string
	// part reduces the config a project.yaml makes to what this kind keeps. nil keeps it whole.
	part func(*webapi.AnalysisConfig) (*webapi.AnalysisConfig, error)
}

func (k keptKind) name(id string) string { return k.prefix + id }

// id extracts the id from a resource name of this kind, with the containment checks of ProjectID.
func (k keptKind) id(name string) (string, bool) {
	id, ok := strings.CutPrefix(name, k.prefix)
	if !ok {
		return "", false
	}
	return id, validResourceID(id)
}

func (k keptKind) badName(name string) error {
	return fmt.Errorf("%w: %q is not a %s resource name, %s", ErrInvalidArgument, name, k.noun, k.pattern)
}

func (k keptKind) badID(id string) error {
	return fmt.Errorf("%w: %s id %q must be lowercase letters, digits, '.', '_' or '-', starting with a letter or digit", ErrInvalidArgument, k.noun, id)
}

func (k keptKind) noStore() error {
	return fmt.Errorf("%w: this server keeps no %s; start it with --store", ErrFailedPrecondition, k.nouns)
}

// KeptHash names a pack's config and files, "sha256:<hex>". It hashes the config's deterministic
// encoding and each file's path and content hash, sorted by path. A file's contents are named by
// their hash, so a changed profile gives a changed pack hash. A profile changed in place under a
// `mount://` URI does not, since the pack holds only its URI.
func KeptHash(p *storepb.KeptRecord) string {
	h := sha256.New()
	b, _ := proto.MarshalOptions{Deterministic: true}.Marshal(p.GetConfig())
	h.Write(b)
	files := slices.Clone(p.GetFiles())
	slices.SortFunc(files, func(a, b *webapi.SnapshotFile) int { return strings.Compare(a.GetPath(), b.GetPath()) })
	for _, f := range files {
		fmt.Fprintf(h, "\x00%s\x00%s", f.GetPath(), f.GetSha256())
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

// KeptLookup finds a library or a rule set by its resource name, "libraries/{library}" or
// "rulesets/{rule_set}", as the record a server keeps it as. An unknown name is ErrNotFound.
// *KeptService is one for its own kind, and Keepers is one for several kinds.
type KeptLookup interface {
	Kept(ctx context.Context, name string) (*storepb.KeptRecord, error)
}

// Keepers looks each name up in the keeper of its kind, so one lookup reads a design's libraries and
// a check's rule sets (agni issue 2451). A name of no kind it keeps is INVALID_ARGUMENT.
type Keepers []*KeptService

// Kept returns the record name names from the keeper whose kind it is.
func (ks Keepers) Kept(ctx context.Context, name string) (*storepb.KeptRecord, error) {
	for _, k := range ks {
		if k != nil && strings.HasPrefix(name, k.kind.prefix) {
			return k.Kept(ctx, name)
		}
	}
	return nil, fmt.Errorf("%w: %q names no kind the server keeps: a library, a rule set, a lexicon, a BOM mapping, a part list, a symbol pack or a module", ErrInvalidArgument, name)
}

// Pin keeps the version of name that hash names, through the keeper whose kind name is, and
// returns "{name}@{version}".
func (ks Keepers) Pin(ctx context.Context, name, hash string) (string, error) {
	for _, k := range ks {
		if k != nil && strings.HasPrefix(name, k.kind.prefix) {
			return k.Pin(ctx, name, hash)
		}
	}
	return "", fmt.Errorf("%w: %q names no kind the server keeps", ErrInvalidArgument, name)
}

// ResolveKept looks up the packs names lists, in the order named. A name listed twice is
// INVALID_ARGUMENT, and a host with no lookup is FAILED_PRECONDITION. No names returns nil.
//
// OverlayFor layers the packs it returns, each as a tier of its own: a later pack's convention,
// intent and params replace an earlier one's, and its profiles, symbols and library accumulate, as a
// request's config layers over a project's.
func ResolveKept(ctx context.Context, lookup KeptLookup, names []string) ([]*storepb.KeptRecord, error) {
	if len(names) == 0 {
		return nil, nil
	}
	if lookup == nil {
		return nil, fmt.Errorf("%w: this host keeps no packs, so it cannot read %s", ErrFailedPrecondition, strings.Join(names, ", "))
	}
	var read []*storepb.KeptRecord
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			return nil, fmt.Errorf("%w: %s is named twice", ErrInvalidArgument, name)
		}
		seen[name] = true
		p, err := lookup.Kept(ctx, name)
		if err != nil {
			return nil, err
		}
		read = append(read, p)
	}
	return read, nil
}

// keptConfigURIs returns a copy of p's config with every relative path rewritten under p's uri.
func keptConfigURIs(p *storepb.KeptRecord) (*webapi.AnalysisConfig, error) {
	cfg := proto.Clone(p.GetConfig()).(*webapi.AnalysisConfig)
	if cfg == nil {
		cfg = &webapi.AnalysisConfig{}
	}
	rewrite := func(refs []string) ([]string, error) {
		out := make([]string, 0, len(refs))
		for _, r := range refs {
			if strings.Contains(r, "://") {
				out = append(out, r)
				continue
			}
			if p.GetUri() == "" {
				return nil, fmt.Errorf("%w: %s names %q, and holds no files for it to name", ErrFailedPrecondition, p.GetName(), r)
			}
			base, err := ParseArtifactURI(p.GetUri())
			if err != nil {
				return nil, err
			}
			u, err := base.Join(r)
			if err != nil {
				return nil, fmt.Errorf("%w: %s: %v", ErrInvalidArgument, p.GetName(), err)
			}
			out = append(out, u.String())
		}
		return out, nil
	}
	var err error
	//lint:ignore SA1019 a record kept before agni issue 2523 may still name params folders, and the resolver refuses them by name.
	for _, refs := range []*[]string{&cfg.ProfileUris, &cfg.ParamUris, &cfg.SymbolPathUris, &cfg.LibraryUris, &cfg.QuerySetUris, &cfg.RuleUris} {
		if *refs, err = rewrite(*refs); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

// checkKept refuses a pack whose config cannot be read the way a pack is read: one that extends
// another, or names a relative path no file of its own sits at.
func (s *KeptService) checkKept(p *storepb.KeptRecord) error { return checkKeptOf(s.kind, p) }

func checkKeptOf(k keptKind, p *storepb.KeptRecord) error {
	cfg := p.GetConfig()
	if cfg.GetExtends() != "" {
		return fmt.Errorf("%w: a %s extends nothing; name the %s to layer instead (extends %q)", ErrInvalidArgument, k.noun, k.nouns, cfg.GetExtends())
	}
	var paths []string
	for _, f := range p.GetFiles() {
		paths = append(paths, path.Clean(f.GetPath()))
	}
	//lint:ignore SA1019 a record kept before agni issue 2523 may still name params folders, and the resolver refuses them by name.
	for _, refs := range [][]string{cfg.GetProfileUris(), cfg.GetParamUris(), cfg.GetSymbolPathUris(), cfg.GetLibraryUris(), cfg.GetQuerySetUris(), cfg.GetRuleUris()} {
		for _, r := range refs {
			if strings.Contains(r, "://") {
				continue
			}
			clean := path.Clean(r)
			if clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
				return fmt.Errorf("%w: %q leaves the %s; name a path among its files or a mount:// URI", ErrInvalidArgument, r, k.noun)
			}
			if !slices.ContainsFunc(paths, func(f string) bool { return clean == "." || f == clean || strings.HasPrefix(f, clean+"/") }) {
				return fmt.Errorf("%w: %q names no file among the %s's files", ErrInvalidArgument, r, k.noun)
			}
		}
	}
	return nil
}

// ProjectParts splits the record a project folder makes, as projects.KeptFromFiles reads it, into the
// library and the rule set a server keeps from it as id (agni issue 2451). Each keeps its part of the
// config and only the files that part names, so a client can compare their hashes with the server's
// before it sends the folder. A config with intent is INVALID_ARGUMENT.
func ProjectParts(id string, p *storepb.KeptRecord) (library, ruleSet *storepb.KeptRecord, err error) {
	part := func(k keptKind) (*storepb.KeptRecord, error) {
		cfg, err := k.part(p.GetConfig())
		if err != nil {
			return nil, err
		}
		out := &storepb.KeptRecord{Name: k.name(id), Title: p.GetTitle(), Config: cfg}
		for _, f := range p.GetFiles() {
			if k.keeps(p.GetConfig(), cfg, f.GetPath()) {
				out.Files = append(out.Files, f)
			}
		}
		return out, nil
	}
	if library, err = part(librariesKind); err != nil {
		return nil, nil, err
	}
	if ruleSet, err = part(ruleSetsKind); err != nil {
		return nil, nil, err
	}
	return library, ruleSet, nil
}

// keeps reports whether a record of kind k, whose part of the project's full config is cfg, keeps
// the project folder's file. A library keeps the files its own sections name. A rule set keeps every
// other file the folder sends, since a checklist's item folder holds checks that no section's URIs
// name (agni issue 1812).
func (k keptKind) keeps(full, cfg *webapi.AnalysisConfig, file string) bool {
	if configNames(cfg, file) {
		return true
	}
	if k.prefix != ruleSetsKind.prefix {
		return false
	}
	lib, err := libraryPart(full)
	return err == nil && !configNames(lib, file)
}

// configNames reports whether one of cfg's relative file tiers names file, as the file itself or a
// folder holding it.
func configNames(cfg *webapi.AnalysisConfig, file string) bool {
	//lint:ignore SA1019 a record kept before agni issue 2523 may still name params folders, and the resolver refuses them by name.
	for _, refs := range [][]string{cfg.GetProfileUris(), cfg.GetParamUris(), cfg.GetSymbolPathUris(), cfg.GetLibraryUris(), cfg.GetQuerySetUris(), cfg.GetRuleUris()} {
		for _, r := range refs {
			if strings.Contains(r, "://") {
				continue
			}
			clean := path.Clean(r)
			if clean == "." || clean == file || strings.HasPrefix(file, clean+"/") {
				return true
			}
		}
	}
	return false
}

// noFilter refuses any AIP-160 filter on a listing that implements none, so a client that believed it
// had filtered never reads the whole listing as the filtered one (C23).
func noFilter(what, filter string) error {
	if strings.TrimSpace(filter) != "" {
		return fmt.Errorf("%w: a listing of %s takes no filter yet, and got %q", ErrInvalidArgument, what, filter)
	}
	return nil
}

// KeptService serves the pack resource, "packs/{pack}", over a KeptStore (agni issue 1704). It does
// no I/O itself. It validates requests and applies AIP-158 pagination.
type KeptService struct {
	kind     keptKind
	store    KeptStore
	blobs    BlobSource
	importer KeptImporter
	// readers, uploadsMount, sources and mountsOf link packs to mounts (WithLinks).
	readers      MountReaders
	uploadsMount string
	sources      SourceAccess
	mountsOf     MountsOf
	guard        *AccessGuard
	now          func() time.Time
}

func (s *KeptService) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func newKeptService(kind keptKind, store KeptStore, blobs BlobSource) *KeptService {
	if blobs == nil {
		blobs = func(context.Context, string) ([]byte, bool) { return nil, false }
	}
	return &KeptService{kind: kind, store: store, blobs: blobs}
}

// create keeps a new record as id.
func (s *KeptService) create(ctx context.Context, id string, p *storepb.KeptRecord) (*storepb.KeptRecord, error) {
	if s.store == nil {
		return nil, s.kind.noStore()
	}
	if !newIDPattern.MatchString(id) {
		return nil, s.kind.badID(id)
	}
	if err := s.checkKept(p); err != nil {
		return nil, err
	}
	return s.store.CreateRecord(ctx, id, p, s.blobs)
}

// Kept returns one record by resource name. A malformed name is INVALID_ARGUMENT, and a record the
// server lacks is NOT_FOUND. It opens a record read from a private source only for a caller who can
// read that source, as GetLibrary and GetRuleSet do.
func (s *KeptService) Kept(ctx context.Context, name string) (*storepb.KeptRecord, error) {
	id, ok := s.kind.id(name)
	if !ok {
		return nil, s.kind.badName(name)
	}
	if s.store == nil {
		return nil, fmt.Errorf("%w: no %s %s; this server keeps no %s (start it with --store)", ErrNotFound, s.kind.noun, name, s.kind.nouns)
	}
	p, err := s.store.Record(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.open(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// list returns one page of the records this server holds, ordered by name, and the token for the
// next page.
func (s *KeptService) list(ctx context.Context, pageSize int32, pageToken, filter string) ([]*storepb.KeptRecord, string, error) {
	if err := noFilter(s.kind.nouns, filter); err != nil {
		return nil, "", err
	}
	if s.store == nil {
		return nil, "", nil
	}
	stored, err := s.store.Records(ctx)
	if err != nil {
		return nil, "", err
	}
	// A pack the caller can't open is left out, as a design is.
	var all []*storepb.KeptRecord
	for _, p := range stored {
		err := s.open(ctx, p)
		if errors.Is(err, ErrPermissionDenied) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		all = append(all, p)
	}
	page, next := paginate(len(all), pageSize, pageToken, func(i int) string { return all[i].GetName() })
	out := make([]*storepb.KeptRecord, 0, len(page))
	for _, i := range page {
		out = append(out, all[i])
	}
	return out, next, nil
}

// update changes a record's title, config or files, the fields paths names. No paths changes all
// three.
func (s *KeptService) update(ctx context.Context, in *storepb.KeptRecord, paths []string) (*storepb.KeptRecord, error) {
	return s.updateWith(ctx, in, paths, nil)
}

// updateWith is update with extra, the contents a draft's commit adds, read ahead of the server's
// blobs (agni issue 2644). A nil extra reads the blobs alone.
func (s *KeptService) updateWith(ctx context.Context, in *storepb.KeptRecord, paths []string, extra map[string][]byte) (*storepb.KeptRecord, error) {
	if s.store == nil {
		return nil, s.kind.noStore()
	}
	id, ok := s.kind.id(in.GetName())
	if !ok {
		return nil, s.kind.badName(in.GetName())
	}
	if len(paths) == 0 {
		paths = []string{"title", "config", "files"}
	}
	for _, p := range paths {
		if p != "title" && p != "config" && p != "files" {
			return nil, fmt.Errorf("%w: update_mask path %q; a %s's title, config and files can be changed", ErrInvalidArgument, p, s.kind.noun)
		}
	}
	cur, err := s.Kept(ctx, in.GetName())
	if err != nil {
		return nil, err
	}
	// A sync would overwrite what a person put by hand, so a linked pack's config and files come
	// from its source alone.
	if keptLinked(cur) && (slices.Contains(paths, "config") || slices.Contains(paths, "files")) {
		return nil, fmt.Errorf("%w: %s is linked to %s; Unlink%s it before changing its config or files", ErrFailedPrecondition, cur.GetName(), SourceString(cur.GetSource()), s.kind.rpc)
	}
	return s.store.UpdateRecord(ctx, id, func(p *storepb.KeptRecord) error {
		for _, f := range paths {
			switch f {
			case "title":
				p.Title = in.GetTitle()
			case "config":
				p.Config = in.GetConfig()
			case "files":
				p.Files = in.GetFiles()
			}
		}
		return s.checkKept(p)
	}, s.blobsWith(extra))
}

// blobsWith reads extra's contents by their hash, "sha256:<hex>", then the server's blobs.
func (s *KeptService) blobsWith(extra map[string][]byte) BlobSource {
	if len(extra) == 0 {
		return s.blobs
	}
	return func(ctx context.Context, sha string) ([]byte, bool) {
		if b, ok := extra[sha]; ok {
			return b, true
		}
		return s.blobs(ctx, sha)
	}
}

// remove deletes the record named name.
func (s *KeptService) remove(ctx context.Context, name string) error {
	id, ok := s.kind.id(name)
	if !ok {
		return s.kind.badName(name)
	}
	if s.store == nil {
		return fmt.Errorf("%w: no %s %s", ErrNotFound, s.kind.noun, name)
	}
	if _, err := s.Kept(ctx, name); err != nil {
		return err
	}
	return s.store.DeleteRecord(ctx, id)
}

// KeptImporter reads the pack a project folder makes. list returns the folder's paths that equal a
// relative path or sit under it, and none for a path the folder lacks. read returns one file's
// contents. It returns the project's id, the pack with its config and its files' paths, and the
// paths it kept. An importer lists only what project.yaml names, so a linked folder that also holds
// large designs is never listed whole (agni issue 1871). internal/projects.KeptFromFolder is the one
// `agni serve` uses.
type KeptImporter func(list func(rel string) ([]string, error), read func(string) ([]byte, error)) (id string, pack *storepb.KeptRecord, kept []string, err error)

// WithImporter lets ImportPackFiles read a project folder through imp, and returns s. Without one,
// ImportPackFiles answers FAILED_PRECONDITION.
func (s *KeptService) WithImporter(imp KeptImporter) *KeptService {
	s.importer = imp
	return s
}

// missingContent is a file whose contents the server lacks, met while reading a folder.
type missingContent struct{ hash string }

func (m *missingContent) Error() string { return "contents " + m.hash + " are missing" }

// importFiles keeps the record a project folder's files make as id, creating it or replacing it
// whole. An empty id or title takes project.yaml's.
func (s *KeptService) importFiles(ctx context.Context, id, title string, files []*webapi.SnapshotFile) (*storepb.KeptRecord, error) {
	if s.store == nil {
		return nil, s.kind.noStore()
	}
	seen := map[string]bool{}
	for _, f := range files {
		if seen[f.GetPath()] {
			return nil, fmt.Errorf("%w: %q is listed twice", ErrInvalidArgument, f.GetPath())
		}
		seen[f.GetPath()] = true
	}
	byPath := map[string]*webapi.SnapshotFile{}
	paths := make([]string, 0, len(files))
	for _, f := range files {
		byPath[f.GetPath()] = f
		paths = append(paths, f.GetPath())
	}
	folder := keptFolder{
		list: func(rel string) ([]string, error) {
			var out []string
			for _, p := range paths {
				if p == rel || strings.HasPrefix(p, rel+"/") {
					out = append(out, p)
				}
			}
			return out, nil
		},
		file: func(p string) (*webapi.SnapshotFile, error) { return byPath[p], nil },
	}
	pid, pack, _, err := s.importFolder(ctx, folder)
	if err != nil {
		return nil, err
	}
	return s.keepRecord(ctx, id, title, pid, pack, nil)
}

// keptFolder is a project folder a pack is read from. list is KeptImporter's. file returns the
// SnapshotFile at a path list gave, its contents kept where s.blobs finds them.
type keptFolder struct {
	list func(rel string) ([]string, error)
	file func(p string) (*webapi.SnapshotFile, error)
}

// importFolder reads the pack f makes through s.importer. It returns the project's id, the pack with
// its config and its kept files, and every file the read touched: project.yaml, the files it read
// and the files it kept. A linked pack's read hash covers those alone, so a design beside the pack
// doesn't move it (agni issue 1871). Contents the server lacks are a *BlobsMissingError naming every
// one the importer met.
func (s *KeptService) importFolder(ctx context.Context, f keptFolder) (string, *storepb.KeptRecord, []*webapi.SnapshotFile, error) {
	if s.importer == nil {
		return "", nil, nil, fmt.Errorf("%w: this server reads no project folders into packs", ErrFailedPrecondition)
	}
	touched := map[string]*webapi.SnapshotFile{}
	// lacking collects every file the importer asked for and the server lacks, so one answer names
	// them all when the importer reads several before it fails (agni issue 1812).
	var lacking []string
	read := func(p string) ([]byte, error) {
		sf, err := f.file(p)
		if err != nil {
			return nil, err
		}
		touched[p] = sf
		b, ok := s.blobs(ctx, sf.GetSha256())
		if !ok {
			if !slices.Contains(lacking, sf.GetSha256()) {
				lacking = append(lacking, sf.GetSha256())
			}
			return nil, &missingContent{hash: sf.GetSha256()}
		}
		return b, nil
	}
	pid, pack, kept, err := s.importer(f.list, read)
	var missing *missingContent
	if errors.As(err, &missing) {
		return "", nil, nil, &BlobsMissingError{Hashes: lacking}
	}
	if err != nil {
		return "", nil, nil, err
	}
	if s.kind.part != nil {
		full := pack.GetConfig()
		if pack.Config, err = s.kind.part(full); err != nil {
			return "", nil, nil, err
		}
		kept = slices.DeleteFunc(kept, func(p string) bool { return !s.kind.keeps(full, pack.GetConfig(), p) })
	}
	pack.Files = nil
	for _, p := range kept {
		sf, err := f.file(p)
		if err != nil {
			return "", nil, nil, err
		}
		touched[p] = sf
		pack.Files = append(pack.Files, sf)
	}
	all := make([]*webapi.SnapshotFile, 0, len(touched))
	for _, sf := range touched {
		all = append(all, sf)
	}
	return pid, pack, all, nil
}

// keepRecord keeps pack, read from a folder whose project.yaml names pid, as id, creating it or
// replacing it whole, with src as its source. An empty id or title takes project.yaml's. A nil src
// is an upload, which a linked pack refuses, so a sync never overwrites what a person put and a put
// never hides a link.
func (s *KeptService) keepRecord(ctx context.Context, id, title, pid string, pack *storepb.KeptRecord, src *webapi.ArtifactSource) (*storepb.KeptRecord, error) {
	if id == "" {
		id = pid
	}
	if !newIDPattern.MatchString(id) {
		return nil, s.kind.badID(id)
	}
	if title != "" {
		pack.Title = title
	}
	pack.Name = s.kind.name(id)
	pack.Source = src
	if err := s.checkKept(pack); err != nil {
		return nil, err
	}
	cur, err := s.store.Record(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return s.store.CreateRecord(ctx, id, pack, s.blobs)
	}
	if err != nil {
		return nil, err
	}
	if err := s.open(ctx, cur); err != nil {
		return nil, err
	}
	if src == nil && keptLinked(cur) {
		return nil, fmt.Errorf("%w: %s is linked to %s; Unlink%s it before putting files", ErrFailedPrecondition, cur.GetName(), SourceString(cur.GetSource()), s.kind.rpc)
	}
	return s.store.UpdateRecord(ctx, id, func(p *storepb.KeptRecord) error {
		p.Title, p.Config, p.Files, p.Source = pack.GetTitle(), pack.GetConfig(), pack.GetFiles(), pack.GetSource()
		return nil
	}, s.blobs)
}

// ImportFiles keeps the record a project folder's files make as id, creating it or replacing it
// whole, as ImportLibraryFiles and ImportRuleSetFiles do for their kinds. An empty id or title takes
// project.yaml's.
func (s *KeptService) ImportFiles(ctx context.Context, id, title string, files []*webapi.SnapshotFile) (*storepb.KeptRecord, error) {
	return s.importFiles(ctx, id, title, files)
}

// KeptID extracts the id from the name of a library, "libraries/{library}", or a rule set,
// "rulesets/{rule_set}". A rule set's profiles and rules then take the name a project of that id
// would give them, so a rule set pushed from a project.yaml names its rules as a run on the
// project's folder does (agni issues 1704, 2451).
func KeptID(name string) (string, bool) {
	for _, k := range []keptKind{librariesKind, ruleSetsKind} {
		if id, ok := k.id(name); ok {
			return id, true
		}
	}
	return "", false
}
