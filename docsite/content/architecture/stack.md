---
title: "Stack and platform"
description: "The Go engine, the protobuf IR, the browser engine built from it in WebAssembly, the thin TypeScript view, and the boundaries between them."
---

The platform is a Go engine over a protobuf intermediate representation, with a thin TypeScript
view. The same engine also compiles to WebAssembly and runs in a visitor's browser. This page
records why each piece sits where it does.

## The engine is Go

Parsing, the IR, diff and rules are backend work, and Go handles it directly. All of it runs
headless, in Go tests, in the CLI and in the server.

The engine packages are pure. A reader takes an `io.Reader` or bytes, never a file path. Diff and
checks operate on the IR. No engine package opens a file, uses a database or makes a browser-only
call, so the same code runs in every host.

<details>
<summary>Why there is no parser-generator in the ingestion path</summary>

Not every part of a schematic file needs a hand-rolled parser, and none of them needs a generated
one. EDIF is S-expressions, which are trivial to parse directly in Go with no parser-generator
involved. An in-house parser-generator toolkit that targets the browser is reserved for a future
rules-DSL editor, where syntax highlighting, live parsing, and inline error markers are the job.
Ingestion has none of those requirements.

</details>

## Package layout

The top-level tree separates the engine from the content it evaluates. The engine ships as a
library, and the rule content is one of several sources that register into it. That split is the
open-core boundary.

{{ includeFile "figures/engine-layers.svg" }}

| Directory | Holds |
|---|---|
| `core/` | the pure engine with no rules, holding the IR model, the net solver, `check`, `query` over jaala, `diff`, `render`, `svg` |
| `stdlib/` | the standard rules, relations and profiles, each with its reference markdown embedded as the runtime `Detail` |
| `readers/` | the format readers, and `readers/formats`, the registry and loader that own all file I/O |
| `core/param`, `datasheet/doc`, `datasheet/derive` | the parameter and document stack, with `datasheet/` its own module |
| `service/`, `mountset/` | the embedding surface, transport-neutral services over goapplib's `mount://` URIs and mounts registry |
| `cmd/`, `protos/`, `gen/` | the CLI, the schema and its generated code |
| `intake/`, `web/`, `clients/` | the sanitized design summary, the browser viewer, and the language clients |
| `internal/`, `docsite/` | engine-private helpers, and this site as a separate module |

No `core` package imports `stdlib` in its production build. A program imports the sources it wants
and composes its catalog from them, and an extension adds rules by the same route.

## The IR is protobuf

One `.proto` schema is the source of truth, and every language generates from it, so none can
drift. Protobuf keeps unknown fields, so a round trip is lossless. A reader can meet a construct
that a later schema names, and nothing is lost. [Ingestion and IR](../ingestion-and-ir/) covers how
readers fill it.

{{ includeFile "figures/stack-schema.svg" }}

## The view is thin

The UI splits Model, View and Presenter, and the view is a pure function of a view-model. The view
captures input, forwards semantic intents, makes canvas and WebGL draw calls, owns the GPU buffers
and the DOM, and measures text. It holds no domain logic, and data flows one way.
[Web app and presenter](../web-app/) covers the contract.

Text metrics travel the other way, since only the browser has them. The contract carries a small
measurement callback for them.

## The engine also runs in the browser

{{ includeFile "figures/stack-hosts.svg" }}

`internal/wasmengine` composes the same services as `agni serve`, over in-memory mounts. The viewer
sends the same calls to either host. [Web service contract](../web-services/#the-same-contract-in-the-browser)
covers how the two are held to identical answers.

- The public demo needs no server. `agni site` writes the viewer, the engine and a few seed designs
  as static files under `/agni/demo/`. A design dropped on the page never leaves the browser.
- The server path needs no WebAssembly. A page asks for the browser engine only through
  `agni serve --engine wasm` or its own `?engine=`.
- Both hosts keep the presenter in TypeScript. WebAssembly runs the analysis, not the drawing, so
  nothing crosses the boundary per frame. A high-frequency surface such as an editor would keep a
  TypeScript presenter too.

<details>
<summary>How the boundary would be kept cheap, if a presenter ever runs in WebAssembly</summary>

Go compiled to WebAssembly has higher per-call boundary overhead than a C or Rust equivalent, so
if the presenter runs in the browser the boundary is designed to carry meaning, not pixels.

- The render model is layered. Static geometry is uploaded to the GPU once and is kept resident.
  Only a small dynamic overlay for highlight, selection, and cursor crosses the boundary per
  frame.
- Input is batched to the animation frame. One intent batch per frame, not one per raw event.
- The camera is view-local. Pan and zoom are an affine transform applied in TypeScript and the
  GPU, and the presenter is told the new viewport only when culling or hit-testing needs it, so
  dragging is smooth even if a presenter frame lags.
- Bulk data crosses as typed arrays over linear memory, so there are only a handful of crossings
  per frame.

At 60 frames per second, roughly 16 ms per frame, this keeps interop well under a millisecond.
The boundary is not the real performance ceiling. Geometry volume and rendering are, and canvas or
WebGL, viewport culling, and a spatial index solve them.

A Go WebAssembly binary is also large, because it carries the runtime and garbage collector. The
size affects load time. Compression or a smaller Go toolchain can address it, but only if it
becomes a problem.

</details>
