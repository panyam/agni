---
title: "Comparing revisions"
description: "Diff two versions of a design and read what changed, computed on the connectivity."
---

`agni diff` reports what changed between two versions of a design. It computes the redline from
the connectivity.

## Run a diff

Give it two files, old first:

{{ agniRun "content/guide/runs/diff-revisions.yaml" }}

## Read the change taxonomy

The summary counts each kind of change, then lists them:

| Kind | Mark | Means |
|---|---|---|
| component added, removed, modified | `+`, `-`, `~` | here `R4` was added; a value change is a modification |
| new net, deleted net | `NEW`, `OLD` | the net is only in the new or only in the old revision |
| renamed net | `SIG -> DATA` | the net kept the same connections under a new name |
| hard change | `CLK: +[U1.6] -[]` | the connections changed; here `U1` pin 6 joined `CLK` |
| soft change | | connectivity is the same, and the tool judges the change cosmetic |

`+[...] -[...]` lists the pin connections a net gained and lost.

## Why rename detection matters

A naive diff reports a renamed net as one net deleted and another added. `agni diff` matches on
connectivity and reports a rename, so the review shows only the edits that moved a wire.

{{ includeFile "figures/net-rename.svg" }}

A rename needs identical connections under the new name. A net both renamed and rewired shows as a
new net plus a deleted one, unless you pass `--rename-approx`. The tutorial board's revision C
renames the regulator enable net and adds a pull-up to it:

{{ agniRun "content/guide/runs/diff-rename-approx.yaml" }}

The pairing reads `renamed?`. It is the best match, and the connectivity does not prove it, so the
pass is off by default.

- The pass matches by connectivity, never by name. Its thresholds are fractions of shared endpoints.
- The API option is `near_renames` on `DiffDesignsRequest`. An empty message runs the calibrated
  thresholds. A set field, such as `min_new_coverage_significant`, overrides that one threshold.
- The Python client sends `diff_designs(..., near_renames={})`.
- The CLI runs the defaults only. Overriding a threshold needs a server.

## Listing what did not change

A diff leaves out a net that is the same in both revisions. A report that lists every net, such as a
revision workbook, adds `--include-equal`. Unchanged nets then come back as kind `equal` in
`--format json`, as `net-equal` rows in `--format csv`, and as a count in the text summary:

{{ agniRun "content/guide/runs/diff-include-equal.yaml" }}

Every net of both revisions then appears once. A rename is one entry with its old and new names.
The API option is `include_equal` on `DiffDesignsRequest`.

## A revision is a design of its own

A later revision usually has its own board. Give it its own folder and `design.yaml`, and name the
same `series` as the first (agni issue 1692):

```yaml
# boards/gateway-rev-b/design.yaml
name: gateway-rev-b
series: gateway
extends: ../../project.yaml
entry: gateway-rev-b.edn
companions: [gateway-rev-b.kicad_pcb]
```

{{ includeFile "figures/comparing-revisions-series.svg" }}

- rev B's board-tier rules run against rev B's own copper.
- The series marks the two designs as versions of one board. Any two designs diff, whatever their
  series.
- On a server, `series/{series}@{n}` names each saved revision, and each names its predecessor
  ([Series and revisions](../../architecture/series-and-revisions/)).

A netlist you have not declared reads with no board. It diffs as well as a declared one. A check of
it runs no board-tier rule, and `check` names the skipped rules on stderr, so fewer findings do not
pass for a cleaner board. The tutorial keeps `gateway-rev-c.edn` undeclared to show this:

```
agni check examples/tutorial-project/boards/gateway-rev-b
agni check examples/tutorial-project/boards/gateway/gateway-rev-c.edn
```

[Projects and designs](../projects/) covers the rest of `design.yaml`.
[The architecture page](../../architecture/projects-and-designs/) says why companions are declared
file by file, and why a revision is a design of its own.

## In the viewer

`agni serve` draws the same diff, with changed entities tinted by kind.

- KiCad keeps the author's coordinates, so its two revisions overlay.
- {{ explainableCap "netlist" }}-only formats render by auto-layout, and positions shift when the
  node set changes, so those revisions show side by side.
- The comparison draws in the canvas's renderer, SVG or WebGL
  ([the web app](../../architecture/web-app/)).

The **Changes** list opens beside the two drawings, grouped by the taxonomy above. Click a part or a
net there, and both drawings go to a sheet that draws it, centred on the new revision. A net that
crosses sheets goes to the first sheet below the top that draws it (agni issue 1560). Closing the
comparison puts Changes back as a tab beside Diff (agni issue 1559).

Jetson's baseboard has real revisions to try. Antmicro's rev 1.1.2 adds a fan regulator, a
recovery and reset header (J21) and test points on the rails. Rev 1.1.3 adds more and was saved by
KiCad 10:

```
make samples-oracle samples-revisions
make -C examples/jetson-project board revision
make -C examples/jetson-project diff-revision
```

Open `boards/jetson` in the viewer and pick `boards/jetson-1.1.3` from Compare.
`make try JOURNEY=compare-revisions HEADED=0` records a walk through one change of each kind:

<video controls muted playsinline preload="metadata" poster="{{.Site.PathPrefix}}/static/images/demo-compare-revisions.jpg" src="https://github.com/user-attachments/assets/1ff74453-c8a3-4b29-8727-99e301f905f8" style="max-width:100%">
<a href="https://github.com/user-attachments/assets/1ff74453-c8a3-4b29-8727-99e301f905f8">Download the comparison video</a>
</video>

### The comparison as a table

While a comparison is open, the **Tables** panel shows a row per change. `agni diff --format csv`
writes the same rows, and the engine lays them out (the `Tabulate` rpc).

- **near-renames** turns on `--rename-approx`, and **unchanged nets** turns on `--include-equal`.
- A column heading sorts in the engine's order, so R2 comes before R10.
- A net or a part links to the drawing, and **Save CSV** writes the CLI's file.
- The panel also runs the checks over either revision.

### A link to a comparison

`agni diff <old> <new> --server <url>` prints a `look at it:` link to stderr. The link opens the old
revision with Compare started against the new one, through `?against=<mount>/<path>`.

- It compares the two files as they are when you open it.
- It is printed only when the server can link both revisions. [Checks and
  reports](../checks-and-reports/) gives the rules for any link, and `--server self` serves both.
- An MCP `diff` answer carries the same link (agni issue 1126).
- A diff with `--rename-approx` adds `rename_approx=1`, and the tables open with near-renames ticked.

### Revisions stored on a server

A revision opened by name from a server sits in its series (agni issue 2436). The crumb names the
project, the series and the revision, such as "MotherBoard / DV1 @1", and steps to the previous and
next revision. **Compare with DV0 @2** compares against the predecessor in one click, with the
predecessor as the old side.

The Compare picker lists the predecessor first, under "This board's revisions". Then come related
designs, the rest of the series, and the rest of the predecessor's series. **Show archived
revisions** adds archived ones.

The browser-only demo compares too, from its Compare picker or an `?against=` link (agni issue 978).

## Where to go next

- [Checks and reports](../checks-and-reports/) runs the rule catalog on either revision.
- [CLI reference](../cli-reference/) documents `diff` and the other commands.
- [Beside an older comparison tool](../older-comparison-tools/) explains the rows where this diff and a
  netlist-export spreadsheet disagree.
