---
title: "Datasheet layer"
description: "How a part's datasheet becomes data a checker can compare a design against: the parameter and document contracts, the derivation that fills them, the demand-driven scheduling model, and the join into checks."
---

A datasheet is close to a type definition that also carries runtime limits. It states what a part is
(an LDO, an N-channel FET) and the envelope inside which it behaves as specified. This layer turns
that document into data a rule can compare a design against.

![the datasheet layer end to end]({{.Site.PathPrefix}}/static/images/datasheet/layer-stack.svg)

| | What it models | Populated by |
|---|---|---|
| **parameter-IR** | one extracted parameter with its conditions, limit kind, provenance | derivation, or a human |
| **doc-IR** | a source PDF as pages, tables, figures, text blocks | a document parser (docling today) |
| **derivation** | the deterministic function from document to parameter set | `datasheet/derive` |
| **resolution** | which parameters to extract, and when | the scheduler below, which asks for what the rules read |
| **the join** | parameter set to design, by part identity | `check.Model`'s params tier |

Each contract has one schema and many producers. [Ingestion](../ingestion-and-ir/) uses the same
pattern for format readers. The engine reads the parameter contract and nothing else in this layer.
Rules, relations and reviews see a PartSpec through `core/param`, and never import the document
contract, the derivation or the workbench. So a hand-typed spec and a derived spec are the same
input. C34 holds that line with a dependency test, and the extraction side lives in its own module,
`datasheet/` (agni issue 744).

## The parameter contract

"RDS(on) = 3.5 Ω" is not a fact about a part. The fact is "RDS(on) max 3.5 Ω at VGS = 10 V,
ID = 0.22 A, TJ = 25 °C, pulse-tested". The schema makes the shorter form impossible to hold without
noticing.

| Feature | What it prevents |
|---|---|
| **`RangeValue` has no bare-scalar form**, only a min/typ/max triple with explicit presence | "max only" (an abs-max row), "typ only" (uncharacterized), and "min/max" (an ensured band) collapsing into a lone number |
| **`LimitKind` is an enum** of `ABSOLUTE_MAX` (stress), `RECOMMENDED_OPERATING` (functional envelope) and `CHARACTERISTIC` (measured under stated conditions). `UNSPECIFIED` fails validation | A rule treating a stress rating as an operating limit. A rule dispatches on this field |
| **`ConditionCoverage` makes under-specification explicit.** Anything not `COMPLETE` or `UNCONDITIONAL` is under-specified, and `param.UnderSpecified` says so | Comparing against a conditions-stripped value, which produces confident wrong findings |

The first two carry the {{ explainable "absolute-maximum-rating" }} distinction. `Condition` holds
an exact point (`eq`), a range, or a one-sided bound, and always keeps the source text in `raw`.

### Provenance

Every `Parameter` carries a `ParamProvenance`. It names the `SourceDoc` (vendor doc number and
revision), the page, the table or figure as titled, the extraction method, and a confidence in
(0, 1]. Zero confidence is invalid, because review cannot use a value nobody can check against its
page. Hand-encoded rows use `method: "hand"`, `confidence: 1`. `SourceDoc.locator` is corpus-local,
so a customer's datasheets stay inside their own boundary.

**A fixture is not a corpus.** A fixture in `core/param/testdata/` carries a few cited rows for its
tests. A seeded corpus holds the part's whole parameter set and lives outside this repo with its
PDFs. A fixture much larger than its neighbours has probably drifted into a transcribed vendor
table. Anything user-facing uses synthetic parts.

### Verification, and why it expires

Provenance says how a value was produced. `Parameter.verification` records who checked it, when,
and against which revision. A value checked against rev K is not true of rev L, and a stale
verification is worse than none, because readers trust it.

![how a verification state is derived]({{.Site.PathPrefix}}/static/images/datasheet/verification-states.svg)

- `SourceDoc.content_hash` records the revision the corpus holds, and
  `Verification.doc_content_hash` records the one that was checked. `param.VerificationOfIn`
  compares them on every read, so staleness is derived and never stored.
- `unknown` is never folded into `verified`.
- Each parameter is judged against the document it cites, so revising an application note leaves
  rows from the datasheet alone.
- The hash lives on `SourceDoc`, so a check learns whether its evidence is current without I/O (C22).

<details>
<summary>Why the printed revision is recorded too, and why it is display-only</summary>

A hash decides staleness correctly and tells a person nothing. `Verification.doc_revision` is the
document's identity AS PRINTED when it was verified, snapshotted from that day's `SourceDoc.title`.
It turns a flag into a task:

> Re-confirm VDD abs-max: verified against SCES650K, corpus now holds SCES650L, page 4.

It sits on `Verification` rather than `SourceDoc`, and the reason is easy to get backwards. A
re-seed REWRITES `SourceDoc`, hash and title both. That rewrite makes a verification stale. So the
rewrite would destroy a revision recorded on `SourceDoc` at the moment the revision becomes worth
having.
`param.MarkVerified` takes the `SourceDoc` itself rather than a hash and title separately, so the two
are read from one place and cannot disagree. Splitting them would let a caller pin one revision's
hash beside another's printed name. Such a verification goes stale correctly, and then names the
wrong document to the person asked to re-confirm.

**The snapshot must never become a comparison input.** Vendors reissue documents without moving the
printed revision, and move the revision without changing content, so two files stamped "Rev K" may
differ and two differing strings may describe identical bytes. It is not orderable either (K/L/M, but
also 1.0/1.1, A/B, bare dates, "Rev K.1"), so "how many revisions behind" has no general answer.

</details>

<details>
<summary>Who writes a verification, and why hand transcription counts as one</summary>

Hand transcription in the workbench writes one, and so does accepting a proposed candidate there,
since the person saw its quote highlighted on the page first (agni issue 261). The accepted row keeps
the proposer's provenance method, so the corpus still records what found the value. Typing a value
off the page IS a confirmation, and
the layer had always said so implicitly by stamping `confidence: 1.0` on a hand-entered row. It
could not say WHICH revision, so the claim never expired.

`candidate.Accept` takes the opposite posture. It refuses to mark a machine proposal verified, so "a
machine proposed this" never reads as "a person checked this". Hand transcription is on the checked
side of that boundary.

Two consequences follow. First, suppose the corpus has not recorded a document's revision. A
transcription against that document saves UNVERIFIED rather than being refused. Transcribing is
still worth doing, and claiming a confirmation that nothing can invalidate is not. Second,
`SourceDoc.title` is editable in the workbench. Producers fill it with a PART number ("LM1117")
rather than the document number, which the field is specified to carry, and a snapshot of a part
number reads identically before and after a reissue.

The workbench saves a DRAFT. The draft is keyed by its MPN and cites its source datasheets, so a
family datasheet can feed one draft per part. Drafts live in the corpus
(`agnids serve --corpus`, or `--store`) beside the published specs, and opening a datasheet lists the drafts that
cite it. Nothing is written until the author confirms an MPN, so browsing writes nothing. The rest of
the workbench is described in [Web app](../web-app/).

A draft is saved without validation, so work is never lost. No check reads it, because
`folder.LoadSet` loads `*.textproto` only and drafts are `drafts/<MPN>.draft.json`. A draft reaches
the engine through [publishing](../../guide/datasheets/#publishing-a-workbench-draft), with
`PublishDraft` or `agnids publish`. Publishing runs `param.Validate`, refuses a draft that fails,
refuses one naming no manufacturer, since no part would read it (agni issue 2633), writes
`<mpn>.textproto` into the corpus, and records it in the corpus's index. The draft is kept as
the start of the next edit.
Publishing and the index belong to the datasheet service (`datasheet/corpus`), because publishing a
spec is the producer's step, while the engine only reads specs through `core/param` (C34).

</details>

### Comparison semantics

Values, units and symbols are stored as printed, so a seeded row can be checked against its page by
eye. Every comparison goes through three gates, and each one refuses rather than guesses.

{{ includeFile "figures/datasheet-layer-trust-gates.svg" }}

- **A row has three trust states, not two.** A fully captured row can still hold a condition only as
  text. A person can evaluate it beside its provenance, and a machine cannot, so
  `param.MachineComparable` surfaces it and never auto-compares it.
- **A prefixed unit is reduced to its SI base in exactly one place,** `param.InBaseUnit`, and no rule
  holds a scale factor. The spec keeps the printed row, and the extractor returns a converted copy.
  The lookup is a closed vocabulary flattened at init, case-sensitive with no fallback, because `mΩ`
  and `MΩ` differ by nine orders of magnitude. The querying guide's Units section lists each base.
- **A value in an unknown unit reads needs-data, never pass** (agni issue 1686). An extractor that
  returns an empty list makes its rule compare nothing, and the runner scores that as a pass.
- **`core/classify`'s prefix table is not reused.** It reads `M` as mega with case ignored, as IEC
  60062's RKM code does on a schematic value. On a printed unit it inverts three orders of
  magnitude. `TestUnitVocabulariesAgree` holds the two tables together without an import (C17).

Vendor symbols never appear in rule text, because one parameter prints as "VDC", "WV" or "Rated
Voltage" by vendor. A per-corpus alias map behind the join matches `symbol`. An alias set names one
limit on one pair of terminals. Every extractor in `core/check` applies the alias set, the unit, a
stated max and the gates, and only some constrain the limit kind.

| Extractor | Kind constrained | Why |
|---|---|---|
| `SupplyAbsMaxLimits` | `ABSOLUTE_MAX` | it reads what a supply pin can withstand |
| `FetBreakdownLimits` | `ABSOLUTE_MAX` | a datasheet always prints drain-source breakdown as an absolute maximum. The set excludes `VGSS`, a lower rating on other terminals |
| `EsdRatingLimits` | `ABSOLUTE_MAX` | an ESD rating is a maximum survivable stress. It matches the part, and a net counts as IC-protected when a part within the protection radius declares 2 kV or more (`icEsdFloorVolts`) |
| `OutputVoltageLimits`, `OutputCurrentLimits` | no | a regulator states its output as a recommended-operating or characteristic row, and a downstream part sees the max |

<details>
<summary>The refusal that unit conversion replaced, and the five rule families it was silently breaking</summary>

Conversion used to be a refusal. Unlike unit strings were treated as under-specified and skipped, on
the reasoning that conversion at a call site would become a second informal normalization layer. The
refusal shipped a worse failure than the one it avoided.

An extractor that dropped the row left its rule with an empty list. The rule compared nothing and
reported nothing, and the runner scored that as a **pass**. Neither guard caught it, since
`check.Available` saw a params tier attached and the `needs-data` gate saw the symbol seeded.
Milliamps are the ordinary spelling for a sub-amp regulator. A spec transcribed as printed hit this
without doing anything unusual, and five rule families were silently passing designs with genuine
defects.

Conversion became safe by happening in one place rather than by being cautious, so one table lives in
`core/param` beside `UnderSpecified` and `MachineComparable` and every extractor reads through
it. Storage is unchanged, since the spec keeps the printed row and the extractor returns a converted copy,
mirroring `ir.Quantity`'s split on the design side.

</details>

### Pin binding

A parameter can name the pins it applies to. Without that, a part printing one concept on several
terminals with different limits collapses them into one. `PartSpec` carries `pins` and `packages`,
and `Parameter` carries `pin_refs`.

- **The binding key is a spec-local `Pin.id`.** `param.Validate` rejects a parameter bound to an
  undeclared pin, because downstream a dangling binding looks like a rule that reports nothing.
- `pin_refs` narrows the terminal and `applies_to` narrows the variant. Both narrow by conjunction,
  and an empty `pin_refs` means the whole part.
- A pin belongs to the part type. No {{ explainable "reference-designator" }} appears in this
  contract.
- A pin carries `interface`, `signal` and `channel` where its table states them (agni issue 2417),
  so a dual CAN transceiver's CANH1 is `{interface: CAN, signal: CANH}` on channel 1. Each placed
  pin that resolves gets these and its role as datasheet claims in `pin.property`. An override
  by part number and pin name reports through `pin-claims-agree` at info severity.
- A part's output row becomes a volts claim on the net it drives (agni issues 2418 and 2462). For a
  buck with no output pin, the engine follows the switch pin through the inductor and accepts the
  far net when the feedback pin sits on it or one resistor away. `volts-agreement` compares the
  claim with the net's name and intent.

![pin resolution precedence]({{.Site.PathPrefix}}/static/images/datasheet/pin-precedence.svg)

Resolution leads with the pin name and uses the number only to break ties. **A pin number is a fact
about a package, and a datasheet parameter is a fact about the die.** A join keyed on numbers
reports on the wrong pin once a part moves to another body, and looks healthy doing it. The seeded
TXB0104 carries that collision. A spec with no pin data behaves as a part-level spec (C9).

<details>
<summary>What the number is still good for, and the three ways resolution refuses</summary>

The design side reaches a terminal as `Connection{component_ref, pin_ref}` to the section's
`PartType` to an `ir.Pin`, which carries a `name` and a package-relative `designator`. The datasheet
side offers the same two channels.

A name comes off the same pin function table on both sides, so it survives repackaging. But a name
is not unique, and the number repairs that. The two sides spell a subscript differently, so names
compare on `ident.PinName`. It folds a split (`V CCA`, `VCC_A`), KiCad's markup (`VCC_{A}`) and a
pin table's parentheses (`VCC(A)`) to one key. It leaves KiCad's overbar alone, since `~{RESET}` is
a different, active-low pin. A part with several supplies binds each supply row to its pin, and the
per-pin rules then judge each supply against its own range (agni issue 1160). Where no package is
identified, `param.ResolvePin` still uses the number if every declared package agrees (`VCCA` is
number 1 in both the TSSOP and the UQFN) and refuses only where packages genuinely disagree.

Every refusal is a distinct sentinel, so a caller can tell "no pin data at all" (`ErrNoPinData`, the
older-corpus case, fall back to the part-level path) from "ambiguous" (`ErrPinAmbiguous`) from "the
channels contradict" (`ErrPinConflict`).

</details>

### Constraints between two pins

Some requirements hold between two terminals, such as a supply that must stay at or below another.
`PinRelation` holds them on `PartSpec`, since neither terminal owns the relation and `pin_refs`
already means something else. **The bound is a value on the difference, subject minus reference,**
because three of five instances across four vendors carry a non-zero allowance.

| The document says | `difference` |
|---|---|
| `VCCA <= VCCB` | `max: 0` |
| never exceeds by more than 0.5 V | `max: 0.5` |
| at least 1 V higher | `min: 1` |
| within 0.3 V of | `min: -0.3, max: 0.3` |

The bound is signed. `param.PinRelations` returns relations from either end, so a caller reads
`subject_pin_ref` and never assumes its own pin is the subject.

<details>
<summary>Modality and regime, the two fields that stop a bound being misread</summary>

**Modality** is recorded because "shall never exceed" and "should be at least 1 V higher for best
operation" are different claims, and a consumer holding only the numbers cannot tell a defect from a
suboptimality. The vendor's modal verb is the only evidence, and the printed sentence is kept in
`raw` regardless.

**A regime is a `Condition`**, not a new field. Two of the five instances scope their bound, one to
transient behaviour and explicitly not DC, another across power-up, power-down and normal operation.
Those are test conditions in the sense `Condition` already models, down to its `raw` fallback. A
bound recorded without its regime is wrong in both directions, over-applying a transient allowance to
steady state and under-applying a limit that the vendor extended across power-up.

</details>

### What is deliberately absent

A field goes into the contract when a second producer, meaning a second vendor's datasheet, would
populate it.

| Absent | Why |
|---|---|
| Canonical parameter ids and a symbol ontology | `canonical_id` exists and is left empty. An early ontology bakes one vendor's vocabulary in, and comparison needs none of it |
| Curve and graph data | Derating and SOA curves should be designed against real extractor output |
| A verification workflow | Queues and approval gates belong to the pipeline. The contract holds only the outcome |
| Package geometry | `Package` carries an id, the printed name and the orderable-MPN suffix. Land patterns join through the footprint tier |
| More than one `PinRelationKind` | Only `TRACKING` had a second producer. An unpopulated enum member reads as a form that never occurs |
| Power sequencing | A netlist carries no evidence of order in time. The prose goes on `Pin.description` |

### Why proto, and the worked examples

The Go engine, the TypeScript viewer and future extractors share the schema, so it is proto, in
`agni.v1.param` apart from `ir`. Three fixtures are transcribed by hand from the cited revision, and
`param_test.go` and `pins_test.go` assert that all three validate.

| Fixture | What it demonstrates |
|---|---|
| `lm1117.textproto` (TI LM1117 LDO, SNOS412Q) | The three limit kinds on one part: abs-max VIN 20 V, recommended-operating VIN 15 V, dropout as a conditional characteristic |
| `bss138.textproto` (BSS138 N-FET, rev C(W)) | The canonical conditional parameter. RDS(on) appears three times, a table-header default is an explicit condition, and the pulse-test footnote sits in `attributes` |
| `txb0104.textproto` (TI TXB0104, SCES650K) | Pin binding. Two supplies with different ranges, number 11 a data I/O in one body and a supply in another, a row bound to a group, `NC` on two pins, and ball designators, so a pin number is a string |

## The document contract

The doc-IR is a source document as pages, tables, figures and text blocks, with cell structure and
bounding-box provenance. Many parsers produce it. Recipes, LLM proposal stages, the verification UI
and revision diffing consume it, and none of them touch the source bytes.

| Property | Guarantee |
|---|---|
| **Documents are keyed by the hash of their source bytes** | A revision is a different Document, and nothing is mutated |
| **Region ids** (`p2.t1`) | Deterministic within one derivation, and the address for crops and queue items. Not stable across producer versions |
| **Table content hashes** (`doc.TableHash`) | The cross-version identity, over grid shape and each cell's position, span, text and footnotes. Bboxes, ids, confidence and header flags are left out. The Python producer replicates it byte for byte, and the Go validator is the referee |
| **Coordinates** | Page-local, top-left origin, y-down, in PDF points |

Tier 1 querying is `datasheet/doc/`, in-process and deterministic. Tier 2 is deferred to the
extraction store.

| Function | Use |
|---|---|
| `TablesMatching(d, regexp)` | the recipe primitive, by title pattern, since ids are not version-stable |
| `TableByID`, `CellAt` | addressed and grid access. A merged cell appears once at its top-left |
| `PageText` | the full-text source |
| `FindTableForProv` | resolves a provenance locator back to its table |

`pdf2doc --pages FIRST-LAST` decomposes only those pages, as `make pdf2doc PAGES=` does. Pages keep
their PDF page numbers, which can differ from the printed one (RP2040's Table 643 is on PDF page
591, printed 590), and `page_count` is the whole document's (agni issue 2524).

On real datasheets, docling 2.x gets structure right. Table titles come back empty, because
datasheet tables are headed rather than captioned, and subscripts arrive space-split ("V GSS").
Both are recipe work, since doc-IR stores text as extracted. Doc-IR has no curves, no semantic
classification and no cross-document structure.

## How a PartSpec is derived from a document

    PartSpec = f(document, toolchain, recipes, patches)

Every input is pinned, every output reproduces from a run manifest, and re-runs are incremental. A
run has two outputs:

```mermaid
flowchart LR
    R["a derive run"] --> P["PartSpec<br/>what it extracted"]
    R --> G["gap list<br/>what it declined, and why"]
    P --> C["a rule compares<br/>a design against these"]
    G --> W["a worklist for a human"]
```

| Stage | What it does |
|---|---|
| **1. Classification by candidate titles** | Producers emit tables untitled. Candidates are tried in order, the producer's title, then embedded band cells, then heading-like blocks above, nearest first. The first recipe match sets the title and limit kind. Unmatched tables go to the gap list |
| **2. Header-row detection and tokenization** | The header row is found by recognized names (Symbol, Parameter, Min, Typ, Max, Units...). Minimum reads as Min, and U+2212 as a minus sign (agni issue 2524). An unlabeled row-label column falls back to column 0 with symbol empty. Unparsed conditions stay raw-only |
| **3. Pin function and pin-mux tables** | Yields terminals rather than values. Below |
| **4. Patches, applied last** | One human correction to one cell, keyed by document hash plus pre-patch table hash, so a new revision stops it matching. A clear-plus-insert pair fixes a misplaced cell, as when docling put LM1117's abs-max 20 under MIN |
| **5. Validation and emission** | The PartSpec must pass `param.Validate`. Provenance method is `derive/v2` at confidence 0.9. Only human verification grants 1.0 |

Stage 3 meets two header shapes. A flat header has one `NO.` or `PIN` column. A banded header puts a
spanning `PIN` cell over several designator columns with no role word.

{{ includeFile "figures/datasheet-layer-banded-pin-header.svg" }}

Over a 63-document corpus the banded shape appears 44 times, six with variant columns and one with
package columns. A rule fitted to that one example would mint packages named after part numbers.

<details>
<summary>Four things about real pin-table output, none visible on the printed page</summary>

| What arrives | Why it matters |
|---|---|
| One header cell can name several packages (`D, PW`) | One cell yields a `PinNumber` for each body |
| Designators split on commas only, never whitespace | Producers flatten a footnote marker into the cell, so `8 2` is pin 8 with footnote 2 while `2, 3` is two terminals. Splitting on whitespace invents a pin on every footnoted row |
| The absence marker is an ASCII hyphen, not the printed em-dash | A parser matching the typographic glyph reads every absence as an unparsed cell |
| Subscripts flatten with an injected space (`VCCA` as `V CCA`) | The name is the channel that resolves a design pin to a spec pin, so fragments are rejoined when every one is a short all-caps token. A multi-word label like `Thermal pad` keeps its spaces |

A row carrying several designators per package is **ambiguous by construction**. `GND 2, 5, 7` is
one terminal bonded to three legs, while `NC 6, 9` is two terminals sharing a printed name. The
table cannot tell them apart. The document states one function in words ("No connection. Not
internally connected."), so the split keys on that function, and every such row is gapped whichever
way it went. Otherwise the type column is taken at face value. Real tables leave it blank on supply
and ground rows. Inferring `POWER_INPUT` from a name like `VCCA` would mean this stage invents a
classification, and the document declined to make one.

</details>

### Pin-mux tables

`Pin.alternates` holds the peripheral functions each pin can switch to (agni issue 667). They come
from a third table kind, `MuxTableRule`, and `intent/io-map-function` reads them to check a design's
pin map.

| | NXP KW47, Table 58 "Package pinout" | TI MSP430FR2355, Table 4-1 "Pin Attributes" |
|---|---|---|
| Layout | one row per pin, every mux slot in one cell (`ALT0 - ADC0_B13 ALT1 - PTB3 ...`) | one row per function, several rows to a pin, numbered in four packages |
| Selector | the slot, `ALTn` | `PxSEL` bits in separate port tables |

- A function belongs to the pin. A package variant renumbers the pin and keeps its functions.
- **The selector is left out of the contract.** The two forms share no shape, and a legality check
  compares names only.
- The recipe names every column and declares the layout, `MUX_LAYOUT_CELL_LIST` or
  `MUX_LAYOUT_ROW_PER_FUNCTION`.
- A mux row joins a pin from the pin function table when the two share a designator in a package.
  Otherwise it creates the pin.
- A name is kept as printed, so `ADC0_A10/CMP0_IN0` is one slot and `core/ident` splits it.

<details>
<summary>What real pin-mux output does, and the gap each case leaves</summary>

| What arrives | What derivation does |
|---|---|
| A pin broken over a page, its last slots in a row with no name and no designator | The row continues the previous table's last pin |
| A function named after its own label (`LPTMR0_ALT3`) | The recipe's label pattern carries word boundaries (`\bALT\d+\b`) |
| A designator placed at the vertical middle of its merged cell, or a span stretched over the next pin | In the row-per-function layout a pin begins on the row where the recipe's `pin_start_column` is filled (TI's reset-state column), and a designator belongs to the pin whose rows it starts in. Neither spans nor designators mark a pin's rows reliably |
| `N/A` as a reset state, and two dashes merged into `- -` | `N/A` starts a pin, and a cell of dashes alone does not |
| A header the producer folded other text into (`Pinmux Assignment ALT5 - TPM1_CH2 ...`) | The column is not found, and the table is gapped as `unparsed-mux-table` rather than read with a guessed column |
| Two pins' signals in one cell, so one pin collects two designators in a package | Gapped as `mux-pin-boundary` |
| A row whose function cells yield nothing | Gapped as `unyielded-alternates`, so a pin with no alternates reads as unread |

Two cases need a patch rather than a rule, and both show in the run's gap list. On the
MSP430FR2355's page 18 the producer put `OFF` against XOUT and left P2.5's reset cell empty, so P2.5's
functions are read onto a pin named XOUT. On its page 19 the PT and RHA headers arrive as one cell, and
the table is gapped. Derivation over the two full documents extracts 44 of the KW47's 49
terminals, which are 48 pins and the exposed pad. It extracts 29 of the MSP430FR2355's 48. Most of
the rest sit in one gapped table in each document.

</details>

| Record | Says | Owned by | Lives in |
|---|---|---|---|
| Pin allocation | which net and function this board puts on each pin | the board's designers | the design's intent, `io_map` ([design intent](../../guide/design-intent/)) |
| Pin mux | which functions each pin can carry | the silicon, per MPN | the PartSpec, `Pin.alternates` |
| Parameters | limits and ratings, bound to pins by id | the silicon, per MPN | the PartSpec, `Parameter` |

A mux table is never written into intent, and an allocation never into a spec. They meet only in
`io-map-function`.

`agnids merge-mux` merges a mux table from its own YAML file, a PartSpec holding only pins, into
the published spec (agni issue 1200, [usage](../../guide/datasheets/#merging-a-pin-mux-table)).
`param.MergePinMux` joins pins as derivation does, then the spec goes through the publish step, so
every reader still sees one file per MPN. Only pins the merge added cite the mux reference.

**Stage 5 limits what may be added to `param.Validate`.** It includes the completeness half, so a
new completeness check fails every `derive` run the moment it merges. If a first pass cannot supply
something, record it as a manifest gap, never as a completeness problem.

<details>
<summary>Document identity, the case that proved the trap real</summary>

A run states which part it derived and which revision it read. It does NOT state the document's
printed identity, because `SourceDoc.title` is specified as the vendor's document number and a
derivation cannot read that. `SourceDoc.title` used to be filled from the doc-IR's own title.
Producers set that title to the PART number, so every citation named the part and none named a
revision, identically before and after a reissue.

That refusal is now an `unidentified-document` gap carrying the cover page's opening prose. A
citation with no recorded identity reads `datasheet for LM1117 (revision unrecorded,
sha256:3f2a91c4)` rather than borrowing the part name. The short content hash pins the exact file
read, such as a datasheet pushed with no listing row.

A datasheet the corpus listing names is cited by its row: the literature number, the revised date
and the title, `74589, revised 27-Aug-2018: SiC431 ...`. `param.DocumentTitle` makes it, the
deriving store passes it through `derive.Identity.Title`, and the workbench starts a draft citing
it the same way (agni issue 290).

`param.Validate` does report one wrong state, a title that repeats the MPN, because that title is an
assertion rather than an absence. The check is deliberately equality, not a guess at what a part
number looks like. The failure it corrects came from a plausible-looking value that nobody
challenged. A heuristic would also reject legitimate titles from vendors whose numbering nobody has
seen.

</details>

### Trust defaults

Rows from tables with **no conditions channel** are UNSPECIFIED, and under-specified until a human
verifies them. They are never UNCONDITIONAL, because such a table may carry a header default that
the stage cannot prove it captured. Rows with a captured channel are COMPLETE. A raw-only member
still makes its row machine-incomparable. Derived confidence is a constant 0.9.

Confidence is a second signal. `param.MarkVerified` raises it to 1 and writes the `Verification`.
Confidence never expires and a verification does, so code that decides whether to trust a value
reads the verification state.

### The manifest, and why declining is recorded

Every run emits a `RunManifest` with the doc content hash, producer and derive version, part
identity, recipes matched, patches applied, and the gap list of unclassified tables, unparsed rows,
raw-kept conditions, unapplied patches and untyped pins.

- **A narrow classifier plus a recorded decline beats a clever one.** A table often dashes the type
  on supply and ground rows. The stage reads only how the description opens. A real thermal pad
  "must either be connected to Ground or left electrically open", and a whole-sentence match would
  put a false ground on the pad's net.
- **The gap list is also the diagnostic instrument.** An unknown token is a vocabulary gap that
  names its own fix. A missing column needs a person.
- **The workbench shows the gap list.** `DatasheetService.GetDerivation` runs the corpus's recipes
  over one document's doc-IR and returns the manifest, and the workbench's Not extracted section
  groups its gaps by kind (agni issue 1212). It runs on each call and stores nothing, so the list
  follows the recipes as they are now. A gap on a table goes to its page.
- `derive_test.go` asserts that deriving the raw-shaped BSS138 doc-IR reproduces every hand-encoded
  row. A change keeps that or updates the goldens on purpose.
- Deferred are an ensemble or VLM second path, the verification queue, realtime derivation, curves
  as data, and a home for the recipe catalog.

## How resolution is scheduled

The scheduler decides what drives `PartSpec` population, and when (agni issue 1207). Eager
extraction wastes most of its work, since a design cares about a handful of a datasheet's hundreds
of parameters. And values extracted with no design in hand give no signal for which are wrong.
**So resolution starts from the schematic.** The rules ask for the parameters they need, each ask
resolves against a cache, and a miss runs the chain and backfills it.

![the resolution chain]({{.Site.PathPrefix}}/static/images/datasheet/resolution-chain.svg)

- **doc-IR is eager.** Decomposing a PDF is a fixed one-time cost and makes no semantic claim.
- **PartSpec population is lazy.** It classifies existing doc-IR, and never runs docling while a
  developer waits.
- `Rule.ParamSymbols` is the query. `supply-exceeds-abs-max` declares the supply aliases, VIN among
  them.
- The chain stops at the first confident answer. Cache, recipe, model, local few-shot and a human
  each answer `(part, parameter, condition)` with confidence and provenance. Only a human grants 1.0.
- A low-confidence or `UnderSpecified` answer surfaces as a suggestion, never as a silent fact.

<details>
<summary>The second query shape, recall, and the three flows this produces</summary>

The resolver serves two query shapes over the same doc-IR and the same chain. A **scalar limit**,
`(part, parameter, condition)`, returns a value with its range and limit kind.
`supply-exceeds-abs-max` needs that shape. A **pin table**, `(part)`, returns a pin-function mapping
of which pins carry which interface signals, such as a bus's CLK/CMD/DAT lines, a memory byte-lane,
or a {{ explainable "transceiver" }}'s TXD/RXD. An interface-shape check can then derive its
required-signal list from the host part's datasheet rather than hand-authoring it. A pin table is
already a doc-IR `Table`, so a recipe classifies it exactly as another recipe locates an abs-max
value, and only the result type differs.

Every resolution, automatic or human, is stored keyed by roughly
`(part-family, parameter, vendor, region-shape)`. Nearest-prior over that store yields suggestions.
This uses the few-shot idea as a warm start rather than as auto-committed fact. The suggestions
speed up review and seed the model backends, and auto-commit still requires the chain to clear the
trust gate on its own. Coverage also gets a better grain, since eager extraction reports "we
extracted 300 of an unknowable total" while demand-driven reports "of the parameters your rules
queried, N answered automatically, M needed a human, K unresolved".

- **A check can drive it alone, when derive can prove the row's conditions.** `agni check --datasheets` reads `abs_max(LM1117, VIN)`, misses, the TI
  recipe locates the abs-max table and returns 20 V at confidence 0.9, the value materializes, and
  the rule compares the design's +24 V supply against it, fires, and cites both sides.
- **A check can escalate at the point of demand.** The same walk, but the recipe cannot confidently
  locate or parse the value. The resolver opens the workbench focused on the likely page and region,
  "confirm VIN abs-max for LM1117," with a warm start from recall. Confirming caches the value with
  region-cited provenance and upgrades trust, and the rule then fires.
- **Search can drive it too.** A developer clicks a pin or runs a datalog search across parts. The same
  resolver runs underneath, so search and checks share one cache and one path.

Agni issue 1207 settled three of the four points that were open. The resolver is
`PartSpecService.ResolvePartSpecs`, behind `param.Resolver`. A run never waits on a slow backend: a
value only a person can supply comes back NEEDS_PERSON, and the run reports it. A run asks once, for
every part and every declared symbol, in one batch. The recall store's key and similarity metric are
still open (agni issues 261 and 1221). The home for a pin-function mapping is **settled**. It extends the parameter-IR as
[pin binding](#pin-binding) describes, so only the extraction is still open there, not the target.

</details>

### How a run asks

`Catalog.ParamSymbols` collects the rules' `ParamSymbols`, and `Engine.AskingSpecs` wraps the shared
corpus with them through `param.Asking`. The check, review and query services build models over that
corpus, and a model build prefetches every part. So a run makes one `ResolvePartSpecs` call.
`param.Remote` keeps each answer by part and symbol, and empties on a new corpus generation.

{{ includeFile "figures/datasheet-layer-resolution-sources.svg" }}

`agnids serve --corpus --recipes` answers through `dsservice.DerivingStore`. The corpus's
[listing](#which-document-covers-a-part) names each part's datasheet, so a part resolves before
anyone writes its spec. A TI ratings table prints no symbol column, so a recipe names rows'
symbols with `symbols { name_pattern symbol }`. Derive keeps its [trust defaults](#trust-defaults).
TI's "(unless otherwise noted)" header becomes a raw condition, so the row resolves NEEDS_PERSON.
Nothing derived is published.

**A person confirms through `DatasheetService.ProposeCandidates`** (agni issue 261), given the
datasheet, part and symbol from a review's unmet entry.

- `candidate.DerivedSource` offers each matching derived row, citing and quoting the cell that the
  manifest's `ParameterRegion` names.
- `candidate.Validate` refuses a candidate whose quote is not in its region.
- A candidate carries a value and limit kind, never conditions. The person confirms those.
- Retrieval follows the recipe proposals. It points at passages and proposes no value.

`/datasheets/resolve/LM1117/VIN` opens LM1117's listed document in the workbench. The Candidates
panel highlights each proposal's cell. Accept puts the row in the draft, and Publish makes it the
spec. A candidate with no value has no Accept, so the path works with every proposer off.

`?page=N` opens the document at that page. The viewer's parts panel writes such a link for each
cited parameter when `agni serve --workbench-url` gives the workbench's address, and links each
part's MPN to its document (agni issue 1212).

A rule names the parts it could not judge. `Verdict.Missing` names the part, the symbols and the
corpus's answer, and a review item lists each such part as `Unmet`, even on a pass. The example
[datasheet-resolve](https://github.com/panyam/agni/tree/main/examples/datasheet-resolve) walks
LM1117 from blocked to judged.

## How it joins into checks

The params tier, set with `check.WithParamProvider` on `check.NewModel`, joins by part identity. It
takes the BomLine MPN first, else the component's `mpn`, and matches with `param.MPNKey`, upper-cased
and trimmed, nothing fuzzier (agni issue 2476). The part's maker then picks among entries, as the
last section says. Readers and the design IR never import the parameter layer. A design with no MPN
has no key, and parameter checks skip rather than pass.

- `pin-exceeds-abs-max` and `pin-out-of-recommended` use the per-pin join (agni issue 190) on a part
  with pin bindings. Every other part uses the alias path, which cannot tell two supply pins apart.
- `param.pin_relation` projects the pin-to-pin bounds.
- **`supply-exceeds-abs-max`** compares a power-input pin's rail nominal against machine-comparable
  abs-max supply rows. Its finding carries the design site in `Prov` and the citation in the message.
- **`cap-voltage`** is the first spec-authored datasheet rule with no Go twin. The join and compare
  live behind the `cap_voltage_detail` SpecFunc, and its declared reads name its relations.

A citation carries the value's verification state, derived at citation time. `isUnratified` treats
`stale` and `unknown` as untrustworthy, so a fail over a superseded revision reads Provisional, a
re-confirm task. Nothing is stamped on the finding, so a re-seed changes every later answer.

### Standing in for a datasheet service

The engine reads datasheet facts through `param.ParamProvider`, whose `Lookup` takes a part number
and returns a `PartSpec` or nil. agni reads every source as a client of a `PartSpecService` through
`param.Remote`, cached by corpus generation (agni issue 2523).

- A project names services under `datasheets:`, and a command or server adds its own with
  `--datasheets`. The project's services form one corpus and the `--datasheets` services another.
  A part the project's corpus has is read from it alone (agni issue 749). The next section says
  how the services within one corpus combine.
- For a folder, agni starts `agnids params serve` as a child (`internal/datasheets`). That child
  answers at once, so its client fetches on any lookup (`param.Immediate`).
- The browser engine reads a folder as a snapshot of its service, which the page's host serves at
  `specs/<mount>/<folder>.json` (agni issue 2542). A folder with no snapshot, such as one in a
  dropped zip, is left out and noted.
- The browser engine reads a service URL as the snapshot the page's host relays at `specs-relay`
  (agni issue 2684). The host lists the service with its own token, so the page never holds it. The
  host dials only a URL that the reader's design or project names under `datasheets:`, and only for
  a reader who may open it (agni issue 2696). A static site relays nothing, so there the URL is left
  out and noted.

#### Several services in one corpus

A team runs a seeded folder and a workbench side by side, as `--datasheets seed/ --datasheets
<workbench>`. The folder has a spec for a part. A person transcribes a value the folder lacks and
publishes it in the workbench. `param.Merged` reads both services and answers one spec per part and
maker, so the check sees the folder's values and the published one (agni issue 2706).

- `param.MergeSpecs` keys parameter rows by symbol and limit kind. The first service with a row for
  a key gives every row it has for that key, with their conditions and pins. A later service fills
  only the keys the earlier ones lack. So a VIN absolute maximum from the folder and a VIN operating
  range from the workbench both reach the check, and the folder's IOUT wins over the workbench's.
- The pin table (pins, packages and relations) comes whole from the first service that has one. A
  later row can name pins. It goes in only when each pin has the same id and name in that table,
  since a row without its pins would apply to the whole part.
- Every service's documents go in. A later document with a taken id gets a new one, such as
  `ds~2`, and its rows cite the new id.
- Entries merge per maker. An entry that states no maker merges only with others that state none.
- `Merged.Resolution` answers from the first service that answers the symbol. When none does, a
  service that says a person is needed answers ahead of one that only says unresolved.
- `datasheets.Pool.Layer`, `--datasheets`, the browser engine's snapshots and `query --speclib` all
  merge this way. The project's corpus and the shared corpus never merge with each other.

| rpc | Go side |
|---|---|
| `BatchGetPartSpecs`, `GetGeneration` | `param.Fetcher`'s `BatchGet` and `Generation` |
| `ResolvePartSpecs` | `param.Resolver`'s `Resolve`. A stub that does not derive answers from its specs |
| `ListPartSpecs` | `param.Lister`'s `List`, read by `agni query --speclib` |

`service.PartSpecService` serves any `Fetcher` over Connect. `folder.DirFetcher` is the light one,
over a folder of textprotos (agni issue 2474). It answers at the `corpus.index.json` generation, or 1
without one. `agnids params serve <corpus>` serves it, so a test can count a design's fetches.

### One corpus, a workbench and read servers

A team keeps one corpus, since a part's facts hold on every board that places it (agni issue 2481).

{{ includeFile "figures/datasheet-layer-corpus-topology.svg" }}

- `storeurl.OpenCorpus` opens a folder or a bucket prefix (`s3://`, `gs://`, `azblob://`) as a live
  mount.
- `agnids serve --corpus <url>` is the workbench. It writes drafts, specs and the index, and each
  write fails if the corpus moved since its read.
- Derived doc-IR and annotations go under `derived/<sha256 of the PDF>/`, so a workbench in a
  cluster keeps them across a restart.
- `agnids params serve <url>` holds no state and ships in the agni image.
- The chart runs both (`datasheets.corpus`, `datasheets.params.replicas`), and agni pods read the
  read pods with `--datasheets` (`datasheets.url`).

### The corpus in --store

The corpus can live in `--store` beside a team's tokens and accounts (agni issue 2537,
`datasheet/corpusdb`).

| Flags | Corpus |
|---|---|
| `agnids serve --store <url>` | specs, drafts, listing and derived files as `corpus` records |
| `agnids params serve --store <url>` | the read side over the same records |
| `--store` with `--corpus` | `--corpus` names the corpus, for a workbench that can only read the store |
| `--import-corpus <folder>` | loads a folder at start when the store holds no corpus yet |

| Record | Holds |
|---|---|
| `corpus/specs/{file}` | one published spec, its text byte for byte, its MPN, maker and hash |
| `corpus/generation` | the corpus generation |
| `corpus/drafts/{mpn}/{maker}` | one draft, `_` for a draft that names no maker |
| `corpus/listing/{pdf}` | one listing row and its place in the listing |
| `corpus/derived/{sha256}/...` | a PDF's annotations, and its doc-IR's part hash |

- A doc-IR runs to megabytes, so it is a part in `--answers-store`. A `blobrefs` record keeps agni
  serve's sweep off it, and a corpus with no `--answers-store` refuses a doc-IR.
- The chart keeps the corpus in the store for Postgres or Datastore. A file or sqlite store sits on
  agni's claim, so its corpus is a folder or a bucket.
- **A publish moves the generation twice**, since the records store writes one key at a time. It
  claims the next generation with a versioned write, writes the spec, and moves the generation
  again. `corpusdb.Open` repairs a publish that crashed between the two. Of two concurrent
  publishes, one claim loses and re-reads the specs.
- `agnids corpus import` and `export` move a folder in and out, so a team can keep its corpus in
  git. Import refuses a folder whose index no longer matches its specs.

### A pushed datasheet, kept as parts

A pushed datasheet is kept as a design is kept ([parts](../parts/#datasheets-as-parts), agni issue
2577). pdf2doc runs on the pusher's machine, so a workbench in a cluster reads no PDF.

{{ includeFile "figures/datasheet-layer-pushed-pages.svg" }}

**`agnids datasheets create <pdf> --remote <url>`** reads the PDF's SHA-256 and its page tree's
`/Count` (`datasheet/pdfpages`), with no pdf2doc. So a browser can call `CreateDatasheet` with
WebCrypto and pdf.js, as the workbench's landing page does. Creating the same PDF again answers the
existing datasheet. The PDF goes to `--uploads` unless `--no-pdf` keeps it local for a vendor whose
licence forbids a copy. `<remote>/datasheets/{sha256}` serves the workbench page to a browser and
JSON otherwise (agni issue 2578).

**`agnids push <url> <pdf> [--pages A-B]`** never creates, and refuses another PDF.
`upload.Uploader` reads 20 pages at a time with `pdf2doc --pages`, sends a `PartsSink` the missing
parts, and names the pages through a `RecordSink`. `upload.Remote` implements both over
`DatasheetStoreService`.

- The server checks each part's hash, page number, `page_count` and source PDF. It cannot judge
  pdf2doc's reading, so the record names who read it.
- Under `--auth` a write needs a signed-in caller.
- Derive runs over the pages present.
- `GetDocument` with `pages_from_parts` serves a pushed datasheet with no derived doc-IR. The
  workbench draws an unread page with no regions. A doc-IR in `derived/<sha>/` still comes first.

A PDF uploaded alone, as the browser's Attach PDF sends it, is read on the server (agni issue
2577). The upload sets `prepare`, and the workbench queues an operation of kind
`prepare-datasheet` where agni keeps its own operations, so `agni operations list` shows it. A
process started with `agnids serve --role prepare` sweeps every `--prepare-every` for datasheets
whose PDF is stored and whose pages are missing. Preparers take turns under one lease in `--store`.
The preparer runs the same `upload.Uploader` that `agnids push` runs, with `upload.Remote`'s sinks
over the `DatasheetStore` in its own process, and reads only the runs of pages the datasheet lacks.
It takes over an operation a stopped preparer left running. It leaves a datasheet whose last
operation failed until something queues it again, and one with no operation for ten minutes after
its record changed, since `agnids push` from a laptop is the usual reason. The default role,
`serve`, never runs pdf2doc for an upload, so a heavy PDF can't take the workbench down. The chart
runs that role alone.

A pushed datasheet no folder mounts is transcribed by its name (agni issue 2595). `GetDocument`,
`ProposeCandidates`, `GetAnnotations` and `SaveAnnotations` take `datasheet`,
`datasheets/{sha256}`, in place of a mounted URI. The doc-IR comes from `derived/<sha>/` first, then
from the pushed pages. Overlays live under `derived/<sha>/annotations/`, the folder a mounted copy
of the same PDF uses, so the two views share them. `ListDrafts` by `content_hash` finds every draft
whose SourceDoc names the PDF's hash, from a mount or from the pushed page. The workbench opens at
`/datasheets/<sha256>/transcribe`. With no PDF kept, each page draws as a blank sheet of its size
with its text blocks written where they sit.

The workbench keeps each parsed doc-IR in memory, so every editor of one datasheet reads one parse
(agni issue 2617). The key names the content: the digest of a doc-IR's bytes, or a pushed
datasheet's id with its pages' parts. A new extract or a pushed page makes a new key, so nothing
is invalidated. `--cache-doc-bytes` sets the budget, 256 MiB by default. The chart runs one
workbench pod, so that process holds every datasheet's doc-IR. A workbench with replicas would
route a datasheet's requests by its sha, as agni's ingress routes a design.

### Which document covers a part

A corpus lists its documents, one `Datasheet` row each (agni issue 2516). `DatasheetListingService`
serves reads, the workbench's `PutListing` takes writes, and both carry rows, never a file.

- `param.Listing` is the port. Its one store, `folder.IndexListing`, keeps `index.yaml` beside the
  specs, whose keys are the message's field names. `agnids params listing` turns that file into rows.
- A row's `covers` are the designations printed on the sheet, and its `variants` are its ordering
  codes. A part matches by variant alone, as `param.MPNKey` compares.
- `param.Listed` answers a pair the specs miss, for a listed part, as `NEEDS_PERSON` with the row's
  document. A `datasheet` row comes before an erratum.
- The document is the PDF's mount URI where agnids mounts PDFs, and `source_url` otherwise, so read
  pods name where to download it. Only agnids derives, and only from a mounted document.
- A new row reaches a running server at the next publish, when the generation moves.

### The parts the stored boards need

Say a team keeps twenty boards on a server, and a person seeding the corpus wants the parts that
block the most checks first (agni issue 2578).

- Preparing a stored design runs the rules that read the datasheet tier, other than to exempt a
  finding, or declare `ParamSymbols`.
- `review.WorkList` gives one `WorkItem` per part and symbol, and the server keeps a
  `DatasheetWork` record per design ([parts](../parts/#preparing-a-design-when-it-is-written)).
- `DesignService.ListDatasheetWork` merges the readable designs' latest unarchived revisions (or all,
  with `all_revisions`) through `review.WorkListAcross`. Items sort by checks blocked, then designs,
  then part number.
- A part with no spec drops off once `--datasheets` has one. A part whose spec lacked a symbol
  remains until the design is prepared again. A publish triggers that through ingest.

### Where a corpus's facts reach

A check, a query, `explain` and the Properties panel read the corpus on every request. A drawing
reads none. Only the board's class layer follows the corpus, and ingest rebuilds it when the
generation moves ([parts](../parts/#drawings-and-the-class-layer-that-follows-the-corpus), agni
issue 2501).

A part's facts are keyed by `param.MPNKey` and by its maker (agni issue 2503). A part number such as
2N7002 can have an entry per maker. A corpus refuses two entries for one MPN only when they share a
maker or either names none.

{{ includeFile "figures/datasheet-layer-maker-entries.svg" }}

- `classify.StampManufacturer` reads a part's maker at ingestion. A BOM line's manufacturer answers
  for a part the BOM numbers (`check.PartMakers`).
- `param.SameMaker` matches two names when their keys match once legal words drop, or one begins
  the other.
- The run evaluates a rule once per candidate entry and keeps the worse verdict per subject.
- `check.PartSpecs` reads entries the same way for the rest of the stack. A fact such as
  `component.esd_rated` holds only when every candidate entry supports it, and `param.ClassFor` takes
  a class from the maker's entries or from all when they agree.
- A `Resolution` names its entry's maker. The workbench keeps a draft per maker, and a draft with no
  maker yet takes the first maker named in a save (agni issue 2633).

`check.MakerMisses` lists parts whose maker the corpus spells another way, such as `Acme Semi` for
`Acme Semiconductor` (agni issue 2551). The needs-data cell names both makers through
`UnmetDependency.part_maker` and `datasheet_makers`, and `agni lexicon --makers` prints the
`manufacturer` entry that joins them. `unnumbered_parts` and `agni stats` list placements with no
part number. A BOM's approved alternates are still agni issue 2503.

A user-facing walkthrough is in [the datasheets guide](../../guide/datasheets/), and the map from
software concepts to hardware nouns is in [the analogy reference](../../reference/analogy/).
