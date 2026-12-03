# xschem grammar (ingested subset)

What the `xschem` package parses out of xschem `.sch`/`.sym` files and how each construct maps
to the neutral IR (`agni.v1.ir`). This is the subset we read, not the full format. The KiCad
grammar and the EDIF primers take the same approach, and each documents the contract between
the format and the reader.

## 1. Object stream (parse.go)

An xschem file is a flat stream of objects, one per logical line. The first character is the
object type, and the rest are its fields. Fields are bare whitespace-delimited words or
brace-delimited attribute blocks `{...}`. A brace block may span physical lines, so an object
can too; `logicalLines` splits on newlines only at brace depth zero.

```
object = TYPE field*
field  = WORD | "{" text "}"
```

Types the reader acts on (others are parsed and ignored):

```
v {xschem version=...}              file header (also the format sniff, IsXschem)
N x1 y1 x2 y2 {lab=NAME}            wire segment; lab= is the net name it carries
C {SYMREF} x y rot flip {props}     component/symbol instance
B layer x1 y1 x2 y2 {props}         box; in a .sym, a box with name=/pinnumber= is a pin
```

`rot` is 0-3 (90-degree CCW steps); `flip` is 0/1 (mirror about the y-axis). `props` is a
`key=value` list; values may be `"quoted"` or bare. See `props()`.

## 2. Symbols (symbol.go)

A `.sym` is the same object stream. A pin is a `B` (box) whose props carry `name=`/`pinnumber=`;
its connection point is the box centre. `pinnumber` becomes the pin designator, `name` the pin
name.

## 3. Netlist assembly (netlist.go + internal/netgraph)

`transform` places a symbol's local pin at its schematic coordinate: flip (negate x) then rotate
`rot` then translate by the instance origin. Coordinates are scaled by 2 onto an integer grid
(xschem uses half-integers). `netgraph` then unions connection points by grid coincidence and
merges nodes that share a net name (net labels connect by name across the sheet).

Instances fall into three classes:
- **label symbols** (`gnd`, `vdd`, `ipin`, `opin`, `lab_pin`, ...) name a net at their origin,
  where they connect at (0,0), and their `lab=` is the net name. They are not components.
- **annotation symbols** (`title`, `code`, `spice_probe`, `launcher`, ...) are skipped.
- everything else with a `name=` is a component, and `name=` is its reference designator.

## 4. IR mapping

| xschem | IR |
|--------|----|
| `C` instance (non-label, non-annotation), `name=` | `Component.ref_des` (one `ComponentSection`) |
| distinct `SYMREF` | `PartType` (`kind = "xschem-symbol"`), in library `"xschem"` |
| `.sym` pin (`B` with `pinnumber=`) | `PartType.Pin` (`designator` = pinnumber, `name` = name) |
| `value=` / `device=` / `model=` / `footprint=` | `ComponentSection.attributes` (value also on `Component`) |
| `N ... {lab=NAME}` + label symbols | `Net.name`, with `Connection{component_ref, pin_ref}` per resolved pin |
| `name=` (instance) | `Provenance.native_id` (`native_id_kind = "xschem-name"`) |

Fidelity is lossy-bounded. Without a symbol library (`Read`) nets carry names but no connections;
`ReadWithSymbols` resolves pins and produces a connected netlist.

## 5. Faithful geometry (geometry.go)

`ReadSchematicGeometry` produces the drawing (for the WebGL/SVG faithful renderers), separate
from the netlist. A `.sym`'s drawing objects become `geom.Shape`s and its instance becomes a
`geom.SymbolPlacement`; the renderer applies the placement transform to the symbol-local shapes.

| xschem | geom |
|--------|------|
| `L` (line) / `P` (polygon) | `Shape` `KIND_POLYLINE` |
| `B` (box, non-pin) | `Shape` `KIND_RECT` |
| `A` (arc) | `Shape` `KIND_ARC` (3 points: start, mid, end) |
| a resolved `.sym` | `SymbolDef` (+ `Asset` `KIND_SYMBOL` with its origin) |
| `C` instance | `SymbolPlacement` (transform below) |
| `.sym` `T {@name}` / `T {@value}` | `SymbolPlacement.Field` (Reference/Value), placed at the transformed template position |
| `N ... {lab=NAME}` | `WireGeometry` grouped by net |
| `T` / label-symbol `lab=` | `Label` |

xschem is Y-down and geom is Y-up, so every coordinate is negated in Y (and scaled).
The placement transform maps onto geom's contract accordingly. An xschem `flip` is a y-axis
mirror (`mirror_y`), and an xschem rotation `r` becomes a `(360-90*r)`-degree geom rotation,
because negating Y reverses the sense of rotation. An unresolved symbol renders as a placeholder
box so the sheet still draws.

## 6. Dangling-endpoint diagnostics (WS1-013)

A wire endpoint can terminate on nothing, meaning no pin, anchor, or other wire endpoint.
The reader reports each one as `ir.InputDiagnostics.dangling_endpoints`, in the geometry frame
the viewer draws. xschem's netgraph grid is scaled by 2, and dangles are un-scaled back to native
geometry coords on emission. Emission is GATED on full symbol resolution. An unresolved
external `.sym` drops its pins, so a wire end meant to meet one would read as a phantom
dangle. One unresolved placement therefore suppresses the whole design's dangles. The gate is
conservative and aims for zero false positives. Wires carry no per-wire id, so the endpoint
location is the finding's subject.

The endpoint-on-BODY diagnostic is **KiCad-only**. It is `no_junction_endpoints`, the
missing-junction T-tap. xschem auto-connects a mid-span touch, so there is no missing junction to
flag, and running that detection here would flag legal connections.

## 7. Pin directions and external nets (WS1-021)

A symbol pin's `dir` attribute maps `in`/`out`/`inout` to the neutral input/output/inout
directions. xschem has no power-pin concept, so `power-input-not-driven` is always N/A
on xschem, and the enrichment reaches floating-input and output-output-conflict instead.

The supply symbols `gnd`/`vdd`/`vss` and the hierarchy ports `ipin`/`opin`/`iopin` mark
their net `External`. A supply rail's source or a port's continuation lies outside the
single-sheet read, so the power and absence rules should not treat the net as fully seen.
Plain net labels (`lab_pin`/`lab_wire`) are sheet-local and are left unmarked.

## Hierarchy

A placed symbol whose K block says `type=subcircuit` is a hierarchical block, and the read walks
into its schematic once per placement (agni issue 134). The schematic is the instance's or the
symbol's `schematic=`, else the `.sch` beside the `.sym` with the same name, as xschem finds it. Its
`ipin`/`opin`/`iopin` labels are its ports, each named for the subcircuit pin it joins.

The read names hierarchy as the gEDA read does, after lepton-netlist (`symread.Graft`): a part inside
placement x1 is `x1/R1`, a net inside it `x1/N1`, and a net reaching a port takes the parent's net on
that pin, under the parent's name. The subcircuit placement is not a part. The geometry draws a sheet
per placement, its id the placement path, with `parent_id` set. xschem's own flat SPICE netlister
joins the same pins under SPICE names (`R1_X1`). `testdata/hier.xschem.spice` is xschem 3.4.4's flat
netlist of `testdata/hier_top.sch`, made with `xschem -n -s -f -q --no_x -r`, and
`TestHierarchyJoinsAsXschemsFlatNetlistDoes` holds the read's nets to it, and its result is xschem's
row in `make exercise-formats`. The `agni-native` image (`Dockerfile.nattools`) runs 3.4.4 and
writes the same netlist byte for byte.
