---
title: "Geometry sidecar and rendering"
description: "How schematic and board geometry are represented as a keyed sidecar and rendered in the browser at scale."
---

Diff, rules, and simulation work on connectivity, and they never need pixels. A web viewer does. So Agni keeps drawing geometry in a separate artifact, the geometry sidecar. Drawing geometry means symbol shapes, placements, wire routing and pin coordinates. The sidecar references the [core IR](../ingestion-and-ir/) by stable keys and joins to it at render time. This page covers how that geometry is represented and how it renders in the browser at 100k+ primitives per design.

## The problem

The constraint is volume, not frame rate. The reference design has roughly 121k figures and 149k points across 82 sheets. One proto message per point and one draw object per primitive would allocate hundreds of thousands of objects on both sides of the wire and again on the GPU.

## Three representations, kept distinct

The API, the wire format and the compute layout each match a different access pattern, so Agni keeps them as three types.

{{ includeFile "figures/geometry-three-tiers.svg" }}

### Tier 1, the logical contract (the public API)

Tier 1 is nested proto messages, sized in the thousands, such as `SymbolDef`, `SymbolPlacement{ref_des, transform}`, `PinPoint{port_ref, x, y}`, `WireGeometry{net, ...}` and `SheetGeometry`. Single reads, list reads, picking results and IR joins use this tier, and other tools consume it. Storage and packing details never leak into it. The proto is its single source of truth. Coordinates are int64, so the public API bakes in no unit assumption.

### Tier 2, the columnar transport (the storage and wire-optimized form)

A separate message, requested per sheet, carries the vertex streams as a `bytes` blob with a little-endian columnar layout. It is never mixed into tier 1, and it crosses to the GPU.

Coordinates in the blob are int32 and sheet-relative. The consumer sets this, not disk size.

- WebGL2 and GLSL ES 3.0 have no 64-bit vertex attribute and no `int64` or `double` in shaders, so a blob that feeds GPU buffers is 32-bit.
- int32 is exact to 2^31. float32 loses exactness at 2^24, below the coordinate range.
- Rebasing subtracts the sheet's minimum corner from every coordinate, so the sheet extent bounds every value and int32 is provably safe.
- Narrowing happens only here. Storing int64 in the blob would need a narrowing pass on load and would defeat the zero-copy envelope.

### Tier 3, the in-memory compute form (Go)

The reader builds this form, and a server-side spatial index or culler walks it. It is columnar and allocation-light (`struct { Xs, Ys []int32; ... }`), and it is a projection of the proto contract, not a second schema.

## Why not just use proto everywhere

protobuf-go generates `[]*Point` for a `repeated Point`. Bulk geometry would become about 149k heap objects with pointer chasing, and marshal and unmarshal would touch every varint. That shape suits a wire contract and is wrong for a renderer or a spatial index. The browser copies bulk data into a typed array at its boundary anyway. So proto is the boundary format and tier 3 is the compute format.

## Making wire serialization nearly free

Tier 2 is a `bytes` field holding a packed columnar buffer, so the hot path does no per-element mapping.

{{ includeFile "figures/geometry-and-rendering-packed-sheet.svg" }}

- In Go, the columnar arrays' backing store is the byte slice, and mapping to proto is a slice assignment.
- Proto encodes a `bytes` field as tag, length and one memcpy, not 149k varint encodes.
- The browser receives a `Uint8Array` and hands `Int32Array` or `Float32Array` views of it to GPU buffers with no copy.

Proto tooling cannot see inside the blob or evolve unknown fields in it. `layout_version` versions the layout instead. Unknown-field retention matters for the lossless IR and does not apply to this lossy-bounded render subset. The layout spec is authoritative, so the languages still cannot drift.

<details>
<summary>Why FlatBuffers and Cap'n Proto were considered and not adopted</summary>

| | `bytes` envelope in proto | FlatBuffers or Cap'n Proto |
|---|---|---|
| Zero-copy read of the vertex blob | yes, through typed-array views and a Go slice | yes |
| Structured random access inside the blob | no, and a flat vertex pool does not need it | yes |
| Schema toolchains in the system | one, shared with the IR | two, the IR and the geometry split |
| Saving | none | one memcpy of a few MB per sheet |

Tier 2 sits behind the contract, so a swap for the vertex blob alone is local if profiling ever shows the copy matters.

</details>

## Proto contract sketch

Tier 1 lives in the package `agni.v1.geom`, and diff, rules and simulation never import it. `protos/agni/v1/geom/geom.proto` is authoritative, and this sketch omits most fields.

```proto
message SchematicGeometry {           // the sidecar for one design
  string design_ref = 1;              // joins to ir.Design.name
  int64  unit_nm = 2;                 // nanometers per source unit (10 for this EDIF)
  repeated SymbolDef symbols = 3;     // symbol library, keyed by cell_ref
  repeated SheetGeometry sheets = 4;
  Provenance prov = 16;
}
message SymbolDef {                   // reusable graphic per part type
  string cell_ref = 1; string library_ref = 2;
  BBox bbox = 3;
  repeated Shape shapes = 4;
  repeated PinPoint pins = 5;         // connectLocation dots, symbol-local
  Provenance prov = 16;
}
message SymbolPlacement {             // a symbol dropped on a sheet
  string ref_des = 1;                 // joins to ir.ComponentInstance.ref_des
  string cell_ref = 2; string library_ref = 3;
  Transform transform = 4;
  Provenance prov = 16;               // source_id = EDIF instance &id (unique join key)
}
message WireGeometry { string net = 1; repeated Polyline polylines = 2; }  // small designs
message SheetGeometry {
  string id = 1; string name = 2; BBox size = 3;
  repeated SymbolPlacement placements = 4;
  repeated WireGeometry wires = 5;    // tier-1 form; tier-2 PackedSheet is the scale path
  repeated Label labels = 6;
}
message Point { int64 x = 1; int64 y = 2; }
message BBox  { Point min = 1; Point max = 2; }
// Format-neutral placement: origin + rotation + mirror + optional scale (not EDIF's
// fixed orientation codes), so other-format readers map onto it. EDIF's 8 codes and
// scaleX/Y map exactly (MXR90 = mirror_x + rotation 90, etc.).
message Transform { Point origin = 1; int32 rotation_deg = 2; bool mirror_x = 3; bool mirror_y = 4; double scale_x = 5; double scale_y = 6; }
message Shape { Kind kind = 1; repeated Point points = 2; int64 radius = 3; string figure_group = 4; }
message PinPoint { string port_ref = 1; Point loc = 2; string source_id = 3; }
message Polyline { repeated Point points = 1; }
message Label { string text = 1; Point origin = 2; int64 height = 3; string justify = 4; int32 rotation_deg = 5; }
```

The sidecar is a format-neutral geometry IR, not an EDIF dump. Shapes, points, polylines, placements, pins, labels and sheets are universal 2D schematic constructs, and the transform is a general rotation, mirror and scale. So EDIF, KiCad, xschem, gEDA and OrCAD readers all fill the same sidecar. Symbol graphics come from the source file, so the faithful view needs no external symbol library. Agni draws only the netlist-graph fallback and text glyphs itself.

Tier 2 is a separate message, requested per sheet.

```proto
message PackedSheet {
  string sheet_id = 1;
  int32  layout_version = 2;          // owned here; bump on layout change
  int64  origin_x = 3; int64 origin_y = 4;  // sheet min corner; blob coords are relative to this
  bytes  vertices = 5;                // int32 LE pairs, sheet-relative: [x0,y0,x1,y1,...]
  bytes  primitives = 6;              // fixed-width records: kind,group,stroke_um,first_vertex,count
  PackedKeys key_columns = 14;        // O(primitives): primitive index -> ref_des / net (for picking)
  PackedLabels label_columns = 15;    // O(labels): the text the overlay draws
}
```

Keys and labels travel as columns, a string table and fixed-width little-endian records (agni issue 1532). Jetson's board holds 37,320 keys and 5,732 labels, and as columns a browser decodes them in about 1 ms instead of 35 ms. The columns are about 13% larger on the wire (1.35 MB against 1.19 MB). Go reads them with `render.PackedKeys` and `render.PackedLabels`, and the page with `decodeKeys` and `decodeLabels` in `web/src/packed.ts`. Both decode one twin fixture, `core/render/testdata/packed_columns_twin.binpb`.

The reader always emits tier 1. Tier 2 is generated for per-sheet GPU upload from the same vertex data. Tier 1's `Point`, `Shape` and `Polyline` serve reads and small designs, never bulk transport.

## Reader plan

- A reader's geometry entry point returns `*geom.SchematicGeometry`. EDIF names it `ReadSchematic`, and the other readers name it `ReadSchematicGeometry`. It reuses the format's parser and does not touch the netlist extractor.
- It parses into tier 3, then maps to tier 1, and to tier 2 when a renderer needs it.
- Fidelity is lossy-bounded. It keeps shapes, pin points, placements with transforms, wire polylines, labels and sheets. It drops the connectivity graph, properties, the style palette, display metadata and back-annotation.
- The sidecar is heavy, about 62MB for the reference board, so only the server or the CLI produces it.
- Join keys are `ref_des` plus `source_id` (the instance id), the `net` name, and `port_ref`.

## Renderer plan

- **`SheetSVG(geometry, sheet)` is the verification backend.** It is pure Go, and it serves as the eyeball and golden instrument. WebGL2 is a second backend over the same render layer.
- **The browser renderer is WebGL2**, because a per-sprite scene graph does not scale to 100k+ vector primitives. Static geometry uploads once from the tier-2 blob, and only a small overlay for selection and hover changes per frame.
- **The viewer loads one sheet at a time**, a few thousand primitives.
- **Camera and picking are view-local.** Pan and zoom are an affine transform. Picking runs a view-local spatial index and emits semantic intents such as `ComponentSelected(refDes)` and `NetHovered(net)`. The presenter never sees pixels.
- **The renderer runs as TypeScript in the page.** A dragged canvas fires events at a high rate, and the presenter pattern keeps such surfaces in TS to avoid a per-event boundary cost. The server is authoritative for parsing, geometry and style, and the client only draws.
- **A fallback view** draws a {{ explainable "netlist" }}-graph diagram from the IR alone when geometry is absent. It synthesizes a `SchematicGeometry`, so the same two renderers draw it (see [Auto-layout node drawing](#auto-layout-node-drawing)).

## WebGL renderer as built

The WebGL path draws a schematic sheet as the SVG backend draws it, and its picks, highlights and area select match SVG's (agni issues 1330 to 1336).

The visual diff draws in WebGL too (agni issue 1335). The union view draws the old revision's removed parts as ghosts, moved by the difference between the two sheets' packed origins (`ghostOverlays` in `web/src/canvas.ts`). Each sheet is packed about its own origin, so the two sides mirror pan and zoom in the design's coordinates.

{{ includeFile "figures/geometry-and-rendering-text-overlay.svg" }}

- **Picking reads keys from the packed sheet.** `PackedSheet` carries each `PrimitiveKey{ref_des, net}` in its key columns, so a pick needs no second IR fetch.
- **Coordinates are Y-up end to end.** geom is Y-up and WebGL NDC is Y-up, so the camera matrix does not flip Y. The SVG backend flips once, because SVG pixel space is Y-down.
- **Text draws as an SVG overlay.** A GPU line pipeline draws no glyphs. Each packed label carries a world position, height, rotation, justify and colour, computed server-side with the SVG backend's transform math. Text metrics are browser-owned, so there is no glyph atlas. A sheet has one font until the IR carries a font per element.
- **Both renderers share one palette.** The server resolves colours and the font, and WebGL receives them on the wire, so the WebGL code holds no palette of its own. `agni serve --theme default|dark` recolours both backends from one style.

**Worksheet furniture is synthesized in the packer**, in world units, under a frame group. It covers the frame border, the zone-ruler ticks and the title-block box and dividers, and draws only when `sheet.Size` is set. `SchematicGeometry.worksheet` names the tool whose frame the sheet uses (agni issue 1389).

| Frame | Lines in from the page edge | Zones |
|---|---|---|
| KiCad, also the default for formats with no frame of their own | 10 mm and 12 mm, the ruler between them | 50 mm wide, numbered from 1 at the left |
| OrCAD, for Capture files and EDIF that Capture wrote | one line 2% in | 6, numbered from the right, 8 on D and E sheets |

One layout (`worksheetLayout`) feeds SheetSVG, the packed lines and the ruler text, and the frame extends the packed bounds so a fit shows the whole page. Both renderers size the title block, its text and its indent by one formula in SheetSVG pixels (`titleBlockPx`), and the packer converts them through the sheet's scale (agni issue 765).

### A frame draws in runs, not primitive by primitive

{{ includeFile "figures/geometry-and-rendering-draw-runs.svg" }}

A run is a set of primitives in one group, so they share a colour and can draw in any order (agni issue 1484). Runs keep their order, since one group may cover another. A primitive joins its group's latest run unless something drawn since overlaps it. `web/src/glbatch.ts` holds the two grid sizes, `OVERLAP_GRID` and `GRID`.

## The geometry proto is a render contract

`geom.SchematicGeometry` decouples **producers** from **renderers**, and no one format owns it.

- The producers are the faithful readers (EDIF's `ReadSchematic` for `.eds`, and `ReadSchematicGeometry` in the KiCad, xschem, gEDA and OrCAD readers) and the auto-layout path.
- The renderers are the SVG backend and the tier-2 packer that feeds WebGL.

{{ includeFile "figures/geometry-producers-renderers.svg" }}

A new source plugs into the contract and every renderer draws it, and a new renderer draws every source. When two producers feed one field, they have to agree on its convention (see `justify` below), and the shared contract shows a disagreement instead of hiding it.

## KiCad coordinate conventions

KiCad uses two coordinate frames, and conflating them is the trap.

{{ includeFile "figures/kicad-coordinate-frames.svg" }}

- **Library symbol graphics are Y-up**, like the geom contract. Map lib-local points straight through, mm to nm, with no Y flip.
- **The schematic sheet is Y-down.** Flip Y only for sheet-level coordinates, meaning placement origins, wires, labels and junctions.
- **Rotation is negated** (`geom = 360 − kicad`), because the Y reflection inverts rotation direction. Mirror axes and origin translation do not change. A reader that flips lib points too, or skips the negation, draws every rotated symbol mirrored or overlapped. An upside-down {{ explainable "ground" "GND" }} is the tell.
- Units convert from mm to nm (times 1e6, exact at KiCad's 0.0001mm grid), and `unit_nm = 1`.
- KiCad hides `#`-prefixed references such as `#PWR` and `#FLG`. They are not parts, so the reader leaves the placement's {{ explainable "reference-designator" "ref-des" }} empty and a power symbol carries its net in `net_anchor` (see [Symbols that name a net](#symbols-that-name-a-net)).

The cheap correctness signal is the pin-on-wire coincidence rate, the fraction of placed pin points that fall on wire ends. It cannot see rotation direction on a symmetric 2-pin part, whose pins just swap, so asymmetric bodies need an eyeball check too.

## OrCAD Capture coordinate conventions

Capture draws symbols and pages in one Y-down frame in hundredths of an inch, so `unit_nm` is 254000. The reader negates every Y, so a quarter turn reads anticlockwise in the contract with the same count.

A placement stores its symbol box's corner and a quarter-turn count, and Capture turns the symbol inside that box. So a turn moves the corner the transform starts from. For a connection point (x, y) in a symbol w wide and h tall, the placed point sits at this offset from the stored corner.

| Turns | Offset from the stored corner |
|---|---|
| 0 | (x, y) |
| 1 | (y, w−x) |
| 2 | (w−x, h−y) |
| 3 | (h−y, x) |

The page also stores every placed pin's position, so the file checks the transform. `TestEveryPlacedPinLandsWhereThePageStoresIt` puts each of Clay R6's 573 pins through `geomath.PlacePin` and needs each to land exactly where the page says. A mirror bit flips x to w−x before the turn, as the format notes describe. No public design checks it, because Clay R6 places nothing mirrored.

- A power symbol, port or off-page connector stores an anchor as well as a box. A supply's anchor sits above its box, so the reader places the symbol from the box corner, never the anchor. `TestEveryPowerSymbolAndPortConnectsAtAWireEnd` holds each one to a wire end or a pin.
- A title block stores its position from the page's bottom-right corner.
- Capture stores no junction dots. The reader draws one where three wire ends meet or a wire ends on another's span.
- The reader draws a cross on every pin the page flags not connected. Clay R6 flags eight.
- A block's pin names sit inside the block along their edge. A name on the top or bottom edge is written at 270, reading upward.
- The last two bytes of a part's cached record say whether its pins show names and numbers. Bit 0 shows the names and bit 2 hides the numbers, so a resistor shows neither.

## Render-fidelity fields

These fields make a reader-produced sheet render like the source tool.

| Field | What it carries |
|---|---|
| `SheetGeometry.shapes` | Free sheet graphics no symbol owns, such as junction dots, no-connect markers and notes. KiCad fills it from junctions, no-connects and graphics, and EDIF from comment graphics. |
| `Shape.fill`, `fill_color` | `UNSPECIFIED`, `OUTLINE`, `BACKGROUND` or `COLOR`. It is an enum because KiCad distinguishes fill types. The placement transform must carry it. |
| `justify` | One canonical form, `"<h> <v>"`, with h left, center or right and v top, middle or bottom. EDIF's `LOWERLEFT` maps to `"left bottom"`, and KiCad's tokens are already canonical. SVG applies it as `text-anchor` and `dominant-baseline`. |
| `SymbolPlacement.fields`, `PinPoint.name` | Instance text such as Reference and Value, as `Field{name, value, origin, justify, visible, ...}` on the placement. A consumer knows which text is which field, and sheet labels hold only free text. |

## Symbols that name a net

A ground glyph, a rail symbol or a hierarchy port is drawn like a part and is not one. It gives the net at its pin a name. `SymbolPlacement.net_anchor` carries that name, and a placement that sets it leaves `ref_des` empty. A ref-des there would join to no `ir.Component`. Each reader translates its format's spelling into this one neutral field (CONSTRAINTS C1).

| Reader | Anchored placements, and where the name comes from | Left unanchored |
|---|---|---|
| KiCad | a `#`-prefixed reference (`#PWR`), named by its `Value` field | `PWR_FLAG`, which asserts a net is driven and names nothing |
| xschem | a label symbol (`gnd`, `vdd`, `vss`, `lab_pin`, `lab_wire`, `ipin`, `opin`, `iopin`), named by its `lab` property | every other symbol |
| gEDA | a power symbol (`gnd`, `vcc`, `vdd`, `vss` and the `<rail>-plus-N` and `<rail>-minus-N` rails), named by the instance `net=`, else the symbol's own `net=`, else the conventional supply for the family (`GND`, `VCC`, `VDD`, `VSS`) | every other symbol |
| EDIF `.eds` | a placement with no designator whose cell name, or one of whose field values, is a net on the same sheet | a no-connect, a sheet port, and every placement that has a designator |
| OrCAD Capture `.DSN` | a power symbol, port or off-page connector, named by the net of the first wire that ends inside its stored box | one that touches no wire reaching a pin |

The anchor joins the netlist by name, as `WireGeometry.net` does. Each reader takes it from the same fact its netlist side uses, so the two cannot disagree.

- KiCad's netlist read turns the same `Value` into a rank-0 name anchor (see [KiCad connection-point semantics](../net-solving/#kicad-connection-point-semantics)).
- gEDA's geometry uses the same three-step fallback as `resolveAnchors` in the netlist read, and the two must change together.
- xschem's `read.go` anchors the `lab` name at the symbol origin.
- EDIF matches rather than using a table, because spellings vary within one export. `GND` glyphs are named by their cell, and `PWR` glyphs by a "Global Signal Name" field. A sheet port takes its name from its wire, so the reader leaves it anonymous.

The SVG backend keys an anchored placement's graphics as its net (`data-kind="net"` and `data-net`), so clicking a ground symbol selects its net. It emits no pin pick target for an anchor, since that target would carry an empty ref-des. The packer keys an anchored placement's primitives by `net` with no `ref_des`, so WebGL does the same (agni issue 764).

## Text stays readable and inside its box

Readers carry a source's text orientation and size as stored. The render layer makes the text legible, and both backends apply its rules.

{{ includeFile "figures/geometry-and-rendering-upright-text.svg" }}

- **Text is drawn upright**, as every EDA viewer draws it. A run whose normalized angle is past 90 turns a further 180, and its justify flips on both axes, so it keeps its anchor corner. A symbol placed at 180 and a net label at 180 both hit this. Vertical text at plus or minus 90 is left alone, so KiCad's vertical reading holds.
- **A caption is condensed to fit its box, never shrunk.** A caption that would overflow its symbol is condensed to the drawn body-box width through SVG `textLength` with `lengthAdjust="spacingAndGlyphs"`. The body box is the widest boxed rect, not the bounding box the pin stubs widen. The packed label carries the width budget, so the overlay condenses the same way.
- **Every size comes from the drawing.** A run with no source height falls back to the sheet's median text height (`defaultTextHeight`), shared by both backends. The legibility floor and the ceiling are fractions of the drawing, not pixel counts, because a bound says how much of a sheet one run may occupy.
- **A justify anchors the whole block, not its first line.** A multi-line run stacks upward from a bottom anchor, both ways from a centred one, and downward only from a top one. A tool that bottom-anchors its notes places the next note from that same bottom.

<details>
<summary>The measurements behind those two rules</summary>

A flat 40px ceiling failed in both directions. On a sparse auto-layout, where the drawing zooms until symbol bodies are ~444px tall, it pinned every net label to 9% of the body it labels where the layout asked for 33%, and on a dense faithful sheet it sat at 2.5% while a real title measured 2.2%, a hair from truncating it.

One export spaced a 3-line note and the note below it exactly two line pitches apart, which prints as a blank line. Growing the first downward put its last line 2.10px from the second note's anchor, where a blank line at that font is 21.4px.

</details>

`rsvg-convert` (librsvg) ignores `textLength` and `lengthAdjust`, so an offline PNG still shows a caption overflowing. Browsers honour both. Verify condensing in a real browser, not in an rsvg PNG or a golden.

### The font is a name, never a file

Schematic formats do not record a font. One EDIF export names 24,523 text heights and no font at all. A PDF of a design shows the PDF program's choice of face.

`Style.Font` is a CSS family list the viewer resolves, and the engine ships no font file. It leads with the face the authoring tools print in, then a **metric-compatible** substitute with the same advance widths. Family names are **single-quoted**. `core/svg`'s `Attr` writes its value verbatim inside double quotes, so a double-quoted family name emits invalid XML on the SVG root.

### A source text height may not be an em size

`Label.height` means **glyph height**, the height of a capital letter, as KiCad states it. A `font-size` is the em, so both renderers draw the em at the height divided by `geomath.CapHeightEm`, 0.716, the share of the em Arial's capitals fill (agni issues 1366 and 1389).

A format that spells size differently converts **in the reader**, because the spelling is a fact about the format.

| Format | The source states | The reader |
|---|---|---|
| KiCad | glyph height | keeps it |
| gEDA | a point size, an em | multiplies by `CapHeightEm` |
| OrCAD | a Windows font height, an em | multiplies by `CapHeightEm` |
| xschem | a scale tuned by eye, an em | multiplies by `CapHeightEm` |
| EDIF | `textHeight`, a line pitch | divides by the tool's line height, then multiplies by `CapHeightEm` |

EDIF's authoring tool stacks a component's field rows exactly `textHeight` apart. Over 2377 instances of one export, 3161 same-column row gaps were exactly 1.000x the row's `textHeight`. Read as a `font-size`, it leaves zero leading and the rows touch.

### A pin's number is a join key, not a caption

`PinPoint.port_ref` holds the **physical pin designator** and joins to `ir.Port.designator`. `core/render/pack.go` feeds it to `PrimitiveKey.pin`, so a finding can target one pin. A reader that puts a port name there draws the wrong text and breaks the join.

KiCad states the number on the pin. EDIF names the port in `portImplementation` and keeps the number on the cell interface's `(port X (designator "N"))`. EDIF may also state two text positions, the name on its own display and the number on a `keywordDisplay designator`, so `PinPoint` carries both `label_origin` and `number_origin`.

KiCad states neither position, so its reader applies KiCad's rule (agni 1344). The symbol's `(pin_names (offset N))` decides it.

| `offset` | Name | Number |
|---|---|---|
| above 0 | N past the pin's inner end, inside the body | above the middle of the pin line |
| 0 | above the middle of the pin line | below the middle of the pin line |

A vertical pin's text runs along the pin, so `text_rotation_deg` is 90. `orient-jetson-fet.kicad-text.txt` holds kicad-cli's placement of every pin run on two Jetson parts, and `TestPinTextSitsWhereKiCadDrawsIt` holds both within 0.1 mm.

**Pin text is placed by direction, never by adding angles.** A placement's `rotation_deg` is counter-clockwise, `drawText` takes a clockwise angle, and a mirror reverses a run. So `pinTextAt` in `core/render/pintext.go` carries the run's direction and its up vector through the placement transform. It turns the run to read left to right or bottom to top, and reflects a run back onto the side of the pin line the symbol drew it on. Both backends call it, so a number above its line is still above it on a part turned 180 or mirrored.

### A body fill draws under the lines

A KiCad shape's fill type comes from the file, and its colour from the theme. `background` means the theme's symbol-body colour, `Style.ShapeFill` here. KiCad paints body fills on a layer under the lines, so the reader puts a symbol's background-filled shapes first and keeps file order within each group. A filled-circle transistor body otherwise covers the channel drawn inside it. A two-point line encloses nothing, so the reader drops its fill.

### A KiCad label's text sits off its wire

KiCad writes a label at 180 or 270 already readable, and the file's justify is the justify of the run as read. So `(at x y 180)` with `(justify right)` ends at its anchor and runs left. The reader hands the renderer 0 or 90, never 180 or 270. A 180 would be turned upright a second time and run the label across its wire.

KiCad also moves a label's text away from its wire by a distance that depends on the label's kind.

| Label kind | Text moves | By |
|---|---|---|
| local | off the wire | text offset plus the pen, 0.27 heights |
| hierarchical, sheet pin | along its reading direction | one text width plus the offset, 1.15 heights |
| global | along its reading direction | 0.375 heights, plus 0.75 heights when the flag has an arrow at the wire end |

The reader puts the text position in `Label.origin` and the wire point in `Label.anchor`, so a consumer joining a label to its wire reads `anchor`. `orient-labels.kicad_sch` has every kind at every angle, and `TestLabelTextSitsWhereKiCadDrawsIt` holds each run to kicad-cli's export.

A global label draws inside a flag whose ends show the signal's direction (`Label.flag`). The renderer draws the outline from `anchor` in KiCad's shape and sizes it from its own text width, so the box fits the text a reader sees. `TestGlobalLabelFlagsStartWhereKiCadDrawsThem` holds each flag's wire end to kicad-cli's corners.

### A sheet pin's arrow sits inside its sheet

KiCad draws a sheet pin as its hierarchical label seen from the parent. Its arrow is the label's arrow turned a half turn, inside the sheet's box, with input and output swapped. The reader draws it as a sheet shape beside the pin's name, and keeps a dot only for a pin type KiCad draws no arrow for. `TestSheetPinArrowsMatchKiCad` holds ten pins on all four sides to kicad-cli's outlines.

### KiCad text markup draws, and the text stays as written

KiCad writes `~{RESET}` for an overbar, `V_{OUT}` for a subscript, `I^{2}C` for a superscript, and `{slash}` and its siblings for characters a name cannot hold. A net label's text is also the net's name, so the reader keeps the text as written and sets `SchematicGeometry.text_markup` to `kicad`. The renderer splits single-line text into runs (`markupRuns`). SVG writes them as `<tspan>`s, an overbar as `text-decoration="overline"` and a sub- or superscript at 70% off the baseline. The packer sends the runs in `PackedLabel.runs`, so the overlay does not parse markup. Multi-line text prints as written. Other formats leave `text_markup` empty, so a brace prints as a brace.

### A placed pin can pick its alternate name

A placed KiCad part picks a pin's alternate function with `(pin "G39" (alternate "CAN0_DIN"))`, and kicad-cli draws the picked name. The library name lives on the shared `SymbolDef`, so the reader puts the pick in `SymbolPlacement.pin_names`, keyed by pin number, and both backends draw it instead.

### A do-not-populate part is crossed out

`SymbolPlacement.dnp` marks a part the schematic draws and the board leaves unfitted, read from KiCad's `(dnp yes)`. Both backends draw KiCad's red cross over the part's body without its pin legs. The netlist keeps the same flag in the part's attributes, where `component.dnp` reads it.

## Board geometry sidecar

There are two geometries, one per physical medium, and both live in `agni.v1.geom` and share `Point`, `Polyline`, `BBox` and `Provenance`.

- `SchematicGeometry` covers symbol shapes, wire runs and labels.
- `BoardGeometry` covers component placement, pads, routed copper, {{ explainable "via" "vias" }}, zones, the layer stackup and the board outline.

The board sidecar follows the schematic's rules. It is a separate keyed artifact that diff, rules and simulation never import, and it joins the netlist at consumption time.

- Placements join by `ref_des`.
- A pad's `number` matches the connection's `pin_ref`, so `(ref_des, number)` joins a copper land to its netlist pin.
- Routed copper joins by net name through `NetCopper`, the board analogue of `WireGeometry`.
- The sidecar holds no schematic net id. A served board gets one per net at render time from the netlist, through `render.WithNetIDs` (agni issue 1440), so a highlight by net id joins a board as it joins a schematic.

KiCad, IPC-2581, ODB++, Allegro and Altium readers all produce it. Each format stores some things its own way, and the reader converts on the way in.

| Concern | KiCad | IPC-2581 | ODB++ | Allegro | Altium |
|---|---|---|---|---|---|
| Arc track | writes the mid point | by centre | by centre | by centre | by centre |
| Filled copper | zone outline only, KiCad refills | contours with cutouts | surfaces with holes | ETCH shapes with voids | `Regions6` and `Fills6` |
| Layer stack | `(setup (stackup ...))` | `<Stackup>` | matrix and attrlist | `readers/allegro/stackup.go` | `Board6` |
| Part height | measured from the 3D model | stated | stated | stated | stated |

A reader turns a centre-stored arc into a mid point with `geomath.CenterArc`.

### Board text and graphics

**Silkscreen and legend text travel in `BoardText`**. It carries each {{ explainable "footprint" }}'s ref-des and value and free text such as the title block. Text is universal across board formats, so it lives in the shared contract.

- Every `BoardText` is board-frame absolute. The reader composes a footprint's text offset through the placement transform with the pads' composer.
- The glyph angle is absolute too, since KiCad saves it as drawn. It folds under KiCad's default keep-upright, except for unlocked and free text, so a mirrored back-side title is still mirrored.
- Hidden source text is dropped. A field with no size is 1.27 mm, and one with no layer is a Reference on F.SilkS or a Value on F.Fab.
- A text's size is its glyph height, so both renderers draw the em at `height / CapHeightEm` (agni issue 1366).
- Each side's silkscreen, fab and courtyard layer takes its colour from KiCad's default theme. The light style darkens any colour under 1.5:1 to 2:1 in the same hue. Every reader uses KiCad's layer names, so other formats take the same colours.
- User text draws with `${REFERENCE}` and `${VALUE}` filled in. A footprint with a placeholder reference such as `REF**` is no part, and its artwork draws owned by no part.
- **A KiCad text runs as long as KiCad's stroke font runs** (`core/render/strokefont.go`). The reader marks it `font: kicad_stroke` with its pen width. The renderer holds each glyph's advance and bearings from kicad-cli, starts the run where KiCad's ink starts, and stretches Arial to the ink's length (`textLength` in SVG, `PackedLabel.width` in WebGL). Lines sit 1.61 heights apart, centred on the anchor.
- **Back-side text draws mirrored** about its anchor, as KiCad draws it (agni issues 1327 and 1368). BoardSVG mirrors it, and the packer sets `PackedLabel.mirror` for the overlay.

`hack/kicad_text_oracle.sh` records kicad-cli's strokes on the fixture board, gateway and Jetson. `TestBoardTextAgainstKiCad` and `TestBoardRunsAgainstKiCad` hold the reader and both ends of every run to it, within 0.1 mm.

**Silkscreen and fab graphics travel in `BoardGraphic`**, covering body outlines, courtyards, polarity marks and free graphics. `BoardOutline` carries the board edge. A graphic reuses `geom.Shape` with arcs as polylines, adds a stroke width and the source layer, and arrives composed to board coordinates.

### Every pad and window draws where KiCad puts it

A part turned the wrong way, a back part left unmirrored or a scale slip moves its pads, and no count notices. So the drawn board is held to kicad-cli's own numbers (agni issue 133).

{{ includeFile "figures/geometry-and-rendering-board-oracles.svg" }}

| Script | kicad-cli writes | Tests |
|---|---|---|
| `hack/kicad_dimension_oracle.sh` | IPC-D-356 pad centres and sides, GenCAD outline, to `<board>.kicaddim.tsv` | `TestBoardPadsSitWhereKiCadPutsThem` within 2 µm, `TestGlasgowPadsSitWhereKiCadPutsThem`, `TestIPC2581PadsSitWhereKiCadPutsThem` |
| `hack/kicad_mask_oracle.sh` | Gerber mask and paste windows, to `<board>.kicadmask.tsv` | `TestPadWindowsSitWhereKiCadPlotsThem` within 1 µm, `TestGlasgowPadWindowsSitWhereKiCadPlotsThem`, `TestGlasgowODBWindowsSitWhereKiCadPlotsThem`, `TestIPC2581WindowsSitWhereKiCadPlotsThem` |
| `hack/kicad_text_oracle.sh` | stroked text | `TestBoardTextAgainstKiCad`, `TestBoardRunsAgainstKiCad` |
| `hack/kicad_3d_oracle.sh` | GLB, and part centres per material colour | `TestBodiesAgreeWithKiCad3D`, `TestMeshesAgreeWithKiCad3D`, `TestMeshColoursSitWhereKiCadsDo` |

- `dimensions.kicad_pcb` turns one asymmetric part to 0, 90, 45 and 180 and puts it on the back at 30.
- IPC-D-356 measures from the auxiliary origin, so the script shifts both files by GenCAD's origin.
- KiCad's IPC-2581 export writes paste windows and unplated holes as package pins no copper land names. The reader reads such a hole as a hole with no number and any other such pin as no pad (agni issue 1679). Allegro omits a mechanical pin's land, so a `MECHANICAL` pin is kept as a pad.
- A Gerber region is a filled graphic, never a pad, so the mask oracle leaves regions out.

**Every mask and paste window draws where KiCad plots it** (agni issue 2226). The KiCad reader resolves margins from pad, footprint and board setup into `Pad.mask_margin` and `Pad.paste_margin`, and a 0 counts as unset. A pad with no copper goes in `ComponentPlacement.openings` at its own size. Windows draw on mask and paste rows that open hidden. A rect grown outward gets corners rounded by its margin, and a roundrect's radius grows with it.

ODB++ and IPC-2581 draw windows as flashes tied to a pin (agni issue 2231). `geomath.TakeWindow` turns a flash on the land's centre, in its shape and turn, into the pad's margin when the renderer would grow the land into it. Any other flash goes in `openings`. `Via.mask_layers` lists the sides a via is untented. KiCad states tenting on the board setup in three spellings across versions 8 to 10, with a per-via override.

**A reader can measure the board in the viewer** (agni issue 133). The packed board carries `units_per_mm`, and BoardSVG's root carries `data-mm-per-px`, `data-mm-x0` and `data-mm-y0`. BoardSVG writes pad geometry to a thousandth of a pixel, so a snap to a pad centre is good to the micrometre (`TestBoardSVGStatesItsMillimetres`).

### Layers, groups and colours

`render.PackBoard` projects a `BoardGeometry` into the schematic's `PackedSheet` envelope, adding board layer groups and a filled-triangle kind. Coordinates are nanometres (`unit_nm=1`) and Y-up, and the renderer composes source rotations with the Y flip.

| Row kind | Comes from | Opens |
|---|---|---|
| `copper` | a copper layer | shown |
| `silk`, `courtyard` | a `.SilkS` or `.CrtYd` layer | shown |
| `fab` | a `.Fab` layer | hidden |
| `mask`, `paste` | a `.Mask` or `.Paste` layer | hidden (agni issue 2226) |
| `assembly`, `drill-drawing`, `document` | a name `boardlayer.DocName` gives | hidden, listed last (agni issue 2079) |
| `graphic` | any other graphics layer, such as `Dwgs.User` | shown |

- Each copper layer, each copper layer's zones and each graphics layer packs into its own group, from 13 up. `render.BoardLayers` lists each hideable row's groups (agni 1351).
- The WebGL fit frames only the shown rows (agni issue 2093), and an unmoved view refits when a row is toggled (agni issue 2105). The SVG board leaves documentation drawings out of its frame.
- `InN.Cu` takes entry N of `Style.CopperInners`, whichever inner layers a board has (agni 1401). Both renderers and the row swatches read `copperColors`.
- A zone fills as a wash at `zoneWashOpacity`. The packer triangulates it into its own group, and `PackedSheet.group_alphas` sets the group's opacity, so overlapping zones darken in WebGL as in SVG (agni issue 1334).

`render.PackBoardLayers` packs one chunk per layer row (agni issue 2010). A primitive goes in its layer's chunk when that row hides its group, and in `(other)` otherwise. One numbering pass keeps each chunk's `runs` in `PackBoard`'s order. [Front-end rules](../../build/front-end-rules/#asking-for-a-board-one-layer-at-a-time) say how a client merges chunks.

A reader can recolour a layer, and the browser keeps the choice by row name with no server round trip (agni issue 2179, `web/src/layercolours.ts`). Each `BoardLayerRow` names its colour, SVG selector and packed groups. Both renderers recolour only what carries the row's colour, so a via's drill hole or a part's pick area keeps its own.

### Arcs, padstacks and lands

**An arc track is kept as an arc** (agni issue 1358). A `TrackSegment` that sets `mid` is the arc through `a`, `mid` and `b`. SVG draws it as a path. Every other consumer reads segments through `geomath.TrackPath`. It returns chords of at most `geomath.ArcStep` radians, so width and clearance rules measure the curve. `TestEveryTrackSegmentConsumerSeesArcs` fails on a consumer that skips `TrackPath`.

**A pad's shape can differ by layer** (agni issue 1356). `BoardGeometry.padstacks` lists each padstack's land per copper layer, and a `Pad` or `Via` names its entry.

{{ includeFile "figures/geometry-and-rendering-padstack.svg" }}

- Entries use the layers as placed, so a bottom part names its own entry (`C40D32@bottom`) and no consumer flips one.
- Allegro stores padstacks with thermal relief and antipad. IPC-2581 and ODB++ store lands per layer, and their readers gather them per pin. Thermal and antipad are provisional under C9.
- Each land draws in its layer's group. An antipad draws dashed on a plane layer whose zones lack the pad's net.

**A land can sit off its pin, and a custom land has an outline** (agni issue 1407). `PadShape.offset` and `PadShape.outline` are in the pad's frame, and the pad's angle is in the footprint's. `geomath.PlaceLand` composes them for SVG, the packer and the copper raster. KiCad and ODB++ write board angles, and their readers subtract the part's angle.

**A chamfered land carries `Chamfer`** (agni issue 2095), from KiCad's `(chamfer_ratio r)` or ODB++'s `rect<w>x<h>xc<cut>x<corners>`. ODB++ turns a symbol clockwise and then mirrors it, so its reader swaps a mirrored feature's corners. Both readers swap a back part's corners, since the placement mirrors them again. `geomath.ChamferOutline` draws the cut, and `TestChamferedPadsKeepTheirCorners` holds it to kicad-cli's Gerber.

Allegro wrote parasdr's board, IPC-2581 and ODB++X, so the three reads check each other pin by pin and track by track (`TestPinLandsAgreeAcrossParasdrsReads`, `TestParasdrsCopperAgreesAcrossItsReads`, agni issue 1383). `TestAllegroPadstacksMatchTheExtract` holds the BeagleBone AI's padstacks to Allegro's extract.

### Stackup, part heights and 3D models

**`BoardGeometry.stackup` carries the physical layer stack** (agni issue 1592). `Stackup.layers` runs top to bottom, and each `StackLayer` gives its kind, layer-table row, thickness, material, dielectric type, εr and loss tangent where the file states them. `Stackup.thickness` is the file's stated total.

- A value the file omits is unset, never 0, and a reader never computes a total.
- `core/stackup` compares the rows' sum with the stated total, and `agni stackup <design>` prints both.
- `BoardStackView` groups plated holes by the copper layers they join, so a blind via draws only between its layers (agni issues 1593 and 1603).

**`ComponentPlacement.height` carries a part's height** (agni issues 1352 and 1652). KiCad states none, so its reader measures the 3D model the footprint names.

- It opens each STEP through `formats.Loader` and measures it with `readers/step`, after the footprint's scale, turn and offset. A named `.step` also tries a `.gltf` or `.glb` beside it (`readers/gltf`).
- `--model-path` names KiCad's library folder, and `--model-var` resolves other variables (agni issue 1687).
- A model with no height goes in `BoardGeometry.unread_models`, and an unparsable stated height goes in `read_notes` (agni 1685). Either part draws at the typical height.

**The stack view draws each part's model** (agni issue 1652). Each placement records a `ModelInstance` with a mesh key and a transform. A STEP's mesh is the `.wrl` beside it (`readers/wrl`).

- `DesignViewService.GetBoardMeshes` reads meshes only when a viewer asks, so checks and the 2D board never read one.
- `core/mesh` fits meshes to the viewer's triangle budget, at most 20,000 a mesh (`service.MeshTrianglesEach`). Large meshes lose detail first, then the smallest parts draw as blocks. Heights come from the full models first.
- A back part's transform carries KiCad's extra half turn about Z.
- `TestMeshColoursSitWhereKiCadsDo` checks each part's centre per material colour, and catches a polarized part turned half a turn.

### Filled copper

**A board's filled copper is a `CopperShape` under its net** (agni issue 1357). A consumer that wants copper reads shapes, never zones.

| | `CopperShape` | `Zone` |
|---|---|---|
| Holds | the metal as etched, an outline with holes | the region a designer drew to be filled |
| Overlaps other nets | no | yes |
| Query | `board.copper(net, layer, kind)` | `board.zone(net, layer)` |
| From KiCad | not read, since KiCad refills from its zones (DECISIONS.md) | the outline |

SVG draws a shape as one even-odd path. The packer triangulates it with `geomath.Earcut`, a port of mapbox's v3.2.4 held to upstream's fixtures by `TestEarcutMatchesUpstreamFixtures`. Its orientation tests convert each product to `float64` alone, since arm64 otherwise fuses them (agni 2009).

{{ includeFile "figures/geometry-and-rendering-earcut-tiling.svg" }}

Ear clipping slows faster than a ring grows, so `geomath.EarcutTiled` cuts a large polygon into cells (agni 2014). The tiler takes the allowed cut that splits the vertices most evenly, and cuts across a jagged side rather than along it (agni 2294). A cell no cut can split is triangulated whole and counted as uncut. Pooled ring nodes and one shared earcut state keep allocation flat (agni 2066).

KiCad's ODB++ export reaches each plane clearance through a zero-width slit, and `geomath.Unslit` splits it back into holes. `render.WithTiled` reports each tiled shape to `Agni-Timing` and `--timing`. A `--slow-request` line names a shape with an uncut cell or a slit, and either one says the format or the board needs a look.

### Stroke widths and buses

**Board copper draws at its true width**, floored to about 25µm in board space, never to a pixel constant. A pixel floor merges dense copper into a blob on a fitted board. The packer tessellates tracks as quads, since browser GL lines are about 1px. Schematic wires keep a fixed pixel width.

**Courtyard, silkscreen and fab outlines draw at their source width** (agni issue 1486). Each record carries `stroke_um`, and 0 is a hairline. WebGL draws a triangle strip once the width spans a canvas pixel, and a 1px line below that. They are line primitives, so a click passes through to the part's pick area.

**{{ explainable "bus" "Buses" }} draw distinctly.** `WireGeometry.kind` flags a bus trunk (`KIND_BUS`) or entry (`KIND_BUS_ENTRY`), and both renderers draw it thicker in the bus colour. A bus carries no net, so its member nets are unmodeled. Each segment ends round, so a bend's two segments fill the corner (agni 1328).

<details>
<summary>How a bus finding highlights its trunk, and what happens when the bus is not drawn at all</summary>

A `bus-not-modeled` finding recolours its drawn trunk in place, keyed by bus name and gated on the bus kind, so a same-named net wire is not caught. It skips the net-focus path, since that path would mis-tessellate the WebGL quads. The reader names the bus wire from its source label, and that label is also the finding subject. The packed palette grows only on a sheet that packs a bus.

A bus alias, an EDIF `array` or a hierarchical port with no drawn wire cannot be drawn. Such a bus shows a server-authoritative "bus not drawn" note.

</details>

### IPC-2581 as the second producer, and the contract's first second-format audit

The proto was designed from KiCad alone, so the second producer audits it for overfit fields. Every outcome resolved without a proto change.

- **It added no new fields.** `BoardLayer.kind` holds IPC-2581's `layerFunction` verbatim.
- **Padstack def and instance resolve to the same inline `Pad`** KiCad emits.
- **The frame needs no flip.** IPC-2581 is Y-up. Sides map to KiCad's vocabulary (`TOP` to `F.Cu`), so the front and back classifier works unchanged.
- **The board-availability gate tests a set of board formats**, not `SourceFormat == "kicad-pcb"`.

All four board DRC rules run on IPC-2581. Classify a construct by its source layer function, never its element name, since one construct can be copper on one layer and drawing on another.

<details>
<summary>Which fields closed the parity gap, and what the two bugs were</summary>

| IPC-2581 source | Contract field |
|---|---|
| component value | `ir.Component` attributes |
| marking, outline and assembly-drawing packages | `BoardGraphic`, composed per placement |
| plane and pour fills | `Zone`, authored outline, cutouts dropped |
| via layer spans | `Via.layer_from` and `layer_to` |
| user-primitive pads | real pad extents |

IPC-2581 encodes silk as vector geometry, so `BoardText` is empty for this producer. The fill sits under a features contour, not as a direct child. A drill layer's span lives on the layer, not the hole.

Allegro writes `clockwise="TRUE"` in uppercase, so parse it case-insensitively, or clockwise arcs sweep the long way. Zone extraction gates on a conductor or plane layer, or fab contours leak in as copper.

</details>

### ODB++ as the third producer

The ODB++ reader (`readers/odb`, agni issue 1250) takes an `fs.FS` rooted at the job, and the registry enters it by its `matrix/matrix` file or an archive (`internal/archivefs`).

- **A feature's net comes from eda/data, never from geometry.** eda/data lists each net's subnets and their features by layer and index (`FID C <layer> <index>`), so the reader keeps every record's index.
- **A pad's footprint-local offset is computed.** The reader inverts `at + M(R(rotation) * offset)` from each pin's board position. ODB++ angles are clockwise and are negated, and a mirrored feature (orient 9) keeps its angle (agni issue 2095).
- **Layers take KiCad-style names.** A DOCUMENT layer from another tool is a documentation layer (agni issue 2079), and a KiCad-written job's DOCUMENT layers are skipped.
- **A pad eda/data says little about is found by position** (agni issue 1268). It takes the copper pad, the drill hit or the custom surface at its position. A toeprint naming only paste or mask features is an opening with no copper.

KiCad's exporter is the oracle. A board read from its `.kicad_pcb` and from `kicad-cli pcb export odb` must agree within 2 microns (`TestODBReadsAsItsKiCadSource`, `TestODBChecksAsItsKiCadSource`, and `make odb-oracle` against `readers/formats/testdata/odb_oracle.baseline`). KiCad stores a flipped footprint's items already mirrored, so its reader un-mirrors them and lets the composer mirror once (agni issue 1261). Altium's jobs for foxBMS name pins `J500-1` and group features in non-net `FGR` records, and `TestODBAltiumJobsHoldTogether` holds their two tiers to each other.

## Auto-layout node drawing

The netlist-graph fallback (`agni render --layout=grid|layered`) has no source geometry, so it synthesizes a `SchematicGeometry` from the IR. A pluggable **`SymbolSource`** picks each node's artwork, so the layout is fixed while the artwork varies.

{{ includeFile "figures/geometry-and-rendering-glyph-ladder.svg" }}

- **`FaithfulSource`** (`--symbols=faithful`) draws the design's own symbols re-laid-out, and falls back per ref to the Registry. A symbol that failed to load counts as unresolved.
- **`Registry`** draws hand-authored glyphs keyed on open class ids. Multi-pin bodies such as ic and connector carry no per-pin terminals, so their edges attach at the node centre.

**The glyph follows the class the ingestion passes stamped.** `classify.Stamp` and `classify.StampClassesFromSpecs` fill `ir.Component.device_classes`. The drawing takes the head of `classify.BySpecificity`, the order `check.Model` uses for `component.class`, so a query and a picture cannot disagree about a part (agni issues 701 and 710).

- A user rule (`--class sym=class`, `--class-file`) wins, because naming a glyph is saying what to draw.
- An unstamped component, such as one in a hand-built `ir.Design`, falls back to the built-in table, matching the part name and then the ref-des prefix.
- A class with no glyph draws through its family, so `["zener", "diode"]` draws as a diode. `glyphAliases` covers the rest. These are drawing conventions and are kept out of `classify`'s family table, where a test connector is not a connector for the protection rules.
- `TestEveryStampedClassDraws` holds every shipped class to reaching a glyph.

Assembly applies two layout rules, since grid and layered both place on integer pitch multiples.

- **Size-aware packing** sizes each column and row to `max(pitch, symbolSize + gutter)`, so only a large faithful symbol widens its own.
- **Edges are pin-accurate.** A net's star runs from the symbol pin whose `port_ref` matches each connection, or the node centre without one. A net of three or more pins gets a junction dot at the centroid.

`agni render --report` and the `GetReport` web API serve a conversion report. It gives each component's device class and whether it drew a glyph, the box, a provided symbol or an unresolved fallback, and it names the libraries searched and `--symbol-path`. xschem and gEDA need `--symbol-path` for their external `.sym` files. The report decides the kind on the cell, not the class, since a thermistor draws with the resistor glyph.

**A render that came up short says so.** A placement whose symbol did not resolve draws no shapes and loses its pickable keys, while its ref-des still prints. A reader then clicks `C1` and gets nothing. `SchematicGeometry.undrawn` lists those placements, filled through `geomath.SymbolFor`, the renderer's own resolution, so it never names a placement that draws (agni issue 354). `agni render` prints the shortfall to stderr grouped by missing symbol, and the viewer shows a notice. The report reads the design through the drawing's configured read, or it would report a library it could not see (agni issue 347).
