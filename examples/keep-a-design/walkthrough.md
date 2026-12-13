---
title: Keep a design on a server
description: Store two revisions of a board as designs of one series, group them in a project, and see what a mounted folder will not let you change
actors:
  - id: You
    label: You
  - id: Agni
    label: agni server
---

## A design is its artifacts

Picture an engineer with a board and no folder on the server. They want the server to keep the board under a name, across a restart, and to keep the next revision beside it. A server started with `--store` and `--uploads` does that (agni issues 1694, 1739).

A design is named `designs/{design}` and holds artifacts (agni issue 1696). An artifact is one source of the design, such as a netlist, a schematic with its sheets, or a board, and replacing it replaces all its files. The server reads each artifact to find its type. It keeps the design's record in its store, and each file once, by hash, in its uploads. A design ties to no project. A project is a title and a list of design names, so one design can sit in several projects. This walkthrough builds the same two services `agni serve --store --uploads` builds, over a temporary folder, with the bundled demo project mounted read-only beside it.

## Keep the first revision {#keep}

> The client makes the series `mixer`, then the design in it with its title, then puts its netlist as an artifact. It sends the artifact's manifest first: each file's path, SHA-256 and size. The server answers with the contents it lacks, the client sends those with `UploadBlobs`, and asks again. A file the server already holds is never sent twice.

```mermaid
sequenceDiagram
You ->> Agni: CreateSeries(mixer)
You ->> Agni: CreateDesign(mixer-rev-a, series/mixer)
You ->> Agni: UpdateArtifact(netlist, manifest, allow_missing)
Agni -->> You: FAILED_PRECONDITION, BlobsMissing [1 hash]
You ->> Agni: UploadBlobs(contents)
You ->> Agni: UpdateArtifact(netlist, manifest, allow_missing)
Agni -->> You: designs/mixer-rev-a/artifacts/netlist
```

## Keep the next revision in the same series {#again}

> Each revision is a design of its own. The series numbers them as it keeps them, and each one names the revision it came after.

```mermaid
sequenceDiagram
You ->> Agni: CreateDesign(mixer-rev-b, series/mixer)
You ->> Agni: UpdateArtifact(netlist, manifest, allow_missing)
You ->> Agni: ListDesigns(series = "series/mixer")
Agni -->> You: mixer-rev-a @1, mixer-rev-b @2 after mixer-rev-a
```

## Keep a library of house names {#library}

> A library says how to read a design: its symbols, part libraries, BOM mapping and naming lexicon (agni issue 2451). It is named `libraries/{library}`, and a design names the libraries it reads under. Here the library teaches the house's rail names. What to check a design for sits in a rule set instead, `rulesets/{rule_set}`, which a check or a project names. The server hashes each, so a report can later say one changed since it ran.

```mermaid
sequenceDiagram
You ->> Agni: CreateLibrary(house, rail pattern)
Agni -->> You: libraries/house, hash A
You ->> Agni: UpdateLibrary(house, new rail pattern)
Agni -->> You: libraries/house, hash B
```

## Check a design under the library, and keep the run {#report}

> A report checks a stored design and keeps the run under the design, `designs/{design}/reports/{report}`. It reads the design under its libraries, and applies the rule sets its project and the request name. It records the design's content hash and the hash of each library and rule set. Replace the design's netlist and the report stays, marked as run on earlier files, so last week's result is still there to compare.

```mermaid
sequenceDiagram
You ->> Agni: UpdateDesign(designs/mixer-rev-b, libraries/house)
You ->> Agni: CreateReport(designs/mixer-rev-b)
Agni -->> You: designs/mixer-rev-b/reports/<id>
You ->> Agni: UpdateArtifact(netlist, new files)
You ->> Agni: GetReport(<id>)
Agni -->> You: design_changed true
```

## Group them in a project {#group}

> A series names its project, so moving `series/mixer` into `lab` moves both stored revisions with it. The project then lists them. The mounted `designs/mixer` is in no series, so it stays out.

```mermaid
sequenceDiagram
You ->> Agni: CreateProject(lab)
You ->> Agni: UpdateSeries(series/mixer, project = projects/lab)
You ->> Agni: ListDesigns(project = "projects/lab")
Agni -->> You: mixer-rev-a, mixer-rev-b
```

## A mounted folder is read-only {#mounted}

> The demo project's folder belongs to whoever mounted it. The server reads it and refuses to change it, with FAILED_PRECONDITION rather than NOT_FOUND, so the caller knows the design exists.

## Delete the project, keep the designs {#ungroup}

> A project that holds a series refuses to be deleted, with FAILED_PRECONDITION. Move the series back to `projects/global` and the delete goes through. Deleting a project deletes no design.

```mermaid
sequenceDiagram
You ->> Agni: DeleteProject(projects/lab)
Agni -->> You: FAILED_PRECONDITION, it holds series/mixer
You ->> Agni: UpdateSeries(series/mixer, project = projects/global)
You ->> Agni: DeleteProject(projects/lab)
You ->> Agni: ListDesigns()
Agni -->> You: three designs
```

## Follow a folder without running sync {#follow}

> A design's netlist links to a folder the server mounts, `lab/mixer.edn`, and follows it. Someone drops rev B's netlist into the folder, and the server's next poll reads it into the design. Nobody calls SyncDesign. Then the design is set to mark. When rev A comes back, the poll leaves the design's files alone and notes the folder's new version as `newer_version`, until a person syncs. `agni serve --poll 5m` runs the same pass on a timer, and a GitHub push webhook starts it for a repo.

```mermaid
sequenceDiagram
You ->> Agni: LinkArtifact(mixer-live/netlist, lab/mixer.edn)
Note over You: the folder's netlist changes
You ->> Agni: PollSources
Agni -->> You: mixer-live synced
You ->> Agni: UpdateDesign(on_source_change MARK)
Note over You: the folder's netlist changes again
You ->> Agni: PollSources
Agni -->> You: netlist newer_version set
```

## Follow a rule set's folder {#followruleset}

> A team keeps its house rules in a project folder, and a rule set can read them from there instead of from an upload. `LinkRuleSet` points `rulesets/house-live` at the folder the server mounts as `rules`. Someone adds a second naming rule to the folder's project.yaml, and the server's next poll reads it into the rule set, so the next check runs it. On GitHub a push webhook starts the same pass, and each report names the commit its rule sets were read at.

```mermaid
sequenceDiagram
You ->> Agni: LinkRuleSet(house-live, rules)
Note over You: a rule is added to project.yaml
You ->> Agni: PollSources
Agni -->> You: rulesets/house-live moved, two rules
```

## Keep the same records in sqlite {#sqlite}

> Every record so far was a small file under one folder. `agni serve --store sqlite:///srv/agni.db` keeps the same records as rows of one database file, with the same services over them. This step builds a second server over a sqlite file, keeps both revisions there, and lists the database's records. Each one is a design's record, with its artifacts' paths and hashes. The netlists themselves went to the uploads folder, as they did for the folder store. Runtime mounts, connections and tokens go into the same database file, in goapplib's and oneauth's tables. A postgres database or a Datastore namespace takes the same records with the same code.

```bash
agni serve --store sqlite:///srv/agni.db --uploads file:///srv/agni/files
PGPASSWORD=... agni serve --store postgres://agni@db.internal/agni --uploads file:///srv/agni/files
agni serve --store "datastore://my-project?namespace=agni" --uploads file:///srv/agni/files
```
