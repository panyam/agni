package service

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// IngestMount makes each design that mount's files propose into a stored design whose artifacts
// follow their folder, and brings a design it made before up to date with the files its folder holds
// now (agni issue 2268). A customer drops a board into a bucket the server mounts, and the board
// becomes a design before anyone opens it. A drop lands one file at a time, so a pass may see a
// schematic before its board, and a later pass adds the board to the design it made. Each write
// reaches OnChange, so a server with a Preparer makes the design into parts then. A design whose
// files are unchanged writes nothing.
//
// It reads the source as it is now, through the mount's reader, as a linked artifact's sync does. A
// bucket mount's own view is pinned at the version it had when it was made, so a later drop is not
// in it. Each artifact it writes follows its folder, so a change to an ingested board also reaches the
// design through SourceChanged and PollSources, as any linked design's does. A design.yaml's project,
// symbol and params folders in the same mount are listed and read the same way (agni issue 2293).
//
// A proposal whose design id names a stored design the mount never made is refused, so a drop never
// overwrites a design someone pushed or imported. A design whose folder left the mount is kept, since
// a mount that lists nothing for a moment, as a bucket can, would otherwise remove every design.
//
// It runs as the server, past the access guard, since no one asked. It answers one AddResult per
// proposal, and an error only when it could not read the source or write at all. It needs WithLinks
// and WithMountFiles.
func (s *DesignService) IngestMount(ctx context.Context, mount string) ([]*webapi.AddResult, error) {
	if s.readers == nil || s.mountRead == nil {
		return nil, fmt.Errorf("%w: this server reads no mounted folders into designs", ErrFailedPrecondition)
	}
	ctx = unguarded(ctx)
	r, err := s.readers(ctx, mount)
	if err != nil {
		return nil, err
	}
	version, follow, err := r.Resolve(ctx, "")
	if err != nil {
		return nil, err
	}
	listed, err := r.List(ctx, version, "")
	if err != nil {
		return nil, err
	}
	live := &liveFiles{mount: mount, reader: r, version: version, blobs: s.blobs, byPath: map[string]MountFile{}}
	paths := make([]string, 0, len(listed))
	for _, f := range listed {
		live.byPath[f.Path] = f
		paths = append(paths, f.Path)
	}
	proposed := ProposeFromFiles(mount, paths, func(p string) ([]byte, error) { return live.read(ctx, p) })
	ours, err := s.SourcedFrom(ctx, mount, "")
	if err != nil {
		return nil, err
	}
	root := "mount://" + mount + "/"
	var refused []*webapi.AddResult
	req := &webapi.AddDesignsRequest{Uri: root, OnExists: webapi.OnExists_ON_EXISTS_UPDATE, AllowPartial: true}
	entries := map[string]string{}
	for _, p := range proposed.GetDesigns() {
		id := DefaultDesignID(p, proposed.GetDesigns())
		if u, err := mounts.ParseURI(p.GetDesign().GetEntryUri()); err == nil {
			entries[id] = u.Path
		}
		name := StandaloneDesignName(id)
		want := &webapi.DesignToAdd{Folder: p.GetFolder(), Entry: p.GetDesign().GetEntryUri(), DesignId: id}
		if _, err := s.catalog.Design(ctx, name); err == nil && !slices.Contains(ours, name) {
			refused = append(refused, &webapi.AddResult{Folder: want.GetFolder(), Entry: want.GetEntry(), Design: name, Outcome: webapi.AddOutcome_ADD_OUTCOME_REFUSED,
				Reason: fmt.Sprintf("%s exists and was not made from %s, so the drop leaves it alone", name, root)})
			continue
		}
		req.Designs = append(req.Designs, want)
	}
	if len(req.GetDesigns()) == 0 {
		return refused, nil
	}
	now := timestamppb.New(s.clock())
	resp, err := s.addDesigns(ctx, req, addOptions{proposed: proposed, files: live, stamp: func(a *addedDesign) error {
		for i := range a.writes {
			src := a.writes[i].Source
			src.Path = followedPath(src.GetPath(), entries[a.id], a.writes[i].Files)
			src.Follow, src.Version, src.ReadTime = follow, version, now
			src.ReadHash = manifestHash(a.writes[i].Files)
		}
		return nil
	}})
	if err != nil {
		return refused, err
	}
	return append(resp.GetResults(), refused...), nil
}

// followedPath is the path a followed artifact is read from again on a sync, as LinkArtifact sets
// it. AddDesigns names an artifact by the folder its files sit in, so a design's entry and its board
// in one folder would both read the whole folder. The entry's artifact follows the entry file, whose
// KiCad root sheet brings its child sheets. An artifact of one file follows that file, and one of
// several, such as an ODB++ job, follows its folder.
func followedPath(folder, entry string, files []*webapi.SnapshotFile) string {
	for _, f := range files {
		if entry != "" && path.Join(folder, f.GetPath()) == entry {
			return entry
		}
	}
	if len(files) == 1 {
		return path.Join(folder, files[0].GetPath())
	}
	return folder
}

// liveFiles reads a mount's files at one version through its reader, so AddDesigns reads the source
// as it is now rather than the mount's pinned view.
type liveFiles struct {
	mount   string
	reader  MountReader
	version string
	blobs   BlobSource
	byPath  map[string]MountFile
}

// Holds implements ProjectFiles: it reads u when u is in the reader's mount.
func (l *liveFiles) Holds(u mounts.URI) bool { return u.Mount == l.mount }

// Walk implements ProjectFiles: every file under dir at the version it read, in path order.
func (l *liveFiles) Walk(_ context.Context, dir mounts.URI) ([]mounts.URI, error) {
	var out []mounts.URI
	for p := range l.byPath {
		if dir.Path == "" || strings.HasPrefix(p, dir.Path+"/") {
			out = append(out, mounts.URI{Mount: l.mount, Path: p})
		}
	}
	slices.SortFunc(out, func(a, b mounts.URI) int { return strings.Compare(a.Path, b.Path) })
	return out, nil
}

// ReadFile implements FileReader for a file of the reader's mount.
func (l *liveFiles) ReadFile(ctx context.Context, uri mounts.URI) ([]byte, error) {
	return l.read(ctx, uri.Path)
}

func (l *liveFiles) read(ctx context.Context, p string) ([]byte, error) {
	f, ok := l.byPath[p]
	if !ok {
		return nil, fmt.Errorf("%w: the mount has no file %q at %s", ErrNotFound, p, l.version)
	}
	h, _, err := l.reader.Fetch(ctx, l.version, f)
	if err != nil {
		return nil, err
	}
	b, ok := l.blobs(ctx, h)
	if !ok {
		return nil, fmt.Errorf("%w: the server keeps no copy of %s after fetching it", ErrUnavailable, p)
	}
	return b, nil
}
