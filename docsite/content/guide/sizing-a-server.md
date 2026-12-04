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
at once on a fresh server that has read nothing. With `--format json` the report is a JSON document
for a script to read. Every field in the profile is a number or a word from a fixed list, so the
report can go into an issue or a ticket outside your network.

## Read the report

The profile adds three things to the trial's report.

The inputs line gives the bytes the design's analysis reads, with the board apart from the rest. It
also gives the pins the design's nets connect and the board's layers, parts, tracks, vias, zones and
pads.

The step table walks one viewer's open. Each row says how long the step took and how many bytes it
answered. `live` is the heap left after a collection, above the idle server's, and it shows what
the server keeps. `peak` is the most memory the Go runtime held from the OS at any 10 ms sample
during the step, idle server included, so it compares with a memory limit. The last three columns
count the step's cached reads by what answered them. `built` reads came from the files, `restored`
ones came from `--answers-store`, and `kept` ones were already in memory.

The viewers table gives the same two figures for several viewers at once, warm and cold. A line
under the steps gives the most resident memory the OS counted for the whole run. On Jetson it ran
about 20% above the steps' highest peak, since the peaks count only the Go runtime's memory.

One step builds the browser engine's seed. A server builds a seed for each design a request names,
in the background, so a page that analyses the design in the browser can start from it. Only a build
that can name its version does this, as a release does. A plain `go build` skips the step and says
so under the table.

## Sample boards

These are open-source boards from `make samples`, profiled with a build that warms seeds, as a
release does. Memory is in MiB.

| board | pins | board file | tracks and vias | one viewer, kept | one viewer, peak | 5 warm viewers, peak | 5 cold viewers, peak |
|---|---|---|---|---|---|---|---|
| jetson-cut | 62 | 0.2 | 599 | 4 | 42 | 60 | 75 |
| royalblue54L-feather | 366 | none | 0 | 6 | 56 | 86 | 98 |
| glasgow-revC3 | 1274 | 3.3 | 5131 | 32 | 97 | 170 | 192 |
| hackrf-one | 1681 | 4.4 | 4315 | 34 | 98 | 191 | 211 |
| cynthion | 1603 | 6.0 | 4273 | 36 | 106 | 189 | 225 |
| mnt-reform-motherboard30 | 2368 | 11.2 | 11035 | 59 | 155 | 326 | 340 |
| jetson-agx-thor-baseboard | 5426 | 80.9 | 25386 | 129 | 503 | 1907 | 1525 |

Three patterns hold across them.

- What a server keeps for one viewer grows with pins, about 24 KB a pin, within 6 MiB on every board.
- The peak of one cold open grows with the board file, about 41 MiB plus 5.4 times its bytes above
  the idle server, within 28 MiB.
- A viewer beyond the first keeps 1 to 4 MiB more on the small and mid boards. On Jetson each one
  keeps about 23 MiB more, and five warm viewers peak far above one. Every request that names a
  design re-reads and re-hashes its files to warm the seed, and Jetson's come to 92 MB. A build
  that warms no seed peaks at 485 MiB for the same five viewers. Agni issue 2122 tracks the fix.

## Choose a pod's memory

Start from the largest board the pod will serve. Profile it with `--viewers` set to how many people
open it at once, and take the cold row's peak. Then add the other boards the pod keeps open. For each
one, take `live` after its last step and add a few MiB per viewer. Leave the rest of the limit as
headroom for the cache. By default `--design-cache-bytes` bounds the cache at half the limit.

On the table above, a 2 GiB pod serving Jetson-sized boards fits one cold open of five viewers
with room for two or three more boards kept open. The same pod serving boards the size of
mnt-reform fits a cold open and about twenty more boards kept open. The multi-replica mission (agni
issue 2124) runs several such pods behind one ingress, with each design's viewers on one of them.
