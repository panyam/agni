---
title: "Ingestion and the neutral IR"
description: "How designs in many formats are read into one neutral representation, and what that representation is."
---

Each EDA vendor spells the same design ideas differently. Agni's readers normalize every format into one neutral intermediate representation (IR), and everything else works from that. This page covers how the reading works and what the IR looks like.

## Many readers, one IR

Agni has one **reader** per format, each reader normalizes into a single **IR**, and writers emit back out of it. LLVM and Pandoc use the same shape.

{{ includeFile "figures/ingestion-and-ir-readers.svg" }}

Entries marked (planned) have no reader yet:

| Format class | Examples | Reader approach |
|---|---|---|
| Binary natives | Cadence Allegro `.brd` (16.6, 17.2); Altium Designer `.PcbDoc` (binary); OrCAD Capture `.DSN` | a binary deserializer over a reverse-engineered layout (inside a Microsoft compound file for Altium and Capture), held to an extract, export or netlist the vendor's tool wrote from the same design |
| Text grammars | EDIF, KiCad s-expr, xschem, gEDA, Telesis; SPICE, IBIS, Touchstone (planned) | hand-written Go parsers |
| XML | IPC-2581 | Go's `encoding/xml` |
| Record/tabular | ODB++ | custom record reader over the job's directory tree, and an XML stream reader for ODB++X (ODX) that fills the same structures |

EDIF was the first reader written, but the IR is named for concepts, not for EDIF's spelling of them.

## The neutral IR's two layers

- **The semantic layer** holds the normalized messages, such as `Design`, `PartType`, `Component` and `Net`. Diff, rules and analysis consume them. An Altium net and a Cadence net look identical here.
- **The fidelity layer** is a `FidelityFragment` list. A lossless reader keeps its raw source there, keyed back to a node by provenance, so a write-back can be byte-for-byte or semantically identical to the input. A lossy-bounded reader leaves the list empty, and the current EDIF netlist reader is one. Every node also carries an `attributes` string map for named properties not yet promoted into first-class fields.

{{ includeFile "figures/ir-two-layers.svg" }}

Provenance spans give lossless reconstruction, a finding that maps to one line of the source, and surgical edits that leave the rest byte-identical.

<details>
<summary>The precedent in programming-language tooling</summary>

Programming-language tooling does the same with full-fidelity syntax trees, such as Roslyn's red-green trees, rust-analyzer's `rowan` and tree-sitter CSTs. There a concrete layer retains everything, including ordering, trivia and fields not modeled, beside the clean semantic view that analysis uses. The normalized layer abstracts detail away, and the fidelity layer keeps that detail.

</details>

## Two tiers of maturity

| Tier | Messages | Status |
|---|---|---|
| 1, netlist | `Design`, `PartLibrary`, `PartType`, `Pin`, `Component`, `ComponentSection`, `Net`, `Connection`, `Sheet` | Frozen. The EDIF reader exercised it on a real 3980-component board. |
| 2, physical | `Footprint`, `Layer`, `Stackup`, `Constraint`, `BomLine` | Provisional in the proto. IPC-2581 fills `Footprint`, `Layer`, `Stackup` and `BomLine`, and the KiCad board reader fills `Footprint` and `Constraint`. Names and shapes may change until a second reader agrees on them. |

## Neutral vocabulary

Where the IR name differs from EDIF's word, EDIF's word is format-specific:

| IR name | EDIF term | Why not EDIF's word |
|---|---|---|
| `PartLibrary` / `PartType` / `Pin` | library / cell / port | Only EDIF says "cell". KiCad, IPC-2581, and ODB++ do not. |
| `Component` + `ComponentSection` | one `instance` each | A ref-des is not unique per instance. Sections keep multi-gate and bank detail. |
| `Connection` | portRef | Neutral: `component_ref`, `pin_ref`. |
| `Provenance.native_id` | rename `&id` | The `&id` is one *kind* of native id, not the universal key. |

## The domain in plain terms (for software readers)

| Term | Programming analogy | Identified by |
|---|---|---|
| **Component**, one physical part placed in the design | an object instance | **ref_des** (`R1`, `U3`) |
| **PartType**, the kind of part | the class | `name` |
| **Pin**, a connection point on a part | a port | **designator** (`1`, `2`, `A7`) |
| **Net**, pins that are all one electrical point | a wire with many endpoints | `name` |
| **Footprint**, the copper pads a part solders to (provisional) | | `name` |

The IR takes logical structure from the **schematic** and exact connectivity from the **layout**.

## The IR as a graph

The IR has a **containment** tree of nodes, plus **cross-references** by stable key. The cross-references make it a {{ explainable "netlist" }}. The proto is the source of truth for the schema.
**Containment** (what owns what):

- `Design`
  - `PartLibrary`\* → `PartType`\* → `Pin`\*     : the definition side
  - `Component`\* → `ComponentSection`\*         : the placed side (sections = units)
  - `Net`\* → `Connection`\*                     : connectivity
  - `Sheet`\*                                    : logical page refs (geometry is a sidecar)
  - `Footprint`\*, `Layer`\*, `Constraint`\*, `BomLine`\*: physical tier (provisional)
- Cross-cutting on **every** node: `Provenance` (source locator) plus an `attributes` map. `Design` also carries the `FidelityFragment` list.

**Relationships** (who references whom, and by which key):

```mermaid
erDiagram
    Design ||--o{ PartLibrary : contains
    PartLibrary ||--o{ PartType : contains
    PartType ||--o{ Pin : defines
    Design ||--o{ Component : places
    Component ||--o{ ComponentSection : "units"
    Design ||--o{ Net : has
    Net ||--o{ Connection : joins
    Design ||--o{ Sheet : has
    Design ||--o{ Footprint : "has (provisional)"

    ComponentSection }o..|| PartType : "part_ref -> name"
    Connection }o..|| Component : "component_ref -> ref_des"
    Connection }o..|| Pin : "pin_ref -> designator"
    Component }o..o| Footprint : "footprint_ref -> name"
```

Solid edges are containment, dashed edges are references by key. The reference keys are always the **semantic** identifiers (names, designators), never the native id.
| Reference (field) | Targets | Meaning |
|---|---|---|
| `ComponentSection.part_ref` | `PartType.name` | which part definition a section instantiates |
| `ComponentSection.library_ref` | `PartLibrary.name` | that part's library |
| `Connection.component_ref` | `Component.ref_des` | which component a pin sits on |
| `Connection.pin_ref` | `Pin.designator` (on that component's `PartType`) | which pin |
| `Component.footprint_ref` | `Footprint.name` | physical package (provisional) |

The [geometry sidecar](../geometry-and-rendering/) joins by the same keys. A placement's `ref_des` joins to `Component.ref_des`, a wire's `net` to `Net.name`, and a pin point's `port_ref` to `Pin.designator`.

## A voltage divider in the IR

Two resistors in series run from an input to {{ explainable "ground" }}, and the midpoint is a divided-down output.

{{ includeFile "figures/ingestion-and-ir-divider.svg" }}

Follow any `Connection`'s `component_ref` and `pin_ref` and you reach one pin of one component.

## One physical part, several sections

A 74LS00 is one 14-pin chip holding four NAND gates. On the board it is **one** part, `U1`, and logically it is four gates. The IR models it as one `Component` `U1` with **four** `ComponentSection`s, index 0 to 3, each with `part_ref → 74xx:74LS00`.

A {{ explainable "reference-designator" "ref-des" }} is not unique per section, so `Component` groups the sections. Sections may reference different `PartType`s. Diff compares the *set* of part references over sections, so section order causes no false positives.

## Provenance and identity

`Provenance{ source_file, Span span, native_id, native_id_kind }` is a neutral locator. `native_id_kind` names the id's kind (`edif-rename-id`, `kicad-uuid`, `ipc2581-xpath`, and so on). A native id is **not** stable across exports. EDIF regenerates its `&id` on every export.

The stable key for cross-revision diff and for the geometry join is always the semantic key (ref-des, net name, pin designator). Matching on a native id would report the whole design as changed on every export. `Span` holds a byte offset and length plus a line and column, for lossless reconstruction and surgical edits. The EDIF s-expr reader does not populate byte offsets yet.

### Placeholder designators

**A semantic key can be absent while still being present.** Before annotation, every unassigned part carries a placeholder: `R?`, `C?`, `REF**`, or a partly-assigned `C?1845`. That string is annotation *state*, not a name.

{{ includeFile "figures/ingestion-and-ir-placeholders.svg" }}

- `internal/refdes.IsPlaceholder` is the single definition. It has its own package because readers and `core` cannot import each other.
- Consumers **decline** rather than merge. The check model does not assert pin uniqueness over `(R?, 1)`. On one export 176 resistors shared that key.
- Two symbols reading `R?` are not a `reader.ref_des_collision`, whose remedy of renaming is wrong before annotation.
- A reader that keeps unannotated parts must report them through `internal/refdes.Unannotated`. By the time the IR reaches a rule they look like ordinary parts.
- `orcad` and `telesis` keep and list too. A Telesis netlist names a pin as `R?.1`, so it cannot tell two `R?` parts apart. The reader keeps them on one component with a section each, and `refdes.Unannotated` counts both (agni issue 2657).
- **Do not assume a reader groups by designator.** `refdes.Unannotated` groups by designator *before* it walks sections, so its count means the same thing for every format.

<details>
<summary>How far the readers actually diverge, and why repairing the identity is worse</summary>

`kicad` folds every symbol sharing a designator into one component; `geda` folds only when the source says `slot=`, so unslotted duplicates remain separate components with one designator between them; `xschem` does not fold at all. Two unannotated symbols are therefore one component or two depending on the format. The shared predicate exists to remove that divergence, and a reader deriving its own grouping would bring it back.

It is tempting to repair the identity instead and key those parts on their native id, which really is unique. The identity model forbids that, because the id is regenerated per export, so every unannotated part would read as changed on every revision diff. The part has no identity yet, and `unannotated_components` below records that absence.

</details>

## Geometry is a keyed sidecar

Symbol shapes, placements, wire routing and pin coordinates live in a separate artifact, joined to the IR by the keys above at render time. Diff, rules and simulation never carry graphics. Geometry can come from another file than connectivity, such as an EDIF `.eds` schematic beside an `.edn` netlist. The [geometry and rendering](../geometry-and-rendering/) page covers the sidecar.

## Fidelity per reader

"Lossless" is a property of one reader, not a platform promise. Each reader declares what it preserves. An IPC-2581 reader can be lossless. An ODB++ reader is lossless with respect to ODB++. An extractor-based reader is lossy and documents what it drops.

## Input diagnostics

A read can succeed and still be worth complaining about. A reader records what it saw in `InputDiagnostics`:

| Field | What it records |
|---|---|
| `dangling_endpoints` | a wire end touching nothing |
| `wire_endpoints` | every distinct wire end the reader examined, with what it landed on and the sheet instance it is drawn on |
| `no_junction_endpoints` | a wire end dropped mid-span of another with no junction dot |
| `joined_taps` | a wire end dropped mid-span of another WITH something joining them |
| `ref_des_collisions` | one designator claimed by placements that are not sections of one part |
| `unmodeled_buses` | a bus construct recognized but not expanded into member nets |
| `range_labels` | every label spelled with an index range, and whether the format reads it as a bus (agni issue 605) |
| `group_buses` | each KiCad group bus with the nets it carries, for the viewer; no rule judges it (agni issues 939, 1435) |
| `unresolved_symbols` | a symbol file that failed to open, so its placements carry no pins |
| `nets_missing_pins` | while a symbol is unresolved, the nets whose wire end, label or pin is left alone where a lost pin was |
| `resolved_symbols` | a symbol reference that DID open, with the pin count it supplied |
| `unannotated_components` | parts whose designator is still a placeholder |
| `unexpanded_hierarchy` | a hierarchical block (an EDIF sub-cell) whose contents the read did not extract, with its instance count |
| `supplied` | the name of every field above the reader computed, found or not |

They exist so that **silence does not read as coverage.** An unresolved symbol yields a smaller netlist, and connectivity rules pass over the gap. Only the reader knew. The reader records what it observed, and a thin catalog rule turns each record into a finding.

- EDIF contributes no `ref_des_collisions` on purpose. Its multi-gate parts share a designator, and nothing tells that from a duplicate.
- Build the struct **once**. A fresh `InputDiagnostics` per signal drops whatever was recorded before it.
- Declare every field you computed in `supplied`, whether or not it found any (agni issue 309).

```
InputDiagnostics{ RefDesCollisions: nil, Supplied: []string{"ref_des_collisions"} }   // looked, found none
InputDiagnostics{ RefDesCollisions: nil }                                             // never looked
```

{{ includeFile "figures/ingestion-and-ir-supplied.svg" }}

A rule whose whole subject is one diagnostic gates on the declaration, such as `check.CapRefDesCollisions`. Declaring only on a find would make the common clean read ambiguous again.

### A diagnostic that is not a finding

No rule turns `unexpanded_hierarchy` into a finding (agni issue 707), because a hierarchical design is not a defect. The field records a limit of the READ. The EDIF reader scopes extraction to the top cell (WS1-004). `report.HierarchyNote` in `core/report` states that in one sentence for every surface (agni issue 717):

| Surface | Where the note goes |
|---|---|
| CLI | a note on stderr, and `agni stats` adds a count line |
| check run | `CheckDesignResponse.unexpanded_hierarchy`, in the check report header |
| results or review document | `DesignRef.unexpanded_hierarchy`, in the checklist page header |
| summary | `GetSummaryResponse` carries the list and `hierarchy_note` |
| viewer | a strip over the canvas, and the Properties panel lists the skipped cells at design level |

A snapshot can ask for the blocks with `Snapshot.flatten_hierarchy`, or `--flatten-hierarchy` on the CLI (agni issue 718). The EDIF reader then walks from the top cell into every block it places. A block is a cell whose contents hold instances.

{{ includeFile "figures/ingestion-and-ir-flatten.svg" }}

The naming rules for a flattened read:

- A net inside a block can name one of the block's ports, and in the parent another net names that port on the instance. The two are one net, named by its shallowest piece.
- A net that reaches no port keeps its own name when no other net carries that name and its block is placed once. Otherwise it takes the block's instance path (`/A1/MID`). Sheets reuse local and generated names, and joining them by name would merge two nets.
- A part keeps its designator from the file. Parts sharing a designator are sections of one component wherever they sit, since a multi-gate part split across sheets is one part.
- A part reached through a block placed more than once carries its path in its ref-des (`B2/R1`) and in its locator.
- A file with no designators names each part by its instance name. A name used in more than one cell instance takes its block's path (`SA/R1`), and the top cell keeps its own name (agni issue 1105). A multi-gate part split across sheets then reads as two parts, an error a reader can see. Merging two blocks' `R1` would hide one part.

Flattening changes what the design contains. So the choice travels on the overlay into `ReadOptions` and the overlay's identity, and the parse cache keys on it (`TestFlattenedSnapshotIsOneModelAcrossServices`). A design declares it with `flatten_hierarchy: true` in its `design.yaml`. The viewer asks with `?flatten=1`, and the strip's **Read every block** button adds it (agni issue 1102).

Each listed block carries a `reason`, and `report.HierarchyNote` says a different sentence for each:

| `reason` | Meaning |
|---|---|
| `NOT_WALKED` | a top-level read |
| `CYCLE` | a block placing itself stopped a flattened read |
| `FILE_MISSING` | an OrCAD block's own file could not be opened |

`report.FlattenReadsMore`, carried as `GetSummaryResponse.flatten_reads_more`, makes the strip offer its button only for a `NOT_WALKED` block (agni issue 1406). The instance count says how much is missing, as in "SUB holds 212 instances and none were read".

The xschem and gEDA readers walk into every `type=subcircuit` and `source=` block on every read, as KiCad's does (agni issue 134). They name what is inside as lepton-netlist does, `X1/R1` and `X1/N1`, and list only a block whose file could not be opened or that places itself.

### Record what went right, not only what went wrong

A rule reading only a failure list cannot tell a clean design from an unread one. Each failure list has a success list in the same shape, so a rule can count a pass:

| Failure list | Success list | What the success list adds |
|---|---|---|
| `unmodeled_buses` | the same list | it holds every {{ explainable "bus" }} construct seen, and the rule partitions it |
| `unresolved_symbols` | `resolved_symbols` (agni issue 418) | a **pin count** per symbol, so a stale library stub with no pins does not read as resolved |
| `no_junction_endpoints` | `joined_taps` (agni issue 420) | a sheet whose every tap has its dot reports differently from a sheet with no taps |
| `dangling_endpoints` | `wire_endpoints` (agni issue 420) | every distinct wire end, classified by `netgraph.Endpoints` |

<details>
<summary>Why a T-tap is the worst of these silences, and what recovers the set</summary>

A T-tap with no junction dot is drawn as a connection, but the netlist does not have it. So the author, the reviewer and the plot all agree while the board ships with the connection missing. Before this, a sheet whose every tap carried its dot reported the same as a sheet with no tap in it. A format that cannot see wire geometry reported the same again.

The reader had the answer. `splitWiresAt` runs at every junction dot and mid-span label BEFORE the detection pass, so a joined tap is an endpoint of both wires by the time anything looks. Running the same detection once more before the split recovers the set.

</details>

`netgraph.Endpoints` classifies each end by what shares its point, such as a pin, a junction dot, a label or another wire end. `netgraph`'s own `dangling` filters that list, so the two never disagree. Each reader places an end through its own dangling conversion, so an end and a dangle share a frame and provenance. An end names its sheet instance, since one x,y can appear on several sheets. xschem and gEDA record ends only when every symbol resolved.

#### When a symbol does not resolve

`nets_missing_pins` lets the check gate only the subjects a lost pin may change (agni issue 88). `netgraph.LoneNets` finds each point that holds exactly one wire end, label or pin. A reader that leaves the name out of `supplied` keeps the gate design-wide, so a new reader loses nothing by skipping it.

| A lost pin can | What the reader or check does | Ticket |
|---|---|---|
| leave a point holding one wire end, label or pin | lists the net in `nets_missing_pins`, and the check gates it | agni issue 88 |
| rename a net KiCad named after that pin | marks the net `name_from_pin`, and its verdict says the name may change | agni issue 1944 |
| sit on a junction dot, which outlives the pin | KiCad readers list a net whose dot joins two or fewer things near the placement (its farthest visible field plus 2.54 mm) | agni issue 1978 |
| drop a part out of a rule that selects parts by pins | the check states each lost part inconclusive, unless a same-class part kept its pins and the rule left it out too | agni issue 1944 |
| drop a net out of a net rule's selection | the rule declares a `LostSelection`, and the check states the net inconclusive only when that selection could have held | agni issue 1981 |
| leave the selection undecided | the net goes in the inconclusive finding's `undecided` context, with a count | agni issue 1984 |

A `LostSelection` names the pin directions or part classes the rule needs, the fewest pins, and any further test. A lost resistor or capacitor can carry a passive pin only, and any other lost part can carry any direction. `MayHold` says which rejected nets stay undecided. `TestTheUnresolvedGateCoversEveryVerdictALostLibraryChanges` fails on a vanished verdict no cause explains, and on any inconclusive verdict the full read never had.

<details>
<summary>The Glasgow measurements behind these rules</summary>

Glasgow draws 481 wire ends at an x,y that another sheet, or another instance of a reused sheet, also uses. That is why a wire end names its sheet instance.

On Glasgow, TPD3S014's IN and EN pins sit on junction dots. A lost pin drawn where two wires meet leaves no lone point, since KiCad puts a junction dot there and the dot outlives the pin. Losing the symbol now gates `/VUSB` rather than dropping its verdicts (agni issue 1978).

Say a resistor's symbol does not resolve, and a net held an IC's input and the resistor's pin. The net now has one pin, and `nc-pin-connected`, which judges nets of two pins or more, stops stating it. The lossy read cannot say what the lost pins were, but a lost part keeps its class, and a resistor's pins are passive (agni issue 1981).

A lost IC's pin could have been an input or an output, and the read cannot tell which net each pin landed on, since the pin positions were in the lost symbol. So `floating-input` restates a net only when it kept an input pin. Letting a lost IC carry the input would state 27 more `floating-input` verdicts on Glasgow, and add 60 inconclusive verdicts the full read never had. The check names those nets instead (agni issue 1984). A `LostSelection`'s further test can be an I2C name. A net test that reads the net's pins can change with a lost pin too, so `MayHold` exists. The supply rules use a fitted capacitor to ground as their `MayHold` sign, which keeps `/VUSB` when TPD3S014 is lost. `TestTheUnresolvedGateCoversEveryVerdictALostLibraryChanges` sorts every verdict a lossy read of Glasgow stops stating by its cause. On Glasgow every vanished verdict is named, and the finding lists at most 52 nets across all rules for one lost symbol.

</details>

Copy two things when adding a reader:

1. Declare `resolved_symbols` in `supplied` only on the branch that opened a symbol. xschem and gEDA have a no-opener path where the caller asked for a symbol-free read, and declaring there would turn "we did not look" into "we looked and found nothing missing".
2. Keep the resolved and unresolved lists a partition. A reference on both would let a rule report one subject as passed and failed at once. A guard in `readers/formats` checks that a reader recording unresolved symbols also declares the resolved set.

## Tiered writers

The write path has three tiers.

1. **Built-in emitters for open formats.** IPC-2581 and the EDIF netlist ship today, and ODB++, Gerber and KiCad are planned.
2. **The native tool writes its own format**, through its automation API or by importing IPC-2581 or ODB++ that Agni emitted. Agni never emits a vendor's binary.
3. **Community or optional emitters** fill gaps over time.

## Round-trip as a test oracle

For unchanged input, `parse then emit` should be the identity function. Running the real-file corpus through read-then-write catches parser regressions and format churn. It applies only where a reader claims losslessness.

## Two nuances about "lossless"

1. **"Lossless" is relative to the ingestion source, not the native file.** An ODB++ export has already dropped some native detail. Lossless-to-ODB++ is achievable, and lossless-to-Altium-native is not without reading the native file.
2. **Write-back into a native tool goes through interchange or the API**, with provenance carrying surgical fidelity.

## How formats get ingested

Agni puts reverse-engineering a proprietary binary low on the priority list, mostly for legal reasons.

<details>
<summary>The four reasons, none of which is legal advice</summary>

- EULAs typically prohibit reverse engineering. Breaching one risks contract claims.
- Anti-circumvention law applies if any encryption or protection is involved (encrypted SPICE, protected files), a separate and worse category.
- Reverse engineering risks trade-secret and copyright exposure. Clean-room interop has some footing but is jurisdiction-dependent and expensive.
- Procurement review. Aerospace, defense, and industrial buyers run legal review, and a legally questionable ingestion method gets rejected there regardless of actual litigation risk.

</details>

The ingest ordering prefers sanctioned paths, in this order:

1. Official automation API or export (vendor-blessed).
2. Open standards and documented formats (IPC-2581, ODB++ spec, KiCad, Gerber).
3. Official extractors.
4. Community reverse-engineered parsers. Fine for prototyping, but relying on them commercially imports their legal risk.
5. In-house reverse engineering, as a last resort where no sanctioned path exists, and only after a deliberate legal check.

## Archives are folders

Say a fab house sends a board's ODB++ job as `board.7z`, or a colleague zips a KiCad project to mail
it. A zip, a tar or a 7z holds many named files, so agni reads it as the folder it was made from
(agni issue 1591). No reader knows an archive was involved.

{{ includeFile "figures/ingestion-and-ir-archives.svg" }}

`internal/archivefs` does this once for every host. It chooses each archive's decoder from its bytes,
since producers name these files loosely. An encrypted archive fails with an error that says so. A
member named `../x` is read from inside the archive. Three hosts use it:

- `fshost.ExpandArchives` shows each archive in an `fs.FS` as a directory of the same name, nested
  archives included. The browser's drop mount and `agni propose` read through it.
- On the host filesystem, the `Loader` and the server's mount listing follow a path through an
  archive, so `/boards/job.7z/odb/matrix/matrix` opens a member. A record of what a read touched
  stamps the archive file, since its members have no stamp of their own.
- An archive named as a design resolves to the one design inside it, as a folder does, or names
  each design when it holds several. ODB++ also keeps its old shape, an archive file read as the job
  inside it, so `agni check board.odb.tgz` and `Loader.ReadDesign` on an archive still read the job.

A single compressed design file, such as `board.kicad_pcb.gz`, is not an archive, and nothing reads
it yet.

## Guarding against overfitting

Two mechanisms keep the schema from drifting toward the format read most.

1. **The promotion rule** admits a field to the semantic layer only once a *second* format's reader would populate it. Until then it lives in the `attributes` map or the fidelity layer.
2. **Reader reconciliation** checks every new reader's concepts against the cross-format map before it adds fields. A concept the map missed updates the map. A key that recurs in `attributes` across two readers becomes a promotion candidate. A rename updates the proto and the map together.

## Derived fields, and the tiers that fill them

No reader populates a net's role or a component's device class. Roles include a {{ explainable "rail" }},
a ground, and the four that mean "named after a rail without being one" (see
[naming conventions](../../guide/naming-conventions/)). A shared, format-neutral pass *derives* these
fields from the read IR, so every format gets them the same way. The roles are the `ir.Role` enum, so
Go and TypeScript generate the vocabulary from one definition. Datasheet parameters attach at model
construction, after the read. So a derived field is filled by **one pass per evidence tier**, under
two conditions.

1. **The field records which tier established each value.** Each role on `ir.Net.roles` carries a
   `RoleSource`, and each tag on `ir.Component.device_classes` carries a `ClassSource`. A consumer
   can then tell a naming convention from a format's declaration or a datasheet's pin function.
2. **A later tier may only add, never remove or downgrade.** A design read without the datasheet
   tier classifies exactly as it did before that tier existed.

{{ includeFile "figures/derived-role-tiers.svg" }}

The two datasheet instances are `classify.StampClassesFromSpecs` (a datasheet's declared device
class) and `enrichRolesFromParams` (a datasheet's pin functions establishing rail and ground). They
share one rule, including what a duplicate means, in `classify.AddClassTag` and
`classify.AddNetRole`.

{{ includeFile "figures/ingestion-and-ir-derive-order.svg" }}

The Loader runs the datasheet class pass when the read carries a corpus, and `check.Model` runs it
again when handed a corpus the read did not have. The second run is free, since the pass only adds.
The design then carries the answer, so a drawing, a query and a rule read one set. The order lives in
`formats.DeriveDesign`, the configured half of `Loader.ReadDesign`, because a wrong order fails
silently.

<details>
<summary>Classes only a datasheet can establish</summary>

Only a datasheet can tell two classes apart. One is a bare crystal against a ceramic resonator,
where vendor part text is unreliable and the keyword path refuses to guess. The other is an
ideal-diode controller, a FET plus a bias network that no netlist labels. Before the class field
carried a source, the datasheet tier enriched the check model privately. A query then said a part
was a `tvs` while a drawing of the same design called it a diode.

</details>

<details>
<summary>Why a name alone was not enough to find the rails</summary>

Before the datasheet tier, a net was a rail because of its NAME, and the built-in vocabulary is
start-anchored, so a project naming rails function-first had to declare its own lexicon or the engine
could not see its rails. On a real 1700-net board that was the difference between 13 rails and 91,
with no error and no warning. A vendor pin table settles it without consulting any name.

</details>

### Properties

The roles, the classes and the pin roles are also stamped as **properties**, each with a
`PropertySource` (agni 2411). The net `PMIC_IO_3V3` gets `role=rail` and `volts=3.3`. Each property
names its kind (`name`, `declared` or `datasheet`), its origin (`builtin`, `conventions`, a source
format or `datasheet`), a content hash of the lexicon, and the pattern or pin that set it.
`classify.StampProperties` projects them from the fields, as the figure above shows. `net.property`, `component.property` and `pin.property` expose them to queries.
[Names, intent and properties](../names-intent-and-properties/) is the design they start.

A net's name claims come from **assignments** (agni 2412, 2414). The default pack
`core/classify/defaultpack.yaml` writes the built-in vocabularies as assignments, and a project adds
its own. Each claim names its producer, such as `assign:voltage`. The feedback, switching, control and gate-drive assignments override rail
and voltage, so `12V_FB` gets no rail role and states no voltage. The beaten claims stay on the net
with `overridden_by` set, and `net.overridden_property` lists them. `StampNetRoles` stamps the roles
that count, so `IsRailNet` reads the role alone.

## Versioning

`Design.ir_version` and `Design.source_format` are stamped on every document. Proto3 retains unknown fields on parse. With the `attributes` map and the fidelity fragments, that carries data forward across schema changes.

## Caveats

- **Connectivity is in both files.** You draw it in the schematic as wires, and the layout carries it on every pad. The two must agree.
- **The physical tier is provisional.** Treat `Footprint`, `Layer`, `Stackup` and `BomLine` as a sketch until a second PCB-fabrication reader agrees on them.
- **"Same net name" is ambiguous in a diff.** A net that keeps its connectivity but changes name is a *rename*. A net that keeps its name but changes connectivity is a *rewire*. A [semantic diff](../semantic-diff/) tells those apart.
