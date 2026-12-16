---
title: "Working in the web client"
description: "The four edits a new viewer panel takes, and the traps that ship green in CI and broken in the browser."
---

This page covers the edits a new panel takes and the traps that leave a UI inert while every unit
test passes. [Web app and presenter](../web-app/) has the architecture underneath.
[Picking and querying](../web-picking/) has the interaction model the panels serve.

## Wiring a new panel

{{ includeFile "figures/web-client-panel-edits.svg" }}

**A new viewer panel takes four edits**, and people forget the fourth.

1. The island, `web/src/<panel>.tsx`.
2. Its hole in `web/templates/ViewerPage.html`, `data-component="..."`.
3. Its field on `ViewSink` in `web/src/viewer.ts`.
4. Its construction and wiring in `web/src/main.ts`.

**A docked panel takes one or two more.** Every docked panel takes an entry in `VIEWER_PANELS` in
`web/src/dock.ts`, and `dock.test.ts` asserts that registry by exact list. An entry's
`defaultPlacement` starts the panel in a drawer. A panel that starts in the grid also takes a line
in `defaultLayout`, and no test catches a missing line.

- dockview resolves `referencePanel` only against panels that already exist. A panel that tabs with
  a later panel throws at boot. Add the line after the panel it tabs with.
- A saved layout wins over the default. Bump `LAYOUT_KEY` in `dock.ts` when the default arrangement
  changes.

`main.ts` is the composition root, and nothing else constructs it. The presenter's view ports are
optional, because an embedding host may leave a panel out (`build/extending.md`). So an unwired port
is a silent no-op, not a type error. A forgotten fourth edit has shipped green and broken twice, once
with a client never passed and once with a view never wired. `web/src/composition.test.ts` boots the
real `main.ts` under jsdom against the real page and fails on either omission. Read its header
comment before changing the wiring. `web-app.md` has the rationale.

## Drawers

{{ includeFile "figures/web-client-drawers.svg" }}

The dock is goapplib's `tsappkit-dock` over dockview 7 (agni issue 1549). Sheets starts in the left
drawer (agni issue 1542). Review (agni issue 2189) and Compare (agni issue 2257) have right drawers of
their own beside Checks. `createViewerDock` builds the chips from `dock.drawers()` and rebuilds them
on `drawersChanged` and after every move. A tab's ⋯ menu or a drop on a chip moves a panel between
drawers and the grid. A change to the dock keeps these rules.

- **Bring a panel forward with `ViewerDock.reveal`, not `dock.show`.** dockview shows the panel on its
  next animation frame, and a hidden field takes no focus. `reveal` shows it at once, and for a grid
  panel closes both drawers.
- **Choosing a sheet closes the Sheets drawer** through `hideDrawerOf("overview")`.
- **An open drawer owns Escape.** The viewer's own Escape listens in the capture phase and steps aside
  while a drawer is open, so the highlight survives.
- **`createViewerDock` adds its header buttons before the dock exists.** A header that grows after
  layout shrinks the grid (goapplib issue 148).
- **A spec opens a drawer before it clicks inside it.** `showPanel` in `web/browser/panels.ts` opens a
  drawer panel, and `hideDrawers` closes any open drawer before a click on the drawing. A wait on a
  drawer panel uses `state: "attached"`, since a closed drawer's content is not visible.

## Sheet views are panels made at run time

A sheet view shows one sheet of the open design beside the canvas (agni issue 1326). The reader opens
one from a tile in the Sheets panel. A schematic and its board then sit side by side, and a click on
one finds the part on the other.

{{ includeFile "figures/web-client-sheet-views.svg" }}

- **A view has no hole in the page and no entry in `VIEWER_PANELS`.** `SheetViews`
  (`web/src/sheetviews.ts`) makes each one, and `addSheetView` in `dock.ts` docks it under a
  `sheetview-` id. A saved layout restores without its views, because the dock drops every id that
  neither the registry nor `resolve` knows.
- **Another design closes every view.** `openFile` calls the sink's `closeSheetViews` (agni issue 1425).
- **A view draws through a `SheetSurface`** (`web/src/sheetsurface.ts`), as the canvas does (agni issue
  1368), from `ViewerPresenter.drawing`. So a pick in a view and a pick on the canvas read the same keys.
- **A board view opens in WebGL** when the canvas draws in WebGL or the GPU is hardware (agni issue
  1536). Any other view opens in the canvas's renderer. Leaving WebGL frees the view's GPU copy.
- **A floating view** sits in a `dv-render-overlay-float` element under dockview's `always` renderer,
  not inside the floating group's container.

### What a view does with the selection

A pick anywhere selects through `PropertiesPresenter.select`, and `onSelect` hands the selection to
every surface. Each moves by `chooseSheet` (`web/src/sheetfollow.ts`). It keeps a sheet that draws
the selection, or switches to the first that does and offers the others as chips. The presenter's
`sheetToOpen` calls the same function, so a finding opens a sheet the same way. The numbers in this
page's tables are agni issues.

| Behaviour | Code | Rule |
|---|---|---|
| A part missing from the board (1481) | `chooseSheet` answers `absent` | The view keeps its camera and says "C7 is not on the board". The canvas uses `#board-absent-note`. |
| A board view turns to the selection (1587, 1635) | `board_follow` from `followOf` in `service/boardindex.go` | The engine names the side and rows. The pane turns rows on and never hides one. |
| Back and Forward, `[` and `]` (1588) | `SelectionHistory` | Keeps 100 entity selections. A step replays with recording off. Another design starts a fresh trail. |
| Stepping sheets, `,` and `.` (1589) | `sheetStep`, `web/src/stepbar.tsx` | Sheets from `LocateSubjects` in design order, board dropped. Nothing selected steps every sheet. |
| A walk (1480) or a trace (1551) | `ViewSink.underlay`, `SheetViews.setUnderlay` | The last to run owns the underlay. A trace asks views to reveal its route, and a walk does not. |
| A view's link | `follow`, `locked` or `off` | Locked views mirror pan and zoom on the same sheet only, and never between WebGL and SVG. |

### Turning a view and hiding its layers

- **A view turns** through eight orientations of quarter turns and flips (`web/src/orient.ts`, agni
  issue 1327). A CSS transform sits between the pan and zoom layer and the drawing. So pan and zoom
  remain a translate and a scale, and the browser hit-tests through the turn.
- **The bottom view** is any turn with one flip on (`fromBelow`, agni issue 1472). It draws the back
  copper nearest (`orderStrata`). Locked views exchange the drawing point at their centre and the zoom
  (`getCentre`), so a top and a bottom view sit over the same spot.
- **A WebGL view turns the same way.** The camera composes `orientTurn` with pan and zoom, and picking
  inverts through it. From below, `strataDrawOrder` draws the nearest layers last, and a click reads
  that order. Back-side text arrives marked `PackedLabel.mirror`.
- **A view hides board layers on its own** (agni issue 1401). L opens `LayerPopover` over
  `BoardLayerList` (agni issue 2178). The view scopes its rules to
  `[data-sheetview="<id>"] .sheetview-canvas`, and keeps its turn and hidden set per design and sheet
  in `localStorage`. A flip gives each row its partner's state (`carrySide`, agni issue 2184).
- **The page's keys go through tsappkit's `KeyboardShortcutManager`** (agni issues 2178 and 2184), and
  `?` lists them. A key handled elsewhere, such as Tab while measuring, is registered `listOnly`.
- **The layer list states each layer's thickness** (agni issue 1603). `render.BoardLayers` and
  `render.BoardStack` fill it, so the client formats nothing. The Stack table's last line turns red
  past `core/stackup`'s tolerance.

### Which layers a board opens with

Fab text is each part's value and reference. On Jetson's board it is most of the 5,732 texts, and a
first look read as a rendering bug. `web/src/boardlayers.ts` holds the defaults.

| Rule | Code | Issue |
|---|---|---|
| Rows of kind `fab` start hidden | `defaultHidden` | 1486 |
| The inner copper, the other side, and the side's mask, paste and courtyard start hidden | `openHidden` | 2185 |
| A selection shows its side's copper and silkscreen | `sideRows` | 2185 |
| Every layer opens, from the layer list's checkbox, `?layers=all` or `agni serve --board-layers all` | `EveryLayerSetting` | 2185 |

- The canvas opens the front, and a board view opens the side its kept turn shows.
- Every layer shown is stored as `[]`, so only a design with no stored choice gets the default.
- The canvas and every view fetch only the shown rows' chunks, and ask `boardForView` for more.
- `showSelectionSide` reads the side off the drawing where it can. On the browser engine a
  `LocateSubjects` call reads the whole board file.
- After the first frame the canvas warms only the back's outer copper, since each layer costs the
  server a packing.

### The stack view

**Stack** in a board view's bar draws each packed group at a height in WebGL (agni issue 1593). The
shader takes a `mat4` view and a `u_z` per run of a group, so the flat view sets z to 0. The engine
serves every depth and colour, so a front end in another language draws the same stack.

| Piece | The engine serves | The client draws it in |
|---|---|---|
| Layer depths | `BoardStackRow.top_mm` and `bottom_mm` from `render.BoardStack`, `render.TypicalMm` for a missing row (agni issue 1635) | `web/src/stacklayout.ts`, `groupDepths` |
| Drill barrels, dielectric and mask slabs | `BoardStackView.drills`, `outline_tris` | `web/src/stackgl.ts` |
| Part bodies (agni issue 1352) | `BoardStackView.bodies`, the hull of the courtyard, else the fab outline, else the pads. Height from `ComponentPlacement.height`, else `render.TypicalBodyMm` | `web/src/stackbodies.ts` |
| The board look (agni issue 1653) | `BoardStackView.board_look` from `render.Style`, block colours from `Style.PartClass` through `WithPartClasses` | `web/src/stacklook.ts`, the renderer's `setLook` |
| Text on its plane (agni issues 1607, 1657) | | `placeOnPlanes` in `web/src/textoverlay.ts`, `planeMatrix` and `occludedLabels` in `web/src/stacktext.ts` |

{{ includeFile "figures/web-client-stack-pick.svg" }}

`web/src/stackcamera.ts` is an orthographic orbit camera, so a length measures the same at any depth
and the drawn height at explode 0 equals the board's thickness. A click becomes a ray that meets each
plane at one point. `web/src/stackpick.ts` asks the flat pick index there with the other planes'
groups hidden, and `hitBarrel` picks a via barrel nearer than the plane under the pointer.

- Only a body's top face picks, so a body seen edge on picks through to the layers.
- A part draws at true scale whatever the explode control says. A part with no stated height stands
  at 1 mm, and the **Parts** toggle's note counts those parts.
- `setLook` recolours whole groups, and each pad by its pin key. So nothing repacks, and a highlight
  still wins over a look colour.
- `occludedLabels` hides a label by visibility, so a reader's hidden layers still hide by display.
- A WebGL drawing has no element to click, so the canvas writes points to `data-stack-probes` and
  `data-stack-body-probes` for the cross-probe walk.
- `TestBoardStackTwin` writes the Jetson cut's served rows to
  `core/render/testdata/jetson_cut_stack_twin.json`, and the viewer's stack tests read it.

<details>
<summary>How the part blocks and colours were checked against KiCad</summary>

KiCad's 3D export checks the blocks (agni issue 1643). On Glasgow revC3, every one of the 213 models
kicad-cli places sits inside its part's block, on the same side. A board's own stack colours, such as
a mask KiCad's file calls White, are not read yet. kicad-cli's default render ignores them too.

</details>

### What a view costs while idle

| Mechanism | Code | Rule |
|---|---|---|
| A WebGL frame (1479) | `DrawGate` in `web/src/drawgate.ts` | Draw only when the camera matrix, size, pixel ratio or `Renderer.version` changed. Comparing the matrix catches a camera moved by a locked peer. |
| An idle SVG view (1482) | `SvgView.park` | A second after the pointer leaves, swap the `<svg>` for a blob `<img>`. Anything that measures the drawing brings it back. The canvas never parks. |
| A drawing in progress | `.sheetview-busy` over `delayedBusy` | Only the latest draw takes the loader down. A drawing over `HEAVY_DRAWING_BYTES` shows it at once and waits for a paint. |

Each canvas counts its frames in `data-draws`, and `web/browser/drawonchange.spec.ts` holds a board
beside the panning schematic to no draws. An SVG view takes `contain: strict` and a compositor layer,
and is still only partly isolated. Chrome layerizes the whole document's paint chunks every frame.

<details>
<summary>Measurements behind the idle rules</summary>

On Jetson a pan took 2.2 s with the SVG board open against 1.9 s closed, and 2.5 s before the
compositor layer. Jetson's 5.6 MB board SVG blocked the page for about 190 ms after a server answered
in 80 ms. A fast answer arrives inside the loader's show delay, and the draw then blocks the page
before the delay runs out, so a heavy drawing shows the loader at once. A parked view keeps the hidden
layers' rules inside its image, and a turn or layer change makes a new one (`touch`).

</details>

## A board the design does not declare

A design that declares no board, or the wrong one, gets one from "Use a board…" in the Sheets panel
(agni issue 1367). The server marks boards in the listing (`ListDirRequest.mark_boards`).
`DirEntry.board_uri` is the file, or an ODB++ job's `matrix/matrix` entry, since a loader reads
exactly the artifact it is handed. Picking one reopens the page with `?board=<mount>/<path>`, and the
snapshot registry sets `boardUri` on every snapshot the page ingests. The board belongs to the page,
so the CLI and CI never see it.

"Save to design.yaml" asks `WorkspaceService.DeclareCompanion` for the descriptor's text, and the
server writes nothing.

| Case | What happens |
|---|---|
| An existing `design.yaml` | Edited as a YAML node tree, so comments and other keys survive |
| No `design.yaml` | A new one names the design as `ProposeDesigns` would and extends the nearest `project.yaml` |
| A board outside the design's folder | Refused, since a descriptor's companions stay inside it |
| The drop mount | The page writes the text under `.agni-overlay/` and opens the design again without `?board=` |
| A served design | The page shows the text, and the reader commits it |

## Walking outwards in the viewer

A reader selects a part or a pin, and Properties offers a walk per kind that `ListWalkKinds` lists
(agni issue 1341). Choosing one calls `WalkDesign` at one hop and shows the walk in the Trace tab. The
presenter lights the start alone, the host zooms to it, and then the presenter lights each hop in its
own shade (`walk.ts`, `HOP_COLORS`).

- A net where the walk stopped, a ground or a rail, is not lit, since its board segments stack to
  solid grey (agni issue 1562).
- An uncrossed part has a Cross button, which walks again with the part in `through`.
- Goal questions walk again with the goal on the same `WalkDesign` request (agni issue 1340). A
  no-route and a goal that names nothing show as two different notes.
- A routed goal opens the sheet that draws the route's last net (`goalSheet`, agni issue 1423).
  `goalRevealSpecs` leaves the route's nets out of the zoom, since a pull-up's route ends on a rail
  that spans the sheet.

| Address bar | Holds |
|---|---|
| `walk=`, `walk_kind=`, `walk_hops=`, `walk_through=` | The walk, which a link walks again on arrival |
| `walk_goal=`, `walk_at=`, `walk_to=` | The goal question |

**A revealed subject glides into view** over 300 ms (`web/src/glide.ts`, agni issue 1546). A wheel, a
drag, a refit or a host's `setView` stops it. Reduced motion gets the jump.

**The two-pin trace offers only the end pins a trace can reach** (agni issue 1541). `ReachablePins`
walks as trace does (`ReachToTerminus`), so every offered pin routes. An answer is used only while the
start pin and radius on screen still match it.

## A design with no drawing opens on agni's layout

A bare `.edn`, or a `.kicad_pcb` with no schematic beside it, holds no drawing, so the viewer draws
agni's default layout. `GetDesign` sends `drawing_note`, a sentence naming the file that would draw
the sheets. The format registry holds that pairing as `Format.DrawnBy`, so the page keeps no list of
formats. `?layout=` and `?symbols=` still pick a layout or symbol source by hand.

## Traps that ship green

{{ includeFile "figures/web-client-for-memo.svg" }}

**A panel's derived rows must be MEMOIZED, or selecting a row rebuilds the whole panel.** Solid's
`<For>` keys by object reference, and a derivation like `collapseSorted(props.state().findings)` mints
fresh objects on every call. Wrap it in `createMemo` over the one input that should rebuild rows. A
memo compares by reference, so a push that leaves that input alone stops at the memo. The row
component reads `selected` itself, and that read recreates nothing.

**`LOCATE_REASON_UNSPECIFIED` is not a neutral default.** It asserts "the entity IS drawn, expected to
highlight". `AnnotateSheets` once set a reason for buses alone, so every undrawn net claimed to be drawn
and a click on its finding explained nothing (agni issue 366). A zero value that asserts a positive
claim needs every producer to set it. `NO_GEOMETRY` says the schematic was read and leaves the entity
out. When the schematic failed to read, every subject reads `SCHEMATIC_UNREADABLE` (agni issue 1230).

**`pnpm run typecheck` cannot see a plain object literal standing in for a proto message.** A
reshaped `Project` left `projectpresenter.test.ts` wrong with the typecheck green. After a proto
reshape, run `make testall`. Build a new fixture with `create(SomeSchema, {...})`, which does get
checked.

**A `oneof` on the wire is a field name, not the decoded `{case, value}` pair.** A boot test that
stubs `fetch` writes the server's JSON, so `GetSheet` returns `{"svg": "<svg…>"}`. A stub that writes
`{content: {case: "svg", value: ...}}` yields an empty document and a blank stage. A test that only
asserts a call was made never notices.

**A JSX expression that reads only plain object properties never re-runs.** Solid tracks the signals
an expression reads. `class={p.pinRefs.includes(x) ? "on" : ""}` over a non-reactive `p` subscribes
to nothing and renders once. Read through the accessor instead, as in
`props.spec().parameters.some(...)`. Only a component test sees it. `transcribe.test.tsx` covers the
pin and relation editors but not the binding chips.

**Never `window.confirm`, `alert` or `prompt` in a panel.** A native dialog blocks the page and browser
automation with it, and the screenshot and drive-the-app flows hang with no error. Use an inline
two-step, as the `deletePackage` confirm in `transcribe.tsx` does. It can also name what is about to
be lost.

## A library that cannot load is a component that cannot be tested

The datasheet workbench is `regionview.tsx` and `transcribe.tsx`, in `datasheet/web/src` (agni issue
744). `pdfrender.ts` sets pdf.js's worker options and pulls in its canvas module at load time. That
module reaches for `DOMMatrix`, which jsdom lacks. So any file importing it throws before a test runs.
The same split works for any browser-only library.

- `pdfsource.ts` holds the port (`PdfSource`, `RenderedPage`) and imports nothing at runtime. Naming a
  pdf.js type is free, because `import type` is erased.
- `pdfrender.ts` holds the implementation and exports `realPdfSource`.
- `regionview.tsx` names only the port and takes it as a required parameter. **A default would bring
  the problem back**, since a default value is a runtime import of the implementation.
- `datasheets.ts`, the composition root, is the single place pdf.js enters the app.

A test then supplies a stub page and renders the real workbench.

<details>
<summary>What the tests that became possible then caught</summary>

`regionview.test.tsx` covers the non-passive wheel listener, the live-transform / settled-rasterize
split, and fit-on-first-page. `transcribe.test.tsx` needed no port at all, only a stub handlers
object, and found a swallowed keystroke on its first run (a signal was set before the event value
was read, so Solid wrote the empty derived id back into the field mid-handler).

</details>

## A panel that works on click can still be broken on arrival

**A panel test mounts state directly, so it only exercises the state a working presenter would
push.** A deep link enters the same panel with caches cold and view state unset. Test the arrival,
not just the click. Two arrive-by-link bugs passed a green unit suite.

- A cold load has empty caches. A URL naming a verdict opened on "Press Run checks" and resolved
  nothing.
- The presenter set the focused id without pushing state. The canvas drew the proof, and the panel
  stayed on the other table, with the explaining sentence hidden behind a toggle.

Neither is a rendering bug, so `make browser-test` is the wrong tool for both.

## Two caches for one answer will drift

{{ includeFile "figures/web-client-presenter-halves.svg" }}

The presenter holds one check run, the engine's `CheckDesignResponse` with the rules it answers (agni
issue 390). The server keeps each rule's results on the design's cached model, so a rule it has run
costs a round trip and no evaluation. Run asks only for the selected rules missing from the held run
and folds the reply in. The rule is one held answer per question, never a second copy beside it.

**A verdict is keyed by rule name, and rule names change with the naming convention.** A surviving
verdict can name a rule that no longer exists, and claim coverage from a run that never happened. So
a convention change must drop the held run.

<details>
<summary>How the second cache drifted, and the cost of asking again</summary>

The considered set once got a cache beside the findings cache, filled from the same response.
Findings were invalidated in two places and verdicts in one. After a change to the naming vocabulary,
the screen still showed a considered set computed under the old one. The first fix cleared both
together and asserted it. Agni issue 390 then removed the second cache. Asking for the whole selection
on every Run was measured on Jetson at 0.3 to 0.8 s in the browser for an answer already on screen.

</details>

## The document half and the interaction half

The presenter is two objects with a one-way dependency (agni issue 390). `DocumentStore` in
`web/src/document.ts` holds what is true of the open design and its check configuration, whatever the
reader is doing. It owns the two requests that fill it, `ListRules` and `CheckDesign`.
`ViewerPresenter` holds what the reader is doing, reads the store through `presenter.doc`, and pushes
views.

**The dependency runs one way.** A store that read the selection would make a cycle across what may
become a WebAssembly boundary. `document.test.ts` reads `document.ts` and fails if it imports an
interaction module or names interaction state. Its positive control checks that the same patterns
match `viewer.ts`. A field belongs in the store only if it holds with no reader present.

## Opening a design blocks the page until the sheet draws

{{ includeFile "figures/web-client-open-phases.svg" }}

After the first sheet draws, `openFile` still loads the rule catalog, the layout report, the part
parameters, the pickers and the stored reviews. On Jetson without a GPU that took seconds, so the
overlay gives way to `delayedBusy`'s `"soft"` pill (agni issue 1454). A panel that needs the rest says
so. Checks' Run button is disabled until the catalog arrives. A sheet render started in that
window still blocks, since it replaces the drawing.

- **A board open names its phase on the loader** (agni issue 2158). `countingFetch` counts decoded
  bytes against the catalog's `layer_stats` sizes. `web/browser/boardphases.spec.ts` throttles the
  network and checks the count grows.
- **A finished open logs its phases** (`web/src/openphases.ts`), as in `agni drew board <uri> in N ms:
  reading design 0, preparing board 105, …`.
- **A superseded open stops between phases.** Each `openFile` takes a number, so an older open never
  pushes its catalog or report over a newer one.
- **A browser spec waits on `data-busy`**, since the overlay's show delay leaves no other way to tell
  a loading page from a loaded one.

## The live page contract

A viewer page is reached three ways (agni issue 1150).

| Entry | Code |
|---|---|
| A link | `ViewerLocation` in the URL, applied once by `restore` |
| A click in a panel | the presenter |
| A call from a host | `ViewerPageAPI` in `web/src/pageapi.ts` |

All three share the code that picks where the page goes. `sheetToOpen` in `viewer.ts` picks the sheet
for a finding, a review finding and a verdict. A passing verdict carries its own sheets in
`Verdict.sheets`, filled by `AnnotateRunSheets` in `service/sheets.go`. `restore` and `applyLocation`
both end in `arrive`. `web/src/navparity.test.ts` runs each path to the same finding and verdict. A
new way to move the page goes through these, or it gets a row in that test.

`ViewerPageAPI` is the TypeScript face of `ViewerPageService` (`protos/agni/v1/viewer/page.proto`).
`pageservice.ts` dispatches a method name and a protojson body, and a transport only carries that
pair. Today the transport is postMessage from a parent frame (`embed.ts`, origins from
`agni serve --embed-origin`).

- The page takes one request from any origin, `ApplyLocation` carrying only a `url` (`isLinkOnly`). A
  saved report sends it, and its reply carries no location.
- A click on the focused finding clears it. A call asks for a state, so selecting the focused finding
  keeps it.

[Questions, links and the live page](../viewer-control/) shows how the three layers meet.
[Driving an embedded viewer](../../build/embedding-the-viewer/) shows how a parent page uses it.

## App events and the review tour

Once the viewer has done something for the reader, such as running the checks or saving a report, it
sends a named event to the page's `EventBus` (`web/src/viewerevents.ts`). The presenter emits through
its `events` port, and the query panel and `main.ts` through `viewerEmitter`. `ViewerEvents` types
every payload, and `viewerEventNames` must list every event or the file fails to compile.

The review tour (`web/src/reviewtour.ts`, `?tour=review`) is tsappkit's `Tour` over those events
(panyam/goapplib#128). A step advances on the viewer's event for the action, never on an inferred
click, so a new step starts with a new event. `reviewtour.test.ts` fails on a step whose event nothing
emits. `?tourpace=host` holds each step until a driver releases it through `__agniTour`. The
browser-review walk drives the tour this way, so a hole that misses its control fails the gate.
