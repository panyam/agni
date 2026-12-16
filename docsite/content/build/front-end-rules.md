---
title: "What a front end decides for itself"
description: "Which answers a front end in any language reads from agni serve, and the few rules it applies itself, each written out with the fixture that holds agni's own viewer to it: picking, highlighting a packed sheet, choosing and stepping sheets, following a selection on a board, and drawing the stack in depth."
---
Say a team builds a board viewer in C++ against a shared `agni serve`. A reader clicks a capacitor
on the schematic, and the board view should turn to the back, show B.Cu, and light the part. Most of
that comes from the server. This page lists what the server answers, then the rules a front end
applies itself (agni issue 1635). [Writing an agni client](../client-contract/) covers connecting, and [Drawing a board
from agni](../board-geometry/) covers the board's geometry.

The engine answers, and a client draws. A decision moves to the server unless it runs on every
frame or depends on what one view shows right now. Those would add a round trip to a click or a
drag, and on the in-browser engine a call can wait behind a busy worker.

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

A board view applies `board_follow` on top of the reader's choices. It turns to `side` when set and
turns on each row `layers` names, and never hides a row. A "Follow side" control that is off leaves
both alone.

## Picking

Picking turns a click into a subject on every click, so the front end does it.
[Picking](../../architecture/web-picking/) describes agni's two renderers.

{{ includeFile "figures/build-front-end-rules-picking.svg" }}

- **A click is a press and release within 3 CSS pixels** (`CLICK_SLOP_PX`). A longer move is a pan.
- **A click samples nine probes**, the point and eight points 5 CSS pixels out (`PROBES`,
  `PROBE_R`). A small target gets some tolerance, and a click between two close wires still misses.
- **The most specific candidate wins**, in the order of `PRIORITY` in `web/src/selection.ts`.
  Between two of one kind, the nearer probe wins. A symbol body is drawn over its own pins, so
  topmost-wins would always give the body.
- **A part on a board picks from its pick area**, the footprint's body rect, which no renderer draws.

The server never picks, so no fixture twins these rules. `web/src/selection.test.ts` and
`web/src/canvaspick.test.ts` hold agni's viewer to them.

## Highlighting a packed sheet

A front end that draws `GetSheet`'s packed sheet can ask `HighlightSheet`, or resolve highlights
itself against the sheet's `PrimitiveKey`s. agni's viewer resolves them itself, because a highlight
changes on every hover. To match the server, a front end lights these primitives for a spec.

- every primitive keyed to a listed component, its symbol graphics and pins alike;
- every primitive keyed to a listed net name, or to a listed net id;
- every primitive keyed to a listed bus;
- the one primitive keyed to a listed (ref-des, pin) pair, and not the same pin number on another
  part.

It leaves out a part's pick area (packed groups 254 and 255), which nothing draws.

`core/render/testdata/highlight_twin.json` records what `render.HighlightPacked` lights on the
Jetson cut's packed board for a part, a pin, a busy net, both together, and names the board lacks.
Its keys list each primitive's packed group, so a test replays the cases without the packed sheet.
`TestHighlightTwin` rewrites it under `-update`, and `web/src/highlights.test.ts` holds the viewer's
`highlightSheet` to it.

## Asking for a board one layer at a time

A dense board's hidden documentation layers cost most of its bytes, and the reader may never show
them. So the board sheet can come a layer at a time (agni issue 2010).

1. `GetSheet` with `first_layers` answers the board's rows, its stack and the first chunks, in one
   answer (agni issue 2016). With `chosen`, the shown rows are those `hidden` does not name.
   Without it, they are the rows whose `hidden_by_default` is false, which leaves out the fab,
   assembly, drill drawing and document rows (agni issue 2079). `render.FirstChunks` picks the
   chunks, and a front end that tracks its chunks follows it. `layers_only` answers the rows and
   stack alone.
2. `GetSheet` with `layers` naming rows answers one `PackedSheet` chunk per row in `layer_sheets`,
   each with its own primitive indices, origin and string tables. Ask for `(other)` too, which holds
   what no row hides. Pours and Zones hide groups inside the copper chunks and have no chunk.
3. A row the reader shows later is one more `GetSheet` naming that row.

A board draws and picks in one pack order, which interleaves layers, so a front end merges the
chunks before it draws. Each chunk's `runs` place its stretches of primitives in the whole board's
order, and `label_runs` place its labels. Sort every held run by `start` and lay the runs out in
that order. An empty `layers` answers the whole board in `packed`.

{{ includeFile "figures/build-front-end-rules-chunk-merge.svg" }}

### Layers a browser can cache

`GetBoardCatalog`, `GetBoardLayers` and `GetBoardKeys` ask for the same chunks by content, so a
browser can keep them (agni issues 2044 and 2048). A request naming a snapshot never repeats, since
every page load ingests a new snapshot with a random id.

A chunk's geometry and labels come from the board file alone. Its keys name the part, net, net id
and pin each primitive draws, joined from the schematic. A schematic edit changes only the keys, and
the server rewrites them without packing the board again.
`TestTheSchematicReachesAPackedBoardThroughItsKeysAlone` holds that on the Jetson cut and the sample
boards.

{{ includeFile "figures/build-front-end-rules-board-cache.svg" }}

1. `GetBoardCatalog` answers the rows, `geometry_key` and `keys_key`, each a SHA-256 of its half's
   bytes. It is about 1 KB, asked on every open. Its `layer_stats` counts each chunk's bytes,
   vertices, primitives and labels for the layer list (agni issue 2038). A row with no chunk, such
   as Pours, has no entry. `PayloadStats` holds only numbers from the content, and a time or a
   cache hit goes in `RequestTiming`.
2. `GetBoardLayers` names `geometry_key` and the layers, and answers the chunks with no
   `key_columns`. `GetBoardKeys` names `keys_key` and the same layers, and answers each layer's
   `PackedKeys`. The front end asks for both at once, puts each chunk's keys back in it, and then
   merges the chunks.
3. The stack splits the same way (agni issue 2051). With `stack_data`, `GetBoardLayers` answers
   the stack as the file reads, with no part class on bodies and the board's net names on drills.
   With `stack`, `GetBoardKeys` answers `stack_keys`, one class and colour per body and the renamed
   nets per drill span. The front end sets each body's `part_class` and `color` from its entry, and
   replaces a span's `net` when the entry holds one. `web/src/boardstack.ts` does this, and
   `core/render/testdata/stack_join_twin` holds it to `render.JoinStack`.
4. Neither names a snapshot, so each is a lookup by content (C22). Connect sends each as a GET,
   and the server marks the answers `private, max-age=31536000, immutable`, so a reload reads them
   from the browser's cache.
5. A host answers `NOT_FOUND` for a key after a restart or an eviction, and `FAILED_PRECONDITION`
   after the board changed. Either way the front end asks the catalog again and fetches under its
   keys. An unchanged board file keeps its geometry key.

- Name the layers in a stable order, so one set of shown layers is one URL. The server keeps each
  compressed answer per URL.
- A browser whose `Accept-Encoding` names `br` gets the first answer at gzip's fastest level, and
  later ones as brotli, compressed once in the background (agni issue 2159).
- Ask for the inner copper rows, `kind` `copper` and `side` `inner`, after the first draw, as agni's
  viewer does. They hold the planes, most of a board's bytes.

<details>
<summary>Measurements behind these rules</summary>

| Measured | Result |
| --- | --- |
| Keys against geometry on Jetson | about 160 KB of keys against 3.0 MB of geometry |
| The stack as read on Jetson | about 270 KB |
| Connect compressing the same chunks on every answer | 71 ms of a Jetson reload |
| A ten-layer board's inner layers, full planes | 0.46 MB as brotli, 4.3 MB before |
| A ten-layer board over 10 Mbit/s | 3.7 s to first draw with inner layers later, 7.5 s waiting for every layer |

</details>

`core/render/testdata/board_chunks_twin` holds the Jetson cut packed whole and one file per chunk,
and `TestBoardChunksTwin` rewrites it under `-update`. `web/src/boardchunks.test.ts` merges the
chunks in either order and holds the result to the whole board. In agni's viewer the canvas and
sheet views use `GetBoardLayers` and share the chunks they hold. The visual diff uses
`first_layers`, and SVG asks for the whole board's SVG.

## Choosing a sheet and stepping through sheets

Both rules depend on the sheet a view shows right now, so the front end applies them. The sheets
they choose among come from `LocateSubjects`.

- **A view that follows a selection keeps its sheet when that sheet draws it.** Otherwise it
  opens the first sheet that does, in design order, and offers the rest. A board view never leaves
  the board. When the board does not place the selection, it says so and offers the sheets that
  draw it (`chooseSheet` in `web/src/sheetfollow.ts`).
- **Stepping walks the sheets that draw the selection**, in the design's order, leaving out the
  board. With nothing selected, it walks every sheet. A step stops at either end and never wraps.
  From a sheet that is not a stop, next is the first stop after it and previous the last one before
  it. A view reads "3 of 6" on a stop or "6 sheets" off one (`sheetStep` in `web/src/sheetstep.ts`).

## Drawing the stack in depth

The server places every row, hole and body in millimetres below the top face, and a front end maps
those depths to its camera. agni's viewer centres the stack on z = 0, top face highest. Its explode
control scales every depth by one factor, so each gap keeps its proportion (`stackZ` and `perMm` in
`web/src/stacklayout.ts`). A part's body keeps the board's true scale whatever the explode.
`core/render/testdata/jetson_cut_stack_twin.json` holds the Jetson cut's served rows, for a test
that draws them.

## Measuring on a board

A measuring tool maps the cursor on every mouse move, so a front end does it with the server's scale.

| Drawn from | Millimetres in the board's frame, Y up |
| --- | --- |
| A packed board's vertex (vx, vy) | x = (vx + `origin_x`) / `units_per_mm`, y = (vy + `origin_y`) / `units_per_mm` |
| A BoardSVG point (px, py) in viewBox units | x = `data-mm-x0` + px * `data-mm-per-px`, y = `data-mm-y0` - py * `data-mm-per-px` |

agni's viewer snaps a click on a pad to the middle of the land's bounds, since every land is a disk
or a quad centred on its pad. BoardSVG writes pad geometry to a thousandth of a pixel for that snap. `web/src/measure.ts` holds both maps, and
`TestBoardPadsSitWhereKiCadPutsThem` and `TestBoardSVGStatesItsMillimetres` hold them to kicad-cli
(agni issue 133).

A front end that gives the gap between two features reads them from `GetBoardFeatures`. It builds
each one's outline as `internal/geomath/gap.go` does.

- A track is its centreline grown by half its width.
- A via is its centre grown by its radius.
- A pad is its core polygon grown by its corner rounding.
- A pour is its rings, and a courtyard its lines.

`internal/geomath/testdata/featuregap.json` lists feature pairs and their gaps. The Go and
TypeScript gap code both read it, and another client can read it too (agni issues 2176, 2177).

To show how big a part is, a front end asks `GetBoardFeatures` with `parts` set and no layers. It
gets one `BoardFeaturePart` per placed part with a pad. Each holds the footprint's length and width
over its pads and its courtyard, longer side first along the footprint's axes, its side, and any
height. The host measures as `board.footprint_size` does (agni issue 2173).
