# bom-reconcile

A project that reads its board's bill of materials and holds it to the netlist (agni issue 373).
`boards/gateway/design.yaml` names the BOM with `bom: bom.csv`, and `project.yaml` says which columns
of the team's BOM template hold the designators, part number, manufacturer and quantity, under
`bom_mapping:`.

```
agni check examples/bom-reconcile/boards/gateway --rule bom-part-not-ordered \
  --rule bom-line-not-on-board --rule bom-quantity-mismatch --rule bom-designator-twice
```

The BOM was written with one disagreement of each kind:

| Rule | Finding | What happened |
|---|---|---|
| `bom-part-not-ordered` | U5 is on the board and no BOM line orders it | the EEPROM was added to the schematic after the BOM was exported |
| `bom-line-not-on-board` | bom.csv:9 orders R4, which is not on the board | R4 was removed from the schematic, and its line was not updated |
| `bom-quantity-mismatch` | bom.csv:5 orders 3 for 2 designators (C5, C6) | someone ordered a spare on the line |
| `bom-designator-twice` | U3 is ordered by 2 BOM lines (bom.csv:13, bom.csv:16) | a line was pasted from the last revision |

`bom.xlsx` is the same BOM saved from a spreadsheet, with a revision history on a second sheet.
Change `bom: bom.csv` to `bom: bom.xlsx` and the check reports the same four findings, each naming its
row in the sheet as `bom.xlsx:9`. agni reads a workbook's first sheet. `cmd/agni`'s
`TestTheBomExampleReadsItsXlsxTwin` holds that.

The BOM's part number also wins for a part's identity. U2's symbol carries `ACME-LDO-1V8`, and its
BOM line orders `ACME-LDO-1V8B`:

```
agni query examples/bom-reconcile/boards/gateway 'component.mpn("U2", ?m) => ?m'
```

answers `ACME-LDO-1V8B`, so a datasheet check looks the part up by what is bought. The BOM never adds
or removes a part (CONSTRAINTS C21). `boards/gateway/gateway.edn` is the tutorial's board, kept in
step by `hack/fixture_copies.txt`. `cmd/agni`'s `TestTheBomExampleReportsEachDisagreement` holds the
table above.
