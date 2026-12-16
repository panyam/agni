---
title: "Extending and embedding the engine"
description: "Add your own readers and rules to the engine, and run it inside your own program, without forking it."
---

An extension is a private Go module that builds on the public Agni engine without forking it. It
can do two things, and this page walks from an empty directory to an extension that does both.

- It extends the engine. It registers its own format readers, rules and fact relations through the
  public registration points.
- It embeds the engine. It composes the engine with `agni.New` inside its own program and serves its
  own catalog through the service tier.

A program in another language calls agni through the CLI or a server instead, as
[Calling agni from another language](../other-languages/) describes. Two modules under `examples/`
back this guide. `extension-template` is a bare scaffold to copy. `extension` is a worked example,
with a `.acme` reader and a rule that fires.

## Prerequisites

Go 1.27.5 or later and the public engine module `github.com/panyam/agni`. An extension depends on
the engine, and never the reverse, so your private code never enters the open-source repo.

## Create the module

```
mkdir my-extension && cd my-extension
go mod init github.com/yourorg/my-extension
go get github.com/panyam/agni@latest
```

Your `go.mod` requires a published engine version. The in-repo template builds against the working
tree through `replace => ../..`. A real extension deletes that line and pins a release, as the
template's `go.mod` TODOs say.

## Register a custom reader with `formats.Register`

A reader takes an `io.Reader` and returns an `*ir.Design`. The engine's `Loader` owns file I/O, so
the reader never opens a file itself. [Adding a format reader](../format-reader/) covers the rules.
Register one `formats.Format` per extension:

```go
package myfmt

import (
    "github.com/panyam/agni/readers/formats"
    ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func init() {
    formats.Register(&formats.Format{
        Ext:  ".myfmt",       // lowercase, with the dot
        Name: "myfmt",        // the file-tree / UI label
        Design: func(l *formats.Loader, path string) (*ir.Design, error) {
            f, err := l.Open(path) // the Loader owns file I/O
            if err != nil { return nil, err }
            defer f.Close()
            return Read(f, path) // Read is your io.Reader-pure parser
        },
        // Set Geometry and/or Board too if your format carries a faithful schematic or a board.
    })
}
```

The extension then resolves in the CLI reader dispatch, the file-tree label and the
supported-extensions list. The built-in readers register the same way, through one table.

## Register private rules with `check.RegisterSource`

A rule is a typed `check.Rule` value with an `Eval` over the `check.Model`. Group your rules as a
named source and register it:

```go
package myrules

import (
    "context"

    "github.com/panyam/agni/core/check"
)

func init() {
    check.RegisterSource(check.NewSource("myco", []*check.Rule{noExperimentalRefDes}))
}

var noExperimentalRefDes = &check.Rule{
    Name:     "no-experimental-refdes",
    Severity: "warning",
    Summary:  "house rule: an X-prefixed ref-des is experimental, not for production",
    Reads:    []string{"component.ref_des"},
    Tags:     map[string]string{check.KeyCategory: "house-style"},
    Eval: check.FailuresOnly(func(ctx context.Context, m check.Model) []check.Finding {
        var out []check.Finding
        for _, c := range m.Components() {
            if len(c.RefDes) > 0 && c.RefDes[0] == 'X' {
                out = append(out, check.Finding{Kind: check.KindComponent, Subject: c.RefDes,
                    Message: "experimental part in a production design"})
            }
        }
        return out
    }),
}
```

Your rules appear in the catalog as `myco/<rule>`, so they never shadow a built-in. Any binary that
imports your package runs them beside the built-ins. They do not join the built-in Spec-twin
regression suite.

## Go is one of four ways to write a rule

{{ includeFile "figures/build-extending-rule-shapes.svg" }}

Go has the fewest limits, and it is often not the shape you want. `check.Rule` is the primitive, and
three other shapes compile to it. Your extension can register any of them:

```go
check.RegisterSource(check.NewSource("myco", myGoRules))          // Go
check.RegisterSource(profiles.Source("myco-buses", myProfiles))   // interface profiles
check.RegisterSource(intent.Source("intent", myDeclaration))      // a design-intent declaration
```

Datalog is the fourth. `query.RuleFromQuery` compiles a parsed query into a rule. A wrong query
returns an error at composition, never a rule that reports a clean board.

| Shape | Use it when |
|---|---|
| Interface profile | You describe a bus, and an architect owns the knowledge. A new interface is a data value and needs no rebuild. |
| Intent declaration | The fact lives outside the design, such as a rail's current budget. |
| Datalog query | The query vocabulary expresses the question. |
| Go | The question needs a traversal or a pairwise join the vocabulary does not express. |

[How a rule gets written](../../architecture/rules-and-checks/#how-a-rule-gets-written) has the axis
in full.

## Replace built-in rules instead of adding to them

A source normally ADDS to the catalog. A source that implements `check.SupersedingSource` instead
REPLACES the rules it names:

```go
check.NewSupersedingSource("myco", rules,
    check.Facets{Names: []string{"decoupling-missing"}})
```

Each `Facets` selects what to drop, in the grammar `Filter` uses. `Names` replaces single rules,
and `Tags` replaces a family. A source's declaration never applies to its own rules, so a
replacement cannot delete itself. `Catalog.Without(Facets)` drops rules without owning a source.

A profile that carries a built-in's name supersedes that built-in's rules. Say a naming map re-binds
`SPI_NOR` to your own net-name suffixes. That map replaces the engine's reading of the interface.
[Interface profiles](../../guide/interface-profiles/) covers the YAML.

Running both invents failures. A map that re-binds some roles leaves the built-in profile still
anchored, and it reports each re-bound role as a missing signal. Your profile reads the same board
clean. A map that re-binds the anchor role leaves the built-in nothing to anchor on, and nothing shows.
So a convention closer to the engine's produces more spurious failures than one further from it.

A removed rule prints nothing, and a report with removed rules looks like one where they ran clean.
So the CLI prints a `note:` to stderr naming each dropped rule and the source that dropped it.

## Compose in main

An extension uses the public registration points the standard library uses. Your module is the
fourth source in the shape [Stack and platform](../../architecture/stack/) draws:

{{ includeFile "figures/engine-layers.svg" }}

Blank-import your reader and rule packages so their `init` runs. Blank-import the engine's own four,
then compose with `agni.New`:

```go
package main

import (
    "context"
    "log"

    "github.com/panyam/agni"
    "github.com/panyam/agni/core/check"
    "github.com/panyam/agni/readers/formats"

    _ "github.com/yourorg/my-extension/myfmt"
    _ "github.com/yourorg/my-extension/myrules"

    _ "github.com/panyam/agni/stdlib/relations"     // the fact base every datalog rule reads
    _ "github.com/panyam/agni/stdlib/reviewquery"   // compiles a manifest's inline queries
    _ "github.com/panyam/agni/stdlib/rules/builtin" // the shipped EE rule catalog
    _ "github.com/panyam/agni/stdlib/rules/datalog" // the datalog-authored rule suite
)

func main() {
    engine, err := agni.New()
    if err != nil {
        log.Fatal(err)
    }
    for _, w := range engine.Warnings() {
        log.Println("note:", w)
    }
    d, _ := (&formats.Loader{}).ReadDesign("design.myfmt")
    findings, err := check.Run(context.Background(), check.NewModel(d), engine.Catalog().Rules())
    if err != nil {
        log.Fatal(err)
    }
    // ... report findings
}
```

**Compose through `agni.New` rather than calling `check.DefaultCatalog` directly.** The four blank
imports are four independent registration points. Three of them fail silently when a binary misses
one, and every design then reports clean. `New` checks each one.

| Import | Registers | When missing, `New` |
|---|---|---|
| `stdlib/relations` | the fact base every datalog rule reads | returns `MissingRelationsError` |
| `stdlib/rules/builtin` | the shipped EE rule catalog | returns `MissingBuiltinsError` |
| `stdlib/rules/datalog` | the datalog-authored rule suite | adds a `Warnings()` entry, unless `agni.WithoutDatalogRules()` |
| `stdlib/reviewquery` | the compiler for a manifest's inline queries | adds a `Warnings()` entry |

Config reaches `New` as a VALUE, never as a path, because reading files is the caller's business:

```go
ps, _ := profiles.LoadDir("profiles")        // you read it
engine, err := agni.New(
    agni.WithProfiles(ps),
    agni.WithSources(check.NewSource("myco", myRules)),
    agni.WithFSProjectStore(agni.Tree{Mount: "boards", FS: os.DirFS("/srv/boards")}),
)
```

A design's intent is not an engine option, because it belongs to one board. A design declares it in
the `intent:` section of its `design.yaml`, and the project store reads it. The catalog uses it, and
the model reads which connectors are internal from it (agni issue 831). A caller with its own
declaration sends it as `AnalysisConfig.intent`, which replaces the design's intent for that run.
`intent.LoadFileProto` reads one from a file.

`WithFSProjectStore` gives you the shipped directory-walking project store, and its package remains
private. A deployment that outgrows directories implements `service.ProjectStore` and passes
`WithProjectStore`.

## Registering from init or from main

Both styles work.

- From `init`, as an import side effect, the way the standard library's image readers register. One
  blank import wires an extension in. The template does this.
- From `main`. Drop the `init` and call `formats.Register` and `check.RegisterSource` yourself. The
  wiring is visible and has no hidden ordering. Prefer it when a binary composes several extensions.

## Verify

```
go build ./... && go test ./...
```

Add a smoke test that your reader loads a fixture and your rule fires, shaped like the template's
`template_test.go` or `examples/extension/extension_test.go`.

## Serve your own catalog with the service tier

{{ includeFile "figures/build-extending-services.svg" }}

The public `service` package runs the engine's application layer over your catalog (C13). Its impls
are transport-neutral. They carry plain protobuf signatures and take every I/O concern as a port:

```go
checkSvc, reviewSvc := engine.RuleServices(agni.RuleServiceDeps{
    Loader:      myLoader,
    ReviewStore: myStore,
    Specs:       mySpecs,
})
resp, err := checkSvc.ListRules(ctx, &webapi.ListRulesRequest{})
```

The two come back together over one catalog. A rule missing from a catalog looks like a rule that
ran and found nothing, so the two surfaces must not differ (WS3-048).

- `service.ProjectStore` answers which projects and designs exist and which design an artifact
  belongs to. A deployment backed by a PLM system or an index implements it. It speaks `mounts.URI`,
  the `mount://` name from goapplib storage's `mounts` package.
- `service.ConfigResolver` resolves what a project's analysis config points at. It returns a
  `service.ResolvedConfig` with rule sources, a parameter provider and symbol paths.

`CheckService.ListRules` maps its catalog to the wire, and the web console resolves its filter
bundles against that answer. Your rules reach the console with no static rule table to update.

## The CLI is not yet reusable

The service tier is reusable, and the command line over it is not yet. `my-extension serve` with the
stock flags would need an exported command root, and `cmd/agni` is `package main`. Until it exports
one, compose the library and the services as above.
