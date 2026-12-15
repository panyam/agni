---
title: "Datasheets"
description: "Give the tool a part's real limits as data, and it checks every design that uses the part against them."
---

Most rules only need your design. A few can also check it against a **part's real limits**
from its datasheet, once you give the tool those limits as data. This page turns that on.

Transcribe a part's limits once (the
{{ explainable "absolute-maximum-rating" "Absolute Maximum Ratings" }}, the operating range)
into a small file, and the tool compares every design that uses the part against them. See
"datasheets as checkable data" in [Concepts](../concepts/).

## Load a parameter set

A parameter set is a directory of small text files, one per part, each holding that part's
specs. Point `check` at it with `--datasheets`:

{{ agniRun "content/guide/runs/datasheet-abs-max.yaml" }}

In that finding, the design drives a `+24V` rail into `U1` pin 1, whose datasheet caps
VIN at 20V absolute maximum. The message carries a **dual citation**, your design side
(the rail and pin) and the datasheet side (document, page, and the exact table). You can
open the datasheet to page 4 and confirm it.

For the tool to match a datasheet to a placed part, the design has to name the part, either with an
MPN on the BOM line or with a schematic symbol's MPN/Manufacturer properties.

## What the tool will and will not auto-compare

The tool is deliberately conservative about when it compares a number automatically.

- A limit stated as a plain number the tool can act on (VIN abs-max = 20V) is
  **machine-comparable** and can fire a finding.
- A limit that only holds under a **text condition** the tool cannot evaluate ("20V at 25°C
  ambient, derate above") is shown to a human rather than auto-compared, because applying that
  {{ explainable "derating" }} is a judgement rather than a comparison.
- A part whose spec is missing the fields a rule needs is **under-specified** and is skipped,
  not guessed.

So an empty or partial parameter set makes datasheet rules report nothing rather than report
something wrong. With no data, a rule has nothing to compare, and every other tier works the same
way.

That shows up in the last line of the run above. One subject was considered and one was
**not considered**. The rule declined to judge the second subject, and it did not pass it. A
findings report on its own cannot tell you which of the two happened, so read that line alongside
the count.

## Confidence and provenance

Each spec value records where it came from and how much to trust it. A limit typed in by a
person reads as the highest confidence. A value extracted automatically from a PDF carries a
lower confidence and its own page/table citation. The finding message surfaces this (the
`(hand, confidence 1)` tail above), so a reviewer can weigh a machine-extracted limit
differently from a hand-verified one.

## Where the specs come from

You author a parameter set by transcribing the limits you care about (facts from a datasheet
are not copyrightable, so cite the document revision and page). A separate pipeline also extracts
specs from a PDF automatically, and [the datasheet layer](../../architecture/datasheet-layer/)
covers it. Either way, the result is a set of small per-part files, and this page loads them.

Getting the PDFs is usually the slow part. Several vendor sites refuse a download that does not come
from a browser: one times out, one answers 403, and two return a bot-check page instead of the file.
Save the PDFs from a browser into the folder `DATASHEET_DIR` names, and the datasheet tooling reads
them from there.

### Publishing a workbench draft

The datasheets workbench (`agnids serve --corpus <dir>`) keeps what you transcribe as a DRAFT for
one part number, in the corpus store beside the published specs. Opening a datasheet lists the
drafts that cite it, one click apart, and New draft starts another, since a family datasheet covers
several parts. The workbench suggests an MPN for a new draft from the file name, and nothing is
saved until you confirm or edit it. After that, every edit saves, without validating, so a
half-finished transcription is never lost. No check reads a draft.

Publishing is the step between the two, the workbench's Publish button or `agnids publish`. It
validates the draft, refuses one that fails (listing every
problem), and refuses when another published file already seeds the same MPN, since one MPN in two
files fails every load. Otherwise it writes `<mpn>.textproto`, with any character outside
`A-Za-z0-9._-` replaced by `_`, and its text is the same from every build. Publishing an MPN again
replaces its earlier published spec, and the draft is kept, as the start of the next edit.

```
agnids publish LM1117 --corpus params/
```

Publishing also records the spec in the corpus's index, `corpus.index.json`, which maps each MPN to
its file and a hash of what was validated, under a generation that advances on every change. The
files are still the source of truth. After editing a published spec by hand, rebuild it, and let a
corpus repository's CI catch an edit that skipped the rebuild:

```
agnids index params/
agnids index params/ --check
```

### Merging a pin-mux table

A microcontroller's pin-mux table often already exists as a file of its own, transcribed from the
reference manual by the team allocating its pins. `agnids merge-mux` merges one into the spec the
corpus publishes for that part, so the corpus keeps one file per MPN and nobody has to merge the
table into the spec by hand.

The table is written as a part spec in YAML holding only pins, with a published spec's field
names. Agni reads no spreadsheet itself, so a team usually generates this file from its own
spreadsheet. The format below is the contract for that converter. A key that is not a field name
fails with its line, so a converter's mistake surfaces on the first merge. A pin lists every
function its mux table gives it under `alternates`, and names its designators when the table prints
them:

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

Each pin in the table joins one published pin. The join matches by `id`, else by a designator both
pins have in one package, else by name. A joined pin adds the table's alternates to the ones it
already lists, skipping a name it has, so a part whose functions are split across two tables can be
merged from each in turn, and merging the same table twice changes nothing. Adding never removes
anything, though, so when a revised table drops a function, merge the revision with `--replace`,
which takes the table's alternates in place of the pin's own:

```
agnids merge-mux kw47-rev-b.pin_mux.yaml --corpus params/ --replace
```

A joined pin's name, provenance and id are kept as published, because the spec's parameters point at
the id. A table pin that joins nothing is added, and then needs its own `prov` and a `docs` entry
for `prov` to cite, as any published pin does.

The merge is refused when it cannot tell which pin a row means. A name such as `NC` is one case,
because the part prints it on several pins, so give that row the published pin's `id`. It is also
refused when the table names a different part, or reuses a document or package id for something
else. The merged spec is validated before anything is written, exactly as `agnids publish` validates
a draft, and replaces the file that already seeds the part. A part not yet seeded in the corpus is
published from the table alone. A table carrying parameters is refused, because a part's limits
belong in its published spec and a merge should not be able to override them.

### Serving a shared corpus

agni reads datasheet facts only through a datasheet service (agni issue 2523). A project names its
services under `datasheets:`. A folder beside its `project.yaml` is written `file://./params`, and
agni starts `agnids params serve` over it and reads it as a client, so the folder must sit on the
machine that runs agni. A corpus shared across projects is served once: `agnids serve --corpus
<dir>` answers lookups from its index, reading only the parts asked for, and `agni serve
--datasheets <url>` reads through it. It indexes the corpus at start when the index is missing or stale, and serves the API
alone when there is no workbench build, so a deployment that only publishes specs needs none.

```
agnids serve --addr :8090 --corpus params/
agni serve --mount boards=~/boards --datasheets http://localhost:8090
```

A team's existing folder of specs is already a corpus. Its `*.textproto` files are the published
specs, and an `index.yaml` beside them is the listing, which is optional. To bring it into a corpus
a server reads, copy the folder in and index it:

```
aws s3 sync team-sheets/ s3://agni/datasheets/
agnids index s3://agni/datasheets
```

`agnids index` validates every spec, refuses two files claiming one MPN, and checks the listing
when there is one. Any failure names the file and leaves the old index in place, so a running server
keeps serving what it served. A server started after the copy indexes the corpus itself, so a
restart works too. Without a listing, a part with a spec is judged as usual. A part with no spec then
reads as missing, with no datasheet named to open (agni issue 2536).

Each request fetches its design's parts in one batch. Suppose a spec is promoted into the corpus
while both servers run. Requests see it within a few seconds, with no restart, because the server
re-checks the index generation. If the corpus cannot be reached, a check fails with an error naming
it rather than treating every part as unseeded. Suppose instead someone edits a file behind a
running server's index. The server refuses that file until `agnids index` is run over it, or the
server restarts. Serving an unvalidated file would hand out a spec nobody checked.

#### A value nobody has published yet

Picture a board with an LM1117 on a 16 V rail, and a corpus that holds LM1117's datasheet but no
spec for it. Before each check, `agni serve` asks the corpus for every datasheet symbol its rules
read, such as VIN. With `--recipes`, agnids looks for the value in the datasheet's doc-IR. The
corpus's `index.yaml` lists each document, one row per document, with the ordering codes it names:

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

A part matches a row by one of its `variants`, the ordering codes a BOM carries. The `covers`, the
designations printed on the sheet, never match, since a near-miss part number is a different part.
The documents-mount flag names the mount that holds the PDFs at their `pdf` paths.

A value found this way is a candidate. TI prints "over operating free-air temperature range" over
its ratings tables, and agni cannot prove that note changes nothing, so the value waits for you.
The check reads as blocked rather than passing, and the review lists LM1117, the symbols it
needed and the datasheet to open. Once you confirm the value in the workbench and publish it, the
next check judges the part. A part `index.yaml` does not list is listed too, as one nothing
could look up. A server that mounts no PDFs, such as `agnids params serve`, derives nothing, and names
each listed part's `source_url` as the datasheet to open. `examples/datasheet-resolve` walks the LM1117 case end to end.

`agnids params serve <corpus>` is the datasheet service's read side, with no workbench. It serves a
corpus over `PartSpecService` and `DatasheetListingService`, and agni reads it with `--datasheets`.
The corpus is a folder, or a bucket prefix such as `s3://<bucket>/<prefix>`. A corpus with a
`corpus.index.json` answers at its generation and reloads when it moves, and one without answers at
generation 1. It has no sign-in, so it listens on localhost unless `--addr` says otherwise, and a
team's chart runs it as the read pods. `agnids params listing <index.yaml>` prints a listing file's
rows as the JSON the workbench's `PutListing` takes.

```
agnids params serve examples/properties-project/params
agni serve --mount boards=~/boards --datasheets http://127.0.0.1:8090
```

A project's own `datasheets:` sit over the shared corpus, part by part. The project's spec answers
for every MPN it seeds and the shared corpus answers for the rest. A project pushed to a server, a
design sent with `--remote`, and the browser engine leave a `file://` folder out, say so in a note,
and read the server's own corpus. Every
datasheet citation says which corpus it came from: a verdict's citation carries `corpus` as
`project` or `shared`, the terminal marks a value from outside the project as "(shared corpus)", and
the params panel shows each spec's corpus. A project that wants a part judged only by its own
numbers seeds that part.

### The parts your boards need

Say a team keeps twenty boards on a server and seeds the corpus by hand. `ListDatasheetWork` on
`DesignService` lists the parts those boards need facts for, with the parts that block the most
checks first (agni issue 2578). Each item names the part, the symbols the checks asked for, the
checks it blocks and the boards that place it. Only each series' latest revision counts, unless the
request sets `all_revisions`, and a board you can't open adds nothing. A part leaves the list at the
next read once the corpus has a spec for it.

```
curl -X POST -H 'Content-Type: application/json' -d '{}' \
  http://localhost:8080/agni.v1.webapi.DesignService/ListDatasheetWork
```

The server makes each board's list when it prepares the board, so a server needs `--store` to keep
the lists and `--datasheets` to judge the parts against.

### Pushing a datasheet

Say a team runs agni on a cluster, and someone downloads the TXB0104's datasheet. They create it on
the workbench, then push its pages, which pdf2doc reads on their machine (agni issue 2577):

```
agnids datasheets create txb0104.pdf --remote https://ds.example --mpn TXB0104PWR --mpn TXB0104RGYR \
  --cover TXB0104 --maker "Texas Instruments" --source-url https://www.ti.com/lit/ds/symlink/txb0104.pdf
agnids push https://ds.example/datasheets/<sha256> txb0104.pdf --remote https://ds.example
```

Create reads the PDF's hash and page count, makes the datasheet, sends the PDF, and prints the
datasheet's URL. Creating it again prints the same URL and changes nothing. `--no-pdf` keeps the PDF
on your machine, for a vendor whose licence forbids a copy on the server. The datasheet then keeps
the source URL, and its pages are still served.

Push reads 20 pages at a time, which `--pages-per-run` changes, and sends only the pages the server
lacks. `--pages 1-20` reads a range, so two machines can push `1-20` and `21-45` at once. Pushing a
range again sends nothing. A datasheet with some pages read is normal, gaps included. The workbench
lists the runs read in page order, marks a gap such as 21-29 as not extracted yet, and shows its
pages with no regions. A server started with `--auth tokens` asks for
`AGNI_TOKEN` or the token `agni login` kept, as publishing a spec does.

The workbench needs `--store`, `--uploads` and `--answers-store`, the values agni serve takes. The
pages go in agni serve's parts store, and agni serve's sweep keeps them. The Helm chart passes
`serve.answers_store` to the workbench when it is a bucket.

### Opening the workbench on a part

The workbench at `/datasheets/` opens on "Which part?" (agni issue 2578). Type a part number, a
maker or a title into "Find a part or datasheet". The search reads the pushed datasheets, the corpus
listing, the published specs and every draft, so it finds a part no board carries too. Each result
says the part's state: a published spec, a draft with who saved it last and when, a datasheet pushed
or listed with no spec yet, or no datasheet. A result opens the part's pushed datasheet, else its
listed document, else `/datasheets/resolve/<mpn>`.

"Parts your boards need data for" lists the parts agni's stored designs need datasheet facts for,
with the symbols needed, the checks they block and the boards. A row opens
`/datasheets/resolve/<mpn>/<symbol>` for its first symbol. agni answers the list through
`DesignService.ListDatasheetWork`, from the latest revision of each series, and All revisions adds
the older ones. A workbench served with no agni beside it says no boards report needs yet. Below it are the drafts and the pushed datasheets, each with "Pages
X of N extracted" and whether the server keeps its PDF. Browse files shows the mounted folders'
tree.

Add a datasheet makes one without sending the PDF. Pick the PDF on your machine. The browser reads
its SHA-256 and page count, and Create datasheet sends those with the part numbers, maker, title and
source URL. The page prints the datasheet's URL and the command that fills it:

```
agnids push https://ds.example/datasheets/<sha256> txb0104.pdf --remote https://ds.example --pages 1-50
```

Split the range to push from several machines at once. Creating needs the permission publishing
does, and the page shows the server's refusal when a caller lacks it. The browser hashes a file only
on an https page or localhost.

A datasheet's URL opens its page in a browser. The header names its parts and lists its pages, such
as "Pages 41 of 50 extracted: 1–20, 21–29 (not yet), 30–50", and the page walks every page number.
An extracted page shows its regions, and a page not extracted yet shows the PDF alone. While pages
are missing, Upload pages prints one `agnids push` command per run of them, with the datasheet's
URL and the PDF's file name filled in, since this version can't upload pages from the browser. The side
panel lists the facts citing the datasheet, from published specs and drafts, each opening its page
and region. When the server does not keep the PDF, the page says so, links the source URL, and still
draws each extracted page's text and regions. Attach PDF sends the PDF only when its SHA-256 is the
datasheet's. A curl of the same URL, or any request whose `Accept` does not name `text/html`, gets
the record as JSON, and so does `?format=json`.

## Where to go next

- [Checks and reports](../checks-and-reports/) walks through reading a report, and these findings
  read the same way.
- [CLI reference](../cli-reference/) lists `--datasheets` and the other flags.
