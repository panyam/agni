---
title: "Names, intent and properties"
description: "A proposed model in which a net's name, a design's intent and a datasheet each make claims about an entity, and checks compare the claims."
---

This page is a proposal, and parts of it are built. "What changes today" says which. It covers names
and intent. Paths, interface
profiles, and how the viewer and the API show all of this come in later pages.

## Two failures on one rail

Picture a board with a rail named `PMIC_IO_1V8`. The design's intent declares it at 1.8 V in the
`core` domain. In rev 18 an engineer moves the rail to 3.0 V and renames it `BLAH_3V0`. The check
reports that the declared rail is absent. The architecture did change, but the finding says a net
went missing.

Picture a second engineer who keeps the name `PMIC_IO_1V8` and swaps the regulator for one that puts
out 3.0 V. The check passes. The name says 1.8 V and the intent says 1.8 V, so they agree. Nothing
compared either of them with the circuit.

Both failures come from how the pieces fit today.

- The naming convention reads a voltage off a name. Its `voltage` vocabulary holds patterns with
  capture groups, matched one token at a time. The first group holds the whole volts and a later
  group holds the fraction. The result is the fact `net.nominal_voltage`. Volts is the only key a
  name yields, so `PMIC` and `IO` are dropped.
- Intent is `DesignIntent.nets`, a map from a net NAME to its nominal voltage, domain and other
  values.
- `stdlib/rules/intent/domains.go` compares the declared nominal with the voltage read from the
  name, and fails when the declared net is absent.

No fact records which pattern produced a value, so nobody can ask "how do we know it is 1.8 V".

## A name is a claim

An engineer names a net `PMC_IO_3V3` to say three things about it. The domain is `pmc`, the type is
`io`, and the rail sits at 3.3 V. The name is a map of properties written in a compact form.

Intent is a map of properties too, written out in full. A datasheet adds more, such as a regulator's
output voltage, and so does circuit analysis, such as the voltage a feedback divider sets. All of
these are claims about an entity. So this page proposes one shape for every one of them.

```
property(entity, key, value, source)
```

| entity | key | value | source |
|---|---|---|---|
| net `PMC_IO_3V3` | `volts` | 3.3 | name, pattern `rail-volts` group `volts`, `libraries/team` |
| net `PMC_IO_3V3` | `domain` | `pmc` | name, pattern `rail-volts` group `domain`, `libraries/team` |
| net `PMC_IO_3V3` | `volts` | 1.8 | declared, `designs/d81c` intent |
| net `PMC_IO_3V3` | `volts` | 3.0 | derived, U7's output voltage from its datasheet |

A check then compares claims. Do the name, the declaration and the circuit agree on `volts`? The
second engineer's board fails that comparison, since the circuit says 3.0 V.

## Producers

A producer emits properties. Four kinds exist.

**A name pattern** is a regular expression with named groups. Each group's name is a key, and the
text it matched is the value. One pattern covers every net that follows the house style. On a board
with two thousand nets, nobody writes the maps by hand.

```yaml
patterns:
  - name: rail-volts
    applies_to: net
    match: ['^(?P<domain>[A-Z]+)_(?P<type>IO|CORE|AUX)_(?P<volts>\d+V\d+)$']
    sets: {role: rail}
```

`sets` adds fixed properties to every match. A group's value passes through the key's type, so
`3V3` becomes 3.3 V. The token grammar that the voltage vocabulary uses today becomes this type's
parser.

**A table** maps an entity's key to a property map, written out. It covers exceptions and names that
follow no pattern. Intent becomes a table.

```yaml
table:
  - net: VBAT
    set: {role: rail, volts: 3.7, domain: battery}
  - select: rail_feeding(U3, VDDIO)
    set: {volts: 1.8, domain: io}
```

**A datasheet** emits properties of a part and its pins, from the params the datasheet layer
already seeds.

**A derivation** emits properties computed from the circuit, such as the voltage a regulator's
feedback divider sets. It is Go code, or a rule in any engine that registers one.

Patterns and tables are the same kind of thing, an **assignment**. An assignment is a selector and
a property map. It says "for every entity this selects, set these properties". A pattern is a
selector over names whose captures fill the map, so each match gets its own values. A table row is a
selector with no captures, an exact name or a query, and its map is the same for every match. A pin
table row selects a part type and a pin name. So a naming convention and a design's intent stop
being two features. Both are lists of assignments. Only derivations compute their values.

## Keys and scope

A property names its entity in one of two ways.

**By name, in a scope.** A net's name is unique in one design. A component's designator is unique
in one design. A pin's name is local to a part, so `VIN` on an LDO and `VIN` on a buck converter mean
different things. A pin property therefore belongs to a part type and a pin name, such as
`(TPS62130, VIN) → {role: power_in}`. A pin's role is a fact about the part, the same on every
board, so pin tables live in the datasheet layer's part records, each cited by document revision and
page. A pack or a design can override a pin's role for its own scope with an assignment that selects
the part and the pin. The override is a declared claim against a datasheet claim, so the agreement
rule reports it at info severity. A board that wires a transceiver's STB pin as a plain input says
so, and a reviewer sees it.

**By selector.** A selector is a query that returns entities, such as "the rail feeding U3's VDDIO
pin". It finds its entity whatever the entity is called.

The two answer different questions, and neither replaces the other. A claim made by a name should
follow the name. Rename `PMIC_IO_1V8` to `BLAH_3V0`, and the name now claims 3.0 V, which is right,
because that claim was only ever what the name said. A claim that should outlive a rename, such as
"the IO rail is meant to be 1.8 V", is keyed by a selector. After the rename the selector still finds
the rail and sees 3.0 V. The finding then reads "the IO rail moved from 1.8 V to 3.0 V".

A selector that matches nothing is its own finding, "no rail feeds U3's VDDIO pin". It never reads as
a property that disagrees.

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

Since agni issue 2413 a lexicon's `keys:` block declares them, with types `string`, `enum`, `voltage`
and `current`, an enum's values and a numeric key's `tolerance`. The engine's own keys sit in the
default pack, and a pack may tune an engine key's tolerance but not change its type. A name's voltage
widens into a range by its key's tolerance, 5% unless set, and an intent row declares `min` and `max`
or a `nominal` and its `tolerance`. A producer that sets an unknown key fails at load time, and so does a value of the wrong type. The
error names the pattern or the table row. The engine ships a schema for the keys its rules read,
such as `role` and `volts`. A pack adds keys of its own, and a pack's rules can read them.

The lexicon's vocabularies today are all keys of this schema. `rail`, `ground`, `feedback`,
`switching`, `control` and `gate_drive` become values of `role`. `voltage` becomes the type of
`volts`. `i2c`, `diff_pair` and `no_connect` become patterns that set `bus`, `pair` or `role`.

## Provenance

Every property records its source. For a pattern that means the pack, its content hash, the pattern
and the group. For a table it means the pack or the design, and the row. For a derivation it means
the producer and the entities it read. So "how do we know `PMC_IO_3V3` is 3.3 V" always has an
answer, and the viewer can show it beside the entity.

The first half exists (agni 2411). Ingestion stamps `role` and `volts` on nets, `class` on
components and `role` on pins, each with a `PropertySource`. Until packs exist, a name claim's origin
is `builtin` or `conventions` with the lexicon's content hash, and its rule is the pattern that
matched. `net.property`, `component.property` and `pin.property` read them.

## Where producers live

- **A pack** holds name patterns, the key schema, and tables shared across designs. A project or a
  design can attach it, and a new revision copies its predecessor's attachments
  ([Series and revisions](../series-and-revisions/)).
- **A design** holds its own table, which is what intent becomes, at `designs/{design}/intent`.
  A new revision copies it forward from its predecessor, as artifacts are copied.
- **The datasheet layer** holds pin tables keyed by part type and pin name, and a pack or a design
  overrides a row with an assignment.

The naming convention runs once at ingestion, as C20 requires. Properties are stamped on the
snapshot, and the check path reads them. A snapshot already names its packs, so one design under two
pack sets is two snapshots with two sets of properties.

## Validation

Most checks on properties ask one question. Do the claims about one key on one entity agree?

- **Name against derived** catches the second engineer's board. The name says 1.8 V and the
  regulator says 3.0 V.
- **Declared against derived** catches an architecture change that renamed the rail to match. The
  selector says the IO rail was meant to be 1.8 V, and the circuit now says 3.0 V.
- **Declared against name** catches a rail labelled for one voltage and declared at another.

One generic rule per key does this. It is not one rule per vocabulary. A finding names both claims
and both sources.

A numeric claim carries a range, and two claims agree when their ranges overlap.

- A derivation reports a range, since a regulator's output is a typical value and a tolerance.
- Intent can declare a range for one entity: `VBAT: {volts: {min: 3.0, max: 4.2}}`, or
  `VDD_CORE: {volts: {nominal: 0.9, tol: 1%}}`.
- A name gives a point. The key's schema sets the default tolerance a point claim gets, so `0V9`
  reads as 0.9 V ± 2% when the schema says 2%.

So a core rail declared at 0.9 V ± 1% disagrees with a divider that sets 0.93 to 0.95 V, and a
battery declared from 3.0 to 4.2 V agrees with a derived 4.2 V. The person who knows a rail's
tolerance writes it. Overlap cannot catch a wrong source that lands inside a wide range, such as an
LDO's 3.3 V wired onto that battery net. A structural template catches that one.

Rules that need one value read it in a way the rule states, so the reading is visible in the rule and
in its findings.

- `volts.effective` takes the first claim present: derived, then declared, then name. It suits
  identity keys such as `domain`, `role` and `bus`, which seldom have a derived claim, so declared
  beats name.
- `volts.max` takes the highest value across every claim and range. Absolute-maximum and derating
  rules read it.
- `volts.min` takes the lowest. Brown-out and minimum-supply rules read it.

A finding names the claim it used, such as "3.3 V, from the name; the regulator's minimum output is
3.2 V". Disagreement between sources is reported by the agreement rule, so a derating rule never has
to report it.

## When assignments set the same key

Two assignments can set one key on one entity in three ways, and each has its own answer.

**Two assignments of one kind in one list.** Take `12V_FB`, a buck converter's feedback tap. A rail
pattern matches its `12V` prefix and sets `role: rail`. A feedback pattern matches its `_FB` suffix
and sets `role: feedback`. An overlap like this is an error until it is resolved, and list order
never resolves it. The error is reported once per pair of assignments, never once per net, since
one convention can overlap on a hundred nets.

```
role on 12V_FB, 5V_SW, VDD_3V3_EN and 97 more nets: "rail" and "feedback" both set it.
```

Two assignments that set a key to the same value do not overlap. `PMIC_IO_1V8` gets `role: rail`
from the default pack's rail assignment and from a project's `rail-volts`, and both claims count.

A pack resolves an overlap once, with `overrides:` on the assignment that wins.

```yaml
- name: feedback
  match: ['_FB$']
  sets: {role: feedback}
  overrides: [rail]
```

A project cannot edit the pack, so it resolves an overlap with a pack assignment from the losing
side, with `yields_to:`. That has the same effect as the winner naming it in `overrides:`.

```yaml
- name: rail-prefix
  match: ['^[0-9]+V[0-9]*_']
  sets: {role: rail}
  yields_to: [feedback, switching]
```

A one-off entity is resolved by a row for that entity. The default pack ships the resolutions that
`Model.IsRailNet` used to hard-code. Its feedback assignment beats ground too, so `GND_SENSE` is a
feedback line rather than an overlap. Until an overlap is resolved, the board still opens. Both
claims stay on the net with `conflicts_with` set, neither counts, and the key has no value from the
name. The net drops out of every rule that reads the key, and the `assignment-overlap` rule reports
the pair at error severity and says the key is ambiguous on each net. A guess would hide the rail
from every rail rule, or call a feedback tap a rail.

**The same kind from two layers.** The project's pack and DV1's own pack both read `domain` from
names. Layers do not replace each other by key. Two assignments from any layers that disagree are an
overlap, resolved as above, since a silent replacement is the kind of rule nobody can debug. A
vocabulary block in a project, such as `net: rail: patterns:`, adds patterns to the pack's
assignment of that name rather than making a second assignment, so it never overlaps the pack. The
"why" view shows which layer supplied each claim.

**Different kinds.** A name, an intent row, a datasheet and a derivation are four kinds of claim.
Claims of different kinds are never merged. All are kept with their sources, and the agreement rule
compares them. Merging them would hide the rename case and the regulator case this page opens
with.

Some checks are not comparisons. Bus termination, power-up order, module counts and "a clamp sits
between each connector pin and the device it protects" are structural. They stay as rule templates,
and the next page covers them with profiles and paths. They get simpler under this model, since
bus membership becomes a property read off the name (`bus: CAN1`, `signal: CANH`). A template reads
properties rather than matching name suffixes itself.

## Engine-neutral primitives

Datalog is one way to write a rule. It is not the interface. C29 keeps the fact layer free of any
query engine, and C30 makes `check.Rule` the rule primitive with every authoring shape a peer. This
model adds four primitives, and each one is engine-neutral in the same way.

| Primitive | Takes | Gives |
|---|---|---|
| Producer | the Model and a pattern, a table or params | properties, each with its provenance |
| Selector | the Model and parameters | a set of entities |
| Template | a parameter schema and values | a `*check.Rule` |
| Predicate | the Model and bound arguments | tuples, as a filter or a generator |

A pack or a design names a template, a selector and their parameter values. It never names an
engine.

Go primitives are available to every engine. A walk written in Go registers as a generator
predicate through `facts.RegisterPredicate`, so a Datalog rule calls it as a relation. A generator
declares which arguments must be bound, so a query cannot ask it to list every path on a board. A
relation that a Datalog module derives stays in that engine. A Go rule that needs it promotes it to
a base relation, as C29 already says.

A template or a rule can register two implementations under one name and one parameter schema. The
**reference** one is usually Datalog, since users write it with a short edit-and-run loop. The
**fast** one is Go. The catalog runs the fast one when it exists, and a debug option runs the
reference. A parity gate runs both over the example corpus and fails on any difference in verdicts,
context entities included. `TestCrystalDatalogParity` does this today for one rule by hand. The gate
does it for every pair. A pair passes only when at least one corpus board gives a finding from it,
so a template that no example board exercises cannot pass by finding nothing.

## What changes today

- `NamingLexicon`'s vocabularies become patterns with named groups that set schema keys.
  The shipped lexicon becomes the engine's default pack.
- `net.role` and `net.nominal_voltage` stay as relations. Each becomes a view over properties, so
  existing rules keep reading them.

The first two exist (agni 2412, 2414). The net role vocabularies and `voltage` are the default
pack's assignments, in `core/classify/defaultpack.yaml`, and a project's `assign:` list adds its own.
An override beats the whole assignment on the nets both select. The beaten claims stay on the net
with `overridden_by` set, and `net.overridden_property` lists them, so `net.property` holds the
claims that count. Pins, classes and the supply-pin inference are still vocabularies. Pins move with
agni 2417.

Overlaps and the agreement rule exist too (agni 2415, 2418). Two assignments that disagree mark
both claims with `conflicts_with`, `net.conflicting_property` lists them, and `assignment-overlap`
reports each pair once. A project's assignment loses to a pack's with `yields_to:`. A seeded part
whose pin table names a power-output pin puts its datasheet output row on that pin's net as a volts
claim with a range. A switching regulator's row goes past its inductor, on the net its feedback
reads (agni 2462). `volts-agreement` compares volts claims of different kinds by range.
`classify.ReadProperty` and `net.reading` give the effective, max and min readings, and
`supply-exceeds-abs-max` reads `volts.max`. A name still gives a point, since the key schema with its
tolerances is agni 2413.

Intent rows and pins are claims too (agni 2416, 2417). Each `DesignIntent.nets` row with a nominal
or a domain becomes a declared claim, producer `intent:<key>`, on the net it finds. A row finds its
net by its key as a name, or by `select: {pin: U4.VDDIO}`, and a selector that finds nothing is
`intent/selector-unmatched`'s finding. A selector row declares a nominal and a domain only today.
`voltage-domain-mismatch` decides presence, and `volts-agreement` compares the declared voltage, so
rev 2's rename reads "the design declares 1.8 V, and the datasheet says 2.94 to 3.06 V". With a
params tier, a seeded part's pin table puts role, interface, signal and channel on each placed pin as
datasheet claims. An assignment with `applies_to: pin` and `pin: {part, pin}` overrides a pin for a
pack or a design, and `pin-claims-agree` reports an override that departs from the datasheet at info
severity.
- `DesignIntent.nets` becomes a design table. A name key keeps working, and a selector key becomes
  possible. The selector key exists for a component pin (agni 2416).
- `DesignIntent`'s modules, sequences, strap groups and IO map are structural. They move to templates
  with the profiles page.
- `voltageDomainRule` becomes the generic agreement rule on `volts` and `domain`. It needs intent
  rows as declared claims first (agni 2416).

## Constraints this touches

C30 would extend to the new primitives. A proposed text follows. "Producers, selectors, templates
and predicates are engine-neutral primitives in `core/`. An authoring shape registers
implementations of them and is never their interface. A template or rule with a reference and a
fast implementation passes a parity gate over the example corpus, on at least one board where it
finds something." The amendment lands with the first template ticket, so the rule and its test arrive
together. C20 holds, since patterns run at
ingestion. C24 holds, since a typed key carries SI units.

## Open questions

None at the moment. The decisions on this page were taken in review on 2026-12-12.
