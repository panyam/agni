---
title: "Querying your design"
description: "Search your whole design as data with ad-hoc datalog queries, each answer traceable to its source."
---

A **check** answers "does my design break this rule?" A **query** answers a question you make up on
the spot, such as "which parts sit on a rail above their rating?". `agni query` reads your design as
rows of facts, and every answer row names the files its facts came from.

{{ includeFile "figures/query-facts.svg" }}

## The facts you can ask about

Each fact is a named relation with a few fields:

| Relation | Reads | From |
|---|---|---|
| `net.max_voltage(net, volts)` | a net's rail voltage | the schematic |
| `component.mpn(ref, mpn)` | a part's manufacturer part number | the schematic |
| `component.class(ref, class)` | a device class the part is in (a TVS is both `tvs` and `diode`) | the schematic |
| `component.net(ref, net)` | a part sits on a net | the schematic |
| `param.max(mpn, symbol, value)` | a datasheet limit | `--datasheets` (see [Datasheets](../datasheets/)) |
| `net.reaches(from, net)` | nets reachable through passives | the connectivity |
| `net.route(from, net, path)` | the same walk, plus what it crossed | the connectivity |
| `board.track_width(net, mm)` | a net's thinnest copper track | the PCB |
| `board.via_drill(net, mm)` | a net's smallest {{ explainable "via" }} drill | the PCB |
| `board.layer(net, layer)` | a layer the net is routed on | the PCB |
| `board.mount_layer(ref, layer)` | the copper layer a part is mounted on, which is its side | the PCB |
| `board.part_layer(ref, layer)` | a copper layer one of the part's pads touches | the PCB |
| `board.pin_layer(ref, pin, layer)` | a copper layer the pin's pad touches | the PCB |
| `component.sheet(ref, sheet)` | a schematic sheet that draws the part | the drawing |
| `net.sheet(net, sheet)` | a schematic sheet that draws the net | the drawing |

- Datasheet facts need a parameter set (`--datasheets`). Board facts need a `.kicad_pcb` or an
  IPC-2581 board.
- A fact your design doesn't carry gives no rows. The tool never makes one up.
- Each relation has a full card, inlined [at the bottom of this page](#the-relations-used-here), and
  the [relation catalog](../../reference/relations/) has them all.

A name before a dot is a **module**, and the part after it is a **member**: `net.pin_count` is the
`pin_count` member of `net`.

<details>
<summary>Older relation names, and their names now (agni issue 751)</summary>

A query saved before the move names them the old way and now gets "unknown relation".

| Was | Now |
|---|---|
| `component-on-net` | `component.net` |
| `pin` | `component.pin` |
| `param` | `param.max` |
| `reaches`, `route` | `net.reaches`, `net.route` |
| `rail`, `feedback`, `switching` | `net.rail`, `net.feedback`, `net.switching` |
| `external_signal_net` | `net.connector_signal` |
| `has_nc_channel`, `types_power_out`, `has_netclass`, `has_netclass_defs` | `design.` plus the same name |
| `pin_net_conflict`, `ref_des_collision`, `unresolved_symbol` | `reader.` plus the same name |
| `contains`, `prefix`, `suffix`, `glob`, `match` | `str.` plus the same name |

</details>

## Writing a query

A query is facts separated by commas, an optional filter, and an optional `=>` that picks the answer
columns:

```
component.mpn(?ref, ?mpn), net.max_voltage(?net, ?v), ?v < 30  =>  ?ref, ?net
```

- `?ref`, `?mpn`, `?net` and `?v` are **variables**, blanks the tool fills in.
- A variable used twice **joins**: `?net` in two facts means the same net in both.
- `?v < 30` **filters**, with `< <= = != > >=`. Text goes in double quotes, `"VIN"`, with no escapes.
- `=> ?ref, ?net` picks the columns. Leave it out to show every variable.

A query that doesn't parse shows where it stopped, here and in the viewer's query panel:

```
error: invalid argument: query: variable ?r ?n: a variable's name is letters, digits and _
  component.net(?r ?n) => ?r
                ^
```

## The five-rung ladder

The query panel offers these as click-to-run chips, and `agni query --examples` prints them. Each
adds one idea, with its SQL name for the SQL-literate.

{{ includeFile "figures/query-one-relation.svg" }}

### 1. Every part on every net (*projection*)

```
component.net(?ref, ?net) => ?ref, ?net
```

One fact is already a question. `=>` is SQL's `SELECT` list.

### 2. Rails above 3V (*filter*)

```
net.max_voltage(?net, ?v), ?v > 3 => ?net, ?v
```

A bare comparison drops rows, like `WHERE`.

### 3. Parts sitting on a rail above 3V (*join*)

```
component.net(?ref, ?net), net.max_voltage(?net, ?v), ?v > 3 => ?ref, ?net, ?v
```

`?net` in both facts pairs their rows, like `JOIN ... ON`. It joins where a part sits with what its
{{ explainable "rail" }} carries.

{{ includeFile "figures/query-join.svg" }}

### 4. Parts on USB nets (*predicate*)

```
component.net(?ref, ?net), str.contains(?net, "USB") => ?ref, ?net
```

`str.contains` tests a value already bound, like `LIKE '%USB%'`. `str.prefix` and `str.suffix` anchor
the match.

### 5. Reachable through series pass elements (*recursion*)

```
net.reaches(?from, ?net) => ?from, ?net
```

`net.reaches` walks through series passives (a resistor, an inductor, a
{{ explainable "ferrite-bead" }}, a fuse), like a recursive CTE. It answers what a rail feeds after
its filter, which no single net can show.

![reach-walk diagram]({{.Site.PathPrefix}}/static/images/querying/reach-walk.svg)

## Where these commands run

Every transcript below is generated by running the command shown, from its sample's folder in a
clone of the engine repo:

| Sample | Run from | What it is |
|---|---|---|
| `boards/gateway/gateway.edn` | `examples/tutorial-project` | the tutorial's synthetic gateway board, with a team's naming and parameters |
| `regulator.fires.kicad_sch`, `fires.edn` | `cmd/agni/testdata/conformance` | small boards, each with one thing to report |
| `board.kicad_pcb` | `readers/kicad/testdata` | a board export, for copper facts |

The same queries run on your own design.

## Going further

### Find something by name

`entity(name, kind)` names everything that exists, including a part on no net, which `component.net`
cannot find:

{{ agniRun "content/guide/runs/query-entity-by-name.yaml" }}

`kind` is `component`, `net` or `bus`:

{{ agniRun "content/guide/runs/query-entity-by-kind.yaml" }}

Five predicates match a name: `str.contains`, `str.prefix`, `str.suffix`, `str.glob` and `str.match`.
A glob can lead with a wildcard, so it finds every net named for its rail, whichever block named it:

{{ agniRun "content/guide/runs/query-entity-by-glob.yaml" }}

- `str.glob` follows SQLite's GLOB. `*` is any run of characters, `/` included. `?` is one character.
  `[...]` is a class, so `DATA[0-3]` matches `DATA0` to `DATA3`.
- A literal bracket goes inside a class: `DATA[[]1:0]` matches the bus `DATA[1:0]`. Before jaala
  v0.1.8 a `[` was literal.

String functions also build a name, with the result last: `str.concat`, `str.replace`, `str.lower`,
`str.upper`, `str.capitalize` and `str.split`. `str.concat` runs from any two of its three arguments,
so it pairs a differential pair's halves by their shared base name:

{{ agniRun "content/guide/runs/query-entity-pair-by-concat.yaml" }}

`str.split` gives one row per part, or the part at an index you bind. A negative index counts from
the end.

Only `entity` finds a part connected to nothing:

{{ agniRun "content/guide/runs/query-entity-unconnected.yaml" }}

Or a net with nothing on it. This board has none, and the empty answer is the answer:

{{ agniRun "content/guide/runs/query-entity-empty-net.yaml" }}

Pins are not in `entity`, since two things name a pin. Find one with `component.pin(?ref, ?pin)`.

In the viewer, the query panel's **Find by name** mode writes this query for you, with your text
bound to `?pattern`. Each hit is clickable, and the query stays in the box to edit.
Command-F (Ctrl-F) opens it from anywhere on the page, and Command-Shift-F (Ctrl-Shift-F) puts the
cursor in the query box.

### Reading a result cell in the viewer

A cell naming a part, a net or a {{ explainable "bus" }} is a link that highlights it on the drawing.
The chips beside it are the **sheets it appears on**, and a chip opens its sheet:

```
AVDD_3V3   [ 04_POWER ] [ 07_SENSOR ] [ 11_MCU ] [ +2 ]
```

- The strip shows three sheets and counts the rest. `+N` expands it.
- A single-sheet design shows no chips.
- The table marks what is on the drawing now, and the chip for the sheet you are on.

### Find parts stressed above their datasheet rating

Join what the part is, what its datasheet says, where it sits, and the rail's voltage, then keep the
rows where the {{ explainable "absolute-maximum-rating" "rated maximum" }} is below the rail:

{{ agniRun "content/guide/runs/query-datasheet-join.yaml" }}

`U1`, an LM1117, sits on `+24V`, and its datasheet caps VIN at 20 V. The provenance column cites the
schematic and the datasheet page.

### Find undatasheeted parts (negation)

`not` keeps the rows where a fact is **absent**. With `--datasheets`, "parts on a net with no MPN":

{{ agniRun "content/guide/runs/query-negation.yaml" }}

`J1` has no part number, so no datasheet can ever match it.

{{ includeFile "figures/query-not-anchor.svg" }}

**A `not` has to be anchored.** A variable inside it must also appear in a positive relation, or the
`not` asks about the whole design:

```
entity(?n,"net"), not component.class(?tp,"test_point") => ?n
```

`?tp` appears nowhere else, so one test point anywhere drops every row. agni refuses this query and
names the variable.

**To negate two relations together, define one and negate it by name.** Nets with no test point on
them:

```
has_test_point(?n) :- component.net(?tp,?n), component.class(?tp,"test_point");
entity(?n,"net"), not has_test_point(?n) => ?n
```

- `;` separates clauses. A clause with `:-` defines a relation, and the one without is the question.
- A defined relation is fully derived before anything negates it, so clause order doesn't matter.
- Most coverage questions take this shape: rails with no decoupling, buses with no pull-up.

### Ask what a net IS (roles)

`net.role` is what the engine worked out from a net's name, one row per role:

```
net.role(?n, ?r) => ?n, ?r
```

Four of the six roles say **named after a rail, and not one**. A 12 V converter's nodes are named
`12V_FB`, `12V_SW`, `12V_MODE1` and `12V_VDRV`, and none carries 12 V:

```
net.role(?n, ?r), ?r != "rail", ?r != "ground" => ?n, ?r
```

**`net.rail(?n)` and `net.role(?n, "rail")` are different sets.** `net.rail` is a conclusion: a net
that is driven, global, a ground, or named as a rail. `net.role` is what the naming stamped. A probe
or decoupling question almost always wants `net.rail`. Each role's vocabulary is
[your conventions](../naming-conventions/#teach-it-your-vocabulary) to extend.

### Ask what the design DECLARED about a net (attributes)

`net.role` is what the engine inferred, and `net.attr` is what the file said:

```
net.attr(?n, "external", "true") => ?n
```

`external` marks a net that continues onto a sheet the read did not cover. Most connectivity rules
leave those out. It is the net-side twin of `component.attr`.

### Count parts per net (aggregation)

`count`, `min`, `max`, `sum`, `avg` and `list` reduce each group of the plain columns. `list`
answers JSON text, such as `["R1","R2"]`:

{{ agniRun "content/guide/runs/query-aggregation.yaml" }}

{{ includeFile "figures/query-grouping.svg" }}

- **With no plain column, the answer is one row**, even when nothing matched. A count of something
  the design lacks answers `0`, and `list` answers `[]`. `min`, `max` and `avg` have nothing to
  report, so their cells are absent.
- **A grouped count leaves out the empty groups.** `=> ?n, count(?r)` lists no net with nothing to
  count. The library member `net.test_point_count` gives every net a row, with `0` where it has none:

{{ agniRun "content/guide/runs/query-test-point-count.yaml" }}

### Keep only some groups (having)

A comparison filters facts before there are groups. `having` filters the groups. "Nets carrying more
than one part":

{{ agniRun "content/guide/runs/query-having.yaml" }}

The aggregate needn't be a column. `component.net(?r,?n) => ?n having count(?r) > 1` answers the nets
alone.

### Counting values instead of bindings (distinct)

**An aggregate counts answers, not distinct values.** A join pairs each part with each partner, so
`count` counts every pairing. `distinct` counts the values:

{{ agniRun "content/guide/runs/query-distinct.yaml" }}

`+24V` carries two parts, so the self-join makes four answers. `count(?r)` reports 4,
`count(distinct ?r)` reports 2, and `list(distinct ?r)` names them. `distinct` works on every
aggregate, `list` included.

A defined relation gets there too, by projecting the extra column away before the group forms:

```
on(?r,?n) :- component.net(?r,?n), component.net(?other,?n);
on(?r,?n) => ?n, count(?r)
```

Keep `?r` in the head. Drop it and you count nets, not parts.

### Count inside a clause (body aggregates)

A body aggregate counts inside the clause, once per value of the shared variable, so empty groups
answer `0`. Every net with its number of test points:

```
entity(?n, "net"), ?c = count(distinct ?tp) : { component.net(?tp, ?n), component.class(?tp, "test_point") } => ?n, ?c
```

A relation outside the braces has to bind the shared variable (`?n` here). `net.test_point_count` in
the shipped library is this clause.

### Keep a row when part of it is missing (optional)

`optional { ... }` keeps the row whether or not the braces match:

```
component.class(?r, "resistor"), optional { component.mpn(?r, ?m) } => ?r, ?m
```

{{ includeFile "figures/query-optional.svg" }}

### Sort and page an answer (order by, limit)

`order by` sorts by projected columns, `desc` reverses one, and `limit` keeps the first rows. The
ten busiest nets:

```
net.pin_count(?n, ?c) => ?n, ?c order by ?c desc, ?n limit 10
```

- `offset` skips rows, and `after` continues from the previous page's last row. Both need `order by`.
- A limited answer says what it left out, as `10 of 1617 result(s), 1607 left out by the limit`, and
  as `total` in `--format json`.
- `--limit 10` caps an answer without editing the query, and so does `limit` on `RunQuery`. The
  smaller limit wins.
- With `order by`, evaluation holds only the page. Counting the total still solves the whole goal.

### Units

A voltage is in volts and a board length in metres, shown in millimetres. Comparing two units is
refused before the query runs:

```
net.max_voltage(?n, ?v), board.track_width(?n, ?w), ?v < ?w => ?n
```

A constant can carry its unit, so `?v >= 3.3V` and `?v > 3000mV` ask the same thing. `?v > 3mm`
against a voltage fails with `compares number[V] with number[m], which never holds`. Both of these
find a part that starts within 20 ms:

```
component.mpn(?r, ?m), param.max(?m, "TSTART", ?v), ?v < 0.02 => ?r
component.mpn(?r, ?m), param.max(?m, "TSTART", ?v), ?v < 20ms => ?r
```

Every `param.*` number arrives in one unit per dimension, whatever the datasheet printed, and
`param.unit` keeps the printed spelling:

| Printed as | Arrives as | Example |
|---|---|---|
| V, A, Ω, F, H, W, s, Hz, with an SI prefix | the base unit | `10 ms` arrives as `0.01` s |
| °C, `C`, `degC`, ℃ | degrees Celsius, unconverted | `150 degC` arrives as `150` |
| `b`, `bit`, `kb`, `Kb`, `Mb`, `Gb` | bits, with a decimal multiplier | `128 Mb` arrives as `1.28e+08` |
| `ppm`, `%` | a bare ratio | `50 ppm` arrives as `5e-05` |

- A byte, a binary prefix (`Mib`) and kelvin have no entry. Such a value arrives with no number, and
  `absent(?v)` finds it. A review item reads `needs-data` over it and names its unit.
- A datasheet relation declares no unit, since each row keeps its own. An aggregate over mixed units
  answers absent and says why: `absent: mixed units: A, V`.
- `num.value` and `num.unit` take a number apart.

### Arithmetic

`+`, `-`, `*` and `/` work on numbers, with parentheses and unary minus, and `?x = expression` binds
the result:

```
net.max_voltage(?n, ?v), ?mv = ?v * 1000 => ?n, ?mv order by ?mv desc
```

- An expression can sit on either side of a comparison: `net.pin_count(?n, ?c), ?c * 2 > 20 => ?n`.
- Each operator runs in whichever direction its bound values allow, so `?v = ?i * ?r` finds the
  missing one.
- An expression can stand in the projection, as `=> ?n, ?v * 1000`, where its column is named
  `v * 1000`.
- A computed number compares as the constant it looks like, so `5V - 3.3V` shows as `1.7`
  ([panyam/jaala#216](https://github.com/panyam/jaala/issues/216)).

A one-rule relation whose head ends in its result works as a function, called without that last
argument. It also works in a head:

```
headroom(?v, ?h) :- ?h = 5V - ?v; net.max_voltage(?n, ?v), ?h = headroom(?v), ?h > 0V => ?n, ?h
margin(?n, 5V - ?v) :- net.max_voltage(?n, ?v); margin(?n, ?m), ?m > 3V => ?n, ?m
```

### Use the shipped library (derived relations)

agni ships common questions as relations of their own, written in Datalog in the same modules:

```
component.probed_one(?part, ?probed, ?unprobed), component.mpn(?part, ?mpn) => ?mpn, ?part, ?unprobed
```

| Member | What it answers |
|---|---|
| [`net.has_test_point(net)`](../../reference/relations/net.has_test_point/) | a net at least one test point sits on |
| [`component.two_terminal(part, a, b)`](../../reference/relations/component.two_terminal/) | a part on exactly two nets, named in order so each part answers once |
| [`component.probed_both(part)`](../../reference/relations/component.probed_both/) | a two-terminal part with a test point on both nets |
| [`component.probed_one(part, probed, unprobed)`](../../reference/relations/component.probed_one/) | a two-terminal part probed on one net only, naming the net that lacks a test point |

`agni query --relations` lists every relation by module. Name a module (`agni query --relations net`)
to list one, or a member to read its definition:

```
agni query --relations component.probed_both
```

```
component.probed_both(r: component)
  derived, defined in module component

  A two-terminal part with a test point on both of its nets, so it can be measured in circuit.

  defined as
    probed_both(?r: component) :- two_terminal(?r, ?a, ?b), net.has_test_point(?a), net.has_test_point(?b)
```

The library lives in `stdlib/lib`, one file per module. [Adding a library member](../../build/library-member/)
says when a question belongs there rather than in one report's query.

A project carries its own library in `lib/` beside `project.yaml`. The tutorial project's
`lib/house.dl` names its PMIC's rails, and one of the three has no test point:

{{ agniRun "content/guide/runs/query-project-library.yaml" }}

`agni query --relations house --design <design>` lists a project's members, and
[a project's own library](../../build/library-member/#a-projects-own-library) has the rules.

### See how a row was derived (witnesses)

`--witnesses` prints how each row was derived, under the row:

{{ agniRun "content/guide/runs/query-witnesses.yaml" }}

- Each line is one fact, and the lines under it proved it. A member's rule follows `via`, with its
  body filled in. A fact from the design ends in its citation.
- A `not` that held reads `not ... (absent)`. A predicate gets a line, and a comparison does not.
- A query without the flag runs as before, at the same `work`. An aggregate row has no witnesses.
- `text` and `html` print the tree under its row, `markdown` after the table, and `json` as each
  row's `witnesses`. `csv` refuses the flag. Over the API it is `RunQueryRequest.witnesses`.

In the viewer's Review panel, the arrow beside a finding of an inline-query item asks the item's
query again for that subject and draws its tree. A finding from a rule, a tag or a profile has no
arrow yet (agni issue 1183).

### See why an answer is empty (why-not)

You expect the 12 V rail among the probe points, and the query answers nothing. `--why-not` names
the first clause no binding got past, and the bindings that reached it:

{{ agniRun "content/guide/runs/query-why-not.yaml" }}

```mermaid
sequenceDiagram
  participant Q as the query
  participant H as house.pmic_probe_point
  participant T as net.has_test_point
  Q->>Q: net.rail and str.prefix find PMIC_MAIN_12V0
  Q->>H: does it hold for PMIC_MAIN_12V0?
  H->>T: does PMIC_MAIN_12V0 have a test point?
  T-->>H: no, none of the parts on it is a test point
  H-->>Q: refused
```

- The answer follows rules in the query, the project's `lib/` or the shipped library, three deep.
- A `not` shows the fact that refused it, and a walk such as `graph.closure` shows how far it got.
- It goes to stderr, so the empty table still pipes. A query that answers prints nothing more.
- `--remote` refuses the flag, since the server evaluates the query.

### Warnings about a query that ran (lint)

A rule asks for a part on two nets, and forgets to say the nets differ:

```
pair(?r) :- component.net(?r, ?a), component.net(?r, ?b); pair(?r) => ?r
```

`?a` and `?b` can bind the same net, so every part matches. The query answers, wrongly, and agni
warns on stderr:

```
warning: in rule "pair(?r) :- component.net(?r, ?a), component.net(?r, ?b)": ?a and ?b may bind the same value: component.net(?r, ?a) and component.net(?r, ?b) differ only there, and nothing compares them (write ?a != ?b if they must differ)
```

- Any comparison of the two quiets it, `?a != ?b` or `?a < ?b`. `?a = ?b` says the pairing is meant.
- It covers the query's rules and the project library, and changes no row (panyam/jaala#477).
- `--format json` carries `warnings`, and so does `RunQueryResponse.warnings`.

### Ask the same question about different things (bindings)

Write the query once with a variable where the part goes, and bind it with `--bind name=value`:

{{ agniRun "content/guide/runs/query-bind.yaml" }}

- A bound variable answers as the same constant written into the query, with no quoting.
- Each position has a type. `--bind min=3` and `--bind 'min="3"'` both compare as the number 3 against
  a voltage, and `--bind min=abc` is refused. Untyped, a number binds a number and a quoted value
  binds text.
- Naming a variable twice binds a list, and the query answers for each value:
  `--bind n=I2C_SDA --bind n=I2C_SCL`.
- Naming a variable the query doesn't use is an error, so a typo can't widen the question.
- Over the API it is `RunQueryRequest.bindings`. The Python client builds them with
  `agni.bindings({"ref": "U1"})`, or `{"ref": ["U1", "U2"]}` for a list.
- `--format markdown` and `html` print the bindings under the query.

### Ask many questions at once (query sets)

A **query set** keeps an audit's questions in one YAML file, with shared rules in a `preamble`.
`agni query --set` answers them all over one read of the design:

```yaml
title: Test point audit
preamble: |
  has_tp(?n) :- component.net(?tp, ?n), component.class(?tp, "test_point");
queries:
  - name: Net count
    query: entity(?net, "net") => count(?net)
  - name: Nets with no test point
    query: entity(?net, "net"), not has_tp(?net) => ?net
  - name: Ground test points
    query: net.ground(?net), component.net(?tp, ?net), component.class(?tp, "test_point") => count(distinct ?tp)
```

{{ agniRun "content/guide/runs/query-set.yaml" }}

- A query may carry a `description`, and a `bind:` map such as `bind: {ref: [U1, U2]}`.
- `--format markdown` and `html` write one document with a section per query. `json` writes
  `RunQueriesResponse`. `csv` is refused, since one csv holds one table.
- A query that fails is reported under its name, and the rest still answer. The command exits
  non-zero after writing everything.
- **A project keeps its sets in `queries/`**, so `agni query boards/gateway --set power-review` runs
  `queries/power-review.yaml`. In the viewer, the query panel's **Sets** menu opens a set as a tab per
  query, and **From a file…** opens one from your disk.
- `examples/netlist-audit` is a full audit written this way.

A set holds tables. A pass or fail question belongs in a check or a review checklist.

### Search the board (any tier, one language)

Board facts query the same way. A length is held in metres, so a threshold writes its unit,
`?w < 0.3mm`. A bare `0.3` reads as 0.3 m and every net passes it (agni issue 1035):

{{ agniRun "content/guide/runs/query-board-track-width.yaml" }}

One question can join the schematic, the datasheet and the board. "A net routed thin that carries a
high-current part":

```
board.track_width(?net,?w), component.net(?ref,?net), component.mpn(?ref,?mpn), param.max(?mpn,"IOUT",?i), ?w < 0.25mm => ?net, ?ref, ?i
```

### Where something is drawn (sheets)

`component.sheet(ref, sheet)`, `net.sheet(net, sheet)` and `pin.sheet(ref, pin, sheet)` name the
sheets that draw a part, a net or a pin, by the id the viewer opens, such as `/Power` (agni issue
2591). "Which sheets does GND cross":

```
net.sheet("GND", ?s) => ?s
```

A sheet joins to anything. ICs on `/Power` with a rail no capacitor on `/Power` sits on:

```
cap_on(?n, ?s) :- component.class(?c, "capacitor"), component.net(?c, ?n), component.sheet(?c, ?s).
component.sheet(?u, "/Power"), component.class(?u, "ic"), component.net(?u, ?n), net.rail(?n), not cap_on(?n, "/Power") => ?u, ?n
```

The board is not a sheet. Its side and layers have their own relations, in the layer names
`board.layer` uses:

| Ask | Query |
|---|---|
| bottom-side parts drawn on `/Power` | `board.mount_layer(?r, "B.Cu"), component.sheet(?r, "/Power") => ?r` |
| top-side parts whose pins reach the bottom copper | `board.part_layer(?r, "B.Cu"), board.mount_layer(?r, "F.Cu") => ?r` |

- A part in several units answers each unit's sheet, and a pin its own unit's.
- A design with no drawn schematic answers no sheet rows.
- A through-hole part's pads touch every copper layer, and its mount layer names its body's side.
- The engine reads the drawing only for a query that names a sheet relation.
  `examples/cross-probe-project/where-drawn.yaml` is a set of these questions.

### Follow a rail through passives (reaches)

`net.reaches(from, net)` walks through series resistors, ferrites and fuses. Everything reachable
from GND:

{{ agniRun "content/guide/runs/query-reaches.yaml" }}

### See what the walk crossed (route)

`net.route(from, net, path)` is the same walk, keeping what it crossed:

{{ agniRun "content/guide/runs/query-route.yaml" }}

`GND -> [R1] -> SIG` reads: the walk left GND, went through R1, and arrived at SIG. The first row is
a net reaching itself.

- It answers one route, the shortest. A second resistor between the same nets is not mentioned.
- It never ends on a rail or a plane, since the walk won't enter one.
  [`agni trace`](../cli-reference/#trace-file) goes pin to pin, can end on a rail, and lists test
  points on the way.
- `graph.closure(rel, from, to, min, max, hops)` and `graph.paths` walk a relation of your own, as
  far as the hops you give. This walk does enter rails:

```
step(?a, ?b) :- component.class(?r, "resistor"), component.net(?r, ?a), component.net(?r, ?b), ?a != ?b;
graph.closure("step", "CAN1_CANH", ?to, 1, 2, ?h) => ?to, ?h
```

## Asking under your own vocabulary

`net.rail`, `net.feedback` and `pin.type` are what the engine *believes*, read through a naming
vocabulary. The built-in one fits most boards. A board that names rails for what they feed needs its
own.

These two runs differ in one thing. Both set aside the datasheet corpus, which would classify the
rails on its own. The first also deletes the project's `conventions:`, so it uses the built-in
vocabulary:

{{ agniRun "content/guide/runs/query-rail-builtin-vocabulary.yaml" }}

The second keeps the project's vocabulary:

{{ agniRun "content/guide/runs/query-rail-own-vocabulary.yaml" }}

Write a lexicon in that loop: ask, compare with the rails you know, fix the pattern, ask again. See
[Naming conventions](../naming-conventions/), and [Datasheets](../datasheets/) for the corpus route.

## In the viewer

The **Query** panel runs these queries on the open design. Press Run, or ⌘/Ctrl+Enter.

- Each row's toggle shows how it holds. Opening the first row asks again with
  [witnesses](#see-how-a-row-was-derived-witnesses) and draws the tree, linked to the drawing.
- It runs on the server under the top bar's **vocabulary**, so a query and a check agree.
- The **Examples & relations** drawer is `agni query --relations` with a mouse. A member shows its
  typed signature, its definition and an Insert button.
- Datasheet relations answer when the project has a `params/` corpus or the server has
  `--datasheets`.
- The **Properties** panel lists **Ask** questions for what you selected. Each opens its own tab, with
  the selection bound as chips under the box. Edit a chip to ask about something else, or remove it
  to widen the question. **+** opens an empty tab.
- A question about one selection asks for 50 rows, as `50 of 1229 result(s)` with **show all**. A
  query you run yourself is never cut.
- Chips under the box insert each relation's template, such as `component.net(?ref_des, ?net)`.

## Every answer is checkable

The last column is **provenance**: the schematic file, the datasheet document, page and table, or
the board net behind the row. In the viewer it sits behind each row's toggle.

## Taking a view out of the tool

A question you keep asking is a **view**, and `--format` takes it out of the tool:

```bash
agni query boards/gateway/gateway.edn \
  'component.net(?r,?n), component.class(?r,"test_point") => ?n, ?r' \
  --format markdown --title "Test point coverage" > tp-coverage.md
```

| Format | For |
|---|---|
| `text` | the terminal, the default |
| `csv` | a spreadsheet. No preamble, so its first row is the header |
| `json` | tooling |
| `markdown`, `html` | a document carrying the title, the design and the query above the answer |

- A view carries its question, so someone downstream can re-run it.
- An empty result says so. `csv` writes the header alone, and `markdown` and `html` write a sentence.
- The design is named by its mount URI, never a path on your machine, so a view is safe to share.
- **`--server` prints a `look at it:` link** that asks the question again in the viewer, with its
  `--bind` values and `--title`. A set's query links by the set's name.
- The link opens the Query panel with the answer. A one-row answer draws its first entity.

```bash
agni query boards/gateway/gateway.edn 'net.rail(?n) => ?n' --format csv > rails.csv
```

## Following a signal across the parts in the way

A query joins facts, and a path has no fixed length. "Which nets carry a resistor" is a query. "What
does this pin go through to reach that one" is `agni trace`:

{{ agniRun "content/guide/runs/trace-path.yaml" }}

- **The part in the middle**, `R3`, sits between the MCU's reset and the PMIC's power-good. The two
  pins are on different nets, so no per-net question sees that they're joined.
- **Each net lists what else sits on it**, probe points first, for placing a probe.
- **A no is an answer.** The third trace names the nets each pin is on, how far it searched, and what
  it won't cross. A capacitor blocks DC, and a rail or plane can end a route but never carry one.
- A pin the design doesn't have is an error, not an empty result.

## What a query is not

A query **reports** and does not judge. [Checks](../checks-and-reports/) judge. A query you keep
running to catch a recurring problem wants to become a rule.

## The relations used here

The full cards for the relations above, generated from their definitions, as in the
[relation catalog](../../reference/relations/).

**Read the "absence is not a pass" section on any relation you scope a question by.** An empty result
means the fact is absent from your design, which differs from "nothing matched".

<details>
<summary><strong><code>net.max_voltage</code></strong>, a net's rail voltage</summary>

{{ includeCard "content/reference/relations/net.max_voltage.md" }}

</details>

<details>
<summary><strong><code>component.mpn</code></strong>, a part's manufacturer part number</summary>

{{ includeCard "content/reference/relations/component.mpn.md" }}

</details>

<details>
<summary><strong><code>component.class</code></strong>, a device class the part is in</summary>

{{ includeCard "content/reference/relations/component.class.md" }}

</details>

<details>
<summary><strong><code>component.net</code></strong>, a part sits on a net</summary>

{{ includeCard "content/reference/relations/component.net.md" }}

</details>

<details>
<summary><strong><code>reaches</code></strong>, nets reachable through passives</summary>

{{ includeCard "content/reference/relations/net.reaches.md" }}

</details>

<details>
<summary><strong><code>route</code></strong>, the same walk, with the path it took</summary>

{{ includeCard "content/reference/relations/net.route.md" }}

</details>

<details>
<summary><strong><code>board.track_width</code></strong>, a net's thinnest copper track</summary>

{{ includeCard "content/reference/relations/board.track_width.md" }}

</details>
