---
title: "What a front end decides for itself"
description: "Which answers a front end in any language reads from agni serve, and the few rules it applies itself, each written out with the fixture that holds agni's own viewer to it: picking, highlighting a packed sheet, choosing and stepping sheets, following a selection on a board, and drawing the stack in depth."
---
Say a team builds its own board viewer in C++ against a shared `agni serve`. A reader clicks a
capacitor on the schematic, and the team's board view should turn to the back, show B.Cu, and light
the part, as agni's own viewer does. Most of that comes from the server. This page lists what the
server answers, then the rules a front end still applies itself, so two front ends behave the same
(agni issue 1635). [Writing an agni client](../client-contract/) covers connecting, and [Drawing a
board from agni](../board-geometry/) covers the board's geometry.

The engine answers, and a client draws. A decision moves to the server unless it runs on every
frame, or depends on what one view shows right now. Serving those
would add a round trip to a click or a drag, and on the in-browser engine a call can wait behind a
busy worker.

## What the server answers

| A front end wants to know | The server answers it in |
| --- | --- |
| Which sheets draw a part, pin, net or bus | `DesignViewService.LocateSubjects`, `SubjectSheets.sheet_ids`, schematic sheets in design order and then `board` |
| Why a subject is drawn nowhere | `SubjectSheets.locate_reason` |
| Which side a board view turns to, and which layer rows it shows | `LocateSubjectsResponse.board_follow`, for the whole selection, with the board read |
| Which sheets a finding or a verdict is drawn on | `Finding.sheets`, `Verdict.sheets`. An empty list means drawn nowhere. |
| Each stack row's depth below the top face | `BoardStackView.rows[].top_mm`, `bottom_mm`, with `thickness_defaulted` where the file gives no thickness |
| The depths a plated hole runs between | `BoardStackView.drills[].top_mm`, `bottom_mm`, unset when the stack cannot place the span |
| How long a slotted hole runs in the stack, and at what angle | `BoardStackView.drills[].slot_length`, `slot_deg`, one per hole, empty when the span has no slot |
| How tall each part's body draws | `BoardPartBody.drawn_height_mm`, with `height_defaulted` where the file states no height |
| Whether the schematic and the board agree | `DiffService.DiffDesigns` with `views_snapshot` |
| What a highlight lights | `DesignViewService.HighlightSheet`, as an SVG overlay or as packed primitive indices |
| Where a drawn point is on the board, in millimetres | `PackedSheet.units_per_mm` with `origin_x` and `origin_y`, or the `data-mm-per-px`, `data-mm-x0` and `data-mm-y0` attributes on BoardSVG's root |

A board view applies `board_follow` and keeps the reader's own choices. It turns to `side` when
`side` is set, and turns on each row `layers` names. It never hides a row. A "Follow side" control
that is off leaves both alone.

## Picking

Picking turns a click into a subject. It runs on every click, so the front end does it.
[Picking](../../architecture/web-picking/) describes agni's two renderers in full. A front end that
wants to pick as they do applies these rules.

- **A click is a press and release within 3 CSS pixels** (`CLICK_SLOP_PX`). A longer move is a pan.
- **A click samples nine probes**, the point itself and then the eight points 5 CSS pixels out
  across and diagonally (`PROBES`, `PROBE_R`). The ring gives a small target some tolerance, and a
  click between two close wires still misses.
- **The most specific candidate wins.** Among everything the probes hit, a pin beats a component,
  a component beats a bus, and a bus beats a net (`PRIORITY` in `web/src/selection.ts`). Between two
  of one kind, the nearer probe wins. A symbol body is drawn over its own pins, so topmost-wins
  would always give the body.
- **A part on a board picks from its pick area**, the footprint's body rect, which no renderer draws.

The server never picks, so no fixture twins these rules. `web/src/selection.test.ts` and
`web/src/canvaspick.test.ts` hold agni's viewer to them.

## Highlighting a packed sheet

A front end that draws `GetSheet`'s packed sheet can ask `HighlightSheet` for each highlight, or
resolve highlights itself against the sheet's `PrimitiveKey`s and skip the round trip. agni's
viewer resolves them itself, because a highlight changes on every hover. To match the server, a
front end lights these primitives for a spec.

- every primitive keyed to a listed component, its symbol graphics and pins alike;
- every primitive keyed to a listed net name, or to a listed net id;
- every primitive keyed to a listed bus;
- the one primitive keyed to a listed (ref-des, pin) pair, and not the same pin number on another
  part.

It leaves out a part's pick area (packed groups 254 and 255), which nothing draws.

`core/render/testdata/highlight_twin.json` records what `render.HighlightPacked` lights on the
Jetson cut's packed board for a part, a pin, a busy net, a part and a net together, and names the
board lacks. Its keys list each primitive's packed group, so a front end's test can replay the
cases without the packed sheet. `TestHighlightTwin` rewrites the file under `-update`, and
`web/src/highlights.test.ts` holds the viewer's `highlightSheet` to it.

## Asking for a board one layer at a time

Say a front end opens a dense board with its documentation layers hidden. Packing and sending those
layers costs most of the board's bytes, and the reader may never show them. So the board sheet can
come a layer at a time (agni issue 2010).

1. `GetSheet` with `first_layers` answers the board's rows, its stack and the chunks a viewer
   shows first, in one answer (agni issue 2016). With `chosen`, the shown rows are the rows
   `hidden` does not name. Without it, they are the rows whose `hidden_by_default` is false, which
   leaves out the fab rows and the assembly, drill drawing and document rows (agni issue 2079). `render.FirstChunks` picks the chunks, and a front end that wants
   to know which chunks it holds follows the same rule. `layers_only` still answers the rows and
   stack alone, for a front end that picks its layers some other way.
2. `GetSheet` with `layers` naming rows answers one `PackedSheet` per row in `layer_sheets`. Each
   is a chunk, with its own primitive indices, its own origin and its own string tables. Ask for
   `(other)` too, which holds what no row hides. The Pours and Zones rows hide groups inside the
   copper rows' chunks, so they have no chunk of their own.
3. A row the reader shows later is one more `GetSheet` naming that row.

A board draws and picks in one pack order, and that order interleaves layers. So a front end that
draws the chunks merges them first. Each chunk's `runs` give the place of its stretches of
primitives in the whole board's order, and `label_runs` do the same for its labels. Sorting every
held run by `start` and laying each run's primitives out in that order gives the whole board's
sheet, primitive for primitive. An empty `layers` answers the whole board in `packed`, as before.

### Layers a browser can cache

`GetBoardCatalog`, `GetBoardLayers` and `GetBoardKeys` ask for the same chunks so a browser can keep
them (agni issues 2044 and 2048). Say a reader reloads a board page. Every page load ingests a new
snapshot with a random id, so a request naming the snapshot is a new request each time. And Connect
compressed the same chunks again on every answer, 71 ms of a Jetson reload.

A chunk comes in two halves. Its geometry and labels come from the board file alone. Its keys, which
part, net, net id and pin each primitive draws, join the board with its schematic: a net the board
names differently takes the schematic's name, and a net carries the schematic's id. A schematic edit
changes only the keys, about 160 KB on Jetson against 3.0 MB of geometry, and the server rewrites the
keys rather than packing the board again. `TestTheSchematicReachesAPackedBoardThroughItsKeysAlone`
holds that on the Jetson cut and on the sample boards.

1. `GetBoardCatalog` answers the rows, `geometry_key` and `keys_key`, each a SHA-256 of its half's
   bytes. It is about 1 KB, and the front end asks it on every open. Its `layer_stats` counts each
   chunk as `GetBoardLayers` sends it, in bytes, vertices, primitives and labels, and the layer list
   shows each row's size from it (agni issue 2038). A row with no chunk of its own, such as Pours, has
   no entry. `PayloadStats` holds only numbers that come from the content, so a time or a cache hit
   goes in `RequestTiming` instead.
2. `GetBoardLayers` names `geometry_key` and the layers, and answers the chunks with no
   `key_columns`. `GetBoardKeys` names `keys_key` and the same layers, and answers each layer's
   `PackedKeys`. The front end asks for both at once and puts each chunk's keys back in it before it
   merges the chunks.
3. The board's stack splits the same way (agni issue 2051). With `stack_data`, `GetBoardLayers`
   also answers the stack as the board file reads, about 270 KB on Jetson. Its bodies carry no part
   class, and its drills carry the board's own net names. With `stack`, `GetBoardKeys` answers
   `stack_keys`, one class and colour per body and the renamed nets per drill span. The front end
   sets each body's `part_class` and `color` from its entry, and replaces a span's `net` with its
   entry's when the entry holds any. `web/src/boardstack.ts` does this, and
   `core/render/testdata/stack_join_twin` holds it to `render.JoinStack`. A schematic edit then
   sends the stack's keys alone, and `geometry_key` covers the stack as read.
4. Neither names a snapshot. Each is a lookup by content, not a question about a design (C22). The
   methods have no side effects, so Connect sends each as a GET whose URL names the content alone.
   The server marks the answers `private, max-age=31536000, immutable`, so a reload reads them from
   the browser's cache.
5. A host answers a key its catalog handed out. After a restart or an eviction it answers
   `NOT_FOUND`, and after the board changed `FAILED_PRECONDITION`. Either way the front end asks
   the catalog again and fetches what it held under the keys the catalog names. An unchanged board
   file keeps its geometry key, so after a schematic edit the browser's cache still answers the
   geometry, and only the keys come again.

Name the layers in a stable order, so one set of shown layers is one URL. The server also keeps each
compressed answer, so the next browser to ask for the same URL costs it no compression. A browser
whose `Accept-Encoding` names `br` gets the first answer at gzip's fastest level, and every later
answer for that URL as brotli, which the server compresses once in the background (agni issue 2159).
On a ten-layer board with full inner planes, brotli sent the inner layers in 0.46 MB rather than
4.3 MB.

Ask for the inner copper layers after the board's first draw, as agni's viewer does. Rows whose
`kind` is `copper` and `side` is `inner` hold a board's planes, which are most of its bytes, and the
outer copper, the edge, the drills and the rest show the board without them. Over a 10 Mbit/s link a
ten-layer board drew in 3.7 s that way, where waiting for every layer took 7.5 s.

`core/render/testdata/board_chunks_twin` holds the Jetson cut packed whole and one file per chunk.
`TestBoardChunksTwin` rewrites it under `-update`, and `web/src/boardchunks.test.ts` merges the
chunks in either order and holds the result to the whole board. agni's viewer draws a packed board
from chunks everywhere: the canvas and a sheet view beside it through `GetBoardLayers`, and the
visual diff through `first_layers`. The canvas and the
sheet views share the chunks they hold, so a view fetches only the layers the canvas hid. SVG asks
for the whole board's SVG.

## Choosing a sheet and stepping through sheets

Both rules depend on the sheet a view shows right now, so the front end applies them. The sheets
they choose among come from `LocateSubjects`.

- **A view that follows a selection keeps its sheet when that sheet draws it.** Otherwise it
  opens the first sheet that does, in the design's order, and offers the rest. A view showing the
  board never leaves it for a schematic sheet. When the board does not place the selection, the view
  says so and offers the sheets that draw it (`chooseSheet` in `web/src/sheetfollow.ts`).
- **Stepping walks the sheets that draw the selection**, in the design's order, leaving out the
  board. With nothing selected, it walks every sheet. A step stops at either end rather than
  wrapping. From a sheet that is not a stop, next is the first stop after it and previous the last
  one before it, and a view reads "3 of 6" on a stop or "6 sheets" off one (`sheetStep` in
  `web/src/sheetstep.ts`).

## Drawing the stack in depth

The server places every row, hole and body in millimetres below the board's top face. A front end
turns those depths into its own camera's coordinates. agni's viewer centres the stack on z = 0 with
the top face highest, and spreads it with an explode control that scales every depth by one factor,
so each gap keeps its proportion (`stackZ` and `perMm` in `web/src/stacklayout.ts`). A part's body
draws at the board's true scale whatever the explode, so a part never towers over the board.
`core/render/testdata/jetson_cut_stack_twin.json` holds the Jetson cut's served rows, for a test
that draws them.

## Measuring on a board

A measuring tool maps the cursor to the board on every mouse move, so a front end does it itself.
The server says how. A packed board's vertex plus `origin_x` and `origin_y`, divided by
`units_per_mm`, is a position in millimetres in the board's own frame, Y up. A BoardSVG point
(px, py) in viewBox units lies at `data-mm-x0 + px * data-mm-per-px` and
`data-mm-y0 - py * data-mm-per-px`. agni's viewer snaps a click on a pad to the pad's centre, the
middle of the land's bounds, since every land is a disk or a quad centred on its pad. BoardSVG writes
pad geometry to a thousandth of a pixel for that snap. `web/src/measure.ts` holds both maps, and
`TestBoardPadsSitWhereKiCadPutsThem` and `TestBoardSVGStatesItsMillimetres` hold them to kicad-cli
(agni issue 133).

A front end that gives the gap between two features reads them from `GetBoardFeatures` and builds
each one's outline as `internal/geomath/gap.go` does. A track is its centreline grown by half its
width, a via its centre grown by its radius, a pad its core polygon grown by its corner rounding,
a pour its rings, and a courtyard its lines. `internal/geomath/testdata/featuregap.json` lists
feature pairs and their gaps. The Go and TypeScript gap code both read it, and another client can
read it too (agni issues 2176, 2177).

A front end that shows how big a part is asks `GetBoardFeatures` with `parts` set and no layers. The
answer then holds no features and one `BoardFeaturePart` per placed part with a pad: its footprint's
length and width over its pads and its courtyard, along the footprint's own axes with the longer
side first, its side, and its height when the board gives one. The host measures them as
`component.footprint_size` does, so a client does no geometry of its own (agni issue 2173).
