package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// fixedTokens mints a token naming its room, so a test sees which room it was minted for.
type fixedTokens struct{}

func (fixedTokens) Mint(room, _ string) (string, time.Time, error) {
	return "token-for-" + room, time.Unix(1_800_000_000, 0), nil
}

func (fixedTokens) Bridges() []string { return []string{"the-bridge"} }

// TestEveryNameOfADesignJoinsOneRoom applies C32 to the viewer's rooms (agni issue 1154). A tab
// opened on the design's folder and one opened on its entry are in one room. An agent naming the
// design by any of its names reaches both. The names are the report links' names (linkNames).
func TestEveryNameOfADesignJoinsOneRoom(t *testing.T) {
	svc := NewViewerRoomService(&ProjectResolver{Store: declaringStore{design: withCompanion()}}, fixedTokens{}, "/relay/")
	want := map[string]string{
		"the design's folder":   "design:m/d/board.edn",
		"the entry":             "design:m/d/board.edn",
		"a declared companion":  "design:m/d/board.edn",
		"an undeclared sibling": "design:m/d/other.edn",
	}
	for _, tc := range linkNames {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := svc.JoinViewerRoom(context.Background(), &webapi.JoinViewerRoomRequest{Design: tc.uri[len("mount://"):]})
			if err != nil {
				t.Fatal(err)
			}
			if resp.GetRoom() != want[tc.name] {
				t.Errorf("room %q, want %q", resp.GetRoom(), want[tc.name])
			}
			if resp.GetToken() != "token-for-"+want[tc.name] || resp.GetRelayUrl() != "/relay/" || resp.GetExpireTime().GetSeconds() != 1_800_000_000 ||
				!slices.Equal(resp.GetBridgeSubjects(), []string{"the-bridge"}) {
				t.Errorf("response %v", resp)
			}
			// An agent may also pass the design as a mount:// URI.
			if room, err := svc.Room(context.Background(), tc.uri); err != nil || room != want[tc.name] {
				t.Errorf("Room(%q) = %q, %v", tc.uri, room, err)
			}
		})
	}
}

func TestJoiningNamesADesign(t *testing.T) {
	svc := NewViewerRoomService(&ProjectResolver{Store: declaringStore{design: withCompanion()}}, fixedTokens{}, "/relay/")
	_, err := svc.JoinViewerRoom(context.Background(), &webapi.JoinViewerRoomRequest{Design: "  "})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("an empty design answered %v, want an invalid argument", err)
	}
}

// lookupDesigns is a DesignLookup over a fixed map of names to entries.
type lookupDesigns map[string]string

func (l lookupDesigns) Design(_ context.Context, name string) (*webapi.Design, error) {
	entry, ok := l[name]
	if !ok {
		return nil, ErrNotFound
	}
	return &webapi.Design{Name: name, EntryUri: entry}, nil
}

// An agent names a stored design as designs/<id>, as the analysis tools do, and reaches the room of
// the tab showing its entry (agni issue 2586). designs/<id>@<rev> reaches that revision's. The tab
// joins by the entry's path, so both names must give one room.
func TestAStoredDesignsNameReachesTheRoomOfItsEntry(t *testing.T) {
	svc := NewViewerRoomService(&ProjectResolver{
		Store:   declaringStore{design: withCompanion()},
		Designs: lookupDesigns{"designs/demo": "mount://m/d/board.edn", "designs/demo@1": "mount://m/d/other.edn"},
	}, fixedTokens{}, "/relay/")
	ctx := context.Background()
	cases := map[string]string{
		"designs/demo":   "design:m/d/board.edn",
		"designs/demo@1": "design:m/d/other.edn",
		"m/d/board.edn":  "design:m/d/board.edn",
	}
	for name, want := range cases {
		if room, err := svc.Room(ctx, name); err != nil || room != want {
			t.Errorf("Room(%q) = %q, %v; want %q", name, room, err, want)
		}
	}
	if len(cases) != 3 {
		t.Fatalf("ran %d names, want 3", len(cases))
	}
	if _, err := svc.Room(ctx, "designs/absent"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown stored design answered %v, want not found", err)
	}
	noStore := NewViewerRoomService(&ProjectResolver{Store: declaringStore{design: withCompanion()}}, fixedTokens{}, "/relay/")
	if _, err := noStore.Room(ctx, "designs/demo"); !errors.Is(err, ErrFailedPrecondition) {
		t.Errorf("a host that stores no designs answered %v, want a failed precondition", err)
	}
}
