---
title: "Paths, interfaces and profiles"
description: "A proposed path primitive over nets and pins, interfaces as groups of entities, and interface profiles as instances of shared rule templates."
---

This page is a proposal. Nothing on it is built yet. It builds on
[Names, intent and properties](../names-intent-and-properties/), which turns names, intent and
datasheets into properties, and on agni issue 374, which first set out path patterns.

## A pull-up that is not one

Picture an I2C bus with a 33 Ω series resistor on SDA and no pull-up at all. `i2c-pull-up` passes
it. The rule asks whether a resistor connects to the net, because that was the question it could
state, and the series resistor answers yes. The real question is whether a resistive path runs from
SDA to a rail without crossing ground. Nothing in the engine can state that question, so every rule
that needs a path writes its own walk.

## Paths today

Three mechanisms answer path questions, and each was written separately.

- **Walk kinds** in `core/check/walk.go` decide which parts a walk crosses. `series` crosses
  two-terminal series parts, `small-parts` crosses parts with up to four connected pins, and `all`
  crosses every fitted part. The viewer offers the three side by side.
- **Walk goals** in `core/check/walkgoal.go` ask `pin`, `pull-up` or `rail` from a net a walk
  reached, and each answer carries its route.
- **Guards** in `core/check/guards.go`, such as `PullUpPathToRail`, `TVSReachable` and
  `PowerPathProtection`, each hand-code a walk with a hop limit of their own.
  `ProtectionReachHops` is 2 and `PowerPathReachHops` is 3.

The Datalog predicate `net.reaches` walks a fixed set of part classes. `reaches(n, r, 2)` binds
exactly two hops, since a Datalog argument binds by equality, and most callers meant "within two".
It returns no path, so a finding cannot say which parts the route crossed.

## The graph

A path runs over nets and pins.

- A **net** is a node. So is a **pin**, named by its part and its pin.
- A **connection** edge joins a pin to the net it sits on.
- A **crossing** edge joins two pins of one part. A two-terminal part has one crossing. A part with
  paired pins, such as a level translator's A2 and B2, has a crossing between each pair and no
  other. The naming lexicon's `through_pair` vocabulary names those pairs today. In this model it
  becomes a pin property from a pin table.

Pins are nodes so that a question can start or end at one. "A clamp sits between connector J1's
pin 3 and the MCU pin it reaches" names two pins, not two nets. A net-only graph would lose which
pin of a part a walk entered and left.

## Edge classes

An edge class says which crossings a path may take. A pack defines edge classes, and the engine's
default pack defines the ones the walks use today.

```yaml
edge_classes:
  resistor:    {part: {class: resistor}}
  series:      {part: {class: [resistor, inductor, ferrite, fuse, net_tie]}, through_rails: true}
  small-parts: {part: {connected_pins: {max: 4}, class: {not: connector}}, paired_pins: true}
  all:         {part: {}, stop_at: {role: rail}}
  filter:      {part: {class: [ferrite, capacitor]}}        # a team's own class
```

A class is a filter over the crossed part's properties. So a team that adds a property, such as
`population: optional`, can define a class that skips optional parts. The walk kinds become these
three definitions, and a team's pack can add more or override one.

## Path patterns

A path pattern reads like a regular expression. Its alphabet is edge classes, and its anchors are
node tests over properties.

```
net(role=i2c) -[resistor]{1,4}-> net(role=rail) !via net(role=ground)
pin(part.class=connector) -[series]{,2}-> net(?n)
net(?a) -[series]*-> net(?b)
```

- `-[resistor]{1,4}->` crosses one to four resistors. A bound is always a range, so "within two" is
  `{,2}` and the exact-hop trap goes away.
- `!via` names nodes the path must not pass through.
- `?n` binds a variable for the rest of the rule.

A pattern compiles to an automaton over edge classes. The engine searches the product of the graph
and the automaton, which costs about (nodes + edges) × automaton states. Every match keeps the
route it took. A route visits each node at most once, so a cycle in the circuit never yields an
endless path.

## Matches and their routes

A match is a value with an id. Two relations expose it.

- `path(Pattern, From, To, P)` holds when pattern `Pattern` matches from `From` to `To` with match
  `P`.
- `path_step(P, I, Entity)` lists match `P`'s steps in order, pins, parts and nets.

A finding cites its match, so it can say "SDA reaches 3V3 through R7 then R12". Go reads the same
matches through `check.Paths(model, pattern, from)`.

## How Datalog calls it

The path search is Go. It registers as a generator predicate through `facts.RegisterPredicate`, as
C29 provides. Its `From` argument must be bound, so a query cannot ask for every path on a board,
and the engine refuses one that tries. A Datalog rule combines path atoms with any other fact.

```
unpulled(N) :- net.property(N, role, i2c), not pulled(N).
pulled(N)   :- path("net -[resistor]{1,4}-> net(role=rail) !via net(role=ground)", N, _, _).
```

Branching and parallel structure are conjunctions of path atoms, as agni issue 374 sets out. "SDA has
two pull-ups" is two `path` atoms from SDA whose matches differ. "R1 and R2 both sit between X and
Y" is two atoms that share both ends.

## What moves

- The walk kinds become the default pack's `series`, `small-parts` and `all` edge classes. The
  viewer's walk keeps offering them, read from the pack.
- The walk goals become patterns. `pull-up` is the pattern above.
- Each guard becomes a pattern, and its hop limit becomes the pattern's bound, visible where the
  rule states it.
- `net.reaches` stays as a relation for existing rules, defined by a pattern with a range bound.
- `i2c-pull-up` uses the pull-up pattern, so a series resistor no longer passes it.

## Interfaces are groups

A CAN bus is more than its nets. It is CANH and CANL on the line side, TXD and RXD on the logic
side, a controller, a transceiver, a terminator, and maybe a connector. Each member plays a role.
Board CAN1 and board CAN2 are two instances of the same kind of thing.

A property belongs to one entity. An interface is the first case where a check needs a set of
entities, each with a role, treated as one thing. So the model adds a **group**.

- A **group kind** is declared in a pack. It names a key property that tells one instance from
  another, a role property, and the roles a complete instance has.
- A **group** is every entity that has the same value of the key property. Its members' roles come
  from the role property.

```yaml
group_kinds:
  can-bus:
    key: bus                 # entities with bus=CAN1 form one group
    role: signal             # each member's role
    roles:
      line:  [CANH, CANL]
      logic: [TXD, RXD]
      parts: [controller, transceiver, terminator]
```

The members get their properties from producers, as any property does. Net names give a net its
`bus` and `signal`.

```yaml
patterns:
  - match: '^(?P<bus>CAN\d*)_(?P<signal>CANH|CANL|TXD|RXD)$'
    applies_to: net
    sets: {interface: CAN}
```

A pin table gives the same properties from the part's side. `(TJA1051, CANH) → {interface: CAN,
signal: CANH}` says the transceiver's pin plays CANH, whatever the net is called. C20 prefers
structural evidence over names, and a pin role is structural. When a net's name and the pin on it
disagree about `signal`, the agreement rule from the properties page reports it.

So an interface has no special status in the engine. It is a group kind that a pack declares.
Groups also cover what other features hand-code today. A differential pair is a group of two nets.
An intent module is a group of components. A strap group is a group of nets read together. A power
domain is a rail, its regulator and its loads.

## Templates

A template is a rule with parameters. It applies to every group of a kind, or to entities a
selector returns. The six requirement types that profiles have today become six shipped templates,
and none of them is specific to one interface.

| Template | Asserts | Parameters |
|---|---|---|
| `roles-present` | every listed role has a member in each group | group kind, roles |
| `host-present` | a part plays the host role in each group in use | group kind, host role |
| `pulled-up` | each listed member reaches a rail through the pull-up pattern | group kind, roles |
| `not-dangling` | each member net reaches a pin other than its own driver | group kind |
| `terminated` | a terminating part crosses between two members | group kind, high role, low role |
| `esd-protected` | each member that reaches a connector reaches a clamp first | group kind, clamp edge class |

Each template has a reference implementation in Datalog over `path` and the group relations. A
template that is too slow gets a fast one in Go, and the parity gate from the properties page holds
the two to the same verdicts. Today's `onSignalNets` scoping, which skips a rule when a scoped
request touches none of its nets, becomes part of the fast path's contract.

## A profile becomes a module

A profile today is YAML that Go expands into Datalog programs. `stdlib/profiles/termination.go`
builds the termination program with `core/query`'s builder, and it calls `net.reaches`. So the
profile YAML is already a list of parameters for code that writes Datalog. This model makes that
explicit.

```yaml
module: can
group_kinds: {can-bus: {...}}           # as above
patterns: [...]                         # binding, as properties
assert:
  - {template: roles-present, params: {kind: can-bus, roles: [CANH, CANL, TXD, RXD]}}
  - {template: host-present,  params: {kind: can-bus, host: controller}}
  - {template: terminated,    params: {kind: can-bus, high: CANH, low: CANL}}
  - {template: not-dangling,  params: {kind: can-bus}}
  - {template: esd-protected, params: {kind: can-bus, clamp: tvs}}
```

A module sits in a pack. Today's `suffix:` matcher, the anchor-stem instancing in
`stdlib/profiles/instance.go`, and the host binding by attribute or device class all become
patterns and pin tables that set properties. The shipped profiles for SPI-NOR, eMMC, SD, CAN, LIN,
A2B, PCIe, SGMII and MDIO become modules in the default pack. Each module keeps its current rule
names, so a report reads the same.

## Intent's structural parts

Intent's `modules`, `sequences`, `strap_groups` and `io_map` are assertions about structure. Each
becomes a template that a design's table instantiates, and each names its entities by selector.

- `modules` uses a `count` template over a group of components of one class.
- `sequences` uses an `ordered` template over rails and their power-good and enable nets.
- `strap_groups` uses a `strapped` template, which reads a group of nets as a value.
- `io_map` uses a `routed` template, which takes a path from a named pin to a named pin.

## Constraints this touches

C29 holds. The path search is a Go generator that Datalog calls, and the match and its route are
base relations. C20 holds, since patterns and pin tables run at ingestion. C30's amendment on the
properties page covers templates and their parity gate.

## Open questions

- Node tests as property filters (`net(role=i2c)`) replace agni issue 374's `net(:i2c)`. Should the
  short form stay as sugar for `role=`?
- Counting needs aggregation, for "exactly one pull-up" and "terminated twice". Should jaala add
  aggregates, or should the path generator expose a Go count? Aggregates would serve rules beyond
  paths.
- A CAN group spans a transceiver, with a logic side and a line side. Is that one group with two
  role sets, or two groups linked through the transceiver?
- How many matches may one `path` atom return before the engine stops and says so? Today's
  `walkHopNetCap` stops a hop at 64 nets.
