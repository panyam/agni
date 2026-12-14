---
title: "param.pin"
description: "a pin the part's datasheet declares, keyed by its spec-local id, with the printed name and its function (power_input / ground / bidirectional / no_connect / ...; needs datasheet parameters)"
---

### What it is

`param.pin(mpn, pin, name, function)` yields one row for each pin that a datasheet declares, for
every part that joined to the design. The key is the manufacturer part number (`mpn`) and the pin's
**spec-local id**. The row carries the pin's printed `name` (`VCCA`, `GND`, `NC`) and its
`function` token: `power_input`, `power_output`, `ground`, `input`, `output`, `bidirectional`,
`passive`, `no_connect`, or `unspecified`.

The key is the id and not the name, and that is deliberate. A part routinely prints one name on
several terminals, so a name-keyed relation would merge two pins that may carry different limits.
The pin contract exists to keep exactly those pins apart. The name is published as a value, so
a query can still match on it and a finding can print it.

`unspecified` is an ordinary answer here, unlike `unspecified` on `param.range`'s kind. A pin
function table may have no type column at all, and a pin whose name and number are known is still
worth recording.

This is the datasheet tier of the query surface. It is EMPTY unless `agni` runs with `--datasheets <dir>`
pointing at a seeded `PartSpec` corpus. It is also empty for a spec seeded before pin binding
existed. A rule reading it then reports not-applicable rather than a false pass.

### For hardware engineers

One row is one line of the part's pin function table. `function` is that table's Type column
(I, O, I/O, P, G, NC) as a word, so you can ask questions like "which terminals of this part are
supplies" without knowing the vendor's naming habits.

This relation does NOT tell you which leg of the package a pin is. A pin here is a terminal of the
die, and its number depends on which body the part ships in, so the same terminal can be leg 14 in
one package and leg 11 in another. Numbering lives in the contract rather than on this relation.
`param.ResolvePin` maps a schematic's pin onto one of these ids. That mapping can legitimately
REFUSE, for an ambiguous name with no package identified or for a name and a number that disagree,
and a datalog join has no way to refuse. See
[pins and packages](../../../../docsite/content/reference/pins-and-packages.md) for the physical
picture.

### For software engineers

This is the dimension table for the pin tier, with a stable id per terminal and two descriptive
columns. `param.pin_range` is the fact table. It references this one, and the two join on
`(mpn, pin)`.

Think of `mpn` as the type and `pin` as a field on that type. A design may place fifty instances of
the part; nothing here is per-instance, and no reference designator appears in this relation at all.
To get from an instance to a pin, go through the netlist tier (`component.mpn`, then `pin.net`),
not through this one.

### Go projector

`paramPinFacts` in `stdlib/relations/facts.go` walks `Model.Components()`, resolves each component's
MPN and spec, and dedupes by MPN. A `PartSpec` describes a type, so emitting per component would
multiply every fact by its placement count. It then emits one row per `spec.Pins` entry via
`specParamPinRows`. `Object` is `Pin.id`, `Value` is `Pin.name`, `Qualifier` is the function token,
and `Cites` is the pin's own datasheet provenance, which `param.Validate` requires. Empty without
`--datasheets`.

### Datalog

Both queries need `--datasheets`. List every supply terminal of every seeded part:

```
param.pin(?mpn, ?pin, ?name, "power_input") => ?mpn, ?pin, ?name
```

Find parts that print one name on more than one terminal, the case that makes a name
unusable as a key:

```
param.pin(?mpn, ?a, ?name, ?f), param.pin(?mpn, ?b, ?name, ?g), ?a != ?b => ?mpn, ?name, ?a, ?b
```
