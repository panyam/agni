## cap-voltage

### What it means

A component is classed as a capacitor and joined by MPN to a seeded datasheet spec. The spec
carries a rated voltage, as a VDC/WV/VR-family symbol or a "Rated Voltage" row. The component
sits on a rail, and the rail's declared voltage times the derate factor (`1.25`) exceeds that
rating.

![a cap whose derated rail exceeds its rating is flagged; margin is fine](images/cap-voltage.svg)

### Why engineers want it

This rule turns the classic
review checklist item ("is every cap rated for its rail, with margin?") into a check
whose limit is the vendor's number with provenance, not a rule-of-thumb constant in code.
The finding cites the datasheet page/table so the margin is verifiable. That follows the
datasheet layer's whole posture (architecture/datasheet-layer.md).

### What it reports for a capacitor it cannot judge

Every capacitor gets a verdict, so the rule states a considered set (agni issue 716). A cap it could
not judge reads as one of two outcomes and never as a pass.

- **Not considered.** The cap has no MPN, an unseeded MPN, or no seeded corpus at all. Or its
  datasheet has no machine-comparable rated-voltage row (architecture/datasheet-layer.md,
  "Comparison semantics"), which includes a unit other than "V". A missing document is a gap in the
  corpus, as in fet-vdss-below-rail.
- **No limit.** The cap's datasheet has a rating, but none of its nets states a voltage, by a
  max_voltage attribute or a name-derived nominal.

The worst (highest) known rail among the cap's nets governs. A pass quotes the rating, the required
voltage, the rail and the datasheet page it compared.

### Query structure

Spec-authored (architecture/rules-and-checks.md, "A rule is a value"). The join and float compare
live in the cap_voltage_detail SpecFunc. It returns a pass statement, the violation sentence, or
`check.NoData` with the outcome and reason. The rule body is still an AST, and the derived Reads
carry the param join as named relations.

    select C in components where class(C) == capacitor
      and not cap_voltage_detail(C) matches /^rated \S+ clears /   // Vrated < worst_rail_V x 1.25
      // cap_voltage_detail returning NoData gives C a not-considered or no-limit verdict

Reads: param.cap_rated_voltage, net.max_voltage, component.mpn, component.class, on_net. Tier R.
