---
title: "CLI reference"
description: "How agni's commands fit together, the global flags, agni.yaml, and the formats agni reads."
---

`agni` reads a design file and answers about it. You pass the design file directly and never name
a format, because agni picks the reader by the file's extension.

A **design folder** works wherever a `<file>` is expected. The folder holds a `design.yaml`, which
names the design's entry file and its companion views. Agni reads all of them, so one argument runs
a {{ explainable "netlist" }}'s connectivity rules and a board's copper rules. See
[Projects and designs](../../architecture/projects-and-designs/).

The commands fall into four groups by what each one takes as its argument.

{{ includeFile "figures/agni-command-map.svg" }}

## Every command and its flags

The [command reference](../../reference/cli/) has a page for each command, grouped by task. Each
page is generated from `agni <command> --help`, so it matches the CLI. In a terminal,
`agni --help` lists the commands by the same groups, and `agni designs push --help` prints one
subcommand's page.

A command that fails a gate exits `2`, and a command that fails to run exits `1`. `check --fail-on`,
`review --fail-on-outcome` and `review --min-answered` all use these codes, so a CI script reads
`2` as a problem in the design and `1` as the tool failing.

## Machine configuration in `agni.yaml`

The flags that say *where bytes are* can live in a file instead of on every command. `agni.yaml` is
searched for beside the working directory, upward a few levels, then in `$XDG_CONFIG_HOME/agni/`
(or `~/.config/agni/`). The first one found wins outright.

```yaml
# agni.yaml
mounts:
  boards: /srv/boards
  shared: /srv/shared
symbol_paths:
  - /usr/share/kicad/symbols
model_paths:
  - /usr/share/kicad/3dmodels
model_vars:
  ANT3DMDL: /srv/models/antmicro
web_dir: /usr/share/agni/web
native_tools:
  - kicad-cli
```

Paths are resolved against the directory you ran from. A mount is an error when it names a
directory that is not there, so a file meant to serve every working directory wants absolute paths.

A run says which file it took config from, on stderr. An explicit `--mount`, `--symbol-path`,
`--model-path`, `--model-var`, `--web-dir` or `--enable-native` wins outright rather than merging, because naming a mount table
answers for the whole table.

`web_dir` is where the viewer's own assets are. It belongs to this tier because it locates bytes and
cannot change what a run concludes, and a wrong value fails at startup rather than quietly. A repo
checkout needs nothing here, since the default `web` already resolves per-directory. An installed
binary has no relative answer when it runs from a design folder, so it needs this key or
`AGNI_WEB_DIR`.

`native_tools` is the file form of `serve --enable-native`. It belongs here by the same test, because
it says which golden renderers EXIST. Naming one that is not installed fails at the point of use,
with the tool's own name in the error. Only `serve` consumes it, though every command reports having
read it, because the note says what the file supplied rather than what the command went on to use.

**It carries only tier-1 config, deliberately.** Naming conventions,
interface profiles, seeded parameters, design intent and review checklists belong to a project
instead. See [Projects and designs](../../architecture/projects-and-designs/).

<details>
<summary>Why analysis config cannot live here</summary>

Those five decide *what a design is checked against*, so they belong where they are scoped to the
designs that declared them. Picture a machine-wide conventions file applied to every design opened
with the CLI. That was a bug, and per-design config fixed it. Unknown keys are rejected, so a
`conventions:` key here is an error rather than a silent global analysis tier.

</details>

## Global flags

| flag | what it does |
|---|---|
| `--symbol-path <dir>` | directory to search for symbol files (`.sym` for xschem/gEDA, `.kicad_sym` for KiCad) so schematics that name rather than embed their symbols resolve to pin-level nets and faithful artwork. Repeatable, searched recursively, and the schematic's own directory is always searched. Defaults to `AGNI_SYMBOL_PATH` (colon-separated) when the flag is absent. The container image supplies its bundled libraries to every subcommand this way. |
| `--model-path <dir>` | KiCad 3D model library folder, the one holding `<Library>.3dshapes/`. It stands for `${KICAD9_3DMODEL_DIR}` and its older spellings in a footprint's model path, so a KiCad board reads each part's height from its STEP model. Repeatable, tried in order. Defaults to `AGNI_MODEL_PATH` (colon-separated), then to KiCad's own `KICAD<n>_3DMODEL_DIR`. A model it cannot find leaves its part at a typical height, and the board's `unread_models` says which. |
| `--model-var NAME=dir` | a path variable a footprint's 3D model names, such as Antmicro's `ANT3DMDL` in `${ANT3DMDL}/x.step`, and the folder it stands for. Repeatable. Defaults to `AGNI_MODEL_VARS` (`NAME=dir` pairs, colon-separated). A named `.step` that is not there also tries a `.gltf` or `.glb` beside it, which is read in the footprint's own frame, as Antmicro's library is written. |
| `--mount <name>=<path>` | expose a folder as a named mount (repeatable). Every command takes it, not just `serve`. An artifact is addressed as `mount://<mount>/<path>`, and with a matching `--mount` the CLI and a server produce **identical URIs for the same design**, so a review created either way records the same design and the two are directly comparable. Without it the CLI mints a mount per argument, rooted at the enclosing project when there is one, so `agni check some/board.edn` still works with no configuration. You may also pass a full `mount://...` URI in place of a path. |
| `--flatten-hierarchy` | read a hierarchical netlist as its whole schematic, walking into every block cell the top cell places. A net crossing a block's port is one net with its parent's and keeps the parent's name, a net inside a block keeps its name when it is unique and is otherwise named by the block's path (`/A1/MID`), and a part inside a block placed more than once carries the path in its ref-des (`B2/R1`). Parts sharing a designator are sections of one component wherever they sit. A flat netlist reads the same either way, and only EDIF has blocks to walk today. Over `--remote` it travels in the snapshot (`Snapshot.flatten_hierarchy`). A design can declare it once with `flatten_hierarchy: true` in its `design.yaml`, which a design pushed, added or linked to a server keeps, and the viewer's hierarchy note offers **Read every block**, which adds `?flatten=1` to the page. |
| `--as-named` | read exactly the file named, even when its `design.yaml` declares it a companion view of a different entry. Without it, analysing a declared companion (a schematic export, a board) reads the design's entry instead, because a companion is a view of the design rather than a second source of it. Reach for this when reading a view as a netlist is the point, such as checking that two views of one design still agree. |
| `--version` | print the build version and exit. |

**A command asked for `--format json` writes a failed request as JSON too.** Where its request to
the engine fails (a query that does not parse, a design that cannot be read), it writes the error as
the server's API sends it, to stdout or to `-o`'s file, and still exits non-zero with the text error
on stderr. A query that does not parse carries where it stopped:

```
{"code":"invalid_argument","message":"invalid argument: query: variable ?r ?n: ...","details":[{"type":"agni.v1.webapi.TextPosition","value":"CA4QARgP","debug":{"offset":14,"line":1,"column":15}}]}
```

A mistake in the command's own flags is text on stderr alone, since no request was made. A query set
writes its answers before exiting non-zero, and writes no error document after them.

## Commands for operating agni

Three commands come from shared packages, so their help is brief.

- `agni version` prints the version, the commit, the Go toolchain and the platform. `agni --version`
  prints the first line alone. A results document records the same string as its producer, so an
  archived report names the build behind it. A build from a source clone reports the commit, with
  `+dirty` when the tree had uncommitted changes.
- `agni healthcheck` asks a running server's `/healthz` and exits 0 only on a 200. The container
  image's `HEALTHCHECK` runs it, so the image needs no `curl`. It probes `localhost:8080` by
  default, since `serve`'s `:8080` binds every interface and is no address to dial.
- `agni telemetry tap` relays a server's OpenTelemetry tap, which `agni serve --telemetry` serves,
  into an OTLP/HTTP collector on this machine, such as the stack `make lgtm` starts.

`validate` reports which files in a folder of exports agni can read. The datasheet service is a
separate binary, `agnids`, built from the `datasheet/` module. It derives datasheets
(`agnids derive`), publishes a workbench draft
([`agnids publish`](../datasheets/#publishing-a-workbench-draft)), and merges a pin-mux table into
a published spec ([`agnids merge-mux`](../datasheets/#merging-a-pin-mux-table)).

## Which formats are read

The reader is picked by file extension (case-insensitive): EDIF netlists (`.edn`/`.edf`/`.edif`) and
geometry (`.eds`), KiCad (`.kicad_sch`/`.kicad_pcb`/`.kicad_pro`), IPC-2581 (`.xml`/`.cvg`), Telesis
netlists (`.tel`, netlist only, no geometry), and `.sch` (xschem / gEDA / legacy KiCad, sniffed by
header). An `.xml` file is read by its root element. `<IPC-2581>` is IPC-2581, `<ODX>` is ODB++X, and
any other root is refused with its name.

An ODB++ job is a directory rather than a file, so it is named by its folder, or by an archive of
it, and agni enters it through the folder's `matrix/matrix` file (`agni check board-odb/`,
`agni check board-odb.tgz`, `agni check board-odb.7z`). Any archive reads as the folder it was made
from, whatever design it holds, so `agni stats project.zip` reads the one design the zip holds, and
names each one when it holds several. It reads as a netlist and as a board, as IPC-2581 does, so
`agni diff schematic.edn board-odb/` checks a layout against the schematic it was drawn from. ODB++
allows no spaces in a name, so a net the schematic calls `/USB Hub/VBUS` arrives as `/USB_Hub/VBUS`
and the diff reports it renamed. Members a producer compressed (`features.Z`, `.gz`) are read as
well.

ODB++X (ODX) is the same data written as one XML file, which Allegro's "ODB++ XML" export writes
(`agni check board.xml`). It reads as a job does, into the same netlist and board. A pin is named by
its number, as the file's netlist names it. Only metric ODX files are read so far, and an imperial one
is refused with its units named.

A Cadence Allegro board (`.brd`) reads as a netlist and as a board, as an ODB++ job does, so
`agni check board.brd` needs no export from Allegro. Boards saved by Allegro 16.6 and 17.2 are read so
far; a board from another release is refused with the release named, and an Eagle board, which shares the
extension, is refused as Eagle. The reader keeps the copper, pads, vias, zone outlines, outline and
silkscreen. It does not yet read the board's constraint sets, so `track-width` and `copper-clearance`
judge an Allegro board against their fixed floors.

An Altium Designer board (`.PcbDoc`) reads the same way, so `agni check board.PcbDoc` needs no export
from Altium. Only the binary form is read, which is what Altium saves by default. The netlist uses the
designators drawn on the board, which differ from the schematic's on a multi-channel design, and
leaves out mounting holes and {{ explainable "fiducial" "fiducials" }}, as Altium's own ODB++ export does. Each part keeps its
schematic parameters, its part number and description among them, which an ODB++ export drops, so a
check of the `.PcbDoc` can recognise parts a check of the export cannot. Assembly variants live in
the project file and are not read.

An OrCAD Capture design (`.DSN`) reads as a netlist, so `agni check design.DSN` needs no export from
Capture. A block that keeps its pages in a `.DSN` of its own is opened by the path the design records
for it, relative to the design, so the block files stay where the design expects them. The read is
always flattened. Each part takes the designator Capture annotated across the hierarchy, and the board
carries the same one. A block whose file is missing is named in a note, and the design reads
without it. A pin flagged not connected reads on no net. Only Capture's modern format is read, and a
design in the legacy format is refused with its version named. SPECCTRA router files share the
extension and are plain text, so agni refuses one as SPECCTRA. Each page draws as a sheet, each
block's under the page that places it, so `agni render design.DSN --sheet 1` draws the first block.

A schematic that references external symbols resolves them by one of three routes, in the order they
are searched: its own `sym-lib-table` for a KiCad project, the `symbols` libraries its design and project
descriptors name, and any `--symbol-path` directory. A design
that belongs to a project needs no flag, and the flag remains for a library the
project does not know about.
