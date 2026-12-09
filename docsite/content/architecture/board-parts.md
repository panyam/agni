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

The parts hold exactly what `GetBoardLayers`, `GetBoardKeys` and `GetBoardFeatures` answer, so a
client can move to them with no change in what it draws. `agni serve` writes them to a folder once,
then drops the packed board from its cache and answers every board rpc from the parts (agni issue
2237). The server still reads the whole board to write them. Agni issue 2246 packs it a layer at a
time, and agni issue 2238 brings the parts to the browser engine and the language clients.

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

A client fetches a part with `GET /parts/{hash}?t={token}`, outside Connect. A Connect answer is one
message, so the server would marshal the whole part into memory to send it. The server serves
`/parts/` with goapplib's `blobs.Handler` over its part store, so a part in a folder goes out as a
file and the server never holds it.

- The answer is the part's bytes, `application/x-protobuf`, with its `Content-Length`. A file
  answers a `Range` request.
- A part over 1 KiB has a brotli copy, and its `PartRef` lists `br`. A request that accepts brotli
  gets the copy with `Content-Encoding: br`. The server writes the copies, four at a time, before
  the catalog answers. The full pour board's 49 MB of parts take 6.2 MB as copies, in about a
  quarter of a second.
- Its ETag is the hash, and it is `private, max-age=31536000, immutable`. A request naming the ETag
  in `If-None-Match` answers 304.
- A hash that is not `sha256:` and 64 lowercase hex digits answers 400, and a hash the store lacks
  answers 404. `HEAD` answers the headers alone.
- tsappkit's `fetchBlob` checks the bytes it fetched against the hash and the size.

The viewer reads a board this way when its address carries `?parts=1` and the page talks to a
server. Without it, the viewer asks the board rpcs, and the server answers them from the same parts.

## Access

`GetBoardParts` answers a token for each part in `tokens`, by hash, beside the catalog rather than
in it, so the catalog stays the same bytes for every caller. A token is goapplib's `blobs.MintToken`,
an HMAC over the hash and an expiry, and the fetch checks it with `blobs.AllowToken`. A fetch with
no token, an expired one or another part's answers 403, and the client asks `GetBoardParts` again. A
hash that leaks into a log opens nothing on its own.

The key comes from `--diagnostics-key-file` (agni issue 2247). Replicas given one file sign tokens
alike, so a catalog from one replica opens parts on another. Without the file each process draws its
own key, and a restart sends every client back for fresh tokens.
A token lives between six and twelve hours: its expiry is rounded to six hours, so one window's
tokens are the same bytes, a part's URL stays the same, and a reload reads the part from the
browser's cache. With `--auth` the fetch also sits behind the sign-in every rpc does.

## The store

The service keeps parts in a `PartStore`, which is goapplib's `blobs.Store`. The service package
does no file I/O (C13), so the host opens the store and hands it in with `WithParts`. A
`DesignViewService` with none keeps its parts in a goapplib `blobs.Memory`, which holds every part until
a sweep removes it and passes goapplib's store contract.

`agni serve` opens the store with `storeurl.OpenParts`, from `--answers-store`:

| `--answers-store` | Where the parts go |
|---|---|
| `file:///srv/agni/answers` | `/srv/agni/answers/parts`, kept across restarts |
| `s3://`, `gs://` or `azblob://` | the bucket's `<prefix>/parts`, behind a copy in a temp folder |
| empty | a temp folder this process removes when it stops |

The catalog goes in the design cache's persistent tier, beside the packed board. A server that
restarts over the same store restores the catalog and sends its parts without packing the board. A
restored catalog may name a part the store lost, as when the store was a temp folder. `GetBoardParts`
builds any such part again from the board before it hands the catalog out, and a board rpc that
reads a lost part does the same.

A built catalog drops the board's packed entries from the cache, since every board rpc then reads
the parts. `GetBoardCatalog` answers from the parts catalog too, which holds its keys, rows and
stats. The persistent tier keeps the packed entries, so a client that asks for the packed board after
all restores it rather than packing again.

## Measuring the switch

`--board-parts` is on by default. `--board-parts=false` keeps the packed board in the cache and
answers the board rpcs from it, as before parts. `TestTheBoardRpcsAnswerTheSameFromParts` holds the
two paths to the same answers, so a run with each measures the same build.

- `make measure-board-parts RUNS=3` opens the full pour board in a browser on a fresh server per
  mode, in turn: `off`, `on`, and `parts`, which is on with the page at `?parts=1`. It reports
  medians of the first draw, the board's bytes and requests before it, the page's JS heap after the
  draw and with every layer shown, how many board requests a reload takes from the browser's cache,
  each server's peak and live heap and CPU time, and what its design cache holds at the end.
- `agni trial --profile --board-parts=false` profiles the packed path, so a profile with it and one
  without compare the two.
- `--diagnostics` interval lines carry `cache_held_bytes`, `parts_held_bytes` and `cpu_ns`, the CPU
  the process used over the interval. `parts_held_bytes` counts a `blobs.Memory` alone, since a
  folder's parts are on disk.
