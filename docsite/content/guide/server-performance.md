---
title: "A server's performance"
description: "How a server keeps reads, shares work across replicas, and what a request's time and memory go to."
---

How a server keeps what it has read, spreads work across replicas, and spends its memory and time. [Sizing a server](../sizing-a-server/) measures it.

## Analysing in the visitor's browser

The viewer's analysis can run in the visitor's browser instead of on the server. The engine is the
same Go code compiled to WebAssembly, and it answers the same calls the server does, so the panels
cannot tell which one answered. `make wasm` builds it, and then either the server or a single page
picks it:

```
agni serve --engine wasm --mount tut=examples/tutorial-project
```

A page's `?engine=wasm` or `?engine=server` overrides the server's choice for that page. On the
`wasm` engine the page fetches the design's files from the server once and analyses them in a worker,
and after that only listings and file reads reach the server. Files a visitor drops on the page stay
in the browser whichever engine is chosen.

A design whose files add up to more than `--wasm-max-bytes` (128 MB by default) goes to the server
engine instead, and the top bar says so. The default comes from measuring a 97 MB KiCad board, which
the browser read in 2.4 s and checked in 8.8 s.

The server lists a design's files for a browser up to `--design-files-max-bytes`, 256 MB by default
(agni issue 1998). An archive in the design's folder counts at its unpacked size, since the browser
fetches each member unpacked. A 32 MB `odb.tgz` that unpacks to 229 MB counts as 229 MB. A design over
the cap opens on the server engine whichever engine the page asked for, and the top bar says why it
fetched no file. `check --remote` cannot send such a design, so name it in a mount the server holds.
The same cap bounds a design sent as files.

A server also builds each design's seed, the store a browser worker would write for it, so a page
on the `wasm` engine restores the parsed board rather than parsing it itself (agni issue 1525). By
default it builds one in the background as soon as a request names the design, so a teammate's first
`wasm` visit finds it ready (agni issue 1572). The seed borrows the board the server parsed for its
viewers rather than parsing it again (agni issue 2129). It still reads the schematics and packs the
board's layers, and on Jetson's 81 MB board that takes one open's peak from 243 MiB to 322 MiB. A
server whose viewers read
on the server engine has no use for the seed, and `--warm-seeds=false` builds one only when a `wasm`
page asks for it (agni issue 2122). The Helm chart runs that way unless its `warmSeeds` value says
otherwise. The server keeps each listed file's hash by its size and modification time, so a design
listed again reads only the files that changed.

When the Load page can't read a design but the viewer can still open it, **Open the viewer anyway**
counts down from 5 and then opens the viewer. **Stay** keeps you on the page with the reason.

With no server at all, `agni site <outdir> --base <path> --seed <name>=<folder>` writes the viewer,
the engine and the seeded designs as static files for any web host to serve.
[The public demo](../../demo/) runs this way, since the project hosts no server for it. It holds
the tutorials' gateway board and a few open-source KiCad boards from the samples corpus. You can also
drop a folder or an archive (`.zip`, `.7z`, `.tar.gz` and the like) of your own files on its "Open files" page. They stay in your browser's
storage and are never sent anywhere. An agent can't move a demo tab, since that needs a server
running `--mcp --viewer-rooms`.

## Kept reads

The server keeps what it read between requests, so a second query, check or drawing on a design
costs its own work rather than another parse of every file. On a 1,834-component KiCad board, a
repeated net count went from 656 ms to 2.5 ms and a one-rule check from 1.35 s to 18 ms.

A kept read is checked on every use against each file it opened, walked or looked for and did not
find: the entry, every sub-sheet, a declared companion, the board and the symbol libraries. Edit any
of them and the next request reads the design again. A read whose project configuration cannot be
identified is never kept. A check also keeps each rule's findings on the kept model, so a later
check of the same design runs only the rules it has not run yet. `--cache-design-entries <n>` sets how many
reads are kept when no byte budget applies (default 75), and 0 keeps none. Each sheet's drawing and
each packed board layer is a read of its own, so a large board's open holds about 25.

The kept reads also have a byte budget, so the server's memory grows with its container rather than
with the designs people open (agni issue 1972). By default it is half of `GOMEMLIMIT`, or half of the
container's cgroup memory limit when that is unset. With neither, nothing bounds it.
`--cache-design-bytes <n>` sets it, and 0 turns it off. With a budget, the budget alone decides what
is kept, and `--cache-design-entries` stops counting (agni issue 2155). The sizes are estimates. A kept design or
board counts five times its encoded size, which is about what each held on two real boards. A model
counts six times its design and once its board. It reads the board the cache keeps rather than a
copy, so the board counts once (agni issue 2195). The fact base a query builds on a model adds three
times more. Past the budget the least recently used reads go
first. A read that cannot fit is refused with `resource_exhausted` before it runs. Before a parse,
the server counts the design's files on disk, with an archive's members at their expanded size.
Before a model, it counts the parsed design and board. Two large reads running at once each reserve
their room, so the second is refused rather than both running.

A check, query or review holds the parts it reads until it answers. Each kind of part may hold at
most its share of the budget: the board's layers half, and a schematic's sheets a quarter.
`--cache-design-board-share` and `--cache-design-sheets-share` set the two shares (agni issue 2334).

The cache settings sit in one `cache:` section of a serve.yaml. The old flag names, such as
`--design-cache-bytes` and `--uploads-cache`, still work and say which name replaced them.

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

With `--parts`, a check, query or review reads the board's parts one at a time and holds each until
it answers, so its rules decode a layer once (agni issue 2302). The parts one request holds may take
half the budget at most. A request whose parts would take more is refused with `resource_exhausted`
before it decodes the part that does not fit, and the server keeps none of its answer. Once the
request answers, the server drops the parts.

Say ten people open ten designs the morning after a restart. Each open misses the kept reads, and
ten parses at once would hold ten designs' worth of memory together. `--cold-opens <n>` reads at
most n designs at once on a miss, and the rest wait their turn (agni issue 1827). It defaults to 1,
and 0 lets any number run at once. A design takes one turn however many people open it, so five
viewers of one cold design still share one parse, and its schematic and board read side by side. A
read that waits says so in its timing, as `wait.cold`.

An archive in a mount is kept apart from these reads (agni issues 1966 and 1972). Listing a folder
reads only the first block of each archive in it. An archive that something opens is kept as its
member index, up to 256 MB of indexes per mount, and is opened again once it changes. A member read
goes back to the file on disk. An archive inside another archive holds its bytes too, and is opened
again when the outer one changes. A tar inside gzip, bzip2, xz or zstd can only be decoded from its
front, and so can a solid `.7z`, so reading one member decodes it all. The decoded members are held
for the reads that follow, at most 256 MB across the server, and let go a minute after the last one.

## Several replicas

Say three replicas run behind one ingress, and two people open the same design. If their requests
reach different replicas, each replica parses the design and holds it in memory. The server gives
each design a routing key so a router can send its requests to one replica (agni issue 1827).

- The key is a number agni hashes from the design's name, or from its netlist's URI for a design in
  a mounted folder. A design's folder, its entry and a declared companion all get one key. A stored
  design keeps its key when its files change.
- Every replica given one `--diagnostics-key-file` issues a design the same key. Without the file,
  each process draws its own key, which only a single server should do. The key file works without
  `--diagnostics`.
- The same file signs the tokens the viewer fetches a board's parts with. A viewer's catalog
  request can reach one replica and its part fetches another, and with one key file the second
  replica accepts the first's tokens. Without it the second answers 403, and the viewer asks again
  for the catalog (agni issue 2247).
- It also signs the access tokens MCP clients get when they sign in through the server, so one
  replica takes another's (agni issue 2272). The clients, codes and refresh tokens live in `--store`,
  and a revoked token goes on a list there that every replica checks. [Connecting to a shared
  server](../asking-with-an-llm/#connecting-to-a-shared-server) covers the sign-in.
- `GetDesign`, `ListDesigns` and `Ingest` return it as `routing_key`. The viewer page for a design
  carries it from the start, so the page's first request already names its design. The viewer sends
  it as the `X-Agni-Design` header on every request, its raw files and seed included, and so does
  `agni --remote`. A comparison goes where its open design goes.
- The router hashes that header. With ingress-nginx this is
  `nginx.ingress.kubernetes.io/upstream-hash-by: "$http_x_agni_design"`, a consistent hash, and the
  Helm chart sets it above one replica. A request naming no design, such as a page of the design
  list, hashes alike and reaches one replica. The hash keeps a design in one replica's caches, and
  nothing breaks without it: a replica answers a board's layers and keys from the snapshot the
  replica that handed them out stored (agni issue 2382). A replica that writes sweeps those
  records once their design is deleted, at start and hourly (agni issue 2395).

Replicas can start together on a fresh postgres database. Each one creates agni's tables as it
starts, and they take turns under one Postgres advisory lock, so the first makes the tables and the
rest find them. Before that, all but one replica failed with SQLSTATE 23505 and restarted (agni issue
2369). Datastore has no tables to make, and on sqlite the lock does nothing.

`make image kind-up exercise-multi-replica` runs the chart as three replicas on kind, over Postgres
and a SeaweedFS bucket. It checks that no agni pod restarts while the chart installs, each design's
requests reach one replica, a design reopens on another replica when its own is deleted, an `agni
login` started on one replica finishes on another, and each replica's diagnostics agree with `agni
trial --profile` within 20%.

## Keeping prepared answers in a store

Say a server restarts, or a second replica starts beside it. Each one reads every design again, and
the first person to open a design waits while its board is parsed and packed.
`serve --answers-store <url>` keeps those answers past the process (agni issue 2045). It takes a
`file://` URL naming a folder, created if absent, or a bucket, `s3://<bucket>/<prefix>`,
`gs://<bucket>/<prefix>` or `azblob://<account>/<container>/<prefix>`. A bucket signs in as
`--uploads` does, and `--s3-endpoint`, `--gcs-endpoint` and `--azblob-endpoint` point it at another
host. In a `--config` file the key is `answers_store`, and the Helm chart passes it the same way,
as `serve: {answers_store: s3://<bucket>/answers}`. The enterprise compose bundle sets it to
`file:///var/lib/agni/answers` in its data volume, and `AGNI_ANSWERS_STORE` in `.env` changes it.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --answers-store file:///srv/agni/answers
```

The store keeps a design's parse and derived design, its drawings, its board, the board's packed
rows, layers and keys, its catalogs of parts, and each stored design's parts manifest. The parts themselves sit under `parts/` in the
folder or prefix, each with a brotli copy, and the server sends them from there (see
[A design as parts](../../architecture/parts/)). With no `--answers-store`, the parts and the answers go in
temp folders the server removes when it stops. The cache then drops a parsed board once its parts
are written, and restores it for the next check rather than parsing it (agni issue 2297). Each entry records the content of every file its read touched. A
server restores an entry only when those files read the same now, so an edited design is read
again. An entry names its files by their paths on the server. A replica restores it when it mounts
the same folders at the same paths, and builds its own otherwise. A new pod over a bucket `--uploads`
rebuilds each design's folder from the blobs at the same path, and restores its answers (agni issue
2293). Each entry is also keyed by the build that wrote it, so a new release builds its own answers and never reads an older release's. A
plain `go build` from a dirty tree names no build and keeps nothing in the store, and `make agni`
stamps one.

With the flag set, or with `--parts`, which is on by default, a design written to `--store` is
prepared in the background. An upload, a link, an import, a sync and an added design all count. The
server ingests the design with its board and makes its board layers and schematic sheets into parts,
one design at a time, so the stores hold its answers before anyone opens it. A write that sets
`wait_prepared`, as `agni designs push` and `replace` do, answers once that is done, or after
`--prepare-wait`. Then
it drops the design from its own cache. Behind a router, the replica that took the write is rarely
the one the design's viewers reach, so it keeps none of the design, and the first open on any
replica restores it (agni issue 1827). Any other write answers before the preparing starts. A failed
preparation is logged, and the write stands. A design in a mounted folder is stored when someone
first opens it, unless its mount is an `--ingest-mount` (see [Azure Blob Storage](../server-designs/#azure-blob-storage)).

A design stored before parts existed, or packed by an earlier release, is prepared when the server
starts (agni issue 2274). The server logs `preparing designs/<id>, whose parts this version has not
made` for each one, and one replica does this for all of them.

With a bucket `--answers-store`, `--cache-parts-dir <dir>` keeps the server's local copy of each part
past a restart, so a restarted server sends the parts from disk (agni issue 2277). Point it at a
persistent volume. The Helm chart sets it to `/var/lib/agni/parts-cache` on its data volume.

Under `--parts=false`, the compressed bytes a server sends for a board's layers stay in
memory, and a restored server compresses each layer again the first time someone asks for it.

## Where a server's memory goes

`--pprof localhost:6060` serves Go's runtime profiles on a listener of its own. On a pod, forward
the port and ask for the heap:

```
kubectl port-forward pod/agni-0 6060:6060
go tool pprof -top http://localhost:6060/debug/pprof/heap
```

The profiles ask nobody who they are, and a heap profile shows what the server holds, so an address
off loopback is refused. `GOMEMLIMIT` makes Go collect sooner as the process nears it, but cannot
free what is still referenced, and a profile shows what references it. With `GOMEMLIMIT` unset,
`agni serve` sets the same limit to 90% of the container's cgroup memory limit, keeping at least
64 MiB below it, and says so on stderr (agni issue 2195). Without it Go collects only when the heap
doubles, and a server's peak ran three times its live heap.

Read the heap with `?gc=1` once no request is running. An answer the server has just sent stays live
for a short while, and on Jetson a check answer is about 10 MB. A reading taken right after a check
counts it, and it looks like memory the server keeps per viewer. Several viewers on one design share
one kept check run (agni issue 2122). Four Jetson viewers hold what two do.

## A work budget for served queries

A query that joins two large relations can run for minutes on a big board, and a shared server
answers everyone's queries from one process. `--query-budget <work>` stops any query, and any
query-backed rule a check or review runs, once it has done that much work. A query stopped this way
returns `resource_exhausted` naming the budget, and a rule stopped this way reports one inconclusive
finding saying so, since it never decided. A request can ask for a smaller budget with
`work_budget` and never for a larger one.

No budget is enforced by default, because the right number depends on the boards a deployment
serves. Instead the server logs every query costing more than `--query-budget-warn` (10,000,000
units by default) with the query and a budget ten times its cost, so a deployment can watch what
its users ask before choosing one.
This line is from the tutorial project's board with `--query-budget-warn 100`:

```
query cost: /agni.v1.webapi.QueryService/RunQuery spent 394 work units, over the 100 warning threshold; no budget is enforced, and --query-budget 3940 would allow ten times this cost: component.net(?a, ?n), component.net(?b, ?n) => ?a, ?b
```

One unit is one tuple a rule derives or one fact a lookup reads, and a circuit walk such as
`net.reaches` adds one for each connection it examines, so the number grows with the board. On a public 1,123-part sample board the heaviest shipped example query cost about one
million units. `agni query --format json` and the `RunQuery` response report what an answer cost
as `work`. A served request also stops when its caller goes away, which returns `canceled` rather
than an error about the request.

## Where a request's time goes

A slow request can say where its time went. `--slow-request <duration>` logs one line for every
request over it, naming the stage that took the most, the tier that answered each cached read, and
the slowest rules. A request that carried a routing key in `X-Agni-Design` names it as `routed
<key>`, so a replica's log says which design a slow request was routed by. These two lines are the tutorial project's board, asked twice with
`--slow-request 1ms`:

```
slow request: /agni.v1.webapi.CheckService/CheckDesign took 87ms, over 1ms; slowest stage resolve.overlay 44ms; cache model=built design=built board=built geometry=built; slowest rules profile/emmc-signal-missing 3ms, profile/spi_nor-signal-missing 3ms, dl/power-pin-mistyped 2ms, profile/pcie-signal-missing 2ms, profile/emmc-host-incomplete 2ms
slow request: /agni.v1.webapi.CheckService/CheckDesign took 29ms, over 1ms; slowest stage resolve.overlay 17ms; cache model=memory geometry=memory; slowest rules profile/emmc-signal-missing 2ms, profile/emmc-signal-dangling 1ms, profile/emmc-host-incomplete 1ms, gateway-profiles/can-host-incomplete 1ms, gateway-profiles/can-esd-missing 1ms
```

The second request found the model in memory, so it read nothing, and the cache column says so. If
a cache layer reads `built` on every request, the server is failing to keep that design. When
evaluating a query was the slowest stage, the line carries that query's plan as well.

Any client can ask for the same breakdown on a single request by sending an `Agni-Timing: 1` header
(`Agni-Timing: explain` adds each query's plan). The response then carries it in an `Agni-Timing`
header, as the `RequestTiming` message in protojson, and as a `Server-Timing` header. A browser's
network panel draws that header as a bar per stage. The breakdown travels in headers rather than in
the response, because a number that varied on every run would make every saved answer differ from
the last. The viewer asks for it when its address carries `?timing` (or `?timing=explain`) and logs
each request's breakdown to the console, and the browser engine answers it just as the server does.
The CLI's `--timing` on `check`, `query`, `trace` and `review` prints it from the same record, and
`query --explain` prints the plans alone.

To find which stage raised the memory peak, send `Agni-Timing: memory` instead, or open the page with
`?timing=memory`, or pass `--timing-memory` on the CLI. Each stage then carries the process's memory
as it ended, and each rule what it allocated.

Stages nest, so `build.model` includes the reads beneath it (`read.netlist`, `read.board`) and the
model it builds, and the stage list says when each started as well as how long it took.

A request that packs a board also lists each copper plane too large to triangulate whole (agni
2014). The packer cuts such a plane into cells, and `tiled_shapes` gives each one's layer, net,
vertex count, holes, cells, its largest cell and its time. Two numbers say tiling fell short.
`uncut` counts cells that no cut could split without crossing a hole, and each one costs what the
whole plane cost before. `slit_pairs` counts zero-width slits that the format's reader left in the
outline. The `--slow-request` line names a plane only when one of them is above zero, as
`tiling fell short on In2.Cu +3V3: 63507 vertices, 1169 holes, 42 cells, largest 10753, 31.8ms, 1 uncut`.
The packed board is kept, so only the request that packed it lists its planes.

`?timing` also times the drawing (agni issue 1331). Say a board lags when you pan it. Open the page
with `?timing`, open the board, and pan and zoom for a few seconds. Each drawing logs one line when
it opens a sheet and one more each time you stop moving it. Each line covers every pan since the
sheet opened, so the last one is enough. This one is Jetson's board on an M5 Pro, folded here one
key per line, though the console prints it on one.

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

`frame` is the time from one animation frame to the next one after an input, so it counts everything
the browser did to show that input. `draw` and `text` are what the WebGL drawing itself spent per
frame, in its draw calls and in moving its text layer. So when `frame` is far above `draw` plus `text`, the
browser spent the frame on layout and compositing, which on a board often means the text layer.
An SVG drawing reports `frame` and `scene.elements` alone. The line holds numbers, the renderer's
name and the GPU's name. It has no field that could carry a net name, a part or a sheet name, so a
line from a private board can go in a public issue. Send the request timings above with it, since a
slow first open shows up in those.
