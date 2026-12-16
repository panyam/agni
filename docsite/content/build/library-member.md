---
title: "Adding a library member"
description: "Derived relations agni ships in Datalog: when a question belongs in the library, how to write a member, and the edits that ship it."
---

Most relations a query calls, such as `component.net` and `pin.type`, are projected from the design
in Go. agni also ships a small library of derived relations, written in Datalog under `stdlib/lib`.
A query calls a member like any other relation, and `agni query --relations` shows which kind each
one is. The members are listed under "derived" in
the [relations catalog](../../reference/relations/), each with its own page.

## Where a question belongs

{{ includeFile "figures/build-library-member-where.svg" }}

A derived question lives in one of three places.

- **Inline**, as a rule ahead of the goal or in a query set's preamble, when one report asks it.
  The netlist audit defines `mpn_probed` inline.
- **In the library**, when many queries ask it as general hardware practice.
- **As a Go base relation in `stdlib/relations`**, when many Go rules need a plain projection of
  the Model on every run. `component.net_count` is one, though Datalog could count it.

A Go rule or a `check.Spec` can read a library member through `check.DerivedRows` (agni issue 739).
The circuit shapes `net.connectors_unfitted` and `net.unfitted_strap_pair` are read that way, and
[Circuit shapes](../circuit-shapes/#writing-a-shape-in-datalog) walks through one.

A module takes no parameters, so a question built from a profile's values, such as a clamp class,
cannot be a member. `stdlib/profiles` generates its rules per profile instead.

## Writing a member

Each file in `stdlib/lib` is one module, and the file's name gives the module's path. Rules in
`component.dl` define members of `component`. A member sits beside the base relations of its
module, and nothing in its path marks it as derived.

```
# A net at least one test point sits on, so a probe can land on it during bring-up or in-circuit test.
has_test_point(?n: net) :- component.net(?tp, ?n), component.class(?tp, "test_point");
```

Every member follows four conventions.

- **The head names the member bare.** `has_test_point` in `net.dl` defines `net.has_test_point`.
  A qualified head is refused.
- **The head declares every argument's type**, `?n: net` or `?r: component`. The viewer uses it to
  make a cell clickable, and a test refuses an inferred type.
- **The `#` comment directly above the first rule is the one-line summary.** The catalog, the
  picker and `--relations` show it.
- **Names resolve the way a module reads them.** In a clause a bare name is a member of the same
  module, and a dotted name is a full path. So `component.dl` writes `two_terminal(...)` and
  `net.has_test_point(...)`. A member whose name starts with `_` is private to its module and gets
  no path.

When a member answers nothing for a net you expected, bind the net in a query and add `--why-not`.
The answer follows the call into the member's rule and names the clause that refused the net, three
levels deep (see [Querying](../../guide/querying/#see-why-an-answer-is-empty-why-not)).

`TestShippedModulesLintClean` holds every shipped member to jaala's lint. Two atoms of one relation
that differ in one variable fail it when nothing compares the variables, since both may bind one
value. A project's own module gets the same lint as a warning on each query (see
[Querying](../../guide/querying/#warnings-about-a-query-that-ran-lint)).

## Its page

Every member has a reference page in `stdlib/lib/docs/<path>.md`, written from
`stdlib/lib/docs/_TEMPLATE.md`. The page says what a row means, its edge cases, why it matters on a
real board, its shape as a join, and two example queries. It never restates the rules.
`make catalog-docs` appends a "How it is defined" section with the typed signature and every
clause. The viewer's detail panel gets the same text through `Registry.Doc`.

## The edits

1. The rule in `stdlib/lib/<module>.dl`, with its `#` summary and a typed head.
2. Its page in `stdlib/lib/docs/<path>.md`.
3. `service/testdata/columnkinds.golden`, regenerated with
   `UPDATE_GOLDEN=1 go test ./service/ -run TestColumnKindsMatchGolden`. A new member only adds
   lines, so any other change in the diff means an existing column retyped.
4. `make catalog-docs`, then commit what it wrote, since `catalog-docs-check` reads `git status`.

Tests in `stdlib/lib/lib_test.go` hold the library to this.

| Test | Refuses |
|---|---|
| `TestEveryMemberIsDocumentedAndTyped` | a member with no summary or an inferred type |
| `TestEveryMemberHasItsDoc` | a member without a page, and a page without a member |
| `TestDocQueriesValidate` | a query on a page that does not validate |
| `TestLibraryMembersAnswerOnTheProbeDesign` | a member that answers wrong on the probe design |

Add a row for a new member to `TestLibraryMembersAnswerOnTheProbeDesign`. The probe design has a
part in each case the member separates. Red-check the row by breaking the rule it tests.

## Why the modules register together

The fact layer checks the whole vocabulary at every registration, so a broken module panics at load.
`component.dl` reads `net.has_test_point` and sorts first, so registered alone it would be refused
before `net.dl` arrived. `stdlib/lib` registers every module in one call, `facts.RegisterModules`, and then its docs
with `facts.RegisterDocs`.

## A project's own library

{{ includeFile "figures/build-library-member-tiers.svg" }}

A question only one team asks belongs in that team's project. A `lib/` directory beside
`project.yaml` has the layout of `stdlib/lib`, one module per `<module.path>.dl` file and optional
pages in `lib/docs/<member.path>.md`. A project member can join a shipped module (`lib/net.dl` adds
to `net`) or start its own (`lib/house.dl` starts `house`). It reads the shipped relations and
library like any query does.

`examples/tutorial-project/lib/house.dl` defines `house.pmic_rail` from the team's `PMIC_` naming
convention, and `agni query --relations house --design <design>` lists it.

- **A project member cannot replace a shipped one.** The read fails and names the file and the
  path. Otherwise one query would answer two ways in two projects.
- **A module that does not compose fails the read**, naming the library directory and the module.
- **Outside the project the members do not exist.**
- **A checklist's inline queries read it too** (agni issue 779). Interface profiles do not, because
  their queries are generated from the profile's fields.

`lib: [lib]` in `project.yaml` names the library. Each entry is a directory or a single `.dl` file,
and a design may name more of its own. Without the line agni reads no library, even with the
directory in place.

## Sending a library with a request

A script, a CI job, a generated client or the viewer can send a library with the request instead
(agni issue 788). `AnalysisConfig.library_modules` carries each module's path, text and a `source`
for errors to name, and `library_docs` carries optional pages. These modules compose like a `lib/`
directory's and join the design's project library.

- Two modules that define the same member are refused, and the error names both.
- The same module sent twice counts once, as when `--lib` names a project's own `lib/`.

`--lib <dir>` reads a directory laid out as `lib/` and sends it this way.

```
agni query designs/board/board.edn 'house.pmic_rail(?n) => ?n' --lib ../house-lib
```

From Python, both transports send the modules.

```python
client.run_query(
    uri="mount://designs/board.edn",
    query="house.pmic_rail(?n) => ?n",
    overlay={"config": {"library_modules": [{"path": "house", "text": open("lib/house.dl").read()}]}},
)
```

## Calling the library from a checklist

A review manifest's `query:` item compiles against the review's vocabulary, as the figure above
shows. The tutorial project's `house` checklist, under `checklists:` in `project.yaml`, calls the
library in item P6.

```yaml
- id: "P6"
  title: every rail the PMIC drives has a test point
  query:
    match: 'house.pmic_rail(?n), not house.pmic_probe_point(?n) => ?n'
    subject: n
    kind: net
    message: 'PMIC rail {n} has no test point'
```

`agni review boards/gateway --checklist house` and a served `CreateReview` agree on it, and both
fail on `PMIC_MAIN_12V0`. For a design in no project, `agni review --lib <dir>` sends a library.
A manifest's queries are checked when the review is created, since the library is known only then.
A misspelled member is still refused before anything runs.

## Reading the library from a shipped rule

A Go rule calls `check.DerivedRows(ctx, m, "net.connectors_unfitted")`. The rows come back as text,
one value per argument, and the rule groups them. `core/check/derived.go` memoizes the grouping on
the model, so a rule asking per net evaluates the member once.

- With no query engine in the binary the call returns `check.ErrNoDerivedReader`. The rule answers
  inconclusive, never as though nothing matched.
- The fact base projects a catalog tier only when a query first reads a relation in it. So the rule
  declares only the relations the member reads.
- The rule's package imports `stdlib/lib`, as `stdlib/rules/builtin` does, so the library and the
  engine are linked beside it.

A query-backed rule in `stdlib/rules/datalog` or `stdlib/profiles` is validated against the
process-default vocabulary at startup, and nothing orders its package's init after `stdlib/lib`'s.
So its package must import `stdlib/lib` itself, the way `stdlib/lib` imports `stdlib/relations`.
Without the import, the rule is refused at load in any binary that initializes its package first.
