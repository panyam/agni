// Package mcpserver serves agni's analysis to an LLM client over the Model Context Protocol (agni
// issue 910). It is a transport adapter beside internal/server's Connect one (C13), so it asks the
// same services and adds no analysis.
//
// The query language's tools come from jaala's MCP server (frontends/mcp). They are query, explain,
// schema, look and values, and they answer over the fact base of the design a call names. This
// package adds the rest of agni's questions as tools of its own (check, trace, diff, design,
// checklists, review, query_set and designs) and the catalogs as resources. Every answer carries the
// question that produced it, its rows as TableService projects them (C35), the citations behind
// those rows, and a link that opens the answer in the viewer. So a client shows evidence rather than
// the model's say-so.
package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/jaala/datalog"
	"github.com/panyam/jaala/frontends/mcp"
	"github.com/panyam/jaala/frontends/nl"
	"github.com/panyam/jaala/ns"
	"github.com/panyam/mcpkit/core"
	mcpkit "github.com/panyam/mcpkit/server"
	"github.com/panyam/mcpkit/server/stateless"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// Options configure New.
type Options struct {
	// Version is the server's version, as initialize reports it.
	Version string
	// URLBase is where the viewer is served, such as "http://localhost:8080", so an answer carries a
	// link that opens it there. Empty withholds every link, and each answer says why.
	URLBase string
	// NoLinks says why URLBase is empty, for the answers to repeat. Empty says the server was started
	// with no viewer to link to.
	NoLinks string
	// Budget caps the work of every query and query-backed rule a call evaluates, as `agni serve
	// --query-budget` caps the Connect API's (agni issue 792). Zero caps nothing.
	Budget int64
	// Timeout is the longest one call may take; zero is no limit.
	Timeout time.Duration
	// Folders lists the designs the mounted folders declare in a design.yaml. A tool names a design by
	// its path, and a read by path honours the folder's design.yaml, so the designs tool lists these
	// beside the server's stored designs (agni issue 1736). Nil lists none.
	Folders FolderDesigns
	// Guard leaves out of the designs tool a folder's design the caller can't read, as the design
	// service's list leaves out a stored one (agni issue 2292). A stored design's files sit in the
	// uploads mount, so the folder walk finds them too. A design the guard can't decide on is left out.
	// Nil lists every folder's design, as a server without --auth does.
	Guard *service.AccessGuard
	// SignedIn says agni's gate wraps /mcp, as it does under `agni serve --auth`. Each call then acts
	// for the gate's caller, and the room bridge and room events act for that person. It stays off
	// without the gate, since mcpkit lets a request carrying a bearer header past its Origin check
	// once the server checks callers.
	SignedIn bool
}

// FolderDesigns lists the designs mounted folders declare, as internal/projects.MountedDesigns does.
type FolderDesigns interface {
	Designs(ctx context.Context) ([]*webapi.Design, error)
}

// New is the MCP server over api's services. api is the same value `agni serve` registers on its
// Connect mux, so the two transports ask the same services and hold the same snapshots.
func New(api server.API, o Options) (*mcpkit.Server, error) {
	if api.Snapshot == nil || api.Query == nil {
		return nil, errors.New("mcpserver: the API needs its snapshot and query services")
	}
	s := &srv{api: api, o: o, designs: newDesigns(api.Snapshot)}
	s.pack = mcp.Pack{
		Pack: nl.Pack{
			About:    about,
			Card:     card,
			Examples: examples,
		},
		Name:    "agni",
		Version: o.Version,
	}
	srv, err := mcp.NewWith(nil, s.pack, mcp.Options{
		Base: func(context.Context) (*datalog.Base, error) {
			return nil, errors.New("name a design: pass design, such as tut/boards/gateway (the designs tool lists them)")
		},
		Vocabulary: func(ctx context.Context) (*ns.Vocabulary, error) { return api.Query.Vocabulary(ctx, "") },
		MaxWork:    o.Budget,
		Timeout:    o.Timeout,
		Server:     serverOptions(o),
	}, mcp.Extension[designArg]{Prepare: s.prepare})
	if err != nil {
		return nil, err
	}
	s.registerTools(srv)
	s.registerResources(srv)
	return srv, nil
}

// serverOptions are the mcpkit options o asks for.
func serverOptions(o Options) []mcpkit.Option {
	opts := []mcpkit.Option{mcpkit.WithListTTLMs(listTTLMs)}
	if o.SignedIn {
		opts = append(opts, mcpkit.WithAuth(callerAuth{}))
	}
	return opts
}

// HTTPHandler serves srv over streamable HTTP at prefix, the path where a mux mounts it. Only a
// localhost Origin is accepted, so a page on another site can't drive a local server (DNS
// rebinding). origins adds others.
//
// It accepts both MCP wires on one URL (Wire), so each host speaks the one it prefers. A host can
// ask for the stateless 2026-07-28 wire, and a host that never asks for it gets the session wire.
func HTTPHandler(srv *mcpkit.Server, prefix string, origins ...string) http.Handler {
	opts := []mcpkit.TransportOption{
		mcpkit.WithStreamableHTTP(true), mcpkit.WithSSE(false), mcpkit.WithPrefix(prefix),
		mcpkit.WithStatelessMode(Wire()),
	}
	if len(origins) > 0 {
		opts = append(opts, mcpkit.WithAllowedOrigins(origins...))
	}
	return srv.Handler(opts...)
}

// listTTLMs is how long a client may keep the tool, resource and prompt lists before asking again.
// It is an hour, since agni's tools are fixed for a server's life and nothing announces a change
// (agni issue 1172). It saves every stateless client a tools/list per conversation.
const listTTLMs = 60 * 60 * 1000

// Wire names the MCP wires agni's HTTP endpoint accepts, which is both (stateless.ModeDual). It is
// set here rather than left to mcpkit's default, so a change of that default can't drop the wire a
// host speaks (agni issue 1172). MCPKIT_STATELESS_MODE still overrides it, to force one wire while
// debugging a host.
func Wire() stateless.Mode {
	if m, ok := stateless.ParseMode(os.Getenv(stateless.ModeEnvVar)); ok {
		return m
	}
	return stateless.ModeDual
}

const about = `Electronic designs (schematics, netlists and boards) that agni reads: their parts, pins, nets and what connects them. Every board fact in an answer is a row agni returned, with the file and place it was read from.`

const card = `# A design is named by its mount and path, such as tut/boards/gateway: the folder, its entry file or a declared companion all name it. The designs tool lists them, and the revisions each one declares.
# A net is named as the design names it ("I2C_SDA"), a component by its reference designator ("U7"), and a pin by its number or name on that component ("3").
# Lengths are metres and voltages volts; write a unit on a threshold (?w < 0.2mm).
# A value the user gave, a net or a part, goes in bind rather than into the program.`

// examples are the questions the instructions show, from the tutorial project's own query set.
var examples = []nl.Example{
	{Question: "which rails have no test point?", Program: `net.rail(?net), not net.has_test_point(?net) => ?net`},
	{Question: "what does a net connect to?", Program: `pin.net(?ref, ?pin, ?net) => ?ref, ?pin`},
}

// A srv is one MCP server's state: the services it asks and the snapshots it holds.
type srv struct {
	api     server.API
	o       Options
	pack    mcp.Pack
	designs *designs
}

// designArg is the argument agni adds to every one of jaala's tools.
type designArg struct {
	Design string `json:"design,omitempty" jsonschema_description:"The design to ask about, as mount/path (tut/boards/gateway): its folder, entry file or a declared companion. The designs tool lists them. Omit only for schema, look and the shipped vocabulary."`
}

// prepare sets up one of jaala's tools to run for the design it names. The tool runs over that
// design's fact base, read for the program asked, so the board is read only for a program reading
// board.*. It uses the project's vocabulary and answers in agni's shape.
func (s *srv) prepare(ctx context.Context, tool string, a designArg) (mcp.Run, error) {
	if strings.TrimSpace(a.Design) == "" {
		return mcp.Run{}, nil
	}
	uri, err := designURI(a.Design)
	if err != nil {
		return mcp.Run{}, err
	}
	snap, err := s.designs.snapshot(ctx, uri)
	if err != nil {
		return mcp.Run{}, err
	}
	run := mcp.Run{}
	switch tool {
	case "schema", "look", "values", "ask", "cypher":
		v, err := s.api.Query.Vocabulary(ctx, snap.GetName())
		if err != nil {
			return mcp.Run{}, err
		}
		run.Vocabulary = v
	}
	a2 := &answering{s: s, design: uri, snap: snap}
	run.BaseFor = a2.baseFor
	p := s.pack
	p.Format = a2.format
	p.Data = a2.data
	run.Pack = &p
	return run, nil
}

// designURI turns an agent's design name into the artifact URI the services take. An agent names a
// design as mount/path or as a mount:// URI.
func designURI(design string) (mounts.URI, error) {
	d := strings.TrimSpace(design)
	if !strings.HasPrefix(d, mounts.Scheme) {
		d = mounts.Scheme + strings.TrimPrefix(d, "/")
	}
	u, err := mounts.ParseURI(d)
	if err != nil {
		return mounts.URI{}, fmt.Errorf("design %q: %v; name one as mount/path, such as tut/boards/gateway", design, err)
	}
	return u, nil
}

// withBudget returns ctx carrying the server's work budget, as the Connect interceptor sets it.
// Every query and query-backed rule a service evaluates reads that budget.
func (s *srv) withBudget(ctx context.Context) context.Context {
	return query.WithBudget(ctx, s.o.Budget)
}

// protoJSON is m as protojson, unpopulated fields included, ready to sit inside structured content.
func protoJSON(m proto.Message) json.RawMessage {
	b, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(m)
	if err != nil {
		return json.RawMessage("null")
	}
	return b
}

// failed turns err into a tool error an agent can act on. It keeps the service's own message, which
// already names the argument at fault.
func failed(err error) core.ToolResult {
	return core.ErrorResult(err.Error())
}
