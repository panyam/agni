---
title: "Paths, interfaces and profiles"
description: "A proposed path primitive over nets and pins, interfaces as groups of entities, and interface profiles as instances of shared rule templates."
---

This page is a proposal. It builds on [Names, intent and properties](../names-intent-and-properties/)
and on agni issue 374. One part exists. Since agni issue 2491 a pack or a project.yaml declares edge
classes, group kinds and asserts, and `core/pack` loads and checks them. Nothing evaluates them yet.

## A pull-up that is not one

Picture an I2C bus with a 33 Ω series resistor on SDA and no pull-up. `i2c-pull-up` passes it,
because it asks whether a resistor touches the net. The real question asks whether a resistive path
runs from SDA to a rail without crossing ground. The engine cannot state it, so every rule that
needs a path writes its own walk.

{{ includeFile "figures/paths-and-profiles-graph.svg" }}

## Paths today

| Today | Where | Becomes |
|---|---|---|
| walk kinds `series`, `small-parts`, `all`, offered in the viewer | `core/check/walk.go` | default-pack edge classes of the same names |
| walk goals `pin`, `pull-up`, `rail` | `core/check/walkgoal.go` | patterns |
| guards such as `PullUpPathToRail`, each with its own hop limit | `core/check/guards.go` | patterns, the hop limit a bound in the rule |
| `net.reaches`, `net.route` | `stdlib/relations/walk.go` | relations kept, defined by a range-bound pattern |

`net.reaches(n, r, 2)` binds exactly two hops, since a Datalog argument binds by equality, and most
callers meant "within two". `net.route` returns one route per pair, so of two parallel resistors
it names one.

## The graph

A path runs over nets and pins.

- A **net** is a node. So is a **pin**, named by its part and its pin.
- A **connection** edge joins a pin to its net.
- A **crossing** edge joins two pins of one part. A level translator has a crossing between each
  paired pin, such as A2 and B2, and no other. The naming lexicon's `through_pair` names those
  pairs today, and a pin table will.

Pins are nodes so a question can start or end at one, as in "a clamp sits between J1 pin 3 and the
MCU pin it reaches". A net-only graph would lose which pin a walk entered and left.

## Edge classes

An edge class filters the crossed part's properties, so it says which crossings a path may take.
The default pack defines the three walks of today, and a team's pack adds or overrides classes.
The YAML binds field by field to `protos/agni/v1/config/packs.proto`.

```yaml
edge_classes:
  resistor:    {part: {class: [resistor]}}
  series:      {part: {class: [resistor, inductor, ferrite, fuse, net_tie]}, through_rails: true}
  small-parts: {part: {max_connected_pins: 4, not_class: [connector]}, paired_pins: true}
  all:         {part: {}, stop_at: {role: rail}}
  filter:      {part: {class: [ferrite, capacitor]}}        # a team's own class
```

A team that adds a property such as `population: optional` can filter on it through
`part.properties`.

## Path patterns

A path pattern reads like a regular expression. Its alphabet is edge classes, and its anchors are
node tests over properties.

```
net(role=i2c) -[resistor]{1,4}-> net(role=rail) !via net(role=ground)
pin(part.class=connector) -[series]{,2}-> net(?n)
net(?a) -[series]*-> net(?b)
```

{{ includeFile "figures/paths-and-profiles-pattern.svg" }}

- A bound is always a range, so "within two" is `{,2}` and the exact-hop trap goes away.
- `?n` binds a variable for the rest of the rule.
- Every node test names its key, and issue 374's short form `net(:i2c)` is refused. When two keys
  share a value, such as `domain: io` and `type: io`, a short form would match nothing silently.
- A route visits each node at most once, so a cycle in the circuit never yields an endless path.

## Matches and their routes

A match is a value with an id, and a finding cites it, as in "SDA reaches 3V3 through R7 then R12".

- `path(Pattern, From, To, P)` holds when `Pattern` matches from `From` to `To` with match `P`.
- `path_step(P, I, Entity)` lists match `P`'s steps in order. A crossing is a pin pair,
  `crossing(RN1, 1, 8)`, so two resistors inside one network count separately.
- Go reads the same matches through `check.Paths(model, pattern, from)`.

## How Datalog calls it

The path search is Go, registered as a generator predicate through `facts.RegisterPredicate` (C29).
`From` must be bound, so the engine refuses a query for every path on a board.

```
unpulled(N) :- net.property(N, role, i2c), not pulled(N).
pulled(N)   :- path("net -[resistor]{1,4}-> net(role=rail) !via net(role=ground)", N, _, _).
```

Parallel structure is a conjunction of path atoms. "SDA has two pull-ups" is two atoms from SDA
whose matches differ.

## A cap on matches

One `path` atom returns at most 64 matches by default, as `walkHopNetCap` stops a walk's hop at 64
nets today. A pattern raises its own cap with `{max_matches: 500}`.

Hitting the cap is never a pass. If the second pull-up is match 65, a silent cut reports one
pull-up and passes.

| Template asks about | Cap hit | Verdict for that subject |
|---|---|---|
| every path | yes | inconclusive, naming the pattern and the cap |
| some path | yes, a match found first | can pass, since one match answers it |
| some path | yes, no match found | inconclusive |

The check report counts capped atoms, so forty inconclusive findings from one pattern point at the
pattern.

## Counting

The rule language counts, and the path primitive only returns rows. jaala aggregates already, as
`count(distinct ?tp)` in `stdlib/lib` shows. A Go fast path counts in Go, behind its template. A
rule says what it counts, since the unit changes the answer.

{{ includeFile "figures/paths-and-profiles-counting.svg" }}

```
pullups(N, count(distinct X)) :- path(Pullup, N, _, M), path_step(M, 1, X).
```

Once `i2c-pull-up` uses the pull-up pattern, a series resistor no longer passes it.

## Interfaces are groups

An SPI flash interface is a clock, a chip select, data lines, a controller and a flash part, each
in a role. A board with two flash parts has two instances. A property belongs to one entity, so the
model adds a **group**.

- A **group kind** is declared in a pack. It names a key property that tells instances apart, a
  role property, and the roles of a complete instance.
- A **group** is every entity with the same value of the key property. Its members' roles come
  from the role property. For SPI flash the key is `bus`, so every entity with `bus=QSPI0` forms
  one group, and `signal` gives each member its role.

Producers set members' properties. A name pattern such as
`^(?P<bus>QSPI\d*)_(?P<signal>SCK|CS|IO[0-3])$` gives a net its `bus` and `signal`. A pin table gives
them from the part's side, whatever the net is called, and C20 prefers that structural evidence.
When the two disagree, the properties page's agreement rule reports it.

A template runs once per group, so the split into groups decides what each check sees.

## A bus with transceivers is a line and its nodes

Picture a gateway board with two MCUs on one CAN bus, each through its own transceiver.

{{ includeFile "figures/paths-and-profiles-can-groups.svg" }}

One group for the whole bus would ask "some RX exists" and pass, when the rule meant "each MCU's
RX is wired". Names do not help, since `FDCAN1_*`, `FDCAN2_*` and `CANBUS_A_*` share no prefix. So
the bus has two group kinds.

- A **line** is the shared cable side. Its templates ask whether it is terminated, protected and
  complete.
- A **node** is one device's private side. Its templates ask whether TX and RX are wired and a
  transceiver is present.
- A node **attaches** to a line through its transceiver. The part record pairs logic pins with cable
  pins per channel, so a dual transceiver attaches two nodes. The link never comes from net names.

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

A template can follow a link. A board with one MCU gets one line and one node, and gives the same
findings as one group.

| Interface | Groups |
|---|---|
| CAN, LIN, RS-485, A2B | a line and one node per device |
| SPI flash, eMMC, SD, PCIe | one group, with one host and one device |
| I2C, MDIO | one group with every device a member, since no transceiver splits the bus |

An interface has no special status in the engine, and a pack declares it as a group kind. A
differential pair, an intent module and a strap group are groups too.

## Domains are groups too

Today `VoltageDomain` in `stdlib/rules/intent/declaration.go` is a name, a nominal voltage and rail
names, and its one rule checks the rails. An engineer also asks whether a 1.8 V pin driving a 3.3 V
part has a level shifter, whether power-up order is wired, and whether a net crosses an isolator.

A domain is a group kind keyed by `domain`. Its members are rails, their regulators and the parts
on those rails. A signal pin's domain follows from the supply pin that powers its IO bank. Domain templates
ask what crosses between two groups, so a template can take two groups. "Every path from domain A to
domain B crosses a level-shifter" is one path atom.

## Templates

A template is a rule with parameters, applied to every group of a kind or to a selector's entities.
The six requirement types in `stdlib/profiles/profile.go` become six shipped templates, and
`attached` checks links. `core/pack` already validates an assert against these names and parameters.

| Template | Replaces | Asserts | Parameters |
|---|---|---|---|
| `roles-present` | `signal-missing` | every listed role has a member in each group | kind, roles |
| `host-present` | `host-incomplete` | a part plays the host role in each group in use | kind, host |
| `pulled-up` | `missing-pullup` | each listed member reaches a rail through the pull-up pattern | kind, roles |
| `not-dangling` | `signal-dangling` | each member net reaches a pin other than its own driver | kind |
| `terminated` | `termination` | a terminating part crosses between two members | kind, high, low |
| `esd-protected` | `esd` | each member that reaches a connector reaches a clamp first | kind, clamp edge class |
| `attached` | none | each group links to the stated number of groups of another kind | kind, to, count |

Each template has a reference implementation in Datalog. A slow one gets a Go fast path, and the
properties page's parity gate holds the two to the same verdicts. Today's `onSignalNets` scoping
becomes part of the fast path's contract.

## A profile becomes a module

A profile today is YAML that Go expands into Datalog, as `stdlib/profiles/termination.go` does with
`core/query`'s builder. A module makes the parameter list explicit.

```yaml
module: can
group_kinds: {can-line: {...}, can-node: {...}}   # as above
edge_classes: {tvs: {part: {class: [tvs]}}}
patterns: [...]                                   # binding, as properties
asserts:
  - {name: can-terminated,  template: terminated,    params: {kind: can-line, high: CANH, low: CANL}}
  - {name: can-protected,   template: esd-protected, params: {kind: can-line, clamp: tvs}}
  - {name: can-node-roles,  template: roles-present, params: {kind: can-node, roles: [TXD, RXD]}}
  - {name: can-node-on-bus, template: attached,      params: {kind: can-node, to: can-line, count: 1}}
```

`group_kinds`, `edge_classes` and `asserts` load today in this shape. `module:` and `patterns:` here
are proposed.

The `suffix:` matcher, the anchor-stem instancing in `stdlib/profiles/instance.go` and the host
binding become patterns and pin tables. The nine shipped profiles in `stdlib/profiles/builtins/`
become modules in the default pack and keep their rule names, so a report reads the same.

## Intent's structural parts

Each of intent's structural sections becomes a template that names its entities by selector.

| Intent section | Template | What it reads |
|---|---|---|
| `modules` | `count` | a group of components of one class |
| `sequences` | `ordered` | rails and their power-good and enable nets |
| `strap_groups` | `strapped` | a group of nets read as a value |
| `io_map` | `routed` | a path from a named pin to a named pin |

## Constraints this touches

- C29 holds. The path search is a Go generator, and the match and its route are base relations.
- C20 holds, since patterns and pin tables run at ingestion.
- C30's amendment on the properties page covers templates and their parity gate.

## Open questions

None at the moment. The decisions on this page were taken in review on 2026-12-12.
