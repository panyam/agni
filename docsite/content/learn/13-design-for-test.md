---
title: "13. Design for test"
description: "A board that passes every check still has to be measured once it is built. What a probe can reach, what an in-circuit tester can measure, and what a coverage number leaves out."
---

Every chapter so far asked whether the design is right. This one asks whether a board built from a correct design can be shown to match it.

Assembly makes mistakes the schematic never had. A reel of 10k resistors goes where the 4k7 should be, a part is left off, a diode goes on backwards, solder bridges two pins. The netlist is still right, so finding these means touching the built board. Design for test decides, on the drawing, where a probe can touch.

Read [chapter 1](../01-what-a-board-is-made-of/) first for two-terminal parts and rails, and [chapter 3](../03-why-every-chip-needs-capacitors/) for why every rail has capacitors to ground.

This page teaches at [EE3](../levels/#roles-ee3) and [EE4](../levels/#failure-modes-ee4), and the [levels page](../levels/) says what each level means.

## A pad whose only job is to be touched (EE3)

A **test point** is a small pad on one net, connected to nothing else, placed so a probe can land on that net. It does nothing electrically. In the netlist it is a one-pin part, usually with a `TP` designator.

{{ includeFile "figures/learn-13-probe-routes.svg" }}

A probe can also land on an exposed component pin, a connector pin, or a via that solder mask leaves bare. A test point adds a contact sized for a probe and kept clear of other parts.

The tool sees only the first route. `net.has_test_point` holds for a net that carries a part classified `test_point`, by default a `TP` designator, and `net.test_point_count` counts them. This chapter's fixture is a small regulator circuit built so that each coverage case occurs once:

{{ agniRun "content/learn/runs/dft-reach.yaml" }}

GND carries no test point, yet the second query finds the connector `J1` on it, and a probe could land on that pin. So a `0` means the net has no dedicated pad. That claim is weaker than "a probe cannot reach it". A reviewer reads the zero as a question.

## Bring-up and production probe differently (EE4)

**Bring-up** is the first few boards on an engineer's bench, with a multimeter and a scope probe. Did each rail come up, is the clock running, was reset released? A reachable component lead will do, but a test point is quicker and safer. A probe tip that slips off a fine-pitch pin can bridge two neighbours and damage a powered part. Some test points are a small wire loop, so a scope's hook clip can hang on.

**Production test** is every board, with no engineer watching. Two kinds of machine touch the nets directly.

{{ includeFile "figures/learn-13-bed-and-flying.svg" }}

| | Bed-of-nails fixture | Flying probe tester |
|---|---|---|
| Hardware | built for one design, one spring-loaded pin per tested net; a board change can mean a fixture change | no fixture, a few probes on moving heads |
| Speed | expensive to build, then seconds a board | one point at a time, slower per board |
| Suited to | production of one design | prototypes and small runs |
| Where it lands | only on pads designed in, of a minimum size and spacing, usually on one side | positioned by software, so often on a component pad or a via too |

Bring-up gets by with component pins and patience. A bed of nails needs a test point on every net the factory wants to test.

## A part is measured between its two nodes (EE4)

Both machines usually run **in-circuit test** (ICT) on the unpowered board. It drives a small known current or voltage between two nets and reads back a resistance, a capacitance, or a diode's forward drop. Against the expected value, that catches a missing part, a wrong value and a backwards diode. The same machine finds a solder bridge from a rail to ground as a low resistance between nets. Found then, it costs a rework. Found at power-on, it can cost the board.

**A two-terminal part is measured between its two nets, so the tester needs to reach both.** Probing one end proves only that the net exists.

{{ includeFile "figures/learn-13-fixture-map.svg" }}

`component.two_terminal` names the parts this applies to. It goes by connectivity rather than class, so it lists every part with pins on exactly two nets, the connector `J1` included. `component.probed_both` keeps the parts with a test point on both nets. `component.probed_one` lists the parts with one, and names the missing net:

{{ agniRun "content/learn/runs/dft-measurable.yaml" }}

Only `R1` can be measured. The second table groups the half-probed parts by the net that would rescue them. One pad on GND makes `C1`, `C2` and `J1` reachable, so it is the cheapest coverage on this board.

## What the measurement cannot see (EE4)

The tester measures the nets, not the part. **Two parts directly across the same pair of nets are measured as one.** Resistors in parallel read as their combined resistance, and capacitors in parallel read as the sum of their values. A 10 µF bulk capacitor beside a 100 nF decoupling capacitor is the common case:

{{ includeFile "figures/parallel-capacitors.svg" }}

The 100 nF part is one percent of the reading, and the 10 µF part's own tolerance is ten times that. A large resistor in parallel with a small one hides the same way, because the small one sets the reading.

- Testers have a partial answer called guarding. When the stray path runs through a third net, the tester holds that net at a potential that stops current in that path. The third net has to be reachable, and two parts directly across one pair leave no third net to hold.
- An unpowered chip on the same nets adds paths through its protection diodes. The test engineer allows for them when setting limits.

So the library's page for `component.probed_both` calls a listed part reachable, not guaranteed to measure cleanly. The relation answers the access question exactly. The test engineer judges from the schematic whether each reading can fail.

## Ground and the rails first (EE4)

If a board gets test points on only a few nets, those should be ground and the supply rails.

- Ground is the reference for every measurement.
- Every decoupling and bulk capacitor sits between a rail and ground, so pads on ground and each rail reach all of them.
- The most damaging assembly defect is a rail shorted to ground, and the tester finds it between exactly those two nets.
- The first bring-up question is whether each rail came up, which needs the same pads.

The catalog has a rule for this:

{{ agniRun "content/learn/runs/dft-ground-first.yaml" }}

`test-point-coverage` fails GND and passes VIN and VOUT, naming each one's test point.

- Its severity is `info`. Each project sets its own test-access policy, and too little access is not a circuit defect.
- It fires only on a board that places test points somewhere. A design with none chose a different approach.
- It skips nets named like rails that are not rails, such as a regulator's feedback or switch node, because a probe there disturbs the circuit.

Grouping the parts with neither net probed by part number shows something a list of designators does not:

{{ agniRun "content/learn/runs/dft-same-mpn.yaml" }}

`R3` and `R4` share a part number. One uncovered part is usually an oversight. Several of one part number more often point to one circuit block copied with no test point in it, such as the same pull-down on every channel. Fix the block once, not each copy.

## Coverage is a number, and a number leaves things out (EE4)

Test coverage is usually reported as the share of parts the tester can measure:

{{ agniRun "content/learn/runs/dft-coverage-number.yaml" }}

One part in seven, and the arithmetic is exact. Read any coverage figure with these gaps in mind.

1. **It does not say whether a reachable part is measured well.** A 100 nF capacitor beside a 10 µF one adds one to the count and nothing to what the test can catch.
2. **The denominator is a choice.** Seven includes `J1`, and an unmated connector has no value between its pins. Leave connectors out and the figure becomes one in six. Compare two figures only when each states its denominator.
3. **It undercounts access.** A net reached through a connector pin or an exposed via counts as unprobed.
4. **It overcounts access.** A test point counts as probed even under a tall part, on the wrong side for the fixture, or too close to a neighbour for a pin. That is a question about the copper, and a netlist does not hold it.

The number still finds gaps fast, and the `probed_one` grouping turns it into a short list of pads to add. It measures access, not how well the board is tested.

## What you can now answer

- What a test point is, and which other routes to a net a test-point count misses. *(EE3)*
- Why bring-up can manage with component pins and a bed-of-nails fixture cannot. *(EE4)*
- Why in-circuit test needs both of a part's nets, and why one probed end measures nothing. *(EE4)*
- Why a missing 100 nF capacitor beside a 10 µF one passes in-circuit test. *(EE4)*
- Why ground and the rails get test points first, and what several unprobed parts of one part number mean. *(EE4)*
- What a coverage figure leaves out, in both directions. *(EE4)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`test-point-coverage`](../../reference/rules/test-point-coverage/) | info | a rail or ground net with no test point, on a board that uses them |

The rest of this chapter uses the shipped library rather than rules. Each project decides which parts need test access, and a query lets it ask its own version.

| Library member | What it answers |
|---|---|
| [`net.has_test_point`](../../reference/relations/net.has_test_point/) | a net at least one test point sits on |
| [`net.test_point_count`](../../reference/relations/net.test_point_count/) | every net, with how many test points it carries, `0` included |
| [`component.two_terminal`](../../reference/relations/component.two_terminal/) | a part on exactly two nets, decided by connectivity rather than class |
| [`component.probed_both`](../../reference/relations/component.probed_both/) | a two-terminal part with a test point on both nets, so in-circuit test can reach it |
| [`component.probed_one`](../../reference/relations/component.probed_one/) | a two-terminal part with a test point on one net, naming the net that would make it measurable |

The [`dft-coverage` example](https://github.com/panyam/agni/tree/main/examples/dft-coverage) walks the same fixture step by step and prints the `agni` command behind each step. Point it at your own board and it runs there too. It ends on the `test-point-coverage` verdicts. Each says what the rule examined and what it found.
