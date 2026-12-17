package service

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// WithLinks lets the service link packs to project folders in mounts through readers (agni issue
// 1801), as DesignService.WithLinks links artifacts. uploads is the uploads mount, which a link may
// not name. src records the private source each link reads, and mountsOf finds the mounts a push
// names. Without readers, LinkPack and SyncPack are ErrFailedPrecondition.
func (s *KeptService) WithLinks(readers MountReaders, uploads string, src SourceAccess, mountsOf MountsOf) *KeptService {
	s.readers, s.uploadsMount, s.sources, s.mountsOf = readers, uploads, src, mountsOf
	return s
}

// WithGuard opens a pack read from a private source only for a caller whose own connection can read
// that source, as a design is opened (agni issue 1728). A pack g refuses is ErrPermissionDenied from
// GetPack and left out of ListPacks. A nil guard opens every pack. It also tells g which pack a file
// under the uploads mount's packs folder belongs to.
func (s *KeptService) WithGuard(g *AccessGuard) *KeptService {
	s.guard = g
	if g != nil {
		g.guardViews(s.kind.viewsDir, func(ctx context.Context, id string) error {
			_, err := s.Kept(ctx, s.kind.name(id))
			return err
		})
	}
	return s
}

// keptLinked reports whether p was read from a mount by a link. Only a link records a read hash.
func keptLinked(p *storepb.KeptRecord) bool { return p.GetSource().GetReadHash() != "" }

// open returns ErrPermissionDenied when the caller may not read p's private source.
func (s *KeptService) open(ctx context.Context, p *storepb.KeptRecord) error {
	src := p.GetSource().GetAccessSource()
	if src == "" || s.guard == nil || ctx.Value(unguardedKey{}) != nil {
		return nil
	}
	if err := s.guard.Check(ctx, []string{src}); err != nil {
		if errors.Is(err, ErrPermissionDenied) {
			return fmt.Errorf("%w: %s opens only for who can read %s", ErrPermissionDenied, p.GetName(), src)
		}
		return err
	}
	return nil
}

// link reads a project folder in a mount into the record id, and records where it came from. An
// empty id or title takes project.yaml's.
func (s *KeptService) link(ctx context.Context, id, title string, src *webapi.ArtifactSource) (*storepb.KeptRecord, error) {
	if s.store == nil {
		return nil, s.kind.noStore()
	}
	if s.readers == nil {
		return nil, fmt.Errorf("%w: this server links no %s; start it with --store and --uploads", ErrFailedPrecondition, s.kind.nouns)
	}
	if src.GetMount() == "" {
		return nil, fmt.Errorf("%w: the source names no mount", ErrInvalidArgument)
	}
	if src.GetMount() == s.uploadsMount {
		return nil, fmt.Errorf("%w: the mount %q holds uploaded files; Import%sFiles puts a %s's files", ErrInvalidArgument, src.GetMount(), s.kind.rpc, s.kind.noun)
	}
	p, err := cleanSourcePath(src.GetPath())
	if err != nil {
		return nil, err
	}
	// The caller links only from a source they can read themselves, since the server's connection
	// reads it for them (agni issue 1728).
	if err := s.guard.Mount(ctx, src.GetMount()); err != nil {
		return nil, err
	}
	r, err := s.readers(ctx, src.GetMount())
	if err != nil {
		return nil, err
	}
	version, follow, err := r.Resolve(ctx, src.GetRef())
	if err != nil {
		return nil, err
	}
	return s.readLinked(ctx, r, id, title, &webapi.ArtifactSource{
		Mount: src.GetMount(), Path: p, Ref: src.GetRef(), Follow: follow, Version: version,
	})
}

// readSource reads the project folder src names into a record named id, and keeps nothing (agni
// issue 2692). A bootstrap plan reads a project's sections this way before it keeps each one as a
// resource. An empty id or title takes project.yaml's.
func (s *KeptService) readSource(ctx context.Context, id, title string, src *webapi.ArtifactSource) (*storepb.KeptRecord, error) {
	if s.readers == nil {
		return nil, fmt.Errorf("%w: this server reads no project folders from mounts; start it with --store and --uploads", ErrFailedPrecondition)
	}
	p, err := cleanSourcePath(src.GetPath())
	if err != nil {
		return nil, err
	}
	r, err := s.readers(ctx, src.GetMount())
	if err != nil {
		return nil, err
	}
	version, _, err := r.Resolve(ctx, src.GetRef())
	if err != nil {
		return nil, err
	}
	pid, pack, _, err := s.importFolder(ctx, linkedFolder(ctx, r, version, p))
	if err != nil {
		return nil, err
	}
	if id == "" {
		id = pid
	}
	if title == "" {
		title = pack.GetTitle()
	}
	pack.Name, pack.Title = s.kind.name(id), title
	return pack, nil
}

// readLinked reads src's folder at src.version into the pack id, creating or replacing it, and
// records src with the read's time and hash.
func (s *KeptService) readLinked(ctx context.Context, r MountReader, id, title string, src *webapi.ArtifactSource) (*storepb.KeptRecord, error) {
	pid, pack, touched, err := s.importFolder(ctx, linkedFolder(ctx, r, src.GetVersion(), src.GetPath()))
	if err != nil {
		return nil, err
	}
	return s.keepLinked(ctx, id, title, pid, pack, touched, src)
}

// keepLinked keeps the pack importFolder read from src as id, recording src with the read's time and
// the hash of the files the read touched.
func (s *KeptService) keepLinked(ctx context.Context, id, title, pid string, pack *storepb.KeptRecord, touched []*webapi.SnapshotFile, src *webapi.ArtifactSource) (*storepb.KeptRecord, error) {
	src.ReadTime = timestamppb.New(s.clock())
	src.ReadHash = manifestHash(touched)
	if s.sources != nil {
		src.AccessSource = s.sources.Guarding(src.GetMount())
	}
	return s.keepRecord(ctx, id, title, pid, pack, src)
}

// linkedFolder is the project folder at dir in r, at version. dir may name the folder or its
// project.yaml. It lists only the paths the importer asks for, and fetches a file only when the
// importer reads or keeps it, so the boards in a folder that also holds a project.yaml are neither
// listed nor fetched, and the mount's size cap counts only the pack's files (agni issue 1871).
func linkedFolder(ctx context.Context, r MountReader, version, dir string) keptFolder {
	if path.Base(dir) == ProjectDescriptorName {
		if dir = path.Dir(dir); dir == "." {
			dir = ""
		}
	}
	listed := map[string]MountFile{}
	got := map[string]*webapi.SnapshotFile{}
	return keptFolder{
		list: func(rel string) ([]string, error) {
			files, err := r.List(ctx, version, path.Join(dir, rel))
			if errors.Is(err, ErrNotFound) {
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			out := make([]string, 0, len(files))
			for _, f := range files {
				p := f.Path
				if dir != "" {
					p = strings.TrimPrefix(p, dir+"/")
				}
				listed[p] = f
				out = append(out, p)
			}
			return out, nil
		},
		file: func(p string) (*webapi.SnapshotFile, error) {
			if sf, ok := got[p]; ok {
				return sf, nil
			}
			f, ok := listed[p]
			if !ok {
				return nil, fmt.Errorf("%w: %s was never listed in %q", ErrNotFound, p, dir)
			}
			h, _, err := r.Fetch(ctx, version, f)
			if err != nil {
				return nil, err
			}
			sf := &webapi.SnapshotFile{Path: p, Sha256: h, Size: f.Size}
			got[p] = sf
			return sf, nil
		},
	}
}

// unlink makes the linked record name an uploaded one, keeping its config and files.
func (s *KeptService) unlink(ctx context.Context, name string) (*storepb.KeptRecord, error) {
	cur, err := s.Kept(ctx, name)
	if err != nil {
		return nil, err
	}
	if !keptLinked(cur) {
		return cur, nil
	}
	id, _ := s.kind.id(cur.GetName())
	return s.store.UpdateRecord(ctx, id, func(p *storepb.KeptRecord) error {
		// The files keep the private source they came from, so unlinking them never opens them to a
		// caller who can't read it (agni issue 1728).
		p.Source = nil
		if as := cur.GetSource().GetAccessSource(); as != "" {
			p.Source = &webapi.ArtifactSource{AccessSource: as}
		}
		return nil
	}, nil)
}

// syncResult is what a sync did to one record: the record after it, the source versions it held
// before and holds now, and whether it read new config or files.
type syncResult struct {
	kept     *storepb.KeptRecord
	from, to string
	changed  bool
}

// syncOne brings the followed record name to its source's current version.
func (s *KeptService) syncOne(ctx context.Context, name string) (syncResult, error) {
	if s.readers == nil {
		return syncResult{}, fmt.Errorf("%w: this server links no %s; start it with --store and --uploads", ErrFailedPrecondition, s.kind.nouns)
	}
	cur, err := s.Kept(ctx, name)
	if err != nil {
		return syncResult{}, err
	}
	if !keptLinked(cur) {
		return syncResult{}, fmt.Errorf("%w: %s is uploaded, not linked, so it has nothing to sync from", ErrInvalidArgument, cur.GetName())
	}
	return s.sync(ctx, cur, "")
}

// sync moves a linked pack to what its source names now. A pinned pack, or one already at the
// source's version, is returned as it is. version, when set, is what the source was resolved to by
// the caller, so a pass over many packs resolves each mount and ref once.
func (s *KeptService) sync(ctx context.Context, cur *storepb.KeptRecord, version string) (syncResult, error) {
	src := cur.GetSource()
	resp := syncResult{kept: cur, from: src.GetVersion(), to: src.GetVersion()}
	if !src.GetFollow() {
		return resp, nil
	}
	r, err := s.readers(ctx, src.GetMount())
	if err != nil {
		return syncResult{}, fmt.Errorf("%s: %w", cur.GetName(), err)
	}
	if version == "" {
		if version, _, err = r.Resolve(ctx, src.GetRef()); err != nil {
			return syncResult{}, fmt.Errorf("%s: %w", cur.GetName(), err)
		}
	}
	resp.to = version
	if version != "" && version == src.GetVersion() {
		return resp, nil
	}
	id, _ := s.kind.id(cur.GetName())
	next := &webapi.ArtifactSource{Mount: src.GetMount(), Path: src.GetPath(), Ref: src.GetRef(), Follow: true, Version: version}
	pid, pack, touched, err := s.importFolder(ctx, linkedFolder(ctx, r, version, src.GetPath()))
	if err != nil {
		return syncResult{}, fmt.Errorf("%s: %w", cur.GetName(), err)
	}
	// A pack whose own files read the same stays as it is, at the source's new version, so a board
	// edited beside its project.yaml doesn't move it (agni issue 1871).
	if manifestHash(touched) == src.GetReadHash() {
		if version == src.GetVersion() {
			return resp, nil
		}
		out, err := s.store.UpdateRecord(ctx, id, func(p *storepb.KeptRecord) error {
			p.Source.Version = version
			return nil
		}, s.blobs)
		if err != nil {
			return syncResult{}, fmt.Errorf("%s: %w", cur.GetName(), err)
		}
		resp.kept = out
		return resp, nil
	}
	out, err := s.keepLinked(ctx, id, cur.GetTitle(), pid, pack, touched, next)
	if err != nil {
		return syncResult{}, fmt.Errorf("%s: %w", cur.GetName(), err)
	}
	resp.kept, resp.changed = out, true
	return resp, nil
}

// KeptMove is what SourceChanged or PollSources did to one pack.
type KeptMove struct {
	// Pack is "packs/{pack}".
	Pack string
	// From and To are the versions the pack held before and after.
	From, To string
	// Err is why the pack couldn't move.
	Err error
}

// SourceChanged moves every linked pack that follows the ref c names in a mount of c.Source, as a
// push webhook reports it (agni issue 1801). It follows DesignService.SourceChanged's rule: a pack
// whose link names c.Ref, or names no ref when c.Ref is the default branch. The source is resolved
// again, so a late or forged delivery can't move a pack backward. It runs as the server, so it sees
// every pack.
func (s *KeptService) SourceChanged(ctx context.Context, c mounts.Change) ([]KeptMove, error) {
	if s.readers == nil || s.mountsOf == nil || s.store == nil {
		return nil, nil
	}
	if !changeMoves(c) {
		return nil, nil
	}
	names, err := s.mountsOf(ctx, c.Source)
	if err != nil {
		return nil, err
	}
	return s.catchUp(unguarded(ctx), func(src *webapi.ArtifactSource) bool {
		follows := followsChange(src, c)
		seen := c.Version != "" && src.GetVersion() == c.Version
		return slices.Contains(names, src.GetMount()) && follows && !seen
	})
}

// PollSources makes one pass over every linked pack that follows a branch or a folder, as
// DesignService.PollSources does for designs.
func (s *KeptService) PollSources(ctx context.Context) ([]KeptMove, error) {
	if s.readers == nil || s.store == nil {
		return nil, nil
	}
	return s.catchUp(unguarded(ctx), func(*webapi.ArtifactSource) bool { return true })
}

// catchUp resolves each followed pack's mount and ref that want takes, once per pair, and syncs the
// packs that are behind.
func (s *KeptService) catchUp(ctx context.Context, want func(*webapi.ArtifactSource) bool) ([]KeptMove, error) {
	all, err := s.store.Records(ctx)
	if err != nil {
		return nil, err
	}
	type key struct{ mount, ref string }
	type answer struct {
		version string
		err     error
	}
	answers := map[key]answer{}
	var out []KeptMove
	for _, p := range all {
		src := p.GetSource()
		if !keptLinked(p) || !src.GetFollow() || !want(src) {
			continue
		}
		k := key{src.GetMount(), src.GetRef()}
		ans, ok := answers[k]
		if !ok {
			r, err := s.readers(ctx, src.GetMount())
			if err == nil {
				ans.version, _, err = r.Resolve(ctx, src.GetRef())
			}
			ans.err = err
			answers[k] = ans
		}
		if ans.err != nil {
			out = append(out, KeptMove{Pack: p.GetName(), From: src.GetVersion(), Err: ans.err})
			continue
		}
		if ans.version != "" && ans.version == src.GetVersion() {
			continue
		}
		resp, err := s.sync(ctx, p, ans.version)
		if err != nil {
			out = append(out, KeptMove{Pack: p.GetName(), From: src.GetVersion(), To: ans.version, Err: err})
			continue
		}
		if resp.changed {
			out = append(out, KeptMove{Pack: p.GetName(), From: resp.from, To: resp.to})
		}
	}
	return out, nil
}

// LinkedTo names the packs linked to the mount named mount, sorted, so a mount with packs reading
// from it is not deleted under them.
func (s *KeptService) LinkedTo(ctx context.Context, mount string) ([]string, error) {
	if s.store == nil || mount == s.uploadsMount {
		return nil, nil
	}
	all, err := s.store.Records(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range all {
		if keptLinked(p) && p.GetSource().GetMount() == mount {
			out = append(out, p.GetName())
		}
	}
	slices.Sort(out)
	return out, nil
}

// KeptVersions maps each linked pack among packs that holds a version to it, for a report.
func KeptVersions(packs []*storepb.KeptRecord) map[string]string {
	var out map[string]string
	for _, p := range packs {
		if v := p.GetSource().GetVersion(); keptLinked(p) && v != "" {
			if out == nil {
				out = map[string]string{}
			}
			out[p.GetName()] = v
		}
	}
	return out
}
