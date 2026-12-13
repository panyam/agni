---
title: "volts-agreement"
description: "Two kinds of claim about a net's voltage disagree: its name, a declaration or a datasheet."
---

### Remedy

Find which source is stale. Rename the net, change the part, or fix the declaration, so all of them state one voltage.

### What it means

Two kinds of claim about a net's voltage disagree. The name says one thing, and a datasheet or a
declaration says another, and their ranges do not overlap. Rev 2b of the properties example keeps
the name `PMIC_IO_1V8` on the output of a 3.0 V LDO. The name says 1.8 V, and the LDO's datasheet
says 2.94 to 3.06 V.

![a net named 1V8 on the output of a 3.0 V LDO is flagged; the same net on a 1.8 V LDO is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/volts-agreement.svg)

### Why engineers want it

A rail's voltage has three sources. The name is what the schematic tells a reader. A declaration
is what the architecture meant. A regulator's datasheet is what the circuit delivers. A change to
one of them rarely updates the others. A second engineer swaps the LDO for a 3.0 V part and keeps
the net name, and every reader of the schematic, and every rule that reads the name, is now
working with the wrong voltage.

This rule compares claims of different kinds on one net, so the stale source shows up as a
finding naming both claims and where each came from.

### How claims compare

- A numeric claim is a range. A datasheet's output row gives its minimum and maximum. A name gives
  a point until the key schema brings a default tolerance (agni 2413).
- Two claims agree when their ranges overlap. A 3.3 V name on a buck rated 3.25 to 3.31 V agrees.
- A datasheet claim comes from a seeded part whose pin table names a power-output pin and whose
  datasheet states one output row with a value, not only a maximum.

### What it skips rather than guesses

- A net with claims of one kind only is not considered. Two name assignments that disagree are an
  overlap, which `assignment-overlap` reports.
- A claim that an override beat, or that is in an unresolved overlap, does not count.
- A switching regulator drives its output through an inductor, so its output row reaches no net
  through a pin, and the rule has no datasheet claim for that rail.
- Without a params tier there are no datasheet claims, and the rule considers nothing on most
  boards.

### Query structure

    select N in nets
      claims = counting volts claims on N, each a range
      kinds(claims) >= 2
      exists pair (a, b) of different kinds where range(a) and range(b) do not overlap -> finding

Reads: net.property. Tier R.

### For software readers

Three caches hold one value: a config file, a database row and a live service's answer. Nothing
keeps them in step. This rule is the consistency check that reads all three and reports when two
disagree, naming which cache said what, rather than trusting whichever one a caller happened to read.
