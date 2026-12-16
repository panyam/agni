---
title: "3. Why every chip needs capacitors"
description: "Decoupling and bulk, explained at four levels, with the rules that check each one."
---

Every chip on a board has capacitors around it, usually more of them than of anything else. The same capacitor is a different question at four rungs of the [level ladder](../), and the tool checks it at a different tier each time.

Read [EE1](../levels/#parts-ee1) (you know a capacitor stores charge) and [EE2](../levels/#nets-ee2) (you can read a schematic as a graph of nets) first.

This page teaches at [EE3](../levels/#roles-ee3), [EE4](../levels/#failure-modes-ee4), [EE5](../levels/#numbers-ee5) and [EE7](../levels/#layout-ee7), and the [levels page](../levels/) says what each level means.

## The role (EE3)

> *Why is that capacitor there?*

A chip's supply pin needs a **local charge reservoir**.

The word that matters is *local*. A wire from the regulator is enough for a torch and not for a digital chip, because of time.

A chip's output drivers flip within a nanosecond or two of each other, and the chip suddenly demands a gulp of current. That current comes down the trace from the regulator, and a trace has **inductance**, roughly 1nH per millimetre, and inductance resists a *change* in current:

```
V = L · di/dt
```

A 50mm trace is about 50nH. Suppose the chip's demand rises by 100mA over 10ns, so `di/dt` is 10⁷ amps per second. Then `V = 50×10⁻⁹ × 10⁷ = 0.5V`, a 15% sag on a 3.3V part, at the moment the chip is busiest.

{{ includeFile "figures/learn-03-current-gulp.svg" }}

A capacitor at the pin already holds charge, with almost no inductance between them. It supplies the gulp and recharges slowly from the regulator.

{{ includeFile "figures/decoupling-capacitor.svg" }}

Two jobs, two rules:

- A **decoupling capacitor** sits at each supply pin and handles the fast transients. → [`decoupling-present`](../../reference/rules/decoupling-present/)
- A **bulk capacitor** is larger, one per rail, and handles slower swings such as a subsystem waking up. → [`bulk-cap`](../../reference/rules/bulk-cap/)

The first rule's verdicts on the tutorial board:

{{ agniRun "content/learn/runs/decoupling-verdicts.yaml" }}

Each pass names its capacitor, so you can confirm `C1` sits on `PMIC_CORE_3V3` and know the check ran.

`bulk-cap` is absent on purpose. It scopes on rails the design NAMES, by a power symbol, a power flag, a global rail or a declared role. This EDIF netlist names none, so the rule reports not-applicable and says why. An empty set would have read as "the bulk capacitors are fine" (agni issue 426).

## The failure mode (EE4)

> *How does this break, and what does the bench see?*

{{ agniRun "content/learn/runs/decoupling-finding.yaml" }}

The severity is **warning**, though a missing decoupling cap is serious. It is a warning because **the board works**, and that makes the fault expensive. It powers up and passes bring-up. It fails later and intermittently, when many outputs switch at once, when the enclosure is warm, on three units out of ten. The bench sees

- a spontaneous reset,
- a corrupted register read,
- an ADC noisier than it should be,
- a link that drops once an hour.

None points at a capacitor, and engineers lose weeks to it at the end of a project. The rule's reference page puts it in one line: *"Rarely visible at first power-on, expensive to find later."*

That gap between symptom and cost is the general shape of EE4. Severity in this catalog is a **policy** signal, not a confidence signal.

| Severity | Means | Example |
|---|---|---|
| `error` | it will not work at all | an I2C bus with no pull-up cannot signal even once |
| `warning` | usually a defect, and the board still runs | missing decoupling, the largest eventual cost behind the smallest symptom |

## The numbers (EE5)

> *Is this within spec, and which datasheet row says so?*

At EE5 you have to say *which* capacitor, and two numbers matter.

The first is **capacitance**, typically 100nF at each supply pin plus a shared bulk capacitor of a few µF to tens of µF. The chip's datasheet states it and the schematic cannot, so it lives in the parameter layer rather than in a netlist rule.

The second is the **voltage rating**, the maximum working voltage. Ceramic capacitors fail short above it, so an overstressed decoupling cap becomes a dead short from rail to ground. [`cap-voltage`](../../reference/rules/cap-voltage/) checks the rating with a derating factor, because a part run at exactly its rating has nothing left for tolerance or transients:

{{ agniRun "content/learn/runs/cap-voltage.yaml" }}

The finding gives the observed value (6.3V rated), the required value (12.5V), the computation (`rail 10V × derate 1.25`), and **the datasheet page and table**. That is the EE5 skill in miniature. An EE5 claim you cannot trace to a row in a document is an opinion.

A third number catches people, and nothing in this catalog checks it yet. **A ceramic capacitor's capacitance falls as you apply DC voltage to it.**

{{ includeFile "figures/learn-03-dc-bias.svg" }}

Class II dielectrics (X5R, X7R) can lose more than half their marked value at their rated voltage. A 100nF 6.3V X7R on a 5V rail may deliver under 50nF, so a design correct on the schematic is short of decoupling on the bench. Class I dielectrics (C0G/NP0) hold their value and cost more for the same capacitance. The usual habit is a voltage rating well above the rail, often 2× or more, for capacitance stability rather than breakdown margin.

## The copper (EE7)

> *Why must that capacitor be at the pin?*

A board can have the right net, value and rating and still no working decoupling. Current leaves the cap, enters the supply pin, crosses the chip, leaves the ground pin and returns to the cap. That loop has the EE3 inductance, and it grows with the loop's area. Place the cap 20mm away, or route its ground through a long trace instead of straight down into a plane, and the loop swamps the capacitor at the frequencies it was there for.

{{ includeFile "figures/decoupling-loop-area.svg" }}

The rule's remedy says so: *"Add a decoupling capacitor from the rail to ground at each supply pin, and place it at the pin in layout. A capacitor drawn on the rail but placed across the board does not decouple it."*

The rule's scope note says placement is a board-tier notion, and limits like this one are why the tool has a board tier. A netlist can prove a capacitor is *present*, and only geometry can say whether it is *close*.

## What you can now answer

- Why a chip needs a capacitor a few millimetres away when a regulator is already supplying it. *(EE3)*
- Why missing decoupling is a warning rather than an error, and what it looks like on the bench. *(EE4)*
- What a voltage rating means, why a derate factor exists, and why "100nF" on a schematic may not be 100nF in the circuit. *(EE5)*
- Why the netlist check stops where it does, and what a board-tier check would have to add. *(EE7)*

## The rules this page explains

| Rule | Level | What it checks |
|---|---|---|
| [`decoupling-present`](../../reference/rules/decoupling-present/) | EE3 | a rail feeding supply pins carries at least one capacitor |
| [`bulk-cap`](../../reference/rules/bulk-cap/) | EE3 | a named rail carries any capacitor at all |
| [`cap-voltage`](../../reference/rules/cap-voltage/) | EE5 | a capacitor's rated voltage clears its rail, with derating, cited to a datasheet |

The next chapter, [Pull-ups and undefined states](../04-pull-ups-and-undefined-states/), runs the same shape of argument over a resistor.
