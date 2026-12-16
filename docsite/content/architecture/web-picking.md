---
title: "Picking and querying"
description: "How a reader names an entity in the viewer, walks from one answer to the next, searches by name, and sees what is already known about a selection."
---

A reader names an entity in the viewer in three ways. They click the drawing, click a cell in a
query result, or search for a name. All three produce the same `Selection` value. A click selects,
and the Properties panel describes the selection. Asking a question is a separate act, and it leaves
an editable datalog query in the box. [Web app and presenter](../web-app/) has the render and
highlight contracts underneath.

{{ includeFile "figures/web-picking-three-paths.svg" }}

## Picking from the drawing

**Each renderer owns its own selection data.** The SVG backend keys every element it draws with
`data-kind`, `data-ref`, `data-pin`, `data-net`, `data-net-id` and `data-bus`. The WebGL backend
packs a `PrimitiveKey` for each primitive. Neither reads the other's keys, so either renderer can be
retired alone, and a keyed SVG describes itself wherever it is embedded. The two share the
`Selection` contract and one priority order.

{{ includeFile "figures/web-picking-probes.svg" }}

- `bestOf` ranks pin, component, {{ explainable "bus" }}, net. Topmost-wins would make a pin
  unclickable. `PROBES` in `web/src/selection.ts` holds the nine probe offsets.
- A press and release count as a click only if the cursor moved less than a few pixels. Otherwise a
  pan that ends over a wire would select it.
- Two pick aids are opt-in through `render.WithPickTargets`, and only the served viewer asks for
  them. A pin has no drawn element in a faithful render, so it gets an invisible 6 px circle. A wire
  is a 0.8 px stroke, and a probe at its midpoint, rounded to whole pixels, hit the page rect. So a
  wire gets an invisible 7 px companion with `pointer-events="stroke"`. A render for a file or a
  report carries neither aid.
- Entity keys are design data, so `svg.AEsc` escapes them. The viewer mounts the document with
  `innerHTML`.

### Picking the board

The board view picks with the same `Selection` and the same priority (agni issue 1324). Under
`render.WithPickTargets`, `BoardSVG` keys each element as the schematic does.

{{ includeFile "figures/web-picking-board-stack.svg" }}

- A pad is a pin of its footprint, keyed by ref-des and pad number, the pair `HighlightBoardSVG`
  matches. A pad with no number, such as a mechanical hole, keys as its footprint. A via's drill hole
  carries the key too, since it draws over the ring.
- A pour is copper drawn with its layer (#1357), so an Allegro ground plane lies over every body on
  its side. `pickAt` looks under it, and a click between a part's pads on Clay R6 picks the part
  rather than GND (agni issue 1382).
- On Jetson, C123's designator covers C133's pads. While board text was keyed, a click on C133's pad
  picked C123 (agni issue 1347). The schematic leaves its labels unkeyed for the same reason.
- **A net's tracks share one keyed group per layer.** A key on each line grew Jetson's board SVG from
  8.3 MB to 12.1 MB, and one key per group grows it to 9.5 MB. `selectionFromElement` walks up from
  the hit to the nearest keyed element and stops at the drawing's `<svg>`.
- The Sheets panel's Board entry lists the board's layers (agni 1351). Hiding a row writes a
  `display: none` rule for its `svg_selector`.

**A finding's highlight names its net by id alone, so every drawing carries the design's net id.**
A board file and an EDIF `.eds` export name their nets and carry no id. The service gives each named
net the id of the design's one net of that name.

{{ includeFile "figures/web-picking-net-ids.svg" }}

- `PackBoard` writes the id on the net's keys, and `BoardSVG` writes `data-net-id`. A pick on a track
  then names `{net, netId}`, as a pick on the wire does.
- `withWireNetIDs` lives in `service/netnames.go`. The pins for the shared-name rule come from the
  sheet's placements, placed as the renderers place them.
- The WebGL canvas matches a highlight against packed keys. `resolveHighlights` joins a wire with no
  id through `HighlightSpec.netIdNames`. `HighlightSheet` adds a name there only when a wire of that
  name on the sheet kept no id, and then every wire of the name lights.
- **A ref-des placed twice on one sheet lights as two parts** (agni issue 1477). `PackSheet` stamps
  each symbol, pin and DNP primitive with its placement's 1-based index (`PrimitiveKey.placement`).
  `resolveHighlights` keys a component or pin by ref-des and placement. The part is still one subject
  in `data-lit`.

A via at fit zoom is a few pixels across, and a mouse event carries whole pixels. The reader zooms in
to pick one, and `web/browser/board-pick.spec.ts` searches whole-pixel points for that reason. A pick
on the board moves a sheet view to the sheet that draws the part, and a pick on the schematic moves a
board view to the footprint (agni issue 1326). Each view chooses its sheet from `LocateSubjects`.

### Picking the WebGL canvas

The canvas has no elements for the browser to hit test, so `web/src/canvaspick.ts` does that work
(agni issue 1332). It reads the packed sheet's `PrimitiveKey`s and answers with the same `Selection`
and the same `bestOf`, through the same `onPick` the SVG view calls.

{{ includeFile "figures/web-picking-webgl-index.svg" }}

- **Each target reaches as far as its SVG element does.** A schematic pin reaches the 6 px circle, a
  wire the 7 px companion, and a symbol outline its 0.8 px stroke. These are document pixels, and the
  constants mirror `core/render/svg.go`. Board copper reaches only its own shape. A disc of the probe
  radius would find a small pad between two probes that SVG misses.
- Measure's snap calls `PickIndex.pinAt`, which finds the pin `pick` would find and never tests a
  pour.
- `PackBoard` packs `footprintBody`'s rect into `groupBoardPickFront` or `groupBoardPickBack`. The
  F.Cu and B.Cu rows name them, as `.picks-front` does in SVG. A guess from the pads missed SVG's
  area by a pixel on Jetson's SOT-23s.
- The picker fills every keyed loop on a board, so a zone picks anywhere inside it, as SVG's faint
  filled polygon does.
- The silkscreen and fab outlines pass a click through. On a board, a key with a ref-des and no pin
  names a part only on a pick area or a pad with no number.
- **Of two targets of one kind under a probe, the topmost wins.** `PackBoard` packs in `BoardSVG`'s
  paint order. Zones go first, then each copper layer from the back with its pours under its tracks
  and pads, then the through copper, the edge and the artwork.
- The canvas passes its hidden groups, and the picker skips them.
- **A glyph that names a net picks the net** (agni issue 764). `PackSheet` keys a ground or rail
  symbol by its `net_anchor`. A highlight naming the net tints the glyph in WebGL, and SVG lights
  only the wires.

`web/browser/webgl-walk.spec.ts` clicks a footprint, a pad, a track and a schematic pin in both views
and holds them to one answer. It realigns the views after zooming, since a wheel event carries whole
pixels, and clicks a footprint point a pixel clear of the pads.

### Selecting is not asking

A click selects the entity under it, and the Properties panel describes it (agni issue 902). Asking
is one of the panel's Ask rows. The server words and writes each row's question (`EntityQuery.label`,
several per kind), and each row opens a query tab of its own. A stray click never overwrites what the
reader typed.

{{ includeFile "figures/web-picking-selection-levels.svg" }}

Every reference in the panel, such as a pin's net, moves the selection. `SvgView.onPickEmpty` handles
the click on empty paper.

**A subject clicked in a panel opens a sheet that draws it, and the canvas zooms to it** (agni issue
1539). Query cells, Tables cells, findings and verdicts take one path.

1. The sheet comes from the click's badge when it has one.
2. Otherwise `chooseSheet` keeps the sheet on screen if it draws the subject, and opens the first
   sheet that does if not.
3. The subject is lit and selected, so a board view beside the canvas follows.
4. `SheetSurface.reveal` frames only what the locate lit (`locatedFocus()`), so a field of findings
   does not widen the frame.

A verdict lights its whole proof and selects its first subject. A Tables row with a pin subject marks
its ref cell `pin`. A verdicts row finds its verdict by its `verdict_id` cell.

**Properties lists the sheets that draw the selection** from `DesignViewService.LocateSubjects`
(agni issue 1325). A check run's findings read the same index, so a subject locates where its
finding badges.

- A pin answers the sheets that draw its unit, so U1's pin 5 answers U1B's sheet.
- The board sheet joins only when the request asks, by ref-des and net name, since an EDIF schematic
  and an ODB++ job share no net id. The viewer asks while the board is on screen (agni issue 943). A
  check run that read the board badges its findings with it too (#142's WS7-034).
- A bus lists its members, read from `InputDiagnostics.unmodeled_buses`. The `bus` relation records
  only the construct the reader saw.
- A KiCad group bus sits apart in `InputDiagnostics.group_buses`, so bus-not-modeled does not judge
  it (agni issue 939). Each member lists as the net that carries it, so
  `/USB Debug, PD/UART3_DEBUG.TX` lists as `/SoM_IO/UART3_DEBUG.TX`. A member no net carries keeps its
  name, and Properties says no net has it (agni issue 1435).

**A selected net, part or pin is checked on its own** (agni issue 897). Properties calls
`CheckDesign` with the ticked rules and `subjects` naming the selection. It lists each result that
fails or could not decide, with a count of every outcome below. It names each skipped rule with the
engine's reason, so a whole-design rule such as `symbol-unresolved` reads as not asked.

- The viewer keeps the answer in `Document.scoped`, apart from the Checks panel's run, because a
  rule's answer for one net is not its answer for the board.
- It drops the answer when the selection or the rules change.
- A scope covers no bus, so a selected bus keeps the run's findings.

<details>
<summary>What a scoped check costs on Jetson</summary>

The design is read before the viewer opens (agni issue 1072). On Jetson in the browser the first
selection then costs about 1.6 s, which goes to the restore and the model build, as it does on a
first Run checks. Each later selection costs about 300 ms.

</details>

**The panel reads the design once per open** (`PropertiesPresenter`, `INVENTORY_PATHS`). It asks
`GetDesign` for the netlist IR under a field mask, about 1.8 MB of JSON on the largest seed. The
server cannot filter a component's nets by component, so a per-click read would fetch every net
anyway. A sheet's contents come off its rendered keys (`drawnOnSheet`).

**The datasheet section keeps four outcomes apart**, because an unasked question must not look like
an absent answer. They are no corpus, no MPN, no spec for this MPN, and a spec.
`GetComponentParamsResponse.corpus_connected` tells the first from the third.

### Selecting an area

**A Shift-drag selects every part, pin and wire lying wholly inside a rectangle on the sheet on
screen, and a Shift-click adds or removes one entity** (agni issue 904). A plain drag still pans.

{{ includeFile "figures/web-picking-area.svg" }}

- The SVG view forms the set from the document's keys and client rectangles (`membersIn` in
  `web/src/area.ts`), and asks the server nothing.
- A part drawn as several shapes is inside only when every shape is. A symbol with no ref-des is
  never a member. A wire is identified by its net.
- The canvas forms the same set with `PickIndex.membersIn` (agni issue 1333). It tests each keyed
  primitive's bounds, without the stroke, against the drag's world rectangle. A schematic pin reaches
  as far as SVG's pick circle, and a hidden group lies nowhere.
- Properties reads what the sheet on screen draws from the renderer that drew it, `drawnOnSheet` or
  `drawnOnPacked`. The hidden SVG host keeps its last sheet, so the page tracks which renderer drew.

**An area is a `Selection` of kind `area`.** It carries its parts (`refs`), its loose pins (`pins`),
the nets with a wire inside it (`wires`) and every net it touches (`nets`). It goes wherever a
selection goes.

**A net is classified, never contained.** Internal means every pin is in the area through a member
part or pin. Any other net it touches is on the boundary, the block's interface.

**An area's Ask rows bind the whole set at once.** `?ref` binds to its parts and `?net` to its nets,
so an aggregate reduces across the area. The questions live in `core/query/entity.go` under kind
`area`. Two engine behaviours shaped them.

1. A variable bound to a single value is substituted as a constant, so a question never aggregates
   a bound variable. The class question counts a `?part` filtered to `?ref`.
2. A question projects a bound variable only for a set.

On a drawing agni laid out itself, nearness says nothing about the design, and Properties says so.

### Walking from an answer to the next question

{{ includeFile "figures/web-picking-walk.svg" }}

The server types each answer column with an entity kind (`RunQueryResponse.column_kinds`, from the
relation catalog's arg labels). The preset's text is the same for every pick, and `entityBindings`
fills each variable `EntityQuery.binds` names (agni issue 793). The list is explicit because one
preset's input is another's output. The pin preset answers `?net`, and the net preset asks about
one. The question's wording comes from the server, so no client copy drifts from its list.

### Each question is a tab

The query panel hosts any number of tabs (`querytabs.ts`). Each keeps its own query, bindings and
answer. The panel owns the strip, not dockview, so a saved dock layout holds no tabs. The last tab
has no close button.

- The presenter answers a run in the tab that asked (`QueryView.setState(result, tab)`), even after
  the reader moves on. Save CSV saves the answer of its own tab.
- **The drawing follows the tab in front.** A tab relocates its last located cell when brought
  forward. A tab that located nothing releases the previous locate (`releaseFocus`).
- **A pin cell takes its other half from its row.** `QueryRow.cell_refs` carries the component per
  row, and `selectionFromCell(kind, cell, ref)` reads both.

<details>
<summary>Where the ref comes from, what counts as a pin column, and why a pin cannot be searched by name</summary>

`cell_refs` is a sibling of `cell_kinds` rather than the same mechanism. A pin column's KIND is
fixed, since every row of it is a pin; what varies per row is the REF. The ref may come from a
sibling column (`pin.net(?ref, ?pin, ?net)`), from a constant (`pin.net("U1", ?pin, ?net)`), or from
a variable left out of the projection, so it resolves against the row's bindings rather than against
the visible columns.

The pairing also decides what counts as a pin column, since a `pin` position is a DESIGN pin only
when the same atom also carries a `ref_des`. `param.pin(mpn, pin, name, function)` and
`param.pin_range` pair `pin` with an `mpn` instead, and theirs is a pin of a part TYPE off a
datasheet, with nothing on any canvas to highlight.

Downstream, a pin takes its sheets and its locate reason from its component's placements, so a pin
of a virtual `#PWR` symbol reports VIRTUAL_SYMBOL rather than a missing render. Asking either
question about the designator would be asking about a thing called `5`. A pin whose component does
not resolve is shown as plain text, since half a pin is not a less precise pin.

Searching for a pin by name is still not possible. `entity(name, kind)` deliberately does not
enumerate pins. A pin cannot be one `name` unless we invent a composite string, and nothing else in
the fact base joins against such a string. `component.pin(?ref, ?pin)` already enumerates pins for
anyone writing the query by hand.

</details>

**The table marks where the reader is standing.** `sameSelection` marks each cell that matches the
current selection. A sheet badge is marked when its sheet is on screen (`QueryView.setCurrentSheet`,
pushed from `showSheet` on every navigation). Both marks are derived, never remembered, because a
remembered mark goes wrong silently on the next pick.

- An entity answering in several rows marks all of them.
- A marked badge past the strip's three-chip cap makes the strip show more chips.

### Searching by name

Search is a mode on the query panel. A click says where to look and gets back what is there. A
search names a thing and gets back where it is. Both write datalog into the box.

"Find by name" binds the term into the served query (`ListRelationsResponse.search_query`, from
`query.Search()`), runs it, and returns to query mode with the term as a chip. The client binds
`?pattern` to the served `pattern` with `{term}` replaced (agni issue 793), so the `(?i)` lives on
the server once.

| Choice | Reason |
|---|---|
| ranges over `entity(?name, ?kind)` | every other relation ranges over an association, and misses a part with no connections |
| `str.match` with `(?i)` | case need not be guessed, and a reader can write `^U` |
| the client escapes the term (`searchPattern`, as `regexp.QuoteMeta`) | `VDD+` and `DATA[7:0]` are ordinary names |

**A search result's rows are not all the same shape.** One answer set holds a component, a net and a
bus, so `column_kinds` types the name column scalar. `QueryRow.cell_kinds` is the per-row override,
empty for every ordinary query. The client reads it through `cellKind(result, row, i)` for the click,
the sheet-badge lookup and the locate reason. A bus passes when it resolved to a sheet at all, and
`AnnotateSheets` applies the same rule to a bus finding.

### What is already known about a selection

A selection also answers what has been checked about it (agni issue 259). The selection bar carries
a findings count for the picked entity, and the results footer carries one for every entity the
query returned.

{{ includeFile "figures/web-picking-findings-partition.svg" }}

**It is a projection of one evaluation and never a scoped re-run.** Every `Finding` carries exactly
one `Subject`, so grouping by subject partitions the findings. `findingsFor(findings, selections)` in
`findings.ts` filters the list the client already holds. One `pushFindings` fans one `FindingsState`
to the checks panel and the query panel, so the two cannot disagree.

<details>
<summary>Why a scoped re-run was ruled out, and why the filter takes a set</summary>

The alternative fails in three ways at once. A scoped run resolves config independently and can
contradict the report beside it, and C25 exists to prevent that disagreement. It redoes net solving
and reach walks once per click. And it makes "the union of what I clicked equals the full pass" a
hope rather than a property.

`findingsFor` takes a SET rather than one subject, because a set is the primitive and one click is
its degenerate case. The results footer is the set case in the UI. It passes every locatable cell,
deduped by `sameSelection`. That dedupe also counts a finding once when it matches several of the
given subjects. `selectionFromFinding` is the third producer of a `Selection`, after a keyed element
and a result cell, so the canvas, the query table and the checks panel share one identity rule.

</details>

#### What a count means

**A count needs its state or it lies.** A zero has four meanings, and a reviewer acts on the
reassuring one. `checkedState` names which, and the panel prints the name.

| `checkedState` | A zero means |
|---|---|
| `no-rules` | no rule is selected |
| `not-run` | nobody has run the selected rules |
| `partial` | the ruleset is half-evaluated, and the count is a floor |
| `complete` | the ruleset ran clean |

`checkedState` also answers `running` and `loading` while a run or the catalog is in flight.

#### Inconclusive results

**An unresolved result is not a defect and not a pass.** `Finding.inconclusive` marks a result the
rule ran, had what it needed for, examined, and could not decide (agni issue 74). `tallySeverities`
counts it apart and leaves it out of the defect total and its severity bucket. Every surface shows it
the same way (agni issue 350).

| Surface | An inconclusive finding shows as |
|---|---|
| Checks panel row | a violet `?` in place of the severity dot, since red would state a conclusion the rule declined |
| Group badge | the defects, then the unresolved count, never one number over both |
| Sheet tile | the same two numbers, each drawn only above zero, and neither before a run (agni issue 1132) |
| Severity axis | a row under `unresolved`, sorted after every defect |

An inconclusive result is per subject. The needs-* outcomes are preconditions, decided around the
rule and always design-wide. So an entity view answers "what could not be decided here" without
inventing anything.

**A sheet tile counts a finding on every sheet its subject is drawn on** (agni issue 1144). A tile is
a way to a sheet, and the finding opens from any of them. The hover reads, for example,
`12 defects on this sheet, 3 drawn here alone and 9 also on other sheets` (`SheetTile.local`).

{{ includeFile "figures/web-picking-sheet-tiles.svg" }}

<details>
<summary>The other two ways to count a tile</summary>

Counting only the findings drawn on one sheet alone would answer "what do I fix on this page"
better. But a defect on a ground net would then count on no tile at all, which reads as a clean
design. So the tile keeps the number it had, and the hover carries the split. Rolling counts up to
parent sheets was the third option, and on Jetson a parent's total mostly repeated its children's.

</details>

**A sheet's id is unique within a design, and a repeated name is labelled by its path.**

- An EDIF export with many block cells often names every block's page `(rename &1 "1")`. The EDIF
  reader prefixes a repeated page id with its owning cell view, and a repeated name with the cell's
  name (`BlockA / 1`). A unique id and name keep the file's spelling (agni issue 1140).
- A KiCad sheet's id is already its path from the root. The dock shows that path where two sheets
  share a name (`Power/1`, `IO/1`), and nests sheets by `parent_id` through `sheetForest` (agni issue
  1141).
- `readers/kicad/testdata/hier_numeric_root.kicad_sch` is the public fixture. `make serve` mounts it
  at `/mounts/kicad/hier_numeric_root.kicad_sch/view` (agni issue 1143).

`severitySections` is the parity oracle for `GetCheckReport`, so it mirrors what that report emits.
A client that quietly disagreed would hide the drift the oracle exists to catch.

#### What a count leaves out

- **A gated rule reports nothing anywhere**, so a per-entity count leaves it out. The count states
  how many rules could not run, from the design-wide `FindingsState.skipped`, with the engine's
  reasons on hover. Those are the catalog's unavailable rules plus any selected rule a run skipped.
- **The count says what it is not.** A design-global rule has no subject and never appears beside an
  entity. The caveat sits beside every count, not in a hover.

#### Context entities

`crystal-load-caps` reads "crystal terminal net XOUT1 has no load capacitor" with the crystal as its
subject. A `Finding` carries one `Subject`, so the net in the sentence had no link.
`Finding.context` carries such entities as structured data, each with a `role` (agni issue 349). The
panel renders them as clickable chips after the message, apart from the subject column.

A context entity does not count as a finding about itself. Counting one finding under two entities
would break the partition in the figure above. Context makes a finding reachable from an entity
without making it about that entity.

### Table cells wrap, then scroll, and never bleed

The results table is fixed-layout, so the columns start equal and a dragged width sticks. Fixed
layout does not clip. On a 21-sheet design the sheet-badge strip on a {{ explainable "ground" }} net
painted 1927px past its own cell. A cell now has three behaviours in order.

1. `overflow-wrap: anywhere` breaks a long unbroken value. A 66-character net name in a 120px column
   wraps to four lines.
2. `overflow-x: auto` scrolls whatever still cannot wrap within its own column. A `td` honours it
   directly in Chromium, so no inner wrapper is needed.
3. Nothing paints across a neighbour.

`SheetBadges` in `web/src/sheetbadges.tsx` serves the query, findings and diff-changes panels. It
shows three badges and a `+N` chip that expands the strip.
