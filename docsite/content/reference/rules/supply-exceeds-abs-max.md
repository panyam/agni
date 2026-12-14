---
title: "supply-exceeds-abs-max"
description: "A power-input pin sits on a rail whose nominal voltage exceeds the part's absolute-maximum supply rating."
---

### Remedy

Feed the part from a rail inside its rated supply range, or change the part for one rated to the rail it sits on. An absolute maximum is a damage threshold rather than a tolerance to design against.

### What it means

A component is joined by MPN to a seeded datasheet spec. It has a power-input pin on a rail, and
the rail's highest voltage claim is above the spec's absolute-maximum supply rating (VIN/VDD/VCC-
family symbol, limit kind ABSOLUTE_MAX).

The rule reads the rail's `volts.max` (agni 2418). That is the highest value across every claim
that counts: the voltage the name states, and the output range of a seeded regulator driving the
rail. A rail named `+3V3` fed by a regulator rated 3.2 to 3.7 V reads 3.7 V, since a part is
endangered at the top of the range. The finding names the claim it read.

![a rail above the datasheet abs-max is flagged; a rail under it is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/supply-exceeds-abs-max.svg)

### Why engineers want it

This was the first rule of the datasheet layer (`architecture/datasheet-layer.md`). Its limit is
the vendor's own number rather than a heuristic threshold baked into a rule. The finding carries
that number with its provenance (document revision, page, table, extraction method, confidence),
so a reviewer checks the citation rather than trusting the tool.

### What it skips rather than guesses

Every input that cannot be trusted is a skip, never a guess:
- no seeded set at all -> not-applicable (`check.Available` reports that it needs `--datasheets`);
- no MPN or unseeded MPN -> silent;
- a part whose spec binds limit rows to pins -> left to `pin-exceeds-abs-max`, which checks each
  terminal against its own row;
- limit rows that are under-specified or carry text-only conditions are not compared
  (param.MachineComparable, the comparison semantics in `architecture/datasheet-layer.md`);
- a row printed in a prefixed unit (mV, kV) is reduced to volts by the parameter layer's one
  conversion table, so a spec seeded as the sheet prints it still compares; if that table does not
  recognize a unit, the row is skipped rather than scaled by a guess;
- a rail with no counting voltage claim is not compared. That covers a name with no parseable
  voltage, two assignments that disagree on it, and a regulator internal such as `12V_FB`, whose
  feedback assignment beats the voltage its name states.

### Query structure

join components to specs by MPN; for each power_in pin, read the attached rail's volts.max and
compare it against the most restrictive machine-comparable abs-max supply row.

    select C in components where spec(C) != nil and not pin_bound(spec(C))
      for P in pins(C) where electrical_type(P) == power_in
        volts.max(net(P)) > min(supply_abs_max(spec(C))) -> finding, naming the claim read

Reads: param.supply_abs_max, pin.electrical_type, net.property, on_net. Tier R.
