# readers/altium

This file covers the Altium `.PcbDoc` reader.

- **An Altium `.PcbDoc` is a Microsoft compound file** (agni 1349). The reader reads it over the MS-CFB reader in `internal/cfb`.
- **`TestAltiumPcbDocMatchesItsODBExport` holds the five foxBMS boards to their ODB++ jobs.** The boards come from the `altium` samples artifact and the jobs from `odb-altium`.
- **The stack comes from Board6's `LAYER<n>` keys along the copper chain** (agni 1601). `LAYER<n>DIEL*` is the dielectric under layer n, and `TOPHEIGHT`/`BOTTOMHEIGHT` the masks. Board6 states no board thickness of its own. `TestAltiumStackMatchesItsASCIISave` holds the OSP boards to Altium's ASCII saves, and `TestAltiumStackMatchesItsODBExport` the foxBMS boards to their ODB++ jobs.
- **A part's height is its component record's `HEIGHT`, which Altium's ODB++ export writes as `.comp_height`** (agni 1643). A part with `HEIGHT` 0 takes its tallest `ComponentBodies6` body's `OVERALLHEIGHT`, which the export writes as 0. `TestAltiumHeightsMatchItsODBExport` holds 1,588 foxBMS parts to their jobs.
- **A part's block stands on its 3D bodies' outlines** (agni 1668). Each `ComponentBodies6` record ends with a vertex count and x, y doubles in board coordinates, and the reader draws each as an `F.Fab`/`B.Fab` outline of the part. Altium's ODB++ export writes its package outlines from the same bodies, and `TestAltiumBlocksStandOnTheirBodies` holds 1,690 foxBMS blocks to them.
- **Altium's ODB++ export writes no dielectric rows.** It puts the dielectric under each copper layer in that layer's `.layer_dielectric`, and the ODB++ reader turns it back into a dielectric row (agni 1660).
- **The board designator is the designator text, not `SOURCEDESIGNATOR`.** `SOURCEDESIGNATOR` repeats across a multi-channel design's channels.
- **Pads are stored at board positions**, so the reader solves their footprint-local positions.
- **The reader leaves out copper from a polygon pour or a graphical component**, as Altium's export does.
- **Part numbers come from the `PrimitiveParameters` stream.** Some parts spell the key `PartNumber`, and that spelling is an MPN alias.
- **A slotted pad's hole is in Pads6's sixth subrecord** (agni 2084). The hole shape is at 262 (2 a slot), the slot length at 263 and its turn within the pad at 267. The pad's hole size is the slot's width. `TestAltiumSlotsMatchItsASCIISave` holds the OSP carrier's 28 slots to the ASCII save's `HOLETYPE=2`, `HOLEWIDTH` and `HOLEROTATION`.
- **A mechanical layer is a documentation row only when Board6 marks it `MECHENABLED`** (agni 2079). Its number says only that it is mechanical, so its Board6 name gives the kind. foxBMS's master leaves Mechanical 16 disabled.
- **A primitive on a mechanical layer past 16 writes 72 in its V6 layer byte** (agni 2093). Its own layer is the V7 id at Tracks6 +41, Fills6 +42, Arcs6 +52 and Texts6 +226, Mechanical n as 0x0102<<16|n. Board6's `LAYERV7_<i>` and `LAYER_V8_<i>` lists name and enable it. `TestAltiumExtendedMechanicalLayersMatchTheASCIISave` holds the OSP carrier's tracks and fills to the ASCII save's `LAYER_V7`.
- **A fill (Fills6, record type 0x06) is a rectangle turned about its middle** (agni 2105). On copper it is a four-corner `CopperShape` on its net, elsewhere a filled graphic. `TestAltiumCopperFillsMatchTheASCIISave` holds the carrier's 5 copper fills to the ASCII save. Every corpus fill on a kept layer turns 0 or 180 degrees, so only `TestAFillTurnsAboutItsMiddle` checks a quarter turn.
