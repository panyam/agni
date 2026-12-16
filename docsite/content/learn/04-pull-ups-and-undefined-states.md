---
title: "4. Pull-ups and undefined states"
description: "A wire nothing drives has no voltage, and that is stranger than it sounds. Why that needs a resistor, and why one bus fails completely without it."
---

Ask a software engineer what an unconnected input reads and you usually get "zero". A wire nothing drives does not sit at zero volts. It does not sit anywhere, and a large family of resistors exists because of that.

Read [chapter 1](../01-what-a-board-is-made-of/) first, for the idea that a part's job is readable from what it connects to.

This page teaches at [EE3](../levels/#roles-ee3), [EE4](../levels/#failure-modes-ee4) and [EE5](../levels/#numbers-ee5), and the [levels page](../levels/) says what each level means.

## Nothing is a voltage nothing has (EE3)

A logic input on a modern chip is the gate of a {{ explainable "mosfet" }}, one plate of a tiny capacitor. Leakage into it is nanoamps, so the input looks like hundreds of megohms or more.

**A node with enormous impedance has its voltage set by whatever tiny currents happen to reach it.** Coupling, surface leakage and leftover charge matter nowhere else on the board. On a floating input they are all there is, so the line drifts anywhere between ground and the rail.

{{ includeFile "figures/learn-04-floating-vs-pulled.svg" }}

The middle of that range costs more than a bad reading. A CMOS input stage is two transistors in series between rail and ground. At a valid high or low, one is off. **Held in the middle, both are partly on**, and current flows from rail to ground. The part warms up, and the input can oscillate as it drifts across the threshold.

{{ includeFile "figures/learn-04-cmos-midpoint.svg" }}

So every datasheet says never to leave a CMOS input floating. A resistor to a rail (**pull-up**) or to ground (a {{ explainable "pull-down" }}) gives the node somewhere to sit.

The tool has a rule for this, and its verdicts teach more than its findings:

{{ agniRun "content/learn/runs/floating-input.yaml" }}

Read the four `not-considered` rows closely. **You already know how to answer them, and the tool does not.**

[Chapter 1](../01-what-a-board-is-made-of/) used `MCU_NRST` and `PMIC_EN` to teach the decision procedure. `PMIC_EN` carries R2, a 10k to the 12V rail, and chapter 1 read it as a pull-up. `MCU_NRST` carries R3, a 10k to power-good, and chapter 1 read it as a series resistor. The rule sees only a passive part on the net and stops, because the resistor might be the pull or a series element with the driver beyond it. You can resolve that from the net names. The tool cannot, so it declines to guess and says so. [Tutorial 9](../../tutorials/09-read-the-verdicts/) covers reading verdicts like these.

## Some pins can only pull one way (EE3)

Some outputs drive **only low**. The pin connects the line to ground or lets go. These open-drain outputs let many devices share one wire, because two pulling low at once just makes the line low. Two ordinary outputs disagreeing on one net short the supply instead, and chapter 5 covers that as `output-output-conflict`. With nothing driving high, an open-drain bus needs a resistor to a rail and does not work at all without one.

{{ includeFile "figures/open-drain-bus.svg" }}

I2C is the standard example, with two open-drain lines that each need a pull-up:

{{ agniRun "content/learn/runs/i2c-pullup.yaml" }}

The witness says "within 3 hops", not "no resistor to a rail". The rule walks outward through series elements, because a pull-up behind a series resistor or a filter is still a pull-up. Three is the default, not a law. A bus with a deeper series network can declare its own reach in the design's intent ([design intent](../../guide/design-intent/)), and the witness then names that number.

## Why this one is an error (EE4)

Here is the same board with three rules at once. Look at the severity column:

{{ agniRun "content/learn/runs/pullup-severity.yaml" }}

`decoupling-present` is a **warning** and `i2c-pull-up` is an **error**, though both are missing passives and [chapter 3](../03-why-every-chip-needs-capacitors/) argued that missing decoupling is serious. Severity in this catalog answers **"does it work at all"**, not "how sure are we" or "how much do we care".

| Missing part | Board powers up | Fails | Severity |
|---|---|---|---|
| Decoupling on a rail | yes, and runs | later, intermittently, under load or heat, on some units | warning |
| Pull-up on I2C | yes | always, on every unit, at any temperature | error |

Without a pull-up, the I2C bus stays low forever after the first low. The rule's `Impact` calls it a total-function failure. So `error` means the thing cannot work, and `warning` means a likely defect on a board that still runs. Neither says how confident the check is. The verdicts report confidence on a separate axis.

## Choosing the resistor (EE5)

At EE5 you pick a value, and each end of the range has a limit.

{{ includeFile "figures/learn-04-pullup-value.svg" }}

- **Too weak** (too large a resistance) and the line rises too slowly. Everything on the bus has capacitance, and the pull-up charges all of it, so the rise is an RC curve. I2C caps total bus capacitance at 400pF and sets a maximum rise time per speed mode. A large pull-up on a heavily loaded bus misses it.
- **Too strong** (too small a resistance) and the device pulling low has to sink all the pull-up current. Every open-drain output has a maximum sink current in its datasheet. Past it, the low level rises above the VOL the receivers need.

The usual value is a few kilohms, weaker on short light buses and stronger as the bus grows. If I2C works cold and stops when warm, measure the rise time against the pull-up first. The catalog checks presence, not value. Value needs the bus capacitance and sink ratings, a datasheet-tier question for chapter 7.

### Two pull-ups is also wrong

Two 2.2k pulling the same line act as one 1.1k. A device holding the line low then sinks about twice the current the bus was sized for, and still has to stay below VOL. Past that point the low level creeps up and a receiver reads neither state.

It usually arrives the same way. A module carries its own termination so it works standalone, and the board it plugs into already pulls the same bus. Neither schematic is wrong alone, and the board usually still works, so the rule is a warning.

Two pull-ups to two DIFFERENT rails is a worse, separate defect. When one supply is up and the other is not, the bus feeds the rail that should be off. On the bench every supply comes up at once and nothing shows. In the field the board fails on one power-up order.

## What you can now answer

- Why an unconnected input does not read zero, and what it does instead. *(EE3)*
- Why a floating CMOS input costs supply current rather than just reading unpredictably. *(EE3)*
- Why an open-drain bus needs a resistor to work at all, and why several devices can share one line safely. *(EE3)*
- Why one missing passive is an error and another is a warning, on the same board. *(EE4)*
- Which way a pull-up value can be wrong, in both directions. *(EE5)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`i2c-pull-up`](../../reference/rules/i2c-pull-up/) | error | an I2C line reaching no rail through a resistor |
| [`i2c-redundant-pull-up`](../../reference/rules/i2c-redundant-pull-up/) | warning | one bus pulled to one rail by two resistors |
| [`i2c-pull-up-split-rail`](../../reference/rules/i2c-pull-up-split-rail/) | warning | one bus pulled to two different rails |
| [`floating-input`](../../reference/rules/floating-input/) | warning | a net whose pins are all inputs, with nothing driving or pulling it |
| [`profile/missing-pullup`](../../reference/rules/profile-missing-pullup/) | warning | the same question for any bus a declared interface says needs one |
| [`unspecified-pin-with-driver`](../../reference/rules/unspecified-pin-with-driver/) | warning | a pin whose electrical type the design never stated, sitting on a driven net |

The next chapter, [who drives this net](../05-who-drives-this-net/), takes the other half of the question, the case where two parts both answer.
