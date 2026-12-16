---
title: "11. Crystals and oscillators"
description: "A crystal does not produce a signal. Two capacitors decide what frequency it runs at, and adding more of them is a defect."
---

In this short chapter a part's *value* matters as much as its presence, and doing more of the obviously good thing makes it worse.

Read [chapter 3](../03-why-every-chip-needs-capacitors/) first for capacitors, and [chapter 7](../07-reading-a-datasheet/) for ratings.

This page teaches at [EE3](../levels/#roles-ee3) and [EE5](../levels/#numbers-ee5), and the [levels page](../levels/) says what each level means.

## A crystal is not an oscillator (EE3)

Put a quartz crystal on a bench supply and nothing happens. It is a **mechanical resonator**, a sliver of quartz that flexes under a voltage and makes a voltage when it flexes. It does both best at one frequency, set by how the quartz was cut.

The oscillator is the chip. The crystal sits across an amplifier inside it, from output back to input. The crystal passes back only its own frequency, and the loop amplifies that again on each pass.

{{ includeFile "figures/learn-11-start-up.svg" }}

Two capacitors to ground complete the feedback path.

{{ includeFile "figures/crystal-load-caps.svg" }}

## What the capacitors decide (EE3)

They are not decoupling. Nothing here is being smoothed.

A crystal's exact frequency depends on the **capacitance it sees** across its terminals. That is a property of the quartz, not a flaw, so its datasheet states a **load capacitance** as a condition. Run it with 12 pF and it gives you the frequency on the label. The crystal sees the two capacitors in series, so two 22 pF parts present about 11 pF, plus whatever the pins and the traces add.

The traces take this chapter into [EE7](../levels/#layout-ee7). Copper adds stray capacitance to the load, so the same schematic on two layouts presents two loads. The usual practice keeps those tracks short and away from everything else.

## Presence is checkable, value is not (EE3)

{{ agniRun "content/learn/runs/crystal-caps.yaml" }}

The first board lacks a load capacitor on one terminal. The subject is `Y1.2`, a **terminal**, because each side needs its own capacitor and one is not half a solution. The second board passes twice.

The rule does not check the **value**. Presence is a fact about the netlist, and the right value needs three numbers the netlist lacks:

- the crystal's specified load, from its datasheet
- the chip's pin capacitance, from another datasheet
- the stray capacitance of a layout that may not exist yet

[Chapter 3](../03-why-every-chip-needs-capacitors/) drew the same boundary around decoupling, and [chapter 4](../04-pull-ups-and-undefined-states/) drew it around pull-ups. The rule makes the check a netlist allows and states the rest.

A wrong value does not stop the clock. It shifts it by a small percentage, enough to matter. A UART a few percent off frames most characters and corrupts some. A CAN controller off frequency fails at the far end of the bus first. Bugs like these get blamed on cables.

## More is worse (EE5)

Some parts are **ceramic resonators with the load capacitors built in**. They are cheaper and less accurate than a crystal. One three-terminal part replaces a crystal and two caps, presents its specified load internally, and needs nothing external.

The capacitors can also sit inside the **chip that drives the crystal**, and only that chip's datasheet says so.

<details>
<summary>When the chip holds the load capacitors</summary>

Many real-time clocks and low-power MCUs build the load capacitors into their oscillator pins, often selectable in a register. A 32.768 kHz crystal then sits straight across two pins with nothing else on the board. Only the chip's datasheet says so. When that datasheet is in the run and binds the capacitance to that pin, `crystal-load-caps` passes such a terminal. Otherwise it reports the terminal and names the chip it could not read.

</details>

{{ includeFile "figures/learn-11-doubled-load.svg" }}

Fit external caps to either and the load roughly doubles. The oscillator starts slowly, starts off-frequency, or does not start at all over temperature and part spread.

The rule's own `Impact` describes how that shows up: *"The board usually oscillates on the bench and drifts or drops out in the field, and every timed peripheral clocked from it (UART baud, CAN bit timing) goes with it. It is a silent BOM/layout carry-over from a crystal design, invisible until the load is measured."*

Nobody adds them on purpose. Somebody copies an oscillator block, swaps the crystal for a cheaper resonator, and leaves the two capacitors because removing parts feels like the risky edit.

## What you can now answer

- Why a crystal produces nothing on its own, and where the oscillator actually is. *(EE3)*
- What the two capacitors are for, given that nothing is being smoothed. *(EE3)*
- Why the same schematic can run at two frequencies on two layouts. *(EE3)*
- Why a rule checks that the capacitors are present and says nothing about their value. *(EE3)*
- Why adding load capacitors to a part that already has them is a defect rather than margin. *(EE5)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`crystal-load-caps`](../../reference/rules/crystal-load-caps/) | warning | a crystal terminal with no load capacitor to ground |
| [`resonator-redundant-load-caps`](../../reference/rules/resonator-redundant-load-caps/) | warning | a resonator with integrated caps carrying external ones too |

The second has no fixture in this course, so it is described from its catalog entry. One fires when a capacitor is missing and the other when one is present, on parts that look nearly identical on a schematic.

The next chapter, [when the copper matters](../12-when-the-copper-matters/), covers the level that everything so far has deferred to.
