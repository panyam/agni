package projects

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/service"
)

// A pinned version is a copy of a record as it was, kept at `<id>@<version>.json` beside the record
// (agni issue 2434). Its view is the record's view of that version, `<viewsDir>/<id>/<version>/`,
// which Sweep keeps while the version is pinned, and its files' blobs stay with Hashes.

// versionKey is where a pinned version's record sits, or false for an id that names none.
func versionKey(id string) (base, key string, ok bool) {
	base, v := service.SplitVersion(id)
	if v == "" || !idPattern.MatchString(base) || !service.ValidVersion(v) {
		return "", "", false
	}
	return base, id + ".json", true
}

// Pin keeps the version of pack id named version as `<id>@<version>`.
func (r *DirKept) Pin(ctx context.Context, id, version string) (*storepb.KeptRecord, error) {
	vid := id + "@" + version
	_, key, ok := versionKey(vid)
	if !ok {
		return nil, fmt.Errorf("%w: %q is not an id and a version", service.ErrInvalidArgument, vid)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if kept, err := r.load(ctx, vid); err == nil {
		return kept, nil
	} else if !errors.Is(err, service.ErrNotFound) {
		return nil, err
	}
	cur, err := r.load(ctx, id)
	if err != nil {
		return nil, err
	}
	if v := service.PackVersion(cur.GetHash()); v != version {
		return nil, fmt.Errorf("%w: %s holds version %s now, not %s, and only its current version can be pinned", service.ErrFailedPrecondition, r.name(id), v, version)
	}
	pinned := proto.Clone(cur).(*storepb.KeptRecord)
	pinned.Name = r.name(vid)
	b, err := protojson.Marshal(pinned)
	if err != nil {
		return nil, err
	}
	// Another server pinning the same version wrote the same copy.
	if err := r.recs.Create(ctx, key, b); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return pinned, nil
}

// pinnedVersions reads every pinned version, of every pack.
func (r *DirKept) pinnedVersions(ctx context.Context) ([]*storepb.KeptRecord, error) {
	entries, err := r.recs.List(ctx, "")
	if err != nil {
		return nil, err
	}
	var out []*storepb.KeptRecord
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name, ".json")
		if !ok || e.Dir {
			continue
		}
		if _, _, ok := versionKey(id); !ok {
			continue
		}
		p, err := r.load(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// keptAndPinned is every pack as kept now, then every pinned version.
func (r *DirKept) keptAndPinned(ctx context.Context) ([]*storepb.KeptRecord, error) {
	all, err := r.Records(ctx)
	if err != nil {
		return nil, err
	}
	pinned, err := r.pinnedVersions(ctx)
	if err != nil {
		return nil, err
	}
	return append(all, pinned...), nil
}
