---
title: "Rules and checks"
description: "The evaluation model behind checks: what a rule can express, where it runs, and how the layer is built."
---

A rule asserts that something must hold over a design and reports where it does not. Every I2C net
has a {{ explainable "pull-up" }}. No output pin drives another output pin. A rule reads the
intermediate representation and produces findings. It does not simulate or solve. This page covers
what a rule may express, where each kind of rule runs, and the model that evaluates them.

## Rules assert, analysis computes

{{ includeFile "figures/rules-and-checks-three-surfaces.svg" }}

Worst-case tolerance, timing and signal integrity are analysis. Analysis computes a quantity, and a
rule asserts that a quantity meets a bound. The rules layer is a query-and-assert system, not a
general compute environment. An inductor's saturation margin needs the peak current through it, and
a capacitor's {{ explainable "derating" }} needs a {{ explainable "rail" }}'s worst-case maximum.
The rule names the quantity, the analysis engine fills it, and the rule never simulates. A query
such as a BOM cost rollup by sub-circuit has no pass or fail, so it emits a table instead.

## Where a rule runs

A rule runs where its input still exists, as a compiler catches each error at the stage that still
sees it. The test is whether the final {{ explainable "netlist" }} IR alone can compute the rule.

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

- **No.** The rule needs detail the reader normalized away, such as pre-merge placements, the raw
  label set or wire geometry. The reader detects it as an input diagnostic. The IR merges components
  by {{ explainable "reference-designator" }} on purpose, since a multi-unit part is one component.
  So only the reader, mid-merge, can tell a real duplicate from a multi-unit part.
- **Yes.** Nets, connections and pin electrical types are enough. It is an analysis check, such as
  output-drives-output, floating input or {{ explainable "decoupling-capacitor" "decoupling" }}
  presence, and it runs the same way for every source format.

| Term | Meaning | Produced by |
|---|---|---|
| rule | the umbrella term, tracked by the catalog and the viewer | either |
| check | a rule computed over the IR | the analysis engine |
| diagnostic | a rule detected from source structure the IR drops | the reader |
| fact | reader-derived data a check reads, such as power-driven or crosses-sheets, and never a finding | the reader |

A rule's implementation site is a tag on it, not a separate catalog. Format judgment, such as a
KiCad unit-index heuristic, goes to the reader, and the reporting rule is thin and format-agnostic.
Input diagnostics exist at read time, so a viewer or a stats command can show them without the
analysis engine.

A reader may contribute nothing, and that is correct. A flat EDIF netlist has no wire geometry and
no capture units. A clean run then cannot show coverage, because "no diagnostics" looks the same as
"diagnostics this reader cannot observe." Two things pin coverage down.

1. A labeled corpus fixture. A known-bad design is staged as pending in the expectation sidecar
   until the reader catches it, so the gap is a visible row in the test harness.
2. A source-tool oracle cross-check, which diffs the findings against the originating tool's own
   electrical-rule check.

## Expressiveness tiers

The set of hardware rules is open-ended, but the machinery they need is bounded. A rule's tier is
the expressive power it needs, and that power decides the evaluation model.

{{ includeFile "figures/expressiveness-tiers.svg" }}

| Tier | Kind | Example | Fitting mechanism |
|---|---|---|---|
| P | parametric, a fixed catalog where only values vary | clearance, track width, {{ explainable "via" }} and annular ring, courtyard, pin-type conflicts, single-pin nets | a config catalog, KiCad `.kicad_dru` |
| R | relational, select and traverse the netlist, then quantify | every I2C net has a pull-up to VCC; a net reaches {{ explainable "ground" }} through only passives (transitive closure) | Datalog with closure, `.kicad_dru` in part |
| A | aggregate, counts and ratios over selections | {{ explainable "test-point" "test-point" }} coverage of at least 95 percent; one decoupling cap per power pin | Datalog with aggregates |
| X | external join with data outside the design | every passive has an MPN from the approved vendor list | external relations |

Tiers R, A and X together are a Datalog class with aggregation and external relations, and not
Turing-complete. That ceiling makes a declarative rules layer feasible. Anything needing real
computation is analysis.

## How a rule gets written

A second, independent axis is the form a rule is authored in, and it decides who can write one. A
Tier R rule can arrive as Go, as datalog or as a line of YAML.

{{ includeFile "figures/rules-and-checks-authoring-shapes.svg" }}

`check.Rule` is the primitive. Every shape compiles to one and reaches the catalog as a
`check.RuleSource`, the only thing the catalog accepts.

| Shape | Who writes it | Changes | Compiles via |
|---|---|---|---|
| Go | an engineer on the engine or an extension | at build time | a `check.Rule` value, directly |
| Datalog | an engineer, for a question with a set-of-tuples answer | at build time | `query.RuleFromQuery` |
| Project rule file | a project, in Datalog inside YAML listed under `rules:` (agni 1713) | per project | `rulefiles.Compile` |
| Interface profile | an architect, shared across boards | rarely | `profiles.Compile` |
| Design-intent declaration | a hardware engineer, per board | every board | `intent.Compile` |

The file shapes let an EE extend the engine without a Go toolchain. A rail's declared current comes
off a power budget, and its owner should not need a rebuild to state it.

- **The shipped profiles use the same YAML you would write.** They are embedded under
  `stdlib/profiles/builtins/`, so overriding one is a supported act.
- **There is no built-in intent, on purpose.** A rule that took its expectations FROM the design
  would always pass. Every intent rule iterates the declaration and probes the netlist. A design
  with no declaration leaves those items not-automated, not clean.
- **No authoring shape owns the rule** ([C30](https://github.com/panyam/agni/blob/main/CONSTRAINTS.md),
  C29 one layer up). Datalog cannot express a path question, and `check.Spec` has no fact base, so a
  catalog built around either would shut out the other's rules. The root `deps_test.go` fails if
  `core/check` imports an authoring shape.

A new shape is a package that compiles to rules and registers a source. It is never a new field on
`Rule`, a new case in the catalog, or a second thing a catalog can hold.

## What runs now, what waits

| Status | Rules |
|---|---|
| On the netlist IR today | electrical rule checks, and the connectivity, attribute, quantified and aggregate rules of Tiers R and A |
| On the board tier today | track width, hole size, annular width and copper clearance, gated so a netlist-only design reports them unavailable |
| Buildable now on the netlist | signal-net naming beyond `diff-pair-naming`, transmit and receive role compatibility, ESD ordering variants using the hop count of `net.reaches` |
| With the [parameter layer](../datasheet-layer/) | logic-level input versus output margin, passive value versus recommendation (Tier X) |
| With analysis supplying an input | inductor saturation versus peak current, cap voltage versus a computed rail maximum, through a named fact |
| Later | pad and zone clearance, edge and silk, hole-to-hole and courtyard need pad-shape and zone-fill facts; an approved-vendor list needs a parts data source |
| Not rules | BOM-cost-by-application and similar reports are queries |

Board thresholds are fabrication-capability floors, and per-design values are rule parameters.
Clearance is a pairwise cross-entity join that the rule language does not express, so it is the
catalog's one purpose-built Go rule. Its cost is a tripwire, about 0.7 ms at 400 segments, 16 ms at
2000 and 380 ms at 10000. None of the later work changes the evaluation model.

### Source-format capabilities

Some rules infer a defect from a missing construct, and some sources cannot express it (WS3-096).
Such a rule declares the capability in `Rule.RequiresCapability`, and the item reads not-applicable
with a reason on a design without it. The same gate keeps copper rules unavailable on a netlist-only
design.

{{ includeFile "figures/rules-and-checks-capability-gate.svg" }}

| Capability | Present when | Missing on | Rule that needs it | Queryable twin |
|---|---|---|---|---|
| `design.types_power_out` | the format types power-OUTPUT pins, so a rail's driver is visible | EDIF (INPUT, OUTPUT and INOUT only), IPC-2581 and an Allegro board (no pin electrical types) | `power-input-not-driven` | `design.types_power_out`, also a spec fact |
| `nc_channel` | the design can mark a pin intentionally open, by a NO_CONNECT pin type, a no-connect flag (the net's `no_connect` attribute) or a net name in the `no_connect` vocabulary | EDIF netlists | `unconnected-pin`, `power-pin-mistyped` | `design.has_nc_channel`, spec fact `design.nc_channel` |
| `netclass` | nets carry tool-assigned net-class membership (WS3-105) | EDIF and IPC-2581 unless a declared `.kicad_pcb` companion's project assigns classes (agni 1107), a `.kicad_sch` or `.kicad_pcb` with no same-stem `.kicad_pro`, and a KiCad project that declares no classes | any rule scoped by net class | `design.has_netclass`, also a spec fact |
| `netclass_defs` | the design declares what a class routes at, its clearance, track width and via sizes (WS3-111) | everything `netclass` is missing on, plus a project that assigns classes and defines none | `netclass-track-width`, `netclass-via-drill` | `design.has_netclass_defs` |
| `ref_des_collisions` | the READER looked for duplicate reference designators | EDIF, gEDA, xschem | `duplicate-ref-des` | `reader.supplies("ref_des_collisions")` |
| `junction_taps` | the READER examined wire ends landing on wire bodies and recorded both halves | every format except KiCad | `wire-no-junction` | `reader.supplies("junction_taps")` |
| `wire_endpoints` | the READER recorded every wire end it examined and what each landed on (agni issue 420) | every format except KiCad, xschem and gEDA, and an xschem or gEDA read with an unresolved symbol | `dangling-endpoint` | `reader.supplies("wire_endpoints")` |
| `range_labels` | the READER recorded every label spelled with an index range and whether its format reads it as a bus | every format except KiCad | `bus-spelling-not-a-bus` | `reader.supplies("range_labels")` |
| `dnp` | the READER kept its format's own do-not-populate flag, so a part with no DNP mark is fitted (agni issue 1964) | every format except a KiCad schematic, a KiCad board from version 20230410 on, and an IPC-2581 file with a BOM, whose `populate` flag it reads (agni issue 1970). A KiCad 7 board predates the footprint flag | every rule that reads `component.dnp`, whose credit passes note an assumed fit without it (agni issue 1944) | `reader.supplies("dnp")`, spec fact `design.supplies_dnp` |
| `bom` | the design carries a bill of materials, from a declared BOM file or an IPC-2581 file (agni issue 373) | any design with neither | the `bom-*` rules | `reader.supplies("bom")` |
| `named_rails` | some net carries a named-rail mark, which is a declared rail or ground role (a reader writes it from a power symbol, power port or POWER net class), a power flag, or a global or external label on a rail name (agni issue 1958) | a plain EDIF netlist, and any design that marks no rail | `bulk-cap` | `design.has_named_rails`, and `net.named_rail` per net |

A content capability depends on the design, so a KiCad project with no classes lacks `netclass`. A
reader capability is declared per read in `InputDiagnostics.supplied`, because only the reader knows
whether it looked. A query gates on one through `reader.supplies`.

Three traps follow from the table.

- **A read without `dnp` makes every part read as fitted.** A house DNP field still reaches
  `component.dnp`, but the reader cannot say it looked. Only a pass can be wrong, since a missing
  flag adds credit. So such a pass keeps its outcome and gains a witness term labelled `fitted`,
  "assumed for C1, since the format carries no do-not-populate flag" (agni issue 1944). Turning
  those passes inconclusive would restore the design-wide gate agni issue 88 removed.
  `TestARuleThatAsksIsFittedReadsDNP` holds every rule that asks `Model.IsFitted` to declare
  `component.dnp`.
- **`netclass_defs` is separate from `netclass`.** A KiCad project can assign nets to a class it
  never defines. Gated on membership, a declared-versus-actual rule would run zero comparisons and
  pass.
- **`junction_taps` gates on the JOINED half.** The KiCad reader recorded only the silent taps until
  agni issue 420, and that reader had not examined the considered set.

An Allegro board supplies both net-class capabilities from its physical constraint sets (agni issue
1359). A net takes the set its own field names, else its match group's set, else `DEFAULT`. The
narrowest set width becomes the board minimum for `track-width`, instead of the 5 mil floor (agni
issue 1432). The sets' clearance and pair gap are not read yet, because no gate file says which word
is which.

<details>
<summary>Why a capability can depend on the reader</summary>

The axis exists because of `duplicate-ref-des`. That rule IS a reader diagnostic, so on a reader
that never computed it the rule finds nothing, and a clean design looks exactly the same. It read as
passing on four of five formats until the declaration existed (agni issue 309). A rule whose entire
subject is a reader diagnostic should declare the matching capability.

</details>

### Parts marked do-not-populate

A part marked do-not-populate stays in the netlist, because its footprint and nets are real. The
mark changes what a rule may CREDIT the part with.

{{ includeFile "figures/rules-and-checks-dnp-credit.svg" }}

Every crediting rule asks `Model.IsFitted` first (agni issues 938 and 961).

- The reach walk crosses no unfitted part. `net.reaches`, `net.route` and every walk built on it
  inherit that.
- A DNP capacitor decouples nothing for `decoupling-present`, `bulk-cap` or `crystal-load-caps`, and
  `decoupling-present` asks for a FITTED supply pin.
- A query writes the test as `not component.dnp(?r)`.
- A net with no fitted part is left out (`check.Unpopulated`, spec fact `net.unpopulated`). On
  Jetson the all-DNP Tag-Connect JTAG translator otherwise failed `decoupling-present`, `bulk-cap`
  and `esd-protection`.
- A test point keeps its credit. A pad-only test point is marked DNP, as on the RoyalBlue54L
  Feather seed.

A rule that BLAMES a part skips unfitted ones through the opt-in `check.OnFittedParts` wrapper (agni
issue 1082). A verdict naming an unfitted part, or a pin of one, becomes not considered. A duplicate
reference designator is still a defect between unfitted parts. `floating-input` judges the assembled
board, so an input whose only pull is unfitted fails. A connector counts there even when unfitted,
because its pads are still the board's interface.

### A rule steps down on a shape it recognises

Some nets look like a rule's subject and are not. A USB-C shell tied to ground through a capacitor
carries nothing ESD can damage. A SIC431's `12V_VDD` pin is named like a rail and is the part's own
bias supply. A rule checks for such a shape before it judges the net. On a match most rules answer
not-considered, and the reason names the parts the shape found. A few leave the net out of scope
instead. None answers pass, since the shape says only that the netlist cannot settle the question.

Each shape is a Go helper. A rule reads it, and so does the rule's declarative twin, through a Spec
fact or a registered function. [Circuit shapes a rule steps down on](../../build/circuit-shapes/)
lists them, with the board each came from, the rules that read it and what still counts against it.

### Pins marked no-connect

The KiCad reader keeps a pin's no-connect X as the net's `no_connect` attribute. Some rules demand a
pull-up, a driver or a capacitor. Such a rule asks `check.DeliberatelyOpen` first, and reports a net
with only a marked pin as not considered (agni issue 1244). KiCad's stub name otherwise made an unused `SDA`
pin read as an I2C bus with no pull-up.

- `DeliberatelyOpen` holds only for a net of one connection. A marked pin wired to another part is a
  design error, and the rule still judges it.
- `single-pin-net` reads the wider `check.IntentionallyUnconnected`, since a stub is its subject.

## The evaluation model

Rules evaluate over the neutral IR. Each finding carries provenance back to a place in every
affected revision, as the [semantic diff](../semantic-diff/) does. The layer was built
library-first. Phase 1 is the Go rules library below. Phase 2 arrived as the file shapes in
[How a rule gets written](#how-a-rule-gets-written).

### A rules library in Go

Rules are Go predicates over the IR that emit provenance-tied findings. They build on five query
primitives, `select`, `traverse`, `forEach`, `exists` and `count`.

{{ includeFile "figures/rules-and-checks-rule-value.svg" }}

The engine acts on the typed fields. Classification lives in the open `Tags` map, so an operator, a
DSL or an embedder can add an axis with no change to the core.

- **Availability derives from what a rule reads.** Say a rule reads a fact from an absent provider
  layer. It reports unavailable, so "no findings" stays distinct from "never ran". `ListRules` asks the
  same gate a run asks, of the same model without its board (agni issue 950).
- **The catalog is composed from sources.** Built-ins keep bare names, every other source is
  namespaced and stamped as a tag, and a name collision fails at wiring time. An overlay module
  registers through `check.RegisterSource`, and the CLI and server pick it up.
- Findings carry their subject kind, net, component or pin, so a consumer groups by entity.

### A rule is a value

A rule body can be a tree of query primitives run by a small interpreter, instead of a Go closure.
The value supplies `Eval`, so rules become serializable data and a DSL parser only has to produce a
value. A call node invokes a registered Go function by name for a heuristic, without making the whole
rule opaque.

The original rules carry both forms, and the Go evaluation is canonical. A parity test holds each
declarative twin to identical findings over every fixture, and a metadata check holds the
hand-written reads and primitives equal to the derived ones. No rule needed a new primitive.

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

A rule declares the facts it reads, from entity selections, reader diagnostics, pin direction, net
membership, component class, pin role and the design-level no-connect channel. That channel gates
the per-pin absence rules on bare netlist exports.

{{ includeFile "figures/rules-and-checks-fact-base.svg" }}

Two derived facts carry judgment a raw netlist lacks.

- `component.class` gives each part a device class from `model.ComponentClasses`, or unknown.
  Ingestion derives it from the reference-designator prefix, refined by part type, value and a
  loaded datasheet spec, and stores it as `ir.Component.device_classes` with an evidence tier.
- `pin.role` gives a pin a role such as anode, gate or power from its name within the device class,
  so an IC's "K" pin never reads as a diode cathode.

Pin electrical direction varies across libraries, and some type a passive's or a diode's pins as
inputs. A direction-based rule therefore gates on class and role.

`core/query` is agni's adapter over the `jaala` datalog engine. Circuits are graphs and the core
queries are closures, so the language is a small declarative Datalog. It has conjunction,
comparison, bounded closure, stratified negation, aggregation (count, min, max, sum, list,
`distinct`, `having`), the `str.*` string predicates and recursive rules to a stratified fixpoint.
An overlay can register its own relations and predicates. The engine imports only the Go standard
library, so it builds for WebAssembly. The command form prints answers with provenance:

```
$ agni query regulator.fires.kicad_sch --datasheets seed/ \
    'component.mpn(?r,?m), param.max(?m,"VIN",?vmax), component.net(?r,?n), net.max_voltage(?n,?rail), ?vmax < ?rail => ?r, ?m, ?vmax, ?n, ?rail'
r   m       vmax  n     rail  provenance
U1  LM1117  20    +24V  24    …/regulator.fires.kicad_sch ; datasheet "SNOS412Q …" page 4, "7.1 Absolute Maximum Ratings"
```

The board tier projects per-net track width, via drill and layer, so one cited query can span
board, netlist and datasheet. The drawing tier projects `component.sheet`, `net.sheet` and
`pin.sheet` from a `check.Drawing` (agni issue 2591). The service attaches one with
`check.WithDrawing` only when `query.Calls` names one of the three. A check run attaches none, so
`check.Available` reports a drawing-tier rule not applicable there.

## What the kernel cannot do, and what is actually slow

A conjunctive query over a labelled graph is subgraph matching, and the pull-up check is a
three-node, two-edge pattern. The open questions are what is missing and what is slow.

### Bounded repetition is solved, and what remains is migration

Protection questions are bounded, such as a clamp within two hops. `net.reaches` takes an optional
third argument that binds the exact number of crossings. A radius is written

```
net.reaches(?n, ?rn, ?h), ?h <= 2, component.net(?t, ?rn), component.class(?t, "tvs")
```

and not `net.reaches(?n, ?rn, 2)`. That form means exactly two crossings and silently skips a part
one away.

**Several Go escape hatches are now redundant.** They are a migration backlog, not an
expressiveness gap. The syntax already exists.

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

jaala now indexes facts by bound argument position (`datalog/index.go`). That fixed the common
join. `addTuple` now deduplicates a derived tuple with a bucket lookup instead of a linear scan.
That fixed recursion. Rule migration out of Go runs through this evaluator, so the join had to come
first.

| query shape | 4,000 components, before indexing | 4,000 components, September 2026 |
|---|---|---|
| flat conjunctive (two atoms sharing a variable) | 15.7 s | about 0.28 s |
| bounded reach (`?h <= 2`) | 1.4 s | about 1.25 s |
| recursive transitive closure | 28.3 s | about 0.32 s |

The second column comes from `go test ./core/query/ -bench BenchmarkEval` on one arm64 machine. The
machines differ, so read it as an order of magnitude. The bounded reach walk is now the slowest
shape.

Agni evaluates with `SemiNaive` (`query.Default`) since jaala v0.1.7, and `Naive` remains the
reference. `SemiNaive` plans each rule body, so a literal runs once its inputs are bound, whatever
order the author wrote. `TestTheDefaultEvaluatorPlansAnUnboundWalk` holds that.

<details>
<summary>The original measurement, and what it overturned</summary>

The interpreter's own documentation said a naive join was enough because one design's fact base is
small. That assumption did not survive a real board. The measurements ran on synthetic designs
bracketing a production industrial netlist of roughly 4,000 components and 1,600 nets.

| query shape | 100 components | 4,000 components | scaling |
|---|---|---|---|
| flat conjunctive (two atoms sharing a variable) | 12 ms | **15.7 s** | quadratic |
| bounded reach (`?h <= 2`) | 18 ms | **1.4 s** | roughly linear |
| recursive transitive closure | 22 ms | **28.3 s** | quadratic |

The simplest shape was the slowest. Once the first atom bound the shared variable, the evaluator
satisfied the second by scanning every fact of that relation, an unindexed nested loop. Nearly every
rule is written this way. The bounded reach walk was the only near-linear shape, because the walk
is fan-bounded by construction.

A rule opening with an unbound `net.reaches` cost 16,066 comparisons under `Naive`, 694 when
guarded first, and 310 either way under `SemiNaive`. On a 1,123-part public sample board,
`agni check` produced the same 18,293 verdicts under both.

Worst-case-optimal join algorithms are the right answer for cyclic patterns. They were not the
first problem, because the measured query is acyclic and was already quadratic. On these three
shapes `SemiNaive` costs the same as `Naive` within noise, since each is already written in a good
order. Moving rules out of Go over an unindexed join would have made the catalog slower in exchange
for making it more declarative.

</details>

### Matching is by homomorphism, and circuits usually mean the opposite

Datalog matches patterns by homomorphism, so two variables in a body may bind the same node. Circuit
intent is nearly always injective. A divider's two resistors are two parts, and a pull-up's rail is
not the signal net it pulls up. The language cannot say that, so every author writes a disequality
by hand, and several shipped rules carry one.

{{ includeFile "figures/rules-and-checks-homomorphism.svg" }}

A forgotten disequality gives no syntax error and no crash, only a wrong answer. Drop it from the
interface-presence rule, and one matching signal satisfies "two distinct signals are present". The
interface then reports itself in use on half the evidence, and every completeness check downstream
inherits that. The profile compiler refuses a generated rule in that shape at init
(`query.NonInjectiveRules`, WS3-127). A hand-written query or rule gets no such check. This problem
is the cheapest of the three to fix, and the only one whose failure is a wrong verdict.

## LLM-assisted authoring

An engineer writes "every I2C net needs a pull-up to VCC" and gets a draft rule. The model authors
the rule, and the engine evaluates the design, so the model never judges. The draft must parse, run
and produce the expected findings on a labeled fixture before a human accepts it. The bounded tiers
give a small, typed target that is cheap to generate and validate. The committed rule is code,
reviewed in a pull request.

## A grammar sketch

This sketch predates the shipped datalog, rule-file, profile and intent shapes, and nothing parses
it.

<details>
<summary>The DSL the library was expected to grow into</summary>

Rules select over the IR, quantify, and report, with severity and message driving the finding.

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

</details>

For a software-reader orientation to the hardware terms these rules use, see the [software
analogy](../../reference/analogy/).
