---
title: "Understand it"
description: "How the internals fit together, by subsystem."
---

These pages explain how Agni works, grouped by subsystem. Each stands on its own, so read them in
any order.

{{ includeFile "figures/architecture-index-map.svg" }}

## Stored designs

- **[Projects and designs](projects-and-designs/)** names a design and a set of designs, so "which
  file is this design" and "whose config applies" stop being guesses.
- **[What a design reads under](read-config/)** proposes naming each artifact a design reads under
  by kind, in place of an ordered list of libraries.
- **[Series and revisions](series-and-revisions/)** links each saved revision of a board to the one
  before. Ship reports are still proposals.
- **[Marks and acknowledgements](design-marks/)** keeps notes and acknowledged findings under
  `--store`, and reads each again on the next revision as unchanged, changed or missing.
- **[A design as parts](parts/)** splits a design into parts served by hash, so a server never holds
  the whole board to answer a viewer.

## Reading a design

- **[Ingestion and IR](ingestion-and-ir/)** follows the readers into one neutral representation.
- **[Net solving and hierarchy](net-solving/)** turns implicit connectivity into nets and walks the
  multi-sheet hierarchy.
- **[Reading a design through its parts](reading-parts/)** has rules read a board one part at a time.

## Analysis

- **[Rules and checks](rules-and-checks/)** covers the evaluation model.
- **[Checks contract](checks-contract/)** defines the check-result document.
- **[Datasheet layer](datasheet-layer/)** treats parameters and source documents as contracts.
- **[Semantic diff](semantic-diff/)** compares two revisions by meaning.
- **[Geometry and rendering](geometry-and-rendering/)** describes the geometry sidecar and the
  SVG and WebGL renderers.

## Services and the viewer

- **[Web service contract](web-services/)** lists the Connect services behind `agni serve`.
- **[Web app and presenter](web-app/)** covers the browser viewer, mounts and the presenter contract.
- **[Picking and querying](web-picking/)** explains how a reader names an entity in the viewer.
- **[Working in the web client](web-client/)** walks through a new panel and the traps that pass CI.
- **[Questions, links and the live page](viewer-control/)** decides whether a viewer feature is an
  answer, a link or a call to an open page.

## Proposals

- **[Names, intent and properties](names-intent-and-properties/)** reads names, intent and
  datasheets as claims about an entity, and checks that they agree.
- **[Paths, interfaces and profiles](paths-and-profiles/)** proposes one path primitive, interfaces
  as groups, and profiles as instances of shared templates.
- **[Properties in the viewer and the API](viewer-and-apis-for-properties/)** proposes a
  PropertyService, packs edited through drafts, and a Groups panel.
- **[Nodes](nodes/)** has a local `agni serve` answer through a team server that only relays.

**[Stack and platform](stack/)** records why the Go engine, the proto IR and the TypeScript view sit
where they do.
