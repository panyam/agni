---
title: "Reading a design through its parts"
description: "How analysis reads a design from its parts: pure handles on decoded parts, one service per part kind that owns fetching and the budget, aggregates for a board or a schematic, and a run scope that holds what a rule run reads."
---

A server with an answers store runs every rule on a 10-layer pour board. The rules ask `check.Model`
for whole slices, such as `BoardNets()`, and the model builds all of them from one parsed board. So
the server restores the whole board as one blob before the first rule runs, and on the pour board
that open peaks at about 1082 MiB, against 707 MiB for a cold parse of the file (agni issue 2302).
The viewer already reads the same board one part at a time ([A design as parts](../parts/)).

This page describes how analysis reads a design through its parts as well. The model becomes a facade
over four levels. Each level answers one kind of question, and only one level fetches anything.

| Level | Example | Holds | Fetches |
|---|---|---|---|
| Instance | `layer.FeaturesNear(box)` | one decoded part | nothing |
| Kind service | `Layers.Get(ref)`, `Layers.BatchGet(refs)` | every part of one kind, across designs | parts, from its host's source |
| Aggregate | `board.Net("GND")` | the catalog of one board or schematic | through kind services |
| Design | `design.BoardNameFor(net)` | a board and its schematics together | through aggregates |

## Instances

A `Layer` is one copper layer's decoded part, plus what is built from it, such as a spatial index.
Its methods are pure, so a rule that reads a layer behaves the same on every host and in a test.
`board.Layer(name)` returns one, with each net's rank in the board and each piece's place in its net.
A rule that sweeps the board a layer at a time breaks a tie by those, as a rule reading the whole
board breaks it by a piece's index. Copper-clearance reads the board this way. A
handle is a projection of the proto part under C8. The proto stays the storage and wire contract,
and the generated types get no methods of their own.

## Kind services

Each part kind has one service: `Layers`, `Drills`, `NetIndexes` and `Sheets`. A via joins
several layers, so `Drills` stores each via once, and a layer asks it for the vias that span it.

A kind service creates, reads and deletes its parts, and reads them in batches.

- **Create.** A producer writes a part when the design is written (`service/partset.go`).
- **Get** returns one handle, decoding the part on a miss.
- **BatchGet** returns several handles, fetched in parallel, for a question that spans layers.
- **Delete.** The cache evicts a kind's parts under the kind's share of the budget, and the store's
  sweep removes a part no manifest names.

A part is immutable under its hash, so a kind service has no update. A changed layer is a new part.

The host chooses where a kind service reads from. The rules, the handles and the aggregates are the
same on every host.

| Host | A kind service reads |
|---|---|
| Server | parts from the store, lazily, held for the request that reads them, under the kind's share of `--cache-design-bytes` |
| Browser engine | parts from the browser's part cache (agni issue 2278), under a tab's budget |
| CLI | the file it was given, parsed once and kept, since one run reads all of it |

A server may still read a small board eagerly, so a board like Jetson behaves as it did before parts.

## Aggregates

A `Board` holds its catalog of parts and no geometry. It answers a question across layers by asking
the kind services. `board.Net(n)` reads the net index to find the layers the net touches, batch-gets
those layers, and asks `Drills` for the net's vias.

A `Schematic` has the same shape over `Sheets` (`service/schematic.go`, agni issue 2334). It holds
the sheet catalog under one layout. A question about one sheet's drawing, such as a packed sheet or
a packed highlight, decodes that sheet's part alone. A question across every sheet reads the index
part instead: where each ref-des, pin, net and bus is drawn, and each part's first placement. The
sheets' producer cuts the index from the drawing once, when it writes the sheet parts. A check,
report, review, query, diff, trace, walk or locate places its answers on sheets from the index, and
decodes no sheet. The netlist's own sheet membership for a net still applies when the index is read,
as it did over the drawing. On Jetson, a server that drew every sheet and then ran a check holds no
drawing, where it held 19.6 MiB by the cache's estimate. Its live heap after the check fell from
73.9 to 63.2 MiB, the same in each of three runs (`agni trial --profile --viewers 1`), and the index
part holds about 0.8 MiB by the cache's estimate.

## The design

Some questions need a board and a schematic together. A board net takes the schematic's name for the
net with the same pads (agni issue 1946). At the design level that rename asks for one net's pads when
a rule needs the net's name, rather than walking the whole board when the model is built. `check.Model`
is the facade over this level, so rules keep reading through the model.

## The run scope

On a server, each check, query and review is one run (`service/partrun.go`). Each part read inside it
pins the part to the run, and the run releases its pins when it answers. The cache never evicts a
part a run holds, so a run whose rules read one layer several times decodes it once. When the last
run holding a part ends, the cache drops it, so a server holds no decoded layer between requests.
On the full pour board a check decodes its parts 16 times rather than 51. Its peak fell from between
373 and 434 MiB to between 306 and 326 MiB (`agni trial --profile`, agni issue 2302).

Each kind's parts may pin at most its share of `--cache-design-bytes`: the board's half, and a
schematic's sheets a quarter, since a request holds one sheet at a time. `cache.design.board_share`
and `cache.design.sheets_share` in serve.yaml set them, and each is checked on its own. So a check on a
large board leaves room for every other read. A part that would take its kind's pins past the share
is refused before it is decoded, and the request answers `resource_exhausted` in place of its verdicts. It never loads
and drops in a loop. A check keeps no rule's answer from a run that failed to read a part. No level
tracks lifetimes on its own.

## A failed read

Every read on a `Board` takes the caller's context and returns an error, so a caller can tell a board
with no copper from a board it could not read. A local run almost never fails one, and a server can
fail one when its store is unreachable or its budget refuses a part.

- A rule wraps its body in `check.ReadsBoard`. When the body returns an error, the rule answers one
  inconclusive verdict, "could not read the board", in the shape a query rule's engine failure takes
  (agni issue 540). A rule that can judge the copper it did read returns those verdicts instead.
- A query over a `board.*` relation, and a board builtin such as `board.part_distance`, fails with the
  read's error. The query source is a jaala `ns.ContextSource`, and a failed projection files nothing,
  so the next query reads the board again.
- `check.FailingBoardReads` makes a board's reads fail from the nth on.
  `TestEveryBoardRuleSaysWhenItCannotReadTheBoard` uses it to hold every rule that reads `board.*` to
  the first point, and a board rule added later is held to it too.

## Not proto services

These levels are Go interfaces inside one process, and the browser engine runs the same Go in wasm.
The wire stays as [A design as parts](../parts/) describes it, `GetParts` and `/parts/{hash}`. A
binding can wrap the levels for another surface, while the core stays small.

## Order of work

Agni issue 2302 builds the `Board` aggregate, the `Layers`, `Drills` and `NetIndexes` kind services
and the run scope, in three steps.

1. The `Board` aggregate over the board parsed today, with its nets served by one kind service
   (`model.Parts`) keyed by net name. Every rule, relation and builtin that read the board moves onto
   it, and every result stays the same, byte for byte (`TestBoardResultsMatchTheGoldenRecord`).
2. The analysis parts and the lazy server. `check.SplitBoard` cuts a board into the net index,
   with the zones and the layer table, one copper part per layer, the drills and the placements.
   Each chord and shape keeps its place in its net's board order, so `WithBoardParts` rebuilds every
   net as the parsed board has it. The board producer writes these parts beside the viewer's. With
   `--parts`, `agni serve` hands the check, query and review services a `BoardPartsReader`, and
   their models read the parts, each decoded into a design-cache entry keyed by its hash. The
   board index, what a finding, a locate or a pick badges on the board, is built from the net index
   and placements on every host, so a server with parts restores no board for it either. The golden
   record runs every board through its parts too, each piece through its wire form.
3. `Layer` handles, each kind's share of the budget enforced through the run's pins, and
   copper-clearance sweeping one layer at a time. The rules that still read every net through
   `Nets` decode every layer, and they move onto `Layer` one at a time.

Agni issue 2334 built the `Schematic` and the `Sheets` kind service. Design questions beyond the
net renames come when a rule or the browser engine needs them. The design was discussed on agni
issue 2196.
