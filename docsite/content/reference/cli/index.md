---
title: "Command reference"
description: "Every agni command and its flags, generated from the CLI's own help."
---

This page and the pages under it are generated from `agni <command> --help` by `make cli-docs`, so they match the CLI they were built with. [CLI reference]({{.Site.PathPrefix}}/guide/cli-reference/) lists the global flags every command takes, the `agni.yaml` file and the formats agni reads.

## Read one design

| Command | What it does |
|---|---|
| [board](board/) | Write a board's geometry: counts, or the whole message in JSON or binary protobuf |
| [check](check/) | Run structural rule checks over one design |
| [checklists](checklists/) | List the review checklists a design's project or a server's rule set declares |
| [explain](explain/) | Say what a net, a pin or a part is claimed to be, by which source, and where the claims disagree |
| [lengths](lengths/) | Measure nets' routed lengths, vias, skew and delay on the board |
| [lexicon](lexicon/) | Show the naming vocabulary a design is read with, why a net has its roles, and what a convention would change |
| [params](params/) | Print one part's datasheet record: every parameter with its conditions, pins, citations, and verification state |
| [pinmap](pinmap/) | Draft a pin map for one device from the netlist, with each pin's far end |
| [query](query/) | Search the design fact base with a datalog query |
| [review](review/) | Run a review checklist (manifest) over one or more designs and report per-item outcomes |
| [stackup](stackup/) | Print a board's layer stack: each layer's kind, thickness and material |
| [stats](stats/) | Print component/section/net counts for one design |
| [trace](trace/) | Show the series path between two pins, and what sits on it |
| [walk](walk/) | Show the nets and parts around a part, hop by hop |

## Draw, convert and summarize a design

| Command | What it does |
|---|---|
| [emit](emit/) | Convert a design to IPC-2581 or an EDIF netlist (any input format; stdout if out omitted) |
| [intake](intake/) | Extract a SANITIZED design summary (parts, classes, rails-by-nominal, anomalies) safe to cross the confidentiality boundary |
| [render](render/) | Render a design: faithful schematic geometry, or an auto-laid-out netlist graph |
| [tabulate](tabulate/) | Project an answer agni returned into tables, the rows every csv and workbook carries |
| [trial](trial/) | Try agni on a design and write a report that holds nothing from it |

## Compare two revisions

| Command | What it does |
|---|---|
| [diff](diff/) | Structural diff between two revisions of a design, or between one design's schematic and board |

## Start a project

| Command | What it does |
|---|---|
| [propose](propose/) | Propose the designs a folder or an archive of files makes, as design.yaml text |
| [start](start/) | Scaffold a review project around an existing design file |

## Look at a design

| Command | What it does |
|---|---|
| [mcp](mcp/) | Serve agni's analysis to an LLM client over the Model Context Protocol, on stdio |
| [native](native/) | Render or open a design with its own EDA tool (KiCad, xschem, Lepton) |
| [open](open/) | Serve one design and print the URL that shows it |
| [serve](serve/) | Serve the web viewer (static assets + Connect API) over HTTP for local development |
| [site](site/) | Write the browser-only demo as static files for a static host |

## Keep a run

| Command | What it does |
|---|---|
| [import-results](import-results/) | Import another tool's check report as a check-result document |
| [results](results/) | Render a written check-result document |

## Work with an agni server

| Command | What it does |
|---|---|
| [config](config/) | Keep a project.yaml's sections on a server, each as a resource of its kind |
| [connections](connections/) | List, add and remove the sign-ins an agni server reads private repos through |
| [designs](designs/) | Create, list and change the designs an agni server keeps, and put their artifacts |
| [healthcheck](healthcheck/) | Probe a running server's /healthz and exit non-zero if it is unhealthy |
| [libraries](libraries/) | Keep libraries, how to read a design, on an agni server |
| [login](login/) | Sign in to an agni server from a terminal, with GitHub, its OpenID Connect provider or a local account, and keep the token it mints |
| [mounts](mounts/) | List an agni server's mounts, and add or remove a GitHub mount while it runs |
| [operations](operations/) | List and wait on the work an agni server does on its designs, such as preparing a write |
| [projects](projects/) | Create projects on an agni server, and move series into them |
| [reports](reports/) | Check a design an agni server keeps against rule sets, and keep the run under the design |
| [rulesets](rulesets/) | Keep rule sets, what to check a design for, on an agni server |
| [series](series/) | Make, list, rename and archive the series of revisions an agni server keeps |
| [token](token/) | Make, list and revoke the tokens an agni serve `--auth` tokens accepts |
| [users](users/) | Add, list, remove and reset the local accounts an agni serve `--local-accounts` signs people in with |

## Develop and operate agni

| Command | What it does |
|---|---|
| [census](census/) | Report source constructs not classified in the reader-coverage census manifests |
| [telemetry](telemetry/) | Work with an app's OpenTelemetry output |
| [validate](validate/) | Reader-health smoke: read every design file and check structural invariants |
| [version](version/) | Print the version, revision, and toolchain of this build |

