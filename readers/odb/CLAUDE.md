# readers/odb

This file covers the ODB++ job reader, ODB++X (ODX), and the Allegro export quirks that the ODX and IPC-2581 reads share.

- **An ODB++ job is a directory, entered by its `matrix/matrix` file** (agni 1250). The registry keys that path as `.odb++` (`lowerExt`). An archive of the job reads as its folder through `internal/archivefs` (agni 1591), so this reader never unpacks an archive. A job's own compressed members (`.Z`, `.gz`) are the format's, and it decodes those. The CLI and the proposer turn a job folder into its matrix entry.
- **A host gathering a design's files asks `formats.DesignRoot`.** Otherwise it fetches `matrix/` alone.
- **A pin's net comes from its toeprint record, and a copper feature's from eda/data's `FID` list**, never from geometry.
- **The fixtures are `kicad-cli pcb export odb` output** (`make odb-fixtures`, KiCad 9+). `TestODBReadsAsItsKiCadSource` holds each fixture to its source board, pad positions included.
- **`make odb-oracle` holds the six samples boards to `readers/formats/testdata/odb_oracle.baseline`.**
- **The gate reads foxBMS's Altium-written jobs** (`odb-altium`). Their pins are named `J500-1`, and their `FGR` groups are not nets.
- **A record may end with `;ID=<n>` after its attributes** (ODB++ 8, agni 1685). `fields` ends the attribute tail at the next `;`. A value that does not parse goes in `read_notes`, never fails the read.
- **ODB++ forbids spaces in a name.** `/USB Hub/VBUS` arrives as `/USB_Hub/VBUS`, and a schematic-against-layout diff reports it renamed.
- **KiCad's exporter leaves out a footprint marked `exclude_from_pos_files`.** It nets copper by what touches, so a planted short moves a track onto the other net (demo-board).
- **A back part's package flips when it is on the back or marked M, not both** (agni 1656). Altium and Allegro mark it N, and KiCad marks it M with the package already flipped. `odxPlace` and `packageOutline` share the rule.
- **Tools write a stack's `.layer_dielectric` two ways** (agni 1660). KiCad lists each dielectric in the matrix and writes every layer's own thickness. Altium and Allegro's zaius list none, and write the dielectric below each copper on that copper. With no dielectric in the matrix, the reader adds the rows back. Allegro writes `.copper_weight` in micrometres (18, 35), so 10 or more reads as micrometres. `TestAllegroODBStacksSumToTheirStatedThickness` holds the Allegro jobs to their totals.
- **ODX is ODB++ in one XML file rooted at `<ODX>`** (agni 1372, `readers/odb/odx.go`). It fills the job reader's own `parsedJob`, so its netlist and board come out of the job code. `.xml` is sniffed by root element.
- **ODX names a pin by its number**, since the name can be a placeholder such as `un_1`.
- **Allegro writes `encoding = "ISO-8859-1"` with spaces**, and Go's decoder ignores that form. `odxDecoded` reads the declaration itself.
- **A `CAD_SET` attribute holds until the next one changes it.** Allegro writes a via's tracks after its `USAGE="VIA"` pad without a reset, so `USAGE` marks pads alone. A surface on no net is kept on `$NONE$`.
- **`TestODXReadsAsItsIPC2581Twin` holds parasdr's two Allegro exports to each other** (`cadence-exports`). `TestParasdrsCopperAgreesAcrossItsReads` holds both exports' tracks, vias and pads to the `.brd` (agni 1383).
- **Allegro's IPC-2581 export writes a track's width in an inline `LineDesc`**, and a straight run as a `<Line>`.
- **It puts each drill hit in a `Set` with no net**, so a via takes its land's net.
- **It names a drill layer for its copper span** (`IPC2581DRILL_1-6`) in place of a `<Span>`.
- **It names an unconnected pin's net `Unused_<8 hex>`.** Both IPC-2581 reads take that as no net.
- **A plane net is a net whose `PLN` subnet owns copper on a `POWER_GROUND` layer** (agni 1991). A via's pad sits on every plane layer it crosses, under the via's own net, so counting any copper there marked 86 nets on pc069.
- **KiCad's export writes a plane fill as one contour, with a zero-width slit to each clearance and no hole contours.** `copperShape` splits it back with `geomath.Unslit`, and a contour that does not split stays as written with a read note (agni 2014).
- **A DOCUMENT layer is a documentation row in either context, unless KiCad wrote the job** (agni 2079). KiCad writes its user, fab and courtyard layers as MISC DOCUMENT, with the footprint user-layer drawing agni 946 leaves out.
- **A pad feature turns clockwise and then mirrors** (orient 9, the spec's "Rotation and Mirroring"). KiCad 9 and 10 write a back pad's chamfer corners as the board shows them and mirror it again, so royalblue's J1.3 stays in the oracle baseline (agni 2095).
