---
title: "Adding a format reader"
description: "Wire a new EDA file format into the neutral IR with one package and one registry entry."
---

Agni reads many EDA formats into one neutral IR, the way Pandoc reads many document formats into
one AST. A new format needs a parser that produces that IR and one registry entry.
[Ingestion and IR](../../architecture/ingestion-and-ir/) covers the IR and its design. This page is
the how-to.

## What a reader is

A reader is its own Go package with a pure parse function over an `io.Reader`. The EDIF reader in
`readers/edif/reader.go` has exactly this signature:

```go
package myfmt

import (
    "io"
    ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func Read(r io.Reader, sourceFile string) (*ir.Design, error) {
    // parse r, build and return an *ir.Design
}
```

`sourceFile` names the file for provenance and error messages. The reader never opens it. A parser
over `io.Reader` runs unchanged in the CLI, in the server, and in a test over an in-memory fixture.

## The registry entry

{{ includeFile "figures/build-format-reader-registry.svg" }}

Each format has one `formats.Format` entry, keyed by extension. Abridged from
`readers/formats/formats.go`:

```go
type Format struct {
    Ext      string  // lowercase extension including the dot, e.g. ".myfmt"
    Name     string  // the file-tree / UI label
    Design   func(l *Loader, path string) (*ir.Design, error)              // netlist; nil if none
    Geometry func(l *Loader, path string) (*geom.SchematicGeometry, error) // faithful schematic; nil if none
    Board    func(l *Loader, path string) (*geom.BoardGeometry, error)     // board layout; nil if none
    DrawnNetlist bool     // the netlist counts what the drawing draws, so its counts say nothing
    DrawnBy      []string // schematic extensions that draw a design this format holds no drawing of
    Blocks       func(b []byte) ([]string, error) // files a design file places as blocks; nil if none
}
```

The three reader fields are capabilities, and a nil field means the format lacks that one.

| Format kind | Sets | Example |
|---|---|---|
| A netlist | `Design` | `.tel`, `.edn` |
| A schematic with drawable geometry | `Design` and `Geometry` | `.eds`, `.kicad_pro` |
| A board | `Board`, often with `Design` | `.kicad_pcb`, IPC-2581 |

Set `DrawnNetlist` only when the netlist counts the drawing rather than the design. `.eds` sets it,
because an EDIF schematic export nets per-sheet segments that nothing joins. Such a design reports no
part or net counts. A KiCad, xschem or gEDA schematic leaves it false (agni issue 1342).

A built-in reader registers in `readers/formats/registry.go`'s `init`. A netlist-only format needs
one adapter. It opens the file and hands the bytes to your pure `Read`:

```go
Register(&Format{Ext: ".myfmt", Name: "myfmt", Design: readMyFmt})

func readMyFmt(l *Loader, path string) (*ir.Design, error) {
    f, err := l.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()
    return myfmt.Read(f, path)
}
```

Read the bytes through `l.Open` or `l.ReadFile`, never through `os`. The `Loader` resolves a path
against the host filesystem, or against an `fs.FS` on a host with none, such as a WASM build. A
reader that opens its own files fails there, and the failure looks like a missing design.

`Register` panics at process start on a duplicate extension or a malformed entry, as
`image.RegisterFormat` does. An entry needs three things.

- `Ext` is lowercase and starts with a dot.
- `Name` is non-empty.
- At least one of `Design`, `Geometry` and `Board` is set.

## One format, several extensions

Register a loop over the aliases, sharing one reader func. EDIF does this in
`readers/formats/registry.go`:

```go
for _, ext := range []string{".edn", ".edf", ".edif"} {
    Register(&Format{Ext: ext, Name: "edif", Design: readEDIF, DrawnBy: []string{".eds"}})
}
```

Extension matching is case-insensitive, so `.EDF` resolves through the `.edf` entry. When a folder
of files shows nothing, check the registration before the reader.

## Ambiguous extensions get sniffed

`.sch` is xschem, gEDA gschem or legacy KiCad. `.xml` is IPC-2581 or ODB++X, which writes ODB++ as
one XML file. The registry entry names the format optimistically, and the adapter sniffs the file
before it picks a reader. The `.xml` adapter reads the root element past the prolog and any comments
(`readers/formats/registry.go`, agni issue 1372):

```go
func sniffXML(br *bufio.Reader, path string) (xmlKind, error) {
    head, _ := br.Peek(4096)
    switch root := xmlRootName(head); root {
    case "IPC-2581":
        return xmlIPC2581, nil
    case "ODX":
        return xmlODX, nil
    case "":
        return xmlUnknown, fmt.Errorf("%q: not an IPC-2581 or ODB++X file (no root element in its first 4KB)", path)
    default:
        return xmlUnknown, fmt.Errorf("%q: not an IPC-2581 or ODB++X file (root element <%s>)", path, root)
    }
}
```

An unknown root is refused by name, so the extension alone never chooses a reader. The netlist read
and the board read sniff alike. The `.sch` adapter picks the xschem or gEDA reader by header the
same way.

## Multi-file resolution belongs in `formats`, not the reader

{{ includeFile "figures/reader-boundary.svg" }}

KiCad sub-sheets and xschem or gEDA symbol libraries live in other files. Their readers still open
no second file. The `Loader` builds an opener closure and passes it in, so all file I/O happens in
one place.

The `Loader` also carries the configuration a reader needs beyond the file. Abridged from
`readers/formats/loader.go`:

```go
type Loader struct {
    SymbolPaths []string
    Lexicon     *classify.Lexicon
    FS          fs.FS // nil = the host filesystem
}
```

Build a sibling's name with `l.Sibling(designPath, ref)`, never `filepath.Join`. An `fs.FS` path is
always slash-separated, and the host filesystem uses the platform's separator. A reader that joins
paths itself finds siblings on unix and silently misses them on Windows under an FS.

For KiCad, the adapter reads the root schematic. It hands the reader one opener for child sheets,
resolved against the root's directory, and one for external symbol libraries:

```go
d, _, err := kicad.ReadSchematicHierarchyNetsWithSymbols(
    path, content, l.sheetOpener(path), l.kicadSymOpener(path))
```

If your format has this shape, make the parser take an opener closure. Build the closure in the
registry adapter, following `sheetOpener` in `readers/formats/registry.go` and `symbolOpener` in
`readers/formats/loader.go`.

A diagnostic that depends on referenced files has to handle a failed resolution. An unresolved
symbol drops its pins, so wire ends meant to end on it read as dangling. Gate such a check on full
resolution, or it reports phantom findings.

## A format that is a directory

An ODB++ design is a directory tree, the job (agni issue 1250). `readers/odb` takes an `fs.FS`
rooted at the job. The registry adapter builds that `fs.FS` over the `Loader`, so every file still
goes through `l.Open` and is recorded for the cache. `internal/archivefs` reads an archive of a job as
its folder (agni issue 1591).

One file inside the job, `matrix/matrix`, enters it, and `lowerExt` gives that path a key of its own.
`ListDesignFiles` and the folder proposer need the job's whole extent, and both ask
`formats.DesignRoot`. A second directory format would answer through it too.

## What the Loader does after your reader returns

{{ includeFile "figures/build-format-reader-passes.svg" }}

`Loader.ReadDesign` picks the reader by extension, runs it, and then runs format-neutral passes
(`readers/formats/loader.go`). It is `ParseDesign` followed by `DeriveDesign`:

```go
// ParseDesign
d, err := f.Design(l, path)
// ...
relocateSources(d, l.sourceName()) // locators name the mount path, not the host path
netgraph.StampNetIDs(d)            // deterministic per-instance net ids

// DeriveDesign(d, lex, deviceClassFor)
lex.StampMPN(d)                    // fill ir.Component.mpn from the aliases or the part type
lex.StampManufacturer(d)           // fill ir.Component.manufacturer the same way
lex.Stamp(d)                       // component device_classes
lex.StampPowerInPins(d)            // fill POWER_IN on under-typed supply pins
lex.StampNetRoles(d)               // net roles (ir.Role) from the naming lexicon
lex.StampValues(d)                 // component values as machine-comparable quantities
classify.StampClassesFromSpecs(d, nil, deviceClassFor) // device classes a datasheet states
lex.StampProperties(d)             // every entity's properties, each with its source
kicad.DropWireNets(d)              // drop the KiCad net solve only the geometry read uses
```

A server and the browser engine keep one parse and derive it again for each overlay (agni issue
1061). So a new pass goes in the half that matches what it reads. A pass in `ParseDesign` that reads a
vocabulary would keep its output under one project's conventions and serve it under another's.

Build a faithful IR of components, nets, pins and provenance, and leave the derived facts to the
passes. EDIF types every supply pin as a plain input, and `StampPowerInPins` fixes that afterwards.

### Getting the part number wrong fails quietly

Record the manufacturer part number wherever your grammar states it, under whatever key the format
spells it. If the format puts it on the part type, record it there. `StampMPN` fills the typed
`ir.Component.mpn` field. It tries the component's own attributes under each alias first, then the
component's part type.

Do not write your own promotion. Telesis records the number on the part type. When promotion lived
inside the EDIF reader, `component.mpn` came back empty for every `.tel` component. That silently
disabled the datasheet tier on that format (agni issue 519). Nothing failed, because a parameter rule
with no part number cannot tell "no datasheet seeded" from "this format never delivers one".

A new spelling of the key goes in `classify.MPNAliases`, never in your reader. Every reader shares
that vocabulary, and a project extends it with the lexicon's `attribute.mpn` without touching either.
Keep a format's other fields where the attribute keys can reach them. Put them on the component
section if classification should not read them as part text.

## Reconcile against the IR, not against your format

Do not add an IR field unless a second format would populate it. A field only one reader can fill is
usually a modeling mistake. If no other format could carry the concept, the fact belongs in
provenance or a derived pass.

## Verify against real files

Unit tests use tiny hand-authored fixtures in the package's `testdata/`, loaded with an
`os.ReadFile` helper rather than inline raw strings. Rotation, mirror and dialect errors do not show
up in a small fixture, so also check real files.

1. Run `agni stats` and `agni diff` over real exports.
2. For a geometry reader, render a real file to PNG and look at it.
3. For a board reader, cross-check the DRC counts against `kicad-cli pcb drc` where a KiCad
   equivalent exists.

[Native verification](../native-verification/) covers using a format's own tool as an oracle.

## Ship an example

A reader ships with a runnable example under `examples/`, one directory per feature over the shared
`common` package. Each example is its own Go module, which keeps demo code out of the engine's
`go.mod`. The narration goes in a sidecar `walkthrough.md`, not in Go string literals.
`examples/CONVENTIONS.md` has the layout, and `examples/read-and-stats/` is the reference to copy.
