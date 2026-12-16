---
title: "9. Sequencing and straps"
description: "Rails have to come up in an order, and parts read their configuration at the instant they do. Both are declared, and both are invisible in a schematic review."
---

[Chapter 8](../08-the-power-tree/) was about what the rails are. This one is about **when** they arrive and **what the parts read at that moment**. A schematic shows neither.

Read [chapter 8](../08-the-power-tree/) first, especially its declarations.

This page teaches at [EE6](../levels/#systems-ee6), and the [levels page](../levels/) says what each level means.

## Order matters, and the datasheet says so (EE6)

A chip with several supplies usually requires them in order. Bring an I/O rail up while the core is at zero, and current flows in through protection diodes never meant to carry it. At best the part draws unbudgeted current and fails to start. At worst it latches up. Latch-up is a self-sustaining short inside the die. It lasts until power is removed and can destroy the part.

So a datasheet states a required order, and the board enforces it with a chain. Each regulator's **power-good** output goes true once its rail is up. It drives the next regulator's **enable** input, so the second rail cannot come up first.

{{ includeFile "figures/learn-09-power-up-timing.svg" }}

On the tutorial board these handles are `PMIC_EN` and `PMIC_PG` from [chapter 8](../08-the-power-tree/).

## Declared, then checked (EE6)

Declare the intended order first:

```yaml
sequences:
  - name: SoC power tree
    relation: enable-gated
    order:
      - {rail: VDD_CORE, good: CORE_PG}
      - {rail: VDD_IO, enable: IO_EN}
```

{{ agniRun "content/learn/runs/sequencing.yaml" }}

The pass states the mechanism, not the conclusion: *"CORE_PG (the power-good of VDD_CORE) reaches IO_EN (the enable of VDD_IO), so VDD_IO is held off until VDD_CORE is good."* Anyone can confirm it on the schematic.

The subject is a **pair**, `CORE_PG + IO_EN`. A sequencing requirement relates two things, so the verdict names both.

The modem item fails: *"both handles are on the design and nothing connects MODEM_PG to MODEM_EN."*

{{ includeFile "figures/learn-09-pg-to-en.svg" }}

Both handles connect to the MCU, so **firmware** enforces that sequence, not copper. The finding is true, and it may not be a *defect*. That depends on whether the firmware is trusted to sequence, and whether it does so before enabling the rails. No netlist holds either fact, so the rule reports what it sees and stops.

## The same board, declared differently (EE6)

Here is [chapter 8's](../08-the-power-tree/#nothing-here-is-a-fact-about-the-world-ee6) point at its sharpest. Same design file, same wiring, the order declared the other way round:

{{ agniRun "content/learn/runs/sequencing-reversed.yaml" }}

*"CORE_PG reaches IO_EN, which is the declared order inverted."*

The board did not change, and the chain that passed now fails. The rule tells a missing chain from a backwards one. At this level a design is correct only *with respect to* a declaration, and the declaration can be wrong as easily as the board.

## What a part reads on the way up (EE6)

Many chips read some pins **once**, as reset releases, to fix a setting such as a bus address, a boot source or a memory width. A resistor ties each of these **straps** high or low.

Strap bugs hide for two reasons. The value is latched once at power-up, so nothing later shows what was read. And a strap is a resistor to a rail or ground, so it looks like any pull-up from [chapter 4](../04-pull-ups-and-undefined-states/).

{{ includeFile "figures/strap-bit-order.svg" }}

Several straps can encode one number, and the interesting failure spans two parts:

{{ agniRun "content/learn/runs/straps.yaml" }}

In the first declaration, two PHYs on one MDIO bus both strap to address 1. Each is correct alone, every connectivity check passes, and every resistor is right. The parts fight over the address as soon as either is spoken to. The bus then looks noisy or marginal, not miswired.

{{ includeFile "figures/learn-09-two-phys-one-bus.svg" }}

No single schematic page shows this, so it needs a rule more than a reviewer.

The second run declares the same `.edn` for a part with its address pins numbered the other way round, as some datasheets do. The declared net *order* states which pin is the high bit. Read MSB-first, the same three resistors give 4 rather than 1, and the devices no longer clash.

The collision verdicts name a **pair** too, because "do these two collide" asks about two things.

## What you can now answer

- Why a chip cares which of its rails arrives first, and what latch-up is. *(EE6)*
- How a board enforces an order in hardware, and what the two handles are called. *(EE6)*
- Why the same board can pass one declaration and fail another, and what that says about correctness at this level. *(EE6)*
- Why an address collision is invisible in a schematic review. *(EE6)*
- Why "nothing connects these" is a true statement that may not be a defect. *(EE6)*

## The rules this page explains

| Rule | Severity | What it checks against |
|---|---|---|
| [`intent/sequence-*`](../../reference/rules/intent-sequence/) | warning | a declared power-up order against the enable chain in copper |
| [`intent/strap-address-collision`](../../reference/rules/intent-strap-address-collision/) | error | two devices on one declared bus strapping to the same address |
| [`intent/property-strap`](../../reference/rules/intent-property-strap/) | warning | a single strap pin against the level the declaration states |

A sequence rule takes its name from your declared sequence, so "SoC power tree" compiles to `intent/sequence-soc-power-tree`.

The next chapter, [interfaces and what they require](../10-interfaces-and-what-they-require/), is the last of the three system chapters.
