---
title: "Drawing a board from agni"
description: "How a front end in any language reads a board's geometry from agni serve, page by page, and what each message means: units, layers, sides, the stack, pads, copper, and the names that map a click back to a part, pin or net."
---
Say a team draws boards in its own GUI, in C++ or Java, and asks a shared `agni serve` for a
board's geometry. This page says what that geometry holds and how to read it (agni issue 1634). [Writing an agni
client](../client-contract/) covers connecting and snapshots.

## Fetching the board

`DesignViewService.GetBoardGeometry` returns one `agni.v1.geom.BoardGeometry`, a page at a time. The
Jetson AGX Thor baseboard is 2.7 MB in binary protobuf and 6.5 MB in JSON. grpc-go, grpc-java and
gRPC C++ refuse a message over 4 MB unless the client raises its limit.

1. Call it with the snapshot and an empty `page_token`. `max_bytes` bounds a page's encoded size.
   It defaults to 1 MiB and is capped at 3 MiB.
2. Merge the page's `board` into an empty `BoardGeometry` with your protobuf library's merge. A merge
   appends repeated fields, so the pages add up to the board. In Go that is `proto.Merge`, in Java
   `Builder.mergeFrom`, in C++ `MergeFrom`, in TypeScript `merge` from `@bufbuild/protobuf`, and in
   Rust prost's `Message::merge` over the page's encoded bytes.
3. Call again with `next_page_token` until it comes back empty.

{{ includeFile "figures/build-board-geometry-pages.svg" }}

- No element is split across pages, so a net's copper always arrives as one `NetCopper`.
- An element larger than `max_bytes` arrives alone on a page of its own.
- A token from another revision of the design is refused with `invalid_argument`.
- A design with no board answers `not_found`.

Ask for binary protobuf where the transport allows it. gRPC always sends it, and Connect does when
the client sets binary format. JSON runs about 2.5 times the size.

`agni board <design>` writes the same message as counts, JSON, or binary protobuf with
`--format binary -o board.pb`, for a test to compare with a client's merged pages.

## Units and frame

- Every coordinate is an integer in source units. `unit_nm` says how many nanometers one unit is.
  The KiCad reader writes `unit_nm` 1. Multiply by `unit_nm` before you assume a unit.
- Widths, sizes, drills, heights and thicknesses use the same units.
- The frame is Y-up, with angles in degrees counterclockwise. A GUI that draws Y-down flips Y once,
  at the end.

A packed board from `GetSheet` states the same scale as `units_per_mm`, with vertices relative to
`origin_x` and `origin_y`. BoardSVG states it on its root as `data-mm-per-px`, `data-mm-x0` and
`data-mm-y0`. [What a front end decides for itself](../front-end-rules/#measuring-on-a-board) gives
the maps.

## Layers and sides

`layers` is the file's layer table. Each `BoardLayer` has a `number`, a `name` such as `F.Cu`, and
a `kind` in the source's word, such as `signal` or `user`. Every element names its layer by `name`.

A drawing layer's name uses KiCad's vocabulary. `F.SilkS` and `B.SilkS` are the silkscreen, `.Fab`
the fab drawing and `.CrtYd` the courtyard. KiCad's user layers, such as `Dwgs.User`, keep their
names and draw as `graphic` rows. A reader names another tool's documentation layer with
`boardlayer.DocName` (agni issue 2079). The name keeps the source's layer name, starts `F.` or `B.`
when the layer has a side, and ends with its kind's suffix. A viewer opens these rows hidden.

| Suffix | Row kind | Holds | Example |
| --- | --- | --- | --- |
| `.Assy` | `assembly` | an assembly drawing | ODB++ `ASSY_TOP` is `F.ASSY_TOP.Assy` |
| `.DrillDwg` | `drill-drawing` | a drill drawing or legend | Allegro's `MANUFACTURING/NCLEGEND-1-12.DrillDwg` |
| `.Doc` | `document` | dimensions, notes, a drawing sheet | |

`stackup` is the physical stack from top to bottom, dielectrics included. Each `StackLayer` has a
`kind` of copper, dielectric, mask, paste, silk or other, and a `layer` naming its `BoardLayer`,
empty for a dielectric. A thickness the file doesn't give is unset, never 0. `stackup` is unset
when the file states no stack.

A part sits on one side. `ComponentPlacement.layer` names that side's copper layer, `F.Cu` or `B.Cu`
for KiCad, and `mirror` is true on the back.

## Parts and pads

A `ComponentPlacement` gives a part's `ref_des`, origin `at`, `rotation_deg`, side and pads. A
pad's position and angle are in the footprint's frame, so identical footprints compare.

{{ includeFile "figures/build-board-geometry-pad-place.svg" }}

- A pad's `shape` and `size` give its land on its first layer.
- A pad that names a `padstack` has a land per copper layer in `BoardGeometry.padstacks`. A
  back-side part names an entry whose layers are already turned over.
- A `drill` of 0 means a surface pad.
- A pad with a drill and no `number` is a mechanical hole. It is no pin, so a click picks its part.

A land's corners follow its shape.

- A `roundrect` rounds its corners by `round_ratio` times its smaller side (agni issue 2105). An
  unset `round_ratio` means 0.25, KiCad's default, and 0 means square, so a client checks presence.
  `geomath.RoundRadius` gives the radius for a Go client.
- An `oval` rounds its ends by half its smaller side. The SVG and the packed board both draw these
  corners round (agni issue 2114).
- A `chamfer` cuts the corners it names at 45 degrees, in the land's frame before any turn, +y up
  (agni issue 2095). Each cut runs `chamfer.ratio` times the smaller side along both edges. `shape`
  keeps the source's word, `roundrect` from KiCad or `chamfered_rect` from ODB++. A `roundrect`
  rounds the corners it does not cut.
- A chamfered outline is not symmetric in x. Place each of its points through the pad's angle, the
  part's angle and the part's mirror. `geomath.ChamferOutline` draws it for a Go client.

A hole can be a slot (agni issue 2068).

- A pad or via with a `drill_slot` has a slot `drill` wide and `drill_slot.length` long, with round
  ends. A hole with no `drill_slot` is round.
- Its `rotation_deg` turns the slot's axis from +x. A pad's slot turns in the pad's frame, so add the
  pad's angle and the part's, and negate the sum on a mirrored part. A via's slot turns in the
  board's frame.
- The stack view's `BoardDrillSpan` holds one entry per hole (agni issue 2084). `diameter` holds a
  slot's width, `slot_length` its length, and `slot_deg` its axis in the board's frame. A round hole
  has a `slot_length` of 0, and a span with no slot leaves both lists empty.
- A stack view draws a slot's barrel as a stadium prism. Its outline cut takes a slot 1 mm wide or
  more as a stadium, as it takes a round hole of 1 mm or more as a circle.

A part with a 3D model lists its meshes in `model_instances` (agni issue 1652). Each names a mesh by
key and gives a 3x4 transform in row order from the mesh's frame to the footprint's, in millimetres,
Z up. `GetBoardMeshes` pages the meshes, each once.

1. Apply the instance's transform.
2. Place the result as a pad is placed, from the footprint's frame onto the board.
3. Negate Z for a part with `mirror` set, so it hangs below the board.

`max_triangles` budgets the whole board. The server simplifies the largest meshes first, then drops
the smallest parts' meshes, and those parts draw as blocks of their `height`. The first page lists
both.

Text and graphics are in board coordinates. `BoardText` and `BoardGraphic` carry their part's
`ref_des`, or "" for free artwork. A graphic whose shape sets a fill is a polygon, filled even-odd
less its `holes` (agni 2105). The board edge is `outline` as the file draws it, often separate lines
and arcs that a GUI stitches into a polygon.

## Copper

`nets` groups routed copper by net. Each `NetCopper` holds the net's track segments, vias and filled
shapes.

- A `TrackSegment` runs from `a` to `b` on one layer, at a `width`. An arc sets `mid` to a point on
  the curve, and a straight run leaves it unset.
- A `Via` spans `layer_from` to `layer_to`. A through via spans the outer copper, and a blind or
  buried one a narrower pair. `mask_layers` names the mask layers that leave its land bare, with
  the window `mask_margin` past the land. A via that names none is tented on both sides.
- A `CopperShape` is copper as etched, an outline with holes.

A `Zone` is a region the designer marked to fill with a net's copper. Its authored outline overlaps
other nets' tracks. Draw a zone as intent, a hatch or an outline, and draw `CopperShape`s as copper.

## Mapping a click back

A GUI reports a click with the names below, and the rest of agni answers to them. [What a front end
decides for itself](../front-end-rules/) says how agni's viewer turns a click into one subject.

| Clicked | Name | Use it with |
| --- | --- | --- |
| A part, or its text or graphics | `ref_des` | a component subject, a query's `?c`, `LocateSubjects` |
| A pad | `(ref_des, Pad.number)` | a pin subject, whose `pin` is the pad's number |
| A track, via, shape or zone | `NetCopper.net` or `Zone.net` | a net subject, a query's net |

Where the board and schematic name one net differently, the served board uses the schematic's name.
The check model renames the same way, so a board rule's finding and a schematic finding name one
net (agni issue 1946). Two nets pair only when their pads match exactly. A net whose pads differ
keeps the board's name. Copper on no net has the net "".

## What it leaves out

The geometry leaves out zone fills a design tool computes again, and teardrops. 3D meshes come from
`GetBoardMeshes`. [Geometry and rendering](../../architecture/geometry-and-rendering/) says how each
reader fills it, and `protos/agni/v1/geom/geom_board.proto` holds every field's comment.
