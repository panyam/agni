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

Since agni issue 2491 a rule set, or a project.yaml, declares edge classes, group kinds and asserts,
and they load and are checked: a link names a kind beside it, an assert names a shipped template and a
declared kind with the parameters that template reads, and an edge class names component classes.
The YAML binds field by field, so a part filter writes `class: [..]`, `not_class: [..]` and
`max_connected_pins: 4`, and an assert's parameters are named fields under `params:`. Nothing
evaluates them yet: path patterns, groups and templates come with their own tickets.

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
- Every node test names its key, as in `net(role=i2c)`. agni issue 374's short form `net(:i2c)` is
  not accepted. A short form would hide which key it tests, and when two keys share a value, such as
  `domain: io` and `type: io`, it would match nothing and say nothing. A short form that resolves
  against the schema and refuses an ambiguous value can be added later without changing any
  existing pattern.

A pattern compiles to an automaton over edge classes. The engine searches the product of the graph
and the automaton, which costs about (nodes + edges) × automaton states. Every match keeps the
route it took. A route visits each node at most once, so a cycle in the circuit never yields an
endless path.

## Matches and their routes

A match is a value with an id. Two relations expose it.

- `path(Pattern, From, To, P)` holds when pattern `Pattern` matches from `From` to `To` with match
  `P`.
- `path_step(P, I, Entity)` lists match `P`'s steps in order, pins, parts and nets. A crossing is
  named as a pin pair, `crossing(RN1, 1, 8)`, so two resistors inside one network count separately.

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

## A cap on matches

One `path` atom returns at most 64 matches by default, as `walkHopNetCap` stops a walk's hop at 64
nets today. A pattern raises its own cap with `{max_matches: 500}`.

Hitting the cap is never a pass. Picture a rule that counts pull-ups, where the second pull-up is
match 65. A cap that cut the list silently would report one pull-up and pass. So a rule whose atom
hit its cap reports inconclusive for that subject, naming the pattern and the cap. A template over
"every path" that hits its cap is inconclusive. A template over "some path" that finds a match before
the cap can still pass, since one match answers it. The check report counts capped atoms, so forty
inconclusive findings from one pattern point at the pattern.

## Counting

Counting is done by the rule language, and the path primitive only returns rows. jaala already
aggregates in answers and in rules, and `stdlib/lib` uses `count(distinct ?tp)` today. No Go count
primitive is added. A Go fast path counts in Go, behind its template.

A rule says what it counts, since the unit changes the answer. Picture SDA with one pull-up, R5, to
a net that reaches 3V3 through a ferrite and, in parallel, a 0 Ω jumper. The pull-up pattern matches
twice. Counting matches reports two pull-ups, and there is one. Counting distinct first crossings
reports one.

```
pullups(N, count(distinct X)) :- path(Pullup, N, _, M), path_step(M, 1, X).
```

- Distinct matches count routes.
- Distinct first crossings count pull-ups, and the shipped `pulled-up` template counts these.
- Distinct parts count components.

## What moves

- The walk kinds become the default pack's `series`, `small-parts` and `all` edge classes. The
  viewer's walk keeps offering them, read from the pack.
- The walk goals become patterns. `pull-up` is the pattern above.
- Each guard becomes a pattern, and its hop limit becomes the pattern's bound, visible where the
  rule states it.
- `net.reaches` stays as a relation for existing rules, defined by a pattern with a range bound.
- `i2c-pull-up` uses the pull-up pattern, so a series resistor no longer passes it.

## Interfaces are groups

An SPI flash interface is more than its nets. It is a clock, a chip select and data lines, a
controller and a flash part, and each member plays a role. A board with two flash parts has two
instances of the same kind of thing.

A property belongs to one entity. An interface is the first case where a check needs a set of
entities, each with a role, treated as one thing. So the model adds a **group**.

- A **group kind** is declared in a pack. It names a key property that tells one instance from
  another, a role property, and the roles a complete instance has.
- A **group** is every entity that has the same value of the key property. Its members' roles come
  from the role property.

```yaml
group_kinds:
  spi-flash:
    key: bus                 # entities with bus=QSPI0 form one group
    role: signal             # each member's role
    roles: [SCK, CS, IO0, IO1, IO2, IO3, controller, flash]
```

The members get their properties from producers, as any property does. Net names give a net its
`bus` and `signal`.

```yaml
patterns:
  - match: '^(?P<bus>QSPI\d*)_(?P<signal>SCK|CS|IO[0-3])$'
    applies_to: net
    sets: {interface: SPI_NOR}
```

A pin table gives the same properties from the part's side. A flash part's record says which pin
plays SCK, whatever the net is called. C20 prefers structural evidence over names, and a pin role is
structural. When a net's name and the pin on it disagree about `signal`, the agreement rule from the
properties page reports it.

A template runs once per group, so a group has to match what should be checked on its own. That
decides how an interface is split into groups.

## A bus with transceivers is a line and its nodes

Picture a gateway board with two MCUs on one CAN bus.

```
  ┌ ─ node MCU1 ─ ─ ─ ─ ─ ─ ─ ─ ┐
    MCU1 ─FDCAN1_TX─▶ U12 TXD   │ U12 CANH ─┬─────────────┬──────────┐      ┌ ─ line CANBUS_A ─ ┐
  │ MCU1 ◀FDCAN1_RX── U12 RXD     U12 CANL ─┼──┬──────────┼──┬───────┼──┐
  └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘           │  │          │  │       │  │     CANBUS_A_H, CANBUS_A_L
  ┌ ─ node MCU2 ─ ─ ─ ─ ─ ─ ─ ─ ┐           │  │       R40 120 Ω   J5 connector, D9 clamp
    MCU2 ─FDCAN2_TX─▶ U13 TXD   │ U13 CANH ─┘  │
  │ MCU2    (RX not wired)        U13 CANL ────┘                            └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘
  └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘
```

The cable side, `CANBUS_A_H` and `CANBUS_A_L`, is one pair of wires that every device shares, along
with the terminator, the connector and the clamp. The chip side exists once per MCU: each MCU's TX and
RX run to its own transceiver. A transceiver translates between the two, so each one has pins on
both sides.

One group for the whole bus would hold two TXD nets and one RXD net. "RXD has a member" would find
MCU1's RX and pass, and MCU2's missing RX would never be asked about. The rule meant "for each MCU,
its RX is wired", and one group can only ask "some RX exists". The names do not help either.
`FDCAN1_*`, `FDCAN2_*` and `CANBUS_A_*` share no prefix, so name patterns alone give three groups.

So a bus whose devices each reach the cable through a transceiver has two group kinds.

- A **line** is the shared cable side: its two wires, the terminators, the clamps and the
  connector. Its templates ask whether it is terminated, protected and complete.
- A **node** is one device's private side: the controller, its TX and RX, and its transceiver. Its
  templates ask whether TX and RX are wired and a transceiver is present.
- A node **attaches** to a line through its transceiver. The transceiver's part record says which of
  its logic pins pair with which of its cable pins, per channel, so a dual transceiver attaches two
  nodes. The link comes from the part, never from net names.

```yaml
group_kinds:
  can-line:
    key: bus
    role: signal
    roles: [CANH, CANL, terminator, connector, clamp]
  can-node:
    key: controller          # one group per controller
    role: signal
    roles: [TXD, RXD, controller, transceiver]
    links: {attaches: can-line, through: transceiver}
```

A template can follow a link, as in "every node attaches to exactly one line, and that line is
terminated". On the gateway board, `roles-present` over `can-node` reports "MCU2's CAN node has no
RXD". On a board with one MCU and one transceiver, the split gives one line and one node, and the
same findings one group would give.

CAN, LIN, RS-485 and A2B use a line and nodes. Point-to-point interfaces, such as SPI flash, eMMC, SD
and PCIe, have one host and one device and use one group. I2C and MDIO have no transceiver, since
every device sits on the shared nets, so the bus is one group and each device is a member.

So an interface has no special status in the engine. It is a group kind that a pack declares.
Groups also cover what other features hand-code today. A differential pair is a group of two nets.
An intent module is a group of components. A strap group is a group of nets read together.

## Domains are groups too

Today a domain is small. `VoltageDomain` in `stdlib/rules/intent/declaration.go` is a name, one
nominal voltage and a list of rail names. Its one rule checks that each rail exists and that its
name states the domain's voltage.

An engineer asks more of a power domain. An MCU pin in the 1.8 V domain drives a part in the 3.3 V
domain, so is there a level shifter between them? The core domain must be up before the IO domain,
so is that order wired? The switched domain is cut in sleep, so does anything in it feed the
always-on domain through a pin? Two domains meet across an isolator, so does any net cross the
barrier?

A domain is a group kind. Its members are rails, the regulators that feed them and the parts they
power, and its key is the `domain` property. That property comes from a name, an intent row or a
selector such as "everything downstream of U7". A signal pin's domain follows from the supply that
powers it, and a pin table says which supply pin powers which IO bank.

Interface templates ask whether one group is complete. Domain templates ask what crosses between two
groups. So a template can take two groups as parameters. "Every path from a pin in domain A to a pin
in domain B crosses a part of class level-shifter" is one path atom over two groups.

## Templates

A template is a rule with parameters. It applies to every group of a kind, or to entities a
selector returns. The six requirement types that profiles have today become six shipped templates,
and none of them is specific to one interface. A seventh, `attached`, checks links between groups.

| Template | Asserts | Parameters |
|---|---|---|
| `roles-present` | every listed role has a member in each group | group kind, roles |
| `host-present` | a part plays the host role in each group in use | group kind, host role |
| `pulled-up` | each listed member reaches a rail through the pull-up pattern | group kind, roles |
| `not-dangling` | each member net reaches a pin other than its own driver | group kind |
| `terminated` | a terminating part crosses between two members | group kind, high role, low role |
| `esd-protected` | each member that reaches a connector reaches a clamp first | group kind, clamp edge class |
| `attached` | each group links to the stated number of groups of another kind | group kind, link target, count |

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
group_kinds: {can-line: {...}, can-node: {...}}   # as above
patterns: [...]                                   # binding, as properties
assert:
  - {template: roles-present, params: {kind: can-line, roles: [CANH, CANL]}}
  - {template: terminated,    params: {kind: can-line, high: CANH, low: CANL}}
  - {template: esd-protected, params: {kind: can-line, clamp: tvs}}
  - {template: roles-present, params: {kind: can-node, roles: [TXD, RXD]}}
  - {template: host-present,  params: {kind: can-node, host: controller}}
  - {template: not-dangling,  params: {kind: can-node}}
  - {template: attached,      params: {kind: can-node, to: can-line, count: 1}}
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

None at the moment. The decisions on this page were taken in review on 2026-12-12.
