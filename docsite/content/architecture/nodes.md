---
title: "Nodes"
description: "A proposal for a local agni serve that answers for a design through a team server, and for a team server that only relays."
---

**This page is a proposal.** None of the node protocol is built yet. It is ticket 1 of the node
mission, [agni issue 2162](https://github.com/panyam/agni/issues/2162), tracked as
[agni issue 2168](https://github.com/panyam/agni/issues/2168). The transport choice waits on the
user's decision. When the mission ships, this page becomes the description of the node protocol.

A node is an `agni serve` on a person's own machine. It reads a design from their folder, does the
engine work, and connects out to a team server. The team server forwards viewers' calls to the node
and does no engine work itself. Mission 2161 covers the other half. There the team server stores the
design and each browser runs the engine over the stored copy.

## The scenario

Alice has a board in her git checkout. She starts `agni serve` in node mode on her laptop, pointed at
`https://agni.team`. Her node signs in as Alice, and the team server lists the design as served by
her node. Bob opens the design at `agni.team`. The team server forwards each of his calls to Alice's
node. Bob can't change the design. He runs checks and saves reports and reviews, and the team server
keeps each as a record.

{{ includeFile "figures/nodes-topology.svg" }}

Then the story goes on.

1. Alice exports a new netlist pair and runs `agni designs push`. Her node serves the new files at
   once, and Bob's tab redraws.
2. Alice closes her laptop. Bob's page says the node left, and it analyses her last push in his own
   browser, as mission 2161 does.
3. Carol runs a node on an older release. Each answer names its build, and Bob's viewer warns when
   one page shows answers from two builds.

The motivation is cost. A central server that parses every board needs a lot of RAM. A node puts the
engine on a machine that already holds the files.

## What exists today

| Piece | Where |
|---|---|
| `agni serve --viewer-rooms` embeds a massrelay relay at `/relay/`, one room per design. The room carries agents' calls to a tab and a tab's events to agents ([the live page](../viewer-control/)). | `internal/viewerrooms/rooms.go` |
| The relay signs tab tokens with a key of its own per process. | `rooms.go`, `New` |
| A routing key hashes the design's `DesignIdentity`. The page and `--remote` send it as `X-Agni-Design`, and the Helm ingress hashes on it. | `service/designkeys.go`, `web/src/routing.ts`, `cmd/agni/remote.go`, `deploy/helm/agni/templates/service.yaml` |
| `agni designs push <folder>` sends files to a server as a stored design. agni cannot edit a design itself. | `cmd/agni/designs.go` |
| `agni --remote` sends a manifest of paths and hashes, then the contents the server lacks. | `BlobsMissing`, `UploadBlobs` in `snapshot.proto` |
| Replicas take turns through leases, one record naming a holder and an expiry. | `internal/records/lease.go` |
| The browser engine answers the server's Connect paths ([the same contract in the browser](../web-services/#the-same-contract-in-the-browser)) for designs under `--wasm-max-bytes` (128 MB). | `internal/wasmengine/CLAUDE.md` |
| `CreateReport` runs the check, and refuses when the design's hash moved during the run. | `service/designreport.go` |
| The viewer ingests again on a `SnapshotUnavailable` detail. | `web/src/snapshots.ts` |
| Every rpc is unary. | `protos/agni/v1/webapi/` |
| Board layers, keys and features answer immutable GETs, cached compressed up to 256 MiB. Jetson's layers are 7.6 MB raw. | `internal/server/connect.go`, `immutablecache.go` |
| goapplib ships `buildid` and `StampBuild`, which sets `X-Build-Id`, and tsappkit ships `BuildWatch`. agni PR 2167 bumped goapplib, but agni installs neither yet. | goapplib `buildstamp.go` |

## Constraints

A node runs the same `service` package over its own mounts, so most constraints hold unchanged.

| Constraint | How a node keeps it |
|---|---|
| **C7**, large parsing runs server-side | The node is that server. The browser fallback bends C7 as mission 2161 does, and adds no new conflict. |
| **C13**, services are transport-neutral | Forwarding sits beside `internal/server`, and nothing in `service/` learns that a call crossed a tunnel. |
| **C22**, a question names a snapshot and only an ingest names files (issue 1061) | The node ingests its own mount, and registration names files by path and hash. The team server passes snapshot names through unread. |
| **C23**, a report is `designs/{d}/reports/{r}` | The team server creates it from the node's results, through mission 2161 ticket 4, which checks the design and pack hashes. |
| **C25**, `RunConfig` comes from the resolved overlay alone | The node runs the same `Overlay.Provenance`. The team server cannot prove that. The report names where it ran and which build ran it. |
| **C32**, one design resolves the same way on every surface | A node serves only what Alice pushed, and each push is a revision named by its files' hashes. Reading her folder on every save would make `designs/{d}` name two sets of files. |

## The transport

The team server cannot dial a node behind a router or firewall. So the node dials out and holds a
connection open, and calls come back down it. Two designs fit.

- **Calls in relay frames.** The node and the team server join the design's massrelay room, and a
  Connect request becomes room messages addressed to the node (massrelay issue 86, goapplib issue 283).
- **A reverse HTTP/2 tunnel.** The node dials a WebSocket and runs `http2.Server.ServeConn` over it.
  The team server runs `http2.Transport.NewClientConn` over the same stream behind an
  `httputil.ReverseProxy`. agni already depends on `golang.org/x/net`. A yamux-style multiplexer
  would add a dependency and still need HTTP/1.1 on each stream.

### Comparison

| | Calls in relay frames | Reverse HTTP/2 tunnel |
|---|---|---|
| Streaming answers | No agni rpc streams today. massrelay 86 lists server streams as a second step. | Carried like a unary call. |
| Large answers | 1 MB a message, less after base64 in a JSON envelope. A large answer goes in chunks. | No cap. The body streams under HTTP/2 flow control. |
| Rate | 30 messages a second per client, and the excess is dropped with `RATE_LIMITED`. A cold open bursts many calls, each large answer several messages. | No per-message limit. The team server's request limits apply. |
| Immutable answer cache | `Cache-Control` and `X-Build-Id` reach the page only if massrelay 86 adds response headers to frames. | Headers pass through, so the browser caches as today. |
| Latency | JSON encode, base64, chunk, decode. | One extra hop, binary framing. |
| Auth | A relay token with a `rooms` claim, signed with a key per process, so it fails on another replica. | The upgrade carries the bearer token `agni login` keeps, checked as for `--remote`. |
| Team server memory | 64 queued events per receiver. At 1 MB that is 64 MB for one slow receiver, against a 100 MiB target. | What the flow-control windows allow, and the team server sets them. |
| New code | massrelay gets the RoundTripper, peer handler, chunking, request ids, cancellation and timeouts. goapplib gets registry and forwarding. | goapplib gets the tunnel beside 283's registry and forwarding. massrelay gets nothing. |

massrelay v0.3.12, the version agni pins, fixes both limits in `DefaultStreamConfig()`
(`web/server/api.go`, `web/server/stream.go`), and `RelayApp` exposes no field to change them. The
relay suits small messages to many peers. A node's answers go to few receivers and carry large
bodies.

<details>
<summary>How to measure the latency the comparison lacks</summary>

Forward Jetson's `GetBoardLayers` and a `CheckDesign` through a prototype of each transport on one
machine. Record the wall time from the page's request to the last byte, and the team server's peak
RSS from `--diagnostics`. Repeat over a throttled link, as `make exercise-board-slowlink` does.

</details>

### Recommendation

The doc recommends the tunnel for calls and the relay for events. Calls are large, bursty and
cacheable. Events are small, go to every tab on a design, and a room already delivers them. The node
reports a push with an ordinary Connect call, and the team server posts the change to the room.
massrelay issue 86 then closes unbuilt, and goapplib issue 283 takes the tunnel.

**The choice is the user's.** The relay design keeps one transport and reuses mcpkit's rooms bridge.
Before a board's layers can cross it, massrelay has to lift or expose its limits.

## Signing in, and what a node may serve

The node sends the token `agni login` keeps (`cmd/agni/login.go`) on each call and on the tunnel's
upgrade. The team server checks it as it checks a `--remote` call. An expired token ends the tunnel,
and the node dials again with a fresh one.

A node serves only designs its user may write. agni has no such rule today. `service/access.go`
guards reads by private source, and `service/designservice.go` never asks who may write. The doc
proposes a `MayServe(caller, design)` check in the design service, called at registration.

{{ includeFile "figures/nodes-scope.svg" }}

The allow-list holds `SnapshotService.Ingest` for the design's own name and the snapshot-scoped
analysis calls. `AccessGuard` already makes the read check in rule 1. Rule 4 relies on
snapshots living on their resolver (`service/CLAUDE.md`), with one resolver per design.

oneauth already has device flow, refresh-token rotation and RFC 8707 resource indicators. Ticket 3
checks token lifetime, and whether a long-running node should hold a refresh token.

## Registration and presence

At start the node registers its designs in one call. Per design it sends the name `designs/{d}`, a
manifest of paths and hashes in the shape `Ingest` takes, and its build id from `buildid.ID()`. The
team server checks `MayServe`, compares the manifest with the stored files, and answers the routing
key and whether the copies match. The node dials each tunnel with that key as `X-Agni-Design`, so the
ingress puts the tunnel on the replica that gets the design's page calls.

The registry is a lease per design in the store, shaped like `internal/records/lease.go`. It names
the node, its user, its build id, the replica holding the tunnel, and an expiry. The node renews it
through the tunnel, and every replica reads it.

- A replica that gets a call for a tunnel on another replica answers `UNAVAILABLE` with a detail
  naming the node. Relaying between team servers is out of scope.
- One node serves a design at a time. A second node's registration is refused, and the refusal names
  the holder and its expiry.
- A crashed node frees its lease when the lease runs out, as a poll lease does today.

Two placement problems need tickets.

- A consistent hash moves some keys when a replica joins or leaves. An open tunnel remains on its
  replica while new page calls go elsewhere. The node should redial when its renewal says its replica
  no longer matches.
- A browser cannot set a header on a WebSocket, so a page's relay socket arrives with no
  `X-Agni-Design`. It can reach a different pod from the tunnel, with a token signed under another
  replica's key. The doc proposes the routing key as a relay URL query parameter, a chart that hashes
  on it, and one relay signing key shared through the store.

## Change events

{{ includeFile "figures/nodes-push.svg" }}

A push is a step Alice takes. An EDA tool writes a pair such as `.edn` and `.eds` one file at a time,
so a folder watcher could read a new netlist against an old schematic. C21 makes the netlist the
source of truth, and the findings would point at the wrong places
([agni issue 2099](https://github.com/panyam/agni/issues/2099),
[agni issue 2103](https://github.com/panyam/agni/issues/2103)). A later watcher would wait for every
file to settle and check the pair before it pushes. Step 4 of the planned `make exercise-nodes` times
the gap from a push to the tab's next drawn frame.

## Fallback order

{{ includeFile "figures/nodes-fallback.svg" }}

When Alice leaves, the team server answers Bob's next call `UNAVAILABLE` with a detail saying the
node left. The page shows that, switches to the browser engine, and ingests again. Today a page picks
its engine once, as it loads. Switching mid-session is new web work, ticket 6 of the mission.

### Copies that differ

The node's copy and the stored copy differ only while a push uploads, as the figure's lower half
shows. A report attaches to the revision it ran on.

A node-only design never sends its files to the bucket. The team server keeps only its records, such
as manifests, reports, reviews and notes, and a page with no node refuses and says why. A team that
keeps board files off a shared server uses this. Mission ticket 9 builds it.

## The team server's engine work

A team server in this mission runs no engine. Four things it does today need one.

| Work | Where it reads the engine today | Where it goes |
|---|---|---|
| Diffs | `DiffService` reads two snapshots | The browser over two stored copies, or the node when one side is its copy |
| Reports from the UI | `CreateReport` in `service/designreport.go` | The node when its copy matches, else the browser (mission 2161 ticket 5), else a refusal |
| MCP agents | `/mcp` tools call services in process (`internal/mcpserver`) | A Connect client over forwarding for a node's design, else a refusal naming the missing engine |
| GitHub webhook syncs | `SourceChanged` in `service/sourcechange.go` | Stays. It moves artifacts and parses nothing, and `--warm-seeds` is off |

The team server keeps no immutable cache for forwarded answers, since today's 256 MiB cache exceeds
the 100 MiB target. The browser and the node each keep their own.

<details>
<summary>How ticket 2 measures the 100 MiB target</summary>

The mission keeps the 100 MiB target until ticket 2 measures it. Measure an idle team server first,
with `--diagnostics`, a store and a bucket, and no node. Then add one node and one Jetson viewer, and
then five viewers. Record the peak at each step. The difference between steps gives the cost of
forwarding.

</details>

## Version skew

Under this proposal agni stamps `X-Build-Id` on every answer with `goapplib.StampBuild`. The tunnel
passes the header through, and tsappkit's `BuildWatch` warns when one page has seen two builds.
Neither is wired into agni yet.

A page that falls back sees two builds by design. The warning names which engine gave which answer,
so Bob can tell a fallback from a mixed deploy. A report records its build id (mission 2161 ticket 3),
and the design list shows the node's registered build before any answer arrives.

## Order of work, by repo

Each library tags a release before agni bumps to it.

| Repo | Work |
|---|---|
| goapplib | `buildid` and `StampBuild`, shipped in v0.8.3 ([goapplib 282](https://github.com/panyam/goapplib/issues/282)). agni PR 2167 bumped to it, and agni still has to install the interceptor. |
| goapplib | Registry, presence and forwarding by key ([goapplib 283](https://github.com/panyam/goapplib/issues/283)), and the tunnel if the user picks it. The page routing key moves to goapplib and tsappkit with it ([agni 2152](https://github.com/panyam/agni/issues/2152)). |
| massrelay | [Issue 86](https://github.com/panyam/massrelay/issues/86) closes unbuilt under the tunnel. Under the relay it comes before 283 and needs configurable limits. |
| oneauth | Nothing to add. Ticket 3 checks token lifetime. |
| tsappkit | `BuildWatch` shipped with goapplib 282. The routing key's interceptor moves with 2152. |
| agni | In ticket order. `make exercise-nodes`, node mode and registration with the page's relay routing and shared relay key, forwarding, change events, fallback, build ids, the engine work, node-only designs. |

## Open questions

1. Which transport, the tunnel or relay frames? The doc recommends the tunnel.
2. Who may write a design? agni has no rule today. Three options are the person who created it, a
   list of writers on the design, or anyone whose connections can read all of its private sources.
3. Should the team server forward MCP agent calls to a node, or refuse them and leave agents to a
   local server?
4. Is the 100 MiB peak the right target, once ticket 2 measures an idle team server?

A push shares a change, so a node's working copy needs no name of its own. It reaches the bucket on
each push, unless the design is node-only.
