---
title: "Names, intent and properties"
description: "A proposed model in which a net's name, a design's intent and a datasheet each make claims about an entity, and checks compare the claims."
---

This page is a proposal, and most of it is now built. "What changes today" says which parts. It
covers names and intent. Paths, interface profiles, and how the viewer and the API show all of this
come in later pages.

## Two failures on one rail

Picture a rail named `PMIC_IO_1V8`, declared in intent at 1.8 V in the `core` domain. In rev 18 an
engineer moves it to 3.0 V and renames it `BLAH_3V0`. A check keyed by the name reports the declared
rail absent, when the architecture changed.

A second engineer keeps the name `PMIC_IO_1V8` and swaps in a regulator that puts out 3.0 V. The
check passes, since the name and the intent both say 1.8 V. Nothing compared them with the circuit.

No fact recorded where a value came from, so nobody could ask "how do we know it is 1.8 V".

## A name is a claim

An engineer names a net `PMC_IO_3V3` to say three things. The domain is `pmc`, the type is `io`,
and the rail sits at 3.3 V. The name is a compact property map, and intent is one written out. A
datasheet and circuit analysis add more. All are claims about an entity, in one shape.

```
property(entity, key, value, source)
```

| entity | key | value | source |
|---|---|---|---|
| net `PMC_IO_3V3` | `volts` | 3.3 | name, pattern `rail-volts` group `volts`, `libraries/team` |
| net `PMC_IO_3V3` | `domain` | `pmc` | name, pattern `rail-volts` group `domain`, `libraries/team` |
| net `PMC_IO_3V3` | `volts` | 1.8 | declared, `designs/d81c` intent |
| net `PMC_IO_3V3` | `volts` | 3.0 | derived, U7's output voltage from its datasheet |

{{ includeFile "figures/names-intent-and-properties-claims.svg" }}

## Producers

A producer emits properties. Four kinds exist.

**A name pattern** is a regular expression whose named groups are keys and whose matched text is
the value.

```yaml
patterns:
  - name: rail-volts
    applies_to: net
    match: ['^(?P<domain>[A-Z]+)_(?P<type>IO|CORE|AUX)_(?P<volts>\d+V\d+)$']
    sets: {role: rail}
```

`sets` adds fixed properties to every match. The key's type parses a group, so `3V3` becomes 3.3 V.

**A table** maps an entity to a property map, for exceptions and for intent.

```yaml
table:
  - net: VBAT
    set: {role: rail, volts: 3.7, domain: battery}
  - select: rail_feeding(U3, VDDIO)
    set: {volts: 1.8, domain: io}
```

**A datasheet** emits properties of a part and its pins, from the datasheet layer's params.

**A derivation** computes properties from the circuit, such as a feedback divider's voltage. It is
Go code, or a rule in any engine that registers one.

Patterns and tables are both an **assignment**, a selector and a property map. A pattern's captures
fill its map per match. A table row selects by exact name, by query, or by part type and pin name,
and its map is fixed. So a naming convention and a design's intent are both lists of assignments.

## Keys and scope

A property names its entity by name in a scope, or by selector.

| | By name | By selector |
|---|---|---|
| Example | net `PMIC_IO_1V8`, pin `(TPS62130, VIN)` | "the rail feeding U3's VDDIO pin" |
| After a rename to `BLAH_3V0` | the name now claims 3.0 V | the selector still finds the rail and sees 3.0 V |
| Finding | none, since the name claim moved with the name | "the IO rail moved from 1.8 V to 3.0 V" |
| Nothing matches | not applicable | its own finding, "no rail feeds U3's VDDIO pin", never a disagreement |

A name's claim follows the name. A claim that should outlive a rename uses a selector.

`VIN` on an LDO and `VIN` on a buck converter mean different things, so a pin property belongs to
a part type and a pin name, such as `(TPS62130, VIN) → {role: power_in}`. Pin tables live in the
datasheet layer's part records, cited by document revision and page. A pack or a design overrides a
pin with an assignment that selects the part and the pin. The override is a declared claim against
a datasheet claim, so a reviewer sees it at info severity.

## The key schema

A pack declares the keys its producers may set.

```yaml
keys:
  volts:  {type: voltage}                 # SI volts, C24
  domain: {type: enum, values: [pmc, io, core, aux, battery]}
  type:   {type: enum, values: [io, core, aux]}
  role:   {type: enum, values: [rail, ground, feedback, switching, control, gate_drive]}
  bus:    {type: string}
```

- A lexicon's `keys:` block takes types `string`, `enum`, `voltage` and `current`, an enum's
  values, and a numeric key's `tolerance` (agni 2413).
- The engine's keys, such as `role` and `volts`, sit in the default pack. A pack may tune their
  tolerance but not their type, and may add keys its own rules read.
- A name's voltage widens into a range by its key's tolerance, 5% unless set.
- An unknown key or a wrongly typed value fails at load time, naming the pattern or the row.

The old vocabularies map onto this schema. `rail` through `gate_drive` are values of `role`,
`voltage` is the type of `volts`, and `i2c`, `diff_pair` and `no_connect` become patterns that set
`bus`, `pair` or `role`.

## Provenance

Every property records its source.

| Producer | Source records |
|---|---|
| pattern | the pack, its content hash, the pattern and the group |
| table | the pack or the design, and the row |
| derivation | the producer and the entities it read |

So "how do we know `PMC_IO_3V3` is 3.3 V" always has an answer. Ingestion stamps `role` and `volts` on nets, `class` on components and `role` on pins,
each with a `PropertySource` (agni 2411). Until packs exist, a name claim's origin is `builtin` or
`conventions` with the lexicon's content hash, and its rule is the pattern that matched.
`net.property`, `component.property` and `pin.property` read them.

## Where producers live

- **A pack** holds name patterns, the key schema, and shared tables. A project or a design attaches
  it.
- **A design** holds its own table at `designs/{design}/intent`.
- A new revision copies its predecessor's attachments and table
  ([Series and revisions](../series-and-revisions/)).
- **The datasheet layer** holds pin tables keyed by part type and pin name. A pack or a design
  overrides a row with an assignment.

Producers run once at ingestion (C20), and the check path reads the properties off the snapshot. A
snapshot names its packs, so one design under two pack sets is two snapshots.

## Validation

Most checks on properties ask one question. Do the claims about one key on one entity agree?

| Pair | Catches |
|---|---|
| name against derived | the second engineer's board, named 1.8 V with a 3.0 V regulator |
| declared against derived | a renamed rail, meant to be 1.8 V by selector and now 3.0 V |
| declared against name | a rail labelled for one voltage and declared at another |

One generic rule per key does this, not one rule per vocabulary. A finding names both claims and
both sources.

A numeric claim carries a range, and two claims agree when their ranges overlap.

- A derivation reports a range, since a regulator's output is a typical value and a tolerance.
- Intent can declare a range for one entity, as `VBAT: {volts: {min: 3.0, max: 4.2}}` or
  `VDD_CORE: {volts: {nominal: 0.9, tol: 1%}}`.
- A name gives a point, and the key's schema widens it, so `0V9` reads as 0.9 V ± 2% when the
  schema says 2%.

{{ includeFile "figures/names-intent-and-properties-ranges.svg" }}

Overlap cannot catch a wrong source inside a wide range, such as an LDO's 3.3 V wired onto the
battery net. A structural template catches that one.

A rule that needs one value names its reading, and its findings show it.

| Reading | Takes | Read by |
|---|---|---|
| `volts.effective` | the first claim present, derived, then declared, then name | identity keys such as `domain`, `role` and `bus`, where declared beats name |
| `volts.max` | the highest value across every claim and range | absolute-maximum and derating rules |
| `volts.min` | the lowest value | brown-out and minimum-supply rules |

A finding names the claim it used, such as "3.3 V, from the name". Only the agreement rule reports
disagreement between sources.

## When assignments set the same key

Two assignments can set one key on one entity in three ways.

| Case | Example | Answer |
|---|---|---|
| Two assignments of one kind in one list | `12V_FB` matches a rail prefix and a `_FB` feedback suffix | an overlap, an error until resolved |
| The same kind from two layers | the project's pack and DV1's pack both read `domain` from names | an overlap, resolved the same way |
| Different kinds | a name, an intent row, a datasheet and a derivation | never merged, all kept, compared by the agreement rule |

List order never resolves an overlap. The error comes once per pair of assignments, not per net.

```
role on 12V_FB, 5V_SW, VDD_3V3_EN and 97 more nets: "rail" and "feedback" both set it.
```

Two assignments that set the same value do not overlap, and both claims count.

A pack resolves an overlap once, with `overrides:` on the assignment that wins.

```yaml
- name: feedback
  match: ['_FB$']
  sets: {role: feedback}
  overrides: [rail]
```

A project cannot edit the pack, so it resolves an overlap from the losing side with `yields_to:`,
to the same effect.

```yaml
- name: rail-prefix
  match: ['^[0-9]+V[0-9]*_']
  sets: {role: rail}
  yields_to: [feedback, switching]
```

{{ includeFile "figures/names-intent-and-properties-standing.svg" }}

- A row for one entity resolves a one-off.
- The default pack ships the resolutions `Model.IsRailNet` used to hard-code. Its feedback
  assignment beats ground too, so `GND_SENSE` is a feedback line and not an overlap.
- An unresolved overlap never stops the board from opening. Both claims are kept with `conflicts_with`
  set, neither counts, and the net drops out of every rule that reads the key.
  `assignment-overlap` reports the pair at error severity. A guess would hide a rail from every
  rail rule, or call a feedback tap a rail.
- Layers never replace each other by key, since nobody can debug a silent replacement. The "why"
  view shows which layer supplied each claim.
- A project's vocabulary block, such as `net: rail: patterns:`, adds patterns to the pack's
  assignment of that name, so it never overlaps the pack.
- Merging claims of different kinds would hide both failures this page opens with.

Structural checks are not comparisons. Bus termination, power-up order, module counts and clamp
placement remain rule templates, covered on the next page. A template reads properties such as
`bus: CAN1` and `signal: CANH` and does not match name suffixes itself.

## Engine-neutral primitives

Datalog is one way to write a rule, not the interface. C29 keeps the fact layer free of any query
engine, and C30 makes `check.Rule` the primitive with every authoring shape a peer. This model adds
four engine-neutral primitives.

| Primitive | Takes | Gives |
|---|---|---|
| Producer | the Model and a pattern, a table or params | properties, each with its provenance |
| Selector | the Model and parameters | a set of entities |
| Template | a parameter schema and values | a `*check.Rule` |
| Predicate | the Model and bound arguments | tuples, as a filter or a generator |

A pack or a design names a template, a selector and their parameters, never an engine.

- A Go walk registers as a generator predicate through `facts.RegisterPredicate`, so a Datalog rule
  calls it as a relation.
- A generator declares which arguments must be bound, so a query cannot ask it to list every path on
  a board.
- A Datalog module's derived relation belongs to that engine. A Go rule that needs it promotes it to
  a base relation, as C29 says.

A template or a rule can register a **reference** implementation, usually Datalog, and a **fast**
one in Go, under one name and parameter schema. The catalog runs the fast one, and a debug option
runs the reference. A parity gate runs both over the example corpus and fails on any difference in
verdicts, context entities included. A pair passes only when some corpus board gives a finding from
it, so an unexercised template cannot pass by finding nothing. `TestCrystalDatalogParity` does this
by hand for one rule.

## What changes today

| Change | State |
|---|---|
| Net role vocabularies and `voltage` become the default pack's assignments, in `core/classify/defaultpack.yaml`, and a project's `assign:` list adds its own | built (agni 2412, 2414) |
| `net.role` and `net.nominal_voltage` become views over properties, so existing rules keep reading them | built (agni 2412, 2414) |
| Overlaps, `conflicts_with`, `net.conflicting_property`, `assignment-overlap` and `yields_to:` | built (agni 2415) |
| Datasheet volts claims, `volts-agreement`, and the effective, max and min readings | built (agni 2418, 2462) |
| The key schema with types and tolerances | built (agni 2413) |
| `DesignIntent.nets` rows as declared claims, keyed by a name or a pin selector | built (agni 2416) |
| Pin claims from the datasheet, and pin overrides | built (agni 2417) |
| Classes and the supply-pin inference as assignments | still vocabularies |
| Text keys such as `domain` in the agreement rule | not built, volts only |
| Templates, reference and fast pairs, and the parity gate | proposed |
| `DesignIntent`'s modules, sequences, strap groups and IO map as templates | with the profiles page |

- An override beats the whole assignment on the nets both select. Beaten claims are kept on the net
  with `overridden_by` set and show in `net.overridden_property`, so `net.property` holds the claims
  that count.
- A power-output pin's datasheet row becomes a volts claim on that pin's net. A switching
  regulator's row goes past its inductor, onto the net its feedback reads (agni 2462).
- `classify.ReadProperty` and `net.reading` give the readings, and `supply-exceeds-abs-max` reads
  `volts.max`.
- An intent row with a nominal or a domain becomes a declared claim, producer `intent:<key>`. It
  finds its net by name, or by `select: {pin: U4.VDDIO}`, which declares a nominal and a domain
  only. `intent/selector-unmatched` reports a selector that finds nothing.
- `voltage-domain-mismatch` decides only whether a declared rail is present, and `volts-agreement`
  compares its voltage. Rev 2's rename reads "the design declares 1.8 V, and the datasheet says
  2.94 to 3.06 V".
- `pin-claims-agree` reports a pin override that departs from the datasheet at info severity.
- `classify.Agree` compares `volts` only. A name's `PMIC` and a declaration's `core` are two
  vocabularies, not a disagreement.

## Constraints this touches

C30 would extend to the new primitives with this text. "Producers, selectors, templates
and predicates are engine-neutral primitives in `core/`. An authoring shape registers
implementations of them and is never their interface. A template or rule with a reference and a
fast implementation passes a parity gate over the example corpus, on at least one board where it
finds something." The amendment comes with the first template ticket and its test. C20 holds,
since patterns run at ingestion. C24 holds, since a typed key carries SI units.

## Open questions

None at the moment. The decisions on this page were taken in review on 2026-12-12.
