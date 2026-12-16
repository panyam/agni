---
title: "1. What a board is made of, and why"
description: "A board is a few kinds of part doing about twenty jobs. How to tell which job, from the schematic alone."
---

An unfamiliar schematic looks like several hundred arbitrary components. A board is made of **very few kinds of thing**, and each does one of a **small number of recurring jobs**. What a part connects to usually names its job.

Read [EE1](../levels/#parts-ee1) first. It assumes you know that a resistor resists, a capacitor stores charge, and a chip does something complicated in the middle.

This page teaches at [EE1](../levels/#parts-ee1), [EE2](../levels/#nets-ee2) and [EE3](../levels/#roles-ee3), and the [levels page](../levels/) says what each level means.

## A board is a few kinds of thing (EE1)

Notice only how few *kinds* of thing are on this board:

![The tutorial gateway board, drawn from its declared schematic companion]({{.Site.PathPrefix}}/static/images/learn/gateway.svg)

`agni render examples/tutorial-project/boards/gateway` drew it from the schematic the design declares.

Now ask what is on it:

{{ agniRun "content/learn/runs/board-classes.yaml" }}

Twenty-two rows cover **nineteen parts** in nine kinds: capacitor, resistor, diode, tvs, connector, [test point](../13-design-for-test/), ic, regulator, clock. A real board has hundreds of parts and about the same vocabulary, plus inductors, ferrites, transistors and a fuse. The kinds barely grow with the part count.

**There are more rows than parts.** `D1` is `diode` and `tvs`, and `U1` and `U2` are each `ic` and `regulator`. A class is a family tag. A rule about reverse current cares that D1 is a diode, and a rule about ESD protection cares that it is a TVS.

**`U3`, `U4` and `U5` are only `ic`.** Their part numbers (`ACME-MCU-G1`, `ACME-CAN-XCVR`, `ACME-EEPROM-4K`) say processor, CAN transceiver and memory. The connections do not carry that identity, and a reader guessing "MCU" from a string would fail on the first part named differently. So the tool reads it from a *declaration*. The design carries an `interface: CAN` property on `U4`, and the board's interface profile checks `U4` against what CAN requires (chapter 10).

**Half the board is capacitors and resistors.** They are nine of the nineteen parts here. On a real board the passives are usually eighty to ninety percent of the part count, and they look the most arbitrary. The rest of this chapter is about them.

## The same part, different jobs (EE2)

Ask for every resistor with its part number and the nets it touches:

{{ agniRun "content/learn/runs/resistor-jobs.yaml" }}

Three resistors, two of them the same `10k` part, three jobs. The table alone tells them apart:

{{ includeFile "figures/learn-01-resistor-jobs.svg" }}

**R1 (120Ω) bridges `CAN1_CANH` and `CAN1_CANL`**, the two halves of a differential pair, so it is a **termination**. A CAN bus is a transmission line. A signal reaching an unterminated end reflects and collides with what follows, and the terminator absorbs it. The CAN standard specifies a characteristic impedance of 120Ω, and the board's CAN profile declares the requirement (`{type: termination, params: {high: CANH, low: CANL}}`).

**R2 (10k) runs from the enable pin `PMIC_EN` to the rail `PMIC_MAIN_12V0`**, a **pull-up**. It holds the signal high when undriven, so the power management chip comes up enabled.

**R3 (10k) sits in series between two signals**, the reset line `MCU_NRST` and the power-good line `PMIC_PG`. The power-good output holds the processor in reset until the rails are up, and the resistor limits the current if the two ever fight.

**The value tells you almost nothing on its own. What it connects to tells you nearly everything.**

## The decision procedure (EE3)

For any two-terminal part, look at what is on each end:

| One end | Other end | It is probably a | Why |
|---|---|---|---|
| signal | rail | **pull-up** | holds the line high when undriven |
| signal | ground | **pull-down** | holds the line low when undriven |
| signal | the other half of a pair | **termination** | absorbs the reflection at the end of a line |
| signal | a different signal | **series** resistor | damping, current limit, or isolation |
| rail | ground | **decoupling or bulk cap** | local charge reservoir ([chapter 3](../03-why-every-chip-needs-capacitors/)) |
| rail | a different rail | **filter or protection** | ferrite, fuse, or an OR-ing diode |
| signal | ground, and it is a cap | **filter** | shunts high-frequency noise away |
| pin of a crystal | ground | **load capacitor** | sets the oscillator's operating point |

Net names carry intent, and the tool has a [naming conventions](../../guide/naming-conventions/) layer for that reason. A part's *class* plus its *topology* nearly always settles the job, so many rules take the shape "a part of class X on a net of kind Y".

A resistor between two signals could be damping an edge, limiting current into a protection diode, or a footprint nobody stuffed. A netlist cannot tell those apart, so the rules report `not-considered` there rather than guess.

## The recurring jobs (EE3)

The list is short and finite, so an unfamiliar part is a lookup rather than a mystery.

| Job | Parts doing it | Rules |
|---|---|---|
| holding a line at a known level | pull-up, pull-down | `floating-input`, `i2c-pull-up`, `profile/missing-pullup` |
| supplying charge locally | a decoupling cap per supply pin, a bulk cap per rail | `decoupling-present`, `bulk-cap` ([chapter 3](../03-why-every-chip-needs-capacitors/)) |
| making a signal the right size | a divider, a series current limit for an LED or input, a level shift | `led-polarity` |
| taming an edge | a series damping resistor, a ferrite between noisy and quiet domains, a snubber across a switch | |
| ending a transmission line | a termination across a pair, or to ground at a bus end | `profile/termination` |
| configuring at boot | strap resistors, zero-ohm links | the design-intent strap rules, `intent/strap-address-collision` (chapter 9) |
| surviving the outside world | a TVS or ESD clamp at an outward connector, input reverse-polarity protection, a fuse | `profile/esd`, `esd-protection` |
| measuring | a shunt resistor, a divider into an ADC's range | |
| keeping time | a crystal and two load caps, or an oscillator packaging both | `crystal-load-caps`, `resonator-redundant-load-caps` (chapter 11) |
| moving energy | the inductor in a switching regulator | |

Some rows need a reason.

- A line that nothing drives has no defined voltage (chapter 4).
- The edge-taming parts exist because a fast edge is also a radio transmitter.
- A strap resistor encodes a number the chip latches at reset. A zero-ohm link makes an option selectable at build time.
- A shunt resistor turns a current into a voltage you can read.
- The switching inductor stores and releases energy every cycle. Only in this job is the part the point of the circuit.

Counted by part, the list runs to about twenty, and it covers nearly every small part on a board.

## What the chips are doing

Chips usually name themselves by part number, in a few roles: a **processor** or controller that runs the software, **regulators** that make the rails, **transceivers** that convert between a chip's logic levels and a bus's electrical standard, **memory**, **sensors**, and **connectors** as the boundary with everything off-board.

The small parts serve the chips. Some chip's datasheet asked for each one, or a signal between two chips needed conditioning.

{{ includeFile "figures/learn-01-chip-helpers.svg" }}

When you cannot work out why a passive is present, ask "which chip needed this, and what for".

## What you can now answer

- Roughly how many *kinds* of thing are on a board, and why the list does not grow with board size. *(EE1)*
- Why the same 10k resistor is doing two different jobs in two places. *(EE2)*
- Given a two-terminal part and the nets on each end, what job it is probably doing. *(EE3)*
- Why a netlist sometimes cannot tell, and why that is reported rather than guessed. *(EE3)*

## The rules this page explains

None on its own. Chapter 1 supplies the vocabulary for the rest of the catalog. On any board you are handed, run the two queries above in that order to orient yourself.

The next chapter, [The drawing is not the circuit](../02-the-drawing-is-not-the-circuit/), covers the ways a schematic can show a connection that does not exist and hide one that does.
