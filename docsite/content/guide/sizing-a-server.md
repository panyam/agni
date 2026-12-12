---
title: "Sizing a server"
description: "Measure what serving your own boards costs agni serve, without sending us the boards, and choose a pod's memory from the report."
---

Say five engineers open the same large board at nine in the morning. The server parses the board
once and holds it for all five. While it parses, it needs several times the board file's size in
memory. Once the board is read, it keeps far less. A pod's memory limit has to cover that burst, not
only what the server keeps. `agni trial --profile` measures both on your own boards, and the report
it writes holds nothing from them (agni issue 2123).

## Run the profile

```bash
agni trial designs/<board> --profile --viewers 5 -o profile.md
```

The command starts the same server `agni serve` runs, on a loopback port inside its own process,
with nothing else to do. It opens the design as the viewer does on the server engine, one step at a
time, and measures each step. Then five viewers open it at once on that warm server, and five more
at once on a fresh server that has read nothing. Last, one viewer opens it on a fresh server that
restores it from an answers store another server filled, as a replica does when a router sends it a
design another replica prepared. With `--format json` the report is a JSON document
for a script to read. Every field in the profile is a number or a word from a fixed list, so the
report can go into an issue or a ticket outside your network.

## Read the report

The profile adds these to the trial's report.

The inputs line gives the bytes the design's analysis reads, with the board apart from the rest. It
also gives the pins the design's nets connect and the board's layers, parts, tracks, vias, zones and
pads. An IPC-2581 file holds both the design and the board, so it counts on both sides.

The step table walks one viewer's open. Each row says how long the step took and how many bytes it
answered. `live` is the heap left after a collection, above the idle server's, and it shows what
the server keeps. `peak` is the most memory the Go runtime held from the OS at any 10 ms sample
during the step, idle server included, so it compares with a memory limit. The last three columns
count the step's cached reads by what answered them. `built` reads came from the files, `restored`
ones came from `--answers-store`, and `kept` ones were already in memory. `built_layers` names
what a step built, such as `parse` or `packedboardkeys`, so a restarted server that should have
restored a read says which one it built (agni issue 2309).

The viewers table gives the same two figures for several viewers at once, warm and cold, and for
the one restoring viewer, with each run's built and restored reads. A line
under the steps gives the most resident memory the OS counted for the whole run. On Jetson it ran
about 20% above the steps' highest peak, since the peaks count only the Go runtime's memory.

After one viewer's open, a table gives what the server's kept reads hold, a line per kind, by the
cache's own estimate (agni issue 2198). `board` is the parsed board, `packedboardread` the packed
layers every open sends, and `model` what checks and queries read. A model reads the board the cache
keeps, so a `model's board copy` line means a second copy of the board, which an older server held
(agni issue 2195). The last line, `compressed answers`, is the server's cache of the board
layers it has sent and their brotli copies. Its bytes are measured, not estimated, and the profile
fetches the layers by GET, as the viewer does, so they reach it (agni issue 2207).

A line gives the board's size three ways. These are its files, its encoded size, and the heap it
holds once parsed. On a synthetic 112 MiB pour board those were 112, 71 and 451 MiB.

A table gives each packed board layer's bytes, vertices, primitives and labels, and another gives
each schematic sheet's drawing bytes and parts. A layer is named by its kind and place, such as
`copper 2` or `silk front`, and a sheet by its number, since their own names are the designer's.

A last table gives the work the viewer's **Measure** readout does on each cursor move over the board
(agni issue 2181). It counts the pads, vias, tracks, arcs and pours Measure reads, and each pour's
rings and vertices. Then it takes 4,096 cursor points on a grid over the board's edge. At each it
counts the features whose box holds the point, the pours among them, and the pour edges their tests
walk. A move tests every feature whose box holds the cursor, and a pour's test walks its outline's
edges and its holes' until one holds the cursor. So a board with large pours full of holes walks
many edges on every move. The tool's snap distance grows each box by a few pixels, so a move tests
at least this many. On the synthetic pour board, `tools/pourboard -meander 16 -parts`, each move
walked 432,030 pour edges, and the readout's handler took 1.8 to 3.1 ms at the 95th percentile.

One step builds the browser engine's seed. By default a server builds a seed for each design a
request names, in the background, so a page that analyses the design in the browser can start from
it. Only a build that can name its version does this, as a release does, and a plain `go build`
skips the step and says so under the table. The Helm chart runs its pods with `--warm-seeds=false`,
since its viewers read on the server engine, and `agni trial --profile --warm-seeds=false` measures
that.

## Sample boards

These are open-source boards from `make samples`, profiled with a build that warms seeds, as a
release does. Memory is in MiB.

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

These patterns hold across them.

- What a server keeps for one viewer grows with pins, about 24 KB a pin, within 6 MiB on every board.
- The peak of one cold open grows with the board file, about 48 MiB plus 3.1 times its bytes above
  the idle server, within 44 MiB.
- A viewer beyond the first keeps 1 to 4 MiB more on the small and mid boards, and about 4 MiB on
  Jetson. Five warm viewers on Jetson peak at 1.5 times one viewer's peak. Before agni issue 2122
  each request that named a design re-read and re-hashed its 92 MB of files, and the same five
  peaked at 1318 MiB.
- The seed borrows the board the server parsed for its viewers, so the board parses once, and it
  builds no check model, since a seed never holds one (agni issue 2129). Before that the seed parsed
  the board again, and a cold open of Jetson peaked at 453 MiB. The seed's own reading and packing
  still add about 90 MiB to Jetson's open, about 60 of it packing the board's layers. That is what
  `--warm-seeds=false` saves.

## Watch a running server

Say a pod is already serving your team, and you want to know whether its limit still fits. Start
`agni serve` with `--diagnostics`, and it appends JSON lines to a file every minute:

```bash
agni serve --diagnostics /var/log/agni/diagnostics.jsonl --diagnostics-interval 1m
```

`--diagnostics -` writes the lines to standard output. agni serve logs to standard error, so the
output carries nothing else, and `kubectl logs` collects it. The Helm chart does this when you set
`diagnostics.enabled: true`. Every field is a number or a word from a fixed list, as in the profile,
so a file of lines can go into a ticket outside your network.

Each interval writes one line with `"kind": "interval"` for the whole server:

- `live_bytes` is the heap after a collection, idle server included, and `idle_live_bytes` is the
  same reading taken as the server started.
- `peak_bytes` is the most memory the Go runtime held from the OS at any sample in the interval.
- `cache_held_bytes` is what the kept reads hold by estimate, against `cache_budget_bytes`
  (`--cache-design-bytes`). `evictions` and `refusals` count the reads dropped to make room and the
  reads refused because they could not fit.
- `cache_kinds` splits `cache_held_bytes` by the kind of read, with the names the profile's held
  table uses, such as `parse`, `model` or `geometry` for a whole drawing (agni issue 2342). A kind
  that holds nothing is left out. A server with parts that has run a check holds no `geometry`.
- `parts_held_bytes` is what the server's store of board parts holds in memory, apart from the cache
  and its budget. `agni serve` keeps its parts on disk, beside `--answers-store` or in a temp folder,
  so it reads 0 there. Count that disk too. The full pour board, a 40 MB file, takes 49 MB of
  parts and 6.2 MB of brotli copies (see [A design as parts](../../architecture/parts/)).
- `cpu_ns` is the CPU time the process used over the interval, user and system together, as the OS
  counts it. Divide it by `interval_ns` for the cores the server kept busy.
- `schematic_rereads` counts the EDIF schematic reads that parsed their file twice. The read builds
  each page as it closes, and it starts over as one tree when a guess about a later part of the file
  turns out wrong. A count that keeps rising means some exports pay two parses and the whole tree.

It also writes one line with `"kind": "design"` for each design a request touched in the interval:

- `design` is a number. agni hashes the design's name, or where its netlist lives for a design in a
  mounted folder, with a key and keeps 48 bits. Give every replica the same key with
  `--diagnostics-key-file`, and each replica numbers a design alike, so you can join their lines.
  Without the key, nobody can tell which design a number stands for. With no key file, each process
  draws its own key. The number is also the design's routing key, so behind a router one replica
  writes each design's lines.
- `first_read` marks the interval in which this server first read the design.
- `inputs`, `pins`, `parts`, `nets` and `board` give the design's shape, as in the profile.
- `held_bytes` is what the server keeps of the design, the bytes the cache's budget counts.
- `viewers` counts the snapshots that asked for the design. Each viewer has its own snapshot.
- `steps` gives, for each viewer step, how many requests ran, how many failed, their total and
  slowest time, and how many cached reads were built, restored or kept.

A design line has no heap figure of its own. A server answers several requests at once, so a heap
change during one request counts its neighbours' allocations too. `held_bytes` is the design's
share, and `agni trial --profile` measures the heap step by step on a quiet server.

`make exercise-multi-replica` checks the two against each other. On each sample board, the live
heap a running server reports above idle comes within 9% of the profile's figure for one viewer.

## Send the numbers to a collector

Say your team already runs an OpenTelemetry collector, in front of Grafana, Prometheus or Datadog.
Start `agni serve` with `--otel`, and it sends the same numbers there over OTLP/HTTP, with a trace
for each request (agni issue 2145):

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318 agni serve --otel
```

`--otel` turns the export on, and the standard `OTEL_*` variables say the rest. With no endpoint it
sends to `localhost:4318`. `OTEL_TRACES_SAMPLER` picks which requests trace, every one by default.
`OTEL_SERVICE_NAME` and `OTEL_RESOURCE_ATTRIBUTES` add to the resource, which agni names
`agni-serve` with its version. It works with or without `--diagnostics`, and the metrics change
once every `--diagnostics-interval`. The Helm chart does this when you set `otel.enabled: true`,
and `otel.endpoint` names the collector.

The metrics read the lines above, so the collector and a file agree:

- The interval line's figures are gauges: `agni.server.heap.live`, `agni.server.heap.idle`,
  `agni.server.memory.peak`, `agni.server.cache.held`, `agni.server.cache.budget`,
  `agni.server.cache.held_by_kind` and `agni.server.parts.held`, in bytes.
- Its counts run on as counters: `agni.server.requests`, `agni.server.cache.evictions`,
  `agni.server.cache.refusals`, `agni.server.schematic.rereads` and `agni.server.cpu.time`.
- A design line gives `agni.design.held` and `agni.design.viewers`, and per viewer step
  `agni.design.requests`, `agni.design.requests.failed` and `agni.design.request.time`. Each
  carries `agni.design`, the same keyed number as the line.

Each request is a span named for its procedure, such as `/agni.v1.webapi.CheckService/CheckDesign`.
Each stage it timed is a child span, such as `build.parse` or `rules`, and each cached read an event
with its cache kind and the tier that answered it. A failed request carries its connect code and no
message, since an error's text can name a file.

Nothing sent names a design. Every attribute is a number or a word from a fixed list: agni's
procedures, its stage names, the cache kinds, the tiers, the viewer steps and the connect codes. A
word outside the lists reads `other`. Rule names, queries and the files a read touched are not sent,
since a team writes its own rules and queries.

## Tap a server from your own machine

Say the server runs somewhere that cannot reach your laptop, and you want its numbers in your own
Grafana while you demo or debug. `--otel` pushes, so it needs a collector the server can reach.
Start the server with `--telemetry` instead, or as well, and it serves a tap that your machine
connects to (agni issue 2352):

```bash
agni serve --telemetry localhost:9464
```

On your machine, start Grafana and relay the tap into it. In an agni checkout, `make lgtm` starts
the one local Grafana stack every goapplib app shares, if it isn't running, and loads agni's
dashboard into its `agni` folder (goapplib#340):

```bash
make lgtm
agni telemetry tap --server http://localhost:9464 --to http://localhost:4318
```

`agni telemetry tap` connects to the tap and posts each metric export and span batch to the stack's
collector, as a server with `--otel` would. Grafana at localhost:3000 then shows them under the
service `agni-serve`, and the dashboard "agni server" plots the heap, the cache by kind, requests
and time per viewer step, and the requests' traces. A server you run with `--otel` on the same
machine sends there directly, with `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318`.
It reconnects when the server restarts, and runs until you stop it. The tap sends metrics every
`--diagnostics-interval`, so pass a short one, such as `10s`, for a demo.

The tap listens on a port of its own, as `--pprof` does, and nothing it sends names a design, so it
may bind an address other than loopback. With no client connected, the server encodes nothing for
it. A client that reads too slowly loses frames rather than slowing the server.

A tap shows one process, so it suits a laptop or a single server. A Helm deployment serves no tap
on its pods. Set `telemetryHub.enabled: true` instead, and the chart runs goapplib's telemetry hub
beside the pods (goapplib#341). Every pod pushes to the hub, which serves one tap for all of them:

```bash
kubectl port-forward svc/<release>-telemetry 9464
```

Then `agni telemetry tap --server http://localhost:9464` shows every pod, split by `k8s.pod.name`
and by `agni.role`. Each pod names itself from its host, and its role, with no env from the chart,
so a platform's own chart gets the same split (agni issue 2377). `telemetryHub.upstream` also forwards each pod's
telemetry to a collector of yours, such as a Datadog agent.

The hub runs from agni's own image, as `agni telemetry hub`, so a registry that approves images one
at a time needs nothing new for it (agni issue 2366). Set `telemetryHub.image.repository` to
`ghcr.io/panyam/goapplib-otelhub` to run goapplib's smaller hub image instead.

`--otel` and `--telemetry` send a log record of fixed words for each request that fails, with its
procedure and connect code. They send one for each request that takes longer than `--slow-request`
too, with its procedure, time and slowest stage (agni issue 2360). Each record is linked to its
request's trace, and the dashboard's last panel lists them.

agni's own log lines still go to standard error in full. Once export starts, each also goes out as a
log record whose body is the line's format, such as `poll: synced %s (%s)`, with none of its values
(agni issue 2362). The values name files and designs, so they stay on standard error. A line that
starts with `note:` goes at warning level. A line another package formats first goes out with the
body `agni serve wrote a line from another package`, so a collector still counts it. Lines written
before export starts, such as the Go collector's memory limit, go only to standard error.

## Size ingest and serving apart

One process that both prepares a design and serves it shares one Go heap between the two, so the
build's peak hides what serving costs. `agni trial designs/<board> --profile --roles` runs them as two
`agni serve` processes over one set of temp stores, as a deployment that splits them would (agni
issue 2265). The ingest process takes the design's folder through `--ingest-mount` and prepares its
parts, then stops. A serve process starts over the same stores with no mount, so it reads only what
ingest wrote, and a viewer walks the stored design on it, then runs a check. Each process writes its
own `--diagnostics` lines, and the report gives each its own row:

| process | pour board, peak | Jetson, peak | what it built |
|---|---|---|---|
| ingest | 340 MiB | 235 MiB | the design's parts |
| serve, viewing | 144 MiB | 96 MiB | nothing |
| serve, after a check | 402 MiB | 163 MiB | the model and the analysis parts |

A replica that serves viewers alone peaks at about two fifths of what ingest needs. A check on it
still builds the engine's model from the board, which agni issue 2302 moves onto parts.
`agni serve --role ingest` and `--role serve` run a deployment this way, and the Helm chart's
`ingest.enabled` sizes the two apart, with `ingest.resources` for the ingest pods and `resources`
for the serve pods (agni issue 2331). The report
names every cache layer the serve process built rather than restored, so a layer there is a place
serving still reads the design.

## Choose a pod's memory

Start from the largest board the pod will serve. Profile it with `--viewers` set to how many people
open it at once, and take the cold row's peak. Then add the other boards the pod keeps open. For each
one, take `live` after its last step and add a few MiB per viewer. Leave the rest of the limit as
headroom for the cache. By default `--cache-design-bytes` bounds the cache at half the limit.

On the table above, a 2 GiB pod serving Jetson-sized boards with `--warm-seeds=false` fits a cold
open of five viewers with room for about ten more boards kept open. The same pod serving boards the size of
mnt-reform fits a cold open and about twenty more boards kept open. The multi-replica mission (agni
issue 2124) runs several such pods behind one ingress, with each design's viewers on one of them.
