---
title: "A design as parts"
description: "How a server turns a design's board layers and schematic sheets into parts when the design is written, lists them in catalogs and a manifest, and serves each part by the hash of its bytes."
---

A viewer opens a 134 MB pour board and asks for one layer. Without parts the server would parse,
cache and pack the whole board to answer it, and a 16-sheet schematic would copy 19.7 MiB of drawing
per sheet drawn (agni issues 2196 and 2240).

A part is one message's bytes, such as one layer's packed geometry or one sheet's packed drawing,
named by the SHA-256 of those bytes. A server writes a design's parts once, lists them in small
catalogs, and streams each part from its store by hash. The parts hold exactly what
`GetBoardLayers`, `GetBoardKeys`, `GetBoardFeatures` and `GetSheet` answer, so a client draws the
same thing either way.

{{ includeFile "figures/parts-overview.svg" }}

## Producers

A producer turns one kind of a design's data into parts (`partProducer` in `service/partset.go`).

| Producer | Reads | Makes | Variants |
|---|---|---|---|
| `board` | the board and the netlist its keys join | each layer's geometry, keys, features and copper, the stack, outline, footprints, net index, drills and placements | one |
| `sheets` | the schematic drawing and its netlist | one packed drawing per sheet, and the sheet index | one per layout and symbol source |
| `boardclasses` | the board's stack parts and the server's corpus | the class layer | one |

- A producer hands each part on as it makes it and keeps only its ref (agni issue 2246).
- The board, and an EDIF schematic, are still parsed whole, so the parse sets the memory floor
  (agni issue 2253 streams EDIF).
- A producer names its version, the tiers it reads, and the variants to make when a design is
  written.
- A new kind of part needs a new producer, a new catalog message and a new case in `GetParts`.

## The catalogs

`DesignViewService.GetParts` takes a snapshot and a kind, `board` or `sheets` with a layout and a
symbol source. It answers that kind's catalog, a oneof of `BoardPartCatalog` and
`SheetPartCatalog`, and a token for each part. A schematic edit and a board edit go stale apart, so
the two catalogs are kept apart.

### The board's

{{ includeFile "figures/parts-board-catalog.svg" }}

- `geometry_key` and `keys_key` match `GetBoardCatalog`'s keys, and open the board rpcs.
- The rows let a Layers panel draw before any part arrives.
- A chunk that draws nothing has no geometry part, and a layer with no copper has no features part.
- The stack parts appear only when the board file states a stack.
- [Reading a design through its parts](../reading-parts/) says how a check uses the analysis parts.
- `TestAPartRefIsShapedAsGoapplibsBlobRef` holds the `PartRef` to goapplib's `BlobRef`, so
  tsappkit's `fetchBlob` takes one as it is. agni keeps its own copy so its five language clients
  need no goapplib protos.

The `footprints` part lists placed parts in the component sense, as `GetBoardFeatures` does.

| Part | Decodes as | Same bytes as |
|---|---|---|
| a layer's `geometry` | `agni.v1.geom.PackedSheet`, no `key_columns` | one chunk of `GetBoardLayers` |
| a layer's `keys` | `agni.v1.webapi.LayerKeys` | one entry of `GetBoardKeys` |
| a layer's `features` | `agni.v1.webapi.BoardFeatureSet` | `GetBoardFeatures` for that layer |
| `stack` | `agni.v1.geom.BoardStackView` | `GetBoardLayers`' `stack_data` |
| `stack_keys` | `agni.v1.geom.BoardStackKeys` | `GetBoardKeys`' `stack_keys` |
| `outline` | `agni.v1.webapi.BoardOutline` | `GetBoardFeatures`' `outline` |
| `footprints` | `agni.v1.webapi.BoardFootprints` | `GetBoardFeatures`' `parts` |

`TestBoardPartsHoldWhatTheBoardRpcsAnswer` holds each row on the Jetson cut.

### The sheets'

A `SheetPartCatalog` holds its layout and symbol source, and one `SheetPart` per sheet in the
drawing's order. Each carries the sheet's id, name, parent and `PayloadStats`, and a `packed` part
with the bytes `GetSheet` answers in PACKED, wire net ids included. The catalog's `index` part
decodes as `agni.v1.geom.SheetIndex` ([reading through parts](../reading-parts/#aggregates)). The
catalog also carries the design name and the undrawn and back-annotated placements, so `GetSummary`
answers from it. `TestSheetPartsHoldWhatGetSheetAnswers` holds every sheet's part to `GetSheet` on
Jetson's 15 KiCad sheets and on an EDIF design.

## The fetch

A client fetches a part with `GET /parts/{hash}?t={token}`, outside Connect. A Connect answer is one
message, which the server would marshal whole into memory. goapplib's `blobs.Handler` serves
`/parts/` from the store instead, so a part in a folder goes out as a file.

{{ includeFile "figures/parts-fetch.svg" }}

- A file answers a `Range` request, and `HEAD` answers the headers alone.
- The server writes the brotli copies before the catalog answers. The pour board's 49 MB of parts
  take about 6.1 MB as copies.
- The viewer reads a board, and each sheet in WebGL, this way whenever it talks to a server (agni
  issue 2320).
- `?parts=0` asks the board rpcs and `GetSheet` instead. The server answers them from the same parts
  and keeps a compressed copy of each answer, about 15 MB of heap on the pour board.
- A page on the browser engine can't reach `/parts/`, so it reads through the rpcs.

## Access

`GetParts` answers each part's token in `tokens`, beside the catalog, so the catalog is the same
bytes for every caller. A token is goapplib's `blobs.MintToken`, an HMAC over the hash and an
expiry, checked by `blobs.AllowToken`. A hash leaked into a log opens nothing.

- A missing, expired or mismatched token answers 403, and the client asks `GetParts` again.
- The key comes from `--diagnostics-key-file` (agni issue 2247). Replicas given one file sign alike.
  Without it each process draws its own key, and a restart sends every client back for tokens.
- A token lives six to twelve hours. Its expiry is rounded to six hours, so a part's URL holds still
  within a window and a reload reads it from the browser's cache.
- With `--auth` the fetch also sits behind the sign-in every rpc uses.
- `web/src/partcache.ts` keeps the viewer's own cache, keyed by hash, since the HTTP cache misses
  when the token changes (agni issue 2278). It checks a cached copy as `fetchBlob` checks a fetched
  one, and refetches one that fails. Without Cache Storage, as in an insecure context, every part
  comes from the network.

## The store

The service keeps parts in a `PartStore`, goapplib's `blobs.Store`. The service package does no file
I/O (C13), so the host hands the store in with `WithParts`. Without one, the service uses a goapplib
`blobs.Memory`, which passes goapplib's store contract. `agni serve` opens the store with
`storeurl.OpenParts` from `--answers-store`:

| `--answers-store` | Where the parts go |
|---|---|
| `file:///srv/agni/answers` | `/srv/agni/answers/parts`, kept across restarts |
| `s3://`, `gs://` or `azblob://` | the bucket's `<prefix>/parts`, behind a local copy in `--cache-parts-dir`, or in a temp folder without it |
| empty | a temp folder this process removes when it stops |

- Without `--cache-parts-dir` a restarted pod has no local copies, and each part's first reader
  waits on the bucket (agni issue 2277). The Helm chart sets the flag when `serve.answers_store` is a
  bucket.
- Each catalog goes in the design cache's persistent tier, so a restart sends parts without reading
  the design.
- A restored catalog may name a part the store lost. `GetParts`, and any rpc that reads the part,
  makes it again first.

A built catalog drops its producer's sources from the cache:

| Catalog | Drops | Then answers from parts |
|---|---|---|
| board's | its packed entries, and the parsed board once the persistent tier holds it (agni issue 2297) | `GetBoardCatalog` from the catalog. Checks, queries, reviews, locates and picks from the analysis parts, with no board restored (agni issue 2302) |
| sheets' | the drawing | `GetSheet` in PACKED from a sheet's part, `GetSummary` from the catalog |

SVG, highlights and analysis still read the drawing, which the persistent tier restores. Under
`--parts` an open's `Ingest` with `read_board` builds no model. It reports `board_read`, and the
first check builds the model. A server that has drawn the pour board holds about 20 MiB for it,
against 129 MiB with the model built and the board kept.

## The compression stage

One goapplib `compress.Stage` writes every part's brotli copy and every cached answer's (agni issue
2258). `cmd/agni/serve.go` makes it and hands it to `DesignViewService.WithCompressStage` and
`server.NewAnswerCache`.

{{ includeFile "figures/parts-compress-stage.svg" }}

`--part-copy-level` sets the parts' quality, 5 by default (agni issue 2279). At 5 the parts share the
answer cache's `br` encoder. At another level they use a `br-parts` encoder on the same stage, and a
worker switching between the two sets up an encoder each time. The answer cache offers only `br`,
through `immutable.Options.Encodings`, so a slow level never reaches the serving path.

| Board, raw parts | Level 5 | Level 9 | Level 11 |
|---|---|---|---|
| pour board, 51.3 MB | 6.05 MB in 0.37 s, 58 MB peak | 6.02 MB in 1.32 s, 197 MB peak | 3.54 MB in 22.5 s, 280 MB peak |
| Jetson, 14.9 MB | 3.83 MB in 0.12 s, 44 MB peak | 3.82 MB in 0.24 s, 179 MB peak | 3.20 MB in 8.9 s, 192 MB peak |

Four workers, one level per process, peak above the idle heap. Level 9 gains nothing. Level 11 suits
a server that prepares in the background, since a browser decodes any level at the same speed.

<details>
<summary>Server peaks with the shared stage</summary>

In the headed `make exercise-viewer-review` the pour board's server peaked at 616 to 716 MB with
the parts' copies on a reused encoder and each cached answer on a fresh 4 MiB-window encoder. With
one shared stage over 256 KiB it peaked at 525 and 561 MB, against a 550 MB baseline for the board
served without parts. Agni issue 2265 measures whether an ingest process should write the copies
apart from the processes that serve them.

</details>

## Preparing a design when it is written

The `Preparer` (`service/prepare.go`) makes a design written to `--store` into parts in the
background. It runs each producer's variants and records each in the design's `PartsManifest`. An
entry holds the producer and variant, the `inputs` hash, the state (`BUILDING`, `DONE` or
`FAILED`), the catalog as a part, its part count and build time. `building` marks a newer build in
progress or failed, and readers keep reading `catalog` meanwhile.

{{ includeFile "figures/parts-manifest-inputs.svg" }}

- The Preparer passes over a producer whose inputs and version match a done entry.
- A pack keeps its name when its files change, so its hash is in the inputs (agni issue 2259).
- Inputs name artifacts by file hash, since every write serves from a new revision's folder.
- The board producer prepares nothing when no board reader opens its tier's file, such as an OrCAD
  Capture `.dsn`, so the operation doesn't fail on a board the design never had.
- Manifests sit beside the parts, or in memory without `--answers-store`. A design no write reached,
  such as one in a mounted folder, builds its catalogs on first read.

After the parts, the Preparer records the design's datasheet work list (agni issue 2578). It runs
each rule that needs a datasheet fact, under the design's read config and its project's rule sets,
and keeps the facts the corpus lacked as one `DatasheetWork` record under `--store`'s `worklist`
kind. A design that fails to list is logged, and its preparation stands.
`DesignService.ListDatasheetWork` merges the records
([datasheet layer](../datasheet-layer/#the-parts-the-stored-boards-need)).

`ImportDesignFiles`, `UpdateArtifact` and `BatchUpdateArtifacts` take `wait_prepared`, and answer
once the Preparer is done or `--prepare-wait` (a minute) has passed. A slow or failed preparation
fails no write, and the write's operation says how it went. `GetPartsManifest` answers the manifest
at any time. `agni designs push` waits and prints a line per kind:

```
parts: board ready, 109 parts in 4200 ms
parts: sheets (faithful|glyph) ready, 16 parts in 900 ms
```

## Drawings, and the class layer that follows the corpus

A drawing reads the design's files and library, never a datasheet corpus (agni issue 2501), so
publishing a fact changes no prepared drawing. The stack keys' classes and colours follow the corpus,
and `boardclasses` makes them. The board producer writes stack keys with no classes, only the drills'
nets. The class producer reads that part and the stack part, joins each body's class from the design
and the corpus under the project's params, and writes the class layer. It prefetches the parts it
needs from a networked corpus, so every server makes the same layer.

- A serve role compares only the files half of its inputs. After a publish it serves its last class
  layer until ingest makes the next.
- `GetBoardCatalog`, `GetBoardKeys` and `GetParts` join the board's catalog and the class layer.
  `keys_key` hashes the layer keys with the class layer's hash.
- A rule set, library or published fact moves a design's inputs without a write to it. The ingest
  role hears those writes and polls a `--datasheets` corpus's generation. After a half-second quiet,
  or a generation move, `Preparer.Recheck` queues each design whose inputs moved (agni issues 2476,
  2501).

### A design's parts as a resource

`DesignService.ListParts` lists `designs/{design}/parts/{part}`, and `GetPart` answers one (agni
issue 2265). A part names its producer, variant and item, such as `board`, `""`, `F.Cu/geometry`,
and carries its ref, an `etag`, its times, and `raw_uri`, the tokened `/parts/{hash}`.

A build mints `{part}` the first time it makes an item and keeps it. A rebuild moves the update time
of changed parts, mints names for new items and drops gone ones, and the manifest records the names.
`GET /designs/{design}/parts/{part}/raw` redirects to `raw_uri` with `Cache-Control: no-cache`, since
the name holds while the bytes change. Only ingestion writes parts today.

### A preparation as an operation

Each preparation is an operation, `operations/{operation}`, which `OperationService` answers (agni
issue 2318).

{{ includeFile "figures/parts-operation.svg" }}

- `BatchUpdateArtifacts`, `ImportDesignFiles`, `ImportDesign`, `SyncDesign`, and `AddDesigns` per
  design name the operation in their answer. The manifest's `operation` names the pass that wrote it.
- `ListOperations` filters on `design` and `state`, joined by `AND`, newest first. `WaitOperation`
  answers when done or failed, or after `timeout_ms`, at most a minute.
- Operations live in `--store`'s records under `operations/`, or in memory, and go a week after they
  finish.
- `agni operations list` and `wait` read them. `agni designs push`, the design page, the New design
  form and the viewer's slots strip wait on an upload's operation, and a page reloaded mid-upload
  finds it.

### Ingest and serve roles

`agni serve --role` runs one half of the server over a shared `--store` and `--answers-store` (agni
issue 2331). `both`, the default, runs the two in one process. The Helm chart's `ingest.enabled`
runs them as two Deployments (`deploy/helm/agni`).

{{ includeFile "figures/parts-roles.svg" }}

- The serve role refuses `server.WriteProcedures` and the blob uploads with `FAILED_PRECONDITION`,
  and runs no Preparer, sweep or backfill.
- `DesignViewService.BuildsNoParts` makes it refuse an unprepared design rather than parse it.
- `server.IngestOnlyFlags` stop a serve process on the command line, and its `--config` skips them
  with a note, so one `serve.yaml` serves both roles (agni issue 2374).
- Reports and reviews run on the serve role, since they change no design.
- `--ingest-url` proxies writes and webhooks to ingest, streaming the body (agni issue 2372).
- `/readyz` answers 503 until each stored design with files is settled for this build, bounded by
  `--ready-wait` (10 minutes), so a rolling upgrade keeps old replicas serving (agni issue 2373).
- After an upgrade the persisted tier, keyed by build, is empty. A serve process then reads the
  catalog the manifest names, when the entry is done at the current producer version, so an upgrade
  that leaves a producer alone repacks nothing (agni issue 2380).

A view nobody prepared, such as an old revision or a mounted file, refuses on a serve replica with a
`PartsUnprepared` detail naming the snapshot and producer (agni issue 2628). With `--ingest-url` the
replica lists `prepare_on_demand` in `GetServerInfo`. The viewer then offers to prepare the view and
calls `SnapshotService.PrepareSnapshot`, which the replica passes to ingest. Ingest builds the parts
under a `prepare-snapshot` operation, one definition at a time. Parts are keyed by content, so the
serve replica finds them, and the viewer asks its question again.

### Two servers preparing one design

A manifest is written only on the version its writer read. When two replicas prepare one design,
the store accepts the first manifest write. The second leaves the design to the first, and its write
still answers, since its parts sit in the store under their hashes. `generation` counts the writes.

| Store | Guards the write with |
|---|---|
| a bucket | its ETag precondition |
| `file://` | goapplib's `folder.WithLocks`, lock files under `.goapplib-locks` |
| in memory | its own write count |

### Designs no write reaches

After an upgrade from v0.16, or a producer version bump, no write reaches the stored designs. With
`--answers-store`, a server runs `Preparer.Backfill` at start (agni issue 2274). It queues each
design with no manifest, an entry not done or from another version, or no datasheet work list. It
reads no design file, and replicas run it once under a lease in `--store`.

`--ingest-mount <mount>` makes each folder of a mount into a stored design (agni issue 2268).

- `DesignService.IngestMount` reads the source as it is now, since a runtime mount pins each file's
  version.
- It adds designs through `AddDesigns` with `on_exists` UPDATE, each artifact linked to its file, or
  to its folder for ODB++.
- A later pass adds a board that arrived after its schematic, and `SourceChanged` and `PollSources`
  carry later changes.
- It runs at start, on each `--poll` pass, and on an Event Grid or Graph change.
- It leaves alone a design id the mount did not make.

## Sweeping old parts

`agni serve` sweeps the parts store every hour. It removes a part a day old that no manifest names,
through `service.PartsReferrer`. A mounted design's parts go too, and the next read makes them again.

A pushed datasheet's parts have no manifest. Their owner writes a `BlobRefs` record under `--store`'s
`blobrefs` kind listing the parts and `--uploads` blobs it keeps (agni issue 2577). A datasheet
writes one per page, `datasheets/{d}/pages/{n}`, and one for its PDF, so disjoint page pushes never
write the same record.

- Both sweeps keep what any record names, through `service.BlobRefStore`.
- The engine reads the records without knowing the owner's kind, so it imports nothing of the
  datasheet module (C34).
- An owner writes its record before it names a part anywhere else, and deletes it last.

## Datasheets as parts

Each page of a datasheet's doc-IR is one part, a `doc.Page` message's bytes
([the datasheet layer](../datasheet-layer/#a-pushed-datasheet-kept-as-parts)). agnids writes it
through `service.MakePart` and `service.PutPart` into the store `--answers-store` opens, so a hash
names the same bytes in both modules. Each page is a record of its own, with no catalog part, so
pages arrive in any order.

| Resource | Is |
|---|---|
| `datasheets/{datasheet}` | a record in `--store`, `{datasheet}` the PDF's SHA-256 in hex |
| `datasheets/{datasheet}/pages/{page}` | a record naming one page's part, `{page}` its number |
| `/datasheets/{datasheet}` | the datasheet's record as JSON, the URL `agnids datasheets create` prints |
| `/datasheets/parts/{hash}` | a part's bytes, through goapplib's `blobs.Handler` |
| `/datasheets/pushed/{datasheet}/pages/{page}/raw` | a `no-cache` redirect to the page's part |
| `/datasheets/pushed/{datasheet}/pdf` | the PDF, when it is kept |

agnids's own gate guards these, so a part needs no token. The workbench's `/datasheets/raw/` takes
every path one segment under `/datasheets/`, so the byte paths sit under `/datasheets/pushed/`.

## Measuring the switch

`--parts` is on by default, and `--board-parts` is its old name. `--parts=false` answers the rpcs
from the packed board and drawing in the cache. `TestTheBoardRpcsAnswerTheSameFromParts` holds both
paths to the same answers.

- `make measure-board-parts RUNS=3` opens the pour board in a browser on a fresh server per mode,
  `off` and `on` with `?parts=0`, and `parts` with the default page. It reports medians of the first
  draw, bytes and requests before it, JS heap, cached reload requests, server peak and live heap,
  CPU, and what the design cache holds at the end.
- `agni trial --profile --parts=false` profiles the kept path, to compare with a default profile.
- `--diagnostics` lines carry `cache_held_bytes`, `parts_held_bytes` (a `blobs.Memory` only) and
  `cpu_ns`.

<details>
<summary>Measurements of the switch on the pour board</summary>

Packing the board a chunk at a time took the full pour board's server peak with parts on from 666 MB
to 602 MB, and to 568 MB with the page fetching the parts itself, medians of three runs each (agni
issue 2246). With parts off both builds peaked at about 635 MB.

Reading a check's board from the analysis parts (agni issue 2302) changed what a server holds while
it runs every rule on the pour board. Each run below started its own process.

| run on the pour board | before | after |
|---|---|---|
| cold, peak | 447 MiB | 364 to 427 MiB |
| restored from an answers store, peak | 611 to 614 MiB | 461 to 523 MiB |
| restored, live after every rule | 333 MiB | 128 MiB |

Those restored peaks counted a server that had stopped before them. A restored run starts a server to
fill the answers store, stops it, then starts the restored one, all in one process. The stopped
server's keep-alive connections were still served, and they held its caches. Once a stop shut the
server down (agni issue 2317), a restored server peaked at 392 to 423 MiB against a cold one's 421
to 445 MiB, over four `agni trial --profile --viewers 1` runs each.

</details>
