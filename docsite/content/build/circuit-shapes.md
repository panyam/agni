---
title: "Circuit shapes a rule steps down on"
description: "The circuit shapes the built-in rules recognise before they judge a net, what each one matches, which rules read it, and the reason a verdict gives."
---

Picture `esd-protection` on a USB-C shell tied to ground through a capacitor and a resistor. No
clamp sits on the net, yet nothing on it can be damaged, so a fail would be wrong. The rule first
checks whether the net matches a shape it knows. On a match most rules answer not-considered, and a
few leave the net out of scope. No rule turns a match into a pass.

{{ includeFile "figures/build-circuit-shapes-stepdown.svg" }}

The verdict audit on Glasgow revC3 and Jetson's baseboard added these shapes (mission #1708). Four
are members of `stdlib/lib/net.dl` (agni issue 1956), and two are Go over `check.Model`. A rule's
declarative twin reads the same answer, so the two cannot disagree on a shape. [Rules and
checks](../../architecture/rules-and-checks/#a-rule-steps-down-on-a-shape-it-recognises) places
shapes in the verdict model, and [Authoring a check
rule](../check-rule/#say-what-you-looked-at-not-only-what-failed) says when a rule should answer
not-considered.

| Helper | Defined in | Rules |
|---|---|---|
| `check.UnfittedConnectors` | `net.connectors_unfitted` | `esd-protection`, `esd-clamp-not-tvs` |
| `check.NothingToProtect` | `net.nothing_to_protect` | `esd-protection`, `esd-clamp-not-tvs` |
| `check.PullUpOffBoard` | two `net.pullup_*` members | `i2c-pull-up` |
| `notASupply` | Go | `test-point-coverage`, `decoupling-present`, `power-input-not-driven` |
| `moduleFedOnly` | Go | `bulk-cap` |
| `check.UnfittedStrapPair` | `net.unfitted_strap_pair` | `floating-input` |

`docsite/circuitshapes_test.go` fails when a helper loses its section, or a section drops its Spec
name or library member.

## Connectors that are never fitted

`check.UnfittedConnectors` matches a net whose every exposed connector is marked do-not-populate
(agni issue 1912). It reads the library member `net.connectors_unfitted`, and the Spec fact has
the same name. Glasgow's IO buffer nets leave the board only through J6 to J9, sockets marked DNP, so the
assembled board has no way in.

- **Reason** `UnfittedConnectorsReason`, naming the unfitted connectors.
- **Still judged** a net with one fitted exposed connector, or none. A connector declared
  internal (`components: {J1: {exposure: internal}}`) is not exposed. A net with every part
  unfitted takes `check.Unpopulated` instead (agni issue 961).

## Nothing a discharge can damage

`check.NothingToProtect` matches a connector net where a discharge reaches nothing it can damage
(agni issue 1913). It reads the library member `net.nothing_to_protect`. The member walks two hops
with `graph.closure` across fitted two-terminal passives, capacitors included, since a series
AC-coupling capacitor passes a fast edge. The walk stops at a supply rail, a ground or a bus-like
net. Every fitted part on the walk must be a passive, a TVS or Zener clamp, or the net's one
exposed connector. Glasgow's USB-C shell `/SHLD` matches, through C13 and R3 to ground, and so does
Jetson's rate-select pin `Net-(J12-RS0)`. That pin meets only R188 to +3V3.

- **Rules** `esd-protection` asks it only after finding no TVS, no ESD-rated part and no Zener.
  `esd-clamp-not-tvs` asks it for a net its Zener clamps. The Spec fact is `net.nothing_to_protect`.
- **Reason** `NothingToProtectReason`, naming the passives, the connector and the rails.
- **Still judged** a net that reaches an IC, an LED, a part with no class, a connector declared
  internal or a second connector, even through a series resistor or an AC-coupling capacitor.

## A bus line this board cannot judge

`check.PullUpOffBoard` matches an I2C line with no pull-up that the board alone cannot judge (agni
issue 1911). `i2c-pull-up` asks it only after `check.PullUpVerdict` fails. It reads the library
members `net.pullup_internal_connector` and `net.pullup_lone_part`. Both read the net and every net
`net.joined` joins to it through a zero-ohm link, since a 0 Ohm link splits a net in the netlist
and not in the circuit. The Spec function is `pullup_off_board`.

- **A line that leaves through an internal connector**, such as Jetson's
  `/Expansion connector/I2C7.SCL` to J1 and J18. The part across it may carry the pull-up.
- **A line with one part and only test points**, such as Jetson's `/CSI/MUX_I2C_4_SCL` with U43
  and TP22. No second device uses the bus.

Still judged are a line that reaches a connector a cable plugs into, a line with two or more parts,
and a line with one part and no test point. A pull-up inside a part, such as a level translator,
passes through a datasheet credit, and that credit is not a shape.

## A net named like a rail that is not one

`notASupply` in `stdlib/rules/builtin/supply.go` returns why a net with a power-input pin is not a
supply rail. The audit added two shapes (agni issue 1914) beside the floating exposed pad and the
divider tap.

- **A part's own bias supply.** One fitted part's supply-named pin, typed passive or power_out, sits
  on the net, and every other fitted part is a capacitor, as on Jetson's `/DCDC/12V_VDD` for a
  SIC431 buck. KiCad's subscript markup is folded, so `V_{DD}` reads as `VDD`.
- **A control signal.** Every part pin on a rail-named net is an input, as on Jetson's
  `VIN_PWR_ON`.

`test-point-coverage` excludes both through the Spec function `not_a_supply`. `decoupling-present`
skips them, and `power-input-not-driven` answers not-considered with the reason. A power_in pin
breaks the bias shape, since a power input alone with its capacitor is the forgotten feed the supply
rules catch. On the control-signal shape passives may sit on the net, and any other pin typed
anything but input breaks it.

## A rail whose only load sits across an internal connector

`moduleFedOnly` in `stdlib/rules/builtin/rule_bulk_cap.go` matches a rail whose only fitted load is a
connector the design declares internal (agni issue 1914). Jetson's `Net-(D1-C)` feeds only the
module's backup-battery pin across J1, so a bulk capacitor there would hold up nothing the board
builds.

- **Rule** `bulk-cap` asks it only when the rail has no bulk capacitor. The Spec function is
  `module_fed_only`.
- **Reason** names the internal connector and says the module across it holds its own reservoir.
- **Still judged** a rail with any other fitted part that is not a passive, a diode, a TVS or a
  Zener. A USB VBUS output has its load across an exposed connector, so it is judged.

## A strap with both positions unfitted

`check.UnfittedStrapPair` matches an input whose unfitted resistors run to both a supply rail and
ground (agni issue 1916). It reads the library member `net.unfitted_strap_pair`. Jetson's three
TUSB1046 EQ pins each have a pull-up and a pull-down drawn, both DNP. A four-level input reads a
floating pin as its own level.

- **Rule** `floating-input`, for a net whose every pin is an input or no-connect. No Spec fact
  reads it yet.
- **Reason** names both resistors and says only the part's datasheet can accept the floating level.
- **Still judged** an input with one unfitted pull and nothing on the other side. That input
  still floats (agni issue 1082).

## Writing a shape in Datalog

{{ includeFile "figures/build-circuit-shapes-strap.svg" }}

`stdlib/lib/net.dl` defines the strap shape in two steps over four base relations.

```
unfitted_pull(?n: net, ?r: component, ?dir: string) :- component.net(?r, ?n), component.class(?r, "resistor"), component.dnp(?r), component.net(?r, ?far), ?far != ?n, net.ground(?far), ?dir = "down";
unfitted_pull(?n, ?r, ?dir) :- component.net(?r, ?n), component.class(?r, "resistor"), component.dnp(?r), component.net(?r, ?far), ?far != ?n, net.supply_rail(?far), not net.ground(?far), ?dir = "up";
unfitted_strap_pair(?n: net, ?up: component, ?down: component) :- unfitted_pull(?n, ?up, "up"), unfitted_pull(?n, ?down, "down");
```

On Jetson's baseboard a query names four nets.

```
agni query boards/jetson 'net.unfitted_strap_pair(?n, ?up, ?down) => ?n, ?up, ?down'
```

`check.UnfittedStrapPair` calls `check.DerivedRows`, groups the rows by net, and words the reason
from the first pair. `agni query --why-not` names the clause a non-matching net failed.

`stdlib/lib/shapes_parity_test.go` holds each ported member to a copy of the Go helper it replaced,
net by net, on Glasgow and Jetson. A member reads only base relations that decide what its Go twin
decides. `net.supply_rail` and `component.exposed_connector` exist for that reason, since `net.rail`
and `component.class(?j, "connector")` are wider than `Model.IsRailNet` and
`Model.ExposedConnector`.

A project defines a shape in its own `lib/` or a rule file's clauses, and a project rule steps
down on it with `step_down` (agni issue 1956). `agni check --verdicts` prints its reason. [Stepping
down on a shape](../check-rule/#stepping-down-on-a-shape) has the worked example, and
`examples/rule-authoring/rules/rail-test-point.yaml` runs it in `make exercise-rules`.
