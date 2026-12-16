---
title: "Projects and designs"
description: "Why the engine names a design and a set of designs, and what resolves through those names."
---

Everything else in the engine addresses a **file**. Most inputs to the review layer belong to
something larger, and two symptoms show what goes wrong without a name for it.

- A design folder holds a {{ explainable "netlist" }}, a schematic export and a board, and each gives
  a different answer. One board read 565 components off its schematic view
  against the netlist's 1385, with no error. The netlist is the source and the rest are views
  ([C21](#the-netlist-is-the-source-the-rest-are-views)), but nothing on disk said so.
- Naming conventions, interface profiles, design intent, seeded parameters and review checklists
  apply to some designs and not others. With no scope above a file, `agni serve` took each as a
  process-wide flag, and one team's config reached every design it read.

## The two nouns

```
projects/gateway                      a set of designs that share configuration
├── boards/gateway                   one design: an entry, and companion views of it
└── boards/gateway-rev-b             a later version of the same board, a design of its own
```

A **project** owns the naming vocabulary, interface profiles, seeded parameters and review
checklists that its designs share. A **design** owns which file analysis reads, which files are
views of it, its design intent and the project it belongs to. A server that stores designs adds a
**library**, a **rule set** and a **report** (agni issues 1704, 2451). The sections from "Mounted is
read-only" on cover them.

{{ includeFile "figures/projects-and-designs-nouns.svg" }}

Both descriptors share one schema (agni issue 1136), and the file's name says which role it plays.

- Only a `design.yaml` names its own files (`entry`, `companions`, `bom`, `flatten_hierarchy`) and
  its `series`. Any of those in a `project.yaml` is a load error.
- Every other section is open to both, and a design's layer goes on top of its project's. A board
  under an older naming scheme carries its own `conventions:`.
- An operator declares each id. A folder rename or a move between mounts leaves the id alone.

```yaml
# project.yaml
name: gateway
title: Sample Board review project
profiles: [profiles]
datasheets: [file://./params]
lib: [lib]
queries: [queries]
conventions:
  name: gateway
  lexicon:
    net:
      rail:
        patterns: ["_[0-9]+V[0-9]$"]
checklists:
  review:
    name: Sample Board design review
    areas: [...]
  house:
    name: Gateway house checklist
    areas: [...]
```

```yaml
# boards/gateway/design.yaml
name: gateway
title: Sample Board
extends: ../../project.yaml
symbols: [symbols]
entry: gateway.edn
companions:
  - gateway.kicad_sch
  - gateway.kicad_pcb
```

`conventions` binds to the `config.NamingConvention` proto. `checklists` maps a name to a review manifest. A manifest written as
`items_dir` parses holding only its name, and the store fills its areas and adds each item file to
the descriptor's cache dependencies (agni issue 1812). A `conventions:` or `checklists:` section
holding a file name fails at its line (agni issue 828).

`profiles`, `params`, `symbols`, `lib`, `queries` and `rules` each list paths relative to the
descriptor, or `mount://` URIs, and each path is a file or a directory of them. Every `params` folder
counts, and the first folder that seeds a part number decides it (agni issue 2474).

**Nothing is found by its folder's name.** A tier is in a run because a descriptor wrote its path,
and deleting the line takes it out (agni issue 1136). A path that names nothing is a load error,
because the operator asked for that tier.

**The first checklist written is the project's default.** `agni review <design>` runs it when no
`--checklist` is given, and says which it ran. A `--checklist` value ending in `.yaml` or `.yml`, or
`-` for stdin, is a manifest from outside the project. Any other value names one of the project's
checklists, such as `--checklist house`.

## The netlist is the source; the rest are views

`entry` names the file analysis reads. `companions` name **views** of the same design, such as a
schematic export to draw it and a board to place findings on and check copper against. Each design
writes [C21](https://github.com/panyam/agni/blob/main/CONSTRAINTS.md) down for itself.

The entry decides **which components exist and how they connect**, because the authoring tool's
annotation pass assigns ref-des. It does not decide what a part *is*. A netlist carries no
do-not-populate status, approved alternate or ordered quantity, and its part numbers are rarely the
team's maintained copy. A bill of materials carries those, and joins onto the entry's components by
{{ explainable "reference-designator" }}. A BOM can enrich a component, and a disagreement with the
netlist is reported. It never adds or removes a component.

{{ includeFile "figures/design-entry-companions.svg" }}

A design names its BOM with `bom:`, and the project's `bom_mapping:` says which columns hold what
(agni issue 373, [Projects](../../guide/projects/#a-bill-of-materials)). The BOM rides on the read's
options, so every host reads it the same way. A server's kept read lists the BOM among its files and
goes stale when the BOM changes. The read declares the `bom` capability, so the four `bom-*` rules
run only on a design that carries one.

A board companion can bring its KiCad project (agni issue 1107). KiCad keeps a board's minimum
clearance, track width and net classes in the same-stem `.kicad_pro`. agni reads that project onto
the design after the configuration passes, so the copper rules check against the board's own
minimums instead of fixed floors.

- Only the first `.kicad_pcb` among the companions is read.
- An entry that already declares board rules or net classes keeps its own.
- A board named only with `--board-path` brings no project.

Companions are declared **file by file**, never inferred from the entry's folder. A later netlist in
the same folder is an analysis source of its own. An inferred rule would turn a diff of two netlists
into a diff of one against itself.

**A later version of a board is a design of its own, in its own folder** (agni issue 1692). Both
descriptors name the same `series`, and a local listing groups them by it. On a server a series is a
resource with numbered revisions ([Series and revisions](../series-and-revisions/)). A
`design.yaml` still carrying `revisions:` fails to load at that line.

```yaml
# boards/gateway-rev-b/design.yaml
name: gateway-rev-b
series: gateway
extends: ../../project.yaml
entry: gateway-rev-b.edn
companions: [gateway-rev-b.kicad_pcb]
```

A netlist declared nowhere, such as rev C, reads with no board. Its check says on stderr which board-tier rules did not run, since "no copper
was read" and "the copper is clean" otherwise look the same.

```
agni check boards/gateway                    # names the DESIGN: the entry's netlist, the companion's copper
agni check boards/gateway/gateway.kicad_pcb  # names a companion: reads the entry, and says so
agni check boards/gateway/gateway.edn        # names the ENTRY: the same design, so the same tiers
agni check boards/gateway-rev-b              # names ANOTHER design: rev B's netlist, rev B's copper
agni check boards/gateway/gateway-rev-c.edn  # names an undeclared sibling: exactly that file, no board
```

Reach for the first form. A netlist carries no copper and a board carries no reliable component
identity, so only a design gets both rule tiers.

- The third form reads the same design as the first, because the descriptor names the entry (agni
  issue 528).
- The second form reads the declared entry for any format, and always says so on stderr. A
  component count cannot tell anyone which file was read.
- The fifth form reads exactly the named file, as the file-by-file rule requires.
- `--as-named` opts out. To check that a schematic export and the netlist still describe one design,
  read **both** as netlists and diff them, as the tutorial project's `check-views` target does.

## Three tiers of configuration

Config reaching a run splits three ways. Two of the tiers both look like flags on a command line.

| Tier | What it decides | Where it lives |
|---|---|---|
| **Environment** | where bytes are, what tools exist | `agni.yaml`, and `serve`'s own startup flags |
| **Analysis** | what a design is checked against | a project's and a design's `AnalysisConfig` |
| **Invocation** | this run's question and output | flags: `--rule`, `--format`, `--fail-on`, `--coverage` |

**A knob's tier depends on whether it changes WHAT is checked or only WHERE bytes are found.**
Conventions, profiles, params, intent and checklists change the answer, so they are scoped to the
designs that declared them. Mounts only locate input, so one machine-wide file is safe for them.

**Symbol search paths are analysis config, though they only locate bytes.** How they fail decides
it. A schematic names a library nothing resolves, and the read comes back SHORT, without those
components. Every rule evaluates cleanly over the short read, and the run reports fewer findings
with no error. A tier that changes the answer by its absence belongs with the analysis tiers.

**The descriptor binds config, and its absence fails the same way.** A team folder can hold
`profiles/`, `params/` and `lib/` and bind none of them, because nothing named them.

<details>
<summary>What a missing descriptor cost on one folder</summary>

Adding a two-line `project.yaml` to one team folder moved a run from 316 findings to 369.
`rail-not-classified` went from 40 to 0, because the project's lexicon recognises
{{ explainable "rail" "rails" }} the built-ins miss, and 95 more `test-point-coverage` findings
surfaced. Without it, the server reported an `invalid_argument` badge and served a review anyway.

</details>

- `agni.yaml` rejects unknown keys, so a `conventions:` there is an error. A global vocabulary would
  put one team's names on another team's board.
- A design's `name` is an **id** (lowercase, digits, `-`, `_`, `.`). The human-readable string goes
  in `title`, and a name with spaces is rejected.
- Treat a rejected descriptor as a hard failure, not a badge. Every downstream number comes from a
  different configuration.

### Where the analysis tier is carried

One `AnalysisConfig` carries the analysis tier on a `Project`, on a `Design` and on a request, so a
new tier is one schema change. `mergeConfig` layers a design's config over its project's chain.
Conventions, checklists and intent travel as values, read once from the descriptors. The file tiers
travel as URIs, and a config resolver reads them. The message's header in
`protos/agni/v1/webapi/config.proto` carries the rest.

A host with no resolver composes a value-shaped config. It REFUSES a config
that names a directory, and never drops the tier (the C22 amendment in `CONSTRAINTS.md`).

## Sharing config between projects

A project can layer on another project's config.

```yaml
# project.yaml
name: gateway
extends: ../house/project.yaml
```

`extends` names a descriptor by a path relative to this one or a `mount://` URI. The store answers
with that project's resource name (`projects/house`), so nothing above the store walks a path.

A design is the last link of the same chain and names its project with
`extends: ../../project.yaml`. Its folder never decides its project, so a design and its project can
live anywhere a mount reaches. A design that names no project, under a folder holding a
`project.yaml`, is a load error. That shape is a forgotten `extends`.

{{ includeFile "figures/config-composition.svg" }}

The chain composes **root-first**, so a project overrides what it inherits, as a request overrides a
project.

- The ref-shaped tiers ACCUMULATE. Inheriting a profile set and declaring your own runs both.
- The naming convention REPLACES, and the nearest declaration wins.
- Checklists layer by NAME. A redeclared name replaces the inherited checklist in place. A new name
  goes after the inherited ones, so the inherited default is still first.

**Inheritance is declared, never ambient.** A deployment-wide default config would put one team's
profiles on every board on the server. An `extends` reaches only the descriptors that wrote it, and a
design's link to its project follows the same rule (agni issue 1136).

A cycle is an error naming the loop, and `maxExtendsDepth` in `service/extends.go` bounds the chain
at four levels. Both refuse the whole chain. A partial chain would compose a subset of what the
operator declared, and the run would look clean.

## Resolution is an interface, not a path convention

The service tier holds a port, `service.ProjectStore`, not a directory walk. The shipped
implementation walks a tree for descriptors, and another could consult an index or a PLM system. No
caller can tell, because none of the port's methods names a file, a path or a parent directory.

**Everything true only of storing projects in directories lives behind the port.** Tree walking,
the descriptor file names, design-folder-relative paths and the upward walk live in
`internal/projects`. Nothing above the port imports it. The CLI reaches projects through the same
`ProjectService` a browser does.

Artifacts are named by one URI, `mount://<mount>/<path>`
([C22](https://github.com/panyam/agni/blob/main/CONSTRAINTS.md)). Resource names are AIP paths.
`projects/gateway` names an identity that survives a folder move, and a URI names where bytes are.
No Go type for a project exists. The descriptors parse straight into the wire messages, and a twin
would be one more place for two layers to disagree.

The shipped store is built on `fs.FS`, which has no parent to climb into, so containment is
**structural**. A ref carrying `..` never opens a file. The CLI roots its tree a bounded number of
levels above the named path and asks the same service as the server.

**The CLI's choice of tree root is a config decision, and a wrong choice is invisible.** The CLI
mints a mount per argument, so "is there a project above this path" decides the mount BOUNDARY. A
layer that decides scope cannot use "absent" as its error value. Every later layer would reason
about a smaller world and never know. `cliResolveProject` draws the line once for every CLI caller.

{{ includeFile "figures/projects-and-designs-scope.svg" }}

**A minted mount is real for ONE PROCESS, so a link built from one is refused unless that process
serves it.** The mount takes the project's name, or `files`, never `local`, the browser's mount for
dropped files. A second process resolving `mount://gateway/...` reports an undeclared mount and says
to pass `--mount`.

- `linkTarget` tests for a minted mount before it emits a verdict URL.
- `agni open` prints `--mount` in the check command it hands you.
- `agni open` may pass its minted mount to the viewer, since it mints and serves it.

Discovery is bounded and cached. Every read revalidates the mtime of each directory the walk visited
and each descriptor's mtime and size, so an operator's edit shows on the next request (agni issue
176).

## Mounted is read-only, stored is writable

Where a project or design is declared decides whether the server may change it (agni issue 1692).
One in a MOUNTED folder is read-only, because the folder belongs to whoever mounted it. One the
server STORES is a full resource that a user creates, updates and deletes over the wire.

- A design, `designs/{design}`, sits in one series, and the series names its project (agni issue
  2441).
- A stored project is a title and its default rule sets. Its designs are the ones in its series.
- A mounted project's default rule sets are the rule sets linked from its folder, at any ref, in name
  order (agni issue 2599). `ProjectService` adds them on each read and writes nothing.
- `agni serve --store` keeps designs and projects as records, and `--uploads` keeps a stored
  design's files.

**`agni serve`'s designs are its records alone** (agni issue 1736). A folder in a mount makes no
design, whatever `design.yaml` it holds. `AddDesigns`, or `agni designs add <mount>/<path>`, proposes one design per board as
`ProposeDesigns` does. A request names each board by its folder, and also by its entry when one
folder holds two boards. `ListDesigns` with `source = "mount://<mount>/<path>"` lists the designs
read from a folder.

{{ includeFile "figures/projects-and-designs-add-from-mount.svg" }}

The folder's `design.yaml` groups the files by `entry:` and `companions:` (agni issue 1858). The rest
carries over as the figure shows.

- `intent:` follows the same rule on add, push and link (agni issue 1864). An add with `on_exists`
  set to update stores a changed intent even when no file changed. No `intent:` leaves the stored
  one alone.
- The symbols artifact lets the stored design read its pins alone (agni issue 1756).
  `AddDesignsRequest.no_symbol_copy` leaves it out. Symbols the project names are shared through
  the library.
- A design stored with an `ARTIFACT_TYPE_PARAMS` artifact is refused by name (agni issue 2523).
  `TestVerdictAuditServerParity` holds a stored design's verdicts on Glasgow and Jetson to the CLI's.
- A CSV has no format that marks it as a BOM, so only `bom:` types the artifact (agni issue 2106).
  With no `bom_mapping:`, the BOM reads under the last of its libraries that maps one, and a BOM
  that fails to read under it names that library (agni issue 2646).

`agni check <folder>` still reads a folder by its path. The browser engine and the static demo have
no store, so they list their seeded boards.

## A stored design holds artifacts

An engineer fixes one sheet of a KiCad schematic and replaces the schematic, leaving the board alone.
A stored design holds artifacts, `designs/{design}/artifacts/{artifact}`, to allow that (agni issue
1696). An artifact is one source, such as a netlist, a schematic with its
sheets, a board, the BOM, or a PDF no reader opens. Each file keeps its path relative to the
artifact, since a KiCad root sheet finds its child sheets by filename. `UpdateArtifact` replaces one
artifact's files in one write, and `BatchUpdateArtifacts` replaces several.

{{ includeFile "figures/projects-and-designs-artifacts.svg" }}

`Artifact.source` holds a mount, a path and a ref (agni issue 1723). A linked artifact's mount is
another, such as a GitHub repo. A check, a diff and a report read a link and an upload the same way.
`SyncDesign` moves a followed link to its source's newest version, and a push webhook or a poll
calls it. A design whose `on_source_change` is mark gets `newer_version` instead (agni issue 1726).
[Running the server](../../guide/server-designs/#linking-an-artifact-to-a-mount) walks through it.

The server reads each artifact's type and entry with the grouping `ProposeDesigns` uses. It refuses
these.

- An artifact whose files make two designs.
- A board the artifact's design leaves unread, such as a `.kicad_pcb` beside an ODB++ job.
- A second netlist, schematic or board in one design (agni issue 2218). `SourcesFor` reads only the
  first of each, so a second would never be read. A `design.yaml` naming two is refused when parsed,
  and the CLI and a server refuse the same designs (C32).

A netlist's grouping takes one drawing of its stem, the `.eds` over a `.kicad_sch`, and lists the
other as unread.

**A `design.yaml` decides the entry when grouping cannot** (agni issue 1858). An ODB++ board and an
EDIF schematic export share no file name, so grouping sees two designs. The folder's `design.yaml`
names the board as entry and the `.eds` as companion, and push and add group by it. They report the
folder's other designs as not kept. The record keeps the entry as `entry_artifact`.

- A link or sync of the entry file records `entry_artifact` too. It links each declared companion on
  the same mount and ref, under the id `PlanArtifacts` gives it, and skips one the design holds
  (agni issue 1873). A link of the folder links its entry.
- Each companion's source names the entry's artifact as `companion_of`, and only the server sets it
  (agni issue 1890). A bootstrap counts the companion as named when its plan names the entry.
- A push with no `design.yaml`, or deleting the entry artifact, clears `entry_artifact`.

A finding names its file as `{artifact}/{path}`.

{{ includeFile "figures/projects-and-designs-stored-layout.svg" }}

Nothing on the wire names a folder. `internal/projects.DirStore` keeps a design's record apart from
its files (agni issues 1732, 1739). A design with no artifact a reader opens has no view. The records
go through `internal/records.Store`, with get, put, create, delete and list over slash-separated keys
(agni issue 1733).

| Backend | Keeps a key as | `--store` |
|---|---|---|
| `records.Dir` | a file, the layout above | a folder |
| `sqlrecords.SQL` | a row of `agni_records`, through GORM | `sqlite://`, `postgres://` |
| `gaerecords.GAE` | a Datastore entity of kind `AgniRecord` | `datastore://` |

A Datastore entity holds about 1 MiB. A larger record, such as a 15 MB report, goes in part
entities first, and its head entity names them once all are written. `agni serve` sweeps every hour
for parts a dead writer left.

**Two servers can share one store, so every change goes through `records.Update`** (agni issue
1823). Two servers add an artifact to one design at once. With plain writes, the later write drops
the other's artifact. `records.Update` reads the record with its version and writes only if the
version has not moved. The loser reads the newer record and makes its change again. The version is a
hash under a lock file in a folder, a `rev` column in SQL, and a `rev` field checked in a Datastore
transaction. Designs, revisions, libraries, rule sets and projects change this way.

- The project, library, rule set, report, snapshot and review stores sit on the same port.
- The views are folders on the server's disk for every backend, because the engine reads a design
  through a folder.
- Runtime mounts, connections and tokens use goapplib's and oneauth's own stores, in the same
  database or namespace.

A snapshot names its design in `Snapshot.design`, and the server looks the name up at every read
(agni issue 1695). A snapshot rebuilt after a restart reads the design's files as they are then.
`DesignSnapshotID` derives one snapshot id from the name, so every client shares one snapshot.

## A library says how to read a design, and a rule set what to check it for

A pushed board without its `project.yaml` has no convention, profiles or params, so Jetson rev 1.1.3
gave 476 findings stored and 87 on its folder. Libraries and rule sets carry that config to a server as two lists (agni issues 1704,
2451). A new revision copies how to read a design without copying a team's rules.

| Kind | Says | Holds | Named on |
|---|---|---|---|
| **library**, `libraries/{library}` | how to read a design | `symbols:`, `lib:`, `bom_mapping:`, the naming lexicon, `approved_parts:` | `Design.libraries`, `Project.default_libraries` |
| **rule set**, `rulesets/{rule_set}` | what to check it for | rules, query sets, profiles, datasheet params, checklists, naming rules | `Project.default_rule_sets`, a check, snapshot, review or report |

- A design reads wrong without its libraries. It reads fine with no rule set, so a design names none.
- `lib:` members register under a module path such as `house.<member>`.
- The lexicon says which nets are rails or grounds, which attributes hold a part number, and which
  maker names are one maker. Its assignments stamp properties on nets at ingestion (C20).
- `approved_parts:` lists each team part number with the maker parts it may be built with, so a
  check judges a placement against each one (agni issue 2503).
- A new revision copies `Design.libraries` from its predecessor. A project with no default
  libraries, and a design in no project, read under `agni serve --default-library` (agni issue 2607).
- Neither kind holds intent. A `project.yaml` that declares `intent:` is refused.

{{ includeFile "figures/projects-and-designs-read-layers.svg" }}

A snapshot looks each library and rule set up again on every read.

- A design that names one of its project's libraries, at any version, reads it at its own place.
- A frozen design's next revision reads the project's libraries from the project again.
- A rule set's profiles register as `<id>-profiles`, as a project of that id names them. A rule set
  pushed under its project's name reports the same rule names as a run on the folder.
- `DesignSnapshotID` adds the rule set names in order, so one design under two lists is two
  snapshots.

### The server keeps a library, and a team edits it there

Say a team adds a quantity column to its BOM mapping and a bus assignment to its lexicon. Someone
writes each change through its section's service, tries the result against the boards that read
under the library, and commits it. The next check reads both changes (agni issue 2638).

Each section is a resource under its library with a service of its own. `BomMappingService` holds
`libraries/{library}/bomMapping`, `LibraryAssignmentService` holds
`libraries/{library}/assignments/{assignment}`, `LibraryKeyService` holds
`libraries/{library}/keys/{key}`, and `ApprovedPartService` holds
`libraries/{library}/approvedParts/{approved_part}` (agni issue 2645). The library is still the versioned unit, since its sections depend on
each other. The approved parts read a BOM line by the mapping's `part_number_column`, and an
assignment may set only a key the lexicon declares. So every write names a draft of the library and
adds an operation to it, and `PackDraftService` tries the draft and commits it as one new version. A
read that names the draft shows the library as the draft leaves it. Each collection has BatchGet and
BatchUpdate, and a batch goes into its draft whole or not at all.

An approved part is named by its part number, path-escaped, so `SST26VF064B-104I/SM` is
`approvedParts/SST26VF064B-104I%2FSM`. Create takes `approved_part_id` for a caller who wants a slug
instead. The part keeps its id when its part number changes, and `project.yaml` writes `id:` only
when it differs from the escaped part number.

Yaml is how a library comes in from a repo or goes out to one. `agni libraries export` writes a
stored library's `project.yaml`. `agni libraries import` reads one and writes its BOM mapping, keys,
assignments and approved parts into a draft through the batch RPCs, and `--commit` commits it. `agni
libraries push` still replaces a library whole, and it is the only way in for symbol folders and
derived relations until their services exist (agni issue 2644). The library's page,
`/libraries/<id>`, edits through the same services (agni issue 2646).

A rule set has the same shape (agni issue 2647). `RuleSetEdgeClassService`,
`RuleSetGroupKindService` and `RuleSetAssertService` hold its parts under `rulesets/{rule_set}/...`,
every write goes into a draft of the rule set, and a write the rule set would not load with, such as
an assert over a kind the draft lacks, is refused where it is made. The rule set's page,
`/rulesets/<id>`, edits each part through them.

Both kinds share one store and service kernel, `service/keptservice.go`. A `KeptRecord`
(`protos/agni/v1/store/kept.proto`) holds only its kind's sections of an `AnalysisConfig`, plus the
files they name, so a changed profile leaves the library's hash alone.
`DirKept` keeps each record as `<id>.json` and links its files into a view in the uploads mount,
`@libraries/<id>/<rev>/` or `@rulesets/<id>/<rev>/`. A built view never changes. The startup sweep
removes a view no record reads once it is an hour old (agni issue 1746). A replica builds a view it
lacks from the bucket on first read (agni issues 1827, 2390).

`ImportLibraryFiles` and `ImportRuleSetFiles` read a folder through `projects.KeptFromFiles` (agni
issue 1697). The server asks for `project.yaml` first, then for the files its sections name, so a
folder's designs are never uploaded. A linked library or rule set reads through
`projects.KeptFromFolder`, which fetches those paths one at a time and never lists the boards (agni
issue 1871). Its hash covers only the files it read, and a sync whose files hash the same keeps it.

{{ includeFile "figures/projects-and-designs-push.svg" }}

`agni designs push` keeps the project its `design.yaml` extends, as the figure shows. A `--project`
whose default rule sets leave the rule set out is refused for a new series before push writes
anything, and an append to a series in such a project warns (agni issue 2599). `AddDesigns` takes a
new series' project from the stored projects alone.

A stored design keeps its own intent, as `config.intent` on `CreateDesign` and `UpdateDesign`. Push
sends the `design.yaml`'s `intent:`, and `ImportDesignFiles` keeps it from a dropped folder (agni
issue 1697). The store writes it into each view's `design.yaml`. The server never generates intent,
because writing it is a judgment step with a confidentiality boundary.

`agni projects rulesets lab b200` and `agni projects libraries lab team` set a stored project's
defaults. `agni check` and `agni review` on `designs/<d>` take `--rule-set <k>` to add rule sets. Review takes its checklist from the first rule
set unless `--checklist` names another, and a later rule set's checklist replaces an earlier one of
the same name.

## A report keeps a check of a design against rule sets

An engineer checks rev 1.1.3, then replaces its schematic. The old result should remain and say it
ran on the earlier files (agni issue 1704).

`CreateReport` on `designs/{design}` runs a full check of the catalog its rule sets compose, as
`agni check` with no `--rule` does. It keeps the run as `designs/{design}/reports/{report}`. The
design reads under its libraries. The request's project's default rule sets come first, else those
of the series' project, then the request's own. A rule set in both applies once, where the project
put it. `DeleteDesign` removes a design's reports with it.

{{ includeFile "figures/projects-and-designs-report-hashes.svg" }}

- A report needs a stored design, since only a stored design has artifacts to hash.
- A report on Jetson runs to 15 MB. `ListReports` returns each without its run, with
  `finding_count` set, and `GetReport` returns it whole (`ReportView`, AIP-157, agni issue 1753).
- Each finding on the designs page links to `/designs/{design}/view` under the report's rule sets,
  naming its verdict (`Finding.verdict_ids`). A rule that states no verdicts gets no link.
- `DirReports` keeps each report as `<design>/<report>.json`. A server-named id sorts by creation
  time, and `ListReports` returns the newest first.

`agni reports create designs/bb-1.1.3 --rule-set jetson` runs one from a terminal.
`agni reports list designs/bb-1.1.3` marks each report "run on earlier design files" or
"rulesets/<k> changed since".

`Project` and `Design` are the declared-identity case in
[C23](https://github.com/panyam/agni/blob/main/CONSTRAINTS.md).

| Resource | Home | Methods |
|---|---|---|
| project, mounted | a mounted folder | `Get`, `List` |
| project, stored | the store | every standard method |
| design | the store, the only home on `agni serve` | every standard method |
| library, rule set | the store | every standard method, as full resources |
| report | nested under its design | created by a check, never updated |

## Every surface has to HOLD the resolver, and a missing one is silent

A surface that never asks for its project gets the defaults, a legitimate answer, so nothing
complains.

`NewQueryService` once took a `*ProjectResolver` and never assigned it. Every query ran against the
built-in vocabulary, and a project with its own vocabulary saw one rail where there are four.

**A collaborator whose absence is meaningful degrades instead of erroring.** A nil `ProjectStore`, a
nil `ConfigResolver` and a nil datasheet provider all mean something, so none can announce its own
absence. The guard is a test at the surface that uses them, asserting the OUTCOME a project's config
should produce. A test at the composing layer would pass, because that layer was correct.

<details>
<summary>The three things that kept it invisible, and the same bug from the other end</summary>

- It **compiles**, because an unused parameter is legal.
- It **passes the service tests**, because those assert on what the REQUEST carries.
- A nil resolver is a **supported state**, so the code took a real, tested path.

`readDesign` in the CLI built its loader with no read options, so six commands read under the
built-in vocabulary.

</details>

## What resolves through a project

`ProjectResolver.Overlay` composes a project's and a design's tiers onto the deployment's, so one
project's rules cannot reach another project's design. A findings list cannot show which config ran,
so the viewer can show a project's design under the plain built-in catalog. A design in no project
is a normal state. Its `design.yaml` still brings its own `symbols/` library and `intent:` (agni
issue 887).

Three file tiers resolve through the same edge. Each refuses a file it cannot use and names it,
since leaving it out would read as a clean answer.

| Tier | One file holds | Travels as | Resolves into | Effect |
|---|---|---|---|---|
| `queries/` (agni issue 745) | one set, in `agni query --set` shape | `query_set_uris` | `ResolvedConfig.QuerySets` | listed, changes no run |
| `rules/` (agni issue 1713) | one Datalog rule | `rule_uris` | `ResolvedConfig.Rules` | joins the catalog as `<project>/<rule>` |
| `lib/` (agni issue 773) | Datalog modules | `library_uris` | `ResolvedConfig.Library` | members visible to every query surface |

- `QueryService.ListQuerySets` resolves the query-set tier alone, inherited sets first, so a broken
  profile cannot hide them. The viewer's Sets menu and `agni query --set <name>` read that list.
- `Overlay.Catalog` compiles rules against `Overlay.Registry`, so a rule can call the project's
  library. [Authoring a check rule](../../build/check-rule/#a-projects-own-rules) is the guide.
- `Overlay.Registry` composes the modules with the shipped vocabulary once per distinct library.
  `QueryService.read` builds each fact base over the result, so no other project's design sees them.
- A review manifest's inline queries compile against the same vocabulary (agni issue 779).
  `review.Load` checks only structure, since no project is known yet. `CreateReview` compiles each
  query against `Overlay.Registry` before the review runs.
