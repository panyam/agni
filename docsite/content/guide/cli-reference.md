---
title: "CLI reference"
description: "The commonly used commands and flags, with a pointer to per-command help."
---

This page lists the commands and flags you are most likely to use. `agni <command> --help` always
prints the authoritative, up-to-date detail. The reader for a file is chosen by
its extension, so you pass the design file directly and never name a format.

Where a `<file>` is expected you may also name a **design folder**, one holding a `design.yaml`
that declares which file is the design's entry. Agni then reads that entry. The descriptor also
lists companion views, and Agni reads those too, so a {{ explainable "netlist" }}'s connectivity
rules and a board's copper rules run from one argument. See
[Projects and designs](../../architecture/projects-and-designs/).

The commands fall into four groups by what each one takes as its argument.

{{ includeFile "figures/agni-command-map.svg" }}

## Commands

### `stats <file>`

Print component, section, and net counts for one design. Run it first to confirm the tool
read your design the way you expect before trusting anything downstream.

The counts cover what the read extracted. On a hierarchical EDIF netlist that is the top cell
alone unless you pass `--flatten-hierarchy`, and `stats` then adds a line saying how much it left
out. Every command that reads the design prints the same fact to stderr, naming the largest cells:

```text
note: board.edn is hierarchical and only its top cell was read. 7 sub-cells holding 74 instances were not extracted (B: 40, E: 12, G: 9, D: 7, A: 3, 2 more). Counts and checks cover the top cell alone. Pass --flatten-hierarchy to read every block.
...
not extracted:       7 sub-cells holding 74 instances (counts above are the top cell only)
```

| flag | what it does |
|---|---|
| `--format <fmt>` | `text` (the counts above, the default) or `json`, the `GetDesign` rpc's `GetSummaryResponse` |
| `--mask <paths>` | with `json`, which fields to carry, over `GetSummaryResponse`: `design` is the design's whole IR, `design.nets` or `design.components.mpn` parts of it (a path through a list applies to every element), `*` everything. Unset is the summary alone. Repeatable or comma-separated; an unknown path is an error |
| `--net <name>` | with a mask selecting `design`, keep only this net in `design.nets` (repeatable) |
| `--ref <ref_des>` | with a mask selecting `design`, keep only this component in `design.components` (repeatable) |

Every analysis reads the IR. By then the project's configuration has applied and the ingestion
passes have run, which promote part numbers and stamp classes. A script prototyping its own analysis
can read the IR here rather than parse the netlist again. A mask entirely under `design` reads the
netlist and skips the drawing.

{{ agniRun "content/guide/runs/stats-ir.yaml" }}

### `stackup <design>`

Print a board's layer stack, top to bottom, as the board file states it. Each row gives the
layer's kind, thickness, material, dielectric type, εr and loss tangent. A thickness the file does
not give reads `unknown`, and the other values are left blank. The last line gives the board
thickness the file states and what the layers sum to. When the two differ by more than 10%, the
line says so. KiCad, ODB++ and IPC-2581 boards carry a stack.

```bash
agni stackup examples/cross-probe-project/boards/jetson-cut
```

```text
LAYER         KIND        THICKNESS  MATERIAL  TYPE     ER    TAN D
F.SilkS       silk        unknown
F.Mask        mask        0.01 mm
F.Cu          copper      0.035 mm
dielectric 1  dielectric  0.12 mm    PR2116    prepreg  4.1   0.02
In1.Cu        copper      0.018 mm
...
B.Cu          copper      0.035 mm

The file states a board thickness of 1.711 mm. The layers sum to 1.711 mm.
```

A stackup table saved beside the board as `<board file>.stackup.csv` fills the values the file
leaves out. Each supplied value prints with a `*`, and a line under the table names the file.
[Seeing the board's layer stack](../board-stack/#fill-in-what-the-file-leaves-out) says how to write
one. `--format csv` writes the stack as that table, with its gaps empty.

| flag | what it does |
|---|---|
| `--format <fmt>` | `text` (the table above, the default), `json`, the board geometry's `Stackup` message, or `csv`, the stack as a stackup table to fill in |


### `board <design>`

Write a board's geometry, the `BoardGeometry` message `GetBoardGeometry` serves. The text form counts
what the board holds. `--format json` writes the whole message as JSON, and `--format binary -o
board.pb` writes it as protobuf bytes. [Drawing a board from agni](../../build/board-geometry/) says
what it means.

```bash
agni board examples/cross-probe-project/boards/jetson-cut
```

```text
layers            37
parts             19
nets with copper  15
tracks            397
vias              202
zones             0
units             1 nm per unit
```

### `check <file>`

Run the rule catalog and report findings. See
[Checks and reports](../checks-and-reports/).

| flag | what it does |
|---|---|
| `--rule <name>` | run only this rule (repeatable) |
| `--tag <key>=<value>` | run only rules with this tag, e.g. `--tag category=power` (repeatable) |
| `--subject <kind>:<ref>` | answer for this net, component, pin or part number alone, spelled `net:SDA0`, `component:U7`, `pin:U7.3` or `part:RC0603FR-0710KL` (repeatable). A rule about the whole design answers under any `--subject`, and `design:NAME` asks it alone. Each rule reports exactly what a full run reports about it, and a component covers its own pins, so `--verdicts --subject net:SDA0` lists every rule's conclusion about that net with its evidence. Some rules take a symbol file, a drawn bus or a wire end as their subject. Those have no answer for one net or part, so they are not run and the output lists them as skipped. `text`, `json` and `csv` only, since a report or `--results-out` reads as the whole design's run |
| `--format <fmt>` | `text` (default), `markdown`, `json`, `csv`, `report`, or `html`. `csv` emits one row per finding with a stable header, for a spreadsheet-driven review. `html` is the verdict report as a self-contained page and turns `--verdicts` on by itself |
| `--verdicts` | report the CONSIDERED SET instead of the violations. Each rule looks at a set of subjects, and this reports its conclusion about each one, with the evidence for a pass. The verdicts are a separate table, so plain `--format csv` is unchanged. Honours `--format text/csv/json/html`, and with `json` it prints the whole CheckDesign response, findings and verdicts both, as a server returns it. Only rules that state a considered set contribute. A rule absent from the output declines to say, and is not reporting that it considered nothing |
| `--order-by <cols>` | order the csv rows by these columns, comma-separated, a leading `-` for descending: `--order-by=rule,-subject`. A column sorts by its type, so a net or part column puts R2 before R10. csv only. The `Tabulate` rpc applies the same order, so the csv and a workbook built from the same answer agree |
| `--query-sets` | with `--format html`, answer every query set the design's project keeps and add each as a Queries section after the rules, so one file carries the checks and the queries (agni issue 1190). Any other format is refused |
| `--table <name>` | with `--verdicts --format csv`, write one of the run's tables instead of the verdicts. The `Tabulate` rpc returns the same tables for the run: `pin_map` (a design's IO map one row per declared pin, beside the netlist and the datasheet), `verdicts_by_rule` and `skipped`. A name with no table in the run is refused, and the error lists the tables the run has |
| `--server <where>` | where this run's links should point. Empty, the default, mints none, so a pipeline gets no links. `self` starts a viewer on a free port, serves THIS run's mount table, and blocks until Ctrl-C, so a link cannot disagree with what was read and a mount minted for the run is linkable like any other. `self:PORT` does the same on that port and fails if it is taken. A URL names a server someone else runs, and the CLI asks that server whether it serves the same mounts from the same roots |
| `--remote <url>` | send this command's request to a running `agni serve` instead of reading the design here, and if the server already holds the design, it answers from what it kept (a repeated `check` on the Jetson board takes 0.18 s against 1.39 s run locally). The output is byte for byte what the local command prints. The request carries the design's files, but only the ones the server does not already hold, so the server needs no copy of them and no mount over the path (agni issue 1061). If the design's files cannot be listed here, the command fails before anything is sent. Some flags configure the engine in this process rather than travel with the request. Those (`--params`, `--profile-path`) are refused, since the server answers with what it was started with. `--timing` is refused too, because it would time this process rather than the server. `--server` still builds its links from this machine's mount table. An argument `designs/<id>` that names no path here names a design the server keeps, and the server reads its own copy, so nothing is sent (agni issue 1695) |
| `-o, --out <file>` | write the `--format` output to this file, `-` for stdout (the default), so a report needs no shell redirect and composes with a pipe. Distinct from `--results-out`. This flag writes what you would have redirected, and `--results-out` writes a check-result DOCUMENT, which `agni results` re-renders. The written-file note goes to stderr |
| `--fail-on <sev>` | exit non-zero when a finding sits at or above `error` / `warning` / `info`. This is the **severity** axis. For the coverage axis, see `review --fail-on-outcome` and `--min-answered` below |
| `--conventions <file>` | compose a naming-convention config into the run (see [Naming conventions](../naming-conventions/)) |
| `--profile-path <dir>` | compose a directory of YAML interface-profile declarations into the catalog, namespaced `profile-overlay/` (see [Interface profiles](../interface-profiles/)) |
| `--params <dir>` | load a datasheet parameter set, enabling datasheet-backed rules (see [Datasheets](../datasheets/)) |
| `--board-path <file>` | attach a board that is NOT a declared companion of the design, so board-tier rules resolve instead of finding no copper |
| `--timing` | print where the run's time went to stderr: each stage (resolving the project, reading each tier, building the model, the rules, locating), which cache tier answered each read, and the slowest rules, so the answer on stdout is unchanged. A served request reports the same breakdown when asked (see [Where a request's time goes](../running-the-server/#where-a-requests-time-goes)) |
| `--timing-memory` | `--timing`, plus the process's memory as each stage ended (Sys and the heap) and what each rule allocated, to find which stage raised the peak |

### `review <file>...`

Run a review checklist over one or more designs and report one outcome per item. Where `check` asks
"what is wrong with this board", `review` answers "which of our questions did we actually answer".
Its outcome vocabulary distinguishes a check that passed from one that never ran.

| flag | what it does |
|---|---|
| `--checklist <name-or-file>` | which checklist to run. A value ending in `.yaml` or `.yml` is a review manifest file read from outside the project, and `-` reads one from stdin. A manifest file may name `items_dir:`, a folder of item files under its own folder, and a folder written as a path, such as `checklist/` or `./checklist`, reads as a checklist titled with the folder's name; any other value names a checklist declared under `checklists:` in the design's `project.yaml`. Optional when the design belongs to a project that declares one, since the project's first checklist is its default |
| `--conventions <file>` | a naming-convention config, whose rules join the catalog and whose lexicon reaches the design read |
| `--profile-path <dir>` | interface-profile declarations added to the catalog. Each design is checked for a profile matcher too broad for it, with a warning on stderr that names the design when there are several. A checklist `requirement:` that names neither a requirement the profile declares nor a registered type fails the run |
| `--params <dir>` | a datasheet parameter set, enabling datasheet-backed items |
| `--intent-path <file>` | a design-intent declaration sent with the run, so intent-bound items resolve instead of reading `needs-design-intent`. It replaces the design's own `intent:` for this run rather than adding to it |
| `--board-path <file>` | a board-geometry file attached to a netlist design, so board-tier items resolve instead of `n/a` |
| `--coverage` | a per-area rollup of how many items each area decided, instead of the per-item report. Renders as markdown only, so it refuses an explicit `--format`; the `--format html` page carries the same rollup in its header |
| `--external <file>` | another tool's report, as the document `agni import-results -o` wrote. An item with an `external:` binding reads its answer from it: `fail` on a matching violation, `covered-externally` on none, and `not-automated` when the tool's settings ignore the check. Repeatable, one design only |
| `--ratified-floor <n>` | datasheet-confidence floor below which a fail reports as `provisional` (default 0.9) |
| `--fail-on-outcome <list>` | exit non-zero when any item sits at one of these outcomes, e.g. `fail` or `fail,provisional`. Off by default |
| `--min-answered <n>` | exit non-zero when fewer than `n` items produced an answer. Off by default |
| `--format <fmt>` | `markdown` (default), `json`, `csv`, or `html`. `csv` writes one row per checklist item (area, id, title, outcome, note, findings, unmet) for one design, as the `Tabulate` rpc projects it. `html` is the checklist as a self-contained page: areas and items in the manifest's order, every finding per item rather than the markdown cell's first three, and one link per finding when `--server` is given. One design at a time, since a page's title, hash and links all name one design. `json` is protojson of the `CreateReview` rpc's `Review`, with every finding per item and a `summary`, and the `--fail-on-outcome` and `--min-answered` gates read their counts from that summary; several designs give a `ListReviewsResponse` with one `Review` each. A CLI run is stored nowhere, so its `name` is empty |
| `--order-by <cols>` | order the csv rows by these columns, comma-separated, a leading `-` for descending: `--order-by=outcome,id`. csv only |
| `--server <where>` | where this run's links should point. Empty, the default, mints none, so a pipeline gets no links. `self` starts a viewer on a free port, serves THIS run's mount table, and blocks until Ctrl-C, so a link cannot disagree with what was read and a mount minted for the run is linkable like any other. `self:PORT` does the same on that port and fails if it is taken. A URL names a server someone else runs, and the CLI asks that server whether it serves the same mounts from the same roots |
| `--remote <url>` | send this command's request to a running `agni serve` instead of reading the design here, and if the server already holds the design, it answers from what it kept (a repeated `check` on the Jetson board takes 0.18 s against 1.39 s run locally). The output is byte for byte what the local command prints. The request carries the design's files, but only the ones the server does not already hold, so the server needs no copy of them and no mount over the path (agni issue 1061). If the design's files cannot be listed here, the command fails before anything is sent. Some flags configure the engine in this process rather than travel with the request. Those (`--params`, `--profile-path`) are refused, since the server answers with what it was started with. `--timing` is refused too, because it would time this process rather than the server. `--server` still builds its links from this machine's mount table. An argument `designs/<id>` that names no path here names a design the server keeps, and the server reads its own copy, so nothing is sent (agni issue 1695) |
| `--results-out <file>` | also write the run as a self-contained check-result document |
| `-o, --out <file>` | write the `--format` output to this file, `-` for stdout (the default), so a report needs no shell redirect and composes with a pipe. Distinct from `--results-out`. This flag writes what you would have redirected, and `--results-out` writes a check-result DOCUMENT, which `agni results` re-renders. The written-file note goes to stderr |
| `--render <dir>` | also write an annotated schematic SVG per design, each finding highlighted in place |
| `--companion <file>` | a geometry file to draw `--render` images on, joined to netlist findings by net name |
| `--timing` | print where the run's time went to stderr: each stage (resolving the project, reading each tier, building the model, the rules, locating), which cache tier answered each read, and the slowest rules, so the answer on stdout is unchanged. A served request reports the same breakdown when asked (see [Where a request's time goes](../running-the-server/#where-a-requests-time-goes)) |
| `--timing-memory` | `--timing`, plus the process's memory as each stage ended (Sys and the heap) and what each rule allocated, to find which stage raised the peak |

#### Gating a pipeline on a review

`check --fail-on` and the two flags above gate on different axes.
`--fail-on` pivots on finding **severity**, which states how bad an answer was.
`--fail-on-outcome` and `--min-answered` pivot on item **outcome**, which states whether the question
was answered at all. A checklist can stop answering four of its items with its failure count unchanged
at zero, and no severity predicate can see that.

`--min-answered` counts the items that produced an answer: `pass`, `fail`, `provisional`, and
`computed-n/a`. The report also shows a covered count, and `--min-answered` is deliberately stricter
than that.

<details>
<summary>Why answered is stricter than covered</summary>

Covered subtracts only `not-automated`, which moves when a rule leaves the catalog. It does not move
when a rule is present and its inputs are gone. Suppose the corpus behind a datasheet-backed item
moves. The item then reads `not-applicable`, which still counts as covered but does not count as
answered. That gap is the regression worth gating on.

</details>

A `provisional` does not trip `--fail-on-outcome fail`. It is a failure based on mock or
below-floor datasheet data, so gating on it by default fails a pipeline on data quality rather than on
design quality. Name it explicitly when you want it: `--fail-on-outcome fail,provisional`.

With several designs the gate reads every one of them, and the first design to violate it stops the
run. Exit codes:

| code | meaning |
|---|---|
| `0` | the run completed and no gate tripped |
| `2` | a gate tripped |
| `1` | the run itself failed: an unreadable design, an invalid manifest, an unknown outcome name |

`check --fail-on` uses the same codes, so one CI script can treat every gate in this CLI alike, reading
`2` as problems in the design and `1` as the tool failing to do its job.

### Machine configuration in `agni.yaml`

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

### `checklists <design>`

List the review checklists declared by a design's project, in the order the project writes them,
with the checklists it inherits through `extends` first. `agni review` runs the first one when no
`--checklist` is named, and the viewer's picker offers the same list. A design in no project, and a
project that declares none, each say so, since the fix differs.

| flag | what it does |
|---|---|
| `--format <fmt>` | `text` (one checklist per line, the default marked) or `json` (the `ListChecklists` rpc's `ListChecklistsResponse`, each checklist carrying its manifest) |

### `propose <folder|archive>`

Group the files under a folder, or inside an archive (`.zip`, `.tar`, `.7z`, or a tar compressed with
gzip, bzip2, xz or zstd), into the designs they make, and print the
`design.yaml` that would declare each, then each unread file and why no design reads it. The viewer
shows the same proposal when files are dropped on it, from the same code, so the two agree. A folder
already holding a `design.yaml` is reported as declared rather than guessed over.

The rules, briefly. A netlist claims the `.eds`, `.kicad_sch` and `.kicad_pcb` of its own name as its
companions, and netlists sharing a first word (`board.edn`, `board-rev-b.edn`) are one design's
revisions, never merged. A `.kicad_pro` makes a KiCad design with its child sheets and the board of
its name. So does a `.kicad_sch` when no other sheet names it as a child. A `.kicad_pcb` that matches
nothing is
left unread with that reason. Write a printed proposal into the folder as its `design.yaml` to
declare it.

| flag | what it does |
|---|---|
| `--format <fmt>` | `text` (each `design.yaml`, then what is not read) or `json` (the `ProposeDesignsResponse` the `ProposeDesigns` rpc returns) |

### `designs`

Create, list and change the designs an `agni serve --store --uploads` keeps (agni issue 1696). Every
subcommand needs `--remote <url>`. A design on a server holds artifacts, each one source of the
design: a schematic with its sheets, a netlist, a board, or files no reader opens, such as a BOM. The
server reads each artifact to find its type, and reads the design from its netlist, else its
schematic, else its board.

| subcommand | what it does |
|---|---|
| `create <id> [--title] [--series <series>]` | make a design with no artifacts, as the next revision of the series; with no `--series` it gets a series of its own (agni issue 2429) |
| `list [--series <series>] [--project <project>] [--archived]` | list the designs the server holds, stored and mounted, each as `series/<id>@<n>` after its predecessor; `--archived` lists archived ones too |
| `get <design>` | print a design and its artifacts; a design is `designs/<id>`, its id, or `series/<id>@<n>` |
| `artifacts <id>` | list a design's artifacts, each with its type, entry, file count and a short content digest, and a linked one's source and version |
| `replace <id> <artifact> <file-or-folder>` | create an artifact, or replace all its files in place; a folder sends every file under it by its relative path |
| `rm <design> [<artifact>] [--force]` | delete a design, or one artifact; a design another names as predecessor or related is refused, and `--force` unlinks them first (agni issue 2431) |
| `archive <design>`, `unarchive <design>` | hide a design from listings, keeping it and every link to it, or bring it back |
| `freeze <design> [--rule-set <id>]... [--report <id>] [--pin-rule-sets]` | mark a revision as shipped: run a report under the project's rule sets and each `--rule-set`, or keep `--report`, as its ship report, and pin the library versions it read; a frozen revision takes no artifact write. `--pin-rule-sets` keeps the rule set versions too (agni issue 2434) |
| `since-shipped <design>` | check a frozen revision under its ship report's rule sets as they are now, and print the summary, each changed rule set, and each new and resolved finding with the rule set that brought it |
| `push <folder> [--series <series>] [--project <project>] [--id] [--title] [--predecessor <design>] [--yes] [--append \| --new-series]` | save the folder as the next revision of its series (agni issue 2432): `--series`, else the one its `design.yaml` names, else a new one titled after the design, which push writes into `design.yaml` as `series: series/<id>` after asking or with `--yes`. A folder with no `design.yaml` needs `--series` or `--new-series`. It prints the revision it appends, appends nothing for a folder the latest revision matches, and asks before appending a folder that looks like another board. The server finds the design as `propose` does and puts each source as an artifact named for its type (`ImportDesignFiles`). It then waits on the write's operation until the design is prepared, and prints its parts (agni issue 2318). When its `design.yaml` extends a `project.yaml`, push first keeps that project as a library the design reads under and a rule set its new series' project checks under (agni issue 2451); `--no-project` skips both |
| `add <mount>/<path> [--yes] [--only <folder\|id\|entry>[=<id>]] [--series <series>] [--no-symbol-copy]` | propose the boards in a mounted folder and keep the ones named as stored designs (`AddDesigns`, agni issues 1736, 1756); each copies the symbol folders its design.yaml names, reads under its project's library, and goes in the project that checks under its rule set (agni issue 2451) |
| `link <id> <artifact> <mount>[/<path>][@<ref>]` | point an artifact at a file or folder in a mount and read its files (`LinkArtifact`, agni issue 1723); a design's entry takes the files a reader opens from it, a folder takes every file under it, a branch or no ref is followed, and a tag or commit is pinned |
| `unlink <id> <artifact>` | keep a linked artifact's files as uploaded ones, so `replace` can replace them |
| `sync <id> [<artifact>...] [--dry-run]` | move the followed artifacts to their sources' newest versions in one write, downloading only the files the server lacks; `--dry-run` writes nothing |

### `operations`

List and wait on the work an `agni serve` does on its designs, such as preparing a write, each an
`operations/{operation}` (agni issue 2318). Every subcommand needs `--remote <url>`.

| subcommand | what it does |
|---|---|
| `list [--design <id>] [--state queued\|running\|done\|failed] [--format json]` | list the server's operations, newest first, each with its design, state, the kinds of parts it has made and its error; `--format json` prints the `ListOperationsResponse` |
| `wait <operation>` | wait until an operation is done or failed, saying how far it has got, and exit 1 if it failed |

### `connections`

The sign-ins an `agni serve --store` reads private repos, buckets and SharePoint folders through (agni issues 1724, 1729, 1730). Each names where
its secret is, `env:NAME` or `file:/abs/path`, never the secret.

| Subcommand | What it does |
|---|---|
| `ls` | list the connections, each with its kind, where its secret is, and its status |
| `add <id> --github-token <ref>` | keep a token connection |
| `add <id> --github-app <app-id> --installation <id> --key <ref>` | keep a GitHub App installation |
| `add <id> --aws [--access-key-id <id> --key <ref>] [--role-arn <arn>] [--region <r>]` | keep an AWS connection for `s3://` mounts; with no key, the server's default chain |
| `add <id> --gcp [--key <ref>]` | keep a Google Cloud connection for `gs://` mounts; with no key, Application Default Credentials |
| `add <id> --entra-tenant <t> --entra-client <app-id> --entra-auth <how> [--key <ref>] [--cert <ref>]` | keep an Entra connection for `msgraph://` mounts, signing in with a secret, a certificate, a managed identity or workload identity |
| `rm <id>` | remove a connection no mount reads through |

`agni mounts add <name> <source> --connection <id>` mounts a private repo through one.

### `token`

The tokens an `agni serve --auth tokens` accepts (agni issue 1627). Each command works on the
server's `--store` directly, on the server's machine.

| Subcommand | What it does |
|---|---|
| `create <name>` | make a token for a person or a tool, and print it once |
| `ls` | list the tokens, newest first, with who each is for and whether it was revoked |
| `revoke <id>` | revoke a token; the server stops accepting it within a minute |

A command with `--remote` sends the token in `AGNI_TOKEN`.

### `projects`

Create projects on an `agni serve --store` and move series into them. Every subcommand needs
`--remote <url>`, and takes a project by its name, its id or its title (agni issue 2432). A project
holds series, and each series names its project (agni issue 2441).

| subcommand | what it does |
|---|---|
| `create [<id>] [--title]` | make a project with no series; the server assigns its id when none is given |
| `add <project> <design>...` | move the series of each design into the project, each design as `<id>`, `designs/<id>` or `series/<id>@<n>`, and print the series |
| `rulesets <project> [<rule set>...]` | set the rule sets a check of the project's designs applies first, in order, each as `<id>` or `rulesets/<id>`; naming none clears them (agni issue 2451) |
| `get <project>` | print a project's series and default rule sets |

### `libraries` and `rulesets`

Keep the libraries and the rule sets an `agni serve --store` holds (agni issue 2451). A library,
`libraries/<id>`, says how to read a design: its symbols, part libraries, BOM mapping and naming
lexicon. A design names the libraries it reads under. A rule set, `rulesets/<id>`, says what to check
a design for: its rules, query sets, profiles, params, checklists and naming rules. A project names
its default rule sets, and `check`, `review` and `reports create` take more with `--rule-set <id>`.
Both commands take the same subcommands, and every one needs `--remote <url>`.

| subcommand | what it does |
|---|---|
| `push <project.yaml or its folder> [--id] [--title]` | keep the part of a `project.yaml` this kind holds, with every file that part names; a `project.yaml` that extends another, or declares `intent:`, is refused |
| `link <id> <mount>[/<path>][@<ref>] [--title]` | read one from a project folder in a mount, following a branch or pinned at a tag or commit (agni issue 1801) |
| `unlink <id>` | keep a linked one as it is, and stop following its source |
| `sync <id>` | move a linked one to its branch's current commit |
| `list`, `get <id>`, `rm <id>` | list them, print one with its sections, or delete one |

### `series`

Keep series on an `agni serve` started with `--store` (agni issue 2432). A series, `series/<id>`, is
one board's revisions in order and belongs to one project. Every subcommand needs `--remote <url>`.
A series or a project is named by its name, its id or its title, and a title two of them hold is
refused, naming both.

| subcommand | what it does |
|---|---|
| `create [--title] [--project <project>] [--id]` | make a series in the project, or in the project global |
| `list [--project <project>] [--archived]` | list the series: name, title, project and latest revision |
| `get <series>` | print a series and its revisions, archived ones included |
| `rename <series> <title>` | change its title; its name and every link to it stay |
| `archive <series>`, `unarchive <series>` | hide a series, which then takes no new revision, or bring it back |
| `rm <series> [--force]` | delete a series that holds no designs; `--force` archives one that does, and its designs |

### `site <outdir>`

Write the browser-only demo as plain files for a static host: a landing page listing the seeded
example boards, the viewer at each seeded design and at the drop page, the built viewer and wasm
engine, and each seed's files with a listing of them. Every page runs the engine in the visitor's
browser, so no agni server is involved. `make demo-site` runs it over the tutorial and the samples
corpus. Run `make ui wasm` first, since the command copies the built assets.

| flag | what it does |
|---|---|
| `--base <path>` | the path the site is served under, such as `/agni/demo/`; every asset and link goes through it |
| `--seed <name>=<folder>` | an example board (repeatable); the folder becomes mount `<name>`, and its `LICENSE` line is shown beside it |
| `--web-dir <dir>` | the viewer's own templates and built `static/` |

### `start <design-file> [dir]`

Scaffold a review project around an existing design file, so the commands above can stop taking
flags. `dir` defaults to the current directory.

```
agni start boards/gateway.edn ./gateway-review
```

```
gateway-review/
├── project.yaml            the project's id, a conventions stub, and a review checklist seeded from the shipped catalog
└── designs/gateway/
    ├── design.yaml         names the entry and its companion views
    ├── gateway.edn         copied
    └── gateway.kicad_pcb   copied, declared as a companion
```

After it, `agni check gateway-review/designs/gateway` and `agni review …` resolve the whole
configuration from the descriptors.

| flag | what it does |
|---|---|
| `--name <id>` | the project's declared id; defaults to the target directory's name, lowercased with anything outside `[a-z0-9._-]` replaced by `-` |
| `--title <text>` | the human-readable label; defaults to the id |

**The design is copied, and the project owns its copy.** Editing the original afterwards does not
reach the project. The command prints what it copied and from where, and the generated `design.yaml`
records the origin in a comment.

**Companions are detected by a narrow rule.** A sibling is declared a companion only when it shares
the design's stem *and* carries schematic geometry or a board. That excludes a later revision
(`gateway-rev-b.edn`, a different stem and a legitimate analysis source of its own) and a second
netlist encoding (`gateway.edf`, same stem but no view to contribute). Check the generated
`design.yaml` and edit it, because membership cannot be inferred reliably and is declared per file
instead.

**Nothing is overwritten.** An existing file stops the command and is named, and every planned write
is checked before any write happens, so a refusal leaves nothing half-created. Pointing at a folder
that already holds a `project.yaml` **adds** the design to that project rather than nesting a second
one.

### `intake <file>`

Extract a sanitized summary of a design: counts, class census, rail voltages, anomalies, and the
parts list. It structurally cannot carry a net name or a
connection, so it is safe to hand to someone who should not see the design itself.

Each anomaly is a kind and a count, with the parts it touches where there are any.
`ref_des_collision`, `pin_net_conflict` and `unmodeled_bus` come from the read.
`duplicate_net_name` counts the nets whose name another net also states, as `check`'s
`duplicate-net-name` reports them. A viewer keys a net by its name, so on such a design a find or a
click lights both nets as one.

| flag | what it does |
|---|---|
| `--params <dir>` | a parameter set, which populates the MPN and datasheet-gap columns. A design inside a project reads the `params/` declared by its project and needs no flag; this names a corpus for a design that belongs to none |
| `--parts <view>` | `types` (BOM by distinct part type, default) or `full` (per-component AVL) |
| `--format <fmt>` | `md` (default) or `json` |

### `trial <design>`

Walk a design through what a reviewer does with it (read, run every rule, score the project's
checklists, answer its query sets, trace a signal through a resistor, save the check report) and
report how each step went. The report holds counts, timings and the names of shipped rules, and
no net name, reference designator, part number, design name or path, because its type has no field
for one. A rule a project wrote is counted without its name. It prints a link that opens the report
as a GitHub issue to read before submitting. The compose bundle runs it as its `trial` service; see
[Trying agni on your own boards](../trying-agni/). On a hierarchical netlist pass
`--flatten-hierarchy`, or the report counts the top cell alone and says how many blocks it did not
read. A flattened report says so on its design line. When a design declares an IO map, the report
also counts its pin map, per check and per reason a declared function went unchecked. It keeps no
row's pin, net or function (agni issue 1196).

| flag | what it does |
|---|---|
| `--format <fmt>` | `md` (default) or `json` |
| `-o, --out <file>` | write the report to a file rather than stdout |
| `--profile` | also measure what serving the design costs a server: the server `agni serve` runs opens it on a loopback port as the viewer does, and the report gains each step's time, answer bytes and memory, and the design's file sizes, pins and board counts. [Sizing a server](../sizing-a-server/) turns the report into a pod size |
| `--viewers <n>` | with `--profile`, how many viewers open the design at once, first on the warm server and then on a fresh one (default 5; 0 measures one viewer alone) |
| `--parts` | with `--profile`, run the server as `agni serve` does, with the board's and the sheets' parts on disk and the packed board and the drawing dropped. On by default. `--parts=false` profiles the kept path, so a profile with each compares the two (agni issues 2237 and 2240). `--board-parts` is its old name |
| `--warm-seeds` | with `--profile`, run the server as `agni serve --warm-seeds` does; false builds no browser-engine seed for a viewer, as the Helm chart's pods run, and skips that step (default true) |

### `params <mpn>`

Print one part's whole datasheet record: its source documents, every parameter with its limit kind,
bounds, test conditions and citation, the pins the datasheet declares, and any constraints between
them.

This is the record behind a query answer. The datalog relations carry what a query can bind
(`param.max`, `param.range`, `param.typ`, `param.pin`). This record also holds what a query cannot
reach: the conditions under which a value is valid, the pin bindings, the full provenance and the
verification state.

It needs no design, because a spec library is not a design. Name a corpus with `--params`, or name a
design with `--design` so the design's project supplies its `params/`.

When someone has verified a parameter, the record reports whether that verification still holds.
When the corpus has moved to a later revision of the document, the row reads `stale` and names BOTH
revisions: the one that was checked, and the one held now. Those two revisions tell you what to
re-confirm. A pair of content hashes would not.

| flag | what it does |
|---|---|
| `--params <dir>` | the datasheet corpus to read. When `--design` names a design in a project with its own `params/`, the project's spec answers for each part it seeds and this for the rest |
| `--design <path>` | a design whose project supplies the corpus, for a part seeded in a project rather than a loose directory |
| `--format <fmt>` | `text` (default) or `json`. `json` emits the `PartSpec` itself, so a script binds to the same message the viewer carries |

```
agni params LM1117 --params seed/
agni params LM1117 --design boards/gateway/gateway.kicad_sch
agni params LM1117 --params seed/ --format json
```

### `params serve <corpus>`

Serve every `PartSpec` in a corpus over `PartSpecService`, for `agni serve --params-url`. The corpus
is a folder, as a path or a `file://` URL, or a bucket prefix, `s3://<bucket>/<prefix>`,
`gs://<bucket>/<prefix>` or `azblob://<account>/<container>/<prefix>`, which the datasheet workbench
writes (agni issue 2481). A bucket signs in with the server's own credentials, as `serve`'s
`--uploads` does. The corpus loads all or nothing, as `--params` does. One with a `corpus.index.json`
answers at the index's generation and reloads its specs when the generation moves. One without
answers at generation 1. It has no sign-in, and it answers `/healthz` while its corpus answers. It
serves the corpus's listing too, as `DatasheetListingService`, and a part with no spec that the
listing names resolves as waiting for a person, naming the row's `source_url` (agni issue 2516).

| flag | what it does |
|---|---|
| `--addr <addr>` | the address to listen on, `127.0.0.1:8090` by default |
| `--s3-endpoint <url>` | the S3 API an `s3://` corpus reads, for an S3-compatible store |
| `--gcs-endpoint <url>` | the Cloud Storage API a `gs://` corpus reads |
| `--azblob-endpoint <url>` | the Blob service an `azblob://` corpus reads, with `{account}` |

```
agni params serve examples/properties-project/params
agni params serve s3://datasheets/corpus --addr :8090
agni serve --params-url http://127.0.0.1:8090
```

### `params listing <index.yaml>`

Print a corpus listing file's rows as JSON, `{"datasheets": [...]}`, the rows the workbench's
`PutListing` takes (agni issue 2516). The file is the corpus tooling's `index.yaml`, one row per
document. A row with no `pdf`, or two rows with one `pdf`, is an error, as `PutListing` refuses them.

```
agni params listing team/corpus/index.yaml
```

### `results <file>`

Render a check-result document written earlier by `check --results-out` or `review --results-out`.
The document is self-contained, so this works with the design deleted.

| flag | what it does |
|---|---|
| `--format <fmt>` | the same output formats the live run offers. A review document's `json` is the same `Review` the live run emits, unnamed |
| `--compare <file>` | compare against another results document and print the three-way entity split, plus a verdict join when both carry verdicts, instead of a report |
| `--renames <file>` | with `--compare`, the output of `agni diff <theirs> <ours> --format json`. Each net it reports renamed is joined across the rename, and a near-match rename is left out |

### `import-results <report.json>`

Read another tool's check report (a `kicad-cli` DRC or ERC JSON report) as a check-result document,
so it can be rendered and compared against a run of this engine with `results --compare`.

### `query <file> <query>`

Search the design as data with an ad-hoc datalog query. Each answer prints with its provenance. See
[Querying your design](../querying/).

| flag | what it does |
|---|---|
| `--params <dir>` | a parameter set, to query datasheet facts (`param.max(...)`) |
| `--conventions <file>` | apply a naming convention's LEXICON to the read, so `net.rail`/`net.feedback`/`pin.type` answer under your project's vocabulary (see [Naming conventions](../naming-conventions/)). The rules half is unused here, since a query runs no rules |
| `--board-path <file>` | attach a separate board export so the `board.*` relations have facts; without it they are empty |
| `--format <fmt>` | `text` (default aligned table), `csv` (spreadsheet-safe, header row, table only), `json` (protojson of the `RunQuery` rpc's `RunQueryResponse`, so a script and a client parse one shape; it carries the column kinds, and echoes the query and the design so an answer names its own question), `markdown` or `html` (a view, with the question above its answer). See [Taking a view out of the tool](../querying/#taking-a-view-out-of-the-tool) |
| `--set <file or name>` | answer a query set instead of one query. A set is named queries sharing a `preamble` of rules, all answered over ONE read of the design (see [Ask many questions at once](../querying/#ask-many-questions-at-once-query-sets)). Takes the design alone, no query argument; `-` reads the set from stdin, a value ending `.yaml` or `.yml` is a file, and any other value names a set kept in the design's project under `queries/`. `json` is the `RunQueriesResponse`, `markdown`/`html`/`text` one document with a section per query, and `csv` is refused. Every answer is written, then the command exits non-zero if any query could not be answered |
| `--remote <url>` | send this command's request to a running `agni serve` instead of reading the design here, and if the server already holds the design, it answers from what it kept (a repeated `check` on the Jetson board takes 0.18 s against 1.39 s run locally). The output is byte for byte what the local command prints. The request carries the design's files, but only the ones the server does not already hold, so the server needs no copy of them and no mount over the path (agni issue 1061). If the design's files cannot be listed here, the command fails before anything is sent. Some flags configure the engine in this process rather than travel with the request. Those (`--params`, `--profile-path`) are refused, since the server answers with what it was started with. `--timing` is refused too, because it would time this process rather than the server. `--server` still builds its links from this machine's mount table. An argument `designs/<id>` that names no path here names a design the server keeps, and the server reads its own copy, so nothing is sent (agni issue 1695) |
| `--order-by <cols>` | order the csv rows by these columns, comma-separated, a leading `-` for descending: `--order-by=rule,-subject`. A column sorts by its type, so a net or part column puts R2 before R10. csv only. The `Tabulate` rpc applies the same order, so the csv and a workbook built from the same answer agree |
| `--title <name>` | name the view (or replace a set's title), used as the heading in `--format markdown` and `html` |
| `--lib <dir>` | a directory of derived-relation modules laid out as a project's `lib/` (`<module.path>.dl`, optional `docs/<member.path>.md`), sent with the query beside any library in the design's project (see [Adding a library member](../../build/library-member/#sending-a-library-with-a-request)). Repeatable. Also read by `--relations`, so the catalog lists the modules' members |
| `--bind <name>=<value>` | bind a query variable to a value, repeatable: `--bind ref=U1` asks with `?ref` bound to U1, exactly as if `"U1"` were written in its place. A value is read as the type declared for its position, so a count or a voltage takes `3` or `"3"` alike and refuses `abc`; where nothing types the variable, a value that parses as a number binds a number and a quoted one (`--bind 'n="3"'`) binds text. Naming a variable twice binds it to both values, and the query answers for each (`--bind n=I2C_SDA --bind n=I2C_SCL`). Binding a variable the query never uses is an error. Refused with `--set`, whose queries carry their own `bind:` (see [Querying](../querying/#ask-the-same-question-about-different-things-bindings)) |
| `--limit <n>` | answer only the first `n` rows, and say how many the limit left out (`total` in `--format json`). Where the query writes its own `limit`, the smaller applies. Refused with `--set`, whose queries write their own (see [Sort and page an answer](../querying/#sort-and-page-an-answer-order-by-limit)) |
| `--witnesses` | print how each row was derived: under each row, the fact or rule behind every clause of the query, a library member's rule with its body facts filled in, and a `not` that held as `not ... (absent)`. `text` and `html` put the tree under its row, `markdown` after the table, and `json` in each row's `witnesses`; `csv` refuses it. Off by default, and a query without it costs what it always did (see [Querying](../querying/#see-how-a-row-was-derived-witnesses)) |
| `--omit-locations` | leave out where each answer entity is drawn (its `sheetIds` and `reason` in `--format json`'s `entities`) and skip loading the drawing, for a script that draws nothing |
| `--budget <work>` | stop a query once it has done this much work and report it as over budget rather than answer late. 0, the default, sets none. `--format json` reports as `work` how much work an answer cost, so choose a budget from that number (see [Running the server](../running-the-server/#a-work-budget-for-served-queries)) |
| `--server <url>\|self` | print a link that asks the query again in the viewer's query panel, with its `--bind` values and `--title`, or for a project set's query, by the set's name and the query's (see [Querying](../querying/#taking-a-view-out-of-the-tool)). `self` serves the design from this process until Ctrl-C. Refused with `--speclib`, `--relations` and `--examples`, which read no design |
| `-o, --out <file>` | write the `--format` output to this file, `-` for stdout (the default). A view is a thing to hand to someone, so it wants a filename rather than a redirect. The written-file note goes to stderr |
| `--timing` | print where the run's time went to stderr: each stage (resolving the project, reading each tier, building the model, the rules, locating), which cache tier answered each read, and the slowest rules, so the answer on stdout is unchanged. A served request reports the same breakdown when asked (see [Where a request's time goes](../running-the-server/#where-a-requests-time-goes)) |
| `--timing-memory` | `--timing`, plus the process's memory as each stage ended (Sys and the heap) and what each rule allocated, to find which stage raised the peak |
| `--explain` | print each query's evaluation plan to stderr: the order each rule body ran its literals in, the work and rows each produced, and how each relation was read and which index answered it. The tool for a query that is slower than it should be (see [Where a request's time goes](../running-the-server/#where-a-requests-time-goes)) |
| `--why-not` | when the query answers no rows, print why to stderr: the first clause no binding got past, the bindings that reached it, and the same for each rule behind it, the query's own or a library member's, three deep. A query that answers rows prints nothing more. Refused with `--remote` (see [Querying](../querying/#see-why-an-answer-is-empty-why-not)) |

### `trace <file>`

Follow a signal from one pin to another and print what it goes through. See
[Following a signal](../querying/#following-a-signal-across-the-parts-in-the-way).

The walk crosses series pass elements (resistors, inductors, ferrites, fuses), because those split a
net without breaking the path. A capacitor is a DC block and is never crossed. A route may END on a
rail or a plane but never passes through one, so a trace onto a supply reports the supply and stops
there.

Both endpoints are pins, named `<ref-des>.<pin>`, where the pin is its package designator (`U2.1`) or
its functional name from the part type (`U2.MDIO`). An IO map accepts the same two spellings (agni
issue 1193). If several pins carry a name (`U2.GND`), it is refused, and the error lists their
designators. So is a name that matches a pin only after dropping tokens, since a route from a guessed
pin is about the wrong node. If an endpoint names nothing in the design, the command fails and exits
non-zero. A pin spelled wrong in a declaration is a different answer from two pins that are not
connected.

| flag | what it does |
|---|---|
| `--from <ref.pin>` | the pin to start at, e.g. `U7.3` or `U7.SDA` |
| `--to <ref.pin>` | the pin to end at |
| `--hops <n>` | how many series crossings to search through (default 6). Unlike the protection radii this is a search budget rather than an electrical claim, and every answer states the value it used, so a no-route can be re-asked wider |
| `--format <fmt>` | `text` (default), or `json`, which emits the `TraceDesign` rpc's `Trace` message in protojson, so a script reading the CLI and a client reading the API parse one shape |
| `--server <where>` | where this run's links should point. Empty, the default, mints none, so a pipeline gets no links. `self` starts a viewer on a free port, serves THIS run's mount table, and blocks until Ctrl-C, so a link cannot disagree with what was read and a mount minted for the run is linkable like any other. `self:PORT` does the same on that port and fails if it is taken. A URL names a server someone else runs, and the CLI asks that server whether it serves the same mounts from the same roots |
| `--remote <url>` | send this command's request to a running `agni serve` instead of reading the design here, and if the server already holds the design, it answers from what it kept (a repeated `check` on the Jetson board takes 0.18 s against 1.39 s run locally). The output is byte for byte what the local command prints. The request carries the design's files, but only the ones the server does not already hold, so the server needs no copy of them and no mount over the path (agni issue 1061). If the design's files cannot be listed here, the command fails before anything is sent. Some flags configure the engine in this process rather than travel with the request. Those (`--params`, `--profile-path`) are refused, since the server answers with what it was started with. `--timing` is refused too, because it would time this process rather than the server. `--server` still builds its links from this machine's mount table. An argument `designs/<id>` that names no path here names a design the server keeps, and the server reads its own copy, so nothing is sent (agni issue 1695) |
| `-o, --out <file>` | write the `--format` output to this file, `-` for stdout (the default), so a report needs no shell redirect and composes with a pipe. Distinct from `--results-out`. This flag writes what you would have redirected, and `--results-out` writes a check-result DOCUMENT, which `agni results` re-renders. The written-file note goes to stderr |
| `--render <file.svg>` | also draw the answer: the route's nets and the parts crossed, on the design's own schematic where it has one and on an auto-layout of its netlist where it does not. The output says which, so you never take the second for the first. A no-route draws too, marking the two nets that fail to join |
| `--timing` | print where the run's time went to stderr: each stage (resolving the project, reading each tier, building the model, the rules, locating), which cache tier answered each read, and the slowest rules, so the answer on stdout is unchanged. A served request reports the same breakdown when asked (see [Where a request's time goes](../running-the-server/#where-a-requests-time-goes)) |
| `--timing-memory` | `--timing`, plus the process's memory as each stage ended (Sys and the heap) and what each rule allocated, to find which stage raised the peak |

### `walk <file>`

Walk outwards from a part or one pin, hop by hop, and print the nets reached, the part each was
entered through, and the parts the walk did not cross, with the reason. Hop 1 is the start's own
nets. `--kind` picks which parts a hop crosses. `series` crosses what `trace` crosses, `small-parts`
crosses any part with up to four connected pins and stops at ICs, connectors and rails, and `all`
crosses every part with a cap per hop. See
[Walking outwards from a part](../../architecture/net-solving/#walking-outwards-from-a-part). A start
that names nothing in the design fails and exits non-zero.

`--goal` asks a goal question from a net the walk reached, and prints its routes after the walk.
`pin` routes to the pin `--to` names, `pull-up` finds every pull-up resistor that takes the net to a
rail, and `rail` routes to the nearest rail. Each route runs from the start along the walk to `--at`,
then on to the goal. A goal with no route within its radius is an answer and exits 0. A goal that
names nothing, such as a net the walk never reached, exits non-zero. See
[Goal questions from a walk](../../architecture/net-solving/#goal-questions-from-a-walk).

| flag | what it does |
|---|---|
| `--from <ref>` or `<ref.pin>` | the part (`R1`) or pin (`U7.3`) to start from |
| `--kind <kind>` | `series` (default), `small-parts` or `all` |
| `--hops <n>` | how many hops to walk, hop 1 being the start's own nets (default 2) |
| `--through <refs>` | parts to cross whatever `--kind` says, such as `--through U7` |
| `--goal <goal>` | ask a goal question from the walk, `pin`, `pull-up` or `rail` |
| `--at <net>` | with `--goal`, the reached net to ask from. The default is a pin start's own net, or a part start's first own net that is not a rail |
| `--to <ref.pin>` | with `--goal pin`, the pin to route to, such as `--to J4.2` |
| `--goal-hops <n>` | with `--goal pin` or `rail`, the crossings to search from `--at` (default 6) |
| `--format <fmt>` | `text` (default), `json`, which emits the `WalkDesign` rpc's `Walk` message in protojson, or `csv`, which writes one of the `walk`, `walk_boundary` and `walk_goal` tables that `Tabulate` projects |
| `--table <name>` | with `--format csv`, `walk` (default), `walk_boundary`, or `walk_goal`, one row per net of each goal route, and one row with the outcome and reason when there is no route |
| `--order-by <cols>` | with `--format csv`, sort by these columns, `-` before one to reverse it |
| `--remote <url>` | send the request to a running `agni serve`, as on `trace` |
| `-o, --out <file>` | write the `--format` output to this file |
| `--timing` | print where the run's time went to stderr, as on `trace` |

### `lengths <file>`

Measure each net `--net` names along its copper, from pad centre to pad centre, with its vias, its
length on each layer and a delay estimate from the board's stack (agni issue 2028). A pattern
matches whole names without case, `*` any run and `?` one character. A net continues through one
series resistor, capacitor, inductor, ferrite or net tie at a time, and the chain columns add up the
nets it runs through. A chain stops at a ground, a supply, or a net a third part joins, unless that
part is classed as a test point. The barrel columns add each via's span through the board's stack,
and the length columns leave them out, as KiCad's length tuner does (agni issue 2061). The Tables
panel's **Lengths** source shows the same table, as [Cross-probing](../cross-probing/#measure-a-nets-length)
describes, and `board.length` and `board.via_count` answer the same numbers in a query.

```bash
agni lengths examples/cross-probe-project/boards/jetson-cut --net '*UART3_DEBUG*'
```

```text
NET                            LENGTH     VIAS  BARREL    THROUGH  CHAIN LENGTH  CHAIN VIAS  CHAIN BARREL  SKEW  DELAY     LAYERS
/USB Debug, PD/UART3_DEBUG.RX  33.776 mm  2     3.312 mm  R124     35.203 mm     3           4.968 mm            236.5 ps  F.Cu 0.556 mm, In2.Cu 20.672 mm, In7.Cu 12.549 mm
/USB Debug, PD/UART3_DEBUG.TX  34.734 mm  2     3.312 mm  R123     38.963 mm     3           4.968 mm            258.3 ps  F.Cu 1.253 mm, In2.Cu 21.341 mm, In7.Cu 12.140 mm
```

Each via's barrel runs from the middle of its from-layer's copper to the middle of its to-layer's
copper. Here each through via spans 1.656 mm. A barrel reads `unknown` when the stack lacks a
thickness in a via's span, and the csv cell is then empty.

A pattern that names no net is listed after the table. A run that measures no net, or a design with
no board, exits non-zero.

| flag | what it does |
|---|---|
| `--net <pattern>` | a net name or pattern to measure; repeat it for more |
| `--ref <net>` | the net each row's skew is measured against, compared without case when no name matches exactly |
| `--pair` | also measure each named net's differential-pair partner, from a declared pair or the `_P`/`_N` style suffixes, and list a net that has none |
| `--format <fmt>` | `text` (default), `json`, the `MeasureNetLengths` rpc's response in protojson, or `csv`, the `lengths` table that `Tabulate` projects |
| `--order-by <cols>` | with `--format csv`, sort by these columns, a leading `-` for descending |
| `-o <file>` | write to a file rather than stdout |
| `--remote <url>` | ask a running server rather than reading locally |

### `pinmap <file>`

Draft a pin map for one device from the netlist (agni issue 1238). It lists every pin of `--device`
with the net it sits on, and walks from each signal pin through series parts, as `trace` does, to the
pins of other ICs and connectors it reaches. A pin reaching exactly one gets it as the row's far end,
and one reaching several lists them in a comment. A pin on ground or a supply rail is not walked,
since every part reaches it. The output is an intent file with an `io_map`. `check --intent-path`
reads it, and the run then lays the map out a pin at a time (see
[Reading the map one pin at a time](../design-intent/#reading-the-map-one-pin-at-a-time)).

The draft agrees with the netlist it was read from, so a check against it passes by construction.
Review each row against the datasheet or the interface before relying on it, then check later
revisions against the reviewed map.

| flag | what it does |
|---|---|
| `--device <ref>` | the part whose pins to map (required) |
| `--pin <pin>` | map only this pin, by designator or functional name; repeat it for several |
| `--hops <n>` | how many series parts a far-end walk may cross (default 6), as for `trace` |
| `-o, --out <file>` | write the draft to this file, `-` for stdout (the default) |

### `lexicon <design>`

Show the naming vocabulary a design is read with (agni issue 1266). Every pattern, exclusion, ref-des
prefix and part-number family is listed under its vocabulary (`net.rail`, `pin.supply`, `class.tvs`)
with where it came from: `built-in`, or the convention that won, from the server's `--conventions`,
the project, the design's own `design.yaml`, or the request. When a convention switches a built-in
off with `replace: true`, the built-in is still listed, marked `replaced`.

`--net <name>` explains one net instead. It prints the net's roles, each with its source and reason,
then every net-name pattern that matches its name, with where that pattern came from. A matching
`exclude` is listed too, because an `exclude` kept the name out of a vocabulary. When no net carries
a name exactly, the name is looked up by its hierarchy leaf, so `SCL` finds `/SCL` when only one net
ends that way.

`--try <conventions.yaml>` reads the design again with that file in place of the convention it uses,
rules and lexicon both, runs the checks under both reads, and lists the nets whose roles change and
the findings that appear or disappear. A file stating no `lexicon:` reads names with the built-ins
alone. Each role is written with its evidence, as `rail (convention)`, so a rail backed by a
datasheet as well does not change when its name pattern goes.

| flag | what it does |
|---|---|
| `--net <name>` | explain this net's roles |
| `--try <file>` | compare a candidate conventions file against the one in use |
| `--format text\|json\|yaml` | `json` is the wire message; `yaml` writes the effective lexicon as a conventions file, every list stated whole with `replace: true`, so a project carrying it reads the design exactly as this run did |
| `--remote <url>` | ask a running `agni serve` |
| `-o, --out <file>` | write to this file, `-` for stdout (the default) |

### `explain <design>`

Say what one net, pin or part is claimed to be, and by which source (agni issue 2420). Picture
`PMIC_IO_1V8` on a board whose LDO was swapped for a 3.0 V part. Its name and its intent still say
1.8 V. `agni explain <design> --net PMIC_IO_1V8` lists each claim on one line: the key, the value
(with a datasheet's range), the source (`name`, `declared` or `datasheet`), the producer, the layer
that made it, and whether it counts. A claim an override beat says so, and so does a claim in an
unresolved overlap. Below the claims, `agreement` compares the claims of different kinds about each
key. Here it says "volts disagrees: the design declares 1.8 V (intent:io_rail), and the datasheet
says 2.94 to 3.06 V", the same comparison `volts-agreement` makes.

`--claims <filter>` lists every claim in the design instead, one per line, filtered by an AIP-160
expression over the fields `subject_kind`, `subject`, `pin`, `key`, `value`, `num`, `source`,
`producer`, `layer`, `counts`, `overridden`, `conflicting` and `disagrees`. A bare name tests one of
the last four, so `key = "volts" AND disagrees` lists every volts claim on an entity whose volts
claims disagree. Quote a value holding `:` or `*`, as in `producer = "intent:*"`. `agni lexicon
--net` stays, for a net's roles and the patterns its name matches.

| flag | what it does |
|---|---|
| `--net <name>` | explain this net, by its name or a hierarchy leaf only one net carries |
| `--pin <ref.pin>` | explain this pin, by designator or datasheet name, as `U3.VOUT` or `U3.5` |
| `--component <ref>` | explain this part |
| `--claims <filter>` | list every claim the filter selects; `""` lists them all |
| `--format text\|json\|csv` | `json` is the wire message; `csv` writes the `--claims` table |
| `--remote <url>` | ask a running `agni serve` |
| `-o, --out <file>` | write to this file, `-` for stdout (the default) |

### `tabulate <request.json|->`

Project an answer into tables. Every csv and workbook of that answer holds the same tables. The
input is a `TabulateRequest` as protojson. It holds an analysis command's `--format json` output (a
check run, a query, a query set, a diff, a review) and optionally `order_by` and `column_types`. The
output is the `Tabulate` rpc's `TabulateResponse`. It reads no design, and it exists so a client on
the CLI transport gets the engine's rows rather than deriving its own (agni issue 862).

| flag | what it does |
|---|---|
| `--format json` | the only format, the `TabulateResponse` |

### `diff <old> <new>`

Structural diff between two revisions, over the IR. See
[Comparing revisions](../comparing-revisions/).

With one argument, `diff <design>` compares the design's schematic with its board instead. It prints
how many parts, pins and nets the two share, then the lists of what did not match. A design with no
board reads `Not compared`. `--format json` is the `DiffDesignsResponse`, with the counts in `views`.
`--format csv`, `--rename-approx`, `--include-equal` and `--order-by` apply to two revisions only.
[Cross-probing](../cross-probing/#check-that-the-schematic-and-the-board-agree) has the matching
rules (agni issue 1590).

```
agni diff examples/cross-probe-project/boards/jetson-cut
```

| flag | what it does |
|---|---|
| `--format <fmt>` | `text` (default human summary), `json`, or `csv` (one row per change, with a `change_class` column naming which kind it is) |
| `--rename-approx` | also pair a net renamed AND changed slightly with its old self, as `renamed-approx` with the evidence (see [Comparing revisions](../comparing-revisions/)) |
| `--include-equal` | also report the nets that did not change: kind `equal` in `json`, `net-equal` rows in `csv`, and a count in `text`. Off by default, since most diffs are about what changed |
| `--order-by <cols>` | order the csv rows by these columns, comma-separated, a leading `-` for descending: `--order-by=change_class,subject`. csv only. The `Tabulate` rpc applies the same order |
| `--remote <url>` | ask a running `agni serve` for the diff, with `--format json` or `csv`. Each side is a path here, whose files go with the request, or `designs/<id>`, a design the server keeps (agni issue 1695) |
| `--server <where>` | print a `look at it:` link to stderr that opens `<old>` in the viewer with Compare started against `<new>` (`?against=<mount>/<path>`), in every format, so stdout holds only the diff. Takes the same values as `check --server`, and a link is printed only when both revisions can be linked there (agni issue 1126) |

### `render <file>`

Draw a design's schematic or board view.

| flag | what it does |
|---|---|
| `--layout <name>` | `faithful` (default, the design's own geometry) or an auto-layout (`force`, `grid`, `layered`, `orthogonal`, `stress`) computed from the netlist |
| `--format <fmt>` | `svg` (default) or `pack` (for the WebGL viewer) |
| `--conventions <file>` | read the design under a naming convention not yet in its project, as `check` does. `stats` and `diff` take it too, and `diff` reads both sides under it |
| `-o <file>` | output path |

### `open <design>`

Serve one design and print the URL that shows it, so a board can be looked at from the directory it
lives in. Binds loopback on a free port and serves only that design (and its project, where it has
one). It also prints a ready-made `agni check … --server …` line, which carries `--mount` because a
mount is minted per process and a second `agni` would not know this one.

`agni check <design> --server self` is the same idea from the other end and needs no second command:
one process reads the design and serves it, so the links resolve without anything being declared.
`open` remains the way to look at a board without running anything over it.

| flag | what it does |
|---|---|
| `--addr <addr>` | listen address; empty picks a free port on loopback |
| `--web-dir <dir>` | the viewer's own assets, as for `serve` |

### `serve`

Host the browser viewer and the web API on one port. Build the web bundle first.

| flag | what it does |
|---|---|
| `--addr <addr>` | listen address (default `:8080`). Port 0 takes a free port and the banner names the one it got, for a script starting a server of its own |
| `--web-dir <dir>` | the viewer's OWN assets, not designs (default `web`; then `web_dir` in the nearest `agni.yaml`, then `AGNI_WEB_DIR`) |
| `--mount <name>=<path>` | expose a design folder in the file browser (repeatable) |
| `--mount-root <dir>` | expose every subdirectory of this one as a mount named after it, so folders can be bind-mounted in without a `--mount` each; an explicit `--mount` of the same name wins, and a missing root yields no mounts rather than an error |
| `--engine <server\|wasm>` | which engine the viewer analyses a design on: `server` (the default) or `wasm`, which runs it in the visitor's browser over the design's files and needs `make wasm`; a page's `?engine=` overrides it (see [Analysing in the visitor's browser](../running-the-server/#analysing-in-the-visitors-browser)) |
| `--wasm-max-bytes <n>` | on the `wasm` engine, the size limit, in bytes of a design's files, for analysing it in the browser (default 128 MB); a bigger one goes to the server engine and the page says so. A page's `?wasm-max-bytes=` overrides it |
| `--theme <name>` | render palette: `default` or `dark` |
| `--conventions <file>` | a naming-convention config (YAML) used as this server's default: its rules join the catalog every rule-running surface uses, and its lexicon becomes the default naming vocabulary. A request carrying its own convention replaces this one for that request (see [Naming conventions](../naming-conventions/)) |
| `--params <dir>` | a directory of published PartSpecs. Every design is checked against them unless its project has its own `params/` |
| `--params-url <url>` | read published PartSpecs from a datasheet service instead, such as `agnids serve --corpus` (see [Datasheets](../datasheets/#serving-a-shared-corpus)); not with `--params` |
| `--profile-path <dir>` | compose interface profiles into the catalog every rule-running surface uses, the check panel included (see [Interface profiles](../interface-profiles/)) |
| `--datasheets-url <url>` | where the datasheets workbench is served, such as `http://host:8090` for a running `agnids serve`; the landing page links its Datasheets card there, and hides it when this is empty |
| `--store <url>` | where the server keeps its records, as a folder `file:///srv/agni/meta`, a sqlite file `sqlite:///srv/agni/agni.db`, a postgres database `postgres://agni@db/agni` (password from `PGPASSWORD`) or Datastore `datastore://my-project?namespace=agni`: stored designs and their manifests, projects, snapshot definitions and review runs, and no file bytes. Without it snapshots live in memory, review runs are not kept and no design can be created (see [Running the server](../running-the-server/#the-store-and-the-uploads)) |
| `--uploads <url>` | where the server keeps uploaded designs' files, as `file:///srv/agni/files`, created if absent, or a bucket, `s3://<bucket>/<prefix>` or `gs://<bucket>/<prefix>` (agni issue 1730): each file once, by hash, served as the mount `uploads`. Needs `--store` |
| `--cache-uploads-dir <dir>` | the local folder in front of a bucket `--uploads`, holding copies and every view; a folder named for the bucket under the user's cache folder when empty (agni issue 1730) |
| `--cache-uploads-max-bytes <n>` | the most bytes `--cache-uploads-dir`'s copies may hold. Past it the hourly sweep drops the copies read longest ago, then the views of designs no one read for an hour; each refills from the bucket when read. -1, the default, is half the space the cache can use at start, and 0 bounds nothing (agni issue 2305) |
| `--msgraph-client-state <ref>` | where the secret Microsoft Graph echoes in each change notification is; with it the server takes notifications at `/hooks/msgraph` and renews each SharePoint mount's subscription (agni issue 1729). Needs `--store` and `--uploads` |
| `--s3-endpoint <url>`, `--gcs-endpoint <url>`, `--graph-api <url>` | the S3, Cloud Storage or Microsoft Graph API the bucket and SharePoint mounts read, for an S3-compatible store such as MinIO or a national cloud; empty is each service's own (agni issues 1729, 1730) |
| `--mount-max-bytes <n>`, `--mount-max-files <n>` | the most a `github://`, `s3://`, `gs://` or `msgraph://` mount may download in one read, LFS objects at their own size (default 256 MB and 100,000 files). A GitHub commit past it is mounted lazily, so this caps one folder read from it (see [Running the server](../running-the-server/), agni issue 1877) |
| `--query-budget <work>` | the most work any one query may do, over the query, check and review rpcs alike; a request may ask for less and never more. 0, the default, enforces none (see [A work budget for served queries](../running-the-server/#a-work-budget-for-served-queries)) |
| `--query-budget-warn <work>` | log every served query that costs more than this, with the query and a suggested budget (default 10,000,000; 0 logs none) |
| `--cache-design-entries <n>` | how many reads the server keeps between requests when no byte budget applies (a parse, a derived design, each sheet's drawing, a board, each packed board layer or a built model, each counting once), each checked against its files on every use (default 75, about three large boards; 0 keeps none; see [Kept reads](../running-the-server/#kept-reads)) |
| `--cache-design-bytes <n>` | how many bytes the kept reads may hold, by estimate; past it the least recently used go first, and a read that cannot fit is refused with `resource_exhausted`, and a check's board parts may hold half of it (default half of `GOMEMLIMIT` or the container's memory limit, no bound when neither is set; 0 bounds nothing; see [Kept reads](../running-the-server/#kept-reads)) |
| `--cache-design-board-share <f>` | the part of `--cache-design-bytes` the board parts one check, query or review holds may take, above 0 and at most 1 (default 0.5). A run that would hold more answers `resource_exhausted` (see [Reading a design's parts](../../architecture/reading-parts/#the-run-scope), agni issue 2302) |
| `--cache-design-sheets-share <f>` | the part of `--cache-design-bytes` the schematic sheet parts one request holds may take, above 0 and at most 1 (default 0.25). A request holds one sheet at a time, and each share is checked on its own (agni issue 2334) |
| `--azblob-endpoint <url>` | the Blob service an `azblob://` mount or `--uploads` reads, with `{account}` for the storage account; empty is Azure's public cloud (see [Azure Blob Storage](../running-the-server/#azure-blob-storage)) |
| `--azure-event-secret <ref>` | where the secret an Event Grid subscription's endpoint carries as `?key=` is, as `env:NAME` or `file:/abs/path`; with it the server takes blob events at `/hooks/azure` |
| `--azure-client-id <id>` | the client id of the managed identity the server signs in to Azure as; it sets `AZURE_CLIENT_ID`, and a different value already there stops the server. A `serve.yaml`'s `azure: {identity: {client_id: ...}}` sets it (see [Running on Azure](../deploying/#running-on-azure), agni issue 2267) |
| `--check` | reach what the server would at start and exit without listening: ping a `postgres://` `--store`, write and read a probe blob in a bucket `--uploads` and `--answers-store`, list each bootstrap mount's Blob Storage container, read the issuer's discovery document, and fetch the Azure identity's token. One line each, `ok`, `FAIL` with the error, or `skip`, and exit 1 if any failed; it reads no design (see [Check the setup before anyone signs in](../deploying/#check-the-setup-before-anyone-signs-in), agni issue 2269). It also prints a `WARN` line for each deprecated flag the command line or `--config` sets, with its replacement, and each key `--role serve` skips (agni issue 2376) |
| `--strict` | with `--check`, also exit 1 on a `WARN` line, so a pipeline can check a config before a rollout (agni issue 2376) |
| `--grant-write <source>=<pattern>,...` | who may publish into a mount's source through agni, as `--grant` names readers; needs `--auth tokens` (see [Publishing through agni](../running-the-server/#publishing-through-agni)) |
| `--parts` | keep a design's board layers and schematic sheets as parts on disk, beside `--answers-store` or in a temp folder, make a stored design's parts when it is written, and drop the packed board and the drawing from the cache once the parts are written. On by default. `--parts=false` keeps both in memory and answers from them, so a server with each measures the two paths in one build (see [A design as parts](../../architecture/parts/), agni issues 2237 and 2240). `--board-parts` is its old name |
| `--role ingest\|serve\|both` | which half of the server this process runs, over a `--store` and `--answers-store` another process shares (default `both`). `ingest` takes the writes, follows sources and prepares designs. `serve` answers reads from the parts ingest made, refuses writes and blob uploads with `failed_precondition`, and answers a design not yet prepared the same way rather than build it. `ingest` and `serve` need `--store`, and `--answers-store` with `--parts`; `serve` refuses `--ingest-mount`, `--poll`, `--bootstrap` and the webhook secrets as flags, and skips them with a note in `--config`, so one `serve.yaml` starts every role (agni issue 2374; see [Ingest and serve roles](../../architecture/parts/#ingest-and-serve-roles), agni issue 2331) |
| `--ingest-url <url>` | with `--role serve`, pass each write and webhook on to the ingest role at this address, such as `http://agni-ingest:80`, instead of refusing it. The body streams through. Other roles ignore it (agni issue 2372) |
| `--ready-wait <duration>` | with `--role serve`, how long `/readyz` answers 503 while stored designs aren't yet prepared for this build (default `10m`). After it, `/readyz` passes with a note giving the count left. `0` is ready at once (agni issue 2373) |
| `--prepare-wait <duration>` | how long a write that sets `wait_prepared`, as `agni designs push` and `replace` do, waits for the design's parts before it answers anyway (default 1m; 0 waits as long as the preparing takes) |
| `--compress-workers <n>` | how many brotli copies the server writes at once, of parts and of cached answers (default 1). Each worker reuses one encoder, about 14 MB for a 4 MB part, and drops it after a second with no copy to write, so the copies' memory stays under this many encoders (see [A design as parts](../../architecture/parts/#the-compression-stage), agni issue 2258) |
| `--part-copy-level <n>` | the brotli quality, 0 to 11, of each part's copy (default 5). Level 9 writes the same bytes as 5; level 11 writes about 40% less on the pour board and 16% less on Jetson, at 60 to 75 times the time and four to five times the encoder memory, so it suits a server that prepares designs in the background. The answer cache keeps its own copies at 5 on the same stage (see [A design as parts](../../architecture/parts/#the-compression-stage), agni issue 2279) |
| `--cache-parts-dir <dir>` | the local folder in front of a bucket `--answers-store`'s parts, as a path or `file://` URL. It keeps a copy of each part past a restart, so a restarted server sends them from disk; a temp folder a stop removes when empty, and refused with a `file://` `--answers-store` (agni issue 2277) |
| `--ingest-mount <mount>` | a mount whose folders become stored designs as they arrive, each artifact following its file as a linked design's does, prepared into parts before anyone opens them; repeatable. The server looks at start, on each `--poll` pass and on an Event Grid or Graph change, reads the source as it is now rather than the mount's pinned view, adds a file that landed late to the design its folder made, and leaves alone a design id the mount did not make. Needs `--store` and `--uploads` (agni issue 2268) |
| `--warm-seeds` | build a design's browser-engine seed in the background whenever a request names it (default true); false builds one only when a `wasm` page asks, which halves a large board's first-open peak on a server whose viewers use the server engine (see [Analysing in the visitor's browser](../running-the-server/#analysing-in-the-visitors-browser), agni issue 2122) |
| `--diagnostics <file>` | append JSON lines to this file at every `--diagnostics-interval`: one for the server's memory and design cache, and one for each design a request touched; every field is a number or a word from a fixed list, and `-` writes to standard output (see [Watch a running server](../sizing-a-server/#watch-a-running-server), agni issue 2123) |
| `--diagnostics-interval <duration>` | how often `--diagnostics` writes its lines (default 1m) |
| `--diagnostics-key-file <file>` | a file whose bytes key the number `--diagnostics` gives each design, which is also the routing key the server issues for it, so replicas given one key number a design alike and a router sends its requests to one of them; it also signs part tokens, so replicas accept each other's; works without `--diagnostics`; empty draws a key for this process alone (see [Several replicas](../running-the-server/#several-replicas)) |
| `--otel` | export what the `--diagnostics` lines hold as OpenTelemetry metrics, and each request as a trace, over OTLP/HTTP to where `OTEL_EXPORTER_OTLP_ENDPOINT` says (default `localhost:4318`); nothing exported names a design; works with or without `--diagnostics` (see [Send the numbers to a collector](../sizing-a-server/#send-the-numbers-to-a-collector), agni issue 2145) |
| `--telemetry <addr>` | serve an OpenTelemetry tap at `/otel/tap` on this address, on a listener of its own, which `agni telemetry tap` relays into a local collector; metrics go every `--diagnostics-interval`; nothing streamed names a design (see [Tap a server from your own machine](../sizing-a-server/#tap-a-server-from-your-own-machine), agni issue 2352) |
| `--cold-opens <n>` | how many designs the server reads at once when they are not in its kept reads; a read past that waits, and viewers of one design share its read (default 1; 0 reads any number at once; see [Kept reads](../running-the-server/#kept-reads)) |
| `--design-files-max-bytes <n>` | the most a design's files may add up to, an archive's members counted unpacked (default 256 MB); a design over it opens on the server engine and cannot be sent by `check --remote` (see [Analysing in the visitor's browser](../running-the-server/#analysing-in-the-visitors-browser)) |
| `--brand-name <name>` | what the web pages, the sign-in page and the downloaded check report call this server, in place of Agni; the binary and the CLI keep agni's name (see [Your server's own name](../running-the-server/#your-servers-own-name)) |
| `--brand-logo <url or file>` | a logo beside `--brand-name`: an `https://` URL, or an image file of up to 1 MB that the server serves at `/brand/logo` |
| `--brand-note <text>` | one line under the sign-in page's heading, such as whose server this is |
| `--upload-max-bytes <n>` | the most bytes the server keeps of the design files sent by clients (`--remote`). Past it the least recently used are dropped, and a client sends a file again when an ingest asks for it (default 1 GB; 0 takes no files) |
| `--pprof <addr>` | serve Go's runtime profiles at `/debug/pprof/` on a loopback address, such as `localhost:6060`, on a listener of its own; an address off loopback is refused (see [Where a server's memory goes](../running-the-server/#where-a-servers-memory-goes)) |
| `--slow-request <duration>` | log every request that takes longer than this, such as `2s`, naming the stage that took the most, which cache tier answered each read, the slowest rules, the routing key the request carried, and the query plan when evaluating was the slowest stage (0, the default, logs none; see [Where a request's time goes](../running-the-server/#where-a-requests-time-goes)) |
| `--mcp` | also serve the analysis over the Model Context Protocol at `/mcp` (streamable HTTP, localhost origins only), for an LLM client such as Claude Code; every answer links to this server's viewer (see [Asking through an LLM](../asking-with-an-llm/)) |
| `--mcp-auth <mode>` | how `/mcp` checks its callers: `oauth` signs each MCP client in through this server, the default with `--auth`; `none` serves it with no sign-in, the default without `--auth`, and acts as `mcp:open` on a server with `--auth`; `none` on an address other than localhost needs `--trusted-network` (see [Connecting to a shared server](../asking-with-an-llm/#connecting-to-a-shared-server)) |
| `--trusted-network <cidr>` | with `--mcp-auth none`, a network that may call `/mcp`, such as `10.0.0.0/8`; a call from elsewhere gets 403; it repeats, reads the caller's address through `--trusted-proxy`, and `0.0.0.0/0` admits every address |
| `--board-layers <side\|all>` | the layers a board opens with in the viewer when its reader has chosen none: `side`, the default, shows the side in view and fetches each other layer when it is shown; `all` shows every layer but the fab and documentation rows (see [Open the board beside the schematic](../cross-probing/#open-the-board-beside-the-schematic)) |
| `--viewer-rooms` | with `--mcp`, let an agent move the viewer tabs open on this server: each tab offers `viewer_show_sheet`, `viewer_locate_verdict` and the rest of the page's methods as tools through a relay at `/relay/`, and takes calls only once its reader turns on "Let agents drive this tab" (see [Moving a viewer tab you have open](../asking-with-an-llm/#moving-a-viewer-tab-you-have-open)) |

### `mcp`

Serve the same MCP tools as `serve --mcp` on stdin and stdout, for a client that starts the server itself. It reads the mounts as `serve` does, and takes `--params`, `--params-url`, `--profile-path`, `--conventions` and `--query-budget` as `serve` does. `--server <url>` names a running `agni serve` that mounts the same names, so each answer can link there; without it every answer says why it carries no link (see [Asking through an LLM](../asking-with-an-llm/)).

### `telemetry tap`

Relays a server's OpenTelemetry tap, which `agni serve --telemetry` serves, into an OTLP/HTTP
collector on this machine, such as the stack `make lgtm` starts (agni issues 2352, 2356). The command comes from goapplib's telemetry module. It reconnects when the
server restarts, and runs until interrupted.

| Flag | Effect |
|---|---|
| `--server <url>` | the tap's base URL, such as `http://localhost:9464` |
| `--to <url>` | the collector's base URL; each export goes to `/v1/metrics`, `/v1/traces` or `/v1/logs` under it (default `http://localhost:4318`) |

### `healthcheck`

GET `/healthz` on a running server and exit 0 only on a 200. The container image's `HEALTHCHECK`
runs it, so the image needs no `curl` or `wget`. The debian-slim runtime ships neither. Pulling one
in for a single HTTP request would add a package to every deployment, and the binary can make the
probe itself. [Running the server](../running-the-server/) covers
where it fits in a container.

| flag | what it does |
|---|---|
| `--addr <host:port>` | the server to probe (default `localhost:8080`). `serve`'s own default is `:8080`, which binds every interface and is not a dialable host, so the probe names loopback explicitly |
| `--timeout <duration>` | how long to wait for a response (default `3s`) |

A restart policy acts on the status code alone, so the probe reads no other route and does not
look at the body.

### `emit <in> [out]`

Convert any design the tool reads into IPC-2581 or an EDIF netlist (stdout if `out` is omitted).
A conversion is `A -> IR -> B` with the IR as the pivot, so the input format does not have to match
the output one.

| Flag | Meaning |
|---|---|
| `--format <fmt>` | `ipc2581` or `edif`. Omitted, the OUT file's extension decides: `.edn`, `.edf` and `.edif` write EDIF, everything else writes IPC-2581. Writing to stdout has no extension to read, so it writes IPC-2581 |

```
agni emit board.kicad_sch board.edn
```

Both writers are lossy-bounded and state their limits, so a conversion carries what the IR holds
rather than what the source file held. The EDIF writer emits the netlist tier only. A hierarchical
design writes out FLAT. Read without `--flatten-hierarchy` that is its top cell alone, since the
reader drops every sub-cell's contents before the writer sees it; read with it, the file is the
whole schematic in one cell, with each block's parts and nets under their path names. Array bus
declarations are not written. They reach the IR as a diagnostic, and the diagnostic does not record
which port declared them.

An EDIF instance needs a name, because a net anchors each of its pins with an `instanceRef` naming
one. The writer prefers the source's own id, falls back to the ref-des (with the section index
appended for a multi-gate part), and breaks a collision by suffixing, so the names are unique across
the file and stable between two exports of the same design. Neither seed is unique by itself,
because two of the readers record no instance id at all, and a KiCad symbol placed on two sheets of
one hierarchy carries the same id under two ref-des.

One connection shape has no instance to name. A KiCad power symbol or `PWR_FLAG` reaches the IR as a
connection on `#PWR01` while the component list holds only physical parts, so there is nothing in
the contents to anchor it to and minting one would invent a component the source never had. Those
are written as bare `portRef`s and read back as connections with no component, as an EDIF no-ref
connection always has. Every other connection is anchored.

The output is written for tools other than this one to read. That is a stricter target than
round-tripping through agni's own reader, and the writer did not always meet it. Three things
follow. The libraries come first and the design node last, so a reader that resolves a reference the
moment it meets one is never asked to follow a forward reference. A `portRef` names the cell's PORT
rather than the pin's physical designator. Each instance carries the mapping between them in a
`portInstance` table, EDIF's construct for it. And an identifier holds no character a reader
rejects, with anything richer moved into the quoted display half of a `(rename ...)`. Raw KiCad
UUIDs open with a digit and carry hyphens, and a third-party reader skipped all 1123 instances named
by them before the writer renamed them (agni issue 582).

Anything the file references, it also declares. Where a part type declares fewer pins than the
netlist connects, the cell's interface is completed from the connections; where no part type exists
at all, the cell is declared too, and so is the top cell the contents live in. A board file is the
case that needs all three, because copper carries footprints, pads and nets and never says what the
part is. The `cellRef`s and `portRef`s in the same file already name these cells and pins, so
declaring them invents no part. The declaration is bounded the way a netlist is. A pin on no net is
invisible, so a cell completed this way carries the pins the design uses and not the pins the part
has.

A part named `gateway:CONN4` inside a library called `gateway` is written as cell `CONN4`, since
EDIF's own library scoping already carries the qualification and a reader that treats the qualified
form as one name rejects the colon in it. The IR keeps the prefix, where it selects which symbol
file an external reference resolves from, so this is an encoding choice in the writer and not a
rename. A design taken out through EDIF and read back therefore names that part `CONN4` in library
`gateway`.

`.eds` is refused rather than treated as EDIF. It is a dual-capability format, a netlist plus the
faithful schematic geometry beside it, and there is no schematic writer yet, so emitting one from
the netlist writer alone would produce a file claiming to carry a drawing that carries none.

### `version`

Print this build's identity: the version, the commit it was built from, and the Go toolchain and
platform. `agni --version` prints just the first line.

A results document records the same string as its producer, so a report archived months ago and
the build in front of you can be compared directly. Worth capturing alongside any report
you keep.

```
agni v0.1.1
  built:    2026-08-10T14:46:21Z
  go:       go1.26.4
  platform: darwin/arm64
```

A build from a source clone reports the commit rather than a release (`b020fea02643`, suffixed
`+dirty` when the tree had uncommitted changes).

## Global flags

| flag | what it does |
|---|---|
| `--symbol-path <dir>` | directory to search for symbol files (`.sym` for xschem/gEDA, `.kicad_sym` for KiCad) so schematics that name rather than embed their symbols resolve to pin-level nets and faithful artwork. Repeatable, searched recursively, and the schematic's own directory is always searched. Defaults to `AGNI_SYMBOL_PATH` (colon-separated) when the flag is absent. The container image supplies its bundled libraries to every subcommand this way. |
| `--model-path <dir>` | KiCad 3D model library folder, the one holding `<Library>.3dshapes/`. It stands for `${KICAD9_3DMODEL_DIR}` and its older spellings in a footprint's model path, so a KiCad board reads each part's height from its STEP model. Repeatable, tried in order. Defaults to `AGNI_MODEL_PATH` (colon-separated), then to KiCad's own `KICAD<n>_3DMODEL_DIR`. A model it cannot find leaves its part at a typical height, and the board's `unread_models` says which. |
| `--model-var NAME=dir` | a path variable a footprint's 3D model names, such as Antmicro's `ANT3DMDL` in `${ANT3DMDL}/x.step`, and the folder it stands for. Repeatable. Defaults to `AGNI_MODEL_VARS` (`NAME=dir` pairs, colon-separated). A named `.step` that is not there also tries a `.gltf` or `.glb` beside it, which is read in the footprint's own frame, as Antmicro's library is written. |
| `--mount <name>=<path>` | expose a folder as a named mount (repeatable). Every command takes it, not just `serve`. An artifact is addressed as `mount://<mount>/<path>`, and with a matching `--mount` the CLI and a server produce **identical URIs for the same design**, so a review created either way records the same design and the two are directly comparable. Without it the CLI mints a mount per argument, rooted at the enclosing project when there is one, so `agni check some/board.edn` still works with no configuration. You may also pass a full `mount://...` URI in place of a path. |
| `--flatten-hierarchy` | read a hierarchical netlist as its whole schematic, walking into every block cell the top cell places. A net crossing a block's port is one net with its parent's and keeps the parent's name, a net inside a block keeps its name when it is unique and is otherwise named by the block's path (`/A1/MID`), and a part inside a block placed more than once carries the path in its ref-des (`B2/R1`). Parts sharing a designator are sections of one component wherever they sit. A flat netlist reads the same either way, and only EDIF has blocks to walk today. Over `--remote` it travels in the snapshot (`Snapshot.flatten_hierarchy`). A design can declare it once with `flatten_hierarchy: true` in its `design.yaml`, which a design pushed, added or linked to a server keeps, and the viewer's hierarchy strip offers **Read every block**, which adds `?flatten=1` to the page. |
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

## Advanced and developer commands

`agni` also has `native` (render/open with the design's own EDA tool), `validate`
(reader-health smoke over many files) and `census`. The datasheets service is a separate binary,
`agnids`, built from the `datasheet/` module. It derives datasheets (`agnids derive`), publishes a
workbench draft ([`agnids publish`](../datasheets/#publishing-a-workbench-draft)), and merges a
pin-mux table into a published spec ([`agnids merge-mux`](../datasheets/#merging-a-pin-mux-table)).
`validate` is worth knowing as a user. Point it at a folder of exports and it reports which of them
this tool can actually read. The rest sit closer to the engine and are covered in the developer docs.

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
