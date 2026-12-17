---
title: "Checks and reports"
description: "Narrow what runs, read the report in different shapes, and follow a finding back to its source."
---

[Getting started](../getting-started/) ran the whole catalog. This page narrows the run, reads the
report in other shapes, and follows a finding back to what the tool saw.

Each rule looks at a set of subjects and reaches a verdict on each one. Every report below is a view
onto those verdicts:

```mermaid
flowchart TB
    R["one rule"] --> S["each subject it examined"]
    S --> V["one verdict each:<br/>pass, fail, or a named<br/>reason it could not decide"]
    V -->|"the fails only"| F["findings"]
    V -->|"all of them"| C["the considered set"]
    F --> A["the default report<br/>the --fail-on gate<br/>the viewer's counts"]
    C --> B["the --verdicts table<br/>the html report"]
```

## Where these commands run

The commands name their sample with no path, so run each one from the directory that holds it:

| Sample | Run from | What it is |
|---|---|---|
| `showcase.fires.*`, `showcase.passes.*` | `demo/` | a small board with a USB input and a barrel-jack input that trips several rules, and its clean twin |
| `boards/gateway` | `examples/tutorial-project` | the tutorial's synthetic board, with a team's checklist around it |

```
git clone https://github.com/panyam/agni
cd agni/demo
```

The same commands work on your own board.

## Narrow what runs

Every rule runs by default. `--rule` runs one rule by name, and you can repeat it:

{{ agniRun "content/guide/runs/rule-filter.yaml" }}

`--tag key=value` runs a group by catalog tag, such as category or tier. It repeats too:

{{ agniRun "content/guide/runs/tag-filter.yaml" }}

Nine rules ran, and the last line says so. Combine `--rule` and `--tag` to pick the exact set.

## Read the report in the shape you need

| `--format` | What you get |
|---|---|
| `text` (the default) | a per-rule summary |
| `markdown` | a report by severity, worst first, for a review |
| `csv` | one row per finding |
| `json` | one object per finding, with provenance |
| `report` | the same report as JSON, in the web viewer's wire shape |
| `html` | a self-contained page with the considered set, not only the violations ([below](#the-html-report)) |

{{ agniRun "content/guide/runs/markdown-report.yaml" }}

The header reads `10 finding(s), 89 rule(s) run`. The rule count is your coverage receipt. It tells
a clean report apart from a report with little to check ("silence is not a pass" in
[Concepts](../concepts/)).

## See what was checked, not only what failed

A findings report lists violations. A clean subject prints nothing, the same as a subject no rule
looked at. `--verdicts` prints both:

{{ includeFile "figures/findings-versus-verdicts.svg" }}

{{ agniRun "content/guide/runs/verdicts.yaml" }}

- `i2c-pull-up` reports one fail and one pass. The pass on `/SDA` names the resistor and the
  {{ explainable "rail" }} that hold it up. A findings report cannot print that line.
- `not-considered` is the third answer. `esd-clamp-not-tvs` reaches `/USB_D+` and `/USB_D-` and
  declines, because those nets carry no clamp to judge. It names `esd-protection` as the rule that
  reports them.

`--verdicts` takes `--format text|csv|json|html`, and `--format html` turns it on by itself. Each CSV
row carries a `verdict_id` (`i2c-pull-up:(net:/SDA)`), a `context` of `role=ref` pairs to look at,
and the `terms` behind the conclusion:

{{ agniRun "content/guide/runs/csv-verdicts.yaml" }}

That is one rule. The full table runs to about 150 rows on this board.

With `--rule i2c-pull-up --verdicts --format csv` the table becomes a bus sign-off sheet, one row per
I2C net, passing and failing alike:

- A pull-up one resistor away reads `SDA reaches rail VCC_3V3 through R1`.
- One behind a series part names each net on the way, as
  `SCL reaches rail VCC_3V3 along SCL -> [R2] -> BUF_NET -> [R3] -> VCC_3V3`, the spelling
  `agni trace` prints.
- A failing row states its search's hop limit. A pull-up four hops out is a different problem from
  no pull-up.

Paste an id into a running viewer as `?verdict=<id>`. The viewer opens on that verdict and draws the
subject, the resistor and the rail.

Two limits:

- The verdicts table is separate. `--format csv` without `--verdicts` is unchanged, so a reader of
  the findings CSV never sees a pass counted as a defect.
- Only some rules report verdicts so far. A rule missing from the table declines to say what it
  looked at. It does not claim it looked at nothing.

## Follow a finding to its source

Every finding carries **provenance**, a record of what the tool saw. `--format json` shows it:

{{ agniRun "content/guide/runs/json-provenance.yaml" }}

- `subject` names a `net` (`/SCL`), a `component` by its
  {{ explainable "reference-designator" "ref des" }}, or a component `pin`.
- `provenance.sourceFile` names the file the fact came from. A datasheet-backed rule's message also
  names the datasheet page and table ([Datasheets](../datasheets/)).

### Start from the thing instead of the finding

In the viewer, click a part, a net or a {{ explainable "bus" }}, on the drawing or in a query
result. The selection bar shows how many findings name it, by severity. Click the count to open them
in the checks panel. A query's results footer gives one count for every entity the query returned.

Nothing runs again. The bar filters the run you already have, so it agrees with the report.

The bar can show two more things:

- **"N unresolved"** means a rule examined this thing and could not decide. That is neither a pass
  nor a fail. The message says what was missing, and supplying it often clears it.
- **"N rule(s) could not run"** means some selected rules stopped on the whole design before they
  evaluated anything. Hover to see which and why.

Read the wording as well as the number:

- Before you press Run, the bar says "not checked yet", not "no findings". A half-finished run reads
  as a floor, such as "2 so far".
- The count covers only the selected rules, and only findings whose subject is that entity. A rule
  about the whole design never shows there.
- A rule that compares two pins files its finding under one of them. The other pin looks quiet. The
  finding's message shows the other pin as a chip you can click.

An entity view tells you where to look. It says nothing about whether anything is fine.

## Understand a rule

Each rule ships with an explainer of what it looks for and why it matters electrically. The viewer
shows it beside the finding, and the [rule catalog](../../reference/rules/) lists them all. Your team
can add house rules. [Naming conventions](../naming-conventions/) needs no code, and
[interface profiles](../interface-profiles/) give a rule per requirement of a bus.

Every card has the same shape. It says what the rule checks, why it matters, and what its silence
means. Read that last part before you trust a green result.

<details>
<summary><strong><code>cap-voltage</code></strong>, a capacitor's rating against the rail it sits on</summary>

{{ includeCard "content/reference/rules/cap-voltage.md" }}

</details>

A rule that could not evaluate never reports a pass. It reports not-applicable, needs-data,
needs-config or inconclusive, and names what was missing.

## Gate a build

`--fail-on <severity>` exits non-zero when any finding sits at or above the threshold:

{{ agniRun "content/guide/runs/gate-severity.yaml" }}

and its passing twin:

{{ agniRun "content/guide/runs/gate-severity-clean.yaml" }}

Severity says nothing about rules that never ran. Suppose a design's datasheet corpus moves. Its
rules can no longer evaluate, so they produce no findings, and the gate stays green.

`review` gates on whether items were answered:

```
agni review boards/gateway --checklist review --fail-on-outcome fail
agni review boards/gateway --checklist review --min-answered 13
```

| Count | Includes | Leaves out |
|---|---|---|
| answered (`--min-answered`) | `pass`, `fail`, `provisional`, `computed-n/a` | everything else, such as an item whose inputs are gone |
| covered (printed) | every item but `not-automated` | `not-automated` only |

Both gates are off by default. A tripped gate exits `2`, and a failed run exits `1`. The
[`review` reference](../../reference/cli/review/) has the full vocabulary.

## The HTML report

`agni check --format html > report.html` writes one page. It shows what each rule looked at, what it
concluded, and what to do about the failures.

    agni check --format html \
      --server http://localhost:8080 \
      --mount board=. mount://board/design.kicad_sch > report.html

Rules with something to act on come first, expanded. Rules that cleared everything collapse to one
line, so three problems among two thousand passes show at the top.

A design that declares an IO map gets a section per device ahead of the rules. Each declared pin
gets a row with its function, its net, the route to the far end and each IO-map rule's outcome
([Design intent](../design-intent/#reading-the-map-one-pin-at-a-time)).

`--query-sets` adds the project's query sets from `queries/` after the rules, answered over the same
read as the checks. Each renders as `agni query --set <name> --format html` would. A project with no
sets gets the checks alone and a note on stderr (agni issue 1190).

    agni check --format html --query-sets designs/demo-board -o combined.html

Some rules report violations without saying what they examined. Their rows read "absence here is
not evidence of correctness".

The page needs no JavaScript and loads nothing from the network. You can email it, commit it or open
it from a `file://` path.

### Links back into the viewer

The report links each row into a running viewer, and it emits a link only when the link will work.
`--server` says where the viewer is:

```mermaid
flowchart TB
    A["--server url"] --> M{"mount declared<br/>with --mount or agni.yaml?"}
    M -->|"no, minted for this run"| N["no links,<br/>reason printed"]
    M -->|yes| Q{"server's mount table"}
    Q -->|"same root"| L["links"]
    Q -->|"different root"| N
    Q -->|"no answer"| U["links,<br/>marked unverified"]
    S["--server self"] --> L
```

`--server self` reads the design and serves it in one process, so a minted mount links as well as a
declared one. It blocks until Ctrl-C, because its links work only while it runs. `agni open <design>`
serves the board and prints the matching `agni check --mount … --server …` line, so you need not
assemble it by hand.

Each link carries:

- **the design's declared entry and its identity.** The identity is a hash over every file in the
  folder that holds the entry, so editing a sub-sheet or the board changes it. Pointing `check` at
  the folder, at a companion or at the entry file gives the same link. On open, the viewer compares
  the identity before it draws. A match is silent. A verdict id still resolves on an edited design, so different bytes get a
  banner that the highlight may be about a different net. A file the server could not hash gets a weaker banner of its own.
- **the rule and the verdict's subjects**, as `rule=` and `subject=` in `--subject`'s spelling. The
  viewer then runs that one rule on those subjects. `part:MPN` lights every instance of the part, and
  `design:NAME` opens with nothing lit. A link without these hints still opens the verdict by running
  the whole rule. So does a link whose design changed too much for the scoped answer.

### Hierarchical designs

The EDIF reader reads a hierarchical `.edn`'s top cell and skips the sub-cells it places. Every count
on the page then covers the top level alone. The check report and the checklist page say so in their
header, in the sentence the CLI prints on stderr:

    hier.edn is hierarchical and only its top cell was read. 1 sub-cell holding 1 instance was not extracted (SUB: 1). Counts and checks cover the top cell alone.

- It names the five largest skipped cells and totals the rest.
- The list travels with the run (`CheckDesignResponse.unexpanded_hierarchy`, and the results
  document's `design` record), so a report saved later from the viewer says it too.
- `--flatten-hierarchy` (`Snapshot.flatten_hierarchy` on the wire) reads the whole schematic, and
  the line goes away. A block that places itself keeps the line, because the walk stops there.
- Markdown and text output have no header, so only the stderr note says it.
- A `--remote` check or review prints the same note from the server's result (agni issue 1887).

## Save a report from the viewer

Once every selected rule has run, the checks panel offers these. None of them runs anything again.
The engine renders the run the panel holds, through the same code as the CLI.

| Button | Downloads | Same as |
|---|---|---|
| **Save report** | the HTML report (`RenderCheckReport` rpc) | `agni check --format html` |
| **Save JSON** | the results document, which names the engine build | `agni check --results-out`, re-rendered later by `agni results` |
| **Save CSV** | `<design>.findings.csv` and `<design>.verdicts.csv` (`Tabulate` and `Encode` rpcs) | `agni check --format csv`, with and without `--verdicts` |
| **Review** panel's **Save report** | `<design>.agni-review.html` (`RenderReviewReport` rpc) | `agni review --format html` |

- A saved file and the CLI's differ only in when they were written and in how each names the design.
- The CSV guards any cell a spreadsheet would read as a formula. Its rows follow the panel's rule
  order, which can differ from the CLI's.
- The **Tables** panel shows the same run as tables before you save, one tab per table, and saves
  the one on screen.
- The review page lists the checklist's items in the manifest's order, with each item's findings.
  Each finding links to its source verdict. A finding from a rule with no considered set, such as a
  query with no domain, has no link.

On the browser-only demo the engine runs in the page, so saving a dropped design sends nothing
anywhere. Its rows link back into the viewer you saved from. A design opened from your own files
gets no links, and the page says why. The browser keeps those files only in the tab that opened
them.

## Where to go next

- [Datasheets](../datasheets/) turns on the rules that compare your design against a part's
  real limits.
- [Comparing revisions](../comparing-revisions/) diffs two versions of a design.
- [CLI reference](../cli-reference/) has every flag in one place.
