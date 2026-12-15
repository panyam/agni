// Package viewerrooms lets an agent drive a viewer tab that the reader has open (agni issue 1154).
// It serves a massrelay relay and mcpkit's room bridge in agni's own process. Each viewer page
// joins the room of the design it shows (web/src/viewerroom.ts) and offers ViewerPageService's
// methods there as tools. The bridge serves those tools to agents over agni's /mcp, and each call
// names its design. A tab takes calls only after its reader turns on "let my agents drive this
// tab".
//
// A server that signs people in mints each tab's relay token for its reader, and the gate's caller
// reaches the bridge as the MCP call's claims, so a tab's switch agrees to its own reader's agents
// alone (agni issues 1901 and 1902). A server that signs nobody in is single-user local mode, where
// every relay token and every MCP session act for LocalSubject.
//
// The bridge declares its page tools up front (rooms.WithPageTools). ToolDecls builds them from
// ViewerPageService's descriptor. So tools/list is the same for every caller, and the bridge serves
// the stateless MCP wire as well as the session one. A tab's tools are checked against the
// declaration byte for byte. So web/src/toolschema.ts builds the same schemas, and both are held to
// testdata/viewer_tools.json.
//
// A reader's actions on a tab reach an agent three ways, all under the same agreement. An agent can
// poll next_request, read rooms://events/{room}, or receive the SEP-3415 events from mcpkit's
// roomsevents (room.ask, page.selection_changed, page.event). An event is pushed to a session
// attached to the room, so it needs the session wire. rooms-channel turns each event into a message
// in a Claude Code session (agni issue 1173).
package viewerrooms

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/panyam/massrelay/services"
	relaymw "github.com/panyam/massrelay/web/middleware"
	relayserver "github.com/panyam/massrelay/web/server"
	"github.com/panyam/mcpkit/experimental/ext/events"
	"github.com/panyam/mcpkit/experimental/ext/rooms"
	"github.com/panyam/mcpkit/experimental/ext/rooms/massrelay"
	"github.com/panyam/mcpkit/experimental/integrations/roomsevents"
	mcpkit "github.com/panyam/mcpkit/server"
	mw "github.com/panyam/servicekit/middleware"
)

const (
	// LocalSubject is the one reader of a server that signs nobody in. Every relay token and every
	// MCP session there acts for this subject, so a tab's agents switch agrees to every agent.
	LocalSubject = "local"
	// clientID names the app that the relay tokens are minted for. The relay looks up the signing
	// key by this name.
	clientID = "agni-viewer"
	// issuer is the relay tokens' "iss", which the relay requires.
	issuer = "agni"
	// bridgeSubject is the bridge's own subject on the relay.
	bridgeSubject = "agni-bridge"
	// DefaultTokenTTL is how long a minted token admits a join. A page already in the room is not
	// removed when the token expires.
	DefaultTokenTTL = 10 * time.Minute
)

// Options configure New.
type Options struct {
	// RoomOf maps a design to its room, mount/path to "design:<mount>/<entry>"
	// (service.ViewerRoomService.Room), so an agent's call and a tab's join resolve one way. Required.
	RoomOf func(ctx context.Context, design string) (string, error)
	// Origins lists the hosts whose pages may open the relay's WebSocket, spelled as the viewer is
	// served at, such as "localhost", "127.0.0.1" or a LAN address. Empty allows any origin.
	Origins []string
	// TokenTTL is how long a minted token admits a join; zero is DefaultTokenTTL.
	TokenTTL time.Duration
	// CallTimeout is how long the bridge waits for a tab to answer; zero is the bridge's default.
	CallTimeout time.Duration
}

// Rooms is the relay and the bridge, ready to mount on a server.
type Rooms struct {
	relay  *relayserver.RelayApp
	bridge *rooms.Bridge
	events *roomsevents.Events
	signer *relaymw.RelaySigner
}

// New builds the relay, with a signing key of its own for this process, and the bridge joined to it
// in-process.
func New(o Options) (*Rooms, error) {
	if o.RoomOf == nil {
		return nil, errors.New("viewerrooms: Options.RoomOf is required")
	}
	ttl := o.TokenTTL
	if ttl <= 0 {
		ttl = DefaultTokenTTL
	}
	// massrelay's signer writes the claims its authenticator reads, with a key of its own for this
	// process (agni issue 1459).
	signer, err := relaymw.NewRelaySigner(relaymw.RelaySignerConfig{ClientID: clientID, Issuer: issuer, TTL: ttl})
	if err != nil {
		return nil, err
	}
	r := &Rooms{signer: signer, events: roomsevents.New()}
	auth := signer.Authenticator(relaymw.RelayAuthConfig{Required: true, TokenQueryParam: "token"})
	// NewRelayApp reads RELAY_* from the environment for a standalone relay. The parts that decide
	// who gets in are replaced here, so none of those variables can open this one up.
	r.relay = relayserver.NewRelayApp()
	origins := mw.NewOriginChecker(o.Origins)
	r.relay.OriginChecker = origins
	r.relay.AdminToken = ""
	r.relay.PRM = nil
	r.relay.Guard = relaymw.NewGuard(origins, nil, auth, nil, nil)
	if err := r.relay.Init(); err != nil {
		return nil, err
	}
	opts := []rooms.Option{
		rooms.WithLocalSubject(LocalSubject),
		rooms.WithPageTools(ToolDecls()),
		rooms.WithPageEventCatalog(EventDecls()),
		// The bridge's own tools (list_pages, attach, pair, next_request) take design too, so an agent
		// names a room the same way for every tool (agni issue 1173, mcpkit#1633).
		rooms.WithRoomOf(func(args map[string]any) (string, error) {
			design, _ := args["design"].(string)
			if design == "" {
				return "", errors.New("name the design the tab shows, as mount/path or designs/{design} (the designs tool lists them)")
			}
			return o.RoomOf(context.Background(), design)
		}, rooms.RoomArgs{"design": {"type": "string", "description": "The design the tab shows, as mount/path (tut/boards/gateway), or designs/{design} for one the server stores (agni issue 2586)."}}),
		// A reader's question from a tab's Ask box, and what the reader selected, reach an agent through
		// next_request or the room's events resource, from the tabs that agreed to it.
		rooms.WithEventFallbacks(0),
		rooms.WithPageEvents(r.events.Publish),
	}
	if o.CallTimeout > 0 {
		opts = append(opts, rooms.WithCallTimeout(o.CallTimeout))
	}
	r.bridge = rooms.New(massrelay.Embedded(r.relay.Service, &services.Principal{Subject: bridgeSubject, ClientID: clientID}), opts...)
	return r, nil
}

// Relay is the relay's HTTP handler. It expects its own paths, so mount it under a prefix with
// http.StripPrefix, as in mux.Handle("/relay/", http.StripPrefix("/relay", r.Relay())).
func (r *Rooms) Relay() http.Handler { return r.relay }

// Register adds the bridge's tools to an MCP server, along with the room events for an attached
// session to subscribe to. The tools are attach, list_pages, pair and the declared viewer_* tools.
// On a call with no authenticated caller, the events act for LocalSubject, as the bridge's tools
// do. Otherwise events/stream would refuse the call. A signed-in caller's events act for the caller.
func (r *Rooms) Register(srv *mcpkit.Server) {
	r.bridge.Register(srv)
	r.events.Register(srv, r.bridge, events.Config{UnsafeAnonymousPrincipal: LocalSubject})
}

// Mint returns a relay token for subject, or for LocalSubject when subject is empty. The token admits
// its holder to room alone, and service.ViewerRoomService hands it to a page.
func (r *Rooms) Mint(room, subject string) (string, time.Time, error) {
	if subject == "" {
		subject = LocalSubject
	}
	tok, exp, err := r.signer.Mint(subject, []string{room})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("viewerrooms: minting a relay token: %w", err)
	}
	return tok, exp, nil
}

// Bridges lists the relay subjects that the bridge joins as. A page can answer only these subjects
// (trustBridges). Then another page holding a token for its room cannot call it, since no token
// from Mint is for bridgeSubject.
func (r *Rooms) Bridges() []string { return []string{bridgeSubject} }

// Close leaves every room the bridge joined.
func (r *Rooms) Close() { r.bridge.Close() }
