---
title: "12. When the copper matters"
description: "The last chapter. Everything so far treated a design as a graph; the board is a physical object, and a whole class of defect lives only there."
---

Every chapter so far has treated a design as a **graph** of parts, nets, and what connects to what. That model has deferred one thing since [chapter 3](../03-why-every-chip-needs-capacitors/#the-copper-ee7). A board is a physical object, and its copper has width, position, and neighbours.

Read the whole course so far first. This chapter explains why the earlier ones stopped where they did.

This page teaches at [EE7](../levels/#layout-ee7), and the [levels page](../levels/) says what each level means.

## The promises this chapter is here to keep (EE7)

Three earlier chapters pointed at this one.

[Chapter 3](../03-why-every-chip-needs-capacitors/#the-copper-ee7) took a decoupling capacitor on the correct net, placed 20 mm from the pin. Its loop with the chip has enough inductance to defeat it at the frequencies it was fitted for.

{{ includeFile "figures/learn-12-decap-distance.svg" }}

[Chapter 11](../11-crystals-and-oscillators/) said the stray capacitance of the tracks counts toward a crystal's load, so the same oscillator schematic runs at two frequencies on two layouts.

[Chapter 1](../01-what-a-board-is-made-of/) put {{ explainable "termination" }} on its list of jobs. Termination only matters because a track is a transmission line, and whether it acts as one depends on its physical length relative to the signal on it.

None of those is checkable from a netlist, and all of them are ordinary.

## What geometry can answer (EE7)

Give the tool the copper and it can answer a different class of question:

{{ agniRun "content/learn/runs/copper-geometry.yaml" }}

Each verdict carries something no earlier chapter's did.

**`copper-clearance` names a pair and a place.** `CLOSE_A + CLOSE_B` have copper running closer than the process can reliably keep apart, with `worst gap 0.040mm near (10.00, -12.00)mm`. "These two are too close" is unactionable without knowing where, so the verdict carries a coordinate. [Chapter 9](../09-sequencing-and-straps/) used the same pair-shaped subject for sequencing. The defect is a relation rather than a property.

**`track-width` and `annular-width` name a net and a count.** One track segment is below `0.127mm`, and one via's ring of copper is below `0.075mm`. Neither is a connectivity question. The net is connected, by metal too thin to be made reliably.

{{ includeFile "figures/via.svg" }}

## A fourth kind of authority (EE7)

`0.127mm` is not a physical law, and no component datasheet states it. It is the width a **fabricator** can hold. A different process, or more money, gets you a smaller number, and a cheaper one may not manage this one. That limit is a business relationship as much as an engineering fact.

The course has now seen four answers to "who says what is correct":

{{ includeFile "figures/learn-12-four-authorities.svg" }}

A check is only as meaningful as the authority behind its threshold. When one fires, ask which of the four you are looking at, and the answer tells you what to do. You argue with a fab about clearance. You do not argue with a floating input.

`netclass-track-width` and `netclass-via-drill` sit at the same tier and answer to a **net class**, your own declaration of how a group of nets should be routed. A power net carries more current than a signal net and wants more copper, and nothing in the geometry says which is which.

## The netlist did not change (EE7)

{{ agniRun "content/learn/runs/clearance-unchanged.yaml" }}

{{ includeFile "figures/learn-12-clearance.svg" }}

`CLOSE_A` and `CLOSE_B` are correctly two separate nets, and the connectivity rules do not object. `duplicate-net-name` passes because each name is claimed once. `output-output-conflict` passes because neither has two drivers. Both would go on passing at a gap of 0.004 mm instead of 0.04.

<details>
<summary>Why single-pin-net fails on this board</summary>

`single-pin-net` fails because a bare `.kicad_pcb` fixture has one pad per net, so every net on it is a stub. That has nothing to do with the clearance. It would fire the same on a board whose copper was a mile apart.

</details>

No netlist inspection, query, or care with the schematic would find the real defect. The connectivity is right. The board is wrong.

A geometry pass keeps the same discipline:

{{ agniRun "content/learn/runs/clearance-pass.yaml" }}

It states that the two nets never came within the floor, and in how many places it looked. That is the considered set from [chapter 5](../05-who-drives-this-net/#two-nets-opposite-problems-ee3) at the board tier.

Every earlier chapter stops here, so the tool has a board tier and does not treat the schematic as the design. A netlist is a model, and it leaves out the things decided after the schematic is signed off.

## What you can now answer

- Why a decoupling capacitor's position changes whether it works, and why chapter 3 could not check it. *(EE7)*
- Why a clearance finding carries a coordinate when almost nothing else in the catalog does. *(EE7)*
- Where a fabrication limit comes from, and how that differs from a datasheet limit. *(EE7)*
- Why two nets can pass every connectivity rule in the catalog and still be a defective board. *(EE7)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`copper-clearance`](../../reference/rules/copper-clearance/) | error | copper of two nets closer than the process floor |
| [`track-width`](../../reference/rules/track-width/) | warning | a track segment below the fabrication minimum |
| [`annular-width`](../../reference/rules/annular-width/) | warning | a via whose ring of copper is too thin to drill reliably |
| [`netclass-track-width`](../../reference/rules/netclass-track-width/) | warning | a net routed narrower than its declared class requires |
| [`netclass-via-drill`](../../reference/rules/netclass-via-drill/) | warning | a via drilled smaller than its declared class requires |

## The end of the course

Twelve chapters climb the ladder. You started able to name components. You can now look at an unfamiliar board and

- say what most of its parts are for
- predict how each would fail and what the bench would see
- check a part against its datasheet and cite the row
- read its power tree and say what has to come up first
- know which questions only the copper answers

You can also tell **what a report did not look at**. That thread runs from chapter 5's pass on a broken net, through the `not-considered` verdicts, to [chapter 10's](../10-interfaces-and-what-they-require/#what-a-satisfied-requirement-says-ee6) satisfied requirement, which used to produce no output at all. A tool that tells you what it checked is worth more than one that tells you it found nothing. Knowing the difference separates using a checker from trusting one.

Where to go next:

- The [tutorials](../../tutorials/) take one board from a first read to a checklist gating CI.
- The [rules catalog](../../reference/rules/) now reads as a list of things you understand.
- [Building a check rule](../../build/check-rule/) shows how the reasoning in these chapters becomes something a machine runs.

[Chapter 13](../13-design-for-test/) comes after the climb. It treats the built board as something a test engineer has to measure, and it reads best once the rest of the course is familiar.
