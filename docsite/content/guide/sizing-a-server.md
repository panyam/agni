---
title: "Sizing a server"
description: "Measure what serving your own boards costs agni serve, without sending us the boards, and choose a pod's memory from the report."
---

Say five engineers open the same large board at nine in the morning. The server parses the board
once and holds it for all five. While it parses, it needs several times the file's size in memory.
Once the board is read, it keeps far less. A pod's memory limit has to cover the burst.
`agni trial --profile` measures both on your own boards, and its report holds nothing from them
(agni issue 2123).

{{ includeFile "figures/sizing-peak-and-kept.svg" }}

## Run the profile

```bash
agni trial designs/<board> --profile --viewers 5 -o profile.md
```

It starts the `agni serve` server on a loopback port in its own process, and opens the design four
ways:

1. One viewer opens it step by step, as the viewer does on the server engine.
2. Five viewers open it at once on that warm server.
3. Five viewers open it at once on a fresh server that has read nothing.
4. One viewer opens it on a fresh server that restores it from another server's answers store, as a
   replica does behind a router.

`--format json` writes the report as JSON for a script. Every field is a number or a word from a
fixed list, so the report can go into a ticket outside your network.

## Read the report

The profile adds these sections to the trial's report.

| Section | What it gives |
|---|---|
| inputs | bytes read, board apart, pins, and the board's layers, parts, tracks, vias, zones and pads |
| steps | one viewer's open, a row per step |
| viewers | several viewers, warm and cold, and the restoring viewer |
| resident | the most resident memory the OS counted for the run |
| held | what the kept reads hold after one open, by kind |
| board size | the board's files, encoded size, and parsed heap |
| layers, sheets | each board layer's bytes, vertices, primitives and labels, and each sheet's bytes and parts |
| Measure | the work the **Measure** readout does per cursor move |

An IPC-2581 file counts on both sides of the inputs line, since it holds the design and the board.

The steps table has these columns:

- The step's time and the bytes it answered.
- `live` is the heap after a collection, above the idle server's. It shows what the server keeps.
- `peak` is the most memory the Go runtime held from the OS at any 10 ms sample, idle server
  included. Compare it with a memory limit.
- `built`, `restored` and `kept` count cached reads answered from the files, from
  `--answers-store`, and from memory.
- `built_layers` names what a step built, such as `parse` or `packedboardkeys`. On a restarted
  server it names a read that should have been restored (agni issue 2309).

On Jetson the resident line ran about 20% above the highest peak, since the peaks count only the Go
runtime's memory.

The held table uses the cache's own estimate (agni issue 2198).

- `board` is the parsed board.
- `packedboardread` is the packed layers every open sends.
- `model` is what checks and queries read.
- A `model's board copy` line means the model holds a second copy of the board. An older server did
  this (agni issue 2195).
- `compressed answers` is the cache of sent board layers and their brotli copies, measured rather
  than estimated. The profile fetches the layers by GET, as the viewer does (agni issue 2207).

On a synthetic 112 MiB pour board, the board size line read 112, 71 and 451 MiB. A layer is named by
kind and place, such as `copper 2`, and a sheet by number, since the designer chose their names.

### The Measure table

The Measure table counts the features Measure reads, and each pour's rings and vertices (agni issue
2181). At 4,096 grid points over the board, it counts the features whose box holds the point, and
the pour edges their tests walk. A pour's test walks its outline and holes, so large pours full of
holes cost many edges per move. The snap distance grows each box, so a real move tests at least this
many. On the pour board, `tools/pourboard -meander 16 -parts`, each move walked 432,030 pour edges,
in 1.8 to 3.1 ms at the 95th percentile.

### The seed step

One step builds the browser engine's seed, which a server builds in the background for each design
a request names. Only a versioned build, such as a release, does this. A plain `go build` skips it
and says so. The Helm chart runs pods with `--warm-seeds=false`, since its viewers use the server
engine, and `agni trial --profile --warm-seeds=false` measures that.

## Sample boards

These are open-source boards from `make samples`, profiled with a build that warms seeds. Memory is
in MiB.

| board | pins | board file | tracks and vias | one viewer, kept | one viewer, peak | 5 warm viewers, peak | 5 cold viewers, peak |
|---|---|---|---|---|---|---|---|
| jetson-cut | 62 | 0.2 | 599 | 4 | 42 | 59 | 75 |
| royalblue54L-feather | 366 | none | 0 | 6 | 52 | 71 | 93 |
| glasgow-revC3 | 1274 | 3.3 | 5131 | 32 | 93 | 144 | 191 |
| hackrf-one | 1681 | 4.4 | 4315 | 33 | 94 | 162 | 223 |
| cynthion | 1603 | 6.0 | 4273 | 37 | 102 | 180 | 212 |
| mnt-reform-motherboard30 | 2368 | 11.2 | 11035 | 59 | 147 | 235 | 350 |
| jetson-agx-thor-baseboard | 5426 | 80.9 | 25386 | 127 | 333 | 487 | 1032 |
| jetson-agx-thor-baseboard, `--warm-seeds=false` | 5426 | 80.9 | 25386 | 109 | 244 | 462 | 576 |

- What a server keeps for one viewer grows with pins, about 24 KB a pin, within 6 MiB on every
  board.
- One cold open peaks at about 48 MiB plus 3.1 times the board file's bytes above the idle server,
  within 44 MiB.
- Each viewer beyond the first keeps 1 to 4 MiB more. Five warm viewers on Jetson peak at 1.5 times
  one viewer's peak.
- The seed reuses the board the server parsed for its viewers, and builds no check model (agni issue
  2129). Its own reading and packing still add about 90 MiB to Jetson's open, about 60 of it for
  packing the board's layers. `--warm-seeds=false` saves that.

## Watch a running server

Say a pod already serves your team, and you want to know whether its limit still fits. Start
`agni serve` with `--diagnostics`, and it appends JSON lines to a file every minute:

```bash
agni serve --diagnostics /var/log/agni/diagnostics.jsonl --diagnostics-interval 1m
```

`--diagnostics -` writes the lines to standard output. agni serve logs to standard error, so
`kubectl logs` collects only the lines. The Helm chart does this with `diagnostics.enabled: true`.
Every field is a number or a word from a fixed list, as in the profile.

{{ includeFile "figures/sizing-telemetry-routes.svg" }}

Each interval writes one line with `"kind": "interval"` for the whole server:

| Field | What it reads |
|---|---|
| `live_bytes` | the heap after a collection, idle server included |
| `idle_live_bytes` | the same reading, taken as the server started |
| `peak_bytes` | the most memory the Go runtime held from the OS at any sample in the interval |
| `cache_held_bytes` | what the kept reads hold by estimate |
| `cache_budget_bytes` | the cache's budget, `--cache-design-bytes` |
| `evictions`, `refusals` | reads dropped to make room, and reads refused because they could not fit |
| `cache_kinds` | `cache_held_bytes` by kind, with the held table's names such as `parse`, `model` or `geometry` (agni issue 2342) |
| `parts_held_bytes` | what the store of board parts holds in memory, apart from the cache |
| `cpu_ns` | the CPU time the process used over the interval, user and system |
| `schematic_rereads` | EDIF schematic reads that parsed their file twice |

- `cache_kinds` leaves out empty kinds. A server with parts that has run a check holds no
  `geometry`.
- `agni serve` keeps parts on disk, beside `--answers-store` or in a temp folder, so
  `parts_held_bytes` reads 0. Count that disk. The 40 MB pour board takes 49 MB of parts and 6.2 MB
  of brotli copies ([A design as parts](../../architecture/parts/)).
- `cpu_ns` divided by `interval_ns` gives the cores the server kept busy.
- An EDIF read builds each page as it closes, and starts over as one tree when a guess about the
  file turns out wrong. A rising `schematic_rereads` means some exports cost two parses.

It also writes one line with `"kind": "design"` for each design a request touched:

| Field | What it reads |
|---|---|
| `design` | a 48-bit keyed hash of the design's name, or of its netlist's place in a mounted folder |
| `first_read` | true in the interval this server first read the design |
| `inputs`, `pins`, `parts`, `nets`, `board` | the design's shape, as in the profile |
| `held_bytes` | what the server keeps of the design, the bytes the cache's budget counts |
| `viewers` | the snapshots that asked for the design, one per viewer |
| `steps` | per viewer step, requests run and failed, total and slowest time, and reads built, restored or kept |

Without the key, nobody can tell which design a number stands for. Each process draws its own key,
unless you give every replica the same one with `--diagnostics-key-file`. Then replicas number a
design alike, and you can join their lines. The number is also the design's routing key, so behind a
router one replica writes each design's lines.

A design line has no heap figure, since concurrent requests share the heap. Use `held_bytes`, and
`agni trial --profile` for step-by-step heap on a quiet server. `make exercise-multi-replica` compares
the two. On each sample board, a running server's live heap above idle comes within 9% of the
profile's one-viewer figure.

## Send the numbers to a collector

Say your team runs an OpenTelemetry collector in front of Grafana, Prometheus or Datadog. Start
`agni serve` with `--otel`, and it sends the same numbers there over OTLP/HTTP, with a trace for
each request (agni issue 2145):

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318 agni serve --otel
```

- The standard `OTEL_*` variables say the rest. With no endpoint it sends to `localhost:4318`.
- `OTEL_TRACES_SAMPLER` picks which requests trace, every one by default.
- `OTEL_SERVICE_NAME` and `OTEL_RESOURCE_ATTRIBUTES` add to the resource. agni names it
  `agni-serve` with its version.
- It works with or without `--diagnostics`. The metrics change once every `--diagnostics-interval`.
- The Helm chart does this with `otel.enabled: true`, and `otel.endpoint` names the collector.
- `agnids serve` and `agnids params serve` take `--otel` too, and send a span per request named
  by its route or RPC, never by a datasheet or part. The chart passes it to the datasheet pods
  whenever it passes it to agni's (agni issue 2515).

The metrics read the diagnostics lines, so the collector and a file agree:

| From | Metrics |
|---|---|
| the interval line, as gauges in bytes | `agni.server.heap.live`, `agni.server.heap.idle`, `agni.server.memory.peak`, `agni.server.cache.held`, `agni.server.cache.budget`, `agni.server.cache.held_by_kind`, `agni.server.parts.held` |
| the interval line, as counters | `agni.server.requests`, `agni.server.cache.evictions`, `agni.server.cache.refusals`, `agni.server.schematic.rereads`, `agni.server.cpu.time` |
| a design line | `agni.design.held`, `agni.design.viewers`, and per viewer step `agni.design.requests`, `agni.design.requests.failed`, `agni.design.request.time` |

Each design metric carries `agni.design`, the same keyed number as the line.

Each request is a span named for its procedure, such as `/agni.v1.webapi.CheckService/CheckDesign`.
Each timed stage is a child span, such as `build.parse` or `rules`. Each cached read is an event with
its cache kind and tier. A failed request carries its connect code and no message, since an error's
text can name a file.

Nothing sent names a design. Every attribute is a number or a word from a fixed list of procedures,
stage names, cache kinds, tiers, viewer steps and connect codes. Any other word reads `other`. Rule
names, queries and file names are not sent.

## Tap a server from your own machine

Say the server cannot reach your laptop, and you want its numbers in your own Grafana for a demo.
`--otel` pushes, so it needs a collector the server can reach. Start the server with `--telemetry`
instead, or as well, and it serves a tap your machine connects to (agni issue 2352):

```bash
agni serve --telemetry localhost:9464
```

On your machine, in an agni checkout, start Grafana and relay the tap into it. `make lgtm` starts
goapplib's shared local Grafana stack and loads agni's dashboard (goapplib#340).

```bash
make lgtm
agni telemetry tap --server http://localhost:9464 --to http://localhost:4318
```

- `agni telemetry tap` posts the server's metrics and spans to the stack's collector, as `--otel`
  would. It reconnects when the server restarts, and runs until you stop it.
- Grafana at localhost:3000 shows them under `agni-serve`. The "agni server" dashboard plots the
  heap, the cache by kind, requests and time per viewer step, and the traces.
- A local server with `--otel` can send there directly, with
  `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318`.
- The tap sends metrics every `--diagnostics-interval`. Pass a short one, such as `10s`, for a demo.

The tap listens on its own port, as `--pprof` does, and may bind beyond loopback. With no client
connected, the server encodes nothing. A slow client loses frames rather than slowing the server.

### On Helm, through the hub

A tap shows one process, and a Helm deployment serves no tap on its pods. Set
`telemetryHub.enabled: true`, and the chart runs goapplib's telemetry hub beside the pods
(goapplib#341). Every pod pushes to the hub, and the hub serves one tap for all of them:

```bash
kubectl port-forward svc/<release>-telemetry 9464
```

- `agni telemetry tap --server http://localhost:9464` then shows every pod, split by `k8s.pod.name`
  and `agni.role`. Each pod names itself and its role from its host, with no env from the chart, so
  a platform's own chart gets the same split (agni issue 2377).
- `telemetryHub.upstream` also forwards each pod's telemetry to a collector of yours, such as a
  Datadog agent.
- The hub runs from agni's own image, as `agni telemetry hub`, so a registry that approves images
  one at a time needs nothing new (agni issue 2366). Set `telemetryHub.image.repository` to
  `ghcr.io/panyam/goapplib-otelhub` for goapplib's smaller hub image.

### Log records

`--otel` and `--telemetry` send a log record of fixed words for each failed request, with its
procedure and connect code. They send one for each request slower than `--slow-request` too, with
its procedure, time and slowest stage (agni issue 2360). Each record links to its request's trace,
and the dashboard's last panel lists them.

agni's own log lines still go to standard error in full. Once export starts, each also goes out as a
record whose body is the line's format, such as `poll: synced %s (%s)`, with none of its values
(agni issue 2362). The values name files and designs.

- A line that starts with `note:` goes at warning level.
- A line another package formats first goes out with the body
  `agni serve wrote a line from another package`, so a collector still counts it.
- Lines written before export starts, such as the Go collector's memory limit, go only to standard
  error.

## Size ingest and serving apart

One process that prepares and serves a design hides the serving cost under the build's peak.
`agni trial designs/<board> --profile --roles` runs two `agni serve` processes over one set of temp
stores, as a split deployment would (agni issue 2265).

1. The ingest process takes the design's folder through `--ingest-mount`, prepares its parts, and
   stops.
2. A serve process starts over the same stores with no mount, so it reads only what ingest wrote.
3. A viewer walks the stored design on it, then runs a check.

Each process writes its own `--diagnostics` lines and gets its own row:

| process | pour board, peak | Jetson, peak | what it built |
|---|---|---|---|
| ingest | 340 MiB | 235 MiB | the design's parts |
| serve, viewing | 144 MiB | 96 MiB | nothing |
| serve, after a check | 402 MiB | 163 MiB | the model and the analysis parts |

A serve-only replica peaks at about two fifths of what ingest needs. A check on it still builds the
model from the board (agni issue 2302). The report names every cache layer the serve process built
rather than restored.

`agni serve --role ingest` and `--role serve` run a deployment this way. The Helm chart's
`ingest.enabled` sizes the two apart, with `ingest.resources` for the ingest pods and `resources` for
the serve pods (agni issue 2331).

## Choose a pod's memory

1. Profile the largest board the pod will serve, with `--viewers` set to how many people open it at
   once. Take the cold row's peak.
2. For each other board the pod keeps open, add its `live` after the last step, plus a few MiB per
   viewer.
3. Leave the rest of the limit as headroom for the cache. By default `--cache-design-bytes` bounds
   the cache at half the limit.

On the sample table, a 2 GiB pod serving Jetson-sized boards with `--warm-seeds=false` fits a cold
open of five viewers and about ten more boards kept open. With boards the size of mnt-reform, it
fits a cold open and about twenty more. The multi-replica mission (agni issue 2124) runs several such
pods behind one ingress, with each design's viewers on one of them.
