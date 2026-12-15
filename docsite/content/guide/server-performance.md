---
title: "A server's performance"
description: "How a server keeps reads, shares work across replicas, and what a request's time and memory go to."
---

A server reads each design once and answers later requests from what it kept. This page covers what
it keeps, how replicas share it, and where memory and time go. [Sizing a server](../sizing-a-server/)
measures it.

## Analysing in the visitor's browser

The viewer's analysis can run in the visitor's browser, as the same Go engine compiled to
WebAssembly. `make wasm` builds it, and the server or a single page picks it:

```
agni serve --engine wasm --mount tut=examples/tutorial-project
```

- A page's `?engine=wasm` or `?engine=server` overrides the server's choice.
- On `wasm` the page fetches the design's files once and analyses them in a worker.
- Files a visitor drops on the page stay in the browser on either engine.

Two caps send a large design to the server engine, and the top bar says why:

| Flag | Default | Counts |
|---|---|---|
| `--wasm-max-bytes` | 128 MB | the design's files. A 97 MB KiCad board read in 2.4 s and checked in 8.8 s in the browser. |
| `--design-files-max-bytes` | 256 MB | the files the server lists for a browser, with archives at their unpacked size (agni issue 1998). A 32 MB `odb.tgz` that unpacks to 229 MB counts as 229 MB. |

The second cap also bounds a design sent as files, so `check --remote` can't send one over it. Name
such a design in a mount the server holds.

The server also builds each design's seed, the store a browser worker would write, so a `wasm` page
restores the parsed board (agni issues 1525, 1572 and 2129). It builds in the background when a
request first names the design. It reuses the server's parsed board but still packs the layers,
which takes one open of Jetson's 81 MB board from 243 MiB to 322 MiB. `--warm-seeds=false` builds a
seed only when a `wasm` page asks, as the Helm chart does by default (agni issue 2122).

When the Load page can't read a design that the viewer can still open, **Open the viewer anyway**
counts down from 5 and opens it. **Stay** keeps you on the page.

With no server at all, `agni site <outdir> --base <path> --seed <name>=<folder>` writes the viewer,
the engine and the seeded designs as static files. [The public demo](../../demo/) runs this way. Files
dropped on its "Open files" page stay in your browser's storage. An agent can't move a demo tab, since
that needs a server running `--mcp --viewer-rooms`.

## Kept reads

The server keeps what it read between requests, so a second query, check or drawing costs its own
work and not another parse. On a 1,834-component KiCad board a repeated net count went from 656 ms to
2.5 ms, and a one-rule check from 1.35 s to 18 ms.

{{ includeFile "figures/server-performance-kept-reads.svg" }}

- Every use checks each file the read opened, walked or looked for and did not find. Edit any of
  them and the next request reads the design again.
- A check keeps each rule's findings on the kept model, so a later check runs only new rules.
- A read whose project configuration can't be identified is never kept.

The kept reads have a byte budget, so memory grows with the container and not with the designs
people open (agni issue 1972):

| Setting | Default | Effect |
|---|---|---|
| `--cache-design-bytes` | half of `GOMEMLIMIT`, else half the cgroup memory limit, else unbounded | the budget. 0 turns it off. With a budget, it alone decides (agni issue 2155). |
| `--cache-design-entries` | 75 | how many reads are kept with no budget. 0 keeps none. |
| `--cache-design-board-share` | 0.5 | the most of the budget a request's board layers may hold (agni issue 2334) |
| `--cache-design-sheets-share` | 0.25 | the same for a schematic's sheets |

- Sizes are estimates. A kept design or board counts five times its encoded size. A model counts six
  times its design and its board once (agni issue 2195). A query's fact base adds three times more.
- Before a parse, the server counts the design's files on disk, archives expanded. Before a model, it
  counts the parsed design and board.
- A read that can't fit is refused with `resource_exhausted` before it runs. Two large reads at once
  each reserve room, so the second is refused.

The settings sit in one `cache:` section of a serve.yaml. Old flag names, such as
`--design-cache-bytes` and `--uploads-cache`, still work and name their replacement.

```yaml
cache:
  design:
    entries: 75                 # --cache-design-entries, when no byte budget applies
    bytes: 2147483648           # --cache-design-bytes
    board_share: 0.5            # --cache-design-board-share
    sheets_share: 0.25          # --cache-design-sheets-share
  uploads:
    dir: /var/lib/agni/uploads-cache   # --cache-uploads-dir, in front of a bucket --uploads
    max_bytes: 5368709120              # --cache-uploads-max-bytes
  parts:
    dir: /var/lib/agni/parts-cache     # --cache-parts-dir, in front of a bucket --answers-store
```

With `--parts`, a check, query or review reads the board's parts one at a time and holds each until it
answers, so its rules decode a layer once (agni issue 2302). Its parts may take half the budget. A
request that needs more is refused with `resource_exhausted` before the part that doesn't fit, and the
server keeps none of its answer.

Say ten people open ten designs the morning after a restart. Ten parses at once would hold ten
designs in memory. `--cold-opens <n>` parses at most n designs at once on a miss, and the rest wait
(agni issue 1827). It defaults to 1, and 0 means no limit. Five viewers of one cold design share one
parse. A wait shows in the timing as `wait.cold`.

An archive in a mount is kept apart (agni issues 1966 and 1972). An opened archive keeps its member
index, up to 256 MB per mount. A compressed tar or a solid `.7z` decodes whole for one member, so the
decoded members are held, up to 256 MB across the server, until a minute after the last read.

## Several replicas

Say three replicas run behind one ingress, and two people open the same design. If their requests
reach different replicas, both parse the design and hold it. The server gives each design a routing
key, so a router sends its requests to one replica (agni issue 1827).

```mermaid
flowchart LR
    V["viewer, agni --remote"] -->|"X-Agni-Design: key"| I["ingress<br/>consistent hash<br/>on the header"]
    I --> R2["replica 2<br/>keeps the design's reads"]
    I -.->|"other designs"| R1["replica 1"]
    I -.->|"other designs"| R3["replica 3"]
    R1 & R2 & R3 --> S["--store, --answers-store<br/>one --diagnostics-key-file"]
```

- agni hashes the key from the design's name, or from its netlist's URI in a mounted folder. A
  design's folder, entry and declared companion share one key, and a stored design keeps it when its
  files change.
- `GetDesign`, `ListDesigns` and `Ingest` return it as `routing_key`. The viewer page carries it from
  the start and sends it as `X-Agni-Design` on every request, raw files and seed included, and so does
  `agni --remote`. A comparison goes where its open design goes.
- With ingress-nginx the router is
  `nginx.ingress.kubernetes.io/upstream-hash-by: "$http_x_agni_design"`, which the Helm chart sets
  above one replica. A request naming no design reaches one replica too.
- Without the hash nothing breaks. A replica answers a board's layers and keys from the snapshot
  another stored (agni issue 2382). A replica that writes sweeps those records after the design is
  deleted, at start and hourly (agni issue 2395).

Give every replica one `--diagnostics-key-file`. It works without `--diagnostics`.

- Every replica then issues a design the same key. Without the file each process draws its own, which
  suits only a single server.
- It signs the tokens the viewer fetches a board's parts with, so one replica accepts another's.
  Without it a part fetch on another replica answers 403, and the viewer asks for the catalog again
  (agni issue 2247).
- It signs the access tokens MCP clients get at sign-in (agni issue 2272). Their clients, codes,
  refresh tokens and revocations live in `--store`. [Connecting to a shared
  server](../asking-with-an-llm/#connecting-to-a-shared-server) covers the sign-in.

Replicas can start together on a fresh Postgres database. They create agni's tables in turn under one
advisory lock (agni issue 2369).

`make image kind-up exercise-multi-replica` runs the chart as three replicas on kind, over Postgres
and a SeaweedFS bucket, and checks the routing, failover, `agni login` and diagnostics above.

## Keeping prepared answers in a store

Say a server restarts, or a second replica starts. Each reads every design again, and the first
person to open one waits for its board. `serve --answers-store <url>` keeps those answers past the
process (agni issue 2045):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --answers-store file:///srv/agni/answers
```

| Where | How |
|---|---|
| a folder | `file://`, created if absent |
| a bucket | `s3://<bucket>/<prefix>`, `gs://<bucket>/<prefix>` or `azblob://<account>/<container>/<prefix>`, signed in as `--uploads` is. `--s3-endpoint`, `--gcs-endpoint` and `--azblob-endpoint` name another host. |
| a `--config` file | `answers_store` |
| the Helm chart | `serve: {answers_store: s3://<bucket>/answers}` |
| the enterprise bundle | `file:///var/lib/agni/answers` in its data volume, changed by `AGNI_ANSWERS_STORE` in `.env` |

The store keeps a design's parse and derived design, its drawings, its board and the board's packed
rows, layers, keys and part catalogs, and each stored design's parts manifest. The parts sit under
`parts/`, each with a brotli copy, and the server sends them from there
([A design as parts](../../architecture/parts/)).

- With no `--answers-store`, parts and answers go in temp folders removed at stop. The cache drops a
  parsed board once its parts are written, and restores it for the next check (agni issue 2297).
- An entry records the content of every file its read touched, and is restored only when those files
  read the same.
- A replica restores an entry when it mounts the same folders at the same paths. A new pod over a
  bucket `--uploads` rebuilds each design's folder there (agni issue 2293).
- An entry is keyed by the build that wrote it, so a release never reads another's. A `go build` from
  a dirty tree keeps nothing, and `make agni` stamps a build.

With the flag, or with `--parts`, which is on by default, the server prepares each design written to
`--store` in the background. An upload, a link, an import, a sync and an added design all count.

- It makes the design's layers and sheets into parts, one design at a time, then drops the design
  from its own cache (agni issue 1827).
- A write that sets `wait_prepared`, as `agni designs push` and `replace` do, answers when that is
  done or after `--prepare-wait`. Any other write answers first.
- A failed preparation is logged, and the write stands.
- A design in a mounted folder is stored at its first open, unless its mount is an `--ingest-mount`
  ([Azure Blob Storage](../server-designs/#azure-blob-storage)).
- A design stored before parts existed, or packed by an earlier release, is prepared at start on one
  replica (agni issue 2274). The log says `preparing designs/<id>, whose parts this version has not
  made`.

With a bucket `--answers-store`, `--cache-parts-dir <dir>` keeps a local copy of each part past a
restart, on a persistent volume (agni issue 2277). The Helm chart sets `/var/lib/agni/parts-cache`.
Under `--parts=false`, a board's compressed layers stay in memory, and a restored server compresses
each again on first request.

## Where a server's memory goes

`--pprof localhost:6060` serves Go's runtime profiles on a listener of its own. On a pod, forward
the port and ask for the heap:

```
kubectl port-forward pod/agni-0 6060:6060
go tool pprof -top http://localhost:6060/debug/pprof/heap
```

- The profiles ask nobody who they are, so an address off loopback is refused.
- With `GOMEMLIMIT` unset, `agni serve` sets it to 90% of the cgroup memory limit, at least 64 MiB
  below it, and says so on stderr (agni issue 2195). Without a limit Go collects only when the heap
  doubles, and a server's peak ran three times its live heap. A limit can't free what is still
  referenced, and a profile shows what references it.
- Read the heap with `?gc=1` once no request runs. A just-sent answer stays live briefly, and a Jetson
  check answer is about 10 MB, so it looks like per-viewer memory.
- Viewers of one design share one kept check run, so four Jetson viewers hold what two do (agni issue
  2122).

## A work budget for served queries

A query that joins two large relations can run for minutes on a big board, and a shared server
answers every query from one process. `--query-budget <work>` stops any query, and any query-backed
rule in a check or review, once it has done that much work.

- A stopped query returns `resource_exhausted` naming the budget. A stopped rule reports one
  inconclusive finding.
- A request can ask for a smaller budget with `work_budget`, never a larger one.
- A request also stops when its caller goes away, and returns `canceled`.

No budget is enforced by default, since the right number depends on the boards. The server logs every
query over `--query-budget-warn` (10,000,000 units by default) with a budget ten times its cost. This
line is the tutorial board with `--query-budget-warn 100`:

```
query cost: /agni.v1.webapi.QueryService/RunQuery spent 394 work units, over the 100 warning threshold; no budget is enforced, and --query-budget 3940 would allow ten times this cost: component.net(?a, ?n), component.net(?b, ?n) => ?a, ?b
```

One unit is a tuple a rule derives or a fact a lookup reads. A walk such as `net.reaches` adds one per
connection it examines, so cost grows with the board. On a public 1,123-part board the heaviest
shipped example query cost about a million units. `agni query --format json` and `RunQuery` report an
answer's cost as `work`.

## Where a request's time goes

`--slow-request <duration>` logs one line per request over it. The line names the slowest stage, the
tier that answered each cached read, the slowest rules, and `routed <key>` for a request that carried
`X-Agni-Design`. These are the tutorial board, asked twice with `--slow-request 1ms`:

```
slow request: /agni.v1.webapi.CheckService/CheckDesign took 87ms, over 1ms; slowest stage resolve.overlay 44ms; cache model=built design=built board=built geometry=built; slowest rules profile/emmc-signal-missing 3ms, profile/spi_nor-signal-missing 3ms, dl/power-pin-mistyped 2ms, profile/pcie-signal-missing 2ms, profile/emmc-host-incomplete 2ms
slow request: /agni.v1.webapi.CheckService/CheckDesign took 29ms, over 1ms; slowest stage resolve.overlay 17ms; cache model=memory geometry=memory; slowest rules profile/emmc-signal-missing 2ms, profile/emmc-signal-dangling 1ms, profile/emmc-host-incomplete 1ms, gateway-profiles/can-host-incomplete 1ms, gateway-profiles/can-esd-missing 1ms
```

The second found the model in memory. A cache layer that reads `built` on every request means the
server is failing to keep that design. When a query was the slowest stage, the line adds its plan.

Any client can ask for the breakdown of one request:

| Ask with | Gets |
|---|---|
| header `Agni-Timing: 1` | the breakdown |
| header `Agni-Timing: explain` | the breakdown and each query's plan |
| header `Agni-Timing: memory` | each stage's process memory at its end, and each rule's allocations |
| viewer `?timing`, `?timing=explain`, `?timing=memory` | the same, logged to the console per request |
| CLI `--timing`, `--timing-memory` on `check`, `query`, `trace`, `review` | the same, printed |
| CLI `query --explain` | the plans alone |

The response carries it in an `Agni-Timing` header as `RequestTiming` protojson, and in a
`Server-Timing` header that a browser's network panel draws as bars. Stages nest, so `build.model`
includes `read.netlist` and `read.board`.

A request that packs a board lists each copper plane too large to triangulate whole (agni 2014). The
packer cuts such a plane into cells, and `tiled_shapes` gives each one's layer, net, vertices, holes,
cells, largest cell and time.

- `uncut` counts cells no cut could split without crossing a hole. Each costs what the whole plane
  did.
- `slit_pairs` counts zero-width slits the reader left in the outline.
- The `--slow-request` line names a plane only when either is above zero, as
  `tiling fell short on In2.Cu +3V3: 63507 vertices, 1169 holes, 42 cells, largest 10753, 31.8ms, 1 uncut`.
  The packed board is kept, so only the request that packed it lists planes.

`?timing` also times the drawing (agni issue 1331). If a board lags when you pan, open it with
`?timing` and pan for a few seconds. The console logs a line each time you stop, covering every pan
since the sheet opened, so the last is enough. This is Jetson's board on an M5 Pro, folded:

```text
agni draw canvas: {
  "renderer": "webgl",
  "env": {"gpu":"ANGLE (Apple, ANGLE Metal Renderer: Apple M5 Pro, Unspecified Version)","gpuVendor":"Google Inc. (Apple)","dpr":1,"cores":18,"memoryGb":32,"cssWidth":930,"cssHeight":608},
  "scene": {"primitives":40937,"vertices":778326,"labels":5732,"images":0,"elements":0,"buildMs":56.2},
  "bursts": 1,
  "frame": {"n":19,"p50":8.3,"p95":9.3,"max":9.3},
  "draw": {"n":20,"p50":0.6,"p95":0.9,"max":1.4},
  "text": {"n":20,"p50":0,"p95":0.1,"max":0.1},
  "drawCalls": {"n":20,"p50":5069,"p95":37591,"max":39817}
}
```

- `frame` is the time from one animation frame to the next after an input, so it counts all the
  browser did to show it.
- `draw` and `text` are what the WebGL drawing spent per frame, in draw calls and in moving its text
  layer. A `frame` far above `draw` plus `text` means layout and compositing, often the text layer.
- An SVG drawing reports `frame` and `scene.elements` alone.
- The line holds numbers and the renderer's and GPU's names, and no field for a net, part or sheet
  name. A line from a private board can go in a public issue. Send the request timings with it, since
  a slow first open shows there.
