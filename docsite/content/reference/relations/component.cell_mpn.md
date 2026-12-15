---
title: "component.cell_mpn"
description: "the part number the component's library cell states for itself"
---

### What it is

`component.cell_mpn(ref_des, mpn)` yields one row per component whose library cell states a part
number for itself. In EDIF that is the cell's `Manufacturer_PN` or another MPN-named property. In
general it is the part type's `mpn`, else one of its attributes under the lexicon's MPN keys. A
component whose cell states none produces no row.

### For hardware engineers

A schematic places a symbol from a library, and the library's cell can carry a part number of its
own. Usually the placement's part number, `component.mpn`, is the same one. When the two differ, the
part was most likely swapped in the netlist or the BOM while the symbol stayed. The sheet may then
still caption the part with the old cell, and the symbol's pinout may be the old part's. The
`symbol-part-mismatch` rule lists those parts (agni issue 2584).

### For software engineers

`component.mpn` is the resolved answer, with the placement's own attributes ahead of the cell's.
This relation is the cell's side alone, so a query can compare the two:
`component.mpn(?r, ?m), component.cell_mpn(?r, ?c), ?m != ?c`. It is a partial projection over
`Components()`, keyed by ref-des.

### Go projector

`componentCellMPNFacts` in `stdlib/relations/facts.go` emits a row for each component where
`Model.CellMPN` is non-empty. `CellMPN` reads the part type through `classify.Lexicon.PartMPN`, the
way `StampMPN` reads it.
