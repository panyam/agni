---
title: "Working in the web client"
description: "The four edits a new viewer panel takes, and the traps that ship green in CI and broken in the browser."
---

This page collects what bites when you change the web client. It covers the edits a new panel
takes, the framework behaviours that produce an inert UI with every unit test green, and the
failures that only a real browser or a composition-root test can see. The architecture underneath is on
[Web app and presenter](../web-app/). The panels serve an interaction model, and
[Picking and querying](../web-picking/) describes it.

## Wiring a new panel

**A new viewer panel takes FOUR edits**, and everybody forgets the last one. They are the island
(`web/src/<panel>.tsx`), its hole in `web/templates/ViewerPage.html` (`data-component="..."`), its
field on `ViewSink` in `web/src/viewer.ts`, and its construction plus wiring in `web/src/main.ts`.

**A panel that DOCKS costs one or two more.** Every docked panel takes an entry in `VIEWER_PANELS`
in `web/src/dock.ts`, and `dock.test.ts` asserts the registry by exact list, so it catches a missing
entry. A panel that starts in a drawer says so in its entry's `defaultPlacement`, and that is all it
takes. A panel that starts in the grid also takes a line in `defaultLayout`. Nothing catches a missing
line, and the line has an ordering rule. dockview resolves `referencePanel` against panels that
ALREADY EXIST. Suppose a new panel tabs with a panel that the layout places later. Then boot throws
rather than deferring. The trace panel first failed `composition.test.ts` this way. Add the panel
after the one it tabs with.

## Drawers

The dock is goapplib's `tsappkit-dock` over dockview 7 (agni issue 1549). Sheets starts in a left
drawer (agni issue 1542). On the right, Checks, Rules, Lexicon and Coverage start as tabs in one
drawer, and Review starts in a drawer of its own (agni issue 2189). A drawer slides over the grid with
a scrim behind it, and a click on the scrim or Escape closes it. Only one drawer on an edge is open at
a time. ⌘/Ctrl+G shows or hides Sheets.

- **Each drawer has a chip on its edge's rail.** `createViewerDock` builds the chips from
  `dock.drawers()`, and rebuilds them on `drawersChanged` and after every move. A chip carries its
  drawer's id in `data-drawer`, and its first panel in `data-panel`, which also names it. A tab's ⋯
  menu moves its panel into another drawer, into a new drawer on an edge, or into the grid. A tab
  dragged onto a chip moves into that chip's drawer. An emptied drawer takes its chip with it.

- **Bring a panel forward with `ViewerDock.reveal`, not `dock.show`.** dockview shows a panel brought
  forward in its group on its next animation frame, and a hidden field takes no focus. `reveal` shows
  the panel at once, so a focus right after it lands. For a panel in the grid it also closes both
  drawers, since a drawer would cover part of the grid.
- **Choosing a sheet closes the Sheets drawer.** A tile's select and its open-beside button call
  `hideDrawerOf("overview")` first, so the sheet chosen is in view.
- **An open drawer owns Escape.** The viewer's own Escape clears the highlight and the selection. It
  listens in the capture phase and steps aside while a drawer is open, so the dock closes the drawer
  and the highlight stays.
- **The default sizes go into the dock's first save.** `tsappkit-dock` lays dockview out from its
  container before it builds the default layout (goapplib issue 148), so `defaultLayout` sizes the
  rail and the query strip at once. `createViewerDock` adds its header buttons before the dock
  exists, since a header that grew after the layout shrank the grid, and the query strip with it.
- **A drawer comes back closed.** The dock restores a drawer's panels, front tab and size, and leaves
  it closed (goapplib issue 148).
- **A spec opens a drawer before it clicks inside it.** `showPanel` in `web/browser/panels.ts` opens a
  drawer panel or brings a grid panel forward, and `hideDrawers` closes any open drawer from its scrim
  before a click on the drawing. A wait on a drawer panel's state waits for it in the DOM with
  `state: "attached"`, since a closed drawer's content is not visible.

`main.ts` is the composition root and nothing else constructs it. The presenter's view ports are
OPTIONAL by design, because an embedding host may leave a panel out (see `build/extending.md`). So an
unwired port is a silent no-op rather than a type error, and every other test misses a forgotten fourth
edit. That has shipped a green-CI, broken-in-the-browser feature twice, once with a client never passed
and once with a view never wired.

`web/src/composition.test.ts` now boots the real `main.ts` under jsdom against the real page and fails
on any of those omissions, so let the test tell you what you forgot. Read its header comment before
changing the wiring; `docsite/content/architecture/web-app.md` has the rationale.

## Sheet views are panels made at run time

A sheet view shows one sheet of the open design beside the canvas (agni issue 1326). The reader opens
one from a tile in the Sheets panel, and nothing opens one by itself. So a schematic and its board
sit side by side, and a click on one finds the part on the other. A view is a different kind of
panel from the ones above.

- **It has no hole in the page and no entry in `VIEWER_PANELS`.** `SheetViews`
  (`web/src/sheetviews.ts`) makes each one, and `addSheetView` in `dock.ts` docks it under an id
  starting `sheetview-`. The dock's `resolve` and `hostFor` hand that id its title and element. A
  saved layout that names a view restores without it, since the dock drops every id that neither the
  registry nor `resolve` knows. A view
  names a sheet of one design, and the next page may open another. The same holds within one page.
  When a link, `ApplyLocation` or back and forward opens another design, `openFile` calls the view
  sink's `closeSheetViews`, and `SheetViews.reset` closes every view (agni issue 1425).
- **It draws through a `SheetSurface`** (`web/src/sheetsurface.ts`), as the canvas does (agni issue
  1368). A surface holds an `SvgView` and, once the reader picks WebGL, a `CanvasComponent` with a
  canvas of its own. It draws from the canvas's snapshot, layout and symbol source
  (`ViewerPresenter.drawing`), so a pick in a view reads the keys that a pick on the canvas reads.
  The bar's renderer picker chooses SVG or WebGL per view. A board view opens in WebGL when the
  canvas draws in WebGL or the GPU is hardware, and in SVG otherwise (agni issue 1536). Any other
  view opens in the canvas's renderer. A view moved to another sheet takes that sheet's renderer by
  the same rule, until its reader picks one with the checkbox. A WebGL view lights a selection against the packed keys it holds, and frames it through
  its camera (`CanvasComponent.reveal`). Leaving WebGL frees the view's GPU copy of the sheet, since
  each WebGL view holds one.
- **The selection is shared and the camera is not.** A pick in a view selects through
  `PropertiesPresenter.select`, as a pick on the canvas does. `onSelect` then hands the selection to
  every view, and the canvas follows a pick made in a view. Each one moves by `chooseSheet`
  (`web/src/sheetfollow.ts`). It stays on a sheet that draws the selection, switches to the first that
  does otherwise, and offers the others as chips. Then it centres on the highlight. The presenter's
  `sheetToOpen` calls the same function, so a finding opens a sheet the same way. **A view showing the
  board stays on the board** (agni issue 1481). Say the reader picks a DNP part, or one renumbered
  after layout. `chooseSheet` marks the answer `absent`, and the view keeps its camera, lights
  nothing of the selection and says "C7 is not on the board" in its bar. The canvas does the same
  when it shows the board, through the `#board-absent-note` strip.
- **A board view turns to the selection** (agni issue 1587). Say the reader picks a capacitor on the
  schematic, and the board places it on the bottom. `drawnOn` asks `LocateSubjects` with the board
  read, and its answer's `board_follow` names the side to show and the layer rows to turn on, the
  copper the selection uses and the silkscreen of its part's side. The engine decides both
  (`followOf` in `service/boardindex.go`, agni issue 1635), so a front end in another language follows
  a selection the same way. The pane flips to that side and turns those rows on, and never hides one. The bar's Follow side checkbox
  turns this off for every board view, and browser storage keeps the choice.
- **Back and Forward replay a selection** (agni issue 1588). Say the reader clicks a connector, then
  a diode, then a regulator. `SelectionHistory` (`web/src/selectionhistory.ts`) records each entity
  selection that reaches the Properties presenter's `onSelect` hook, whichever view or panel made it,
  and keeps 100. A clear is no entry. A step selects the entry again with the hook's recording off, so
  every sheet view follows it as its link says and the canvas follows it through `followOnCanvas`.
  Another design starts a fresh trail. The keys are `[` and `]`.
- **A view steps through the sheets that draw the selection** (agni issue 1589). `sheetStep`
  (`web/src/sheetstep.ts`) orders the sheets `LocateSubjects` names by the design's sheet order, drops
  the board, and says which sheet is next and previous and where the view stands, such as "2 of 4".
  An area asks about each part, pin and net in it, and steps through the union. With nothing selected
  it steps through every sheet. The canvas bar (`web/src/stepbar.tsx`) and each schematic view's bar
  carry the controls. The keys `,` and `.` step the view the reader last pressed in, the canvas until
  they press in a sheet view.
- **A walk lights every view** (agni issue 1480). The presenter hands the walk's shades to
  `SheetViews.setUnderlay` through `ViewSink.underlay`, and each view lights them under its selection.
  A walk row selects its net or part as a query cell does, so a board view centres on it. The pane
  fetches the underlay and the selection as two overlay documents, and its reveal frames the last one
  alone, so a click on one part does not zoom out to the whole walk.
- **A trace lights every view too** (agni issue 1551). `runTrace` hands the views the route it lit on
  the canvas through the same `underlay`, and asks them to reveal it, so a view that follows glides to
  frame the route and a view whose link is off lights it where it is. A walk doesn't ask, since it
  widens hop by hop. Whichever of the two ran last owns the underlay.
- **A view's link** is `follow`, `locked` or `off`. Locked views on the SAME sheet mirror pan and zoom.
  Two sheets have different frames, so the schematic and the board never share a camera. A WebGL view
  and an SVG view measure their centres in different units, so they do not lock either.
- **An idle SVG view shows an image of its drawing** (agni issue 1482). Chrome layerizes every paint
  chunk in the document on each frame, and an inline board adds thousands, so an idle board beside the
  schematic slowed its pan. A second after the pointer leaves, `SvgView.park` serializes the drawing
  into a blob `<img>` with the hidden layers' rules inside it, and sets the live `<svg>` to
  `display: none`. The overlay stays live over the image. The pointer entering brings the drawing back,
  and so do a reveal, an area and a pin's framing, since each one measures the drawing. A turn or a
  layer change also makes a new image (`touch`). The canvas never parks.
- **A view floats** through dockview's floating groups. With the `always` renderer its content then
  sits in a `dv-render-overlay-float` element, not inside the floating group's own container.
- **A view turns** to match the board on the bench (agni issue 1327). It rotates by quarter turns and
  flips either way, which gives the board's eight orientations (`web/src/orient.ts`). The orientation
  is a CSS transform on an element between the pan and zoom layer and the drawing, turning about the
  drawing's centre. So pan and zoom stay a translate and a scale, and the browser hit-tests through the
  turn. Fit and reveal map their boxes through it. **The bottom view** is any board turn with one flip on,
  since a board turned over is the top's mirror image and two flips are the top turned half round
  (`fromBelow`, agni issue 1472). It redraws the strata with the back copper nearest (`orderStrata` in
  `web/src/boardstrata.ts`). A flip button stays pressed while its flip is on along that screen axis. A
  sheet's turn is kept per design and sheet in `localStorage`, so a board view opened again comes back
  turned. Locked views exchange the drawing point at their centre and the zoom (`getCentre`), so a top
  view and a bottom view of one board stay over the same spot. **A WebGL view turns the same way**.
  The camera composes the orientation's turn (`orientTurn`) with pan and zoom, picking inverts
  through it, and the text layer takes the same turn. From below, `strataDrawOrder` draws the zones,
  pick areas and copper nearest last, and a click reads that order. Back-side board text arrives
  marked `PackedLabel.mirror`, so the text layer flips it as `BoardSVG` does.
- **A view hides board layers on its own** (agni issue 1401). L over the view opens the list that
  the Sheets panel shows for the canvas (`LayerPopover` in `web/src/layerpopover.ts` over
  `BoardLayerList` in `web/src/boardlayerlist.tsx`), over a hidden set of the view's own. The popup
  adds a filter, arrow keys and single-layer mode (agni issue 2178). The view writes its rules scoped to its own drawing
  (`[data-sheetview="<id>"] .sheetview-canvas`), so a reader can show In2.Cu alone beside the canvas
  and keep the whole board on the canvas. Once the reader chooses, the view keeps the set with its
  turn (`ViewTurn.hidden`), per design and sheet. A flip gives each row on the side now in view its
  partner's state on the side it left (`carrySide`, agni issue 2184).
- **The page's keys go through tsappkit's `KeyboardShortcutManager`** (agni issues 2178 and 2184).
  `main.ts` registers them with a description each, and `?` lists them. L and M act on the board
  under the pointer, a board view's or the canvas's. A key some other code handles, such as Tab while
  measuring, is registered `listOnly`, so the list names it and the manager leaves it alone.
- **The layer list states each layer's thickness** (agni issue 1603). Say a reader wants to know
  how far In2.Cu sits under the surface. The list shows each row's thickness from the board's stack,
  "0.035 mm" or "thickness unknown". Edge, Through and Zones have no stack row, so they show none. A
  dielectric draws nothing and has no row to toggle, so a Stack table under the rows lists the whole
  stack from the top of the board down, dielectrics and masks included. Its last line compares the
  layers with the board thickness the file states, and turns red when they differ by more than
  `core/stackup`'s tolerance. `render.BoardLayers` fills `BoardLayerRow.thickness`, and
  `render.BoardStack` fills `GetSheetResponse.board_stack`, so the client formats nothing.
- **A board view can draw its stack apart** (agni issue 1593). Say a reader wants to see which inner
  layer a net runs on. **Stack** in a board view's bar draws each packed group at a height in WebGL,
  at the depths the engine serves. The renderer's shader takes a `mat4` view and a `u_z` per run of a
  group, so the flat view sets z to 0 and draws as before. `render.BoardStack` places each stack row
  in depth (`BoardStackRow.top_mm` and `bottom_mm`), with `render.TypicalMm`'s thickness for a row the
  file leaves out, and gives each drill span the depths it runs between and each part body the height
  it draws at, `render.TypicalBodyMm` where the file states none (agni issue 1635). So a front end in
  another language draws the stack at the same heights. `web/src/stacklayout.ts` lays the rows out
  as served, and `groupDepths` puts each `BoardLayerRow`'s groups at their layer's depth. The Through
  and Hole groups draw as barrels instead, from `BoardStackView.drills`, and each dielectric and mask
  draws as a slab from `outline_tris` (`web/src/stackgl.ts`). `core/render`'s `TestBoardStackTwin`
  writes the Jetson cut's served rows to `core/render/testdata/jetson_cut_stack_twin.json`, which the
  viewer's stack tests read. `web/src/stackcamera.ts` is an orthographic orbit camera.
  Orthographic keeps a length the same at any depth, so the drawn height at explode 0 can equal the
  board's thickness, and a click becomes a ray that meets each plane at one point.
  `web/src/stackpick.ts` asks the flat board's pick index at that point, plane by plane from the
  nearest, with the other planes' groups hidden, so a pick keys a net as the flat board's does. The
  pane remembers its renderer and view, and leaving the stack view restores them. The canvas writes
  a clickable point on each copper layer's tracks to `data-stack-probes`, which the cross-probe walk
  clicks, since a WebGL drawing has no element to aim at.
- **The stack view stands each part on its side of the board** (agni issue 1352). Say a reader wants
  to see which parts sit over a via before turning the board over. `BoardStackView.bodies` gives one
  body per placement. Its footprint is a convex ring, the hull of the part's courtyard, of its fab
  outline when it has no courtyard, and of its pads when it has neither. Its height is
  `ComponentPlacement.height` in millimetres, and is unset when the file gives none.
  `web/src/stackbodies.ts` extrudes each ring off its side's face. A part's height draws at the
  board's true scale whatever the explode control says, so a 2 mm part never towers over a spread
  stack. A part with no stated height stands at 1 mm in `Style.PartBodyDefault`, and the **Parts**
  toggle's note counts those parts. A click meets the near side's parts first, then the layers, then
  the far side's parts, and a body picks as its part. Only a body's top face picks, so a body seen
  edge on picks through to the layers. The canvas writes a clickable point on a few parts to
  `data-stack-body-probes`. KiCad's own 3D export checks the blocks (agni issue 1643). On Glasgow
  revC3, every one of the 213 models kicad-cli places sits inside its part's block, on the same side.
- **The stack view has a board look beside its layer look** (agni issue 1653). Say a reader wants the
  board as it comes off the line, as kicad-cli renders it. Board in the stack bar draws an opaque mask
  on each face, outer copper as mask over copper, pads in their finish and white silkscreen, and hides
  the inner layers and the dielectrics. `web/src/stacklook.ts` plans it from the board's layer rows.
  The renderer's `setLook` recolours whole groups, and recolours each pad primitive, which its key
  tells apart from a track by its pin. So nothing repacks, and a highlight still wins over a look
  colour. The colours come from `render.Style` and travel as `BoardStackView.board_look`. Each block
  also takes its part's class colour from `Style.PartClass`. The service reads each part's
  `device_classes` from the design and passes them to `render.BoardStack` as `WithPartClasses`. A
  board's own stack colours, such as a mask KiCad's file calls White, are not read yet. kicad-cli's
  default render ignores them too.
- **The stack view puts each layer's text on its plane** (agni issue 1607). The stack camera is
  orthographic, so a plane at one height maps onto the screen by a flat transform. The text overlay
  keeps one `<g>` per primitive group, and `placeOnPlanes` gives each one the matrix
  `planeMatrix` (`web/src/stacktext.ts`) works out from three projected points. A face's text shows
  only from its own side. The overlay draws over the scene, so once the view settles,
  `occludedLabels` hides each label whose anchor a part's block covers: the ray from the camera
  through the anchor enters a block first (agni issue 1657). It hides a whole label at a time, by
  visibility, so a reader's hidden layers still hide by display. A click on a via's barrel picks its net (`hitBarrel` in
  `web/src/stackpick.ts`) when the barrel is nearer than the plane under the pointer.
- **A board opens with its fab layers hidden** (agni issue 1486). Fab text is each part's value and
  reference. On Jetson's board it is most of the 5,732 texts, and it covers the copper and runs past
  the edges, so a first look read as a rendering bug. `defaultHidden` in `web/src/boardlayers.ts`
  picks the rows whose kind is `fab`, and the canvas and every board view start from it until the
  reader chooses. The canvas keeps a choice per design in browser storage. Showing every layer is
  stored as `[]`, so it survives a reload, and only a design with no stored choice gets the default.
- **A board opens with the side in view** (agni issue 2185). `openHidden` in
  `web/src/boardlayers.ts` adds the inner copper, the other side, and the side's mask, paste and
  courtyard to `defaultHidden`'s rows. The canvas opens the front. A board view opens the side its
  kept turn shows, and turning over shows the other side while the reader has chosen no layers. The
  canvas and every view fetch only the shown rows' chunks. A view tracks the chunks its drawing
  holds, asks `boardForView` for more when it shows a row, and asks for every chunk before the stack
  view. Turning a view over only turns the other side's rows on. A selection shows its side's
  copper and silkscreen (`sideRows`): a board view through Follow side, and the canvas through
  `showSelectionSide`, which reads the side off the drawing where it can and asks `LocateSubjects`
  only where it cannot, since on the browser engine a located board reads the whole board file.
  After the first frame the canvas warms the back's outer copper and keeps nothing, so a flip
  reads it from the browser's cache. It warms nothing else, since each layer costs the server a
  packing. `EveryLayerSetting` restores the old open, from the layer list's checkbox, `?layers=all`
  or `agni serve --board-layers all`.
- **A view costs nothing per frame while nobody touches it** (agni issue 1479). Every WebGL drawing,
  the canvas, each view and each side of the visual diff, asks a `DrawGate` (`web/src/drawgate.ts`)
  before it draws a frame. It draws only when the camera's matrix, its size, the pixel ratio or
  its sheet's drawing changed. The renderer counts each change to its highlights, overlays, draw
  order and hidden layers in `Renderer.version`. The gate compares the matrix rather than hooking
  each place the camera moves, so a camera moved from outside, by a locked peer or the other side
  of a diff, still draws. A view behind another dock tab has no area and draws once it is shown.
  Each canvas counts its frames in `data-draws`, and `web/browser/drawonchange.spec.ts` holds a
  board beside the schematic to no draws while the schematic pans. **An SVG view is partly
  isolated.** `.sheetview-canvas` takes a compositor layer and `contain: strict`. Chrome still
  layerizes the whole document's paint chunks on every frame, so a large SVG board beside the
  canvas costs the canvas's pan some time even untouched. On Jetson a pan took 2.2 s with the
  board open against 1.9 s closed, and 2.5 s before the layer.
- **A view shows its own loader while it draws.** A large board takes a second or more to draw, so
  the view covers its stage with a `.sheetview-busy` loader, and the canvas and the other views stay
  usable. It uses the page loader's `delayedBusy` (`web/src/busy.ts`), so a quick draw does not
  flash it. A reader can pick another sheet before the first is drawn, so only the latest draw takes
  the loader down. Putting a drawing on screen blocks the page, and the show delay cannot run out
  while it does. On a fast engine the answer arrives inside the delay, so a drawing over
  `HEAVY_DRAWING_BYTES` puts the loader up at once and waits for a paint before it draws. Jetson's
  5.6 MB board SVG blocked the page for about 190 ms after a server answered in 80 ms.

## A board the design does not declare

A design that declares no board, or the wrong one, gets one from "Use a board…" in the Sheets panel
(agni issue 1367). The picker lists the design's mount with `ListDirRequest.mark_boards`, so the
server marks what can be a board. `DirEntry.board_uri` is the file itself, or an ODB++ job folder's
`matrix/matrix` entry, since a loader reads exactly the artifact it is handed. Picking one opens the
page again with `?board=<mount>/<path>`, and the snapshot registry then sets `boardUri` on every
snapshot the page ingests, as `?flatten=1` sets `flattenHierarchy`. So the board sheet, its sheet
view, `LocateSubjects` and the board-tier rules all read it, and a link or a reload keeps it. The
browser engine needs nothing extra, because `mountingFetch` lists every `mount://` URI in an
ingest's body, `boardUri` included, and brings in that board's files. The board belongs to the
page, not the design, so the CLI and CI never see it.

"Save to design.yaml" moves the board from the page to the design. The page asks
`WorkspaceService.DeclareCompanion` for the descriptor's text, and the server writes nothing. An
existing `design.yaml` is edited as a YAML node tree, so its comments and other keys survive. A new
one names the design as `ProposeDesigns` would, and extends the nearest `project.yaml`, since a design
under a project that names none fails to load. A board outside the design's folder is refused,
because a descriptor's companions stay inside it. In the drop mount the page writes the text into the
drop store under `.agni-overlay/`, as the Load page writes a proposal, and opens the design again
without `?board=`. A served design's folder belongs to whoever runs the server. So there the page
shows the text, and the reader commits it.

## Walking outwards in the viewer

A reader selects a part or a pin, and Properties offers a walk per kind that `ListWalkKinds` lists
(agni issue 1341). Choosing one calls `WalkDesign` at one hop and shows the walk in the Trace tab,
above the two-pin trace. The presenter lights the start alone, and the host zooms to it with
`SvgView.revealOverlay`. Then the presenter lights the whole walk, each hop in its own shade
(`walk.ts`, `HOP_COLORS`). A net where the walk stopped, a ground or a rail, is not lit. It runs
across the sheet, and on a board its overlapping segments stacked to solid grey however faint the
shade (agni issue 1562). The tab says the walk stopped there. The parts crossed are red, and the parts left uncrossed are outlined. The tab groups the nets
by hop, and each hop folds. Each net and part locates on its sheet, and `locateInWalk` keeps the
walk lit under the focus. Wider and Narrower walk again a hop further or nearer. A part left
uncrossed has a Cross button, which walks again with it in `through`. The address bar keeps the
walk as `walk=`, `walk_kind=`, `walk_hops=` and `walk_through=`, and a link walks it again on
arrival.

Below the hops the tab asks goal questions (agni issue 1340). The reader picks a reached net in
"Ask from", or leaves the start's own, then presses To the pull-up, To the rail, or To the pin with
a pin typed beside it. Each one walks again with the goal on the same `WalkDesign` request, so the
routes come back with the walk they extend. The tab shows each route as one line, as
`RenderRoute` spells it, then each net with the part crossed into it. A no-route and a goal that
names nothing show as two different notes, as a trace's do. The canvas lights the routes over the
walk in magenta (`goalSpecs`, `WALK_GOAL_COLOR`), with a pin goal's pin on top. A routed goal
then moves the view onto its route (agni issue 1423). The view opens the sheet that draws the
route's last net, keeping the walk's sheet when that one draws it (`goalSheet`). It lights the
start, the parts the route crosses and a pin goal's pin, and zooms to them (`goalRevealSpecs`)
before the walk is lit around them. A route's nets are left out of the zoom, because a pull-up's
route ends on a rail that runs across the whole sheet. The address bar
keeps the goal as `walk_goal=`, `walk_at=` and `walk_to=`. The two-pin trace below the walk stays
for two ends that no walk has reached.

**A revealed subject glides into view** (agni issue 1546). A reveal moves the canvas or a sheet view
to its target over 300 ms, eased in and out, with the zoom on a log scale and the centre on a
straight line (`web/src/glide.ts`). A wheel, a drag, a refit or a host's `setView` stops it where it
is, and a new reveal replaces it. A reader whose system asks for reduced motion gets the jump.

**The two-pin trace offers only the end pins a trace can reach** (agni issue 1541). Once the start
field names a pin of the design, the panel asks `ReachablePins` with the radius in the dropdown beside
the end field, 6 crossings unless the reader picks fewer. The end field then lists only the parts with
a reached pin, and each pin says how many crossings away it is. A rail is named in a note with its
pin count rather than listed, since a ground carries hundreds of pins. The engine walks as trace does
(`ReachToTerminus`), so every offered pin routes, and a pin typed by hand still traces. An answer is
used only while the start pin and radius on screen match it, so a late answer for an earlier pin
never fills the list.

## A design with no drawing opens on agni's layout

Say someone opens a bare `.edn`, or a `.kicad_pcb` with no schematic beside it. Neither holds a
drawing, so the viewer draws the parts on agni's default layout, and the result looks nothing like
the designer's sheets. The viewer offers no layout picker, so the page has to say why. `GetDesign`
sends `drawing_note`, a sentence naming the file that would draw the sheets, such as the `.eds`
beside an `.edn`. The format registry holds that pairing as `Format.DrawnBy`, so the page keeps no
list of formats. The strip shows the sentence on every sheet but the board, which draws itself.

`?layout=` and `?symbols=` still pick an auto-layout or the symbol source from the address, for
comparing the layouts by hand. The CLI's `--layout` is unchanged.

## Traps that ship green

**A panel's derived rows must be MEMOIZED, or selecting a row rebuilds the whole panel.** Solid's
`<For>` keys by object REFERENCE, and a derivation like `collapseSorted(props.state().findings)` mints
fresh objects on every call. Written as a plain function it re-runs on ANY state push. A new selection
changes nothing about the rows, but pushing one produced all-new objects. `<For>` matched none of them,
and the entire table was torn down and rebuilt. Rebuilding the rows resets the scroll container,
so clicking a finding halfway down a long list threw the reader back to the top (agni issue 367).

The fix wraps the derivation in `createMemo` over the one input that should rebuild rows. A Solid memo
compares by reference, so a push that leaves that input identical stops at the memo boundary. The
selected row still restyles. The row component reads `selected` itself, and that fine-grained read
recreates nothing. A derivation feeding `<For>` is a memo, and the memo boundary is a correctness
concern here rather than a performance one.

**`LOCATE_REASON_UNSPECIFIED` is not a neutral default.** Its contract is "the entity IS drawn,
expected to highlight", so leaving it on a subject that cannot be located actively tells the viewer to
say nothing. `AnnotateSheets` set a reason for buses alone. So every undrawn NET shipped a value that
asserted the opposite of the truth. Clicking such a finding did nothing and explained nothing. The same
net, reached through a query result cell, explained itself perfectly (agni issue 366). If a zero value
asserts a positive claim, every producer has to set it, or it lies by omission. `NO_GEOMETRY` makes a
narrower claim of the same kind. It says the schematic was read and leaves the entity out. When the
schematic failed to read, every subject reads `SCHEMATIC_UNREADABLE` instead. A broken companion once
made a whole design look drawn on no sheet, and nothing said the file had failed (agni issue 1230).

**`pnpm run typecheck` cannot see a test fixture that is a PLAIN OBJECT LITERAL standing in for a
proto message.** Nesting `Project`'s config fields under `config` left
`projectpresenter.test.ts` structurally wrong and the typecheck green; only the runtime assertion
caught it. So after a proto reshape, `pnpm run typecheck` passing is NOT evidence the web side is
done. Run `make testall`. Prefer `create(SomeSchema, {...})` in a new fixture, which does get
checked.

**A `oneof` on the wire is a FIELD NAME, not the `{case, value}` pair the client decodes it into.**
A boot test that stubs `fetch` writes the SERVER's JSON, so `GetSheet` returns `{"svg": "<svg…>"}`.
After decoding, the TypeScript client hands you `{content: {case: "svg", value: "<svg…>"}}`. A stub
that writes that shape yields an empty document and a blank stage. The test then fails for a reason
unrelated to the wiring it was written for. `composition.test.ts` carried that wrong shape harmlessly
for months, because it asserts only that a call was MADE. `browse.test.ts` asserts what came back, so
it noticed on its first run.

**A JSX expression that reads only PLAIN OBJECT properties never re-runs.** Solid wraps an attribute
or child expression in an effect over the signals it reads. Suppose `p` came from a list and is not
itself reactive. Then `class={p.pinRefs.includes(x) ? "on" : ""}` subscribes to NOTHING and renders
once. The data changes, the DOM does not. Read through the accessor instead
(`props.spec().parameters.some(...)`), which tracks. This shipped an inert set of buttons with every
unit test green. The helpers were correct, and only the subscription was missing. Only a component test
sees it, and `transcribe.test.tsx` covers the pin and relation editors but not the binding chips.

**Never `window.confirm` / `alert` / `prompt` in a panel.** A native dialog blocks the page, which
blocks browser automation outright, so the screenshot and drive-the-app flows stop responding with no
error. Use an inline two-step (the `deletePackage` confirm in `transcribe.tsx`), which is also better
UX, since it can name what is about to be lost rather than asking a generic "are you sure".

## A library that cannot load is a component that cannot be tested

One import kept the datasheet workbench untested for a long time. The workbench is `regionview.tsx`
and `transcribe.tsx`, in `datasheet/web/src` since agni issue 744. `pdfrender.ts` sets pdf.js's worker
options and pulls in its canvas module at LOAD time. That module reaches for `DOMMatrix`, which jsdom
does not have. So any file importing it throws before a single test runs, whatever the test intended to
assert. An 885-line component with no component test looked like a testing gap, and the cause was the
import graph.

The split below fixes it, and the same split works for any browser-only library.

- `pdfsource.ts` holds the PORT (`PdfSource`, `RenderedPage`) and imports nothing at runtime. Naming
  a pdf.js TYPE is free, because `import type` is erased.
- `pdfrender.ts` holds the implementation and exports `realPdfSource`.
- `regionview.tsx` names only the port, and takes it as a required parameter. **A default would
  reintroduce the problem**, since a default value is a runtime import of the implementation.
- `datasheets.ts`, the composition root, is the single place pdf.js enters the app.

So a test supplies a stub page and renders the real workbench.

<details>
<summary>What the tests that became possible then caught</summary>

`regionview.test.tsx` covers the non-passive wheel listener, the live-transform / settled-rasterize
split, and fit-on-first-page. `transcribe.test.tsx` needed no port at all, only a stub handlers
object, and found a swallowed keystroke on its first run (a signal was set before the event value
was read, so Solid wrote the empty derived id back into the field mid-handler).

</details>

## A panel that works on click can still be broken on arrival

Two bugs shipped past a green unit suite and were found only by driving a real browser, both on the
arrive-by-link path rather than the click-a-row path.

A cold load has empty caches. So a URL naming a verdict opened on "Press Run checks" and resolved
nothing. The CLI-to-viewer hop failed at the one moment it is used. Separately, the presenter set the
focused id without pushing state. The canvas drew the proof, but the panel remained on the other table.
The sentence explaining the proof remained hidden behind a toggle, and the reader has no reason to know
about that toggle.

Neither is a rendering bug, so `make browser-test` is not for either one. **A panel test mounts state
directly, so it only ever exercises the state a working presenter would push.** A deep link is a
different entry point into the same panel, arriving with caches cold and view state unset. Test the
arrival, not just the interaction.

## Two caches for one answer will drift

The presenter caches check results per rule so toggling a rule that already ran costs no round-trip.
When the considered set arrived it got a second cache beside the first, filled from the same response,
and the two drifted apart. Findings were invalidated in two places and verdicts in one. So after a
change to the naming vocabulary, the screen still showed a considered set computed under the old one.

That matters more for verdicts than for findings. **A verdict is keyed by rule NAME, and rule names
change when the convention changes.** The server's naming rules disappear, and the request's appear
under a different namespace. So a surviving verdict can name a rule that no longer exists. It can
answer for a subject that nothing re-examined. That verdict claims coverage from a run that never
happened.

The first fix was to clear them together and assert it, rather than leaving the mirror between two
caches to hold by inspection. Agni issue 390 then removed the mirror. The server keeps each rule's
results on the design's cached model, so a rule it has already run costs a round trip and no
evaluation. The presenter holds one run. That run is the engine's `CheckDesignResponse`, with the
rules it answers. The findings, the considered set, the skipped rules, a saved report and the Tables
panel all read that run. A new design or a convention change drops it in one place.

The presenter still keeps that one answer rather than asking the server again on every Run. Run asks
only for the selected rules the run lacks and folds the reply in. Asking for the whole selection
each time was measured on Jetson at 0.3 to 0.8 s in the browser for an answer already on screen,
where keeping it costs nothing. The rule is one held answer per question, never a second copy of it
beside the first.

## The document half and the interaction half

The presenter is two objects with a one-way dependency (agni issue 390). `DocumentStore` lives in
`web/src/document.ts`. It holds what is true of the open design and of its check configuration,
whatever the reader is doing. That covers the design's identity and sheets, the layouts it offers, the
rule catalog and the active ruleset, the held check run, the expectation sidecar and the naming
convention. The store owns the two requests that fill those, `ListRules` and `CheckDesign`.
`ViewerPresenter` holds what the reader is doing (selection, focus, highlights, camera, panel tabs, the
busy state). It reads the store through `presenter.doc` and pushes views.

**The dependency runs one way.** Interaction reads the document, and the document never reads
interaction. Imagine the store asked to "recompute the verdicts for the selected subject". That would
make a cycle across what may become a WebAssembly boundary, the expensive kind. `document.test.ts`
reads `document.ts` and fails if it imports an interaction module or names interaction state. Its
positive control checks that the same patterns match `viewer.ts`. A new field belongs in the store only
if it holds with no reader present. A field that changes with a click belongs in the presenter.

## Opening a design blocks the page until the sheet draws

`openFile` reads the design, resolves its project and draws its first sheet. Then it loads the rule
catalog, the layout report, the part parameters, the pickers and the stored reviews. The sheet is on
screen for that second half, and on Jetson without a GPU the second half took seconds. So the loader
blocks the page behind its full-screen overlay only until the sheet draws. After that it shows the
phase in a small pill that takes no input (`delayedBusy`'s `"soft"` state in `web/src/busy.ts`, agni
issue 1454), and the reader can pan, zoom and click while the rest arrives. A panel that needs the
rest says so itself, such as Checks' Run button, which stays disabled until the catalog arrives. A
sheet render the reader starts in that window still blocks, since it replaces the drawing.

**A board open names its phase on the loader** (agni issue 2158). Say an open takes a minute. The
server may be packing a cold board, the link may be slow, or the browser may be drawing. The loader
says which, in order: `reading design…` while the design is ingested, `preparing board…` while
`GetBoardCatalog` runs, `downloading board… 1.2 of 4.0 MB` while the layers arrive, then
`decoding…` and `drawing…`. The page's transport counts each answer's bytes as it reads them
(`countingFetch` in `web/src/bytemeter.ts`). The browser undoes gzip before the page sees a byte,
so the count is of decoded bytes, against the catalog's `layer_stats` sizes for the asked layers.
Merging and drawing block the page, so on an open slow enough to show the loader, the label paints
before each. A finished open logs one line, `agni drew board <uri> in N ms: reading design 0,
preparing board 105, downloading board 378 (0.2 MB), decoding 5, drawing 12 ms`, so a report of a
slow open says where the time went (`web/src/openphases.ts`). A sheet view's loader takes the same
labels. On the browser engine the page loader first says `starting the engine…` while the workers
load `agni.wasm`, then `restoring the parsed board…` while the server's seed arrives.
`web/browser/boardphases.spec.ts` throttles the network and checks the count grows.

**A reader can now start a second open mid-load**, by changing the layout for one. Each `openFile`
takes a number, and an open that a newer one superseded stops between its phases rather than
pushing an older catalog or report over the newer one. A phase already under way still finishes,
since the check sits between phases.

The loader's element carries `data-busy` from the first busy call to the last, in either form. A
browser spec waits on it before acting, since the overlay's show delay leaves no other way to tell
a loading page from a loaded one.

## The live page contract

A viewer page is reached three ways: a link (`ViewerLocation` in the URL, applied once by `restore`),
a click in a panel, and a call from a host through `ViewerPageAPI` (`web/src/pageapi.ts`, agni issue
1150). All three reach the same place, because they share the code that picks where the page goes.
`sheetToOpen` in `viewer.ts` picks the sheet for a finding, a review finding and a verdict. A passing
verdict has no finding to borrow sheets from, so a verdict carries its own sheets on the wire
(`Verdict.sheets`, filled by `AnnotateRunSheets` in `service/sheets.go`). `restore` and
`applyLocation` both end in `arrive`, which asks what a location carries beyond the design.
`web/src/navparity.test.ts` runs each path to the same finding and verdict, and names any path that
ends elsewhere. A new way to move the page goes through these, or it gets a row in that test.

`ViewerPageAPI` is the TypeScript face of `ViewerPageService` (`protos/agni/v1/viewer/page.proto`),
and the page answers that service itself. `pageservice.ts` dispatches a method name and a protojson
body over it. A transport only carries that pair. Today the transport is postMessage from a parent
frame (`embed.ts`, with the origin allowlist from `agni serve --embed-origin`). Later it may be a
server-held session or an MCP app host. So a transport adds no behaviour, and a call behaves the same
over any of them. The page takes one request from any origin, `ApplyLocation` carrying only a `url`
(`isLinkOnly`). A saved report sends it, and its reply carries no location.
[Questions, links and the live page](../viewer-control/) shows how the three layers meet. The
contract differs from a panel click in one way on purpose. A click on the focused finding clears it,
and a call asks for a state, so selecting the focused finding keeps it. How a parent page uses it is
in [Driving an embedded viewer](../../build/embedding-the-viewer/).

## App events and the review tour

Once the viewer has done something for the reader, it sends a named event to the page's `EventBus`
(`web/src/viewerevents.ts`). Examples are a checklist or the checks having run, a finding or a query
cell located, a set opened, a question asked, an area selected or a report saved. The presenter emits
through its `events` port and the query panel and `main.ts` through `viewerEmitter`. `ViewerEvents`
types every payload, and `viewerEventNames` must list every event or the file fails to compile.

The review tour (`web/src/reviewtour.ts`, `?tour=review`) is tsappkit's `Tour` over those events
(panyam/goapplib#128). Each step dims the page, leaves the controls it needs reachable, and advances
on the viewer's event for the action, never on a click it infers. An action the viewer reports no
event for cannot be a step, so a new step starts with a new event here. `reviewtour.test.ts` fails
on a step whose event nothing emits. `?tourpace=host` holds each step until a driver releases it.
The driver uses a handle the page leaves, `__agniTour`. The browser-review walk takes the tour this
way. In a headed run the reader does each step while the walk checks it. Otherwise the walk acts
through the holes, so a hole that misses its control fails the walk in the gate.
