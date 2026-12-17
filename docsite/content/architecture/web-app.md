---
title: "Web app and presenter"
description: "The browser viewer and visual diff over agni serve, the mount model, the render contract, and the presenter pattern behind the client."
---

The browser viewer and visual diff run over `agni serve`. This page covers the presenter pattern,
the pages, the mount model, the render and highlight contracts, and the client.
[Web service contract](../web-services/) has the wire contract. [Picking and querying](../web-picking/)
covers naming and inspecting an entity. [Working in the web client](../web-client/) has the client's
wiring and traps.

The web tier owns no engine logic. It picks the reader, layout, packer and rule set for each file
and serves the result. The readers, the [diff](../semantic-diff/), the [checks](../rules-and-checks/)
and the [renderers](../geometry-and-rendering/) are engine packages, and the CLI drives them too.

## The presenter pattern

Engine logic runs in a backend that parses large files, in the browser viewer, and in the CLI and
tests. The presenter pattern splits each surface into three tiers.

{{ includeFile "figures/presenter-tiers.svg" }}

- The view holds no domain logic. Picking, hit-testing and the camera are view-local, so the
  presenter never sees pixels or DOM events.
- A WebAssembly Go presenter suits a read-mostly surface. A TypeScript presenter suits continuous
  dragging or live editing, where a WebAssembly crossing on every event adds latency.
- The contract is two proto services across a network or WebAssembly boundary, or a TypeScript
  interface in-process. It is not an event bus or a shared store.
- A semantic command is the primitive. `SetDiffReportContent(html)` may sit on top of
  `SetDiffReport(data)` as a renderer, so the frontend can still be swapped. A canvas takes only semantic
  commands, and a data-heavy panel may take rendered HTML over the same typed state.

## Architecture

The panels, the file tree and the controls push intents to the presenter. The presenter drives the
canvas's sheet surface, which draws the packed form in WebGL or the SVG document in an SVG host. A
sheet view beside the canvas has its own surface (`web/src/sheetsurface.ts`).

{{ includeFile "figures/web-request-path.svg" }}

[Web service contract](../web-services/) lists which service owns which RPC. Server-rendered pages declare holes and the browser's components mount into them, so no
client-side HTML skeleton can drift from the server's.

## The pages

Each server-rendered shell has its own bundle, so a page downloads only what it uses.
`cmd/agni/webpage.go`'s `registerPages` holds the routes.

| URL | Page | Bundle | What it is |
|---|---|---|---|
| `/` | `LandingPage` | `landing.js` | The destinations, this browser's recents, and the designs the server's projects declare. Also the catch-all, so an unmatched URL offers choices instead of a 404 |
| `/mounts/<mount>/<dir>/` | `BrowsePage` | `browse.js` | The design tree and a first-sheet preview. Adds a GitHub mount and removes a runtime one where the server allows it (agni issue 1749). "Add as designs" keeps the ticked boards (`AddDesigns`, agni issue 1736). A folder lists the designs read from it and the boards the server proposes there |
| `/mounts/<mount>/<path>/view` | `ViewerPage` | `app.js` | The canvas in SVG or WebGL, sheet views, checks, query, diff |
| `/mounts/<mount>/<path>/load`, `/mounts/local/load/` | `LoadPage` | `load.js` | Reads a design into the engine's store step by step, then opens the viewer (agni issue 1072). The browser mount's page takes dropped files |
| `/designs/`, `/designs/<id>` | `LibraryPage` | `library.js` | Every stored and mounted design by series (agni issue 1719), and one design's page (agni issues 1697, 2568) |
| `/projects/`, `/series/`, `/libraries/`, `/rulesets/`, each with `<id>` | `LibraryPage` | `library.js` | Projects, one series and its revisions (agni issue 2442), and the kept libraries and rule sets (agni issues 1697, 2451) |
| `/lexicons/`, `/bomMappings/`, `/partLists/`, `/symbolPacks/`, `/modules/`, each with `<id>` | `LibraryPage` | `library.js` | The kinds a read config and a check config name, each edited through its draft (agni issues 2677, 2683) |

`/designs/<id>/view` redirects to the viewer on the design's current entry. It adds `design=` and
keeps `ruleset=`, and the viewer reads the design by name under its libraries and rule sets (agni
issues 1697, 1753, 2451). A longer `/designs/...` path and any `/files/...` path are old links, and
both redirect to `/mounts/...`.

<details>
<summary>What the library pages hold</summary>

- The designs list groups designs by series and marks each series' latest. It filters by text and
  by where a design is kept, and a form makes a design from a dropped folder. Each row has a View
  button and a Details button (agni issue 2568).
- One design's page leads with a revision picker over its series and Open in viewer. It holds its
  artifacts, each replaced or deleted there, an Add files control, its title and series, a diff with
  another design, and its reports as tabs with "Validate against..." (agni issue 1697). Each report
  tab links to `/designs/<id>/view`, and so does each finding, naming its verdict.
- The server groups a dropped folder into artifacts and keeps its `design.yaml` intent
  (`ImportDesignFiles`).
- The projects list has a form that makes a project. One project's page shows its series and its
  default packs in order. Each series row opens its latest revision and folds the earlier ones, each
  with its own button (agni issue 2568).
- The libraries and rule sets pages keep one from a dropped project folder or link one from a
  mount. One entry's page shows what it holds, and syncs, unlinks, replaces or deletes it. The server
  reads the folder's `project.yaml` and asks only for the files that kind names
  (`ImportLibraryFiles`, `ImportRuleSetFiles`). One set of panels shows both kinds.
- Each kind a read config or a check config names has a page per record on `packpage.tsx`'s frame:
  a menu of sections, a draft bar that tries, commits or discards, and a Draft section with Undo.
  Every New and Edit opens a modal that writes into the draft. The symbol pack and module list
  pages make one through a New modal, with the id under More (agni issue 2683).


</details>

`/mounts/` holds three pages behind one pattern. A `ServeMux` `{path...}` wildcard must be the last
segment, so the router splits on a trailing `/view` or `/load`. The viewer decides between opening
and loading in `web/src/admit.ts` (agni issue 2080).

{{ includeFile "figures/web-app-admit.svg" }}

- On the browser engine the page starts its workers before it asks for the listing, so they load
  during that wait (agni issue 2088).
- A redirect to `/load` keeps the query whole, so every link into the viewer still reaches its design.

### The datasheet workbench

`agnids` serves the workbench, not `agni serve` (agni issue 744). It is `DatasheetsPage`, built from
`datasheet/web` with its own bundle `datasheets.js`. The body's `data-ds-view` names the hole the
page shows.

| URL | Opens |
|---|---|
| `/datasheets/` | The landing page, which asks which part (agni issue 2578). It searches pushed datasheets, the corpus listing, published specs and browser drafts, lists parts the boards need through a `NeedsCall` port, and makes a datasheet from a PDF's hash and page count (`CreateDatasheet`) |
| `/datasheets/mounts/<mount>/<path>` | The workbench on one document |
| `/datasheets/resolve/<mpn>/<symbol>` | The document the corpus listing names for the part, with Candidates proposing that symbol's value (agni issue 261) |
| `/datasheets/<sha256>` | A pushed datasheet's pages, gaps, regions, PDF and citing facts. HTML when `Accept` names `text/html`, JSON otherwise or for `?format=json` |

The workbench shares only the plain TS modules in `web-shared/` with `web/`: URIs, recents, pan and
zoom maths, the workbench URL format and the pruned-mount note. The landing page links the workbench
only when `agni serve --workbench-url` names it.

### Rules for pages

**A new page takes SIX edits**, and three of them fail quietly.

1. The template, `web/templates/X.html`. It must define BOTH its `Body` block and
   `{{ define "X" }}{{ template "BasePage" . }}{{ end }}`, or the render errors with
   `"X" is undefined`. The script tag goes in an `AppScript` block, not loose in `Body`.
2. Its entry point, `web/src/x.ts`.
3. The bundle in `web/build.mjs`.
4. That bundle's line in `web/.gitignore`, or the build artifact goes into a commit.
5. The route in `cmd/agni/webpage.go`'s `registerPages`.
6. A boot test.

**Every page has a composition root, so every page gets a boot test.** A boot test boots the real
entry point against the real template under jsdom. It fails when nothing mounts a hole or nothing
passes a client. C11's Verify names three of the four. `LandingPage` has only a template-id check in
`web/src/landingpanels.test.tsx`. [The client](#the-client) shows what the viewer's boot test asserts.

- Both trees use one listing API. Each declares what it opens (`web-shared/src/treeprune.ts`), hides
  rows of other kinds, and shows how many mounts the server pruned for it. A mount of PDFs is
  invisible to the viewer and is the whole sidebar on the workbench.
- Recents are per-browser state (`web-shared/src/recents.ts`, localStorage), written where a design or
  datasheet is opened, not previewed. The server has no user identity to key a list to, and the
  project and design resources are read-only on purpose
  ([C23](https://github.com/panyam/agni/blob/main/CONSTRAINTS.md)). The landing page's other list
  comes from `project.yaml` and `design.yaml`, and every visitor shares it.

## The mount model

`agni serve --mount name=path` adds a mount, and the flag repeats. Designs enter only through mounts.
Each mount exposes one folder under a stable name.

- Every file-addressing request is a mount name and a mount-relative path. The server resolves it
  inside the mount and rejects a path that escapes.
- The browser never sees or sends an absolute filesystem path.
- File I/O happens only at this edge. The loader opens files and hands readers an `io.Reader`. For a
  KiCad hierarchy or xschem and gEDA symbol resolution the loader hands over openers, and the reader
  never constructs one.

## The render contract

One geometry source feeds three render surfaces per sheet.

{{ includeFile "figures/render-surfaces.svg" }}

- **PACKED** is one static integer vertex buffer, uploaded once. Primitive records are keyed by
  {{ explainable "reference-designator" }}, net and pin, so selection and highlighting are index
  joins. Text draws in a DOM overlay, since GL draws no glyphs.
- **SVG** is the verification backend and the default mode, with full text fidelity.
- **NATIVE** is the format's own tool as a golden reference, per format and opt-in.

The highlight layer is separate from the base render. A highlight spec names components, nets and
pins, with a style and a shape per entity: outline, bounding rectangle or bounding circle. It
projects to whichever backend is showing.

{{ includeFile "figures/web-app-highlight.svg" }}

Each twinned pair has one fixture that the Go test and the TypeScript test both read, so a
divergence fails on both sides.

- **A bounding shape** draws a translucent fill under a same-colour stroke, so copper under a part
  still shows (agni issue 1536). The Highlight menu's width control scales the stroke.
- **A board net** repaints its own copper, since a path as wide as a track disappears into it (agni
  issue 1543). Tracks keep their width, pads and vias fill over their lands, and a pour takes the
  highlight colour over its wash. WebGL recolours the net's primitives (`boardNetDraws`), and SVG
  draws the same from the board geometry. A net on a schematic keeps its path marker.
<details>
<summary>How a frame is sized</summary>

The stroke is opaque at the default fill, and a fainter fill makes it fainter in proportion. A
part's least pad and the stroke are fractions of the drawing's smaller span. A two-pad footprint
frames at about twice its own span, and a large part keeps a 10% pad. A picked pin keeps a pad a few
pixels wide, so its frame does not cover the pins beside it. A board net's opacity is
`min(1, alpha / 0.4)`, so the default reads opaque and a fainter alpha fades it.

</details>

- **After a check run** the drawing shows nothing until a finding is focused (agni issue 356).
  Highlight › Show every finding turns on the run-wide field, kept in `localStorage`. A focus then
  stacks over the field as muted context. Every path that paints the field reads it through `field()`.

Some EDIF exports caption a part with its library cell, not its part number (agni issue 2581). U1
reads `40012345` on the sheet, and its MPN `TLV70033DDCR` is a hidden property.

1. The reader draws the caption as a `Cell` field. The packer marks its label as kind `cell` with
   the part in `ref_des`. SVG wraps it in a `data-caption-ref` group (`core/render/svg.go`).
2. The viewer looks up the MPN in the inventory Properties reads. One `CaptionState` holds the
   lookup and the mode. Every drawing subscribes, the canvas and each sheet view, in WebGL and SVG
   (agni issue 2584).
3. A caption that differs from the MPN, ignoring case and spaces, gets an amber ≠ naming the MPN on
   hover. Highlight › Caption parts by MPN draws the MPN instead, and changes only the drawing.

## The client

- **The presenter is a humble object.** It owns the semantic loop: open a file, get its sheets,
  render, run checks, apply highlights. It pushes snapshots into one typed sink of view interfaces.
  It never touches the DOM or a UI framework, so it tests with plain mocks.
- **The UI is islands.** Leaf components render pushed state and emit intents. Panels live in a
  docking shell. A saved layout records the panel registry at save time, so a new panel appears
  without a migration.
- **The review panel counts its own tally.** A run's document carries per-item outcomes, not a
  tally. The browser applies the rules of `review.Report.Tally()`, and a Go test and a TypeScript
  test both read `core/review/testdata/tally_twin.json`. The two must agree on `covered`, or a client
  reports a checklist as answered when nobody answered it.
- **URLs are deep-linkable.** The viewer's path is `/mounts/<mount>/<path>/view`, with query
  parameters for the sheet, render mode, layout and symbol paths. The presenter reports location
  changes, and the composition root writes them into the browser URL.
- **The diff view** has side-by-side synced panes, a changes panel with click-to-locate, and an
  overlay mode behind an alignment check. {{ explainable "netlist" "Netlist" }}-only formats refuse
  the overlay, because auto-layout positions shift between revisions.

**The composition root is tested.** `main.ts` resolves each island hole, builds each client and
assembles the presenter. `web/src/composition.test.ts` boots it.

{{ includeFile "figures/web-app-boot-test.svg" }}

It asserts wiring only, because jsdom does not render. Flows that need a real browser run under
`make browser-test` (agni issue 323).

<details>
<summary>Why the composition root has its own test</summary>

Every other web test constructs its subject with collaborators supplied, and nothing constructed
`main.ts`. Twice a feature shipped green in CI and inert in the browser, once because a client was
never passed and once because a view was never wired. While `composition.test.ts` was the only boot
test, the browse page went untested for months and the workbench shipped a deep link that recorded
nothing.

</details>

**Every viewport navigates from one definition.** `web-shared/src/panzoom.ts` holds the wheel curve
and the cursor-anchored zoom. The WebGL canvas, the SVG render and the datasheet workbench all take
it from there. The wheel zooms toward the cursor and a drag pans.

- The curve is exponential, so an overshoot and an equal correction return to the same place at
  any zoom.
- The workbench gives up the PDF-reader convention (wheel scrolls, ctrl+wheel zooms) to match the
  schematic viewers. Reversing that means editing `panzoom.ts`'s callers, not three viewers.

## Where the presenter runs

The shipped viewer runs an in-process TypeScript presenter that speaks Connect to the server.
Browsing, diffing, hovering and selecting are low-frequency semantic events, and they tolerate a
network hop. Pan, zoom and hit-testing are view-local and never cross the wire.

<details>
<summary>Why the presenter can move later</summary>

The wire contract does not assume where the presenter runs. An offline viewer could swap in a
WebAssembly Go presenter that reuses the diff and IR logic. The contract carries meaning, not
pixels. Static geometry goes to the GPU once, and only a small dynamic overlay crosses per frame.
The [stack](../stack/) page has the full argument.

</details>

## Serving pieces worth knowing

Per-reader settings live in the browser, never on the server.

| Setting | Kept in | Notes |
|---|---|---|
| Recents | localStorage | Written on open, not on preview |
| Light or dark theme | browser storage `theme`, through tsappkit's `ThemeManager` | `BasePage.html` sets `<html data-theme>` before paint (agni issue 2179) |
| Show every finding, Caption parts by MPN | localStorage | Drawing only |
| Hidden board layers | browser storage, per design | Each sheet view keeps its own hidden set (agni issue 1401) |

- **The web bundle is a build artifact**, not committed. The full test target builds it and asserts
  exactly one framework core. A stale bundle is the classic "my change does nothing" failure.
- **`--theme` sets the render palette on the server** for both renderers. The packed payload carries
  the group colours, so WebGL and SVG match.
- **Dark mode is drawn in the browser.** Page colours are CSS variables with light and dark values
  in `BasePage.html`, and `themevars.test.ts` keeps raw colours out of page CSS. The server renders
  DefaultStyle. The browser maps it to DarkStyle by the pairs in
  `core/render/testdata/darkpalette.json` (`web/src/darkpalette.ts`). SVG takes style rules and WebGL
  maps its packed colours. A reader's own layer colour wins over both. The pairs assume the default
  palette, so `--theme dark` on the server draws dark for every reader.
- **Board layer visibility is client-side** in both renderers, never a render parameter (agni 1351).
  `GetSheet` lists a board's layers as `BoardLayerRow`s. Each row names its SVG elements
  (`svg_selector`) and packed groups (`groups`). The viewer hides a row with one CSS rule or a
  draw-loop skip and knows nothing else about board drawing.
- **Any panel but the canvas can pop out** into its own window (agni issue 2175). tsappkit-dock moves
  the view's elements into a window at `static/popout.html`. Both windows run the page's one script,
  so a selection follows with no messaging.
  - A drag's move and release listeners go on the drawing's window (`ownerDocument.defaultView`),
    never on the page's `window`.
  - A style element the viewer rewrites comes from `liveStyle()` or carries `data-live-style`, so
    `web/src/popouts.ts` mirrors it into each window.
  - A WebGL view redraws on a fresh canvas when it changes window, since its context dies with its
    window.
  - `KeyboardShortcutManager` listens on each window's document (agni issue 2243), so L, M and N act
    on a popped-out board under the pointer.
- **The Sheets panel replaces a stored design's files** when the page reads a design by name (agni
  issue 2219). It shares `Slot` and `FilePicker` with the designs page through
  `web/src/designslots.tsx`, which imports nothing of that page, so `app.js` does not carry
  `library.js`. An upload reopens the page through `/designs/<id>/view`. Any other page keeps the
  "Use a board…" strip, which attaches a board through `?board=` (agni issue 1367).
