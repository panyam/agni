package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A symbol pack answers the key a schematic writes for a symbol (agni issue 2644, docsite
// architecture/read-config.md). It is kept as a record like a library: its folder in the config's
// symbol path, and its own files beside it.

// symbolPacksKind keeps "symbolPacks/{pack}".
var symbolPacksKind = keptKind{
	prefix: "symbolPacks/", pattern: "symbolPacks/{pack}", noun: "symbol pack", nouns: "symbol packs", rpc: "SymbolPack",
	viewsDir: "@symbolpacks",
}

// NewSymbolPackKeeper keeps symbol packs in store, reading their files through blobs.
func NewSymbolPackKeeper(store KeptStore, blobs BlobSource) *KeptService {
	return newKeptService(symbolPacksKind, store, blobs)
}

// symbolPackRecord is the record a pack's config keeps: its folder as the one symbol path, or none
// for its own files.
func symbolPackRecord(c *webapi.SymbolPackConfig) *webapi.AnalysisConfig {
	cfg := &webapi.AnalysisConfig{}
	if f := c.GetFolder(); f != "" {
		cfg.SymbolPathUris = []string{f}
	}
	return cfg
}

func symbolPackConfigOf(cfg *webapi.AnalysisConfig) *webapi.SymbolPackConfig {
	out := &webapi.SymbolPackConfig{}
	if p := cfg.GetSymbolPathUris(); len(p) > 0 {
		out.Folder = p[0]
	}
	return out
}

func symbolPackOf(p *storepb.KeptRecord) *webapi.SymbolPack {
	return &webapi.SymbolPack{Name: p.GetName(), Title: p.GetTitle(), Config: symbolPackConfigOf(p.GetConfig()), Files: p.GetFiles(), Hash: p.GetHash(), UpdateTime: p.GetUpdateTime()}
}

// symbolDraftKind lets a pack keep drafts. A draft replaces its config and adds or removes its own
// files by key. Try reads no designs yet, since no design names a pack until agni issue 2678.
var symbolDraftKind = &draftKind{
	prefix: symbolPacksKind.prefix,
	shape:  symbolPacksKind.pattern,
	kept:   func(s *PackDraftService) *KeptService { return s.symbolPacks.k },
	read: func(ctx context.Context, s *PackDraftService, name string) (packConfig, error) {
		p, err := s.symbolPacks.k.Kept(ctx, name)
		if err != nil {
			return packConfig{}, err
		}
		return packConfig{name: name, hash: p.GetHash(), linked: keptLinked(p), title: p.GetTitle(), symbolPack: symbolPackConfigOf(p.GetConfig()), files: p.GetFiles()}, nil
	},
	apply: applySymbolPack,
	commit: func(ctx context.Context, s *PackDraftService, name string, next packConfig) (string, error) {
		files, extra := packedFiles(next)
		rec, err := s.symbolPacks.k.updateWith(ctx, &storepb.KeptRecord{Name: name, Config: symbolPackRecord(next.symbolPack), Files: files}, []string{"config", "files"}, extra)
		return rec.GetHash(), err
	},
	render: func(context.Context, *PackDraftService, packConfig) (*webapi.RenderedPack, error) {
		return nil, fmt.Errorf("%w: a symbol pack has no yaml form", ErrFailedPrecondition)
	},
}

// applySymbolPack applies a pack draft's operations. A symbol write to a pack whose source is a
// mount folder is refused, since its symbols change at the mount.
func applySymbolPack(p packConfig, ops []*webapi.PackOperation) (packConfig, error) {
	out := p
	out.symbolPack = proto.Clone(orSymbolPack(p.symbolPack)).(*webapi.SymbolPackConfig)
	out.puts = map[string][]byte{}
	for k, v := range p.puts {
		out.puts[k] = v
	}
	out.removed = slices.Clone(p.removed)
	for _, op := range ops {
		switch v := op.GetOp().(type) {
		case *webapi.PackOperation_PutSymbolPackConfig:
			out.symbolPack = proto.Clone(v.PutSymbolPackConfig).(*webapi.SymbolPackConfig)
		case *webapi.PackOperation_PutSymbol:
			if out.symbolPack.GetFolder() != "" {
				return packConfig{}, fmt.Errorf("%w: %s reads its symbols from %s, so they change there", ErrFailedPrecondition, p.name, out.symbolPack.GetFolder())
			}
			if err := validSymbolKey(v.PutSymbol.GetKey()); err != nil {
				return packConfig{}, err
			}
			out.puts[v.PutSymbol.GetKey()] = v.PutSymbol.GetContent()
			out.removed = slices.DeleteFunc(out.removed, func(k string) bool { return k == v.PutSymbol.GetKey() })
		case *webapi.PackOperation_RemoveSymbol:
			if !out.answers(v.RemoveSymbol) {
				return packConfig{}, fmt.Errorf("%w: %s holds no symbol %s to remove", ErrInvalidArgument, p.name, v.RemoveSymbol)
			}
			delete(out.puts, v.RemoveSymbol)
			out.removed = append(out.removed, v.RemoveSymbol)
		default:
			kind, id := opPart(op)
			return packConfig{}, fmt.Errorf("%w: a symbol pack's draft changes its config and symbols, not %s %s", ErrInvalidArgument, kind, id)
		}
	}
	return out, nil
}

func orSymbolPack(c *webapi.SymbolPackConfig) *webapi.SymbolPackConfig {
	if c == nil {
		return &webapi.SymbolPackConfig{}
	}
	return c
}

// answers reports whether p's own files, as its draft leaves them, hold key.
func (p packConfig) answers(key string) bool {
	if _, ok := p.puts[key]; ok {
		return true
	}
	if slices.Contains(p.removed, key) {
		return false
	}
	return slices.ContainsFunc(p.files, func(f *webapi.SnapshotFile) bool { return f.GetPath() == key })
}

// packedFiles is a pack's own files as its draft leaves them, and the contents the draft adds, by
// their hash.
func packedFiles(p packConfig) ([]*webapi.SnapshotFile, map[string][]byte) {
	var files []*webapi.SnapshotFile
	for _, f := range p.files {
		if _, put := p.puts[f.GetPath()]; put || slices.Contains(p.removed, f.GetPath()) {
			continue
		}
		files = append(files, f)
	}
	extra := map[string][]byte{}
	for _, k := range keysOf(p.puts) {
		sum := sha256.Sum256(p.puts[k])
		h := "sha256:" + hex.EncodeToString(sum[:])
		extra[h] = p.puts[k]
		files = append(files, &webapi.SnapshotFile{Path: k, Sha256: h, Size: int64(len(p.puts[k]))})
	}
	slices.SortFunc(files, func(a, b *webapi.SnapshotFile) int { return strings.Compare(a.GetPath(), b.GetPath()) })
	return files, extra
}

func keysOf[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// validSymbolKey checks a key a write names: a relative path to a .sym or .kicad_sym file.
func validSymbolKey(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "..") || (!strings.HasSuffix(key, ".sym") && !strings.HasSuffix(key, ".kicad_sym")) {
		return fmt.Errorf("%w: symbol key %q must be a relative path to a .sym or .kicad_sym file", ErrInvalidArgument, key)
	}
	return nil
}

// SymbolPackService serves "symbolPacks/{pack}" and the symbols each answers (agni issue 2644).
type SymbolPackService struct {
	webapiconnect.UnimplementedSymbolPackServiceHandler
	k *KeptService
	s *sections
}

// NewSymbolPackService serves the packs k keeps. Update and the symbol writes go into the drafts
// drafts keeps, and drafts commits them.
func NewSymbolPackService(k *KeptService, drafts *PackDraftService) *SymbolPackService {
	s := &SymbolPackService{k: k, s: newSections(drafts)}
	drafts.symbolPacks = s
	return s
}

// checkFolder checks that a pack's folder resolves: empty for its own files, or a folder on a mount
// the server has, holding at least one file.
func (s *SymbolPackService) checkFolder(ctx context.Context, folder string) error {
	if folder == "" {
		return nil
	}
	m, under, ok := mountFolder(folder)
	if !ok {
		return fmt.Errorf("%w: folder %q is neither empty, for the pack's own files, nor mount://{mount}/{path}", ErrInvalidArgument, folder)
	}
	if s.k.readers == nil {
		return fmt.Errorf("%w: this server reads no mounts, so %s cannot be checked", ErrFailedPrecondition, folder)
	}
	r, err := s.k.readers(ctx, m)
	if err != nil {
		return fmt.Errorf("%w: folder %s: %w", ErrInvalidArgument, folder, err)
	}
	files, err := r.List(ctx, "", under)
	if err != nil {
		return fmt.Errorf("%w: folder %s: %w", ErrInvalidArgument, folder, err)
	}
	if len(files) == 0 {
		return fmt.Errorf("%w: folder %s holds no files", ErrInvalidArgument, folder)
	}
	return nil
}

// mountFolder splits "mount://{mount}/{path}".
func mountFolder(u string) (mount, under string, ok bool) {
	rest, ok := strings.CutPrefix(u, "mount://")
	if !ok || rest == "" {
		return "", "", false
	}
	mount, under, _ = strings.Cut(rest, "/")
	return mount, strings.Trim(under, "/"), mount != ""
}

// CreateSymbolPack keeps a new pack after checking its folder resolves.
func (s *SymbolPackService) CreateSymbolPack(ctx context.Context, req *webapi.CreateSymbolPackRequest) (*webapi.SymbolPack, error) {
	in := req.GetSymbolPack()
	if err := s.checkFolder(ctx, in.GetConfig().GetFolder()); err != nil {
		return nil, err
	}
	id := req.GetSymbolPackId()
	if id == "" {
		id = slugOf(in.GetTitle())
	}
	p, err := s.k.create(ctx, id, &storepb.KeptRecord{Title: in.GetTitle(), Config: symbolPackRecord(in.GetConfig())})
	if err != nil {
		return nil, err
	}
	return symbolPackOf(p), nil
}

// GetSymbolPack returns one pack, as its draft leaves it when one is named.
func (s *SymbolPackService) GetSymbolPack(ctx context.Context, req *webapi.GetSymbolPackRequest) (*webapi.SymbolPack, error) {
	if req.GetDraft() == "" {
		p, err := s.k.Kept(ctx, req.GetName())
		if err != nil {
			return nil, err
		}
		return symbolPackOf(p), nil
	}
	p, err := s.drafts().readPack(ctx, req.GetName(), req.GetDraft())
	if err != nil {
		return nil, err
	}
	files, _ := packedFiles(p)
	return &webapi.SymbolPack{Name: req.GetName(), Title: p.title, Config: p.symbolPack, Files: files, Hash: p.hash}, nil
}

func (s *SymbolPackService) drafts() *sections { return s.s }

// slugOf makes an id from a title, "TI symbols" as ti-symbols. A title with nothing to keep makes
// none, and the caller names one.
func slugOf(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// ListSymbolPacks lists the server's packs by name.
func (s *SymbolPackService) ListSymbolPacks(ctx context.Context, req *webapi.ListSymbolPacksRequest) (*webapi.ListSymbolPacksResponse, error) {
	ps, next, err := s.k.list(ctx, req.GetPageSize(), req.GetPageToken(), "")
	if err != nil {
		return nil, err
	}
	out := &webapi.ListSymbolPacksResponse{NextPageToken: next}
	for _, p := range ps {
		out.SymbolPacks = append(out.SymbolPacks, symbolPackOf(p))
	}
	return out, nil
}

// BatchGetSymbolPacks returns the packs names lists, in that order.
func (s *SymbolPackService) BatchGetSymbolPacks(ctx context.Context, req *webapi.BatchGetSymbolPacksRequest) (*webapi.BatchGetSymbolPacksResponse, error) {
	out := &webapi.BatchGetSymbolPacksResponse{}
	for _, n := range req.GetNames() {
		p, err := s.k.Kept(ctx, n)
		if err != nil {
			return nil, err
		}
		out.SymbolPacks = append(out.SymbolPacks, symbolPackOf(p))
	}
	return out, nil
}

// UpdateSymbolPack writes the pack's config into its draft, after checking the folder resolves.
func (s *SymbolPackService) UpdateSymbolPack(ctx context.Context, req *webapi.UpdateSymbolPackRequest) (*webapi.SymbolPack, error) {
	name := req.GetSymbolPack().GetName()
	p, err := s.drafts().writePack(ctx, name, req.GetDraft(), func(cur packConfig) ([]*webapi.PackOperation, error) {
		in := req.GetSymbolPack().GetConfig()
		if in == nil {
			in = &webapi.SymbolPackConfig{}
		}
		next, err := merged(orSymbolPack(cur.symbolPack), in, "config", req.GetUpdateMask().GetPaths())
		if err != nil {
			return nil, err
		}
		if err := s.checkFolder(ctx, next.GetFolder()); err != nil {
			return nil, err
		}
		if next.GetFolder() != "" && len(cur.files)+len(cur.puts) > 0 {
			return nil, fmt.Errorf("%w: %s holds files of its own; delete its symbols before reading them from %s", ErrFailedPrecondition, name, next.GetFolder())
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutSymbolPackConfig{PutSymbolPackConfig: next}}}, nil
	})
	if err != nil {
		return nil, err
	}
	files, _ := packedFiles(p)
	return &webapi.SymbolPack{Name: name, Title: p.title, Config: p.symbolPack, Files: files, Hash: p.hash}, nil
}

// DeleteSymbolPack removes a pack.
func (s *SymbolPackService) DeleteSymbolPack(ctx context.Context, req *webapi.DeleteSymbolPackRequest) (*emptypb.Empty, error) {
	return emptied(s.k.remove(ctx, req.GetName()))
}

// ImportSymbolPackFiles makes the files given a pack's own, creating the pack when it is missing.
func (s *SymbolPackService) ImportSymbolPackFiles(ctx context.Context, req *webapi.ImportSymbolPackFilesRequest) (*webapi.SymbolPack, error) {
	for _, f := range req.GetFiles() {
		if err := validSymbolKey(f.GetPath()); err != nil {
			return nil, err
		}
	}
	name := symbolPacksKind.name(req.GetSymbolPackId())
	if _, err := s.k.Kept(ctx, name); errors.Is(err, ErrNotFound) {
		if _, err := s.k.create(ctx, req.GetSymbolPackId(), &storepb.KeptRecord{Title: req.GetTitle(), Config: &webapi.AnalysisConfig{}, Files: req.GetFiles()}); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else if _, err := s.k.update(ctx, &storepb.KeptRecord{Name: name, Config: &webapi.AnalysisConfig{}, Files: req.GetFiles()}, []string{"config", "files"}); err != nil {
		return nil, err
	}
	p, err := s.k.Kept(ctx, name)
	if err != nil {
		return nil, err
	}
	return symbolPackOf(p), nil
}

// symbolName is a key's resource name under a pack, the key path-escaped.
func symbolName(pack, key string) string {
	return pack + "/symbols/" + url.PathEscape(key)
}

// symbolKey reads a symbol's name back into its pack and key.
func symbolKey(name string) (pack, key string, err error) {
	pack, esc, ok := strings.Cut(name, "/symbols/")
	if !ok || !strings.HasPrefix(pack, symbolPacksKind.prefix) || esc == "" || strings.Contains(esc, "/") {
		return "", "", fmt.Errorf("%w: %q is not symbolPacks/{pack}/symbols/{key}", ErrInvalidArgument, name)
	}
	key, err = url.PathUnescape(esc)
	if err != nil {
		return "", "", fmt.Errorf("%w: %q: %w", ErrInvalidArgument, name, err)
	}
	return pack, key, nil
}

// packFile is one file a pack can answer with: where it is, and how to read it.
type packFile struct {
	path string
	read func(ctx context.Context) ([]byte, error)
}

// packFiles lists the files a pack answers from, its own or its mount folder's, by path.
func (s *SymbolPackService) packFiles(ctx context.Context, p *storepb.KeptRecord) ([]packFile, error) {
	folder := symbolPackConfigOf(p.GetConfig()).GetFolder()
	if folder == "" {
		out := make([]packFile, 0, len(p.GetFiles()))
		for _, f := range p.GetFiles() {
			sha := f.GetSha256()
			out = append(out, packFile{path: f.GetPath(), read: func(ctx context.Context) ([]byte, error) {
				if b, ok := s.k.blobs(ctx, sha); ok {
					return b, nil
				}
				return nil, fmt.Errorf("%w: contents %s are missing", ErrNotFound, sha)
			}})
		}
		return out, nil
	}
	m, under, _ := mountFolder(folder)
	if s.k.readers == nil {
		return nil, fmt.Errorf("%w: this server reads no mounts", ErrFailedPrecondition)
	}
	r, err := s.k.readers(ctx, m)
	if err != nil {
		return nil, err
	}
	files, err := r.List(ctx, "", under)
	if err != nil {
		return nil, err
	}
	out := make([]packFile, 0, len(files))
	for _, f := range files {
		rel := strings.TrimPrefix(strings.TrimPrefix(f.Path, under), "/")
		out = append(out, packFile{path: rel, read: func(ctx context.Context) ([]byte, error) {
			sha, _, err := r.Fetch(ctx, "", f)
			if err != nil {
				return nil, err
			}
			if b, ok := s.k.blobs(ctx, sha); ok {
				return b, nil
			}
			return nil, fmt.Errorf("%w: contents %s are missing", ErrNotFound, sha)
		}})
	}
	return out, nil
}

// answer finds the file a pack answers key with, as the loader would: the key as a path, then a KiCad
// nickname as {key}.kicad_sym, then a file anywhere in the pack with the key's base name. Earlier
// and shallower matches win.
func answer(files []packFile, key string) (packFile, bool) {
	for _, want := range []string{key, key + ".kicad_sym"} {
		if i := slices.IndexFunc(files, func(f packFile) bool { return f.path == want }); i >= 0 {
			return files[i], true
		}
	}
	base := path.Base(key)
	best := -1
	for i, f := range files {
		if path.Base(f.path) == base && (best < 0 || strings.Count(f.path, "/") < strings.Count(files[best].path, "/")) {
			best = i
		}
	}
	if best < 0 {
		return packFile{}, false
	}
	return files[best], true
}

// symbolsOf answers each key from the pack named name, listing the keys it does not answer.
func (s *SymbolPackService) symbolsOf(ctx context.Context, name string, keys []string) ([]*webapi.Symbol, []string, error) {
	p, err := s.k.Kept(ctx, name)
	if err != nil {
		return nil, nil, err
	}
	files, err := s.packFiles(ctx, p)
	if err != nil {
		return nil, nil, err
	}
	var out []*webapi.Symbol
	var missing []string
	for _, k := range keys {
		f, ok := answer(files, k)
		if !ok {
			missing = append(missing, k)
			continue
		}
		b, err := f.read(ctx)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, &webapi.Symbol{Name: symbolName(name, k), Key: k, File: f.path, Content: b})
	}
	return out, missing, nil
}

// GetSymbol answers one key.
func (s *SymbolPackService) GetSymbol(ctx context.Context, req *webapi.GetSymbolRequest) (*webapi.Symbol, error) {
	pack, key, err := symbolKey(req.GetName())
	if err != nil {
		return nil, err
	}
	got, _, err := s.symbolsOf(ctx, pack, []string{key})
	if err != nil {
		return nil, err
	}
	if len(got) == 0 {
		return nil, fmt.Errorf("%w: %s answers no symbol %s", ErrNotFound, pack, key)
	}
	return got[0], nil
}

// BatchGetSymbols answers several keys, listing the ones the pack does not answer.
func (s *SymbolPackService) BatchGetSymbols(ctx context.Context, req *webapi.BatchGetSymbolsRequest) (*webapi.BatchGetSymbolsResponse, error) {
	got, missing, err := s.symbolsOf(ctx, req.GetParent(), req.GetKeys())
	if err != nil {
		return nil, err
	}
	return &webapi.BatchGetSymbolsResponse{Symbols: got, Missing: missing}, nil
}

// ListSymbols lists the symbol files a pack answers from, by path, without their content.
func (s *SymbolPackService) ListSymbols(ctx context.Context, req *webapi.ListSymbolsRequest) (*webapi.ListSymbolsResponse, error) {
	p, err := s.k.Kept(ctx, req.GetParent())
	if err != nil {
		return nil, err
	}
	files, err := s.packFiles(ctx, p)
	if err != nil {
		return nil, err
	}
	files = slices.DeleteFunc(files, func(f packFile) bool { return validSymbolKey(f.path) != nil })
	slices.SortFunc(files, func(a, b packFile) int { return strings.Compare(a.path, b.path) })
	idx, next := paginate(len(files), req.GetPageSize(), req.GetPageToken(), orderedAt(len(files)))
	out := &webapi.ListSymbolsResponse{NextPageToken: next}
	for _, i := range idx {
		out.Symbols = append(out.Symbols, &webapi.Symbol{Name: symbolName(req.GetParent(), files[i].path), Key: files[i].path, File: files[i].path})
	}
	return out, nil
}

// CreateSymbol adds a symbol to a pack's own files, in the draft.
func (s *SymbolPackService) CreateSymbol(ctx context.Context, req *webapi.CreateSymbolRequest) (*webapi.Symbol, error) {
	key := req.GetSymbol().GetKey()
	_, err := s.drafts().writePack(ctx, req.GetParent(), req.GetDraft(), func(cur packConfig) ([]*webapi.PackOperation, error) {
		if cur.answers(key) {
			return nil, fmt.Errorf("%w: %s exists", ErrAlreadyExists, symbolName(req.GetParent(), key))
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_PutSymbol{PutSymbol: &webapi.SymbolFile{Key: key, Content: req.GetSymbol().GetContent()}}}}, nil
	})
	if err != nil {
		return nil, err
	}
	return &webapi.Symbol{Name: symbolName(req.GetParent(), key), Key: key, File: key, Content: req.GetSymbol().GetContent()}, nil
}

// symbolOp is the operation one UpdateSymbolRequest makes on cur, checked against it.
func symbolOp(cur packConfig, req *webapi.UpdateSymbolRequest) (*webapi.PackOperation, string, error) {
	_, key, err := symbolKey(req.GetSymbol().GetName())
	if err != nil {
		return nil, "", err
	}
	if !cur.answers(key) && !req.GetAllowMissing() {
		return nil, "", fmt.Errorf("%w: %s holds no symbol %s", ErrNotFound, cur.name, key)
	}
	return &webapi.PackOperation{Op: &webapi.PackOperation_PutSymbol{PutSymbol: &webapi.SymbolFile{Key: key, Content: req.GetSymbol().GetContent()}}}, key, nil
}

// UpdateSymbol replaces a symbol's content, in the draft.
func (s *SymbolPackService) UpdateSymbol(ctx context.Context, req *webapi.UpdateSymbolRequest) (*webapi.Symbol, error) {
	pack, _, err := symbolKey(req.GetSymbol().GetName())
	if err != nil {
		return nil, err
	}
	resp, err := s.BatchUpdateSymbols(ctx, &webapi.BatchUpdateSymbolsRequest{Parent: pack, Draft: req.GetDraft(), Requests: []*webapi.UpdateSymbolRequest{req}})
	if err != nil {
		return nil, err
	}
	return resp.GetSymbols()[0], nil
}

// DeleteSymbol removes a symbol from a pack's own files, in the draft.
func (s *SymbolPackService) DeleteSymbol(ctx context.Context, req *webapi.DeleteSymbolRequest) (*emptypb.Empty, error) {
	pack, key, err := symbolKey(req.GetName())
	if err != nil {
		return nil, err
	}
	_, err = s.drafts().writePack(ctx, pack, req.GetDraft(), func(cur packConfig) ([]*webapi.PackOperation, error) {
		if !cur.answers(key) {
			return nil, fmt.Errorf("%w: %s holds no symbol %s", ErrNotFound, pack, key)
		}
		return []*webapi.PackOperation{{Op: &webapi.PackOperation_RemoveSymbol{RemoveSymbol: key}}}, nil
	})
	return emptied(err)
}

// BatchUpdateSymbols applies several updates to one draft, in order, as one write.
func (s *SymbolPackService) BatchUpdateSymbols(ctx context.Context, req *webapi.BatchUpdateSymbolsRequest) (*webapi.BatchUpdateSymbolsResponse, error) {
	var out []*webapi.Symbol
	_, err := s.drafts().writePack(ctx, req.GetParent(), req.GetDraft(), func(cur packConfig) ([]*webapi.PackOperation, error) {
		var ops []*webapi.PackOperation
		for _, r := range req.GetRequests() {
			if err := sameBatch(req.GetParent(), req.GetDraft(), r.GetSymbol().GetName(), r.GetDraft()); err != nil {
				return nil, err
			}
			op, key, err := symbolOp(cur, r)
			if err != nil {
				return nil, err
			}
			// A later request in the batch reads what an earlier one wrote.
			if cur, err = applySymbolPack(cur, []*webapi.PackOperation{op}); err != nil {
				return nil, err
			}
			ops = append(ops, op)
			out = append(out, &webapi.Symbol{Name: symbolName(req.GetParent(), key), Key: key, File: key, Content: r.GetSymbol().GetContent()})
		}
		return ops, nil
	})
	if err != nil {
		return nil, err
	}
	return &webapi.BatchUpdateSymbolsResponse{Symbols: out}, nil
}
