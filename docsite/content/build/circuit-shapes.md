---
title: "Circuit shapes a rule steps down on"
description: "The circuit shapes the built-in rules recognise before they judge a net, what each one matches, which rules read it, and the reason a verdict gives."
---

Picture `esd-protection` on a USB-C shell tied to ground through a capacitor and a resistor. No
clamp sits on the net, so a plain reading of the rule fails it. Nothing on that net can be damaged,
though, so the failure would be wrong. The rule first checks whether the net matches a shape it
knows. On a match most rules answer not-considered, and the reason names the parts the shape found.
A few rules leave the net out of their scope instead. No rule turns a match into a pass.

The verdict audit on Glasgow revC3 and Jetson's baseboard added the shapes below (mission #1708).
Each has a Go helper a rule calls. Four of them are defined in Datalog, as members of
`stdlib/lib/net.dl`, and their Go helpers read the member (agni issue 1956). The other two are still
written in Go over `check.Model`. A rule's declarative twin reads the same answer through a Spec fact
or a registered function, so the Go rule and its twin cannot disagree on a shape. The
[rules and checks](../../architecture/rules-and-checks/#a-rule-steps-down-on-a-shape-it-recognises)
page says where shapes sit in the verdict model, and
[Authoring a check rule](../check-rule/#say-what-you-looked-at-not-only-what-failed) says when a rule
should answer not-considered.

## Connectors that are never fitted

`check.UnfittedConnectors` matches a net whose every exposed connector is marked do-not-populate
(agni issue 1912). It reads the library member `net.connectors_unfitted`. A board can carry a socket footprint and never fit the socket. Glasgow's IO buffer
nets leave the board only through J6 to J9, 1x08 sockets marked DNP, and the PCA6408 behind them is
fitted. The assembled board has no way in through an unfitted socket, so an ESD rule has nothing to
judge.

- **Rules** `esd-protection` and `esd-clamp-not-tvs`. The Spec fact is `net.connectors_unfitted`.
- **Reason** `UnfittedConnectorsReason`, "the net leaves the board only through J9, marked
  do-not-populate, so the assembled board exposes nothing here", with the net's connectors named.
- **Still judged** a net with one fitted exposed connector, and a net with no exposed connector at
  all. A connector the design declares internal (`components: {J1: {exposure: internal}}`) is not
  exposed. A net whose every part is unfitted takes `check.Unpopulated` instead (agni issue 961),
  with its own reason.

## Nothing a discharge can damage

`check.NothingToProtect` matches a connector net whose discharge reaches no part it could damage
(agni issue 1913). It reads the library member `net.nothing_to_protect`, which walks two hops with
`graph.closure` across fitted two-terminal passives, capacitors included, since a series
AC-coupling capacitor passes a fast edge. The walk stops at a supply rail, a ground or a bus-like
net. The shape holds when every fitted part on the walk is a passive, a
TVS or Zener clamp, or the net's one exposed connector.

Glasgow's USB-C shell `/SHLD` goes to ground through C13 and R3, and its `/CC1` and `/CC2` go to
ground through 5k1. Jetson's SFP cage shield goes to ground through capacitors and R200. J12's
rate-select pin `Net-(J12-RS0)` meets only R188, 1k to +3V3.

- **Rules** `esd-protection` asks it only after finding no TVS, no ESD-rated part and no Zener.
  `esd-clamp-not-tvs` asks it for a net its Zener clamps. The Spec fact is `net.nothing_to_protect`.
- **Reason** `NothingToProtectReason`, "nothing on the net or in its series reach can be damaged,
  only passives, its one connector and the rails beyond them".
- **Still judged** a net that reaches an IC, an LED, a part with no class, a connector declared
  internal or a second connector. So a pin reaching a microcontroller through a series resistor is
  judged, and so are an SFP lane AC-coupled to a module socket and a line passing between two
  connectors.

## A bus line this board cannot judge

`check.PullUpOffBoard` matches an I2C line with no pull-up that the board alone cannot judge (agni
issue 1911). `i2c-pull-up` asks it only after `check.PullUpVerdict` fails. It reads the library
members `net.pullup_internal_connector` and `net.pullup_lone_part`, which read the net and every net
`net.joined` joins to it through a zero-ohm link, since a 0 Ohm link splits a net in the netlist and not in
the circuit. Two cases match.

- **A line that leaves through an internal connector.** Jetson's `/Expansion connector/I2C7.SCL`
  reaches J1 and J18, which the design declares internal. The module across J1 may hold the pull-up.
  The reason reads "the line leaves the board through J1 and J18, which the design declares internal,
  so the part across it may carry the pull-up".
- **A line with one part and only test points.** Jetson's `/CSI/MUX_I2C_4_SCL` carries U43's spare
  channel and TP22. No second device uses that bus. The reason reads "only U43 and test points sit on
  the line, so no second device uses the bus".

The Spec function is `pullup_off_board`. A line that reaches a connector a cable plugs into stays
judged, and so does a line with two or more parts on it or one part and no test point. A line whose pull-up sits inside a part,
such as a level translator, passes through a datasheet credit instead, and that credit is not a
shape.

## A net named like a rail that is not one

`notASupply` in `stdlib/rules/builtin/supply.go` returns why a net with a power-input pin is not a
supply rail. Two of its shapes came from the audit (agni issue 1914), beside the older floating
exposed pad and divider tap.

- **A part's own bias supply.** One fitted part's supply-named pin, typed passive or power_out, sits
  on the net, and every other fitted part is a capacitor. A SIC431 buck makes its VDD bias inside, and
  Jetson names six such nets `/DCDC/12V_VDD` and the like. The pin name is read against the supply
  vocabulary with KiCad's subscript markup folded, so `V_{DD}` reads as `VDD`. The reason reads "the
  net is U8's own internal supply on its V_{DD} pin, decoupled by C54, and nothing else on the board
  draws from it or feeds it".
- **A control signal.** Every part pin on a rail-named net is an input. Jetson's `VIN_PWR_ON` drives
  three FET gates and a buck's enable. The reason reads "every part pin on the net is an input, so it
  carries a control signal rather than a supply".

`test-point-coverage` excludes both through the Spec function `not_a_supply`. `decoupling-present`
skips them, and `power-input-not-driven` answers not-considered with the reason. A power_in pin on
the net breaks the bias shape, since a power input alone with its capacitor is the forgotten feed the
supply rules exist to catch. A second part beside the pin breaks it too, unless the part is a
capacitor. On the control-signal shape, resistors and other passives may sit on the net, and any
other part's pin typed anything but input breaks the shape.

## A rail whose only load sits across an internal connector

`moduleFedOnly` in `stdlib/rules/builtin/rule_bulk_cap.go` matches a rail whose only fitted load is a
connector the design declares internal (agni issue 1914). Jetson's `Net-(D1-C)` feeds the module's
backup-battery pin across J1, through a Schottky from +3V3_AON and 2k2 from the coin cell. No IC on
the board sits on it, so a bulk capacitor there would hold up nothing the board builds.

- **Rule** `bulk-cap`, which asks it only when the rail has no bulk capacitor. The Spec function is
  `module_fed_only`.
- **Reason** "the rail feeds only J1, declared internal, and no part on this board draws from it, so
  the module across the connector holds its own reservoir".
- **Still judged** a rail with any other fitted part that is not a passive, a diode, a TVS or a Zener.
  A USB VBUS output has its load across an exposed connector, so it stays judged.

## A strap with both positions unfitted

`check.UnfittedStrapPair` matches an input whose unfitted resistors run to both a supply rail and
ground (agni issue 1916). It reads the library member `net.unfitted_strap_pair`. The designer drew both positions of a strap and fitted neither, so floating
is one of the strap's positions. Jetson's three TUSB1046 EQ pins each have a pull-up and a pull-down
drawn, both DNP. A four-level input reads a floating pin as its own level, and only the part's
datasheet says whether that level is valid.

- **Rule** `floating-input`, for a net whose every pin is an input or no-connect. No Spec fact reads
  this shape yet.
- **Reason** "unfitted R1 pulls the net up and unfitted R2 pulls it down, so floating is a strap
  position the designer chose, and only the part's datasheet says whether the input accepts it", with
  the net's resistors named.
- **Still judged** an input with one unfitted pull and nothing on the other side, which still floats
  (agni issue 1082).

## Writing a shape in Datalog

Say a rule should step down on a strap the designer drew both ways and fitted neither way. The shape
reads four base relations, so it fits in a few clauses. `stdlib/lib/net.dl` defines it in two steps.

```
unfitted_pull(?n: net, ?r: component, ?dir: string) :- component.net(?r, ?n), component.class(?r, "resistor"), component.dnp(?r), component.net(?r, ?far), ?far != ?n, net.ground(?far), ?dir = "down";
unfitted_pull(?n, ?r, ?dir) :- component.net(?r, ?n), component.class(?r, "resistor"), component.dnp(?r), component.net(?r, ?far), ?far != ?n, net.supply_rail(?far), not net.ground(?far), ?dir = "up";
unfitted_strap_pair(?n: net, ?up: component, ?down: component) :- unfitted_pull(?n, ?up, "up"), unfitted_pull(?n, ?down, "down");
```

A query can ask it like any relation, and on Jetson's baseboard it names four nets.

```
agni query boards/jetson 'net.unfitted_strap_pair(?n, ?up, ?down) => ?n, ?up, ?down'
```

`floating-input` reads `net.unfitted_strap_pair` from Go. `check.UnfittedStrapPair` calls
`check.DerivedRows`, groups the rows by net, and words the reason from the first pair. A shape that
should match and doesn't can be debugged with `agni query --why-not`, which names the clause no
binding got past.

Each ported shape has a parity test in `stdlib/lib/shapes_parity_test.go`. The test holds the
member to a copy of the Go helper it replaced, net by net, on Glasgow and Jetson. A member reads
only base relations whose Go twin decides the same thing. `net.supply_rail` and
`component.exposed_connector` were added for that reason, since `net.rail` and
`component.class(?j, "connector")` are wider than `Model.IsRailNet` and `Model.ExposedConnector`.

A project defines a shape in its own `lib/`, or in the clauses of a rule file, and a project rule
steps down on it with `step_down` (agni issue 1956). The subjects it names answer not-considered
with its reason, and `agni check --verdicts` prints that reason. [Stepping down on a
shape](../check-rule/#stepping-down-on-a-shape) has the worked example, and
`examples/rule-authoring/rules/rail-test-point.yaml` runs it in `make exercise-rules`.
