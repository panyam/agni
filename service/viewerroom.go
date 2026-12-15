package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// RoomTokens mints relay tokens, and a viewer page joins its design's room with one. The host that
// runs the relay implements RoomTokens, since only that host holds the relay's key
// (internal/viewerrooms).
type RoomTokens interface {
	// Mint returns a token admitting its holder to room alone, as subject, and the time it stops
	// admitting a join. A page agrees to the agents of its own subject when its reader turns on the
	// switch, so subject is the reader of the page. Empty is a server's one reader when it signs
	// nobody in.
	Mint(room, subject string) (token string, expires time.Time, err error)
	// Bridges returns the relay subjects that the host's room bridges join as. A page answers these
	// subjects alone.
	Bridges() []string
}

// ViewerRoomService answers an open viewer page before the page offers its tools to agents through
// its design's relay room (agni issue 1154). It tells the page which room to join, and gives it a
// token to join with.
type ViewerRoomService struct {
	projects *ProjectResolver
	tokens   RoomTokens
	relayURL string
}

// NewViewerRoomService answers JoinViewerRoom for a relay served at relayURL ("/relay/"), with
// tokens minted by tokens. Every other service holds the same resolver as projects. So a design names
// the same room here as in the bridge's WithRoomOf, which calls Room.
func NewViewerRoomService(projects *ProjectResolver, tokens RoomTokens, relayURL string) *ViewerRoomService {
	return &ViewerRoomService{projects: projects, tokens: tokens, relayURL: relayURL}
}

// Room returns the room for a design named as mount/path, a mount:// URI, or a stored design's name,
// designs/{design} or designs/{design}@{rev}. The room is "design:" followed by the design's
// declared entry. linkMountPath resolves the entry, as it does for a report's links (C32), so the
// folder, the entry and a declared companion name one room. A stored design's name resolves to its
// entry's file first, the one the tab showing it joins by, so an agent can name it as the analysis
// tools do (agni issue 2586). An empty design is an invalid argument.
func (s *ViewerRoomService) Room(ctx context.Context, design string) (string, error) {
	d := strings.TrimSpace(design)
	if d == "" {
		return "", fmt.Errorf("%w: name a design, as mount/path", ErrInvalidArgument)
	}
	if stored := storedDesignName(d); stored != "" {
		entry, err := s.storedEntry(ctx, stored)
		if err != nil {
			return "", err
		}
		d = entry
	}
	if !strings.HasPrefix(d, mounts.Scheme) {
		d = mounts.Scheme + strings.TrimPrefix(d, "/")
	}
	p, err := linkMountPath(ctx, s.projects, d)
	if err != nil {
		return "", err
	}
	return "design:" + p, nil
}

// storedDesignName is design when it names a stored design, designs/{design} or
// designs/{design}@{rev}, and "" otherwise. A longer path under designs/ is a mount named designs, as
// the MCP tools read it.
func storedDesignName(design string) string {
	rest, ok := strings.CutPrefix(design, designsNamePrefix)
	if !ok || rest == "" || strings.Contains(rest, "/") {
		return ""
	}
	return design
}

// storedEntry is the mount:// URI of a stored design's entry, at the revision its name gives.
func (s *ViewerRoomService) storedEntry(ctx context.Context, name string) (string, error) {
	if s.projects == nil || s.projects.Designs == nil {
		return "", fmt.Errorf("%w: this host stores no designs, so %s names no tab; name the design as mount/path", ErrFailedPrecondition, name)
	}
	d, err := s.projects.Designs.Design(ctx, name)
	if err != nil {
		return "", err
	}
	if d.GetEntryUri() == "" {
		return "", fmt.Errorf("%w: %s has no file a reader opens yet, so no tab shows it", ErrFailedPrecondition, name)
	}
	return d.GetEntryUri(), nil
}

// JoinViewerRoom names the design's room, mints a token for it as the caller, and names the bridges
// the page should answer. It stores nothing.
func (s *ViewerRoomService) JoinViewerRoom(ctx context.Context, req *webapi.JoinViewerRoomRequest) (*webapi.JoinViewerRoomResponse, error) {
	room, err := s.Room(ctx, req.GetDesign())
	if err != nil {
		return nil, err
	}
	token, expires, err := s.tokens.Mint(room, CallerFrom(ctx).Subject)
	if err != nil {
		return nil, err
	}
	return &webapi.JoinViewerRoomResponse{Room: room, RelayUrl: s.relayURL, Token: token, ExpireTime: timestamppb.New(expires), BridgeSubjects: s.tokens.Bridges()}, nil
}
