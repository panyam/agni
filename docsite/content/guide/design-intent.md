---
title: "Design intent"
description: "Declare what a board is supposed to contain, and have every revision checked against the architecture you agreed rather than against itself."
---

A {{ explainable "netlist" }} says what *is* wired. It cannot say what was *meant*. A meeting
decides that the board has two regulators, and nothing in the export records that decision.

A design-intent declaration writes the decision down as YAML beside the design, and `check`
compares the board against it. It catches a rail moved to the wrong domain, a dropped module, or a
reversed {{ explainable "power-tree" "power tree" }} order. None of those look wrong in the
schematic, only against what you meant to build.

{{ includeFile "figures/design-intent-flow.svg" }}

## Write a declaration

```yaml
# boards/gateway/design.yaml
name: gateway
extends: ../../project.yaml
entry: gateway.edn
intent:
  modules:
    - {name: regulators, class: regulator, count: 2}
    - {name: connectors, class: connector, count: 1}
    - {name: power tree, nets: [PMIC_MAIN_12V0, PMIC_CORE_3V3, PMIC_IO_1V8]}
    - {name: can, nets: [CAN1_CANH, CAN1_CANL, CAN1_TXD, CAN1_RXD]}
  nets:
    PMIC_MAIN_12V0: {nominal: 12.0, domain: main}
    PMIC_CORE_3V3:  {nominal: 3.3,  domain: io}
    PMIC_IO_1V8:    {nominal: 3.3,  domain: core}
```

The last rail is wrong on purpose. `PMIC_IO_1V8` is declared at 3.3 V in the `core` domain, and it
is a 1.8 V rail. Only a declaration can notice that.

## Where it goes

Intent goes under `intent:` in the design's own `design.yaml`. A design in a project needs no flag:

{{ agniRun "content/guide/runs/intent-domain-mismatch.yaml" }}

Two rules share the work:

- `intent/voltage-domain-mismatch` checks that each rail the intent names is on the board.
- `volts-agreement` compares each row's nominal with the voltage in the rail's name. With
  `--datasheets` it also compares the voltage the rail's regulator gives.

A row keyed by a net's name loses the rail when the rail is renamed. Key the row by where the rail
is, and it follows the rail (agni issue 2416):

```yaml
intent:
  nets:
    io_rail: {select: {pin: U4.VDDIO}, nominal: 1.8, domain: io}
```

The row finds the net on U4's pin VDDIO, whatever the net is called. A selector that finds no net
fails `intent/selector-unmatched`. A selector row declares `nominal` and `domain` today.

### Which declaration a run uses

Intent is usually per design. Conventions, profiles and parameters are usually per project. One
declaration applies to a run, and a higher one replaces a lower one whole.

{{ includeFile "figures/design-intent-which-wins.svg" }}

- A family of boards can share one declaration in its `project.yaml`.
- `--intent-path` on `check` and `review` names a file with a `name` and an `intent:` section. Use
  it for a design with no `design.yaml`, or to try a declaration before committing it.
- A server takes no intent flag. It would apply one board's declaration to every design (agni
  issue 831).

The schema is the `DesignIntent` message in `protos/agni/v1/config/intent.proto`, the same in
YAML, JSON and on the wire. An unknown key fails the load at its line, including the old nine-form
vocabulary.

## The seven forms

| Form | Declares | Fails when |
|---|---|---|
| `modules` | a functional block the board must contain, by class or MPN with an optional count, or by the nets it must instantiate | a declared module is absent, the count is short, or a declared net is missing |
| `nets` | what each named net is (its voltage and domain, peak draw, protection, reset polarity, strap level, AC coupling or pull-up reach) | the design contradicts any fact declared for it |
| `sequences` | the power-up order of groups of rails | the gating chain is absent, or runs the other way round |
| `strap_groups` | several strap nets read together as one binary number, and the value it encodes | the group does not encode the declared value, or two devices collide |
| `io_map` | which net is on which pin of which device, and optionally the function selected there and the far end | the net is on a different pin, the declared net is absent, the far end is wrong, or the datasheet lists no such function on that pin |
| `margin_factor` | the headroom every supply must have over its rails' declared peaks | a supply is rated below peak times the factor |
| `components` | what each named component is, keyed by ref-des (a connector's exposure) | a declared component is absent, or is not a connector |

### Net facts

```yaml
intent:
  nets:
    VDD_3V3:   {nominal: 3.3, domain: io, peak: 0.8, protect: [ovp, discharge]}
    MCU_NRST:  {reset: low}
    BOOT0:     {strap: low, min_ohms: 4700, max_ohms: 47000}
    PCIE_TX0_P: {ac_coupled: true}
  margin_factor: 1.2
```

- A rail with a `nominal` and no `domain` is named by its voltage (`3.3V`). Rails in one domain
  must share a voltage.
- `protect` takes `ovp` (a TVS or zener clamping the rail) and `discharge` (a bleeder to ground).
- A resistance band belongs to a strap, so `min_ohms` without `strap` is a load error. A band whose
  resistor has no readable resistance reports inconclusive with the band unchecked. So does a
  divider's pair of resistors.
- A `peak` declares the demand. No design file carries it. A seeded
  {{ explainable "absolute-maximum-rating" "datasheet parameter" }} supplies the regulator's
  capacity. With either half missing, the rule reports nothing.

### Pull-up reach

`i2c-pull-up` and its neighbours look for a rail within three series resistors of a bus. Past
three, the bus usually no longer returns high in time. A bus with a deeper network sized on purpose
declares `pull_up_reach_hops` on its net (agni issue 820):

```yaml
intent:
  nets:
    SDA_MAIN: {pull_up_reach_hops: 4}
```

{{ agniRun "content/guide/runs/pullup-reach.yaml" }}

The first run uses the default, so `SDA_MAIN` fails within 3 hops. The second declares 4, and
`SDA_MAIN` passes through all four resistors. `SCL_MAIN` keeps the default, and its verdict names
both of its pull-up paths.

- A failing verdict states the limit it searched to, such as "within 4 hops".
- The reach is per net, so buses nobody has sized keep the default.
- Zero or no value keeps the default. A negative value fails the load.
- The reach is looked up by the net's exact name. `intent/pull-up-reach-declared` fails a name
  missing from the design, so a misspelling is reported (agni issue 1165).

### Connector exposure

The exposure rules (`esd-protection`, `esd-clamp-not-tvs`, `input-protection`,
`reverse-blocking-absent`) treat every connector as a way into the board. A module socket or a
mezzanine inside one enclosure is not. The part number rarely says which, so a `components` entry
declares it:

```yaml
intent:
  components:
    J1:  {exposure: internal}   # the module connector
    J18: {exposure: internal}   # the expansion mezzanine
```

- A net reaching only `internal` connectors is not checked for ESD or input protection.
- An undeclared connector is external. `external` can be written to say so.
- `intent/exposure-declared` fails a ref-des missing from the design, and a part that is not a
  connector. Either declaration would otherwise read as one that took effect.

### Pin assignments

A big MCU's pin assignments usually live in a spreadsheet. An assignment moves late, and one net
is not redrawn. Every other rule passes, and a peripheral does not respond at bring-up. `io_map`
declares the spreadsheet:

```yaml
io_map:
  - net: I2C_SDA
    device: U3
    pin: '9'
  - net: MCU_NRST
    device: U3
    pin: PTC11                     # the datasheet's name works as well as the designator
    function: GPIO                 # optional, checked against the part's datasheet
    to: {device: U1, pin: '5'}     # optional far end
```

Write the pin by datasheet name or by package designator. `PTE7`, `PTE07`, `pte7` and a name with
a pasted zero-width space all reach the same pin, and the verdict notes any such inference. `agni
trace` uses the same lookup.

A spreadsheet of ball, function and expected net maps straight on. The ball is `pin`, the function
is `function`, the expected net is `net`, the MCU is `device`, and a partner pin is `to`.

A map compiles to as many as five rules:

| Rule | Asks | On a miss |
|---|---|---|
| `io-map-pin-mismatch` | is the declared net on the declared pin? | fail |
| `io-map-net-absent` | does the netlist have the declared net? | fail, usually a real disconnection |
| `io-map-far-end` | does the net reach the declared far end? | fail; a row with no `to` reads `not-considered` |
| `io-map-coverage` | which netlist nets does the map never name? | `not-considered`, usually an incomplete map |
| `io-map-function` | does the datasheet list the row's `function` on that pin? | fail, listing what the pin can be |

Watch the coverage count. A map of 200 on a 1,600-net design leaves 1,400 nets unexamined. That
is not clean. The far-end rule likewise gives every row a verdict, so rows with no `to` are not
silently clean.

The function rule reads the vendor's pin-mux table from the datasheet corpus (see
[the datasheet layer](../../architecture/datasheet-layer/#pin-mux-tables)). A part with no entry or
no table reads `not-considered` with that reason. A run with no corpus skips the rule. The mux table
lists what the part can do, and it goes into the corpus through
[`agnids merge-mux`](../datasheets/#merging-a-pin-mux-table), not into the map.

### Reading the map one pin at a time

A reviewer signing off the map reads it a pin at a time. So `agni check --format html` opens with
a section per device ("Pins on U1"), one row per declared pin:

| outcome | pin | function | declared net | netlist net | far end | route |
|---|---|---|---|---|---|---|
| pass | MDIO | MDIO | MDIO_NET | MDIO_NET | U3.MDIO | MDIO_NET -> [R1] -> MDIO_OUT |
| fail | RST | RESET | RST_N | RST_N | U3.RST | |

A row's outcome is the worst any rule reached on it, so the reset row fails on its far end alone.
A row no rule could judge reads `not considered`. `agni trace` prints the same route.

The same rows make up the `pin_map` table. The Tabulate rpc returns it, a workbook carries it, and
`--table` writes it as csv.

    agni check --verdicts --format csv --table pin_map design/

### Drafting a map from the netlist

A module connector has hundreds of pins, and hand-written rows go wrong first. `agni pinmap` drafts
a map for one device from the netlist:

    agni pinmap boards/jetson --device J1 -o j1-pins.yaml

Each pin on a net becomes a row. When a walk through series parts reaches exactly one pin on
another IC or connector, that pin is the far end. On the Jetson AGX Thor baseboard, 170 of J1's
pins reach exactly one, seven reach several and a comment names them, and ground and supply pins
are not walked:

```yaml
- {device: J1, pin: G38, net: /Expansion connector/CAN0.DOUT, to: {device: J18, pin: H08}}  # FSI_GPIO07
```

`agni trace boards/jetson --from J1.G38 --to J18.H08` prints the same route, and the row passes
when the draft is checked:

    agni check boards/jetson --intent-path j1-pins.yaml --verdicts --format csv --table pin_map

```mermaid
flowchart LR
  A["agni pinmap<br/>drafts rows"] --> B["a person reviews<br/>each row"]
  B --> C["reviewed rows<br/>go into design.yaml"]
  C --> D["check judges<br/>every revision"]
```

The draft comes from the same netlist, so every row passes by construction and proves nothing
yet. Review each row against the module's pinout, and correct or delete what is wrong. Then every
revision is checked against something a person signed off. `--intent-path` replaces the design's
own intent, so a design with other intent moves the reviewed rows into its `design.yaml`.

### One rule per declared thing

Two review items bound to one rule share its verdict. So anything a reviewer signs off separately
gets its own rule (WS3-058).

| Form | Rules it compiles to | Why that grain |
|---|---|---|
| `modules` with nets, `sequences`, `strap_groups` | one per declared entry, named from a slug of it (`subsystem-<name>`, `sequence-<name>`, `strap-group-<name>`) | each entry is its own checklist item |
| `modules` without nets | fixed names (`module-missing`, `module-count`) | the review item is the mechanism rather than any one entry |
| `nets` | one per fact (`voltage-domain-mismatch`, `protection-<kind>`, `property-<kind>`, `rail-current-capacity`, `rail-current-margin`, `load-switch-trip-below-budget`) | a reviewer signs off "every rail has its OVP clamp", not each rail |
| `io_map` | five fixed names, whatever the map's length | nobody signs off "net 137 is on the right pin" as its own item |

- `strap_groups` also compiles one `strap-address-collision` rule across all groups, when two
  groups share a bus.
- `rail-current-margin` compiles only when the declaration states a `margin_factor`. Without one,
  an item bound to it reads needs-design-intent.

## With no declaration, nothing passes

agni ships no built-in intent. Expectations read from the design would always agree with it, so
every intent rule iterates the declaration and probes the netlist. With no declaration, intent-bound
review items read **needs-design-intent**, never **pass**. [Checks and reports](../checks-and-reports/) covers the full
outcome vocabulary.

## What intent cannot do

- It checks presence, property and order over the netlist, and does not simulate. A sequence is a
  gating chain in the connectivity, not timing on a scope.
- It depends on names. If the declaration calls a rail `PMIC_CORE_3V3`, the board must call it that
  too. [Naming conventions](../naming-conventions/) make that dependency explicit.

## Where to go next

- [Checks and reports](../checks-and-reports/) explains `needs-design-intent` beside the other
  outcomes, and how `--fail-on` treats them.
- [Interface profiles](../interface-profiles/) is the other declarative tier. It is per project,
  and it covers how a bus is wired rather than what a board contains.
- [How a rule gets written](../../architecture/rules-and-checks/#how-a-rule-gets-written) places an
  intent declaration among the four ways to author a rule, and says why the engine ships none.
