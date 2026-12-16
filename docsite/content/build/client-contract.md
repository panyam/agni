---
title: "Writing an agni client"
description: "What a client in any language does against a shared agni serve: connect, check the server, ask about a snapshot, read errors, and prove it with the wire fixtures."
---
A team points a tool in another language at a shared `agni serve`. Code generated from
`protos/agni/v1` gives it every message and rpc. This page says what the thin layer above that code
does, so every client behaves alike (agni issues 1625 and 1633).
[Wire compatibility](../compatibility/) says what a client can rely on across releases.

## Connecting

`agni serve` answers Connect, gRPC and gRPC-Web on one port. TypeScript uses Connect, over
HTTP/1.1 or HTTP/2, as the viewer does. Rust, Java and C++ use gRPC over HTTP/2. A language with no
library posts protojson to `/<service>/<method>` with `Content-Type: application/json`.

A shared server asks who is calling (agni issue 1627). The client sends a bearer token in the
`Authorization` header or gRPC metadata. A server started with `--auth tokens` lists `auth` among
its features and refuses a call without a good token as `unauthenticated`. `agni token create` makes
each token.

## Checking the server first

A client calls `ServerService.GetServerInfo` before anything else.

- It refuses a server whose `api` is not `agni.v1`, and says so plainly.
- It tests each feature it needs by name, such as `grpc`, and never compares versions.
- A page it renders names the server by its `brand`, or says agni when `brand` is empty (agni
  issue 1988).

## Asking about a design

A client asks its questions about a snapshot. The server ingests a design once and holds it under
that name.

1. `SnapshotService.Ingest` with the design's `mount://` URI returns the snapshot. A client may name
   it itself with `snapshot_id`, and the same ingest again returns the same snapshot.
2. Every analysis rpc then names it: `GetDesign`, `CheckDesign`, `RunQuery` and the rest.
3. `DeleteSnapshot` when done.

The client keeps nothing else.

- With `snapshot_recovery`, the server ingests an evicted snapshot again when a question names it.
  With `snapshot_store`, it does so after a restart too.
- A snapshot whose files changed is refused as stale (`failed_precondition`). One ingested with
  `refresh` is read again, and the `Agni-Snapshot-Refreshed` header names the tiers that changed.

Behind a router, a server can run as several replicas (agni issue 1827). The snapshot's
`routing_key` names its design to the router. The client sends it unchanged in the `X-Agni-Design`
header of every later request. The first ingest has no key yet, so a client ingests twice.

{{ includeFile "figures/build-client-contract-routed-ingest.svg" }}

`Design.routing_key` from `GetDesign` and `ListDesigns` is the same key for a stored design. A
single server ignores the header. `agni --remote` follows this sequence, and so does each client
(agni issue 2151). Python's `Client.ingest` over `ConnectTransport` keeps each snapshot's key.
`ingest` in Java and Rust and `Ingest` in C++ return a client routed by the key. `forDesign`
(`for_design`, `ForDesign`) routes a client by a stored design's key.

## Reading errors

A failed rpc carries a code and a list of details, the same over Connect and gRPC. A client turns
the code into its language's error and keeps the details, since they say what to do.

| Detail | Comes with | What it says |
| --- | --- | --- |
| `agni.v1.webapi.TextPosition` | `invalid_argument` from a query or a rule | Where parsing stopped, as a byte `offset` and a 1-based `line` and `column`. |
| `agni.v1.webapi.SnapshotUnavailable` | `not_found` or `failed_precondition` | Which snapshot, whether it is missing or stale, and the tiers that changed. |
| `agni.v1.webapi.BlobsMissing` | `failed_precondition` from an ingest of uploaded files | Which file contents to upload before ingesting again. |
| `agni.v1.webapi.PartsUnprepared` | `failed_precondition` from a `--role serve` host | Which snapshot nobody prepared, and which parts it lacked. A host listing `prepare_on_demand` takes `SnapshotService.PrepareSnapshot` for it. |

## Proving it with the wire fixtures

`clients/wirefixtures/fixtures.json` holds calls recorded from a server on the Jetson cut, each a
service, method, request, and response or error.

1. A client's tests start `agni serve --mount probe=examples/cross-probe-project`.
2. They start a second server with the same mount and `--role serve --store file://<dir>
   --answers-store file://<dir>`, over folders of its own. No ingest role fills them, so it prepares
   nothing.
3. They replay every call in order and compare each answer with the recording. A fixture with
   `"role": "serve"` goes to the second server, and the rest go to the first.
4. They skip the fields a fixture lists under `ignore`, each named by its proto field name and dotted
   through singular messages, and an error's message, which is prose.

The second server takes an ingest of the cut and then refuses `GetSummary` with
`failed_precondition` and a `PartsUnprepared` detail, so every client reads that detail as the
server sends it (agni issue 2631).

The gate replays them over Connect's JSON and over gRPC (`TestWireFixtures`), so the file always
matches the server. `make wire-fixtures` records them again after an intended change.

| Client | Replays the fixtures |
| --- | --- |
| Rust, `clients/rust` | in `tests/wire_fixtures.rs` over tonic, reading protojson with pbjson and error details from the `grpc-status-details-bin` trailer |
| Java, `clients/java` | in `WireFixturesTest`, against a real `agni serve` |
| C++, `clients/cpp` | in CI on every pull request. It generates code at build time, so `make proto-check` has nothing committed to compare. |

## The exercise

`make exercise-clients` runs each language's example from `clients/examples/<language>/run` against
one server. Each prints one line of JSON, and the exercise compares it with the CLI's answers on the
same design:

```
{"version":"v0.7.0","api":"agni.v1","features":["grpc","snapshot_recovery","snapshot_store"],"components":19,"nets":17,"sheets":4,"findings":19,"query_rows":4,"board_layers":37,"board_parts":19,"board_tracks":397}
```

The fields come from `GetServerInfo`, `GetDesign`, `CheckDesign` with every rule, the query
`component.class(?c, "resistor") => ?c`, and `GetBoardGeometry` read 16 KB a page so every example
pages ([Drawing a board from agni](../board-geometry/)). `clients/examples/go` is the reference.

## The clients

`clients/java` generates its messages and stubs with buf's pinned protocolbuffers/java and
grpc/java plugins and calls over gRPC. Each client's README shows a call.
