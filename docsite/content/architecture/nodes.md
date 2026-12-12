---
title: "Nodes"
description: "A proposal for a local agni serve that answers for a design through a team server, and for a team server that only relays."
---

**This page is a proposal.** Nothing on it is built yet. It is ticket 1 of the node mission,
[agni issue 2162](https://github.com/panyam/agni/issues/2162), tracked as
[agni issue 2168](https://github.com/panyam/agni/issues/2168). The transport choice below waits on
the user's decision. When the mission ships, this page becomes the description of the node protocol.

A node is an `agni serve` on a person's own machine. It reads a design from their folder, does the
engine work, and connects out to a team server. The team server forwards viewers' calls to the node
and does no engine work itself. Mission 2161 covers the other half. There the team server stores the
design and each browser runs the engine over the stored copy.

## The scenario

Alice has a board in her git checkout. She starts `agni serve` on her laptop in node mode, pointed at
`https://agni.team`. Her server reads, renders and checks the board. It connects out to the team
server and signs in as Alice. The team server lists the design as served by Alice's node.

Bob opens the design at `agni.team`. The team server reads none of the board. It forwards each call
from Bob's page to Alice's node, and the answers come back the same way. Bob can't change the design.
He runs checks, saves reports and reviews, and the team server keeps each of those as a record.

Alice changes a footprint in her EDA tool and exports the new netlist pair. Nothing happens yet. Then
she runs `agni designs push`. Her node ingests the pushed files and serves them at once, and Bob's tab
redraws. The node uploads the files to the team server's bucket in the background.

Alice saves a check run. The team server keeps it as a report on the design.

Alice closes her laptop. Bob's page says that the node left. It falls back to Alice's last push and
analyses it in his own browser, as mission 2161 does.

Carol runs a node on an older agni release. Each of her answers names the build that made it. Bob's
viewer warns when one page shows answers from two builds.

The motivation is cost. A central server that parses every board for every edge case needs a lot of
RAM, and a team may judge that RAM too expensive. A node puts the engine on a machine that already
holds the files. The team server then carries messages and stores files.

## What exists today

Each item names the file it was read from.

- `agni serve --viewer-rooms` embeds a massrelay relay at `/relay/`, with one room per design
  (`internal/viewerrooms/rooms.go`). The room carries an agent's calls to a tab and a tab's events to
  agents. The server that hosts the room answers the tab's own service calls itself.
  [Questions, links and the live page](../viewer-control/) describes it.
- The relay signs each tab's token with a key of its own for this process (`rooms.go`, `New`).
- A server numbers each design with a routing key (`service/designkeys.go`). The key hashes the
  design's `DesignIdentity`, which is `designs/{d}` for a stored design. The page sends the key as
  `X-Agni-Design` on every Connect call and raw fetch (`web/src/routing.ts`), and the CLI does the same
  under `--remote` (`routingTransport` in `cmd/agni/remote.go`). The Helm chart's ingress hashes on
  that header (`deploy/helm/agni/templates/service.yaml`).
- agni has no way to edit a design. Every change comes from the owner's EDA tool as new files.
- `agni designs push <folder>` sends a folder's files to a server as a stored design
  (`cmd/agni/designs.go`).
- `agni --remote` sends `query`, `check`, `trace` and `review` to a server. It sends a manifest of the
  design's files with their hashes, and then the contents the server reports missing (`BlobsMissing`
  and `UploadBlobs` in `protos/agni/v1/webapi/snapshot.proto`).
- Replicas that share a store take turns through leases in it (`internal/records/lease.go`). A lease
  is one record naming its holder and the time it runs out.
- The browser engine answers the same Connect paths as the server
  ([the same contract in the browser](../web-services/#the-same-contract-in-the-browser),
  `internal/wasmengine/CLAUDE.md`). A design over `--wasm-max-bytes` (128 MB) goes to the server
  engine.
- `CreateReport` runs the check on the server (`service/designreport.go`). It hashes the stored
  design before and after the run, and refuses the report when the hash moved.
- The viewer recovers from a snapshot that a host lost or found stale. It reads the
  `SnapshotUnavailable` detail and ingests again (`web/src/snapshots.ts`).
- No agni rpc streams. Every rpc in `protos/agni/v1/webapi/` is unary.
- `GetBoardLayers`, `GetBoardKeys` and `GetBoardFeatures` answer Connect GETs marked immutable for a
  year (`internal/server/connect.go`). The server keeps those answers compressed, up to 256 MiB
  (`immutableCacheBytes` in `internal/server/immutablecache.go`). The same file gives Jetson's layers
  as 7.6 MB before compression.
- goapplib v0.8.3 ships the `buildid` package and `goapplib.StampBuild`, which sets `X-Build-Id` on
  every Connect answer (`buildstamp.go`). tsappkit's `BuildWatch` records each answer's build and
  reports when a page has seen two. agni PR 2167 bumps agni to that release.

## Constraints

A node is a server from the engine's point of view. It runs the same `service` package over its own
mounts, so most constraints hold unchanged. This section takes each constraint in turn.

**C7** says large-file parsing runs server-side. The node is that server, so a node's work keeps to
C7. The fallback to the browser engine bends C7 in the same way mission 2161 does, and this mission
adds no new conflict.

**C13** says service implementations are transport-neutral. Forwarding is a transport. The team
server's forwarding handler sits beside `internal/server`, and the node serves its calls through its
own Connect handlers. Nothing in `service/` learns that a call crossed a tunnel.

**C22**, as amended by issue 1061, says a question names a snapshot and only an ingest names files. A
node's ingest reads its own mount. Its registration names the design's files by path and hash, in the
manifest shape of an upload. A snapshot lives on the node that made it, and the team server
passes its name through without reading it.

**C23** says a report is a resource, `designs/{d}/reports/{r}`. A node's report is still created on
the team server. The node computes the results, and `CreateReport` accepts them through mission
2161's ticket 4, which checks the design hash and the pack hashes.

**C25** says a run's `RunConfig` comes from the resolved overlay alone. The node runs the same
`Overlay.Provenance`, so its report has one writer. The team server cannot prove that, as with a
browser's report in mission 2161. The report says where it ran and which build ran it, and a reader
weighs it.

**C32** says one design resolves the same way on every surface. A node that read Alice's folder on
every save would break it. `designs/{d}` would name one set of files on her laptop and another in the
bucket. So a node serves only what Alice pushed, and each push is a revision named by its files'
hashes. The node's copy and the stored copy differ only while a push uploads. "Copies that differ"
below says what the page shows for that time. A node-only design has no stored copy, so it has nothing
to differ from.

## The transport

A node sits behind a home router or a company firewall. The team server cannot dial it. So the node
dials out and holds a connection open, and the team server sends calls back down that connection.
Two designs fit.

In the first, the relay carries the calls. The node joins the design's massrelay room. The team
server joins the same room in process, as the rooms bridge does today. A Connect request becomes one
or more room messages addressed to the node, and the answer comes back the same way. massrelay
issue 86 builds the `http.RoundTripper` and the peer-side handler, and goapplib issue 283 builds the
registry and the forwarding handler on top.

In the second, the node holds a reverse HTTP tunnel. The node dials a WebSocket to the team server
and treats it as a byte stream. The node runs an HTTP/2 server over that stream, with
`http2.Server.ServeConn` from `golang.org/x/net/http2`. The team server runs an HTTP/2 client over
the same stream, with `http2.Transport.NewClientConn`, and hands it to an `httputil.ReverseProxy`.
agni already depends on `golang.org/x/net` (`go.mod`). A yamux-style multiplexer would also work.
It would add a dependency, and each of its streams would still need an HTTP/1.1 exchange on top.
HTTP/2 already gives streams, headers, cancellation and flow control.

### Comparison

| | Calls in relay frames | Reverse HTTP/2 tunnel |
|---|---|---|
| Streaming answers | No agni rpc streams today. massrelay 86 lists server streams as a second step. | HTTP/2 carries a stream as it carries a unary call. |
| Large answers | Each relay message is capped at 1 MB. The payload travels base64 inside a JSON envelope, so a message carries less than that. A large answer is split into chunks. | No cap. The body streams through the proxy under HTTP/2 flow control. |
| Rate | A relay client may send 30 messages a second. A message over the limit is dropped and answered with `RATE_LIMITED`. A cold open sends many calls at once, and each large answer takes several messages. | No per-message limit. The team server's own request limits apply. |
| Immutable answer cache | `Cache-Control` and `X-Build-Id` reach the page only if the frame protocol carries response headers. massrelay 86 has to add them. | Headers pass through unchanged, so the browser keeps immutable answers as it does today. |
| Latency | Each call is encoded to JSON, base64'd, chunked, and decoded on the far side. | One extra hop with binary framing. |
| Auth | A relay token with a `rooms` claim. agni signs relay tokens with a key per process, so a token minted on one replica fails on another. | The tunnel's WebSocket upgrade carries the node's bearer token, which `agni login` already keeps. The team server checks it as it checks a `--remote` call. |
| Team server memory | A receiver's relay queue holds 64 events. At the 1 MB cap that bounds one slow receiver at 64 MB, before the 100 MiB target counts anything else. | The proxy holds what the flow-control windows allow per stream. The team server sets those windows. |
| New code | massrelay gets the RoundTripper, the peer handler, chunking, request ids, cancellation and timeouts. goapplib gets the registry and forwarding. agni gets the wiring. | goapplib gets the tunnel, which dials, serves and offers a RoundTripper, beside 283's registry and forwarding. agni gets the wiring. massrelay gets nothing. |

The relay's limits are fixed. `web/server/api.go` in massrelay v0.3.10 builds every WebSocket stream
with `DefaultStreamConfig()`, which sets 30 messages a second and 1 MB a message, and `RelayApp`
exposes no field to change them. The numbers come from massrelay's `README.md` and
`web/server/stream.go`. The relay's design fits small messages to many peers, such as a tab's
selection or an agent's tool call. A node's answers go to few receivers and carry large bodies.

The comparison has no measured latency. Measure it this way. Forward Jetson's `GetBoardLayers` and a
`CheckDesign` through a prototype of each transport on one machine. Record the wall time from the
page's request to the last byte, and the team server's peak RSS from `--diagnostics`. Repeat over a
throttled link, as `make exercise-board-slowlink` does.

### Recommendation

The doc recommends the reverse HTTP/2 tunnel for calls, and the relay for events. Calls are large,
bursty and cacheable, and HTTP/2 already carries them with headers, cancellation and flow control.
Events are small and go to every tab on a design, and a massrelay room already delivers them.

So the node uses both. It holds one tunnel per design for the team server's calls. It reports a push
with an ordinary Connect call to the team server, and the team server posts the change to the
design's room. massrelay issue 86 closes unbuilt. goapplib issue 283 takes the tunnel as its
transport.

**The choice is the user's.** The relay design keeps one transport for everything, and it reuses
mcpkit's rooms bridge. It needs massrelay to lift the 1 MB and 30-a-second limits, or to make them
configurable, before a board's layers can cross it.

## Signing in, and what a node may serve

Alice runs `agni login` against the team server first. The CLI keeps the minted token
(`cmd/agni/login.go`). Her node sends that token on each of its calls and on the tunnel's upgrade.
The team server checks it as it checks a `--remote` call. A token that expires ends the tunnel, and
the node dials again with a fresh one.

A node serves only designs its user may write. agni has no rule for that today. `service/access.go`
guards reads by private source, and nothing in `service/designservice.go` asks who may write a stored
design. This mission needs one. The doc proposes that registration call one new check,
`MayServe(caller, design)`, in the design service. What it checks is an open question below.

A page reaches only the design it asked for, never another file in the node's folder. Four rules hold
that.

1. The team server forwards only calls about the design. It picks the node from the registry by the
   design's routing key, and it checks that the caller may read that design, as `AccessGuard` does
   today.
2. The team server forwards an allow-list of procedures. The list holds `SnapshotService.Ingest` for
   the design's own name and the snapshot-scoped analysis calls. It leaves out `WorkspaceService`,
   which lists folders, the upload calls, and every write.
3. The node builds one service set per served design, over a mount table that holds only that
   design's folder. A `mounts.URI` that names a path outside its mount fails to parse (C22), so a
   forwarded call cannot read past the folder.
4. Snapshots live on the resolver that made them (`service/CLAUDE.md`). With one resolver per design,
   a page that guesses another design's snapshot name finds nothing.

oneauth already has what sign-in needs. It has device flow, refresh-token rotation, and RFC 8707
resource indicators (`CAPABILITIES.md` in oneauth v0.3.28). The doc assumes nothing beyond those. Two
checks belong to ticket 3. One is how long a token from `agni login` lasts. The other is whether a
node that runs for days should hold a refresh token.

## Registration and presence

Alice's node starts. It reads the designs in her folder. It calls the team server once to register
them, and for each design it sends three things.

- The stored design's name, `designs/{d}`.
- A manifest of the design's files, as paths and hashes, in the shape `Ingest` already takes.
- The node's build id, from `buildid.ID()`.

The team server checks `MayServe`, compares the manifest with the stored design's files, and answers
each design's routing key and whether the copies match. The node then dials one tunnel per design. It
sends the routing key as `X-Agni-Design` on the upgrade, so the ingress puts the tunnel on the replica
that gets the design's page calls.

The registry lives in the store, in the shape of `internal/records/lease.go`. Each design has a lease
naming the node, its user, its build id, the replica holding its tunnel, and a time it runs out. The
node renews it through the tunnel. Every replica reads it, so every replica can say who serves a
design. A replica that gets a call for a design whose tunnel is on another replica answers
`UNAVAILABLE` with a detail naming the node. The mission keeps relaying between team servers out of
scope.

One node serves a design at a time. A second node that registers a held design is refused, and the
refusal names the node holding it and when its lease runs out. A node that crashed frees its lease
once the time runs out, as a poll lease does today.

Two placement problems need tickets.

- A consistent hash moves some keys when a replica joins or leaves. A tunnel already open remains on
  its replica, while new page calls go to another. The node should redial when its lease renewal says
  its replica no longer matches.
- A browser cannot set a header on a WebSocket. So a page's relay socket arrives with no
  `X-Agni-Design`, and the ingress hashes all of them alike. Its token was minted on the design's
  replica, under that replica's key. With more than one replica, the page's room socket and the
  design's tunnel can land on different pods. The doc proposes that the page send the routing key as
  a query parameter on the relay URL, and that the chart hash on the header or that parameter. The
  relay's signing key then has to be shared by all replicas, through the store.

## Change events

Alice exports a new netlist pair from her EDA tool and runs `agni designs push`. Her node reads the
pushed files, ingests them and computes a new manifest. Her node serves the new revision at once.

The node calls the team server with the design's name and the new manifest. The team server records
the revision and posts a change event to the design's room. Bob's tab receives it. Its snapshot is now
stale, so its next call answers `FAILED_PRECONDITION` with a `SnapshotUnavailable` detail.
`web/src/snapshots.ts` ingests again and the viewer redraws. The node then uploads the files the
bucket lacks, through `BlobsMissing` and `UploadBlobs`, in the background.

A push is a step Alice takes, and saving in her EDA tool pushes nothing. An EDA tool writes a pair
such as `.edn` and `.eds` one file at a time. A folder watcher could read a new netlist against an
old schematic, and C21 makes the netlist the source of truth, so findings would land in the wrong
places. agni has met pairs from different saves before
([agni issue 2099](https://github.com/panyam/agni/issues/2099),
[agni issue 2103](https://github.com/panyam/agni/issues/2103)). A watcher is later work. It would wait
for every file to settle and check the pair before it pushes.

Measure the redraw time this way. Step 4 of `make exercise-nodes` changes one value in the node's
copy, pushes it, and times the gap between the push and the tab's next drawn frame. The mission's
target is two seconds.

## Fallback order

Bob's page needs an answer, and it tries three engines in order.

1. Alice's node, when the registry names one.
2. The browser engine over Alice's last push, when the design is under `--wasm-max-bytes`.
3. A refusal that says why. Examples are "no node serves this design and it is too large for the
   browser", or "this design is node-only and no node serves it".

When Alice leaves, the team server answers Bob's next call `UNAVAILABLE` with a detail saying the node
left. The page shows that, switches to the browser engine, and ingests again. Today a page picks its
engine once, as it loads. Switching mid-session is new web work, ticket 6 of the mission.

### Copies that differ

Alice pushes at 10:00 over a slow link, and the upload takes four minutes. Her node serves the new
revision at once. Until the upload finishes, the bucket holds only the revision before it. Bob's page
shows that the newest revision is still uploading. If Alice leaves before the upload ends, Bob's page
falls back to the last revision the bucket holds whole, and it says which one.

Reports follow the revisions. A report on a node's revision attaches to that revision. The team server
saves it once the revision's hash matches the manifest the node registered.

A design can be node-only. Its files never reach the bucket, and the team server keeps only its
records: the revisions' manifests, reports, reviews and notes. With no node serving it, a page
refuses and says why. A team that keeps board files off a shared server uses this. Mission ticket 9
builds it.

## The team server's engine work

A team server in this mission runs no engine. Four things it does today need one.

| Work | Where it reads the engine today | Where it goes |
|---|---|---|
| Diffs | `DiffService`, which reads two snapshots | The browser engine over two stored copies. The node, when one side is its working copy. |
| Reports from the UI | `CreateReport` in `service/designreport.go` runs the check | The node when its copy matches. Otherwise the browser, through mission 2161's ticket 5. Otherwise a refusal. |
| MCP agents | `/mcp`, whose tools call the services in process (`internal/mcpserver`) | A Connect client over the forwarding handler, for a design a node serves. A refusal that names the missing engine otherwise. |
| GitHub webhook syncs | `SourceChanged` in `service/sourcechange.go` | The team server keeps it. It moves artifacts and, as far as that file shows, parses nothing. The team server runs with `--warm-seeds` off, so no request builds a seed. |

The team server also keeps no immutable cache for forwarded answers. Today's cache holds up to
256 MiB, more than the mission's 100 MiB target. The browser still keeps each immutable answer
through its `Cache-Control` header, and the node keeps its own cache.

The mission keeps the 100 MiB target until ticket 2 measures it. Measure an idle team server first, with
`--diagnostics`, a store and a bucket, and no node. Then add one node and one Jetson viewer, and then
five viewers. Record the peak at each step. The difference between steps gives the cost of forwarding.

## Version skew

Carol's node runs an older release. agni stamps `X-Build-Id` on every answer through
`goapplib.StampBuild`, once PR 2167 bumps goapplib. The tunnel passes the header through. tsappkit's
`BuildWatch` records it, and the viewer warns when one page has seen two builds.

A page that falls back sees two builds by design, the node's and the team server's browser engine.
The warning names which engine gave which answer, so Bob can tell a fallback from a mixed deploy.

A report records the build id that computed it, as mission 2161's ticket 3 adds. The node registers
its build id, so the team server can show it in the design list before any answer arrives.

## Order of work, by repo

1. goapplib, `buildid` and `StampBuild`. Shipped in v0.8.3
   ([goapplib issue 282](https://github.com/panyam/goapplib/issues/282)). agni PR 2167 bumps to it.
2. goapplib, the registry, presence and forwarding by key
   ([goapplib issue 283](https://github.com/panyam/goapplib/issues/283)). If the user picks the
   tunnel, 283 also takes the tunnel. The page routing key moves to goapplib and tsappkit with it, as
   [agni issue 2152](https://github.com/panyam/agni/issues/2152) holds.
3. massrelay, [issue 86](https://github.com/panyam/massrelay/issues/86). It closes unbuilt under the
   tunnel. Under the relay it comes before 283, and it also needs configurable message limits.
4. oneauth. Nothing found to add. Ticket 3 checks token lifetime.
5. tsappkit. `BuildWatch` shipped with goapplib 282. The routing key's interceptor moves with 2152.
6. agni, in the mission's ticket order. `make exercise-nodes` first, then node mode and registration,
   forwarding, change events, fallback, build ids, the engine work, and node-only designs.
   The page's relay routing and the shared relay key go in with registration.

Each library tags a release before agni bumps to it.

## Open questions

1. Which transport, the tunnel or relay frames? The doc recommends the tunnel.
2. Who may write a design? agni has no rule today. Three options are the person who created it, a
   list of writers on the design, or anyone whose connections can read all of its private sources.
3. Should the team server forward MCP agent calls to a node, or refuse them and leave agents to a
   local server?
4. Is the 100 MiB peak the right target, once ticket 2 measures an idle team server?

Two earlier questions are settled by making a push the step that shares a change. A node's working copy
needs no name of its own, since a node serves only pushed revisions. A node's copy reaches the bucket
on each push, and a node-only design never sends it.
