---
title: "Running the server"
description: "Bring up the web viewer on your own machine with Docker, and bring your designs with you."
---

The [viewer](../../architecture/web-app/) is a server you run, not a hosted service. This page is
about bringing it up on your own machine so a team can open a browser and work, rather than each
engineer installing a toolchain.

If you only want the CLI, [Getting started](../getting-started/) is the shorter path.

## The one-liner

```
docker run -p 8080:8080 -v ~/boards:/workspace/boards ghcr.io/panyam/agni:v0.1.1
```

Open `http://localhost:8080`. Your boards are in the file tree on the left, under a mount named
`boards`.

With no `-v` at all it still runs, serving the two demo boards baked into the image, so you can
confirm the thing works before pointing it at your own designs.

The examples on this page pin a version, as
[Getting started](../getting-started/#install) does, because a report is only reproducible if you can say
which build produced it. Every published version is on
[the package page](https://github.com/panyam/agni/pkgs/container/agni), and `:latest` tracks the
newest if you would rather not pin. `agni version` inside the container always tells you what you
actually have.

## Bringing your designs

Every subdirectory of `/workspace` becomes a mount named after itself. One `-v` per folder, no
flags:

```
docker run -p 8080:8080 \
  -v ~/boards:/workspace/boards \
  -v ~/datasheets:/workspace/datasheets \
  ghcr.io/panyam/agni:v0.1.1
```

That gives two mounts, `boards` and `datasheets`. Each mount is a containment boundary, because the
browser addresses files as a mount name plus a mount-relative path, never an absolute one, and the
server rejects any path that escapes its mount. A symbolic link inside a mount is followed when it
points at a file or folder in the same mount, written as a relative path. A link that leads out of
the mount, or names its target by an absolute path, reads as missing (agni issue 1759).

{{ includeFile "figures/mount-topology.svg" }}

Dotfile directories are skipped, so a `.git` sitting in a bind-mounted parent does not show up as a
design folder.

## Without Docker

The image carries the viewer's built assets and the symbol libraries, and a server needs both
beyond the engine. If you run the binary directly, you supply the viewer's built assets yourself.

```
agni serve --addr :8080 --mount boards=~/boards --web-dir /path/to/agni/web
```

`--web-dir` is the directory holding the viewer's own `templates/` and its built `static/*.js`, not a
folder of designs. It defaults to `web`. A repo checkout keeps them there, so from a checkout you can
leave it off.

With no web dir at all, a release binary finds its own viewer. A `go install` of a release tag
downloads the bundle its release attached. So does a build from a clean checkout of a release tag,
such as `make install` at `v0.15.14`. A build that is not a release has no bundle, so `agni serve`
serves the API alone. `make agni` on a branch, `go install ...@main` and a checkout with uncommitted
changes all build one. `agni version` prints a tag such as `v0.15.14` for a release build. The run says so on
stderr, and `/` answers with a short text page listing the services and how to get the viewer. The
Connect API, `/healthz`, and the rule and relation doc images all work. A script or the
[Python client](../../build/other-languages/) needs nothing more.

That only happens when NOTHING named a web dir and there is no `./web`. If you name a directory
through the flag, an `agni.yaml` or the environment, it still has to exist and hold a built viewer.
A `./web` that holds templates without its bundle also stops the run. A checkout that has not run
`make ui` is in that state. Either one is a mistake you want to hear about.

The datasheets workbench is a separate service, `agnids`, built from the `datasheet/` module. It has
its own mounts and holds the docling environment, so it deploys apart from the viewer. It only reads
its mounts. The doc-IR it extracts and the annotations people save go in its corpus store, keyed by
each PDF's hash, so `--corpus` names where they are kept:

```
agnids serve --addr :8090 --mount ds=~/datasheets --corpus ~/corpus --web-dir /path/to/agni/datasheet/web --viewer-url http://host:8080
```

Its web assets are its own, `datasheet/web`, built by `make ui`, so a workbench deployment needs no
part of the viewer's `web/`. From a checkout, `make dsserve DATASHEET_DIR=~/datasheets` runs it. The
two link to each other only when told where the other is: `agni serve --workbench-url
http://host:8090` shows the landing page's Datasheets card, and `agnids serve --viewer-url
http://host:8080` makes the workbench's heading link home. The same service can also serve a
published corpus of PartSpecs with `--corpus <dir>`. `agni serve --datasheets http://host:8090`
reads that corpus in place of a `--datasheets` directory (see
[Datasheets](../datasheets/#serving-a-shared-corpus)).

Two ways to avoid typing it every time:

| where you put it | what it suits |
|---|---|
| `web_dir:` in an `agni.yaml` ([machine configuration](../cli-reference/#machine-configuration-in-agniyaml)) | per-directory, and it travels with a checkout |
| `AGNI_WEB_DIR` in the environment | an installed binary whose assets sit at a fixed path |

A run says on stderr when the value came from the environment, because an `AGNI_WEB_DIR` exported
months ago outlives the memory of exporting it.

**For one design, reach for [`agni open`](../cli-reference/#open-design) instead.** It picks a free
port and prints the URL of the board rather than of a file browser. It finds the viewer the same way
`serve` does, and unlike `serve` it needs one, since showing a page is its whole job. `agni serve` is for several designs at once, or for a server other people reach.

## Symbol libraries are already there

Some schematics name their symbols rather than embedding them. Such a schematic needs the symbol
library before it can resolve to a pin-level {{ explainable "netlist" }}. The image ships the
KiCad, xschem, and gEDA symbol libraries and points `--symbol-path` at all three, so external
symbols resolve with nothing to install.

Without the libraries the design fails quietly. It still reads, but it reads short, with fewer
components, fewer nets, and therefore fewer findings, and no error tells you so. If your component
or net counts look low, check this first, whether you are running in Docker or not.

The libraries are most of the image's ~340MB. The size is deliberate, because a smaller
image that renders your board wrong is the worse default.

## Running one-shot commands

The image's entrypoint is the `agni` binary and the server is only its default command, so any
subcommand works with the same environment the server has:

```
docker run -v ~/boards:/workspace/boards ghcr.io/panyam/agni:v0.1.1 \
  check /workspace/boards/board.kicad_pro --format json
```

This is mostly for CI, where a container is easier than provisioning a Go toolchain, and where it
matters that the gate and the viewer run identical engine and symbol data. At your own desk,
installing the CLI is nicer. See [the CLI reference](../cli-reference/).

## Asking a running server from the CLI

Every `agni` command reads the design itself, so a second command on the same board reads and
projects it again. A running server keeps what it read (see [Kept reads](../server-performance/#kept-reads)), and
`--remote` on `query`, `check`, `trace` and `review` sends the command's request there instead:

```
agni query designs/board --remote http://localhost:8080 'component.mpn(?r, ?m) => count(?r)'
```

The output matches the local command's, because the CLI already builds a request for the server
and renders the response it gets back. On the Jetson board a warm query takes 0.02 s
end to end against 0.33 s run locally, and a check 0.18 s against 1.39 s.

The design's files go with the request, so the server needs no copy of them (agni issue 1061). The
CLI sends a manifest of the files its analysis reads. Those are the design's folder, its project's
descriptor and the config directories the project names, and `ListDesignFiles` names the same set
for a browser. The server asks for the contents it does not already hold, so a second run of an
unchanged design sends the manifest alone. A server started with `--upload-max-bytes 0` takes no
files. Otherwise it keeps what it was sent up to that limit, 1 GB by default.
The server answers with its own datasheet corpus and profiles, the ones it was started with. So
`--datasheets` and `--profile-path` are refused with `--remote` rather than ignored. So is `--timing`,
since it would time this process. The server's own `--slow-request` and the `Agni-Timing` header time
the request where it runs. The server scores and returns a review without storing it, so the review
leaves nothing in the server's list. `stats`, `diff`, `render` and the
other commands that read a design themselves still run locally.

## Health

`GET /healthz` returns 200 while the server is up. The image declares a `HEALTHCHECK` that calls
`agni healthcheck` against it, so an orchestrator gets liveness with no extra tooling in the image.

The probe reports that the process is serving HTTP and nothing more. Mounts, the rule catalog, and
the parameter set are all validated at startup, so a misconfigured server fails before it ever
listens. A 200 is not evidence that your `--profile-path` was right.

## House rules for the whole server

The catalog overlay is deployment configuration, applied once at startup to every rule-running
surface:

```
docker run -p 8080:8080 \
  -v ~/boards:/workspace/boards \
  -v ~/houserules:/etc/agni \
  ghcr.io/panyam/agni:v0.1.1 \
  serve --addr :8080 --mount-root /workspace \
        --profile-path /etc/agni/profiles \
        --conventions /etc/agni/conventions.yaml
```

Overriding the command like this replaces the default arguments, so `--mount-root` has to be
repeated. The symbol paths do not, because they come from the environment.

A profile named after a built-in supersedes the built-in for **every** design this server reads,
so point it at rules that suit the whole mounted set rather than one
project. See [interface profiles](../interface-profiles/) and
[naming conventions](../naming-conventions/).

## The datasheet service image

The datasheets workbench has an image of its own, `ghcr.io/panyam/agnids`, published by every release
from the same tag as `agni`'s. It carries `agnids`, the workbench, and the docling environment behind
the "Extract (first pass)" action, with docling's models already inside, so Extract works on a host
with no outbound network. The docling environment makes the image about 3.7GB, where `agni`'s is
about 340MB, so the two are separate images.

```
docker run -p 8090:8090 --user $(id -u):$(id -g) -v ~/datasheets/ti:/datasheets/ti:ro -v ~/corpus:/corpus ghcr.io/panyam/agnids:latest
```

Every subdirectory of `/datasheets` becomes a mount named after itself, as `/workspace` does in the
`agni` image. They can be read-only. `/corpus` is the corpus store. It holds the workbench's drafts,
the published specs that `agni serve --datasheets` reads, and under `derived/` each PDF's extracted
doc-IR and annotations, so mount a directory there to keep them. The image also reads `agni`'s
records and files from `/var/lib/agni`, so mounting the `agni` service's volume there read-only
shows the mounts `agni serve` made at runtime in the workbench too. It sees a new one within a
second, and it never writes there. A doc-IR or annotations folder an
older agnids wrote beside a PDF is still read when the store has none. To link the workbench's
heading back to a viewer, pass the whole command, because arguments after the image replace its
default rather than adding to it:

```
docker run -p 8090:8090 -v ~/datasheets/ti:/datasheets/ti ghcr.io/panyam/agnids:latest \
  serve --addr :8090 --mount-root /datasheets --web-dir /srv/agnids/web --corpus /corpus \
  --pdf2doc "/opt/docling/bin/python /opt/agnids/pdf2doc.py" --viewer-url http://host:8080
```

## Writes and file ownership

The datasheets workbench (`agnids`) writes back into what you mount. It writes an annotation or an
extracted doc-IR beside its datasheet, and a draft or a published spec into the corpus store. The
`agni` image writes only to its `--store` and `--uploads`. Both containers run as a non-root user
(uid 10001), so those files are never written as root.

On **Docker Desktop** (macOS, Windows) that is the whole story. Its file-sharing layer maps
ownership to you, so a file the container wrote as uid 10001 appears on your host owned by your own
account, and there is nothing to configure.

On **Linux**, bind mounts pass ownership through unchanged, so those files arrive owned by uid 10001
and you may not be able to edit them afterwards. Run as yourself instead:

```
docker run --user $(id -u):$(id -g) -p 8090:8090 -v ~/datasheets/ti:/datasheets/ti ghcr.io/panyam/agnids:latest
```

## What is not in the image

Two capabilities shell out to external programs and are deliberately left out of the `agni` image,
because both are large and neither is needed to read, check, diff, or query a design.

- `agni native render/open` makes native golden renders by driving the format's own tool (`kicad-cli`,
  xschem, Lepton). See [native verification](../../build/native-verification/).
- Datasheet extraction, the workbench's "Extract (first pass)" action, belongs to the separate
  datasheet service, which has [its own image](#the-datasheet-service-image).

## More about the server

- [Keeping designs on a server](../server-designs/): the store and the uploads, revisions, mounts
  made at runtime, links to repos and buckets, review runs and acknowledgements.
- [Sharing a server and signing in](../server-sign-in/): TLS, Kubernetes, private repos, and signing
  in with GitHub, your identity provider or a local account.
- [A server's performance](../server-performance/): kept reads, replicas, prepared answers, memory,
  work budgets and where a request's time goes.
