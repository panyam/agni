---
title: "A design as parts"
description: "How a server turns a design's board layers and schematic sheets into parts when the design is written, lists them in catalogs and a manifest, and serves each part by the hash of its bytes."
---

A server opens a 134 MB pour board. Before parts, it parsed the whole file, kept all of it in the
design cache, packed every layer and kept those chunks too. A 16-sheet schematic went the same way:
the cache kept every sheet's drawing, 19.7 MiB on Jetson, and each sheet a viewer drew copied all
of it. A viewer only ever asks for pieces (agni issues 2196 and 2240).

This page describes a design as parts. A part is one message's bytes, such as one board layer's
packed geometry or one sheet's packed drawing, and its hash is the SHA-256 of those bytes. A server
writes a design's parts once, lists them in small catalogs, and sends each part from its store when
a client asks for it by hash. The parts hold exactly what `GetBoardLayers`, `GetBoardKeys`,
`GetBoardFeatures` and `GetSheet` answer, so a client can move to them with no change in what it
draws.

## Producers

A producer turns one kind of a design's data into parts (`service/partset.go`). Two exist:

| Producer | Reads | Makes | Variants |
|---|---|---|---|
| `board` | the board and the netlist its keys join | each layer's geometry, keys and features, the stack, the outline, the footprints | one |
| `sheets` | the schematic drawing and the netlist its wire ids come from | one packed drawing per sheet | one per layout and symbol source |

A producer hands each part on as it makes it and keeps only its ref, so it never holds all its
parts at once. The board producer packs one chunk, hands on its geometry and keys, and drops it
before it packs the next (agni issue 2246). The sheets producer does the same a sheet at a time.
Neither ever holds the whole packed board or every packed sheet. The board is still parsed whole,
and an EDIF schematic too, so the parse sets each one's floor (agni issue 2253 streams EDIF).

A producer also names its version, the tiers it reads, and the variants to make when a design is
written. A new kind of part, such as each net's copper, is a new producer, a new catalog message,
and a new case in `GetParts`.

## The catalogs

`DesignViewService.GetParts` names a snapshot and a kind, and answers that kind's catalog with a
token for each part. The kind is `board`, or `sheets` with a layout and a symbol source as
`GetSheet` takes them. The answer's `catalog` is a oneof of `BoardPartCatalog` and
`SheetPartCatalog`.

### The board's

A `BoardPartCatalog` holds:

- `geometry_key` and `keys_key`, the same keys `GetBoardCatalog` answers. Either catalog's keys open
  `GetBoardLayers`, `GetBoardKeys` and `GetBoardFeatures`.
- The board's rows, so a Layers panel draws before any part arrives.
- One `BoardLayerParts` per chunk, naming its `geometry`, `keys` and `features` parts and its
  `PayloadStats`. A chunk that draws nothing has no geometry part, and a layer with no copper has no
  features part.
- The `stack` and `stack_keys` parts, when the board file states a stack.
- The `outline` and `footprints` parts, and `units_per_mm`.
- The analysis parts a check reads (agni issue 2302): a `copper` part on each `BoardLayerParts` with
  copper, and the `net_index`, `drills` and `placements` parts. [Reading a design through its
  parts](../reading-parts/) says how a check uses them.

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

### The sheets'

A `SheetPartCatalog` holds the layout and symbol source it was drawn under, and one `SheetPart` per
sheet in the drawing's order: its id, name and parent, a `packed` part that decodes as
`agni.v1.geom.PackedSheet`, and its `PayloadStats`. The part is the bytes `GetSheet` answers in
PACKED for that sheet, wire net ids included. The catalog also carries the drawing's design name and
its undrawn and back-annotated placements, so `GetSummary` answers from it.
`TestSheetPartsHoldWhatGetSheetAnswers` holds every sheet's part to `GetSheet` on Jetson's 15 KiCad
sheets and on an EDIF design.

The sheets' catalog is kept apart from the board's, since a schematic edit and a board edit go stale
apart.

## The fetch

A client fetches a part with `GET /parts/{hash}?t={token}`, outside Connect. A Connect answer is one
message, so the server would marshal the whole part into memory to send it. The server serves
`/parts/` with goapplib's `blobs.Handler` over its part store, so a part in a folder goes out as a
file and the server never holds it.

- The answer is the part's bytes, `application/x-protobuf`, with its `Content-Length`. A file
  answers a `Range` request.
- A part over 1 KiB has a brotli copy, and its `PartRef` lists `br`. A request that accepts brotli
  gets the copy with `Content-Encoding: br`, and a part whose copy is missing goes out plain. The
  server writes the copies before the catalog answers, through its compression stage (see below).
  The full pour board's 49 MB of parts take about 6.1 MB as copies.
- Its ETag is the hash, and it is `private, max-age=31536000, immutable`. A request naming the ETag
  in `If-None-Match` answers 304.
- A hash that is not `sha256:` and 64 lowercase hex digits answers 400, and a hash the store lacks
  answers 404. `HEAD` answers the headers alone.
- tsappkit's `fetchBlob` checks the bytes it fetched against the hash and the size.

The viewer reads a board, and each sheet in WebGL, this way whenever the page talks to a server (agni
issue 2320). An address with `?parts=0` asks the board rpcs and `GetSheet` instead, and the server
answers them from the same parts, keeping a compressed copy of each answer. On the pour board those
copies were about 15 MB of the server's heap after an open. A page on the browser engine can't reach
`/parts/`, so it reads through the rpcs either way.

## Access

`GetParts` answers a token for each part in `tokens`, by hash, beside the catalog rather than in
it, so the catalog stays the same bytes for every caller. A token is goapplib's `blobs.MintToken`,
an HMAC over the hash and an expiry, and the fetch checks it with `blobs.AllowToken`. A fetch with
no token, an expired one or another part's answers 403, and the client asks `GetParts` again. A
hash that leaks into a log opens nothing on its own.

The key comes from `--diagnostics-key-file` (agni issue 2247). Replicas given one file sign tokens
alike, so a catalog from one replica opens parts on another. Without the file each process draws its
own key, and a restart sends every client back for fresh tokens.
A token lives between six and twelve hours: its expiry is rounded to six hours, so one window's
tokens are the same bytes, a part's URL stays the same, and a reload reads the part from the
browser's cache. With `--auth` the fetch also sits behind the sign-in every rpc does.

The browser's HTTP cache keys on the whole URL, token included, so it misses once the window turns
or a restarted server draws a new key. The viewer keeps its own part cache for that
(`web/src/partcache.ts`, agni issue 2278). `fetchPart` reads a part from Cache Storage under
`/parts/{hash}`, with no query, before the network, and puts each part it fetches there. A cached
copy is checked against its hash and size, as `fetchBlob` checks a fetched one, and a copy that
fails is dropped and fetched again. The cache holds 256 MiB and drops the least recently used parts
past that, by an index it keeps beside the parts. Where the browser offers no Cache Storage, as in
an insecure context or some private windows, every part comes from the network. The cache knows
nothing of fetching, so the browser engine can put it in front of its own parts later.

## The store

The service keeps parts in a `PartStore`, which is goapplib's `blobs.Store`. The service package
does no file I/O (C13), so the host opens the store and hands it in with `WithParts`. A
`DesignViewService` with none keeps its parts in a goapplib `blobs.Memory`, which holds every part until
a sweep removes it and passes goapplib's store contract.

`agni serve` opens the store with `storeurl.OpenParts`, from `--answers-store`:

| `--answers-store` | Where the parts go |
|---|---|
| `file:///srv/agni/answers` | `/srv/agni/answers/parts`, kept across restarts |
| `s3://`, `gs://` or `azblob://` | the bucket's `<prefix>/parts`, behind a local copy in `--cache-parts-dir`, or in a temp folder without it |
| empty | a temp folder this process removes when it stops |

A pod that restarts with no `--cache-parts-dir` starts with no local copies, so the first reader of
each part waits while the server fetches it from the bucket (agni issue 2277). With the flag, the
copies stay in that folder, and a restarted server sends them from disk. A lost or partial copy is
fetched again and checked against its hash. The Helm chart points the flag at its data volume when
`serve.answers_store` is a bucket.

Each catalog goes in the design cache's persistent tier. A server that restarts over the same store
restores a catalog and sends its parts without reading the design. A restored catalog may name a
part the store lost, as when the store was a temp folder or a sweep removed it. `GetParts` makes any
such part again before it hands the catalog out, and an rpc that reads a lost part does the same.

A built catalog drops its producer's sources from the cache, since the rpcs then read the parts. The
board's drops its packed entries, and `GetBoardCatalog` answers from the board's catalog, which holds
its keys, rows and stats. The sheets' drops the drawing, `GetSheet` in PACKED reads a sheet's part,
and `GetSummary` reads the catalog. SVG, highlights and analysis still read the drawing, and the
persistent tier restores it for them rather than reading the file again.

The board's catalog drops the parsed board too, once the persistent tier holds it (agni issue 2297).
Checks, queries, reviews, locates and picks then read the board's analysis parts, and none of them
restores the board (agni issue 2302). With
`--parts` and no `--answers-store`, the cache keeps its answers in a temp folder this process
removes when it stops, so the board can be dropped there too. An open's `Ingest` with `read_board`
builds no model under `--parts`. It reports `board_read` for a design with a board, and the first
check builds the model. So a server that has drawn the pour board for a viewer holds about 20 MiB
for it, against 129 MiB when the open built the model and the board stayed.

## The compression stage

The server writes every part's brotli copy, and every cached answer's, through one goapplib
`compress.Stage` (agni issue 2258). `agni serve` makes it in `cmd/agni/serve.go` and hands it to
both the parts (`DesignViewService.WithCompressStage`) and the answer cache
(`server.NewAnswerCache`). The stage has `--compress-workers` workers, one by default. Each worker
sets up one brotli encoder, reuses it for every copy it takes, and drops it after a second with no
copy to write. So the server holds at most that many encoders, however many designs are being made
into parts or answered at once, and an idle server holds none. Parts and answers both write brotli
at quality 5 over a 256 KiB window (`service.CopyEncoder`, `server.AnswerEncoder`), so a worker keeps
one encoder for both.

The window sets an encoder's size. At brotli's own window for quality 5, 4 MiB, an encoder sets up
about 150 MiB to compress a 4 MiB layer, and over 256 KiB about 14 MiB. A part's repeats sit close
together, so the pour board's 49 MB of parts compress to 5.77 MiB over 256 KiB, against 5.82 MiB
over 4 MiB. In the headed `make exercise-viewer-review` the pour board's server peaked at 616 to
716 MB with the parts' copies on a reused encoder and each cached answer on a fresh 4 MiB-window
encoder. With one shared stage over 256 KiB it peaked at 525 and 561 MB, against a 550 MB baseline
for the board served without parts. Agni issue 2265 measures whether an ingest process should write
the copies apart from the processes that serve them.

`--part-copy-level` sets the parts' brotli quality, 5 by default (agni issue 2279). At 5 the parts
use the answer cache's own `br` encoder. At another level they use a `br-parts` encoder beside it on
the same stage. The answer cache offers only `br`, through goapplib's `immutable.Options.Encodings`,
so the slower level never reaches the serving path. A worker that takes a part copy after an answer
copy sets up the other encoder, so the two levels cost an encoder's setup per switch. Measured over
the 256 KiB window with four workers, one level per process, peak above the idle heap:

| Board, raw parts | Level 5 | Level 9 | Level 11 |
|---|---|---|---|
| pour board, 51.3 MB | 6.05 MB in 0.37 s, 58 MB peak | 6.02 MB in 1.32 s, 197 MB peak | 3.54 MB in 22.5 s, 280 MB peak |
| Jetson, 14.9 MB | 3.83 MB in 0.12 s, 44 MB peak | 3.82 MB in 0.24 s, 179 MB peak | 3.20 MB in 8.9 s, 192 MB peak |

Level 9 gains nothing over 5. Level 11 suits a server that prepares designs in the background, since
a browser decodes any level at the same speed.

## Preparing a design when it is written

A design written to `--store` is made into parts in the background as the write lands, by the
`Preparer` (`service/prepare.go`). It ingests the design, runs each producer's variants, and records
each in the design's manifest, a `PartsManifest`. A manifest entry holds:

- the producer and variant, such as `sheets` under the file's own layout;
- `inputs`, a SHA-256 over the producer's version, the style, the design record's config, packs and
  flattening, each library's content hash, and each file of the artifacts the producer's tiers read.
  A pack keeps its name when its files change, so its hash makes the parts again (agni issue 2259).
  A rule set says what to check for and changes no drawing, so it stays out (agni issue 2501);
- the state, `BUILDING`, `DONE` or `FAILED`, and the catalog, which is written as a part too;
- how many parts the catalog names, when the build finished and how long it took;
- `building`, set while a newer build runs or after one failed. Readers keep reading `catalog` until
  the newer one is done.

The Preparer passes over a producer whose inputs and version match a done entry. So writing the same
files again makes nothing, and a new board file makes the board's parts again and leaves the sheets'
as they were. The inputs name artifacts by their file hashes and not their paths, since every write
serves the design from a new revision's folder. Parts are named by their bytes, so a sheet that did
not change keeps its part, and only the changed sheet's part is new.

After the parts, the Preparer records the design's datasheet work list (agni issue 2578). It runs
each rule that needs a datasheet fact over the design, under its libraries and its project's rule
sets, as a review runs one item per rule. It keeps the facts the rules asked for and the corpus
lacked as a `DatasheetWork` record under `--store`'s `worklist` kind, one per design, replaced on each
preparation. A design that fails to list is logged, and its preparation stands.
`DesignService.ListDatasheetWork` merges the records, as the
[datasheet layer](../datasheet-layer/#the-parts-the-stored-boards-need) describes.

## Drawings, and the class layer that follows the corpus

A drawing reads the design's files and its library, never a datasheet corpus. An auto-layout picks
each part's glyph from the library's classes, and the board's geometry reads the board file alone
(agni issue 2501). So publishing a datasheet fact changes no drawing that is already prepared.

The board's stack keys, each part body's class and colour, are the one drawn thing that follows the
corpus. They are a producer of their own, `boardclasses`. The board producer writes the stack's keys
with no classes, only the drills' nets, which the files decide. The class producer reads that part
and the stack part, joins each body's class from the design and from the server's corpus under the
project's params, and writes the class layer. It prefetches the design's parts from a corpus fetched
over a network, so the layer is the same on every server and every call.

Its manifest inputs come in two halves, joined by `+`. The first names the files, as every producer's
does. The second names what it read from corpora: each rule set's params, and the version of every
corpus that can move. A serve role compares the first half alone and keeps no copy. So after a publish
it serves the last class layer it has, rather than refusing the design, until ingest makes the next.
`GetBoardCatalog`, `GetBoardKeys` and `GetParts` join the board's catalog and the class layer into one,
and `keys_key` hashes the board's layer keys with the class layer's hash, the same way from parts and
from the kept board.

A design's inputs also move without a write to the design. Say a team attaches a rule set that holds
params to a project, edits a library, or publishes a fact in the workbench. The design's manifest
stays done, made from the old inputs. So the ingest role hears every write to its projects, series,
libraries and rule sets, and asks a `--datasheets` corpus its generation every few seconds. After a
half-second with no further write, or when the generation moves, it runs `Preparer.Recheck` over the
stored designs, which queues each design whose inputs moved. A design whose inputs are unchanged gets
no operation, and a design whose class layer alone moved makes that layer alone (agni issues 2476,
2501).

A producer prepares only what it can make. The board producer reads its tier's file, which for a
design with no board companion is the design's entry. It prepares nothing when no board reader opens
that file, such as an OrCAD Capture `.dsn`, so the design's operation doesn't fail on a board it
never had.

`ImportDesignFiles`, `UpdateArtifact` and `BatchUpdateArtifacts` take `wait_prepared`. The write then
answers once the Preparer is done with the design, or once `--prepare-wait` has passed, a minute by
default. A slow or failed preparation fails nothing, since the files are written, and the write's
operation says how it went.
`DesignService.GetPartsManifest` answers the manifest at any time, and `agni designs push` waits and
prints a line per kind:

```
parts: board ready, 109 parts in 4200 ms
parts: sheets (faithful|glyph) ready, 16 parts in 900 ms
```

Manifests sit beside the parts: in `--answers-store`, or in memory when the server has none. A read
of a design no write reached, such as one in a mounted folder, still builds its catalogs when it
first asks, as before.

### A design's parts as a resource

`DesignService.ListParts` lists a design's parts, `designs/{design}/parts/{part}`, and `GetPart`
answers one (agni issue 2265). Each part says what it is: its producer, variant and item, such as
`board`, `""` and `F.Cu/geometry`, or `sheets`, a layout, and a sheet's id. It also carries its
bytes' ref, an `etag` of their hash, when it was made and last changed, and `raw_uri`, the
content-addressed `/parts/{hash}` with the token `GetParts` would hand out for it.

A part's `{part}` is minted the first time a build makes its item, and kept after. Say a board is
written again with one layer moved. The next build makes every item again, keeps each item's name,
moves the update time of the parts whose bytes changed, mints a name for an item it hadn't made
before, and drops the name of one it no longer makes. The manifest records the names in its `parts`.
`GET /designs/{design}/parts/{part}/raw` redirects to the part's `raw_uri` with `Cache-Control:
no-cache`, since the name stays while the bytes change, and the bytes it leads to may be cached for
good. Parts are written by ingestion alone today. A client changes them by writing the design.

`GetPartsManifest` still answers each producer's build state, its inputs, version, state and times.

### A preparation as an operation

Each preparation is an operation, `operations/{operation}`, which `OperationService` answers (agni
issue 2318). Say a person uploads a board. The write creates a `QUEUED` operation for the design,
and writes that arrive before its pass starts join it. A write that arrives while a pass runs starts
the next operation, so no write is reported done by a pass that never read it. A pass marks its
operation `RUNNING`, counts the producers it has finished in `producers_done` of `producers`, and
ends `DONE` with the manifest `generation` it left, or `FAILED` with its error. A server stopped
mid-pass marks the operation `FAILED`.

The writes that start a preparation name its operation in their answer: `BatchUpdateArtifacts`,
`ImportDesignFiles`, `ImportDesign`, `SyncDesign`, and `AddDesigns` once per design. The manifest's
`operation` names the operation of the pass that wrote it. `ListOperations` filters on `design` and
`state`, joined by `AND`, newest first. `WaitOperation` answers once the operation is done or failed,
or after its `timeout_ms`, at most a minute, with the operation as it stands then.

A server keeps operations in `--store`'s records, under `operations/`, so every replica and role
answers for one, or in memory without a store. It removes one a week after it finished. `agni
operations list` and `agni operations wait` read them, and `agni designs push` waits on its write's
operation after the write's own `--prepare-wait`. The library's design page, its New design form
and the viewer's slots strip wait on an upload's operation before they move on. A page opened while
the design's newest operation is still queued or running, as after a refresh mid-upload, finds it
and says how it stands.

### Ingest and serve roles

`agni serve --role` runs one half of the server, over a `--store` and an `--answers-store` the other
half shares (agni issue 2331). The ingest role takes the writes, follows the linked sources, and
prepares designs. The serve role answers reads from the parts ingest made. It refuses each rpc in
`server.WriteProcedures` with `FAILED_PRECONDITION`, the blob uploads too, and runs no Preparer, no
parts sweep and no backfill. `DesignViewService.BuildsNoParts` has it answer a design whose parts
aren't made with `FAILED_PRECONDITION` rather than build them, so a serve replica never holds a
parse. `both`, the default, runs the two in one process. A serve process takes none of the flags
that start writes, `server.IngestOnlyFlags`: `--ingest-mount`, `--poll`, `--bootstrap` and the
webhook secrets. Typed on the command line, they stop it. In its `--config` it skips them with one
note, so one `serve.yaml` starts every role and only `--role` differs between the processes (agni
issue 2374). Reports and reviews stay on the serve role, since they store a check's answer and
change no design.

A serve process given `--ingest-url` passes each write and webhook on to the ingest role through a
reverse proxy, rather than refuse it, so a route that sends every path to the serve replicas still
lands writes (agni issue 2372). The body streams through. Its `/readyz` answers 503 until every
stored design is settled for its build, each manifest entry done by this build's producer or failed,
so a rolling upgrade keeps the old replicas serving while ingest prepares. A design with no files
doesn't hold it, and `--ready-wait`, 10 minutes by default, bounds it (agni issue 2373).

A view nobody prepared, such as an older saved revision or a file opened from a mount, refuses on a
serve replica with a `PartsUnprepared` detail naming the snapshot and the parts it lacked (agni
issue 2628). `SnapshotService.PrepareSnapshot` takes the snapshot's definition. It is a write, so a
serve replica passes it on to ingest through `--ingest-url`. The ingest role ingests the definition
and builds its parts in the background, one definition at a time, under a `prepare-snapshot`
operation that any replica answers from `--store`. Parts are keyed by the snapshot's content, so the
serve replica then finds them for its own snapshot of the same definition. A serve replica with
`--ingest-url` lists `prepare_on_demand` in `GetServerInfo`. The viewer then asks the person whether
to prepare the view, follows the operation, and asks the refused question again.

A serve process reads a catalog from the cache's persisted tier, which the answers store keys by
build. After an upgrade the new build finds nothing there, so it reads the catalog the design's
manifest names from the parts store, when the manifest's entry is done at the producer's current
version and was made from the design as it stands. An upgrade that leaves a producer alone then
repacks nothing, and the serve pods open every board at once (agni issue 2380).

The Helm chart's `ingest.enabled` runs the two as Deployments of their own over one `serve.yaml`,
each passing its `--role`, and its ingress routes each write's path, the blob uploads and the
webhooks to the ingest pods (`deploy/helm/agni`).

### Two servers preparing one design

A manifest is written only on the version its writer read. Say two replicas over one
`--answers-store` both take a write for one design. Each reads the manifest, makes its parts, and
writes the manifest back, and the store lets only the first write land. The second finds the
manifest moved, leaves the design to the first, and its own write still answers, since the files are
stored and its parts sit in the store under their hashes. `generation` counts the manifest's writes.
A bucket guards the write with its ETag precondition. A `file://` store does it with goapplib's
`folder.WithLocks`, so two processes over one folder can't both pass the check, and keeps the lock
files under `.goapplib-locks` in the store's folder. The in-memory store of a server with no
`--answers-store` counts its own writes.

### Designs no write reaches

Say a team upgrades from v0.16, whose stored designs have no manifests, or installs a release that
bumps a producer's version. No write reaches those designs, so the Preparer never sees them. Each
open then packs the board on demand, and the sweep removes those parts a day later, since no manifest
names them. With `--answers-store`, a server runs `Preparer.Backfill` as it starts (agni issue
2274). It reads each stored design's manifest and queues a design with none, or with an entry that is
not done or that another producer version made, and a design with no datasheet work list. It reads
no design file, so a server whose manifests and work lists are all current does no work. Replicas sharing a store run the pass once, through a lease
in `--store`. The holder renews the lease after each design it prepares and frees it at the end.

Say a customer drops a board into a blob container the server mounts. `--ingest-mount <mount>` makes
each folder of that mount into a stored design (agni issue 2268). A runtime bucket mount pins each
file at the version it had when the mount was made, so `DesignService.IngestMount` reads the source
as it is now through the mount's reader, as a linked artifact's sync does. It proposes designs from
that listing and adds them through `AddDesigns` with `on_exists` UPDATE, each artifact linked to its
own file, or to its folder for an ODB++ job, and following it. A drop lands one file at a time, so a
later pass brings a design the mount made up to date, adding a board that landed after its
schematic. The write reaches the Preparer. A later change to an ingested board also reaches its
design through `SourceChanged` and `PollSources`, as any linked design's does, and the Preparer makes
its parts again. The server ingests at start, on each `--poll` pass, and on an Event Grid or Graph
change in the mount's source. A design id the mount did not make is left alone, so a drop never
overwrites a pushed design.

## Sweeping old parts

A part no manifest names, such as an earlier version's or a deleted design's, is removed once it is
a day old. `agni serve` sweeps the parts store every hour with `service.PartsReferrer`, which names
each stored design's catalogs and every part they list. A mounted design's parts are named by no
manifest, so they go after a day too, and the next read that needs one makes it again.

A pushed datasheet keeps parts in the same store, and no manifest names them. Any such owner writes
a `BlobRefs` record under `--store`'s `blobrefs` kind, keyed by its name, listing the parts it keeps
and the blobs it keeps in `--uploads` (agni issue 2577). A datasheet writes one per page,
`datasheets/{d}/pages/{n}`, and one for its PDF, `datasheets/{d}/pdf`, so pushes of disjoint pages
never write the same record. The parts sweep and the uploads sweep keep
whatever any record names, through `service.BlobRefStore`. The engine reads the records without
knowing the owner's kind, so it imports nothing of the datasheet module (C34). An owner writes its
record before it names a part anywhere else, and deletes it last.

## Datasheets as parts

A datasheet's doc-IR is kept as parts too ([the datasheet layer](../datasheet-layer/#a-pushed-datasheet-kept-as-parts)).
Each page is one part, a `doc.Page` message's bytes. They go in the parts store this page describes,
through `service.MakePart` and `service.PutPart`, so a hash names the same bytes in both modules and
a page over 1 KiB has its brotli copy. agnids opens the store from `--answers-store`, as agni serve
does. No catalog part is kept. Each page is a record of its own, so pages arrive in any order and a
reader lists the pages present.

| Resource | Is |
|---|---|
| `datasheets/{datasheet}` | a record in `--store`, `{datasheet}` the PDF's SHA-256 in hex |
| `datasheets/{datasheet}/pages/{page}` | a record naming one page's part, `{page}` its number |
| `/datasheets/{datasheet}` | the datasheet's record as JSON, the URL `agnids datasheets create` prints |
| `/datasheets/parts/{hash}` | a part's bytes, through goapplib's `blobs.Handler` |
| `/datasheets/pushed/{datasheet}/pages/{page}/raw` | a `no-cache` redirect to the page's part |
| `/datasheets/pushed/{datasheet}/pdf` | the PDF, when it is kept |

agnids's own gate decides who reads them, as it does every rpc, so a part needs no token. The
workbench's `/datasheets/raw/` takes every path one segment under `/datasheets/`, so a pushed
datasheet's byte paths sit under `/datasheets/pushed/`.

## Measuring the switch

`--parts` is on by default, and `--board-parts` is its old name. `--parts=false` keeps the packed
board and the drawing in the cache and answers the rpcs from them, as before parts. `TestTheBoardRpcsAnswerTheSameFromParts` holds the
two paths to the same answers, so a run with each measures the same build.

- `make measure-board-parts RUNS=3` opens the full pour board in a browser on a fresh server per
  mode, in turn: `off` and `on`, both with the page at `?parts=0`, and `parts`, which is on with the
  page's default open. It reports
  medians of the first draw, the board's bytes and requests before it, the page's JS heap after the
  draw and with every layer shown, how many board requests a reload takes from the browser's cache,
  each server's peak and live heap and CPU time, and what its design cache holds at the end.
- `agni trial --profile --parts=false` profiles the kept path, so a profile with it and one without
  compare the two.
- `--diagnostics` interval lines carry `cache_held_bytes`, `parts_held_bytes` and `cpu_ns`, the CPU
  the process used over the interval. `parts_held_bytes` counts a `blobs.Memory` alone, since a
  folder's parts are on disk.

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
