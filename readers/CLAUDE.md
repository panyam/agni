# readers

This file covers the format readers as a group, and the `formats.Loader` passes that every read goes through.

- **A host goes through `formats.Loader`, never a bare reader.** The format-neutral passes run in the Loader. Under a bare reader `classify.StampMPN` never fires, so every component's `mpn` is empty and the whole datasheet tier is empty. No error says so (agni 228). The examples are Go modules of their own, outside the root build, so `examples/common` can repeat this mistake (agni 618).
- **A locator records the path within the design's mount, never the host path.** Readers stamp `ir.Provenance.SourceFile` with whatever path they are handed. The rename happens once, after the read. `Loader.SourceName` maps a path to the name provenance carries, and `relocateSources` walks the message tree by reflection to apply it to every locator in both `ir` and `geom` (agni 501).
- **A host that reads through `Loader.FS` sets no `SourceName`**, because an `fs.ValidPath` is already unrooted. The CLI sets it from its mount table.
- **A new output format inherits the rename, and a new host does not.** A new host that opens files by absolute path and leaves `SourceName` nil publishes the machine that ran it.
- **A new fixture's constructs go in `census/manifests.go`**, in every format, or `TestFixtureCensus` fails on the one it has not met (agni 2084). Mark a construct consumed once its reader reads it.
- **A query's citation list is sorted.** A change to the source string reorders committed captures.
- **Read a corpus design's `design.yaml` before blaming a reader for a gap against another file.** It says which file is the entry, which are companions, and which are older or partial exports (agni 2099).
- **gEDA's oracle is Lepton in the `agni-native` image** (`docker run --rm --entrypoint sh agni-native -c 'lepton-netlist -g geda ...'`). It confirmed gEDA's mirror-then-turn order on 24 pins. `lepton-cli export` writes text as outlines, so check a text angle by eye.
- **xschem's oracle is xschem 3.4.4 in the same image** (`xschem -n -s -f -q --no_x -r -o DIR file`, agni 2109). It wrote `readers/xschem/testdata/hier.xschem.spice`.

Each of these readers has its own CLAUDE.md:

- `readers/allegro/CLAUDE.md` covers the binary Allegro `.brd` reader.
- `readers/altium/CLAUDE.md` covers the Altium `.PcbDoc` reader.
- `readers/edif/CLAUDE.md` covers EDIF netlists, `.eds` schematics, hierarchy and `emit --format edif`.
- `readers/kicad/CLAUDE.md` covers KiCad schematics and boards, and kicad-cli as an oracle.
- `readers/odb/CLAUDE.md` covers ODB++ jobs, ODX, and Allegro's IPC-2581 export.
- `readers/orcad/CLAUDE.md` covers OrCAD Capture `.DSN` designs.
- `internal/sexpr/CLAUDE.md` covers the s-expression parser that the KiCad and EDIF readers share.
- **`ipc2581.Write` takes the board's stack, `BoardGeometry.stackup`**, since `ir.Design` has none (agni 1660). The board names copper by its place in the stack (`F.Cu`, `In1.Cu`), so the writer maps the k-th copper row back to the design's k-th copper layer. It writes no geometry, so an emitted file opens with no outline or parts.
- **`ipc2581.ReadBoardGeometry` draws each `LayerFeature` as it decodes** (agni 2338). After the decode, `Features` holds no tracks, lines or pours, so a new pass over them goes in `drawCtx.draw` in `board_stream.go`. `TestBoardGeometryMatchesTheWholeTreeRead` compares the read with its whole-tree read (`readWholeTree`), and `bothBoardReads` runs a board test both ways. `AGNI_IPC_SWEEP=<file or folder>` adds a file to it, such as the pour board from `go run ./tools/pourboard -meander 16 -parts -o <file>`.
- **The KiCad board read converts each top-level item as its list closes** (agni 2338, `readers/kicad/board_items.go` and `board_stream.go`). A new kind of board item gets a case in `boardBuild.item` and a head in `boardItemHeads`, and keeps no part of its list. `TestBoardReadsMatch` compares the item read with the whole-tree read on every board, and `bothBoardReads` runs a board test both ways. Only a board with its layer table and setup before its first item takes the item read.
- **The KiCad board netlist read, `kicad.Read`, never builds a list it does not read** (agni 2344). `netlistSkips` in `readers/kicad/sexpr.go` leaves out tracks, graphics, models and pour outlines, and `took` in `pcb.go` builds each footprint as it closes. A new field the netlist reads from a skipped list needs its head taken off `netlistSkips`. Never skip a via or a pad, since KiCad 9.0 writes their teardrops one `(` short and a skipped list is read by counting parentheses. `TestBoardNetlistReadsMatch` compares it with the whole-tree read (`readNetlistWholeTree`).
- **The EDIF netlist read leaves out a drawing's points and display settings** (agni 2344, `netlistSkips` in `readers/edif/sexpr.go`). A new lookup of one of those heads needs it taken off the list. `TestEveryEDIFNetlistReadsAsTheWholeTreeDoes` compares it with the whole-tree read.
- **The KiCad sheet netlist walk skips text styling and symbol-body graphics** (agni 2349, `schNetlistSkips` in `readers/kicad/sch_hier_nets.go`). A field's `effects` and every `hide` stay, since `fieldHidden` and legacy power pins read them. `sheetTrees` lets go of a sheet's bytes once it is parsed, so a new pass reads the tree, never the bytes. `TestSheetNetlistReadsMatch` compares the walk with its whole-tree read on every `.kicad_sch`, and `bothSheetReads` runs a test both ways.
- **A helper outside `readers/` that takes `*ir.Design`, such as `internal/symread`, trips C19.** `hack/ir_model_check.sh` allows raw designs only under its listed paths, so a shared read helper needs a line in `hack/ir_model_baseline.txt`. Run `make testall-scan` before pushing (agni PR 2110).
