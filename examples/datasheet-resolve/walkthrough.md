---
title: Resolve a datasheet value when a check asks for it
description: A rail check reads a value nobody published, the corpus finds it in the datasheet, and a person confirms it
actors:
  - id: Check
    label: rail-nominal check
  - id: Corpus
    label: datasheet corpus
  - id: Person
    label: engineer
---

## The design

U1 is a TI LM1117 regulator with its input pin on a 16 V rail. TI recommends at most 15 V on that pin. Nobody has published a spec for LM1117 in the corpus. The corpus does hold the datasheet, already decomposed into a doc-IR, and its index.yaml lists that datasheet for LM1117's ordering code.

## What derive finds in the doc-IR {#derive}

> The ti-ldo recipe classifies TI's two ratings tables, and its symbol rules name the rows, since a TI table prints no symbol column. Every row carries TI's printed note, "over operating free-air temperature range (unless otherwise noted)". Derive keeps that note as raw text, so no row is comparable unattended.

## The check asks, and waits for a person {#blocked}

> The engine asks the corpus for every symbol its rules declare before the run. The corpus derives VIN from the doc-IR, sees that the row cannot be compared unattended, and answers NEEDS_PERSON with the datasheet named. The check judges nothing, and the review lists LM1117 as what it lacked.

```mermaid
sequenceDiagram
Check ->> Corpus: ResolvePartSpecs(LM1117, VIN VCC VDD ...)
Corpus -->> Check: derived VIN row, NEEDS_PERSON, mount://datasheets/ti/LM1117.pdf
Check -->> Person: unmet: LM1117 VIN, open the datasheet
```

## The workbench proposes the value, citing its cell {#propose}

> The person opens the datasheet the review named and asks for LM1117's VIN. DatasheetService.ProposeCandidates offers each row derive reads, citing the cell its value came from and quoting it. A proposal whose quote is not in that cell is refused, so nothing is offered that the page does not say.

## A person confirms the row, and the check judges the part {#confirmed}

> A person reads page 4, judges the note boilerplate, and publishes the row as unconditional and verified. The same run now reads the published value and fires on the 16 V rail.

```mermaid
sequenceDiagram
Person ->> Corpus: publish LM1117 VIN max 15 V, verified
Check ->> Corpus: ResolvePartSpecs(LM1117, ...)
Corpus -->> Check: published VIN row, CACHE
```

## Same thing on a server

agnids serves the corpus with `--corpus` and `--recipes`, and `agni serve --params-url` points at it. The check panel, the review resources and `agni query --server` all ask it the same way.
