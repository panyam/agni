---
title: "Understand it"
description: "How the internals fit together, by subsystem."
---

These pages explain how Agni works, grouped by subsystem rather than by the order the pieces
were built. Read them in any order. Each stands on its own.

- **[Projects and designs](projects-and-designs/)** explains why the engine names a design and a set
  of designs, so "which file is this design" and "whose config applies" stop being guesses.
- **[Series and revisions](series-and-revisions/)** describes series of a board's saved revisions,
  each in a project, and the predecessor link from each revision to the one before. Deleting,
  libraries and rule sets, and the local folder's part are built, and ship reports are still
  proposals.
- **[Marks and acknowledgements](design-marks/)** describes one resource for a note anchored in a
  design and for an acknowledged finding, kept under `--store`, and read again on each revision of
  the series as unchanged, changed or missing. Team acknowledgements and marks on a part, a pin or
  a net are built.
- **[Names, intent and properties](names-intent-and-properties/)** proposes reading a net's name, a
  design's intent and a datasheet as claims about an entity, and checking that the claims agree.
- **[Paths, interfaces and profiles](paths-and-profiles/)** proposes one path primitive over nets and
  pins, interfaces as groups of entities, and profiles as instances of shared rule templates.
- **[Properties in the viewer and the API](viewer-and-apis-for-properties/)** proposes a PropertyService,
  packs read part by part and edited through drafts, a Groups panel in place of Coverage, and a
  stack bar that says which packs produced the answers on screen.
- **[Ingestion and IR](ingestion-and-ir/)** follows the readers into one neutral representation,
  with its provenance and maturity tiers.
- **[Net solving and hierarchy](net-solving/)** shows how implicit connectivity becomes nets, and how
  the multi-sheet hierarchy walk works.
- **[Geometry and rendering](geometry-and-rendering/)** describes the geometry sidecar and the
  SVG/WebGL renderers.
- **[Semantic diff](semantic-diff/)** compares two revisions by meaning rather than by text.
- **[Rules and checks](rules-and-checks/)** covers the evaluation model and the rules-assert /
  analysis-computes boundary.
- **[Checks contract](checks-contract/)** defines the check-result document, and says why a run's
  evidence is an artifact rather than terminal output.
- **[Datasheet layer](datasheet-layer/)** treats parameters and source documents as contracts,
  and traces their join into checks.
- **[Web app and presenter](web-app/)** covers the browser viewer, the mount model, and the
  presenter contract.
- **[Web service contract](web-services/)** lists the Connect services behind `agni serve` and the
  contract details a caller has to know.
- **[A design as parts](parts/)** turns a design's board layers and schematic sheets into parts
  when it is written, lists them in catalogs and a manifest, and serves each by the hash of its
  bytes, so a server never holds the whole board or drawing to answer a viewer.
- **[Reading a design through its parts](reading-parts/)** has rules read a board one part at a time,
  through handles, a service per part kind, and a run scope that holds what a run reads.
- **[Questions, links and the live page](viewer-control/)** decides whether a viewer feature belongs
  in an answer, a link, or a call to a page already open.
- **[Nodes](nodes/)** is a proposal. A local `agni serve` answers for a design through a team server
  that only relays.
- **[Picking and querying](web-picking/)** explains how a reader names an entity in the viewer and
  what the viewer can then say about it.
- **[Working in the web client](web-client/)** walks through the edits for a new panel, and the
  traps that ship green in CI and broken in the browser.
- **[Stack and platform](stack/)** records why the Go engine, the proto IR and the TypeScript view
  sit where they do, and where the boundaries between them fall.
