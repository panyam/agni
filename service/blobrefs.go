package service

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/panyam/goapplib/storage/blobs"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
)

// BlobRefStore keeps the blobs each owner names, one BlobRefs record per owner under its name (agni
// issue 2577). A design's manifest names its own parts. Another owner, such as a datasheet that
// agnids keeps, writes a record here, and the server's sweeps keep what every record names. The
// server needs no knowledge of the owner's kind, so the engine never imports the module that writes
// it (C34).
type BlobRefStore struct{ r OperationRecords }

// BlobRefsIn keeps blob references in records, under the records' "blobrefs" kind.
func BlobRefsIn(r OperationRecords) *BlobRefStore { return &BlobRefStore{r} }

// BlobRefsKind is the --store kind the records sit under.
const BlobRefsKind = "blobrefs"

// Put writes refs, keyed by its owner, replacing the owner's last record.
func (s *BlobRefStore) Put(ctx context.Context, refs *storepb.BlobRefs) error {
	if err := checkOwner(refs.GetOwner()); err != nil {
		return err
	}
	refs.UpdateTime = timestamppb.New(time.Now())
	b, err := protojson.Marshal(refs)
	if err != nil {
		return err
	}
	return s.r.Put(ctx, refs.GetOwner(), b)
}

// Get answers owner's record, or ErrNotFound.
func (s *BlobRefStore) Get(ctx context.Context, owner string) (*storepb.BlobRefs, error) {
	if err := checkOwner(owner); err != nil {
		return nil, err
	}
	b, err := s.r.Get(ctx, owner)
	if err != nil {
		return nil, err
	}
	refs := &storepb.BlobRefs{}
	if err := protojson.Unmarshal(b, refs); err != nil {
		return nil, fmt.Errorf("blob references of %s: %w", owner, err)
	}
	return refs, nil
}

// Delete removes owner's record. An owner with none is no error.
func (s *BlobRefStore) Delete(ctx context.Context, owner string) error {
	if err := checkOwner(owner); err != nil {
		return err
	}
	if err := s.r.Delete(ctx, owner); err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	return nil
}

// List answers every record, walking the owners' names folder by folder.
func (s *BlobRefStore) List(ctx context.Context) ([]*storepb.BlobRefs, error) {
	var out []*storepb.BlobRefs
	var walk func(dir string) error
	walk = func(dir string) error {
		es, err := s.r.List(ctx, dir)
		if err != nil {
			return err
		}
		for _, e := range es {
			key := path.Join(dir, e.Name)
			if e.IsDir {
				if err := walk(key); err != nil {
					return err
				}
				continue
			}
			refs, err := s.Get(ctx, key)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			out = append(out, refs)
		}
		return nil
	}
	return out, walk("")
}

// PartsReferrer keeps every part a record names, for a sweep of the parts store.
func (s *BlobRefStore) PartsReferrer() blobs.Referrer {
	return s.referrer((*storepb.BlobRefs).GetParts)
}

// UploadsReferrer keeps every blob in --uploads a record names, for the uploads sweep.
func (s *BlobRefStore) UploadsReferrer() blobs.Referrer {
	return s.referrer((*storepb.BlobRefs).GetUploads)
}

func (s *BlobRefStore) referrer(hashes func(*storepb.BlobRefs) []string) blobs.Referrer {
	return func(ctx context.Context, keep func(blobs.Hash)) error {
		all, err := s.List(ctx)
		if err != nil {
			return fmt.Errorf("blob references: %w", err)
		}
		for _, refs := range all {
			for _, h := range hashes(refs) {
				keep(blobs.Hash(h))
			}
		}
		return nil
	}
}

// checkOwner refuses an owner name that can't be a record key.
func checkOwner(owner string) error {
	if owner == "" || path.Clean(owner) != owner || strings.HasPrefix(owner, "/") || strings.Contains(owner, "..") {
		return fmt.Errorf("%w: blob references' owner %q", ErrInvalidArgument, owner)
	}
	return nil
}
