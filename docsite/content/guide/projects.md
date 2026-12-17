---
title: "Projects and designs"
description: "Lay out a project.yaml and a design.yaml so every command finds your config without flags."
---

A **project** is the configuration a team shares across its boards. A **design** is one board, with a
statement of which file is which and the project it belongs to. Two small YAML files declare them,
with one schema between them, and once they exist `agni check boards/gateway` picks up your naming
conventions, profiles, parameters and checklists with no flags at all.

This page is the layout. [Projects and designs](../../architecture/projects-and-designs/) in the
architecture section explains why it works this way.

## The layout

The tutorial project, `examples/tutorial-project`, uses every part of it:

```
tutorial-project/
├── project.yaml              name, conventions:, checklists:, and the files below
├── profiles/can.yaml         interface profiles
├── params/                   published part specs, one per MPN
├── lib/house.dl              the project's own derived relations
├── queries/power-review.yaml query sets
├── boards/gateway/
│   ├── design.yaml           extends:, series:, entry, companions, intent:
│   ├── gateway.edn           the entry, the netlist analysis reads
│   ├── gateway.kicad_sch     companion views of the same design
│   ├── gateway.kicad_pcb
│   └── symbols/              this design's own symbol library
└── boards/gateway-rev-b/    a later version of the board, a design of its own
    ├── design.yaml           the same series:, its own entry and board
    ├── gateway-rev-b.edn
    └── gateway-rev-b.kicad_pcb
```

`agni start <design-file> [dir]` writes a project like this around a design file you already have,
with a checklist seeded from the shipped catalog. The [CLI reference](../cli-reference/) has its
flags.

## project.yaml

```yaml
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
```

`name` is the project's identity. The server addresses it as `projects/gateway` whatever its folder
is called, so renaming or moving the folder renames nothing.

`conventions:` is the team's naming vocabulary and house rules, in the same shape a `--conventions`
file takes. [Naming conventions](../naming-conventions/) covers what goes in it.

`checklists:` maps a name to a review checklist. The first one written is the default, and
`agni review <design>` runs it. `--checklist <name>` picks another. `agni checklists <design>`
lists them. On a server the checklists go up with the project's rule set, and `agni checklists
rulesets/<id> --remote <url>` lists those.

A large checklist can live in a folder, one file per item, with `items_dir:` in place of `areas:`.
Then each item has its own history, and two reviewers can edit different items without a merge
conflict.

```yaml
checklists:
  review:
    name: Schematic review
    items_dir: checklist/
```

```
checklist/
  01-system-architecture/
    001-block-diagram.md
  02-power/
    016-rail-naming.md
```

Each `.md` file under the folder is one item, except a `README.md`. Its YAML frontmatter, between two
`---` lines, holds what an inline item holds: `id`, `title`, `description`, `note` and one binding
(`rule`, `tag`, `profile`, `query`, `present` or `external`). The body below it is free notes, and
the review ignores it. An item's area is the folder it sits in, without an ordering number such as
`01-`, and an `area:` field overrides that. Areas run in folder order and items in id order, with
the digits in an id read as a number, so `16` comes before `100`. The frontmatter can also carry the
team's own fields, such as `owner:`, `last_triaged:` or `needs:`, and the review ignores them (agni
issue 1888). A field that looks like a typo of one agni reads, such as `rul:` for `rule:`, still fails
and names the field it meant. A file with no frontmatter or two bindings fails the load and names the file. `agni
rulesets push` carries the item files with the rule set, so the server reads the same checklist.
[`examples/jetson-project`](https://github.com/panyam/agni/tree/main/examples/jetson-project) keeps
its `power` checklist this way.

`extends: ../house/project.yaml` layers this project over another one's config. Several projects
share one set of conventions or checklists this way. The shared one is an ordinary project with no
designs. The architecture page covers how the layers compose.

Every key is checked, and an unknown one is a load error naming its line.

## The files a project names

Five keys name files for a project's runs to read. Each key is a list of paths relative to the
descriptor or `mount://` URIs, and each path is a file or a directory of files:

- `profiles` names [interface profiles](../interface-profiles/), which supersede a built-in profile
  of the same name.
- `datasheets` lists datasheet services, a `file://` folder or a URL each. They merge by parameter,
  and a part they have is read from them alone, ahead of a server's `--datasheets` (see
  [Datasheets](../datasheets/#serving-a-shared-corpus)). The key `params` is no longer read (agni
  issue 2523).
- `symbols` names symbol libraries for schematics that reference external symbols.
- `lib` names derived relations, one `.dl` module per file, and every query can call them (see
  [Querying](../querying/)).
- `queries` names query sets. `agni query --set <name>` runs one, and the viewer's Sets menu opens
  one.
- `rules` names the project's own check rules, one Datalog rule per `.yaml` file. `agni check` runs
  them beside the built-in rules (see [Authoring a check
  rule](../../build/check-rule/#a-projects-own-rules)).

Nothing is read for its folder's name. If no descriptor names a folder called `profiles/`, that
folder is not in the run, and to run without a tier you delete its line. A project written for an
older release may keep such a folder unlisted. Every surface that reads the project then prints a
note naming the folder and the line to add, such as `datasheets: [file://./params]` (agni issues 1861, 2523). A path that names nothing is
a load error, since reading on without it would report as though the team declared no such tier. A
flag can name the same directory the project names. That adds nothing, and for `profiles` it is
refused, since the profiles would load twice.

## design.yaml

```yaml
name: gateway
title: Sample Board
extends: ../../project.yaml
symbols: [symbols]
entry: gateway.edn
series: gateway
companions:
  - gateway.kicad_sch
  - gateway.kicad_pcb
intent:
  nets:
    PMIC_CORE_3V3: {nominal: 3.3, domain: io}
```

`extends` names the design's project, and a design takes its project's config only by naming it.
Suppose a design names no project while a `project.yaml` sits in a folder above it. That is a load
error, since it is the shape of a forgotten `extends`. In a tree with no project, a design that names
none reads on its own, with whatever its descriptor declares.

Analysis reads the `entry` file, which is normally the team's netlist. `companions` are other views
of the same design, a drawn schematic for sheets and a board for copper. They are drawn and checked
against, never read as a second source of components. You can name the design folder, the entry or a
companion, and each reads the same design with the same tiers. `--as-named` reads exactly the file
you named instead.

`series` names the board this design is a version of. A later version is a design of its own, in its
own folder with its own `design.yaml`, and it names the same series (agni issue 1692). A server keeps series of its own, `series/{series}`, and
takes only a series' name. So a `design.yaml`'s series label groups folders for a local read, and a
push leaves it local ([Series and revisions](../../architecture/series-and-revisions/), agni issue
2429). A
`design.yaml` that still lists `revisions:` fails to load at that line.
[Comparing revisions](../comparing-revisions/#a-revision-is-a-design-of-its-own) covers what happens
when you leave a netlist undeclared.

`intent:` declares what the board is supposed to contain, its modules, rails and pin maps.
[Design intent](../design-intent/) covers its forms.

A design can declare any section a project can, and its own layer goes on top of its project's. Most
designs declare only their intent and their own symbol library, but a board kept under an older
naming scheme can carry its own `conventions:`, and a board with a peculiarity can add a checklist.
A design's convention or intent replaces its project's, a checklist of the same name replaces the
project's in place, and the files it names are read beside the project's. Only a design declares
`entry`, `companions`, `series`, `flatten_hierarchy` and `bom`, and any of those in a `project.yaml`
is a load error.

`flatten_hierarchy: true` reads a hierarchical netlist whole. The read walks into every block,
starting at the top level, and every surface that opens the design reads it this way: the CLI with no
flag, a server, and the browser. A design pushed, added or linked to a server keeps it. Without the key a hierarchical EDIF reads as its top cell, and
`--flatten-hierarchy` or the viewer's **Read every block** asks for the whole design one read at a
time. [Ingestion and the IR](../../architecture/ingestion-and-ir/) gives the naming rules for what a
walk reads. A release from before the key was added refuses a `design.yaml` that carries it, as it
refuses any key it does not know.

### A bill of materials

Picture a board whose schematic was re-annotated after the BOM was last exported. A part added late
is on the board and on no BOM line, so nobody orders it. `bom:` names the design's bill of materials,
a CSV, TSV or `.xlsx` file in the design's folder, and agni reads it into the design's BOM tier (agni
issues 373 and 2106). A workbook reads its first sheet, in the spreadsheet's tab order. A formula cell
reads as the value the spreadsheet last calculated, and a line's number is its row in the sheet.

```yaml
# design.yaml
bom: bom.csv
```

A BOM has no standard layout, so the project says which columns hold what, once for every design
that uses the same template. A design can declare its own `bom_mapping:` to override it.

```yaml
# project.yaml
bom_mapping:
  ref_des_column: Ref Des          # required; a BOM with no designator column fails the read
  mpn_column: Manufacturer PN
  manufacturer_column: Manufacturer
  quantity_column: Qty             # without it, quantities are not checked
  ref_des_separators: ",;|"        # whitespace always splits as well
  expand_ranges: false             # true reads R1-R4 as R1, R2, R3 and R4
```

The BOM never adds, removes or renames a part, since the netlist decides which parts exist
(CONSTRAINTS C21). It says what each part is ordered as. A part's `component.mpn` takes the BOM's
part number where a line lists it, so datasheet checks look parts up by what is bought. Every other
column a line carries is kept by its header, such as a DNP or note column. Four rules hold the BOM
to the netlist: [bom-part-not-ordered](../../reference/rules/bom-part-not-ordered/),
[bom-line-not-on-board](../../reference/rules/bom-line-not-on-board/),
[bom-quantity-mismatch](../../reference/rules/bom-quantity-mismatch/) and
[bom-designator-twice](../../reference/rules/bom-designator-twice/). A design with no BOM reads them as
not applicable. `examples/bom-reconcile` is a project with a BOM that has one disagreement of each
kind. A design added, imported or pushed to a server keeps its BOM as an artifact of its own, as
[Running the server](../running-the-server/) describes.

Companions and revisions are listed file by file and never inferred from what sits in the folder,
because a later revision beside the entry is a design of its own, and inferring would diff it against
itself.

## Where to go next

- [Running the server](../running-the-server/) serves a project's designs, with every tier above
  applied, in the browser viewer.
- The [tutorials](../../tutorials/) build the tutorial project up one tier at a time.
