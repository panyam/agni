---
title: "Net solving and the hierarchy walk"
description: "How a schematic's implicit connectivity becomes nets, and how a multi-sheet design is read as one graph."
---

A schematic stores wires, symbols and labels, not nets. Every schematic reader (KiCad, xschem, gEDA) feeds one shared solver, and the solver computes the nets. This page covers the solver, KiCad's connection rules, the hierarchy walk, and the series walks over solved nets.

## The problem

In a `.kicad_sch` file, things that touch are connected, and things that share a name are connected. xschem and gEDA work the same way. So the reader has to *compute* nets from the geometry.

KiCad adds a second problem. A multi-sheet design keeps one file per sheet, and one child file can be placed several times. So one file holds one sheet, not the design.

For a programmer, the solve is a union-find over points and names. The hierarchy walk inlines a call tree, where each sheet file is a class and each placement is an instance.

## The solver

The solver takes four flat inputs on an integer grid. The caller quantizes its native units first, so points meant to coincide compare equal.

- A **Wire** is a segment between two grid points. It may carry an inline net name (xschem `lab=`) and a wire id for diagnostics.
- An **Anchor** is a named point, such as a label, a power tap or a port. It adds a name, not a pin. `Driver` asserts the net is fed, `External` says the net continues past the read, and `Rank` sets naming priority.
- A **Pin** is `(Comp, Pin)` at a point. `NoConnect` marks a no-connect flag on it, and `Dir` gives a virtual power pin's direction.
- A **terminal** is a point where a bare wire end is legitimate, such as a junction dot. Only dangling detection reads terminals.

{{ includeFile "figures/net-solve-two-unions.svg" }}

1. **Union by point.** Each wire unions its endpoints, and anchors and pins join the node at their point.
2. **Union by label.** Each label unions every point that carries it. A node with two labels folds both groups into one net, so two labels on one wire alias one net. The hierarchy walk stitches sheets with this pass.
3. **Naming.** Each root takes its lowest-ranked label. Wire labels rank −1 and beat every anchor, and a tie goes by input order. An unnamed root with pins gets `N$<n>`. A lone `NoConnect` pin gets `unconnected-(REF-PadN)` instead. An unnamed root with no pins is drawing noise and is dropped.

A wire endpoint dangles when its grid point holds no pin, anchor, terminal or second wire end.

The solve also returns a map from wire id to net name. The geometry sidecar reads it, so the viewer can tint a KiCad wire by net.

<details>
<summary>What populates that map, and the two traps in filling it from a hierarchy</summary>

KiCad wires carry no inline net name. xschem `lab=` and gEDA differ, since they fill the wire's net from its own label and pass empty ids here. Only identified wires populate the map, and a wire on drawing-noise is omitted.

In a hierarchy, the geometry reader names wires from the *combined* solve rather than a per-sheet solve, so the names are byte-identical to the {{ explainable "netlist" }} read's (same `N$` numbering, same `/sheet/LOCAL` qualification). A reused sub-sheet's wires share uuids across its instances, so each wire's key in the map is its instance's sheet id and its uuid, `Wire.Key`. Otherwise two instances of the same sub-sheet would collapse onto one name. `Wire.Id` stays the bare uuid, which a dangling endpoint's provenance cites.

The design read runs that combined solve already, so it keeps the map for the geometry read (agni issue 2136). The map goes in an `ir.Design` fidelity fragment, `{format: "kicad-sch", note: "wire_nets"}`, holding a `geom.WireNets`. It sits in the fidelity layer because only KiCad fills it (CONSTRAINTS C9). The cached geometry read takes the design's kept parse when the cache already holds one (`CachingLoader.keptParse`), and the geometry read then solves nothing. Without a kept parse it solves the nets itself, as a CLI `render` does. `formats.DeriveDesign` drops the fragment, so a design that analyses read, or that goes out on the wire, never carries it. EDIF and OrCAD drawings name each wire's net in the file, and xschem and gEDA take it from the wire's own label, so none of them keeps a map.

</details>

The solver knows no format. The KiCad reader settles connection points, name scope and escapes first.

## KiCad connection-point semantics

`kicad-cli sch export netlist` is the reference for these rules. Two of them differ from what an endpoint-only solver would guess.

{{ includeFile "figures/net-solving-midspan.svg" }}

- **A pin connects only at its connect point.** The point is `placement origin + (local_x, −local_y)` through the shared placement transform. The renderer uses the same transform, so a drawn pin sits on the wire end it connects to.
- **A label or a junction dot connects anywhere along a wire.** The corpus has a label in the middle of a 70mm segment. The reader splits each wire at every label or junction point strictly inside it. It splits in sheet-frame coordinates, because the collinearity check overflows int64 in the hierarchy walk's offset bands.
- **Pins and other wires' endpoints never split a wire.** On the showcase board a {{ explainable "ground" "GND" }} symbol's pin sits mid-span on the `USB_D-` wire, and `kicad-cli` keeps the two nets apart.
- **Net-name text is brace-escaped.** KiCad stores `/` in a label as `{slash}`, so `VPP{slash}MCLR` and `VPP/MCLR` are one net. The reader undoes the escapes at every label and port read.
- **A bus is a drawing convention.** `AN[0..7]` draws `AN0` to `AN7` together and connects nothing. The members join through their tap labels. Two buses wired together on one sheet share the members whose names match. Only `[first..last]` is a KiCad bus. KiCad reads `DATA[1:0]` as a scalar name, and `bus-spelling-not-a-bus` reports it.
- **A power symbol is an anchor plus a virtual pin.** Its value names the net, and a power flag asserts the net is driven. The power-typed pin enters the design as a typed virtual connection, so rules see driver evidence. The symbol never enters the component list.

Each format composes mirror and rotation in its own order.

| Format | Order | What the reader does |
|---|---|---|
| shared transform | mirror, then rotate | every reader feeds it |
| KiCad | rotate, then mirror | feeds a mirrored symbol the inverse angle, since `M∘R` equals `R⁻¹∘M`. Drawing and connectivity both read `kicadTransform` (agni issue 1322) |
| gEDA | mirror, then rotate | passes the angle through. `readers/geda/testdata/orient-matrix.sch` matches Lepton at every angle (agni issue 1344). An attribute stores its angle less its part's turn |
| EDIF | eight orientation codes | follows the spec's matrices, held in `orient-codes.eds` |

The two KiCad orders disagree at 90 and 270. The wrong order swaps a mirrored symbol's pins onto each other's nets, and no net count shows it.

## Name scoping

KiCad's four name kinds map onto software scoping.

| kind | scope | net name | analogy |
|---|---|---|---|
| local label | one sheet instance | `/amp1/SIG` (root: `/SIG`) | instance-qualified member: same text on two sheets is two nets |
| global label / power symbol | design-wide | bare (`VCC`) | root-namespace global |
| hierarchical label + sheet pin | one instance edge | the child-qualified port name | function parameter: child declares the port, each call site binds it |
| {{ explainable "reference-designator" "ref-des" }} in a reused sheet | per instance | flat (`RV201` vs `RV301`) | the linker gives each inlined copy its own symbol, looked up rather than qualified |

The qualifier is the instance path, built from sheet names. The root's path is `/`, so a root local is `/SIG` in both `kicad-cli`'s netlist and the `.kicad_pcb`.

A local label joins a design-wide net of the same text on the same sheet instance. KiCad 10 does this and warns (`same_local_global_label`). `hier_samelabel_root.kicad_sch` pins five cases against `kicad-cli` (agni issue 1234).

| Case | Result |
|---|---|
| local `X` beside a global `X` | one net |
| local `VCC` beside a `VCC` power symbol | one net |
| local `W` beside a global `W`, both on a sub-sheet | one net |
| local `Y` on the root, global `Y` only on the sub-sheet | two nets |
| local `VCC` on a sheet with no power symbol | `/sub/VCC` |

Names follow KiCad 10.0's `connection_graph.cpp` and `sch_pin.cpp` (agni issue 1019). `TestFixtureNetNamesAreKiCads` holds every fixture to `kicad-cli`'s netlist, and `hack/kicad_net_names.sh` regenerates those netlists. All 1355 Jetson baseboard names match.

{{ includeFile "figures/net-solving-name-priority.svg" }}

- The ranks live in `readers/kicad/sch_nets.go`, and netgraph breaks ties with `Options.AlphaTies`.
- A pin name adds the unit letter on a multi-unit part (`Net-(J1A-GPIO30)`), and the pad number when another pin shares the name.
- `unconnected-(...)` says nothing about intent. A no-connect flag marks the net `no_connect`, and rules read that mark.
- A slash inside a label is kept escaped, `FTDI_CBUS0{slash}SDA`, so a sheet path's `/` is never ambiguous.

A bus member enters a sub-sheet through a bus sheet pin and joins the parent's member through a `rankJoin` anchor. KiCad names every net on a bus after the bus's member, and the bus takes the best label on its chain (agni issue 1954). A net tapped off the bus keeps its own label only when that label is global or a power symbol.

- **The parent labels the bus.** That label names the chain and competes as a local name on the parent, and a hierarchical label counts too. So a middle sheet's net is `/Mid/X.SDA` and not `/Mid/Alpha/X.SDA` (agni issue 1978). The walk to that label crosses from one bus to another only at a junction dot, as kicad-cli does.
- **The parent's bus is bare.** Each child's hierarchical label for the bus is a candidate, and the alphabetically first sheet path wins. The Feather's net is `/Debugger/SWD_TRG.~{RESET}`. The name goes on a `rankBusMember` anchor, and a vector bus follows the same rule member by member.

## The hierarchy walk

The walk reads the sheet tree into one design. It takes the root file's content and an `open` function that fetches a child by its `Sheetfile` path. The registry resolves that path, so the reader does no file I/O. The geometry walk shares the traversal, the cycle guard and the sheet ids (`/`, `/<name>`, `/<name>/<name>`), so both agree on sheet identity.

The walk visits each sheet instance pre-order, and a reused file is walked once per placement.

1. **Coordinate band.** Instance `k` is offset by `k · 2^41` nm on X (`instStep`). Point-union never leaves a band, and label-union crosses bands, so one solve covers the design.
2. **Scoped collection.** The single-sheet collector runs with the band offset, a name prefix and the instance path. Local and hierarchical labels emit prefix-qualified anchors. Globals and power symbols emit bare ones.
3. **Components.** A ref-des comes from the `instances` entry matching this instance's uuid chain. Then the first non-placeholder entry, then the Reference property. Components merge by resolved ref, and part libraries dedup by lib_id.
4. **Ports.** The parent emits an anchor at each sheet pin, labeled `<childID>/<pin name>`. The child's hierarchical label emits the same string, and label-union joins the nets. Each instance edge binds separately, so two `amp` instances bind `CTRL` to different parent nets.
5. **Recursion and completeness.** A child that fails to open, or a `Sheetfile` that cycles to an ancestor, is skipped and sets `complete` to false. The rest still reads.

{{ includeFile "figures/hierarchy-bands.svg" }}

After the one solve, pinless named nets are dropped, since KiCad omits a label on a dangling wire. Each dangling endpoint moves back out of its band by subtracting `k · 2^41`, and its source file comes from the band index. So diagnostics carry sheet-frame coordinates.

### Buses cross by a different rule

A scalar sheet pin joins by position, through the matching strings above. A bus pin cannot. Its members are tapped off the bus elsewhere on each sheet, under their own labels. So members cross by resolved name, and inside the child every member resolves to its name in the parent.

{{ includeFile "figures/net-solving-bus-pairing.svg" }}

| Spelling | Members come from | Two of them pair by |
|---|---|---|
| vector `AN[0..7]` | the index range | bit position, across a rename. A child's `B0` joins `PP2` when the parent bus is `PP[2..3]` |
| group `CAM0{CSI}` | a `bus_alias`, or a list in the braces (`SPI{SCK, MOSI, MISO}`), named `CAM0.CSI2_CLK+` | member name |

Both rules were measured against `kicad-cli`, and a wrong guess joins separate signals.

- A bus label is read only off the bus wire graph.
- A brace pair after `_`, `^` or `~` is formatting, not a group. `A_{1}` and `SWD_TRG.~{RESET}` are scalar labels.
- The group is the last brace pair, since a prefix can carry a subscript (`I2C_{SYS}{I2C}`).
- A listed member may carry formatting (`SWD_TRG{~{RESET}, SWDIO, SWDCLK}`), and a vector member expands.
- Aliases resolve project-wide, not per file.
- An unlabelled group bus takes the first of its sheet pins' names in sorted order. A vector pin on an unlabelled bus keeps its own name, since nothing has measured that case.
- Nothing is promoted when two bus labels tie at one distance from the pin, or when one sheet file is placed several times. A split net reports as stubs. A wrong join is a short that every later rule believes.

<details>
<summary>The boards that measured each bus rule</summary>

The Jetson baseboard carries over a hundred distinct subscript labels (`1`, `CC`, `CLR`, `CS0`), each with the exact shape of `I2C0{I2C}`. Cynthion's `ULPI` alias has the vector member `DATA[0..7]`, so it crosses a sheet pin as `DATA0` to `DATA7`. Before agni issue 1234 its 32 PHY and RAM data lines each read as two one-pin nets. The RoyalBlue54L Feather crosses every sheet with an inline member list. Before the reader handled the inline form, every header signal on it came apart into two one-pin nets (agni issue 936). `I2C_{SYS}{I2C}` is the most common group bus on that board, 33 of its 224 occurrences. The sample board has fourteen sheets that use a group bus, and nine of them declare no alias at all. Resolving aliases per file recognized only 12 of its 251 split members. The Feather joins `I2C{SCL, SDA}` on one sheet and `I2C_54{SCL, SDA}` on another over a bare bus wire, and KiCad's netlist makes them one net. The Jetson baseboard draws 709 bus pieces and 514 entries across thirteen sheets, and the drawing rule names every one.

</details>

The drawing names its buses by the same rule (agni issue 1435). A bus piece takes the nearest bus label along the bus, and a trunk splits where the name changes. A piece no label reaches takes its nearest sheet pin's branch name. A bus entry takes the name at its bus end. Both renderers join on that name, so a click selects the bus and a bus finding lights it.

### Completeness

`external` on a net means the read may not cover it. A complete project walk opens every `Sheetfile`, so the project reader downgrades external to global.

- A sheetless root is trivially complete.
- A `.kicad_sch` read walks too, and downgrades only when its same-stem `.kicad_pro` sits beside it (agni issue 1013).
- A schematic with no project beside it never downgrades, since it may be someone else's sub-sheet.
- The root sheet's hierarchical labels are always external. They continue into a parent nobody read.

With a board present, the board supplies the nets, and the schematic walk still gives sub-sheet components their part types and typed pins, not bare {{ explainable "footprint" }} pads.

## Worked example

A root places `hier_child.kicad_sch` twice, as `amp1` and `amp2`. The child has two resistors, a local `SIG`, a hierarchical `CTRL` and a `VCC` power symbol. The root has `R1`, its own local `SIG`, and a `VCC` symbol with a power flag. It wires amp1's `CTRL` pin to R1 and leaves amp2's unwired.

| net | members | why |
|---|---|---|
| `/SIG` | R1.2 | root local, qualified by the root path `/` and scoped apart from the children |
| `/amp1/SIG` | R101.2 R102.2 | child local, instance-qualified |
| `/amp2/SIG` | R201.2 R202.2 | same file, second instance, second net |
| `/amp1/CTRL` | R1.1 R101.1 | port: parent pin anchor and child hier label share the string |
| `/amp2/CTRL` | R201.1 | port with no parent wire: child side only |
| `VCC` | #FLG01.1 #PWR01.1 #PWR02.1 R102.1 R202.1 | bare rank-0 {{ explainable "rail" }} unifies all three instances, virtual pins dedup |

The child's stray wire gives four dangling diagnostics, each in sheet-frame coordinates with `hier_child.kicad_sch` as its source.

## Verification method

Every KiCad project carries a `.kicad_pcb`, and the board holds the netlist as KiCad resolved it. So any real board is a free reference answer. `make oracle` runs the cross-check, and `readers/kicad/oracle_corpus.baseline` records each net that still disagrees.

{{ includeFile "figures/net-solving-partition.svg" }}

**Compare the PARTITION of pins into nets, never the names and never the counts.** Each tool names an unnamed net in its own vocabulary, `N$37` against `Net-(C104-Pad1)`. A swapped pin pair leaves the count unchanged. The oracle, not the unit tests, caught the mid-span label rule, the endpoint-only pin rule, the `{slash}` escapes, the bus rules and the mirrored pin swap.

**Ask `kicad-cli` rather than reasoning about the format.** Sign conventions, a Y-flip and two composition orders are in play, and a plausible derivation has been wrong more often than not. Build the smallest schematic that tells the cases apart, export a netlist from each variant, and read the answer. Wire stubs at the compass points show where a pin went, and a tap per bus member shows which members crossed.

## How far a walk crosses series parts

A clamp near a connector pin or a pull-up on a bus is reached through series parts. The walk crosses a part only when it is a series pass element (resistor, inductor, ferrite, fuse). A capacitor blocks DC, a diode has polarity, and an active part is not a wire. Each crossing is one hop, and a rule's radius is an electrical claim, not a search budget.

{{ includeFile "figures/net-solving-series-radii.svg" }}

| Constant | Hops | Asked by |
|---|---|---|
| `ProtectionReachHops` | 2 | every protection guard (clamp, fuse, power pin near a net) |
| `SupplyPathReachHops` | 1 | supply-compatibility rules (WS3-028) |
| `PowerPathReachHops` | 3 | the power-entry walk |
| `PullUpReachHops` | 3, or the net's declared reach | the I2C pull-up requirement, the pull-up count rules, and a profile's `missing-pullup` |

**Widening any radius is the silent direction.** A wider protection radius credits distant clamps and turns an unprotected pin into a clean pass.

<details>
<summary>Why each radius has its number</summary>

- **Protection, 2.** A discharge arrives at a connector pin as a fast transient, and every series element before the clamp is impedance the surge pushes through before the clamp conducts. A TVS six resistors away protects what is downstream of itself, not the pin.
- **Supply, 1.** A bead or series resistor between a regulator and its load is ordinary. Voltage does not degrade along the path, so a wider radius makes every part look fed by every regulator. A protection question tolerates distance badly because the surge's effect grows with every element. A supply question tolerates it badly because distance stops meaning anything.
- **Power entry, 3.** A power entry legitimately crosses connector, fuse and bead before the regulator's input node, and asking at 2 stops short of the regulator.
- **Pull-up, 3.** A pull-up directly on the bus is 1 hop, and behind a series isolation resistor it is 2. Past 3 the series resistance is comparable to the pull-up, so the bus no longer returns high in time.

</details>

- A design moves the pull-up radius one net at a time, with `pull_up_reach_hops` in its intent (agni issue 820, [design intent](../../guide/design-intent/)). Every reader of the limit goes through `Model.PullUpReachLimit`, and a failing verdict states the limit it searched to.
- A passing pull-up verdict lists every path within the radius, one per terminating resistor, as `path` terms from `model.RenderRoute` (agni issue 821).
- The walk does not enter a ground, a global net, or a net with more than 16 connections (`maxWalkFan`). Without that guard, a name-only rail such as an EDIF `+5V` turns a pull-up into a doorway to the whole design. `net.bus_like` reads the same definition. The start net is never a stop.
- `agni trace` searches 6 hops by default (`DefaultTraceHops`), and `net.reaches` searches 100. Both are search budgets and wide on purpose.
- `agni trace --from U1.3 --reachable` and `DesignViewService.ReachablePins` list the pins a trace can end on (agni issue 1541). They run the same `ReachToTerminus` walk and list every pin on the reached nets, nearest first. `TestReachablePinsAgreeWithTrace` holds them to trace.

## Walking outwards from a part

`agni walk` and `DesignViewService.WalkDesign` start from a part or a pin and widen hop by hop (agni issue 1339). Hop 1 is the start's own nets, and each later hop crosses the parts on the previous hop's nets. `ListWalkKinds` lists the kinds.

| Kind | Crosses | Stops at | Answers |
|---|---|---|---|
| `series` | the series pass elements a trace crosses, when the part touches two nets | grounds, global nets and fan-outs over 16, as trace does | what a signal passes through |
| `small-parts` | any fitted part with up to four connected pins, capacitors and diodes included | ICs, connectors, rails and grounds | the circuit around a part |
| `all` | every fitted part, 64 new nets a hop at most, with the rest counted | rails and grounds | the raw neighbourhood |

- A refused part is listed once with its reason. Naming it in `through` crosses it on the next ask.
- The `series` walk passes a rail-named node such as `VBUS_PROT`, as trace does. The other kinds stop at a rail, and say so in `ended`.
- A do-not-populate part is never crossed unless named.

A level translator carries one signal per channel. The lexicon's `pin.through_pair` pairs pins by name (`A{n}` with `B{n}`, `SDA1` with `SDA2`), and `Model.ThroughPartner` answers a pin's partner. A walk entering at a paired pin leaves through the partner alone and marks the crossing `paired`. `small-parts` crosses such a part, `series` crosses it only when named in `through`, and `all` ignores pairs. On Jetson, the walk from the pull-up R361 crosses U80 from B4 to A4 alone, onto `I2C5_SDA_1V8`.

### Goal questions from a walk

A request's `goal` asks one question from a net the walk reached (`at`), and reuses an existing engine (agni issue 1340).

| Goal | Engine | Radius |
|---|---|---|
| `pin` | trace's series walk (`ReachToTerminus`) to the pin `to` names, resolved as trace resolves it | trace's, 6 crossings by default |
| `pull-up` | `AllPullUpPathsToRail`, one route per pull-up resistor, as the I2C pull-up rule finds them, and a datasheet's internal pull-up when there is none | the net's pull-up reach, 3 hops by default |
| `rail` | trace's series walk to the nearest rail-named net, crossing zero-ohm links as it crosses any resistor | trace's |

A route runs along the walk's path to `at`, then on to the goal. `TestPinGoalFromAPinStartAnswersAsTraceDoes` holds a pin goal to `agni trace`. The outcome is `routed`, `no-route` with the radius in the reason, or `unresolved` when the goal names nothing. `agni walk` exits non-zero on `unresolved` alone. With no `at`, a pin start asks from its own net, and a part start from its first net that is not a rail, a ground or a global net.

On Jetson the pull-up goal from R361's walk finds R361 itself. Asked from `I2C5_SDA_1V8`, it answers no route, because every pull-up on U80's 1.8 V side is do-not-populate.
