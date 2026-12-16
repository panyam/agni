---
title: "Reading a design through its parts"
description: "How analysis reads a design from its parts: pure handles on decoded parts, one service per part kind that owns fetching and the budget, aggregates for a board or a schematic, and a run scope that holds what a rule run reads."
---

A server with an answers store runs every rule on a 10-layer pour board. A model built from one
parsed board would restore the whole board as one blob first, and that open peaked at about
1082 MiB, against 707 MiB for a cold parse (agni issue 2302). So analysis reads the board one part
at a time, as the viewer does ([A design as parts](../parts/)). The model is a facade over four
levels.

{{ includeFile "figures/reading-parts-levels.svg" }}

## Instances

`board.Layer(ctx, name)` returns a `model.Layer`, one copper layer's decoded part with its nets in
board order (`core/model/board.go`). Each `LayerNet` carries its net's `Rank` in the board, and each
piece its `Seq` in its net. A rule that sweeps a layer at a time breaks a tie by those, as a rule
reading the whole board breaks it by a piece's index. Copper-clearance reads the board this way.

A handle is a projection of the proto part under C8, and its reads are pure, so a rule behaves the
same on every host and in a test. The generated proto types get no methods of their own.

## Kind services

A kind service is `model.Parts[T]`. `Get` returns one decoded part, and `BatchGet` returns several,
fetched together, failing as a whole if one fails. A part is immutable under its ref, so there is no
update. Producers create parts (`service/partset.go`), and the cache and the sweep delete them.

| Part | Read through today |
|---|---|
| a layer's copper | `BoardPartsSource.Layers`, a `model.Parts[*geom.BoardLayerCopper]` keyed by layer name |
| the net index, drills, placements | one function each on `BoardPartsSource`, one part per board |
| a sheet | the service's `schematic` (`service/schematic.go`, agni issue 2334) |

A via joins several layers, so the drills part holds each via once.

| Host | A kind service reads |
|---|---|
| Server | parts from the store, lazily, pinned to the request that reads them, under the kind's share of `--cache-design-bytes` |
| Browser engine | planned, from the viewer's part cache (agni issue 2278). Today it reads the parsed board |
| CLI | the file it was given, parsed once and kept, since one run reads all of it |

## Aggregates

A `model.Board` holds its catalog of parts and no geometry, and answers a question across layers
through the kind services. `board.Net(ctx, n)` reads the net index for the layers the net touches,
batch-gets those layers, and reads the drills part for the net's vias. A board keeps the small index
and placements once read, and keeps no layer.

A schematic has the same shape over sheets (agni issue 2334). It holds the sheet catalog under one
layout.

- A question about one sheet's drawing, such as a packed sheet or a packed highlight, decodes that
  sheet's part alone.
- A question across every sheet reads the index part, where each ref-des, pin, net and bus is drawn.
  A check, report, review, query, diff, trace, walk or locate places its answers from it and decodes
  no sheet. The netlist's own sheet membership for a net still applies.

<details>
<summary>What the sheet index saved on Jetson</summary>

On Jetson, a server that drew every sheet and then ran a check holds no drawing, where it held
19.6 MiB by the cache's estimate. Its live heap after the check fell from 73.9 to 63.2 MiB, the same
in each of three runs (`agni trial --profile --viewers 1`), and the index part holds about 0.8 MiB.

</details>

## The design

A board net takes the schematic's name for the net with the same pads (agni issue 1946). Today the
`Board` over parts computes those renames once, from the placements part, when it first reads the
net index. `check.Model` is the facade over this level. A design-level handle that renames one net
on demand is planned, for when a rule or the browser engine needs it.

## The run scope

On a server, each check, query and review is one run (`service/partrun.go`). Each part read inside it
pins the part to the run, and the run releases its pins when it answers.

{{ includeFile "figures/reading-parts-run-scope.svg" }}

- The cache never evicts a part a run holds, and drops it when the last run holding it ends. A server
  holds no decoded layer between requests.
- A sheet takes a quarter of the budget, since a request holds one sheet at a time.
- A part past its kind's share is refused before it is decoded. The request answers
  `resource_exhausted` in place of its verdicts, and never loads and drops in a loop. A check keeps no rule's answer from a run that failed to read a part.
- On the full pour board a check's peak fell from 373 to 434 MiB to 306 to 326 MiB (`agni trial
  --profile`).

## A failed read

Every read on a `Board` takes the caller's context and returns an error, so a caller can tell a
board with no copper from one it could not read. A server fails a read when its store is unreachable
or its budget refuses a part.

- A rule wraps its body in `check.ReadsBoard`. On an error, the rule answers one inconclusive
  verdict, "could not read the board", in the shape a query rule's engine failure takes (agni issue
  540). A rule that can judge the copper it did read returns those verdicts instead.
- A query over a `board.*` relation, or a board builtin such as `board.part_distance`, fails with the
  read's error. The query source is a jaala `ns.ContextSource`, and a failed projection files
  nothing, so the next query reads the board again.
- `check.FailingBoardReads` makes a board's reads fail from the nth on.
  `TestEveryBoardRuleSaysWhenItCannotReadTheBoard` uses it to hold every rule that reads `board.*`,
  including one added later, to the first point.

## Not proto services

These levels are Go interfaces inside one process, and the browser engine runs the same Go in wasm.
The wire is `GetParts` and `/parts/{hash}`, as [A design as parts](../parts/) describes. A binding
can wrap the levels for another surface without growing the core.

## Order of work

Agni issue 2302 built the board side in three steps, and agni issue 2334 the schematic. The design
was discussed on agni issue 2196.

1. The `Board` aggregate over the parsed board. Every rule, relation and builtin that read the board
   moved onto it, with every result the same byte for byte (`TestBoardResultsMatchTheGoldenRecord`).
2. The analysis parts and the lazy server. `check.SplitBoard` cuts a board into the net index (with
   the zones and the layer table), one copper part per layer, the drills and the placements. Each
   piece keeps its place in its net's board order, so `WithBoardParts` rebuilds every net as the
   parsed board has it. With `--parts`, `agni serve` hands the check, query and review services a
   `BoardPartsReader`, which decodes each part into a design-cache entry keyed by its hash. Findings,
   locates and picks badge from the net index and placements, so no board is restored for them. The
   golden record runs every board through its parts too.
3. `Layer` handles, each kind's share enforced through the run's pins, and copper-clearance sweeping
   one layer at a time. The rules that still read every net through `Nets` decode every layer, and
   they move onto `Layer` one at a time.
