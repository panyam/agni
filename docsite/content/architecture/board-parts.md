---
title: "A board as parts"
description: "How a server lists a board's parts in a catalog and serves each one by the hash of its bytes, so it never holds the whole board to answer a viewer."
---

A server opens a 134 MB pour board. Today it parses the whole file, keeps all of it in the design
cache, packs every layer and keeps those chunks too. A viewer then asks for one layer at a time.
Each of those copies holds the whole board, and the viewer only ever asks for pieces of it (agni
issue 2196).

This page describes the board as parts. A part is one message's bytes, such as one layer's packed
geometry, and its hash is the SHA-256 of those bytes. A server writes a board's parts once, lists them
in a small catalog, and sends each part from its store when a client asks for it by hash.

The first step ships the catalog and the fetch. The parts hold exactly what `GetBoardLayers`,
`GetBoardKeys` and `GetBoardFeatures` answer, so a client can move to them with no change in what it
draws. The server still builds them from the board it holds, and keeps them in memory. Agni issue
2237 writes them to a folder or a bucket and drops the board, and agni issue 2238 brings them to the
browser engine and the language clients.

## The catalog

`DesignViewService.GetBoardParts` names a snapshot and answers a `BoardPartCatalog`. It holds:

- `geometry_key` and `keys_key`, the same keys `GetBoardCatalog` answers. Either catalog's keys open
  `GetBoardLayers`, `GetBoardKeys` and `GetBoardFeatures`.
- The board's rows, so a Layers panel draws before any part arrives.
- One `BoardLayerParts` per chunk, naming its `geometry`, `keys` and `features` parts and its
  `PayloadStats`. A chunk that draws nothing has no geometry part, and a layer with no copper has no
  features part.
- The `stack` and `stack_keys` parts, when the board file states a stack.
- The `outline` and `footprints` parts, and `units_per_mm`.

Each part is named by a `PartRef`. It carries the part's hash, `sha256:` and the SHA-256 of its
bytes in hex, the size in bytes, a media type naming the message the bytes decode as, and the
content encodings the store keeps a copy in. A `PartRef` has the fields, numbers and values of
goapplib's `BlobRef`, which `TestAPartRefIsShapedAsGoapplibsBlobRef` holds, so tsappkit's
`fetchBlob` takes one as it is. agni keeps its own copy so its five language clients need no
goapplib protos. A `PartRef` says nothing about where the part lives. A server, a replica behind a router and the browser engine each resolve
a key their own way, and a URL in the catalog would tie the catalog to one host.

"Part" here means a piece of a board's read. The `footprints` part lists placed parts in the
component sense, as `GetBoardFeatures` does when asked for parts.

| Part | Decodes as | Same bytes as |
|---|---|---|
| a layer's `geometry` | `agni.v1.geom.PackedSheet`, no `key_columns` | one chunk of `GetBoardLayers` |
| a layer's `keys` | `agni.v1.webapi.LayerKeys` | one entry of `GetBoardKeys` |
| a layer's `features` | `agni.v1.webapi.BoardFeatureSet` | `GetBoardFeatures` for that layer |
| `stack` | `agni.v1.geom.BoardStackView` | `GetBoardLayers`' `stack_data` |
| `stack_keys` | `agni.v1.geom.BoardStackKeys` | `GetBoardKeys`' `stack_keys` |
| `outline` | `agni.v1.webapi.BoardOutline` | `GetBoardFeatures`' `outline` |
| `footprints` | `agni.v1.webapi.BoardFootprints` | `GetBoardFeatures`' `parts` |

`TestBoardPartsHoldWhatTheBoardRpcsAnswer` holds each row of that table on the Jetson cut.

## The fetch

A client fetches a part with `GET /parts/{hash}`, outside Connect. A Connect answer is one message, so
the server would marshal the whole part into memory to send it. A plain HTTP answer streams from the
store through a fixed buffer, and later sends a file with sendfile or redirects to a bucket.

- The answer is the part's bytes, `application/octet-stream`, with its `Content-Length`.
- Its ETag is the hash, and it is `private, max-age=31536000, immutable`. A request naming the ETag
  in `If-None-Match` answers 304.
- A hash that is not `sha256:` and 64 lowercase hex digits answers 400. `HEAD` answers the headers alone.
- A client may check the bytes it fetched against the hash.

A host opens only a key its catalog handed out, as it opens only a `geometry_key` its catalog handed
out. After a restart or an eviction it answers 404, and the client asks `GetBoardParts` again. A part
the store dropped is built again from the snapshot that listed it, so a store may drop any part at
any time.

## Access

A key reaches the fetch with no snapshot, as a `geometry_key` reaches `GetBoardLayers`. With `--auth`
the fetch sits behind the same sign-in as every rpc, but any signed-in caller who holds a key opens
its part, whoever's design it came from. A key that leaks into a log would then open the part. Agni
issue 2237 adds a token that `GetBoardParts` mints per caller, in a response header rather than in
the catalog, and the fetch checks it. The token stays out of the catalog's body, since a cached
catalog is shared across callers.

## The store

The service reads and writes parts through the `PartStore` port, `Put` and `Open`, since the service
package does no file I/O (C13). `Open` answers a reader and a length, so a store backed by a file
or a bucket never loads a part to serve it. A `DesignViewService` keeps its parts in a
`MemoryPartStore` of 256 MB unless its host hands it one with `WithParts`.

The port has the shape of goapplib's `blobs.Store`. panyam/goapplib#297 adds serving a blob over
HTTP without holding it, precompressed copies, and the access hook. Agni then swaps its `PartRef` for
goapplib's `BlobRef` and its handler for goapplib's.

## Measuring the switch

A server takes `--board-parts` to answer `GetBoardLayers`, `GetBoardKeys` and `GetBoardFeatures`
from the board's parts rather than from the packed board the cache keeps.
`TestTheBoardRpcsAnswerTheSameFromParts` holds the two paths to the same answers. So a run with the
flag and a run without measure the same build, and only the server's path differs.

- `make measure-board-parts RUNS=3` opens the full pour board in a browser on a fresh server per
  mode, alternating off and on. It reports medians of the first draw, the board's bytes and requests
  before it, the page's JS heap after the draw and with every layer shown, how many board requests a
  reload takes from the browser's cache, and each server's peak, live heap, CPU time, cache bytes
  and part store bytes.
- `agni trial --profile --board-parts` runs the profile's server with the flag, and its cache table
  gains a `board parts` line with the bytes the part store holds.
- `--diagnostics` interval lines carry `parts_held_bytes` beside `cache_held_bytes`, and `cpu_ns`,
  the CPU the process used over the interval.

Until agni issue 2237 drops the packed board, the parts are a second copy, so the flag shows the
cost of the parts on top of today's memory.
