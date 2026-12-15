---
title: "dl/symbol-part-mismatch"
description: "A part's own part number differs from the one its library cell states."
---

### Remedy

Check whether the part was swapped. If it was, update the symbol from the new part's library cell. If the cell's number is a generic one many parts share, the finding can be waived.

### What it means

Picture a board where U1 was a TLV70025DDCR, a 2.5 V regulator, and someone swapped it for the 3.3 V
TLV70033DDCR in the BOM. The schematic still places U1 from library cell `40012345`, and that cell
states its own part number, `TLV70025DDCR`. The sheet draws the old part's symbol, and an export may
even caption U1 with the cell's name. A reviewer reading the sheet sees the old part.

![U1 states TLV70033DDCR while its cell states TLV70025DDCR, so it is flagged; U2 takes the cell's number and is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/symbol-part-mismatch.svg)

The rule compares each part's own number, `component.mpn`, with the number its library cell states,
`component.cell_mpn`. It ignores case and spaces, so `tlv70025ddcr` matches `TLV70025DDCR`.

    U1  own TLV70033DDCR  cell TLV70025DDCR  -> flagged
    U2  own (none, so the cell's)            -> passes
    U3  own tlv70025ddcr  cell TLV70025DDCR  -> passes

### Why engineers want it

A part swap that keeps the symbol is easy to miss. The netlist and the BOM agree on the new part, so
nothing else disagrees. When the two parts share a pinout the board works, and the sheet documents the
wrong part. When they don't, the symbol's pins no longer match the part on the board.

### How it is written

It is a datalog rule (`query.RuleFromQuery`) over two relations. `component.cell_mpn` comes from the
part type the component's first section resolves to: its typed `mpn`, else an attribute under one of
the lexicon's MPN keys. For an EDIF cell that is a property such as `Manufacturer_PN` on the cell.

    bad(?ref, ?own, ?cell) :- key(?ref, ?own, ?cell, ?a, ?b), ?a != ?b;

### Where it says nothing

- A part whose cell states no part number has nothing to compare, and is left out.
- A cell that states a generic number many parts share, such as one resistor cell for every value,
  flags each part that names its own value. Waive those, or keep the number off the cell.
- Whether `Parts` on a cell's view states a part number in some exports is an open question on agni
  issue 2584. Until it is answered, only the MPN-named properties count.
