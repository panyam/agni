---
title: "Datasheets"
description: "Give the tool a part's real limits as data, and it checks every design that uses the part against them."
---

Most rules only need your design. A few also check it against a **part's real limits** from its
datasheet. Transcribe a part's limits once, such as the
{{ explainable "absolute-maximum-rating" "Absolute Maximum Ratings" }} and the operating range, and
the tool compares every design that uses the part against them. See "datasheets as checkable data"
in [Concepts](../concepts/).

{{ includeFile "figures/datasheets-dual-citation.svg" }}

## Load a parameter set

A parameter set is a directory of small text files, one per part. Point `check` at it with
`--datasheets`:

{{ agniRun "content/guide/runs/datasheet-abs-max.yaml" }}

The design drives a `+24V` rail into `U1` pin 1, and U1's datasheet caps VIN at 20V absolute
maximum. The message carries a **dual citation**. The design side names the rail and pin. The
datasheet side names the document, page and table, so you can open page 4 and confirm it.

The design names the part by an MPN on the BOM line or a symbol's MPN and Manufacturer properties.

## What the tool will and will not auto-compare

| The limit is | The tool |
|---|---|
| a plain number (VIN abs-max = 20V), **machine-comparable** | compares it and can fire a finding |
| held under a **text condition** ("20V at 25°C ambient, derate above") | shows it to a human, since applying the {{ explainable "derating" }} is a judgement |
| missing fields a rule needs, **under-specified** | skips the part, and never guesses |

So a partial parameter set makes datasheet rules report nothing rather than something wrong. The
run's last line shows one subject **not considered**. The rule declined to judge it, and did not
pass it, so read that line beside the findings count.

## Confidence and provenance

Each spec value records where it came from. A limit typed in by a person has the highest
confidence. A value extracted from a PDF has a lower confidence and its own page and table citation.
The finding shows this, as in the `(hand, confidence 1)` tail above.

## Where the specs come from

You transcribe the limits you care about, citing the document revision and page. Datasheet facts
are not copyrightable. A pipeline can also extract specs from a PDF, as
[the datasheet layer](../../architecture/datasheet-layer/) describes.

Several vendor sites refuse a download that does not come from a browser. Save the PDFs from a
browser into the folder `DATASHEET_DIR` names.

### Publishing a workbench draft

The datasheets workbench (`agnids serve --corpus <dir>`) keeps what you transcribe as a DRAFT for
one part number. No check reads a draft.

- Opening a datasheet lists the drafts that cite it. New draft starts another, since a family
  datasheet covers several parts.
- The workbench suggests an MPN from the file name, and saves nothing until you confirm it.
- After that every edit saves without validating, so a half-finished transcription is never lost.

```mermaid
flowchart LR
  D["draft<br/>saved on every edit"] --> P{"Publish<br/>validates"}
  P -->|"a problem, or the MPN<br/>already published elsewhere"| D
  P -->|ok| F["mpn.textproto<br/>and corpus.index.json"]
  F --> C["checks read it"]
```

Publish with the workbench's button or with `agnids publish`:

```
agnids publish LM1117 --corpus params/
```

- A draft that fails validation is refused, with every problem listed.
- Publishing is refused when another published file already seeds the MPN, because one MPN in two
  files fails every load.
- The file is `<mpn>.textproto`, with any character outside `A-Za-z0-9._-` replaced by `_`. Its
  text is the same from every build.
- Publishing an MPN again replaces its spec. The draft is kept as the start of the next edit.

Publishing also records the spec in `corpus.index.json`, with its file, a hash, and a generation
that advances on every change. The files are still the source of truth. After a hand edit, rebuild
the index, and let CI catch an edit that skipped it:

```
agnids index params/
agnids index params/ --check
```

### Merging a pin-mux table

A team allocating an MCU's pins often keeps its pin-mux table as its own file. `agnids merge-mux`
merges it into the part's published spec, so the corpus keeps one file per MPN.

The table is a part spec in YAML holding only pins. agni reads no spreadsheet, so a team generates
this file, and the format below is the converter's contract. An unknown key fails with its line. A
pin lists its functions under `alternates`, and its designators when the table prints them:

```yaml
mpn: KW47
pins:
  - name: PTB3
    numbers: [{package_ref: 48qfn, number: "1"}]
    alternates: [{name: PTB3}, {name: LPUART1_RX}, {name: TPM1_CH3}]
  - name: PTB5
    alternates: [{name: PTB5}, {name: LPI2C1_SCL}, {name: I3C0_SCL}]
```

```
agnids merge-mux kw47.pin_mux.yaml --corpus params/
```

A table pin joins a published pin by `id`, else by a shared designator, else by name. It adds the
table's alternates and skips names the pin has, so merging twice changes nothing. A revised table
that drops a function needs `--replace`. It swaps in the table's alternates:

```
agnids merge-mux kw47-rev-b.pin_mux.yaml --corpus params/ --replace
```

- A joined pin keeps its published name, provenance and id, because the spec's parameters point at
  the id.
- A table pin that joins nothing is added. It then needs its own `prov` and a `docs` entry, as any
  published pin does.
- A part not yet in the corpus is published from the table alone.
- The merged spec is validated as `agnids publish` validates a draft, and replaces the part's file.

The merge is refused when:

- a row's pin is ambiguous, such as `NC` printed on several pins. Give that row the published pin's
  `id`.
- the table names a different part, or reuses a document or package id for something else.
- the table carries parameters. A part's limits belong in its published spec, and a merge must not
  override them.

### Serving a shared corpus

agni reads datasheet facts only through a datasheet service (agni issue 2523). A project names its
services under `datasheets:`.

{{ includeFile "figures/datasheets-corpus-layers.svg" }}

Services in one list merge by parameter. A later service fills a value an earlier one lacks for a
part, and the earlier one's value wins where both have one (agni issue 2706). The project's list
and `--datasheets` never merge with each other. A part the project's services have is read from
them alone. So keep a seeded folder and the workbench it feeds in the same list. With the folder in
the project's `datasheets:` and the workbench on `--datasheets`, a value published for a part the
folder has never reaches a check.

- A folder beside `project.yaml` is written `file://./params`. agni starts `agnids params serve`
  over it, so the folder must be on the machine that runs agni.
- A corpus shared across projects is served once by `agnids serve --corpus <dir>`, and `agni serve
  --datasheets <url>` reads through it. It answers from its index, and builds the index at start
  when it is missing or stale. With no workbench build, it serves the API alone.
- A shared corpus can also live as records in agni's `--store`, through `agnids serve --store` and
  `agnids params serve --store`. `agnids corpus import` and `agnids corpus export` move a folder in
  and out, as [the datasheet layer](../../architecture/datasheet-layer/) describes under "The
  corpus in --store".

```
agnids serve --addr :8090 --corpus params/
agni serve --mount boards=~/boards --datasheets http://localhost:8090
```

A team's folder of `*.textproto` specs is already a corpus, and an optional `index.yaml` beside them
is the listing. Copy the folder in and index it:

```
aws s3 sync team-sheets/ s3://agni/datasheets/
agnids index s3://agni/datasheets
```

- `agnids index` validates every spec, refuses two files claiming one MPN, and checks any listing.
  A failure names the file and leaves the old index in place.
- Without a listing, a part with no spec reads as missing, with no datasheet named (agni issue
  2536).
- A spec published while servers run reaches requests within a few seconds. The server re-checks
  the index generation.
- An unreachable corpus fails the check with an error naming it.
- A file edited behind the index is refused until `agnids index` runs or the server restarts.

`agnids params serve <corpus>` is the read side, with no workbench. It serves `PartSpecService` and
`DatasheetListingService` over a folder or a bucket prefix such as `s3://<bucket>/<prefix>`. It has
no sign-in, so it listens on localhost unless `--addr` says otherwise, and a team's chart runs it as
the read pods. `agnids params listing <index.yaml>` prints a listing's rows as the JSON the
workbench's `PutListing` takes.

```
agnids params serve examples/properties-project/params
agni serve --mount boards=~/boards --datasheets http://127.0.0.1:8090
```

A project's own `datasheets:` sit over the shared corpus, part by part. The project answers for
every MPN it seeds, and the shared corpus answers for the rest.

- A project pushed to a server, a design sent with `--remote`, and the browser engine leave a
  `file://` folder out. They say so in a note and read the server's corpus.
- Every citation names its corpus, `project` or `shared`. The terminal marks a shared value
  "(shared corpus)".

#### A value nobody has published yet

Picture a board with an LM1117 on a 16 V rail, and a corpus that holds LM1117's datasheet but no
spec. Before each check, `agni serve` asks the corpus for every symbol its rules read, such as VIN.
With `--recipes`, agnids looks for the value in the datasheet's doc-IR. The corpus's `index.yaml`
lists each document:

```
documents:
  - pdf: ti/LM1117.pdf
    kind: datasheet
    source_url: https://www.ti.com/lit/ds/symlink/lm1117.pdf
    covers: [LM1117]
    variants: [LM1117]
```

```
agnids serve --addr :8090 --mount ds=~/datasheets --documents-mount ds --corpus params/ --recipes recipes/
```

A part matches a row by one of its `variants`, the ordering codes a BOM carries. `covers` never
match, since a near-miss part number is a different part. The documents-mount flag names the mount with
the PDFs.

A value found this way is a candidate. TI prints "over operating free-air temperature range" over
its ratings tables, and agni cannot prove that note changes nothing. So the check reads as blocked,
and the review lists LM1117, the symbols and the datasheet to open. Confirm the value in the
workbench and publish it, and the next check judges the part. A server with no PDFs, such as
`agnids params serve`, derives nothing and names each part's `source_url`.
`examples/datasheet-resolve` walks this case end to end.

The workbench's Not extracted section lists what the recipes left out of the open datasheet, such
as a table no recipe classifies, grouped by kind. A gap on a table opens that table's page. A
server without `--recipes` says it runs none.

### Approved alternates

Say Jetson's 100 nF cap is Murata's GRM155R61H104KE14D, and the team also approves Samsung's
CL05B104KB5NNNC for it. A check then judges the cap against both makers' entries, and passes it
only when both pass (agni issue 2503):

```yaml
approved_parts:
  - part_number: GRM155R61H104KE14D
    sources:
      - {mpn: GRM155R61H104KE14D, manufacturer: Murata}
      - {mpn: CL05B104KB5NNNC, manufacturer: Samsung}
```

- A placement takes the entry whose `part_number` is its BOM line's team number, read from the
  mapping's `part_number_column`, or its own part number.
- List the part the design names among `sources` too, since the placement is judged against the
  sources alone.
- A failure names the alternate whose figures fail. An alternate the corpus has no entry for is
  listed as a part to seed.
- A BOM line that names only the team number is judged against its approved part.
- The class a part reads as comes from the number checks join on, the BOM's before the schematic's.

On a server the list is a part list, `partLists/<id>`, and a design's read config names one.
`agni config push` writes a project.yaml's `approved_parts:` into it, and the list's page edits each
part through a draft (agni issue 2677).

### The parts your boards need

Say a team keeps twenty boards on a server and seeds the corpus by hand. `ListDatasheetWork` on
`DesignService` lists the parts those boards need facts for, most-blocking first (agni issue 2578).
Each item names the part, the symbols, the checks it blocks and the boards that place it.

```
curl -X POST -H 'Content-Type: application/json' -d '{}' \
  http://localhost:8080/agni.v1.webapi.DesignService/ListDatasheetWork
```

Only each series' latest revision counts, unless the request sets `all_revisions`. A part leaves the
list once the corpus has a spec for it. The server needs `--store` to keep the lists and
`--datasheets` to judge the parts.

### Pushing a datasheet

Say a team runs agni on a cluster, and someone downloads the TXB0104's datasheet. They create it on
the workbench, then push its pages. pdf2doc reads the pages on their machine (agni issue 2577):

```
agnids datasheets create txb0104.pdf --remote https://ds.example --mpn TXB0104PWR --mpn TXB0104RGYR \
  --cover TXB0104 --maker "Texas Instruments" --source-url https://www.ti.com/lit/ds/symlink/txb0104.pdf
agnids push https://ds.example/datasheets/<sha256> txb0104.pdf --remote https://ds.example
```

- Create makes the datasheet, sends the PDF, and prints its URL. Running it again changes nothing.
- `--no-pdf` keeps the PDF on your machine, for a vendor whose licence forbids a server copy.
- Push reads 20 pages at a time (`--pages-per-run`) and sends only pages the server lacks.
  `--pages 1-20` and `--pages 21-45` can run on two machines at once.
- A gap such as 21-29 is normal, and the workbench marks it as not extracted yet.
- A server with `--auth tokens` asks for `AGNI_TOKEN` or the token `agni login` kept.

The workbench needs `--store`, `--uploads` and `--answers-store`, with agni serve's values. The pages
go in agni serve's parts store. The Helm chart passes `serve.answers_store` to the workbench when it
is a bucket.

### Opening the workbench on a part

The workbench at `/datasheets/` opens on "Which part?" (agni issue 2578).

- **Find a part or datasheet** searches pushed datasheets, the listing, published specs and drafts.
  Each result shows whether the part has a spec, a draft, only a datasheet, or nothing.
- **Parts your boards need data for** shows `ListDatasheetWork`. A row opens
  `/datasheets/resolve/<mpn>/<symbol>`.
- In the viewer's Parts panel, with `agni serve --workbench-url` set, a part's MPN opens its
  document, and a parameter's citation opens `/datasheets/resolve/<mpn>/<symbol>?page=<n>` at the
  cited page.
- Below are the drafts and pushed datasheets, each with "Pages X of N extracted".
- **Add a datasheet** hashes the PDF in the browser, creates the record without sending the PDF,
  and prints the push command. The browser hashes only on https or localhost.

```
agnids push https://ds.example/datasheets/<sha256> txb0104.pdf --remote https://ds.example --pages 1-50
```

A datasheet's page lists its extracted pages, such as "Pages 41 of 50 extracted: 1–20, 21–29 (not
yet), 30–50". An extracted page shows its regions, and Upload pages prints one `agnids push` per
missing run. The side panel lists the facts citing the datasheet. A request whose `Accept` does not
name `text/html` gets the record as JSON, as does `?format=json`.

### Reading a PDF on the server

Say someone attaches the TXB0104's PDF on its datasheet's page and has no pdf2doc on their machine.
The page asks the server to read the pages, and shows "Queued to be read on the server", then
"Reading pages on the server: 40 of 212" (agni issue 2577). A process run with
`--role prepare` reads them:

```
agnids serve --role prepare --pdf2doc "python3 datasheet/tools/pdf2doc/pdf2doc.py" \
  --store postgres://agni@db/agni --uploads s3://agni/files --answers-store s3://agni/answers
```

- It answers only `/healthz`, and looks for work every `--prepare-every`, 10 seconds by default.
- `--role both` serves the workbench and reads pages in one process, for one machine.
- The default role, `serve`, never reads a PDF, and the chart runs that role alone.
- `agni operations list` shows each reading as a `prepare-datasheet` operation.

### Transcribing a pushed datasheet

A pushed datasheet's page offers **Transcribe values** once it has a PDF or a page read (agni issue
2595). It opens the workbench at `/datasheets/<sha256>/transcribe`, with propose, accept and drafts
as on a mounted PDF. A draft started on a mounted copy of the same PDF shows here too, since both
cite the PDF's hash. With no PDF kept, each page shows its text on a blank sheet.

A resolve link such as `/datasheets/resolve/FUSB302BMPX/VBUS` opens the pushed datasheet that names
the part when the listing opens nothing. With none, it links **Add a datasheet** with the part
filled in, and drops "Pick its PDF in the tree" when no folder is mounted.

A checklist item in the viewer's Review panel lists the parts its rules lacked a datasheet value
for, whatever its outcome, each linked to its resolve page (agni issue 2507).

## Where to go next

- [Checks and reports](../checks-and-reports/) walks through reading a report, and these findings
  read the same way.
- [CLI reference](../cli-reference/) lists `--datasheets` and the other flags.
