---
title: "Names, intent and properties"
description: "A proposed model in which a net's name, a design's intent and a datasheet each make claims about an entity, and checks compare the claims."
---

This page is a proposal. Nothing on it is built yet. It covers names and intent. Paths, interface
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
| net `PMC_IO_3V3` | `volts` | 3.3 | name, pattern `rail-volts` group `volts`, `packs/team` |
| net `PMC_IO_3V3` | `domain` | `pmc` | name, pattern `rail-volts` group `domain`, `packs/team` |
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
    match: '^(?P<domain>[A-Z]+)_(?P<type>IO|CORE|AUX)_(?P<volts>\d+V\d+)$'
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

Patterns and tables are the same kind of thing. A pattern generates a table, and a person writes a
table by hand. So a naming convention and a design's intent stop being two features. Both produce
properties.

## Keys and scope

A property names its entity in one of two ways.

**By name, in a scope.** A net's name is unique in one design. A component's designator is unique
in one design. A pin's name is local to a part, so `VIN` on an LDO and `VIN` on a buck converter mean
different things. A pin property therefore belongs to a part type and a pin name, such as
`(TPS62130, VIN) → {role: power_in}`. It sits in a part library or a datasheet pack, not in a design.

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

A producer that sets an unknown key fails at load time, and so does a value of the wrong type. The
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

## Where producers live

- **A pack** holds name patterns, the key schema, and tables shared across designs. A project, a
  series or a design can attach it ([Series and revisions](../series-and-revisions/)).
- **A design** holds its own table, which is what intent becomes, at `designs/{design}/intent`.
  A new revision copies it forward from its predecessor, as artifacts are copied.
- **A part library or a datasheet pack** holds pin tables keyed by part type and pin name.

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

One generic rule per key does this, with a tolerance taken from the key's type. It is not one rule
per vocabulary. A finding names both claims and both sources.

Rules that need one value, such as "a capacitor on a rail must be rated at three times the rail",
read an **effective** value. That value comes from the first source present in a fixed order:
derived, then declared, then name. A rule can also ask for one source by name. Disagreement between
sources is reported by the agreement rule, so a derating rule never has to report it.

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
does it for every pair.

## What changes today

- `NamingLexicon`'s vocabularies become patterns with named groups that set schema keys.
  The shipped lexicon becomes the engine's default pack.
- `net.role` and `net.nominal_voltage` stay as relations. Each becomes a view over properties, so
  existing rules keep reading them.
- `DesignIntent.nets` becomes a design table. A name key keeps working, and a selector key becomes
  possible.
- `DesignIntent`'s modules, sequences, strap groups and IO map are structural. They move to templates
  with the profiles page.
- `voltageDomainRule` becomes the generic agreement rule on `volts` and `domain`.

## Constraints this touches

C30 would extend to the new primitives. A proposed text follows. "Producers, selectors, templates
and predicates are engine-neutral primitives in `core/`. An authoring shape registers
implementations of them and is never their interface. A template or rule with a reference and a
fast implementation passes a parity gate over the example corpus." C20 holds, since patterns run at
ingestion. C24 holds, since a typed key carries SI units.

## Open questions

- Is the effective-value order right? A board with no datasheet seeded has no derived voltage, so
  its rules read the declared value, then the name.
- Does each key's tolerance come from its type, or can the schema set one per key?
- Does a pin table belong in a pack, or in the datasheet layer's part records?
- Should a property from a name set a value that a table already set, or does the table win?
