---
title: "component.exposed_connector"
description: "a connector the design intent does not declare internal, so the board exposes it to a cable or a hand"
---

### What it is

`component.exposed_connector(ref_des)` yields one row per connector the design intent does not
declare internal. Absence means the part is no connector, or the intent says the connector mates
with another board in the same enclosure.

### For hardware engineers

A cable, a module or a hand reaches the board through an exposed connector, so a discharge can enter
there. A board-to-board header inside a sealed product is no way in, and the design intent can say
so with `internal`. The ESD shapes read this relation to decide which connectors count as exposure.

### For software engineers

A unary predicate over components, keyed by ref-des, so it joins `component.net` and
`component.dnp`. It is narrower than `component.class(?r, "connector")`, since it subtracts what the
intent declares internal.

### Go projector

`exposedConnectorFacts` in `stdlib/relations/facts.go` walks `Model.Components()` and emits a row
where `Model.ExposedConnector` holds. The Go ESD rules ask the same method, so a query and a rule
agree on exposure. A design with no connector yields no rows.

### Datalog

Every exposed connector and the nets it carries:

```
component.exposed_connector(?j), component.net(?j, ?n) => ?j, ?n
```

The exposed connectors the assembled board leaves off:

```
component.exposed_connector(?j), component.dnp(?j) => ?j
```
