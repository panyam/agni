package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// PackService's RPCs serve "packs/{pack}" until libraries and rule sets replace packs (agni issue
// 2451). Each is a thin call into the kernel the two new services share.

// CreatePack keeps a new pack.
func (s *PackService) CreatePack(ctx context.Context, req *webapi.CreatePackRequest) (*webapi.Pack, error) {
	return s.create(ctx, req.GetPackId(), req.GetPack())
}

// GetPack returns one pack by resource name.
func (s *PackService) GetPack(ctx context.Context, req *webapi.GetPackRequest) (*webapi.Pack, error) {
	return s.Kept(ctx, req.GetName())
}

// ListPacks returns the packs this server holds, ordered by name.
func (s *PackService) ListPacks(ctx context.Context, req *webapi.ListPacksRequest) (*webapi.ListPacksResponse, error) {
	page, next, err := s.list(ctx, req.GetPageSize(), req.GetPageToken(), req.GetFilter())
	if err != nil {
		return nil, err
	}
	return &webapi.ListPacksResponse{Packs: page, NextPageToken: next}, nil
}

// UpdatePack changes a pack's title, config or files, as update_mask names.
func (s *PackService) UpdatePack(ctx context.Context, req *webapi.UpdatePackRequest) (*webapi.Pack, error) {
	return s.update(ctx, req.GetPack(), req.GetUpdateMask().GetPaths())
}

// DeletePack removes a pack.
func (s *PackService) DeletePack(ctx context.Context, req *webapi.DeletePackRequest) (*emptypb.Empty, error) {
	return emptied(s.remove(ctx, req.GetName()))
}

// ImportPackFiles keeps the pack a project folder's files make, creating it or replacing it whole.
func (s *PackService) ImportPackFiles(ctx context.Context, req *webapi.ImportPackFilesRequest) (*webapi.Pack, error) {
	return s.importFiles(ctx, req.GetPackId(), req.GetTitle(), req.GetFiles())
}

// LinkPack reads a project folder in a mount into a pack, and records where it came from.
func (s *PackService) LinkPack(ctx context.Context, req *webapi.LinkPackRequest) (*webapi.Pack, error) {
	return s.link(ctx, req.GetPackId(), req.GetTitle(), req.GetSource())
}

// UnlinkPack makes a linked pack an uploaded one, keeping its config and files.
func (s *PackService) UnlinkPack(ctx context.Context, req *webapi.UnlinkPackRequest) (*webapi.Pack, error) {
	return s.unlink(ctx, req.GetName())
}

// SyncPack brings a followed pack to its source's current version.
func (s *PackService) SyncPack(ctx context.Context, req *webapi.SyncPackRequest) (*webapi.SyncPackResponse, error) {
	r, err := s.syncOne(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return &webapi.SyncPackResponse{Pack: r.kept, FromVersion: r.from, ToVersion: r.to, Changed: r.changed}, nil
}
