---
title: "Rules and checks"
description: "The evaluation model behind checks: what a rule can express, where it runs, and how the layer is built."
---

A rule asserts that something must hold over a design and reports where it does not. Examples:
every I2C net has a {{ explainable "pull-up" }}, no output pin drives another output pin. A rule
reads the intermediate representation and produces findings. It does not simulate or solve. This page
covers what a rule is allowed to express, where in the pipeline different rules run, and the
model that evaluates them.

## Rules assert, analysis computes

Worst-case tolerance, timing, and signal integrity are analysis, a different kind of engine that
computes quantities. Analysis is kept separate from rules, so the rules layer remains a
query-and-assert system rather than a general compute environment. The two sides differ in what they
do with a quantity. A rule states that a quantity must satisfy a bound and reports where it does
not. Analysis produces the quantity.

The two cooperate without blurring the line. Some rules assert over a quantity that analysis
computes. An inductor's saturation-current margin needs the peak current through it. A capacitor's
{{ explainable "derating" }} needs a {{ explainable "rail" }}'s worst-case maximum voltage. The rule
references that quantity by name, through an interface that the analysis engine fills. The rule
still only asserts and reports and never simulates, so the boundary holds even where a rule and an
analysis compose.

Queries that report are a third surface beside rules and analysis. Some questions are not pass or
fail. Group the bill of materials by sub-circuit and roll cost up against an external supply feed,
for instance. A query reuses the select, traverse, aggregate, and join primitives that a rule uses,
but it emits a table instead of findings. Queries are kept a separate surface, so the rule layer
remains a clean pass-or-fail contract.

## Where a rule runs

A rule is a named check a user wants to fire on a design. Rules do not all run in the same place,
though, and conflating that would leak one format's structure into the shared engine. The split
follows a compiler's stages. Parsing catches malformed input. Name resolution catches duplicate
declarations while building the symbol table. Type checking and dataflow run over the built program.
The rules layer maps onto the same stages.

Where a rule runs depends on whether it can be computed from the final
{{ explainable "netlist" }} IR alone.

```mermaid
flowchart TB
  S["a source file"] --> R["the reader, applying its own format's semantics"]
  R -- "problems the IR normalizes away" --> D["input diagnostics<br/>duplicate ref-des, dangling endpoint"]
  R -- "annotations, not problems" --> F["input facts<br/>power-driven, crosses sheets, net class"]
  R --> IR["the netlist IR"]
  F --> C["the analysis engine"]
  IR --> C
  C --> V["findings, with provenance"]
  D --> V
```

- If **no**, because it needs detail that the reader normalized away, such as the pre-merge
  placements, the raw label set, or the wire geometry, then it is an input diagnostic. The
  reader detects it while building the IR, applying its own format's semantics, and records a
  neutral result. Duplicate {{ explainable "reference-designator" }} is an example. The IR merges
  components by reference designator on purpose, since a multi-unit part is one component with several
  sections, so by netlist time the collision is gone. Only the reader, mid-merge, can tell a
  genuine duplicate from a legitimate multi-unit part. A dangling endpoint is similar, because
  the wire geometry is gone by netlist time.
- If **yes**, because nets, connections, and pin electrical types are enough, then it is an
  analysis check. Output-drives-output, floating input, and
  {{ explainable "decoupling-capacitor" "decoupling" }} presence are examples. These run over the IR
  the same way regardless of source format.

The reader emits two kinds of derived output that are easy to confuse. Input diagnostics are
problems, statements that something is wrong: duplicate reference designator, dangling endpoint,
conflicting net name. They are reportable as findings. Input facts are annotations, statements that
something is so: a net is driven by a power flag, a net crosses sheets, a net has a class. They are
data that a later check reads, not findings. The power-input rule already consumes the reader's
power-driven and external net facts to avoid false positives, so the front end hands an attributed
netlist to the analyzer.

The vocabulary settles as follows. A **rule** is the umbrella term, the thing the catalog and
the viewer track. A **check** is a rule computed by the analysis engine over the IR. A
**diagnostic** is a rule detected by the reader from source structure that the IR normalizes away. A
**fact** is reader-derived data a check reads, not itself a rule. A rule's implementation site is
a tag on it, not a separate catalog.

It follows that a check that cannot be computed from the netlist IR does not belong in the analysis
engine. This split keeps its format-specific judgment out of the rules, a KiCad unit-index
heuristic for example. Detection goes to the reader, the neutral result goes into the design's input
diagnostics, and the reporting rule is thin and format-agnostic. Input diagnostics
therefore run at read time. They exist before any rule is selected, so a viewer or a stats command
can surface them without invoking the analysis engine.

A reader may legitimately contribute nothing. A reader can produce a diagnostic only when its format
carries the needed structure. A dangling endpoint needs wire geometry, which only
schematic readers have. A reference-designator collision needs capture-unit semantics, which a
KiCad schematic has and a flat EDIF netlist does not. An empty contribution there is correct, not
a gap, the same way a board or netlist source yields no dangling endpoints.

This creates a blind spot. A clean run cannot show coverage, because "no diagnostics" is
indistinguishable from "diagnostics this reader cannot observe." Two things pin coverage down. The
first is a labeled corpus fixture. A known-bad design is staged as pending in the expectation
sidecar until the reader can catch it, so the gap is a visible row in the test harness rather than
tribal memory. The second is a source-tool oracle cross-check, which diffs the findings against the
originating tool's own electrical-rule check. Without both, a missed diagnostic is invisible.

## Expressiveness tiers

The set of hardware rules is effectively unbounded, since the design-intent tail is open-ended,
but the machinery that the rules need is bounded. The useful axis classifies rules by the
expressive power that they require, because that power decides the evaluation model.

- **Tier P** is parametric, a fixed, standardized catalog with per-process parameters: geometric
  design-rule checks (clearance, track width, {{ explainable "via" }} and annular ring, courtyard)
  and electrical rule checks (pin-type conflicts, unconnected pins, single-pin nets). The rule types
  are finite, only the values vary. This is config-shaped, not language-shaped.
- **Tier R** is a relational or graph query that selects and traverses the netlist, then quantifies.
  "For every I2C net there exists a pull-up to VCC." "Is this net reachable from
  {{ explainable "ground" }} through only passives," which is a transitive closure. This is the bulk
  of the design-intent tail.
- **Tier A** aggregates, taking counts and ratios over the selections.
  "{{ explainable "test-point" "Test-point" }} coverage of at least 95 percent." "At least one
  decoupling cap per power pin."
- **Tier X** is an external join, bringing in data that lives outside the design, such as an
  approved-MPN list or part parametrics from a spec database. "Every passive has an MPN from the
  approved vendor list."

Tiers R, A, and X together are a Datalog and relational-algebra class with aggregation and external
relations: pattern-match, traverse, quantify, aggregate, join. That is not Turing-complete and not a
general programming language. That bounded ceiling makes a declarative rules layer feasible.
Anything that needs real computation is analysis, by the boundary above.

{{ includeFile "figures/expressiveness-tiers.svg" }}

For orientation, each tier has mechanisms that fit it. A fixed parametric catalog covers Tier P.
KiCad's `.kicad_dru` text rules cover Tier P and some of Tier R. Datalog with transitive closure is
a natural fit for Tier R and its aggregate variants. Policy languages such as Rego, and
constraint-unification languages such as CUE, cover parts of the same space. The design does not
adopt an external engine for these, for reasons in the evaluation model below.

## How a rule gets written

The tiers above classify a rule by the machinery it needs, and that machinery decides the evaluation
model. A second axis is independent of that one. It is the FORM a rule is authored in, and it
decides who can write a rule at all. A Tier R rule can arrive as Go, as datalog, or as a line of
YAML, and the catalog cannot tell which once it has run.

`check.Rule` is the primitive. Everything below compiles to one and reaches the catalog as a
`check.RuleSource`, the only thing the catalog accepts.

| Shape | Who writes it | Changes | Compiles via |
|---|---|---|---|
| Go | an engineer on the engine or an extension | at build time | a `check.Rule` value, directly |
| Datalog | an engineer, for a question with a set-of-tuples answer | at build time | `query.RuleFromQuery` |
| Interface profile | an architect, shared across boards | rarely | `profiles.Compile` |
| Design-intent declaration | a hardware engineer, per board | every board | `intent.Compile` |

The last two let the engine be extended without a Go toolchain, and each exists as a file because of
who holds the knowledge. An EE describing CAN should not have to open a Go file. A rail's declared
current draw comes off a power budget. If stating one required a rebuild, the whole design-intent
tier would be out of reach of the people who own the number.

Two consequences look like accidents until you see the axis.

**The shipped profiles are authored in the same YAML you would write.** They are embedded files
under `stdlib/profiles/builtins/`, parsed at init. Nothing about a built-in is privileged, so an
overriding profile is a supported act rather than a hack, since yours replaces one written the same
way.

**There is no built-in intent, and that absence is deliberate.** A generic statement of what a board
should contain says nothing, and a rule that enumerated its expectations FROM the design would always
pass. So every intent rule iterates the declaration and probes the netlist, never the reverse, and a
design run with no declaration leaves those items not-automated rather than silently clean.

This is [C29](https://github.com/panyam/agni/blob/main/CONSTRAINTS.md) one layer up, and the
argument transfers whole. There, the fact tuple is the primitive and no query engine owns it,
because a shape that owned the tuple would make its limits everyone's limits. Here, the rule is the
primitive and no authoring shape owns it, for the same reason. Datalog cannot express a path
question at all, and `check.Spec` answers per-entity questions with no fact base. A catalog built
around either would foreclose the rules that need the other.
[C30](https://github.com/panyam/agni/blob/main/CONSTRAINTS.md) states it, and `deps_test.go` watches
the arrow in both directions.

A new shape is therefore a package that compiles to rules and registers a source. It is never a new
field on `Rule`, a new case in the catalog, or a second thing a catalog can hold.

## What runs now, what waits

- On the netlist IR today: electrical rule checks and the connectivity, attribute, quantified, and
  aggregate rules of Tiers R and A.
- On the board tier today: the first geometric design-rule class runs over the board geometry. It
  covers track width, hole size, annular width, and copper clearance. It is gated, so a netlist-only
  design reports the copper rules as unavailable rather than silently passing. Thresholds are
  fabrication-capability floors, and per-design values are rule parameterization. Two structural
  notes came out of this. Per-net threshold rules are ordinary rules over the set of board nets.
  Clearance is a pairwise cross-entity join that the rule language deliberately does not express, so
  it is still the catalog's one purpose-built Go rule until more rules of that shape justify adding
  the vocabulary. Its cost is a tripwire, roughly 0.7 ms at corpus scale of 400 segments, 16 ms at
  2000, and 380 ms at 10000.
- Later: the remaining design-rule classes (pad and zone clearance, edge and silk, hole-to-hole,
  courtyard) need pad-shape and zone-fill facts, and external joins (Tier X) beyond the datasheet
  layer, such as an approved-vendor list, need a parts data source. Both are additive, and the
  evaluation model does not change to accommodate them.

This list once waited on several rules that have since shipped: `test-point-coverage` on the pure
netlist, `led-polarity` for diode orientation once pin polarity roles were added, `cap-voltage` for
capacitor voltage derating from the [parameter layer](../datasheet-layer/), and
`io-map-pin-mismatch` with its three siblings for IC pin-mapping against a declared map. The rest,
by what each waits on:

- Buildable now on the pure netlist: signal-net naming conventions beyond `diff-pair-naming`,
  transmit and receive connection-role compatibility, and the ordering variants of the ESD and
  protection rules, now that `net.reaches` binds a hop count.
- With the parameter layer: logic-level input versus output margin, and passive value versus
  recommendation. These are the Tier-X category, a rule that proves a margin from datasheet data.
- Touching analysis for an input only: inductor saturation current versus peak current, cap voltage
  versus a computed rail maximum. The assertion is still a rule, and the analysis engine supplies
  the number through a named fact.
- Not rules at all: BOM-cost-by-application and similar partition, aggregate, and join reports are
  queries, the same primitives with tabular output and no pass or fail.

### Source-format capabilities

One gate keeps the copper rules unavailable on a netlist-only design. Besides the board and
parameter tiers, it also covers a third axis, source-format capability (WS3-096). Some rules infer a
defect from the absence of a construct, and some sources cannot express that construct. Such a rule
declares the capability it needs in `Rule.RequiresCapability`. A review over a design that lacks the
capability reads that item as not-applicable with a reason, rather than as a silent pass. Without
the gate the rule still produces no findings there, and a report cannot tell that from a clean pass,
so the requirement is declared rather than inferred.

| Capability | Present when | Missing on | Rule that needs it | Queryable twin |
|---|---|---|---|---|
| `design.types_power_out` | the format types power-OUTPUT pins, so a rail's driver is visible | EDIF (INPUT, OUTPUT and INOUT only), IPC-2581 and an Allegro board (no pin electrical types) | `power-input-not-driven` | `design.types_power_out`, also a spec fact |
| `nc_channel` | the design can mark a pin intentionally open, by a NO_CONNECT pin type, a no-connect flag (the net's `no_connect` attribute) or a net name in the `no_connect` vocabulary | EDIF netlists | `unconnected-pin`, `power-pin-mistyped` | `design.has_nc_channel`, spec fact `design.nc_channel` |
| `netclass` | nets carry tool-assigned net-class membership (WS3-105) | EDIF and IPC-2581 unless a declared `.kicad_pcb` companion's project assigns classes (agni 1107), a `.kicad_sch` or `.kicad_pcb` with no same-stem `.kicad_pro`, and a KiCad project that declares no classes | any rule scoped by net class | `design.has_netclass`, also a spec fact |
| `netclass_defs` | the design declares what a class routes at, its clearance, track width and via sizes (WS3-111) | everything `netclass` is missing on, plus a project that assigns classes and defines none | `netclass-track-width`, `netclass-via-drill` | `design.has_netclass_defs` |
| `ref_des_collisions` | the READER looked for duplicate reference designators | EDIF, gEDA, xschem | `duplicate-ref-des` | `reader.supplies("ref_des_collisions")` |
| `junction_taps` | the READER examined wire ends landing on wire bodies and recorded both halves | every format except KiCad | `wire-no-junction` | `reader.supplies("junction_taps")` |
| `dnp` | the READER kept its format's own do-not-populate flag, so a part with no DNP mark is fitted (agni issue 1964) | every format except a KiCad schematic, a KiCad board from version 20230410 on, and an IPC-2581 file with a BOM, whose `populate` flag it reads (agni issue 1970). A KiCad 7 board predates the footprint flag | every rule that reads `component.dnp`, whose credit passes note an assumed fit without it (agni issue 1944) | `reader.supplies("dnp")`, spec fact `design.supplies_dnp` |
| `named_rails` | some net carries a named-rail mark, which is a declared rail or ground role (a reader writes it from a power symbol, power port or POWER net class), a power flag, or a global or external label on a rail name (agni issue 1958) | a plain EDIF netlist, and any design that marks no rail | `bulk-cap` | `design.has_named_rails`, and `net.named_rail` per net |

The eight fall into three kinds, and the kind decides where the gate looks. `design.types_power_out` is a
property of the format's grammar and is decided from the source format alone. `nc_channel`,
`netclass`, `netclass_defs` and `named_rails` are properties of the design's CONTENT, so a KiCad project with no
classes lacks `netclass` as surely as an EDIF netlist does. `ref_des_collisions`, `junction_taps`
and `dnp` are properties of the reader's implementation, so they are declared per read in
`InputDiagnostics.supplied`, because only the reader knows whether it looked. `reader.supplies`
lists every name a read declared, so a query can gate on one as a rule does.

A reader without `dnp` makes every part read as fitted. A house field named DNP still reaches
`component.dnp` on any format whose reader keeps properties, but the reader cannot say it looked
for one. A credit rule, such as a pull-up walk, then counts a part the assembly never places. The
step-down shapes never fire without DNP, so their rules judge the net, which errs toward a finding.

Only a pass can be wrong this way, since a missing flag adds credit and never removes it. So on a
read without `dnp`, a pass from a rule that reads `component.dnp` keeps its outcome and gains a
witness term labelled `fitted`. The term names each part the proof credits, such as "assumed for
C1, since the format carries no do-not-populate flag" on an EDIF crystal's load capacitor (agni
issue 1944). A KiCad schematic carries the flag, so its passes carry no such term. Turning those
passes inconclusive would gate nearly every credit pass on EDIF, Altium, OrCAD and Allegro, the
design-wide gate agni issue 88 removed. `TestARuleThatAsksIsFittedReadsDNP` holds every rule that
asks `Model.IsFitted` to declare `component.dnp`, so none credits a part without the note.

An Allegro board supplies both from its physical constraint sets (agni issue 1359). Each named set
is a class with its minimum track width, and a net is in the set its own field names, or else the
set its match group names, which is where Allegro puts a differential pair's set. A net that names
no set takes `DEFAULT`. The narrowest width any set allows becomes the board's own minimum, so
`track-width` holds the board to it rather than the 5 mil floor (agni issue 1432). The sets also
hold a clearance and a pair gap, which are not read yet, because no file the gate reads says which
word is which.

`netclass_defs` is separate from `netclass` on purpose. A KiCad project's `net_settings` carries
membership and definitions in independent blocks, so a project can assign nets to a class it never
defines. A declared-versus-actual rule needs the LIMIT. If the rule were gated on membership, such a
project would run it over zero comparisons and report a clean pass.

`junction_taps` gates on the JOINED half of the diagnostic rather than on the diagnostic as a
whole. A reader could record the silent taps without the joined ones. The KiCad reader did exactly
that until agni issue 420, and the considered set must not claim coverage that the reader did not
have.

<details>
<summary>Why a capability can depend on the reader</summary>

The axis exists because of `duplicate-ref-des`. That rule IS a reader diagnostic, so on a reader
that never computed it the rule finds nothing, and a clean design looks exactly the same. It read as
passing on four of five formats until the declaration existed (agni issue 309). A rule whose entire
subject is a reader diagnostic should declare the matching capability.

</details>

### Parts marked do-not-populate

A design can mark a part do-not-populate, with KiCad's `dnp` flag for example. The part is still in
the netlist, because its footprint and its nets are real and a later build may fit it. The mark
changes what a rule may CREDIT the part with. Suppose a rule counts a part as doing something
electrical, such as a resistor pulling a line up. That rule asks `Model.IsFitted` first, since an
unfitted part does nothing. Since agni issue 938 it is asked by the pull-up walks behind
`i2c-pull-up`, the split-rail and redundant-pull-up rules, the interface profiles and the coverage
panel. A DNP footprint is often the alternative of an assembly option. Picture a camera line pulled
to 1.8 V by one fitted resistor, beside a DNP resistor to 3.3 V. Counting both read as a line pulled
to two rails.

The same question applies wherever a part is credited, and since agni issue 961 every crediting rule
asks it. The reach walk crosses no unfitted part, so a 0 Ohm option link left out is no path.
Everything built on the walk inherits that: the TVS and ICESD reach, the power path, the bias and
pull-up walks, `net.reaches` and `net.route`. A capacitor marked DNP decouples nothing for
`decoupling-present`, `bulk-cap` or `crystal-load-caps`. A query says the same thing with
`not component.dnp(?r)`. The ESD profile and the datalog twins use it to leave an unfitted clamp or
capacitor out.

Crediting alone breaks a circuit left unfitted as a whole. On Jetson, the Tag-Connect JTAG
translator is all DNP, including the connector, the translator, its capacitor and both resistors.
Once its capacitor no longer counted, `decoupling-present` and `bulk-cap` failed its rail, and
`esd-protection` failed its reset line. So #961 changed what some rules credit, and those rules also
leave out a net with no fitted part (`check.Unpopulated`, the `net.unpopulated` spec fact).
`decoupling-present` also asks for a FITTED supply pin.

Only a test point keeps its credit. The probe touches its pad, which is copper on the
bare board whether or not anything is placed there, and a pad-only test point is marked DNP for exactly
that reason. Every test point on the RoyalBlue54L Feather seed is a `TestPoint_Pad` footprint marked
DNP, so leaving them out turned its four uncovered rails into a board with no probe convention at all.

A rule that BLAMES a part judges no unfitted one either (agni issue 1082). Some rules judge a part
on the assembled board, such as its own rating or an LED's orientation. They are wrapped in
`check.OnFittedParts`. The wrapper makes any verdict naming an unfitted part, or a pin of one, not
considered, and says which part. It is opt-in, because a rule about a part can matter when the part
is not fitted. Two unfitted parts sharing a reference designator are still a netlist defect.
`floating-input` counts the assembled board, so an input whose only pull is unfitted is alone on its
net and fails. A connector counts there whether or not it is fitted, since a board shipped with its
header loose marks the header DNP and its pads are still the board's interface.

### A rule steps down on a shape it recognises

Some nets look like a rule's subject and are not. A USB-C shell tied to ground through a capacitor
carries nothing ESD can damage. A SIC431's `12V_VDD` pin is named like a rail and is the part's own
bias supply. A rule checks for such a shape before it judges the net. On a match most rules answer
not-considered, and the reason names the parts the shape found. A few leave the net out of their
scope instead. None answers pass, since the shape says only that the netlist cannot settle the
question.

Each shape is a Go helper. A rule reads it, and so does the rule's declarative twin, through a Spec
fact or a registered function. [Circuit shapes a rule steps down on](../../build/circuit-shapes/)
lists them, with the board each came from, the rules that read it and what still counts against it.

### Pins marked no-connect

A schematic can mark a pin no-connect, as KiCad's X on a pin does. The mark is the designer saying
the pin is unused, and the KiCad reader keeps it as the net's `no_connect` attribute. Some rules
demand something of a net, such as a pull-up, a driver or a capacitor. Such a rule asks
`check.DeliberatelyOpen` first, and reports a net whose only pin is marked as not considered (agni
issue 1244). The pin's own name still
reaches the net through KiCad's stub name, so an unused `SDA` pin used to read as an I2C bus with no
pull-up. A marked pin that is also wired to another part is a design error rather than a statement,
so `DeliberatelyOpen` holds only for a net of one connection, and the rule still judges a wired one.
`single-pin-net` reads the wider `check.IntentionallyUnconnected`, since a stub is the very thing it
asks about.

## The evaluation model

Rules evaluate over the neutral IR, producing findings tied to provenance so each violation
points back to a place in every affected revision, the same posture as the [semantic
diff](../semantic-diff/). That makes rules format-agnostic and review-integrable.

The layer was built library-first, in two phases. Phase 1 is the rules library in Go below. Phase 2
was planned as a rule DSL, and it arrived as the datalog, interface-profile and design-intent shapes
in [How a rule gets written](#how-a-rule-gets-written), each compiling to a `check.Rule`.

### A rules library in Go

Phase 1 is an embedded rules library. Rules are Go predicates over the IR that emit provenance-tied
findings, built on a small set of query primitives: `select`, `traverse`, `forEach` and `exists`,
`count`. Phase 1 exists to validate the primitives and the starter rule set against real designs
before committing to any syntax.

The rule shape carries a deliberate split. The engine acts on a few fields, and only those are
typed. They are the rule's name, severity, the facts it reads, its evaluation function, and the
prose that describes it. Everything classificatory, such as category, tier, and any
provider-defined axis, lives in an open string map. Classification is data, not columns. So a rule
can add its own axes with no change to the core, whether it comes from an operator, from a later
DSL, or from an integrator embedding the engine. A browsable catalog can group and filter by
whatever tags are present.

Availability derives from what a rule reads, not from a stored flag. Say a rule reads a fact whose
provider layer is absent, such as a datasheet parameter before the parameter layer is loaded. That
rule reports as unavailable. That keeps a green "no findings" distinguishable from "never
ran." When the missing layer arrives, the same rule becomes available with no change to its code.
`ListRules` answers availability for a design by asking the same gate a run asks, of the same
model without its board. So the viewer selects from exactly the rules that a run of that design
runs, with the source-format capabilities above included (agni issue 950).

The catalog is composed from sources rather than being a global. A rule source yields rules, the
built-ins are one source, an embedder's Go suite is another, and the datalog, profile and intent
compilers are others. The built-ins keep bare names and every other source is namespaced, with the
source stamped as a tag so a suite can be selected as an ordinary facet. A name collision after
composition is rejected at wiring time rather than shadowing silently. An overlay in a separate
module registers its own suite through a process-global registry, so the engine's CLI and server
pick it up with no rewiring.

Findings carry their subject kind, whether the subject is a net, a component, or a pin, so a
consumer can group and highlight by entity instead of guessing from a string.

### A rule is a value

Phase 1 gained a second authoring form. A rule body can be a small tree of the query primitives
over named facts, evaluated by a tiny interpreter, instead of a Go closure. The typed core of the
rule is unchanged. The value form supplies the evaluation function, and it gives four things.

- Rules become data, inspectable and serializable. Phase 2 stops being a rewrite. The DSL
  parser's job is to produce one of these values, and the interpreter is already the runtime.
- Metadata is derived from the body. A value-built rule's declared reads and primitives are
  computed from what it actually does, so they cannot drift from the rule.
- Go is still a primitive, but not the whole rule. A call node invokes a registered Go function by
  name, so a multi-clause heuristic can be written in Go without making the whole rule opaque. A
  datasheet-joined rule or an integrator uses this escape hatch for the awkward ten percent.
- Optimization has one entry point. The interpreter resolves every fact through a `Model` interface,
  never the raw IR. Storage and indexing questions therefore have one answer. The naive
  implementation uses precomputed maps and linear scans, and an indexed fact base can replace it
  without any rule noticing.

The original rules carry both forms. The Go evaluation is canonical. A parity test holds a
declarative twin to it, with identical findings over every fixture, and a metadata check confirms
that the hand-written reads and primitives equal the derived ones. Writing those twins served as the
acceptance test for the primitive set. Every rule fit the tree plus a handful of Go helpers, and
none needed a new primitive.

<details>
<summary>Which rules get both forms, and what the second form costs</summary>

What a twin checks decides which rules get both forms. For the soaked original rules the Go side was
an oracle, so their twins are the interpreter's standing regression suite and they are kept. For a
new rule on proven vocabulary, a Go twin is a second guess by the same author. That is weaker
evidence than the fixture pair that every rule ships anyway, so a new rule is value-only. A new rule
that introduces interpreter vocabulary ships with a Go twin as a bring-up reference until that
vocabulary has more users.

The two forms are close in cost. On a synthetic 2000-net design the Go closures run in about
1.6 ms and the interpreter in about 8.7 ms. Both are far below interactive thresholds, so the
value form is affordable. The benchmark pair is the standing evidence for when an indexed fact
base would justify its complexity.

</details>

## The fact base and querying it

A rule declares the facts it reads. The model exposes a vocabulary that includes the entity
selections (nets, components, and the part-type pin set), the reader input diagnostics, pin
direction, net membership, per-pin net identity, component class, pin role, and the design-level
channel that records whether a source can even express "intentionally unconnected." That last fact
gates the per-pin absence rules, so they report nothing on bare netlist exports. There, absence of a
connection does not mean the pin was left unconnected on purpose.

Two derived facts encode judgment that a raw netlist does not carry. `component.class` classifies
each placed part into a stable device class such as resistor, capacitor, diode, TVS, connector,
crystal, IC or transistor, or unknown when nothing establishes one (`model.ComponentClasses` holds
the full vocabulary). No format states it as source data, so it is derived at ingestion. The
derivation starts from the reference-designator prefix. Part-type text and value refine it, and so
does the part's spec when a datasheet corpus is loaded. The result is stored as
`ir.Component.device_classes`, with each tag's evidence tier. `pin.role` classifies a pin as anode,
cathode, gate, source, drain, power, or ground from its name within the component's device class, so
an IC's "K" pin never reads as a diode cathode. Pin electrical direction, by contrast, comes from
the source library and is unreliable across formats. Some libraries type a passive's pins as inputs,
and diode terminals arrive typed as inputs too. A direction-based rule therefore gates on class and
role rather than trusting direction alone. That gate removes a whole family of false positives.

The declared reads are materialized as named, typed, provenanced relation tuples. A rule asserts
over those tuples, and an engineer's ad-hoc search queries over the same tuples, so rules and search
share one set of relations. Each relation names a subject, an object, an optional numeric value for
range and compare, and a citation that is never empty, since a fact you cannot cite is not
verifiable. The projection is derived and regenerated on demand, never a second authoritative store,
and a design read without a seeded datasheet set simply yields no parameter facts.

The `core/query` package is agni's adapter over the `jaala` datalog engine. It runs ad-hoc queries
over these relations, and every answer carries the provenance of the facts that produced it. The query
language is a small declarative Datalog rather than relational algebra, because circuits are
graph-structured and the core queries are transitive closures, and because a declarative query says
what, not how, so the evaluator behind it is swappable. The shipped fragment is conjunction and
comparison, a built-in bounded transitive closure, stratified negation, aggregation (count, min,
max, sum, list, each optionally `distinct`, with `having` filtering the groups), string predicates
(`str.contains`, `str.prefix`, `str.suffix`, `str.glob`, `str.match`), and user-defined recursive
rules evaluated to a stratified fixpoint. An overlay can register its own relations and predicates,
filters or generators over the design, so a private house database becomes a first-class query
relation with no change to the evaluator.

The datalog engine imports only the Go standard library, so it builds for WebAssembly as well as
running on the server. The command form prints answers with provenance:

```
$ agni query regulator.fires.kicad_sch --datasheets seed/ \
    'component.mpn(?r,?m), param.max(?m,"VIN",?vmax), component.net(?r,?n), net.max_voltage(?n,?rail), ?vmax < ?rail => ?r, ?m, ?vmax, ?n, ?rail'
r   m       vmax  n     rail  provenance
U1  LM1117  20    +24V  24    …/regulator.fires.kicad_sch ; datasheet "SNOS412Q …" page 4, "7.1 Absolute Maximum Ratings"
```

The evaluator joins relation tuples without caring which IR tier produced a fact, so a tier
becomes queryable by adding projectors. The board tier does exactly this, exposing per-net track
width, via drill, and layer, so a single cited query can span board, netlist, and datasheet at
once, for example finding a net routed thinner than 0.25 mm that carries a part rated for high
current.

The drawing tier works the same way (agni issue 2591). `component.sheet`, `net.sheet` and
`pin.sheet` project the sheets a `check.Drawing` names for each entity. The service attaches one to
the model with `check.WithDrawing`, from the sheet index a finding's badges read, and only for a
query whose `query.Calls` names one of the three. A check run attaches none, so `check.Available`
reports a rule reading the drawing tier not applicable there.

## What the kernel cannot do, and what is actually slow

A rule body is already subgraph matching. A conjunctive query over a labelled graph is graph pattern
matching, and the pull-up check is a three-node, two-edge pattern. So the open questions are which
specific things are missing, and whether the evaluator can handle the load if more rules move out of
Go and into queries. Both halves were measured rather than argued.

### Bounded repetition is solved, and what remains is migration

Plain datalog gives unbounded transitive closure through recursion, but says nothing about distance.
Circuit questions keep needing distance, because protection questions are all bounded, such as a
clamp near the pin or a series element within two hops. The fix is shipped. `net.reaches` takes
an optional third argument binding the exact number of crossings, so a radius is written

```
net.reaches(?n, ?rn, ?h), ?h <= 2, component.net(?t, ?rn), component.class(?t, "tvs")
```

and not `net.reaches(?n, ?rn, 2)`, which means exactly two crossings and silently skips a part sitting one
away.

**Several Go escape hatches are now redundant rather than necessary.** They are a migration
backlog, not an expressiveness gap. No new syntax makes those rules simpler,
because the syntax already exists.

<details>
<summary>Which Go functions are redundant, and which are not shape problems at all</summary>

The catalog reaches into Go through a small set of registered functions for things the query
language could not say. Five of those functions repeat one shape with a different payload. Each asks
whether there is a TVS, a Zener, a power pin, or a datasheet-rated part within the two-hop series
reach of this net. All of them are expressible in the form above, and the equivalent is already
written down in the fact documentation. The rules that use them have simply not moved.

The remaining Go functions are mostly not shape problems at all. They consult the naming lexicon,
transform strings, or fold over entities. A path operator does not remove them. A survey will
overstate the case if it counts every Go function as evidence for new kernel features.

</details>

### What the evaluator cost, and what fixed it

The interpreter's own documentation says a naive join is sufficient because one design's fact base
is small. That assumption did not survive a real board. These measurements predate jaala's indexed
joins. They ran against synthetic designs bracketing the size of a production industrial netlist
(roughly 4,000 components and 1,600 nets).

| query shape | 100 components | 4,000 components | scaling |
|---|---|---|---|
| flat conjunctive (two atoms sharing a variable) | 12 ms | **15.7 s** | quadratic |
| bounded reach (`?h <= 2`) | 18 ms | **1.4 s** | roughly linear |
| recursive transitive closure | 22 ms | **28.3 s** | quadratic |

Two of those results inverted the obvious expectation.

**The simplest shape was the slowest.** A two-atom conjunction with no recursion and no traversal
cost 15.7 seconds at board scale. Once the first atom bound the shared variable, the evaluator
satisfied the second by scanning every fact of that relation, so the join was an unindexed nested
loop. Nothing exotic was required to hit this, since nearly every rule is written this way.

**The traversal that everyone worried about was fine.** The bounded reach walk was the only shape
that scaled near-linearly, because the walk is fan-bounded by construction.

So measurement, not sophistication, set the order of the work, and both fixes have since merged into
jaala. The evaluator now indexes facts by bound argument position (`datalog/index.go`). That fix
addressed the common case and was the cheapest thing on the list. `addTuple` now deduplicates a
derived tuple with a bucket lookup rather than a linear scan. That fix addressed recursion, a
separate cost with a separate fix. Worst-case-optimal join algorithms are the right answer for
cyclic patterns and were not the first problem, because the query measured above is acyclic and was
already quadratic.

In September 2026, `go test ./core/query/ -bench BenchmarkEval` ran again on one arm64 machine. At
4,000 components the same three shapes took about 0.28 s (flat), 1.25 s (bounded reach) and 0.32 s
(closure). The machine differs from the original measurement, so read those as the new order of
magnitude rather than a precise ratio. The bounded reach walk is now the slowest of the three.

Since jaala v0.1.7, agni evaluates with `SemiNaive` (`query.Default`) rather than `Naive`. `Naive`
is still the engine's reference. `SemiNaive` answers the same rows, and on these three shapes it
costs the same within noise, because each is already written in a good order. It changes a shape
that the table cannot show. It plans each rule body, so a literal runs once its inputs are bound,
whatever order the author wrote, and a derived relation called with a bound argument is derived only
for that value. A rule opening with an unbound `net.reaches` cost 16,066 comparisons under `Naive`
against 694 when guarded first, and 310 either way under `SemiNaive`
(`TestTheDefaultEvaluatorPlansAnUnboundWalk`). On a 1,123-part public sample board, `agni check`
produced the same 18,293 verdicts under both.

The migration in the previous section runs through this evaluator, so the join had to come
first. Moving rules out of Go over an unindexed join would have made the catalog slower
in exchange for making it more declarative.

### Matching is by homomorphism, and circuits usually mean the opposite

Datalog matches patterns by homomorphism, so two variables in a body may bind the same node. Circuit
intent is nearly always injective. A divider's two resistors must be two distinct parts, and a
pull-up's rail must not be the signal net it pulls up. The language has no way to say that, so every
author writes a disequality by hand, and several shipped rules already carry them.

Forgetting one produces no syntax error and no crash, just a silently wrong answer. The profile
compiler now refuses a generated rule in that shape at init (`query.NonInjectiveRules`, WS3-127),
but a hand-written query or rule gets no such check. Drop the disequality from the
interface-presence rule and a single matching signal satisfies "two distinct signals are present",
so an interface reports itself in use on half the evidence, and every completeness check downstream
inherits that. This is the cheapest of the three problems to address and the only one whose failure
mode is a wrong verdict rather than a slow one.

## LLM-assisted authoring

Authoring even a well-designed rule language has a learning curve, and the rules that matter are
held by engineers, not language experts. Natural-language-to-rule translation removes that
barrier. An engineer writes intent in English, "every I2C net needs a pull-up to VCC," and gets a
draft rule.

The safety comes from the division of labor. The model authors the rule, the engine evaluates the
design. The model is used only for structured translation, natural language into a formal rule,
never as the judge. Its output is a verifiable artifact, since the draft must parse, run, and
produce the expected findings on a labeled fixture before a human accepts it. The verdict is
deterministic and the model never enters the evaluation path. This is the opposite of a model
judging the design directly, where the result cannot be proven.

Two earlier decisions make this reliable. The bounded expressiveness ceiling is a small, typed
generation target, far cheaper to synthesize into and to validate than free-form code. And the
fixtures close the loop: intent, draft rule, run on a labeled fixture, show findings, engineer
confirms or edits, commit. The committed rule is code, so it is reviewed in a pull request and
diffable. The translation direction runs backward too, turning an existing rule into a
plain-language explanation during review.

## A grammar sketch

This sketch is historical. It predates the datalog, profile and intent shapes that shipped, and
nothing parses it. It shows the syntax that the library was expected to grow into. In it, rules
select over the IR, quantify, and report, with severity and message driving the finding.

```
rule single-pin-net (warning):
  for net N where count(N.connections) < 2:
    report N "net has fewer than two connections"

rule i2c-pull-up (error):
  for net N where N.name matches "SDA|SCL":
    require exists pin P in N.connections
      where P.component.part_type in {"R", "Resistor"}
    else report N "I2C net has no pull-up resistor to a rail"

rule gnd-test-point (error):
  for net N where N.name == "GND":
    require exists pin P in N.connections
      where P.component.footprint_ref matches "TestPoint"
    else report N "GND has no test point"
```

For a software-reader orientation to the hardware terms that these rules use, see the [software
analogy](../../reference/analogy/).
