---
title: "Running the server"
description: "Bring up the web viewer on your own machine with Docker, and bring your designs with you."
---

The [viewer](../../architecture/web-app/) is a server you run yourself. A team opens it in a browser
and nobody installs a toolchain. For the CLI alone, read [Getting started](../getting-started/).

{{ includeFile "figures/running-the-server-overview.svg" }}

## The one-liner

```
docker run -p 8080:8080 -v ~/boards:/workspace/boards ghcr.io/panyam/agni:v0.1.1
```

Open `http://localhost:8080`. Your boards are in the file tree on the left, under a mount named
`boards`. With no `-v` the server serves the two demo boards baked into the image.

The examples pin a version, as [Getting started](../getting-started/#install) does, so a report names
its build. [The package page](https://github.com/panyam/agni/pkgs/container/agni) lists every version,
and `:latest` tracks the newest.

## Bringing your designs

Every subdirectory of `/workspace` becomes a mount named after itself. Add one `-v` per folder:

```
docker run -p 8080:8080 \
  -v ~/boards:/workspace/boards \
  -v ~/datasheets:/workspace/datasheets \
  ghcr.io/panyam/agni:v0.1.1
```

That gives two mounts, `boards` and `datasheets`.

{{ includeFile "figures/mount-topology.svg" }}

- The server refuses any path that escapes its mount.
- A symbolic link is followed only by a relative path inside the same mount. Any other link reads as
  missing (agni issue 1759).
- Dotfile directories, such as `.git`, are skipped.

## Without Docker

Run the binary directly and you supply the viewer's built assets, which the image carries:

```
agni serve --addr :8080 --mount boards=~/boards --web-dir /path/to/agni/web
```

`--web-dir` holds the viewer's `templates/` and built `static/*.js`, not designs. It defaults to
`web`, where a repo checkout keeps them.

With no web dir named and no `./web`:

| Build | `agni serve` serves |
|---|---|
| A release, such as `go install` of a release tag or `make install` in a clean checkout of `v0.15.14` | the viewer bundle its release attached |
| Anything else, such as `make agni` on a branch, `go install ...@main` or uncommitted changes | the API alone |

`agni version` prints a tag for a release build. An API-only run says so on stderr, and `/` answers
with a short text page. The Connect API and `/healthz` work, so a script or the
[Python client](../../build/other-languages/) needs nothing more.

A named web dir must exist and hold a built viewer. A `./web` with templates and no bundle also stops
the run, as in a checkout that has not run `make ui`.

To avoid typing it every time:

| where you put it | what it suits |
|---|---|
| `web_dir:` in an `agni.yaml` ([machine configuration](../cli-reference/#machine-configuration-in-agniyaml)) | per-directory, and it travels with a checkout |
| `AGNI_WEB_DIR` in the environment | an installed binary whose assets sit at a fixed path |

A run says on stderr when the value came from the environment.

**For one design, use [`agni open`](../../reference/cli/open/).** It picks a free port and prints
the board's URL. Use `agni serve` for several designs, or for a server other people reach.

## Symbol libraries are already there

Some schematics name their symbols and need the library to resolve to a pin-level
{{ explainable "netlist" }}. The image ships the KiCad, xschem and gEDA libraries and points
`--symbol-path` at all three. They are most of its ~340MB.

Without them a design reads short, with fewer components, nets and findings, and no error. If your
counts look low, check this first.

## Running one-shot commands

The image's entrypoint is the `agni` binary, so any subcommand runs with the server's environment:

```
docker run -v ~/boards:/workspace/boards ghcr.io/panyam/agni:v0.1.1 \
  check /workspace/boards/board.kicad_pro --format json
```

This suits CI, where the gate then runs the viewer's engine and symbol data. At your desk, install
[the CLI](../cli-reference/).

## Asking a running server from the CLI

A running server keeps what it read ([Kept reads](../server-performance/#kept-reads)). `--remote` on
`query`, `check`, `trace` and `review` sends the request there:

```
agni query designs/board --remote http://localhost:8080 'component.mpn(?r, ?m) => count(?r)'
```

The output matches the local command's. On the Jetson board, end to end:

| Command | Local | Warm `--remote` |
|---|---|---|
| query | 0.33 s | 0.02 s |
| check | 1.39 s | 0.18 s |

- The design's files go with the request, so the server needs no copy (agni issue 1061). The CLI
  sends a manifest of the design's folder, its project descriptor and the config directories it
  names. The server asks only for contents it lacks.
- The server keeps sent files up to `--upload-max-bytes`, 1 GB by default. `0` takes none.
- `--datasheets`, `--profile-path` and `--timing` are refused. The server uses its own corpus and
  profiles, and its `--slow-request` and the `Agni-Timing` header time the request.
- A review is scored and returned, not stored.
- `stats`, `diff`, `render` and the other commands run locally.

## Health

`GET /healthz` returns 200 while the server is up, and the image's `HEALTHCHECK` calls
`agni healthcheck` against it. The probe says only that the process serves HTTP. Mounts, rules and
parameters are checked at startup, so a misconfigured server never listens.

## House rules for the whole server

`agni serve` takes no conventions or profiles at start (agni issue 456). A server keeps a team's
house rules as resources, so every replica reads the same ones.

- `lexicons/default` holds the vocabulary a design reads under when nothing names a lexicon. The
  server makes it from the built-in vocabulary at start when it is missing, and a team edits it on
  its page. `agni config reset-lexicon` writes a newer release's built-in vocabulary into a draft of
  it (agni issue 2679).
- A rule set holds profiles, naming rules and checklists. A project's default rule sets apply them
  to its designs. See [interface profiles](../interface-profiles/) and
  [naming conventions](../naming-conventions/).
- `agni config push ./houserules --remote http://localhost:8080` writes a folder's `project.yaml`
  into these resources.

## The datasheet service

The datasheets workbench is a separate service, `agnids`, with its own mounts and the docling
environment. It only reads its mounts. Extracted doc-IR and saved annotations go in the corpus store
that `--corpus` names, keyed by each PDF's hash:

```
agnids serve --addr :8090 --mount ds=~/datasheets --corpus ~/corpus --web-dir /path/to/agni/datasheet/web --viewer-url http://host:8080
```

- Its web assets are `datasheet/web`, built by `make ui`. From a checkout,
  `make dsserve DATASHEET_DIR=~/datasheets` runs it.
- `agni serve --workbench-url` shows a Datasheets card on the landing page, and `agnids serve
  --viewer-url` links the workbench home.
- `agni serve --datasheets http://host:8090` reads the published PartSpecs in the corpus
  ([Datasheets](../datasheets/#serving-a-shared-corpus)).

### The datasheet service image

Every release publishes `ghcr.io/panyam/agnids` from `agni`'s tag. It carries docling and its models,
so "Extract (first pass)" works offline, and it is about 3.7GB.

```
docker run -p 8090:8090 --user $(id -u):$(id -g) -v ~/datasheets/ti:/datasheets/ti:ro -v ~/corpus:/corpus ghcr.io/panyam/agnids:latest
```

- Each subdirectory of `/datasheets` becomes a mount, and it can be read-only.
- `/corpus` holds the drafts, the published specs and, under `derived/`, each PDF's doc-IR and
  annotations. Mount a directory there to keep them.
- Mount the `agni` volume read-only at `/var/lib/agni` to see the mounts `agni serve` made at runtime.
  A new one shows within a second.
- A doc-IR or annotations folder an older agnids wrote beside a PDF is read when the store has none.

To link the workbench back to a viewer, pass the whole command, since arguments after the image replace
the default:

```
docker run -p 8090:8090 -v ~/datasheets/ti:/datasheets/ti ghcr.io/panyam/agnids:latest \
  serve --addr :8090 --mount-root /datasheets --web-dir /srv/agnids/web --corpus /corpus \
  --pdf2doc "/opt/docling/bin/python /opt/agnids/pdf2doc.py" --viewer-url http://host:8080
```

## Writes and file ownership

`agnids` writes annotations, doc-IR, drafts and specs. The `agni` image writes only to `--store` and
`--uploads`. Both containers run as uid 10001, never as root.

| Host | Files the container writes |
|---|---|
| **Docker Desktop** (macOS, Windows) | appear owned by your account, with nothing to configure |
| **Linux** | arrive owned by uid 10001, and you may not be able to edit them |

On Linux, run as yourself:

```
docker run --user $(id -u):$(id -g) -p 8090:8090 -v ~/datasheets/ti:/datasheets/ti ghcr.io/panyam/agnids:latest
```

## What is not in the image

The `agni` image leaves out two large external programs:

- `agni native render/open` drives the format's own tool (`kicad-cli`, xschem, Lepton). See
  [native verification](../../build/native-verification/).
- Datasheet extraction lives in [the datasheet service image](#the-datasheet-service-image).

## More about the server

- [Keeping designs on a server](../server-designs/): the store and the uploads, revisions, mounts
  made at runtime, links to repos and buckets, review runs and acknowledgements.
- [Sharing a server and signing in](../server-sign-in/): TLS, Kubernetes, private repos, and signing
  in with GitHub, your identity provider or a local account.
- [A server's performance](../server-performance/): kept reads, replicas, prepared answers, memory,
  work budgets and where a request's time goes.
