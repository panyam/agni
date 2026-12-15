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
projects it again. A running server keeps what it read (see [Kept reads](#kept-reads)), and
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

## The store and the uploads

`serve --store <url>` names where the server keeps its records, and `serve --uploads <url>` names
where it keeps the files of designs its users upload (agni issues 1732, 1739). `--uploads` takes a
`file://` URL naming a folder, created if absent, such as `--uploads file:///srv/agni/files`, or a
bucket, `s3://<bucket>/<prefix>` or `gs://<bucket>/<prefix>` (agni issue 1730). A bucket holds every
file, and `--cache-uploads-dir` names a local folder in front of it. The folder keeps a copy of each
file the server reads and every view the engine reads, since the engine reads a design through a
folder. A server that loses the folder, as a pod on a fresh node does, fetches each file from the
bucket when it needs it and rebuilds the views at start. The bucket signs in with the server's own
credentials, the AWS default chain or Application Default Credentials, and `--s3-endpoint` or
`--gcs-endpoint` points it at another host, such as MinIO.

Say a pod serves designs from a bucket for months. Every file it reads gets a copy in the folder, so
the folder grows until its volume is full. `--cache-uploads-max-bytes` bounds it (agni issue 2305).
The hourly sweep trims the copies read longest ago. When views still link too much, it drops the
views of designs no one read in the last hour and trims again. A dropped copy or view comes back
from the bucket the next time someone reads it. The default is half the space the cache can use when
the server starts, which is what its copies hold plus the volume's free space. 0 bounds nothing.
`agni serve --check` prints the folder's size against its bound, and fails when the volume can't
hold the cache up to that bound.
`--store` takes one of four kinds of URL (agni issue 1733). A bare path is refused with the `file://`
form it meant.

- `--store file:///srv/agni/meta` keeps each record as a small YAML or JSON file in that folder.
- `--store sqlite:///srv/agni/agni.db` keeps every record as a row of one sqlite database file. The
  file and its folder are created if absent, and the file is readable by the server's user alone.
- `--store postgres://agni@db.internal:5432/agni?sslmode=require` keeps them as rows in a postgres
  database, which must exist. The password comes from `PGPASSWORD` or a passfile (`PGPASSFILE`, or
  `~/.pgpass`), and a URL with a password in it is refused, since it would show in `ps`. Options
  such as `sslmode` and `search_path` pass through to the driver. `azure_auth=entra` signs in with an
  Entra ID access token in place of a password, for an Azure server that takes Entra ID sign-in only.
  The [deploying guide](../deploying/#a-postgres-server-that-takes-entra-id-sign-in-only) sets one up.
- `--store datastore://my-project?namespace=agni` keeps them as entities in Cloud Datastore, or
  Firestore in Datastore mode, in that namespace. It signs in with Application Default Credentials,
  and `datastore://?namespace=agni` takes the project from them. `DATASTORE_EMULATOR_HOST` points it
  at the emulator.

In each, runtime mounts, connections, people's sealed tokens and the `--auth` tokens go into the same
store. `agni token` and `agnids serve --store` take the same URL. sqlite and postgres go through
GORM, and the server creates the tables it needs on start. The records are the same in all four, so
the rest of this page applies to any of them. A server doesn't move records from one kind of store to
another, so pick one when you first start it.

The store keeps records and no file bytes. It holds each stored design's record, with every
artifact's paths and hashes, the projects, each snapshot's definition and the review runs. The
uploads keep each file once, under its SHA-256, and never change a file once written.

A store alone is enough to keep snapshots and review runs. A design's files need the uploads too,
and a server without `--uploads` refuses them. `--uploads` without `--store` is refused, since
nothing would record what the uploads hold.

## Keeping snapshots across a restart

A client asks its questions about a snapshot, a design the server ingested once and holds under a
name. The server keeps each snapshot's definition, so a question on one it evicted is answered after
it ingests the snapshot again. With `--store`, those definitions go on disk, so a question on a
snapshot made before a restart answers too (agni issue 1639). Without it they live in memory.
Uploaded file contents go to `--uploads`, so a snapshot sent as files also comes back.

## Keeping designs

With `--store` and `--uploads`, the server keeps designs and projects of its own (agni issues 1693,
1694, 1696, 1739).

Say a user keeps a board `memory_unit` from a KiCad folder, as the revisions of a series titled B200
(agni issues 2429, 2432):

```bash
agni series create --title B200 --remote http://localhost:8080
agni designs push ./memory_unit --series B200 --remote http://localhost:8080
agni designs list --series B200 --remote http://localhost:8080
agni designs replace memory_unit schematic ./memory_unit-fixed/ --type schematic --remote http://localhost:8080
```

`push` saves the folder as the next revision of the series, and prints it, such as `append revision
1 to B200 (series/s4qd2m7x) in Global`. Its schematic, with its sheets, and its board are two
artifacts of the revision. A push with no `--series` makes a series titled after the design and
writes `series: series/<id>` into the folder's `design.yaml`, after asking, or with `--yes`, so each
later push and each clone appends to it. When it can't write `design.yaml`, as in a read-only folder,
it stores the design anyway and prints the `--series` to pass next time. A folder whose files match the latest revision appends
nothing. A copied folder, whose entry file is gone or most of whose files are new, stops and asks
whether to append or to start a new series, which `--append` and `--new-series` answer.
`replace` later replaces the schematic in place, every sheet in one write, and leaves the board alone. With
`--type schematic` the server refuses the folder if its files read as a board or a netlist, and
writes nothing (agni issue 2217). Both wait while the server makes the design's board layers and
sheets into parts, and `push` prints a line per kind, such as `parts: board ready, 109 parts in 4200
ms` (see [A design as parts](../../architecture/parts/), agni issue 2240). The `check`, `diff` and `query` commands then name the stored
design instead of a folder, and the server reads its own copy (agni issue 1695):

```bash
agni check designs/memory_unit --remote http://localhost:8080
agni diff designs/memory_unit designs/memory_unit-rev-b --remote http://localhost:8080 --format json
```

A stored design keeps the `intent:` and `flatten_hierarchy:` of the folder's `design.yaml`. The
`entry:` and `companions:` decide which files become its artifacts and which one analysis reads, so
an ODB++ board and an EDIF schematic export declared together stay one design. A later push, add or
link replaces what the design kept, and a `design.yaml` without one of those keys leaves the design's
own. So `flatten_hierarchy: false` turns a whole read off, and deleting the line does not (agni issue
1887). `agni designs get` says "reads every hierarchical block" for a design that does. Nothing else
from the descriptor is kept.

The project goes up in two parts (agni issue 2451). A library, `libraries/<id>`, says how to read
a design: its symbol folders, derived relations (`lib:`), `bom_mapping:` and naming lexicon. A rule set,
`rulesets/<id>`, says what to check it for: its profiles, params, query sets, rules, checklists and
naming rules. `agni libraries push` and `agni rulesets push` each read their part from a
`project.yaml`. A check names rule sets, and the server reads the design under its libraries:

```bash
agni libraries push ./b200 --remote http://localhost:8080
agni rulesets push ./b200 --remote http://localhost:8080
agni checklists rulesets/b200 --remote http://localhost:8080
agni check designs/memory_unit --rule-set b200 --remote http://localhost:8080
agni review designs/memory_unit --rule-set b200 --remote http://localhost:8080
```

`review` takes its checklist from the rule sets, the project's first one unless `--checklist`
names another. `agni checklists rulesets/<id>` lists them, the default first, and a design on the
server has none of its own to list. A `project.yaml` that declares `intent:` is refused, since
intent belongs in each design's `design.yaml`.

When the folder's `design.yaml` extends the project, `agni designs push` keeps both parts itself,
under the project's `name:`. The design then reads under the library. One the server holds with the
same hash is left alone, and `--no-project` skips both. A check of the design by name runs the
project's rules with no `--rule-set` when the project its series sits in applies the rule set.

Picture a server that mounts the team's folder and links the folder's library and rule set from it.
The folder's `project.yaml` declares a project of the same `name:`, and the server serves it
read-only. That project applies every rule set linked from its folder, at any ref, after its own
default rule sets (agni issue 2599). So both of these put the board in that project, and the board
gets the folder's checklists:

```bash
agni designs push boards/gateway --project gateway --yes --remote http://localhost:8080
agni designs push boards/gateway-rev-b --new-series --yes --remote http://localhost:8080
```

Without `--project`, a new series goes in the project whose id the `project.yaml` declares when it
applies the rule set, else in the first project that applies it. push makes a project only when
none applies it. `agni designs add` picks a new series' project the same way (agni issue 2603), so
adding boards from the folder makes no second project of its title. A new series with a
`--project` that doesn't apply the rule set is refused before push writes anything, and the refusal
names `agni projects rulesets`. A push that appends to a series whose project doesn't apply it goes
through with a warning, and `agni projects add <project> <design>` moves the series. push ends with a note naming the project the series sits in.

A report keeps such a check under the design, and says later whether the design's files, a library
or a rule set changed since it ran:

```bash
agni reports create designs/memory_unit --rule-set b200 --remote http://localhost:8080
agni reports list designs/memory_unit --remote http://localhost:8080
```

`push` takes the rule set's id from the project's `name:`, so its profile rules are named
`b200-profiles/...` as they are on the folder. `--rule-set` repeats, and each one layers over the
one before it. On a stored design the server's catalog decides the rules, so `--rule` names go as
written and `--tag` is refused.

A design reads under its project's default libraries first, the project its series names, then
its own libraries, then its project's default rule sets, then the `--rule-set` ones (agni issues
2433, 2451, 2607). A rule set named twice applies
once, and `--ignore-default-rule-sets` leaves the project's out. The design's libraries always
apply, since without them it reads wrong. A new revision starts with its predecessor's libraries.
`agni projects rulesets <project> <id>...` sets a project's default rule sets, and `agni projects
libraries <project> <id>...` its default libraries. A project that names no libraries, and a design
in no project, read under the server's, which `agni serve --default-library <id>` names, repeatable.
A team that keeps one lexicon for every board names its library there once.

A revision that ships keeps the report it shipped with. `agni designs freeze` runs one, or keeps
`--report`, and pins the library versions it read the design under (agni issue 2434):

```bash
agni designs freeze memory_unit --rule-set b200 --remote http://localhost:8080
agni designs since-shipped memory_unit --remote http://localhost:8080
```

The frozen revision reads as it shipped and takes no artifact write, so a fix goes in its next
revision. It keeps following its rule sets. After the team changes `b200`, `since-shipped` checks
it again and prints "ship report under rulesets/b200@2d1dc4965d8f, 4 new findings since, from
rulesets/b200 changes", then each new finding. The design page and the series page show the same.
`--pin-rule-sets` keeps the rule set versions too, as `rulesets/b200@<version>`, so a check can run
the rules the board shipped with.

A snapshot can name its design the same way, `Snapshot.design`. The id `DesignSnapshotID` derives
from the name lets every client that opens the design share one snapshot, and a server started with
`--store` rebuilds it after a restart by looking the name up again.

The store keeps the design's record as `designs/memory_unit.yaml`. The uploads keep its files under
`blobs/`, and serve them as the mount `uploads`, at `designs/memory_unit/<rev>/<artifact>/<path>`.
Each write makes a new revision's folder, named by a hash of what it holds, and never changes an old
one. So a snapshot read from the older revision keeps answering. That folder also holds a
`design.yaml` the server writes from the record, so `agni check` on it reads it like any other
design folder. At startup, and every hour while it runs, the server removes revisions and files
that no record or snapshot names and that are over an hour old (agni issue 1742).

A project is a title and its default rule sets, kept as `projects/<id>.json` in the store. Its designs
are the designs in its series, since each series names its project (agni issue 2441).
`agni projects create` makes one. `agni projects add` moves a design's series into it, with every
revision in that series.

The viewer's designs page, `/designs/`, does the same from a browser (agni issue 1719). It lists
every design the server holds, by series. Under each design's title a small line names its id, its
revision number and when it changed. A design's **View** button opens it in the viewer, and its
**Details** button opens the design's page (agni issue 2568). A design with nothing to open has View
turned off, and its tooltip says why.

The list's **New** button opens a dialog on the new-design form (agni issues 2186, 2203, 2568). The
form asks for a design's folder and a title, and both may be left empty. The server picks the
design's id. An empty title takes the folder's name. With no folder, the design has no artifacts,
and its page adds them. A series and a predecessor wait under **More**. With no series, the design
gets a series of its own. When an upload leaves out files no reader opens, the form names them and
waits for **Open the design**, since the design's page cannot know (agni issue 2212). **Import from
GitHub instead** swaps in a form that copies one commit of a repo. It names the design after the
repo and the folder, so an import of the same folder again adds a revision.

A design's page, `/designs/<id>`, leads with an **Open in viewer** button. A design in a series has
a revision picker beside it, newest first. Picking a revision swaps the page to it in place, and
the address follows, so a revision's own address opens the page on that revision. **New
revision…** uploads a folder as the series' next revision and picks it. Archive and Delete act on
the revision shown. It lists the design's
artifacts, and each row has a **Replace…** control and a **Delete** button. **Add files…** adds one
more artifact, uploaded or linked from a mount, and each artifact records where it came from. It
starts closed, unless the design has no artifacts yet. The folder browser is at `/mounts/`, and an
older `/designs/<mount>/<path>/view` link redirects there.

**Add files…** asks what the files hold, then for the files (agni issue 2568). A design reads one
netlist, one schematic and one board (agni issue 2218). An upload of one the design lacks adds an
artifact named for it. An upload of one it holds replaces that artifact's files whole, under the
same name. A linked artifact offers no upload until it is unlinked. The page sends `UpdateArtifact`
with `expect_type`. The server reads the files the way it reads any artifact, and refuses them when
they read as another type, naming the file it read and the type it found (agni issue 2205). So a
`.kicad_pcb` picked alone, or with its `.kicad_pro`, is a board. The netlist and other files take
files only, and the others take a folder too. A symbol library and files no reader opens may be
added any number of times. "Whole design folder" is the one choice that groups, as an upload through
New does.

The viewer shows the same three slots for a stored design, at the top of its Sheets drawer (agni
issue 2219). They appear when the page reads a design by name, as `/designs/<id>/view` opens it, and
the server keeps uploads. A revision opened as `/designs/<id>@<ref>/view` and a design declared in a
mounted folder show the "Use a board…" strip instead, since neither can change. An upload opens the
design's new version through `/designs/<id>/view`, keeping the page's `ruleset=`, so the viewer reopens
on its first sheet. A refused upload leaves the page where it is and shows the server's message.

The viewer's top bar has an **Open** menu on every page (agni issue 2569). It lists the server's stored
designs by series, with a search box over titles and names. Picking one opens its viewer page, and the
open design is marked. The menu's last item, **From your machine…**, opens the Load page for files on
the reader's own machine. A server that keeps no designs shows only that item.

Beside it, a **Files** menu shows on the same designs as the slots. Say a design has a schematic and
no board yet. **Board…** opens a picker, and the reader picks the `.kicad_pcb` with its `.kicad_pro`,
or the board's folder. The menu offers **Schematic…**, **Board…** and **Netlist…**, and each shows in
grey the file its slot holds now, or "none". A pick sets the slot whether it holds one or not.
**Add symbol library…** adds one beside any the design holds. The upload goes up as the design page's does, and the
viewer waits until the server has prepared the design. It then reopens on the new version, and the top
bar's notice line says what was added and names any file the server left out. A refusal or a failed
preparation shows in the same line, and the page stays. A frozen revision shows no menu, since it takes
no artifact write.

The page asks the server what it keeps as it loads (agni issue 2202). `GetServerInfo` names
`design_store` when the server has `--store`, `design_files` when it also has `--uploads`, and
`design_import` when it imports from GitHub. A server with no store says so in place of "No designs
yet", and turns New off. A store with no uploads makes empty designs, and its form offers no folder.

A folder upload sends only the files a design reads or keeps (agni issue 2204). The page shows the
pick's file count and size first. The server answers the manifest with the hashes it needs and the
paths no reader opens, such as a README or a `node_modules` folder, and never asks for those. A KiCad
root sheet goes up before the child sheets it names, so an upload can take a few rounds. `agni
designs push` sends the same way. A folder of more than 500 files or 1 GB is refused before anything
goes up. `--import-max-files` and `--import-max-bytes` raise either cap, and 0 lifts it. One
artifact's upload, such as a Replace on the design's page, is held to the same caps and keeps the
same files. A schematic, board or netlist keeps what its reader opens, and leaves a README beside it
behind. Symbol libraries and other files keep every file picked (agni issue 2212).

`DesignService` and `ProjectService` create, change and delete them over the wire. A client sends an
artifact as a manifest of paths and hashes, and sends any contents the server asks for with
`SnapshotService.UploadBlobs`, as `--remote` already does. A project in a mounted folder stays
read-only, and a write to it is refused.

A folder in a mount is not a design until you add it (agni issue 1736). `add` lists the boards it
finds, and keeps the ones you name:

```bash
agni designs add boards/memory_unit --remote http://localhost:8080
agni designs add boards/memory_unit --yes --series series/b200 --remote http://localhost:8080
```

The server copies each board's files, and each artifact records the mount and folder they came
from. A board's `design.yaml` names its entry and companions, and its `intent:` becomes the
design's own, as `agni designs push` keeps it. Its `flatten_hierarchy:` is kept the same way.

`add` keeps every board it can. A board the server refuses gets a `refused` line with its folder and
the reason, and the command exits 1 once it has kept the rest. `--only` narrows what `--yes` keeps,
so a broken board elsewhere in the folder doesn't stop the one you name. A board the server already
keeps is refused too. Pass `--skip-existing` to leave it alone, or `--update` to rewrite it when its
files, its `design.yaml` intent or its `flatten_hierarchy:` changed, and the command can run on every start (agni issues 1860
and 1864).

Some schematics keep their parts' pins in separate symbol files: gEDA, Lepton and xschem read `.sym`
files from the folders a `design.yaml` names under `symbols:` (agni issue 1756). An added design
keeps each of those folders as an artifact of its own, a symbol library, even when the folder sits
beside the board's rather than inside it. So the design reads alone. When the `design.yaml` extends
a project, the server keeps that project as a library and a rule set, as `agni designs push` does.
The design reads under the library. A new series goes in the project `agni designs push` would
pick, the one the `project.yaml` declares when it applies the rule set. So the project's own symbol folders, profiles and conventions are shared by every design
added from it, held once. `agni check designs/<id>` with no `--rule-set` reads under the design's
libraries and its project's rule sets, and says so. The files themselves are stored once by hash, however many designs copy them.
`--no-symbol-copy` leaves the design's own symbol folders out, for symbols a library already holds,
and names each one it left out.

A folder the `design.yaml` names under `datasheets:` is not kept. A server reads datasheet facts from
its own datasheet service, `serve --datasheets`, so publish a design's facts there (agni issue 2523).
Glasgow's `params/` holds U15's TPD3S014 spec, and a stored Glasgow on a server whose corpus lacks it
fails `input-protection` on its USB-C VBUS.

The bill of materials the `design.yaml` names under `bom:` is kept too, as an artifact named `bom`
(agni issue 2106). So the `bom-*` rules run on `agni check designs/<id>` as they do on the folder.
The BOM reads under the `bom_mapping:` the design declares, else under its libraries'. An add and a
push both keep the project as the design's library (agni issues 2114, 2451). A link of the entry a `design.yaml`
names links its BOM too, from the same repo and ref, and keeps its `bom_mapping:`. A `design.yaml`
that drops `bom:` drops the kept BOM on the next push or `add --update`.

In a container, give the store and the uploads a volume. The image makes `/var/lib/agni/meta` and
`/var/lib/agni/files` owned by its user, so a named volume on either starts out writable. The
compose bundle (`deploy/compose.yaml`) mounts one volume, `data`, on `/var/lib/agni` and keeps both
in it (agni issue 1698).

## Mounts made at runtime

A server with `--store` and `--uploads` can mount a GitHub repo while it runs (agni issue 1735). Say
the team keeps a board in a public repo and wants it in the browser without a clone on the server.
`agni mounts add` takes a name, a `github://<owner>/<repo>` source and a ref. The server asks GitHub
which commit the ref names, downloads that commit's tarball, and serves it as a read-only mount:

```
agni mounts add jetson github://antmicro/jetson-agx-thor-baseboard --ref main --remote http://localhost:8080
agni mounts ls --remote http://localhost:8080
agni mounts rm jetson --remote http://localhost:8080
```

The `/mounts/` page does the same (agni issue 1749). On a server that can make mounts, "Add a GitHub
mount" under the folders takes a name, a repo as `owner/repo` or its GitHub URL, and a ref. Each
mount made this way has a × that removes it after a confirm. A mount from the flags has none. Both
are calls to `WorkspaceService.CreateMount` and `DeleteMount`, which any client can make.

The mount is a snapshot. It serves the commit it resolved to until it is deleted and made again, so
a push to the branch does not change what a stored design or a report pointed at. The snapshot's
files go to the uploads once each, by hash, beside the designs' files. Its view is
`mounts/<name>/<commit>/` in the uploads, and the store keeps one record, `mounts/<name>.yaml`, with
every file's path and hash. A restart reads the records back, and rebuilds a view the uploads lost
from its files.

Say a hardware repo holds nine boards. Each board fits in 256 MB, and the repo together holds
483 MB with its LFS objects. A mount whose commit passes the cap is made lazy (agni issue 1877).
The server lists the commit's tree and downloads nothing. Browsing the mount reads the tree. A
read fetches what it names, through the same per-file path a linked design uses. Resolving a file
fetches the folder it sits in, since a schematic opens its sheets from beside it, and fetches the
file alone when that folder passes the cap. A folder past the cap is refused with
`resource_exhausted`, naming the flags below. The view fills as files are read, and the listing
is kept beside it, so a restart serves what was fetched without GitHub. A lazy mount whose view
folder is lost asks GitHub for its tree again. Discovery walks a lazy mount's tree but doesn't open
its archives as folders, since telling an archive from a file would fetch each one. So a project
packed inside an archive in a lazy mount isn't found.

`--mount-max-bytes` and `--mount-max-files` set the cap, 256 MB and 100,000 files by default. On a
GitHub mount the cap bounds a whole snapshot, or one read of a lazy mount. On a bucket or SharePoint
mount it bounds the whole mount, which downloads when it is made. In `--config` the keys are
`mount: {max_bytes: ..., max_files: ...}`.

A repo that keeps its schematics or board files in Git LFS reads as the files themselves (agni issue
1809). Git stores a short pointer in place of each LFS file. The server swaps each pointer for its
object through the repo's LFS batch API, with the mount's connection, and checks the object's size
and SHA-256. That happens for a mount, a linked artifact and a read at another commit alike. On
GitHub Enterprise Server the LFS host is the `--github-api` URL without `/api/v3`. A pointer whose
object can't be read fails the mount or the link with FAILED_PRECONDITION, naming the file, so a
design never reads short with no error. Typical causes are no LFS permission, a used-up quota or a
missing object. A `--mount` folder refuses a pointer the same way, so a checkout made without
`git lfs pull` fails loudly too.

`DeleteMount` forgets a mount `CreateMount` made. A mount from `--mount` or `--mount-root` comes from
the server's flags, and deleting one is refused. So is deleting a mount that an artifact is linked
to, as the next section describes. A runtime mount can't name a folder on the server's disk, since a
client must not choose which folder is served. `--mount` names a folder. A private repo reads through
a connection, as "Connections" below describes.

### Buckets and SharePoint

A runtime mount can also come from an S3 bucket, a Cloud Storage bucket, or a SharePoint or OneDrive
folder (agni issues 1729, 1730). Say the team drops its exports into `s3://acme-boards/jetson`, or
keeps them in a SharePoint document library. The server lists the folder, downloads every file into
the uploads, and serves it from a view as it does a repo:

```bash
agni mounts add boards s3://acme-boards/jetson --connection aws --remote http://localhost:8080
agni mounts add exports gs://acme-exports/hw --connection gcs --remote http://localhost:8080
agni mounts add sp msgraph://sites/<site-id>/drives/<drive-id>/root/hw --connection sp --remote http://localhost:8080
```

A bucket or a drive has no refs, so `--ref` stays empty. The snapshot pins each file at the version
it had: an S3 or Cloud Storage object version when the bucket keeps them, else its ETag, and a
SharePoint item's content tag. An object overwritten later leaves the mount as it was. A link that
follows the folder moves on the next `designs sync`, or on its own with `--poll` or a Graph
notification. A public bucket needs no connection, and Microsoft Graph always does. `--s3-endpoint`
points the S3 mounts at an S3-compatible store such as MinIO, `--gcs-endpoint` does the same for
Cloud Storage, and `--graph-api` names a national cloud's Graph.

On a shared server every caller the server lets in can open a bucket or SharePoint mount, as they
can a folder from `--mount`. The server reads it through its own connection, and AWS and Cloud
Storage know no viewer to check. A private GitHub repo is different, as "Who can open a design
linked from a private repo" below says.

### Azure Blob Storage

Say the platform team hands the hardware group a Blob Storage container, and agni runs on AKS as a
workload identity (agni issue 1910). A mount reads a prefix in the container:

```bash
agni connections add azure --entra-tenant contoso.onmicrosoft.com --entra-client <client-id> \
  --entra-auth workload-identity --key file:/var/run/secrets/azure/tokens/azure-identity-token \
  --remote https://agni.example.com
agni mounts add boards azblob://acmeboards/designs/boards --connection azure --remote https://agni.example.com
```

The source names the storage account, the container and the prefix. An Entra connection signs for
Blob Storage as well as Microsoft Graph, so a workload or managed identity reads the container with
no key. Grant that identity a Storage Blob Data role on the container, and nothing else. A container
with public access needs no connection. `--azblob-endpoint` names a national cloud, such as
`https://{account}.blob.core.chinacloudapi.cn`, or Azurite at `http://127.0.0.1:10000/{account}`.
`--uploads azblob://<account>/<container>/<prefix>` keeps uploaded files in a container too. It
signs as the server itself: the pod's workload or managed identity, or `AZURE_STORAGE_KEY` on
Azurite.

Say a customer's engineers drop boards into the container, a folder per board.
`--ingest-mount boards` makes each folder of the `boards` mount into a stored design, which the
server prepares into parts before anyone opens it (agni issue 2268). In a serve.yaml the key is
`ingest_mount`, a list. The server looks at the container at start, on each `--poll` pass and on
each Event Grid delivery for it. A folder's files may land one at a time, and a later look adds what
landed late, such as a board after its schematic. Each design it makes follows its files, as a
linked design does, so a board replaced in the container syncs into its design and is prepared
again. A design whose `design.yaml` extends a project, or names a symbols folder, in the
same container is read with them, from the container as it is now (agni issue 2293). The container
can be empty when the server mounts it, as a new drop container is, and the server is ready at once.
A design id that the mount did not make is left alone, and a folder that leaves the container keeps
its design.

A linked design follows its prefix on `--poll`. For changes within seconds, start the server with
`--azure-event-secret env:AGNI_AZURE_EVENT_SECRET` and subscribe the storage account's
`Microsoft.Storage.BlobCreated` and `BlobDeleted` events to
`https://agni.example.com/hooks/azure?key=<the secret>`. The server answers Event Grid's validation,
refuses a delivery without the secret, and syncs or marks the designs that follow a prefix above each
blob.

#### Publishing through agni

Say only agni's identity holds a role on the container, and the people who publish boards hold
none. They publish through agni instead, and a write grant decides who may:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --grant-write azblob://acmeboards/designs/boards=github:org:hw-team
agni designs publish ./jetson-1.1.3 --to boards/jetson --message "rev 1.1.3" --remote https://agni.example.com
agni mounts writes boards --remote https://agni.example.com
```

`designs publish` sends every file under a folder, and the server writes them under the mount's
folder with the mount's own connection, or as itself when the mount has none. A serve.yaml gives the
grant as `write:` in an `access:` entry, beside or in place of `allow:`. The source is the mount's,
spelt as `agni mounts ls` shows it. Someone no write grant names is refused, and a server without
`--auth` lets nobody write. The files add up to at most `--design-files-max-bytes`, and each one to
at most `--mount-max-bytes`. After the write, the designs that follow the folder move, as an Event
Grid delivery would move them. `mounts writes` lists who published what, newest first, from the
records the server keeps in `--store`. A GitHub mount takes a publish as one commit per file.

S3 and Cloud Storage mounts take a publish too (agni issue 2005). One with no connection writes as
the server: the AWS default chain for S3, and Application Default Credentials for Cloud Storage, as
`--uploads` signs. `agni mounts ls` marks each mount you can publish into with "you can publish".

People who don't use a terminal publish from the Files page (agni issue 2006). Say Priya opens
`boards/jetson` there, and the mount's write grant names her. The folder shows "Publish here", where
she drops the new release's folder. The page lists the files the publish adds and the ones it
replaces, and she confirms. Each file goes up with the version the page read, so a file someone
changed in the meantime refuses the whole publish, and nothing is written. The page then reads the
folder again for her to check. A folder larger than `--design-files-max-bytes` is refused before
anything is uploaded. The page doesn't delete files. `WorkspaceService.StatMountFiles` answers each
file's version and the size cap, and `WriteMountFiles` takes each file's `if_match` or `if_absent`,
and its contents by `sha256` after `UploadBlobs`, as the Load page sends a design.

`ListMounts` and `GetMount` say how each mount is reached in `kind`, where it came from in `source`,
`ref` and `commit`, and whether it is `fixed`. `ListMounts` also says in `can_create_mounts` whether
the server can make one. `make exercise-mounts` makes a GitHub mount over
Antmicro's Jetson baseboard at its 1.1.2 revision, restarts the server, and lists it again.

## Linking an artifact to a mount

A stored design's artifact can come from a mount instead of an upload (agni issue 1723). Say the
team's board lives in that GitHub repo, and they want a design on the server that reads the repo at
a release. They link the design's schematic and board to the repo at a commit:

```bash
agni designs create bb --remote http://localhost:8080
agni designs link bb schematic jetson/jetson-agx-thor-baseboard.kicad_sch@3411086e --remote http://localhost:8080
agni designs link bb board jetson/jetson-agx-thor-baseboard.kicad_pcb@3411086e --remote http://localhost:8080
```

The source is `<mount>/<path>@<ref>`. A path naming a design's entry, such as the root sheet, takes
the files a reader opens from it, the way `push` groups a folder. So the schematic above holds all
its sheets, and the board holds the board file alone. A path naming a folder takes every file under
it, which suits an ODB++ job. The server keeps its own copy of each file, by hash, so a check never
waits on GitHub. `agni designs artifacts bb` names each artifact's source and the commit it read.

When the path is the entry a `design.yaml` beside it names, the link also links each companion the
descriptor declares, from the same mount and ref, each as an artifact of its own with the id `push`
gives it (agni issue 1873). So `agni designs link gw board lab/hw/odb.tgz` keeps the board and its
declared schematic export, and a bootstrap entry needs only the entry. A link of a folder whose
`design.yaml` names an entry links that entry the same way. A companion is left alone when the
design already has an artifact of its id or one linked to its path. A sync links a companion the
descriptor adds later. It keeps one the descriptor drops, and `agni designs rm gw schematic`
removes it.

A tag or a commit pins the artifact. A branch, or no ref at all, makes the artifact follow the branch,
and `agni designs sync` moves it to the branch's newest commit:

```bash
agni designs sync bb --dry-run --remote http://localhost:8080
agni designs sync bb --remote http://localhost:8080
```

A sync asks GitHub once for each mount and ref, so artifacts from one repo move to one commit
together, in one write. It downloads only the files whose git blob id it hasn't seen, so a sync of an
unchanged branch fetches nothing. Linking again at another ref moves a pinned artifact. A link to a
folder from `--mount` follows the folder, since a folder has no history, and a sync compares the
files' hashes with what it last read.

A linked artifact can't be replaced by `replace` or `push` until `agni designs unlink` makes it an
uploaded one again, keeping its files. A mount with artifacts linked to it can't be deleted until
they are unlinked or deleted. The calls are `DesignService.LinkArtifact`, `UnlinkArtifact` and
`SyncDesign`, and `Artifact.source` carries the mount, path, ref, version and read time.
`make exercise-linked-sources` links Jetson 1.1.2, checks it against the same files on disk, moves
it to 1.1.3, syncs, and reads it all back after a restart. A private repo links and syncs the same
way, through the connection its mount names.

The designs page does the same from a browser (agni issue 1727). A design's page links an artifact
from its **Add files…** control, on an empty design or one with artifacts (agni issue 2203). Linking
picks a mount, or adds one over a GitHub repo in place. Then it walks the mount's folders to a file,
takes a ref, and names the artifact by the file's kind, such as `schematic`. Each linked artifact has three
controls on its row. Sync shows when the artifact follows a branch. Move reads the same path at
another ref, and Unlink keeps the files. The page also lists the design's revisions, and each opens
in the viewer as `/designs/<id>@<ref>/view`. `make exercise-linked-sources` ends by doing this in a
browser on the Jetson repo, and `web/browser/linkdesign.spec.ts` does it in the gate against a fake
GitHub.

### Reading a design at another commit

Say the team wants to see what changed between two releases of the board, without making a design
for each. A linked design reads at any ref of its source as `designs/<id>@<ref>` (agni issue 1725).
The name works wherever a design's name does:

```bash
agni diff designs/bb@3411086e designs/bb@8e087f4f --remote http://localhost:8080 --format json
agni check designs/bb@3411086e --remote http://localhost:8080
```

The server resolves the ref on each linked artifact's mount and reads the files at that commit. It
downloads only the files it doesn't hold, and leaves the design as it is. An uploaded artifact keeps
its files, and so does one linked to a `--mount` folder, which has no history. A tag or a commit
reads the same files next time with no call to GitHub. A branch is resolved again on each read.

`agni designs revisions bb` lists the revisions the server keeps, newest first. Each line names the
revision, `designs/bb@<id>`, the tags and commits that name it, and each artifact's commit. Here is
the exercise's design after it links both artifacts at 1.1.2, moves them to 1.1.3 one at a time, and
diffs the two commits:

```
designs/bb@c82028f4036a	read 2026-11-20 00:40:17; current; refs 8e087f4f946a925041380699dcde51ae8519f621; board at 8e087f4f946a925041380699dcde51ae8519f621; schematic at 8e087f4f946a925041380699dcde51ae8519f621
designs/bb@584814cd1342	read 2026-11-20 00:40:04; refs 3411086e6d6ad2384d0609c53cd6b96323f97c24; board at 3411086e6d6ad2384d0609c53cd6b96323f97c24; schematic at 3411086e6d6ad2384d0609c53cd6b96323f97c24
```

Each link writes a revision, and the server keeps the ones something names (agni issue 1774). A link
names its revision by its ref once every linked artifact is pinned at that ref, so linking both at
1.1.2 names that revision 1.1.2, and a ref names one revision at a time. A read at a ref names the
revision it gave. A report keeps the revision it ran on. When a write moves the design, the server
drops the revisions nothing names, so linking the schematic before the board, or moving them one at a
time, leaves no half-moved step behind. A sync moves every artifact from one repo together, so it
never makes one.

`agni designs revisions bb --tags` lists the linked repo's tags instead, whether the server has read
them or not. `--commits` lists a branch's commits, the branch the design follows unless `--branch`
names another. A tag the server has read, by its name or by its commit, carries the revision it gave;
one it hasn't read says "not read yet". Through a connection, tags come newest commit first. A public
repo's mount with no connection lists them too, in GitHub's version order, newest first, ten to a
page (agni issue 1788). Those requests count against GitHub's limit of 60 an hour without a token,
and a refused one is `unavailable`, saying a connection lifts it. A design whose artifacts link two
repos lists the refs of neither, since a tag names a commit in one repo.

A kept revision keeps its files on the server until it is dropped or the design is deleted. A report
names the commit each artifact was read at, such as `schematic at 8e087f4f946a`, and the revision it
read, so it still says what it ran on after a sync moves the design. `agni reports create bb@1.1.2`
checks the design as of 1.1.2, and its report sits beside the ones on the current files. The calls
are `DesignService.ListDesignRevisions`, a snapshot naming `designs/{design}@{ref}`, `CreateReport`
with that name as its parent, and `Report.source_versions` and `Report.revision`.

### Following a branch without running sync

Say someone pushes a fix to the board's `main` branch, and the design on the server follows `main`.
Nobody should have to run `agni designs sync` for the design to catch up (agni issue 1726). The
server can learn of the push in two ways. GitHub can send it a push webhook, or the server can ask
each source on a timer.

For the webhook, start the server with a secret, then ask GitHub to send the repo's pushes to it:

```bash
export AGNI_WEBHOOK_SECRET=$(openssl rand -hex 32)
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --github-webhook-secret env:AGNI_WEBHOOK_SECRET
agni mounts webhook jetson --url https://agni.example.com/hooks/github --remote http://localhost:8080
```

`--url` is the server's `/hooks/github` as GitHub reaches it, since the server can't tell its own
public address. The server makes the hook through the mount's connection, so the mount needs one,
and its token needs admin rights on the repo or a fine-grained token's webhooks permission. A token
that can only read the repo gets `permission_denied`. Running the command again updates the hook
rather than making a second one. Without a connection that may manage hooks, make the webhook in
the repo's settings by hand. Its payload URL is the same, its content type `application/json`, its
secret the server's, and its event `push`.

GitHub signs each delivery with the secret, and the server refuses one whose signature doesn't
match with 401. Every repo's webhook takes the same secret. It proves a delivery came from GitHub,
and it grants no access to any repo. A delivery for a repo moves only the artifacts linked through
that repo's mounts. Each one follows the pushed branch, by naming it or by naming no ref when the
push is to the default branch. A forged delivery could only start a sync, and the sync asks GitHub
for the branch's commit again, so the worst it does is spend API calls. The same check means a late
delivery of an older push never moves a design backward. With `--auth`, the webhook needs no token,
since the signature stands in for one.

For a server GitHub can't reach, or a link to a `--mount` folder, poll instead:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --poll 5m
```

Each pass asks each followed branch or folder once, however many designs follow it. That is one
request to GitHub for a repo, and a walk of the file times for a folder. It syncs only the designs
whose source moved. Servers that share a store take turns. One of them holds a lease in the store
and polls, and the others skip their passes until its lease runs out, three passes after it last
renewed it (agni issue 1827). A lease of its own keeps the Graph subscriptions below renewed by one
server. The two flags work together, and a webhook answers in seconds where a poll waits
for its next pass.

A SharePoint or OneDrive mount can follow its drive through Microsoft Graph's change notifications
(agni issue 1729). `--msgraph-client-state` names a secret, the server takes notifications at
`/hooks/msgraph`, and `agni mounts webhook` subscribes the mount's drive there:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --msgraph-client-state env:AGNI_GRAPH_STATE
agni mounts webhook sp --url https://agni.example.com/hooks/msgraph --remote http://localhost:8080
```

Graph checks the URL before it makes the subscription, by sending it a validation request the server
answers. So the server must already be reachable there, over https. Graph echoes the secret in each
notification, and the server checks it and drops any notification that doesn't carry it. A
notification names only the drive that changed, so the server finds every mount in that drive and
moves the designs that follow a folder there, as a push does. Graph ends a drive subscription after
about 29 days. The server keeps each one in `subscriptions/` under `--store` and renews it three
days before it ends, and `agni mounts rm` ends it. A server Graph can't reach uses `--poll`. S3 and
Cloud Storage send no events agni takes, so `--poll` follows them.

A design syncs when its source moves, unless someone set it to mark:

```bash
agni designs update bb --on-source-change mark --remote http://localhost:8080
agni designs artifacts bb --remote http://localhost:8080
```

A design that marks keeps its files, and `agni designs artifacts` ends each moved artifact's line
with `newer at the source: <commit>`. The design stays at what someone reviewed until a person runs
`agni designs sync`, which clears the mark. A link through a connection that is one person's own
can't be read when no one is viewing, so it is marked too, and the server's log says why. A
design's page in the viewer shows each artifact's source, and a Sync button beside a newer version.
A report
from before a sync says `run on earlier design files`, with the commit it ran on. The calls are
`Design.on_source_change` through `UpdateDesign`, `ArtifactSource.newer_version`, and
`WorkspaceService.CreateMountWebhook`.

### Linking a library or a rule set to a repo

Say the team keeps its rules in a repo, with a `project.yaml`, its profiles and its datasheet
parameters at the top. A rule set can read them from there rather than from `agni rulesets push`
(agni issue 1801). Mount the repo, then link the rule set to a folder in it at a ref:

```bash
agni mounts add rules github://acme/agni-packs --ref main --connection acme --remote http://localhost:8080
agni rulesets link house rules@main --remote http://localhost:8080
agni check designs/bb --rule-set house --remote http://localhost:8080
```

`agni libraries link` links a library the same way. The source reads as `designs link` reads one,
`<mount>[/<path>][@<ref>]`, with the path naming the folder that holds `project.yaml`, or
`project.yaml` itself. The server reads that folder as `rulesets push` reads a local one, and keeps
the files its sections name. It lists only `project.yaml` and those files, so boards kept in the
same folder count against no size limit (agni issue 1871). A branch, or no ref, is followed. The
webhook and `--poll` above move the rule set to the branch's new commit, as they move a design, and
`agni rulesets sync house` does the same by hand. The next check runs the new rules. A commit that
changes none of the rule set's files, such as a board edited beside it, leaves it unchanged at the
new commit. A tag or commit pins it, so a team that wants a fixed set of rules links one.

Each report names the commit its libraries and rule sets were read at, as
`rulesets/house at 3f2a9c1b04de`, beside its design's commit. An older report says
`rulesets/house changed since`. A rule set read through a connection opens only for a person who
can read the same repo, as a design does. Linking needs read access to the mount, so a person can't
link from a repo they can't read. A linked rule set refuses `rulesets push` and changes to its
config or files. `agni rulesets unlink house` keeps its rules as they are and stops following, and
one from a private repo stays guarded after it. A mount with libraries or rule sets linked to it
can't be deleted. The calls are `RuleSetService.LinkRuleSet`, `UnlinkRuleSet` and `SyncRuleSet`,
`LibraryService`'s three alike, and the source is `RuleSet.source` or `Library.source`.

## Connections

A private repo needs a sign-in, and a server with `--store` keeps one as a connection (agni issue
1724). Say the team's boards live in a private repo in their GitHub organisation. Either a GitHub App
installed on the organisation, or a token, lets the server read it. The server keeps a record of the
connection and never the secret: the record names where the secret is, as `env:NAME` or
`file:/abs/path`, and the server reads it from there each time it needs a token. A connection
holding a bare token is refused.

```bash
agni connections add acme --github-token env:GITHUB_TOKEN --remote http://localhost:8080
agni mounts add board github://acme/board --connection acme --remote http://localhost:8080
```

A GitHub App installation suits an organisation, since its token is scoped to the repos the
installation covers rather than to one person. The server signs a token with the App's private key,
trades it with GitHub for an installation token, and reuses that token until shortly before it
expires:

```bash
agni connections add acme-app --github-app 12345 --installation 678 --key file:/run/secrets/app.pem --remote http://localhost:8080
```

A bucket or a SharePoint folder reads through a cloud connection (agni issues 1729, 1730). Each signs
in as the server, never as a person:

```bash
agni connections add aws --aws --role-arn arn:aws:iam::123456789012:role/agni-reader --region us-east-1 --remote http://localhost:8080
agni connections add aws-keys --aws --access-key-id AKIA... --key env:AWS_SECRET_ACCESS_KEY --remote http://localhost:8080
agni connections add gcs --gcp --key file:/run/secrets/sa.json --remote http://localhost:8080
agni connections add sp --entra-tenant contoso.onmicrosoft.com --entra-client <app-id> --entra-auth secret --key env:ENTRA_SECRET --remote http://localhost:8080
```

`--aws` with no key uses the AWS default chain, such as an instance role or an IRSA role on
Kubernetes, and `--role-arn` assumes a role first. `--gcp` with no key uses Application Default
Credentials, such as GKE workload identity. An Entra connection signs in as an app registration, with
`--entra-auth` set to `secret`, `certificate` (its key at `--key`, the certificate at `--cert`),
`managed-identity` on an Azure host, or `workload-identity` on AKS, with `--key` naming the federated
token file. The app registration needs Graph's `Sites.Read.All` or `Files.Read.All` application
permission.

A server in a container, or on a machine the operator can't log in to, has no environment or files
the CLI can name. `--seal` sends the secret instead (agni issue 1802). The CLI reads the token, or
the secret `--key` names, from the reference on its own machine and sends it once. That covers an
App's key, an AWS secret key, a GCP service account key and an Entra secret or certificate key. The server seals it in
the store under `--connections-key`, as it does a person's own token, and never sends it back.
`agni connections ls` shows the connection as `sealed`. `agni connections rotate` replaces the
secret while mounts keep reading through the connection:

```bash
agni connections add acme --seal --github-token env:GITHUB_TOKEN --remote https://agni.example.com
agni connections rotate acme --github-token env:GITHUB_TOKEN_NEXT --remote https://agni.example.com
```

Several mounts can read through one connection. `agni mounts ls` names a mount's connection after
its source, and `agni connections ls` lists each connection with where its secret is and whether its
last token request worked. A connection a mount reads through can't be removed until the mount is.
The `/mounts/` page's "Add a GitHub mount" form offers the server's connections. The records live in
`connections/` under `--store`, and goapplib storage's connections package reads them. A person can
also keep a connection of their own, and on a shared server it decides which linked designs they
may open. The next section says how.

## Keeping review runs

With `--store`, the server keeps review runs in the store's `reviews/` folder. Without it the server
still serves everything else, and the review endpoints answer that they store no reviews rather than
storing a run and dropping it. The viewer's Review panel then scores the checklist without storing it
(`CreateReview` with `validate_only`) and holds the run in the page until you leave it, as it does on
the browser engine, which keeps no store at all.

The server writes the store into a directory, so in a container give it its own volume:

```
docker run -p 8080:8080 \
  -v ~/boards:/workspace/boards \
  -v agni-data:/var/lib/agni/meta \
  ghcr.io/panyam/agni:latest \
  serve --addr :8080 --mount-root /workspace \
        --store file:///var/lib/agni/meta
```

It is deliberately a different volume from your board folders.

<details>
<summary>Why the store sits outside your design mounts, and what one stored run is</summary>

Design mounts are read-only. Keeping runs somewhere else preserves that, because the server never
saves a file beside your schematics. A named volume also survives `docker rm`. Without that, storing
runs would be pointless.

Each run is one file, in the same format as `agni review --results-out`. Ordinary tools can read the
volume, and a run can be copied out and rendered anywhere. A run records
the checklist it scored, not a pointer to it, so editing your project's checklist afterwards never
rewrites what an older run says it asked.

</details>

Every client of the server can see the runs, because `agni serve` has no authentication yet. Treat
the store the way you treat the mounts. It is fine for one team on a trusted network, and it is no
boundary between teams. Nothing prunes it either, so a CI job creating a run per commit will grow the
volume until you delete runs yourself.

## Acknowledging findings

With `--store`, the Checks panel offers **acknowledge** beside each finding. Picture `bulk-cap` on a
rail whose load capacitor is fitted at assembly. You type "load cap fitted at assembly" and press
Enter or **ack**. The reason is optional, and an acknowledgement without one reads "no reason
given". **cancel** closes the form. The finding moves into an Acknowledged section under the failing ones, with your reason, your
name on a server with sign-in, and the date. Counts of failing findings leave it out. Its verdict
stays the same, so a results document or a kept review run still records the finding.

The acknowledgement holds on the design's later revisions in the same series. It records what the
check judged, such as the capacitors on the rail and their values. When one of those changes, the
finding goes back to the failing list and says what changed, for example "C38 value C_100n_0402 to
C_220n_0402". Click an acknowledged finding to select its subject on the sheet, as a failing one
does. **take back** removes an acknowledgement.

The server keeps each acknowledgement as one record in the store's `marks/` folder. A server with no
`--store`, and the browser engine, offer no acknowledge. Personal acknowledgements, seen only by
the person who made them, come with agni issue 2398.
[Marks and acknowledgements](../../architecture/design-marks/) has the design.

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

## Running a shared server

Say a team wants one `agni serve` for everyone, with their tools and browsers on other machines. By
default the server asks nobody who they are, so anyone who can reach the port sees every mount. That
suits localhost. A shared server asks every caller for a token instead (agni issue 1627).

The operator makes a token for each person or tool on the server's machine, with the same `--store`
the server uses. `agni token create` prints the token once, and the store keeps only its hash:

```bash
agni token create alice --store file:///srv/agni/meta
```

Then the server starts with `--auth tokens`, and with a certificate so the tokens don't cross the
network in the clear:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --auth tokens --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem
```

- Every call needs `Authorization: Bearer <token>`. A call without a good one is refused as
  `unauthenticated`, in Connect, gRPC or gRPC-Web, whichever it spoke. HTTP/2 comes over TLS, so
  gRPC clients reach the server too.
- The CLI's `--remote` sends the token in `AGNI_TOKEN`. The client libraries take one when they
  connect.
- A browser that opens a page is sent to `/signin`, where its person pastes a token. The server
  keeps it in an HttpOnly session cookie. `/healthz` and the viewer's static files need no token.
- The server records who asked on what it keeps. A review run records the token's name in
  `results.meta.created_by`.
- `GetServerInfo` lists `auth` among its features. `ListMounts` leaves each mount's `root` empty,
  since a caller on another machine has no business with the server's folder layout.
- `agni token ls` lists the tokens, and `agni token revoke <id>` revokes one. The server trusts a
  token it checked for a minute, so a revoked token stops working within a minute.

`--auth tokens` needs `--store`. Without `--tls-cert` and `--tls-key` it starts only on a localhost
address, with a warning, or behind a proxy that ends TLS, as
[Behind a proxy that ends TLS](#behind-a-proxy-that-ends-tls) says. People can also sign in with GitHub, as
[Signing in with GitHub](#signing-in-with-github) says. Per-person viewer tabs are agni issue 1176.

`agnids` takes the same three flags and checks the same tokens, read from the `--store` it shares
with `agni serve` (agni issue 1765). Without them, anyone who can reach it can write through the
datasheets workbench. A browser signs in to it separately, at its own `/signin`. An `agni serve`
with `--datasheets` pointing at an `agnids` that asks for tokens sends the one in its own
`AGNI_TOKEN`, so the operator makes a token for the server too.

A team whose certificate comes from its own CA hands each client the CA's file. The TypeScript client
on Node takes it as `ca`, Rust as `connect_with_ca`, Java as `AgniClient.create`'s `caFile`, and C++
as `agni::Client`'s `ca_file`. Each client's README says more. The CLI reads it from `AGNI_CA_FILE`
for every `--remote` call and for `agni login`, and trusts the system's roots beside it (agni issue
1800). On macOS that's the only way short of the Keychain, since Go there ignores `SSL_CERT_FILE`.

```bash
export AGNI_CA_FILE=/etc/agni/team-ca.pem
agni login --remote https://agni.example.com
```

### The enterprise bundle

Say a team wants that shared server on one machine, against its own GitHub Enterprise Server. Each
release attaches `agni-enterprise-<version>.tar.gz`, which unpacks into a folder holding a
`compose.yaml` and an `env.example` (agni issue 1802). The bundle runs `agni serve` with every flag
this page covers: TLS from your certificate, `--auth tokens`, sign-in through a GitHub App, a
connections key and a webhook secret. [Deploying](../deploying/) walks an admin through it, from
registering the App to checking who can open a design.

### Behind a proxy that ends TLS

Say the team runs agni on Kubernetes. The ingress holds the certificate, takes each browser's HTTPS,
and passes the request on to the pod as plain HTTP. `--auth tokens` refuses to start like that on its
own, since a token would cross the network in the clear. `--trusted-proxy` names the proxy instead
(agni issue 1810):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --auth tokens --addr :8080 --trusted-proxy 10.0.0.0/8 \
  --public-url https://agni.example.com
```

- The server serves plain HTTP on any address. Each value is an address or a CIDR range, and the
  flag takes several, comma-separated or repeated.
- A request from a trusted proxy that says `X-Forwarded-Proto: https`, or `Forwarded: proto=https`,
  counts as HTTPS. Its session cookie is marked Secure, so the browser sends it back over HTTPS only.
- The server ignores those headers from any other peer, so a client that reaches the pod directly
  can't claim HTTPS. Its request is served as plain HTTP, and the network policy keeps such clients
  off the port.
- The proxy must set `X-Forwarded-Proto` itself rather than pass on what the client sent. Most
  ingress controllers do this already.
- Signing in with GitHub needs `--public-url`, the URL a browser reaches the proxy at. GitHub sends
  the browser back there, and the server refuses to start without it.

`agnids` takes the same flag.

### Running on Kubernetes

Each release publishes a Helm chart beside the images, as `oci://ghcr.io/panyam/charts/agni` at
the release's version (agni issue 1803). It runs the same server as the enterprise bundle, behind
your ingress controller, which ends TLS. agni trusts it through `--trusted-proxy`.
[Deploying](../deploying/#or-start-it-with-the-helm-chart) covers the Secrets, the values and the
upgrade.

### Who can open a design linked from a private repo

Say alice and bob share a server, and the server reads the team's private board repo through a
connection. Alice can see the repo on GitHub and bob can't. With `--auth tokens`, alice opens the
design and bob is refused, as GitHub would refuse him the repo (agni issue 1728).

The server decides it with each person's own GitHub connection, never with its own. Its own
connection reads the repo for everyone, so it can't tell alice from bob. A person keeps their
connection with `--mine`. The CLI reads their token from the reference on their own machine and
sends it once, and the server seals it under `--connections-key`:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem
AGNI_TOKEN=... agni connections add alice-gh --mine --github-token env:GITHUB_TOKEN --remote https://agni.example
```

- `--connections-key` names where a key of 64 hex characters is, as `env:NAME` or `file:/abs/path`.
  The sealed tokens live in `usertokens/` under `--store`, and they are useless without the key.
- A design is private when an artifact of it came through a mount that reads with a connection.
  `agni designs get` then says "opens for who can read github://acme/board". The server asks GitHub
  `GET /repos/acme/board` with the caller's own token, and keeps the answer for a minute.
- A design from a public repo, a folder on the server, or an upload opens for every caller.
- Each artifact records the private repo its files came from. The record stays when the artifact
  is unlinked or the mount is deleted, so the files stay private to that repo's readers.
- Bob is refused as `permission_denied`, naming the repo, whether he asks for the design by name,
  checks it, opens a snapshot of it, or fetches one of its files. `agni designs list` leaves it out.
  When GitHub can't answer, the read is `unavailable`, and a listing names the design unreachable.
- Linking an artifact from a private mount needs the same access, so a person can't copy files
  from a repo they can't see into a design of their own.
- Only alice sees her connection. Each person's ids are their own, so bob can keep an `alice-gh`
  too, and neither learns from an error that the other has one (agni issue 1778). An id the
  server's own connections use is refused, and every caller sees those anyway. `connections/<id>`
  names the caller's own connection when they keep one by that id, else the server's.
- `agni connections rm alice-gh` deletes alice's connection and its sealed token.
  The server doesn't ask GitHub to revoke a pasted token, since alice made it there and revokes it
  there.
- A person's connection reads through the server's `--github-api`, so on GitHub Enterprise it needs
  no `--base-url`.
- `agni mounts ls` shows bob the board mount by name, with "a private source you can't read" where
  the repo would be. `ListMounts` sets `source_hidden` and leaves out its source, ref and commit.
- `agnids` with `--auth` and agni serve's `--connections-key` checks each caller's own connection
  the same way, and serves bob the mount by name with nothing under it (agni issue 1778). It reads
  the connection records and sealed tokens in `--store` and writes neither. It never refreshes a
  token either, since GitHub rotates a person's refresh token on each use and agni serve keeps the
  current one. So an expired signed-in token reads as no on agnids until agni serve refreshes it.
  A pasted token doesn't expire. Without `--connections-key`, `agnids --auth` serves no mount that
  reads through a connection.
- Connections saved before agni moved to per-person ids still read back as their owners'. The
  store moves each one to its new place on its next write.

A server without `--auth` checks nothing, since it doesn't know who is asking. It still records the
private repo on each artifact a link reads, so a design linked before `--auth` was on opens only for
the repo's readers once it is (agni issue 1778).

### Opening a private repo to everyone who signs in

Say carol signs in with a local account and ada through Entra. Neither holds a GitHub token, so
neither sees a design linked from `acme/board`. On a team's own server the operator has already
chosen who may sign in. `--grant` lets the server's access to a repo stand for those people (agni
issue 1889):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --local-accounts \
  --grant 'github://acme/board=local:*,oidc:*'
```

- A grant names a source and the people who may read it. The source is a mount's `github://`
  source, spelt as `agni mounts ls` shows it. It must match byte for byte, so
  `github://Acme/board` names another source.
- A pattern is `*` for anyone signed in, or a prefix and a final `*`, such as `local:*`, `oidc:*` or
  `github:*`. Anything else names one person, such as `local:carol`, or a token's name from
  `agni token create`.
- The server checks the grants first. A caller a grant admits reads the repo's designs, files and
  mount with no call to GitHub. Anyone else goes on to their own connection, as above.
- A grant opens its source alone. A design linked from another private repo stays closed.
- An unlinked design keeps the repo it recorded, so the grant still opens it.
- `--grant` repeats, one source each. A `serve.yaml` gives the same as an `access` list, and a typed
  `--grant` wins over it.
- The server refuses a grant it can't read, such as a `*` in the middle of a pattern, and names it
  before it listens. `--grant` needs `--auth tokens`, since a server without it opens everything.
- `oidc:group:<id>` admits a person whose OIDC sign-in listed `<id>` in the groups claim, as
  `--oidc-allow group:` reads it. `github:org:<org>` admits a person who was a member of `<org>`
  when they signed in with GitHub, as `--github-allow org:` checks it (agni issue 1896). The
  sign-in records these on the person's token, so a token from `agni token create` never matches
  one.
- A person's groups and orgs are as old as their token. Someone added to a group, or a server
  restarted with a new `github:org:` grant, reaches them when they sign in again. Someone removed
  from a group keeps the grant until their token expires, or until `agni token revoke`.
- A `github:org:` grant asks GitHub about the org at sign-in through the App, which needs the
  Members organization permission at Read there. Sign-in asks about no other org, so a person
  `--github-allow` names as `user:` still needs no org check. `github:org:*` names no org, so it
  admits nobody. An identity provider that leaves the groups claim out,
  as Entra does past 200 groups, gives the person no groups.
- `--grants-file` reads the grants from a file holding only an `access` list, the shape below. An
  empty list grants nothing. It refuses to run beside `--grant` or a `serve.yaml`'s `access`.
- `agnids` takes the same `--grant` and `--grants-file` (agni issue 1895). Give it the grants agni
  serve has, or a person opens a mount on the viewer and is refused it on the workbench. On agnids a
  grant needs `--auth tokens` and `--connections-key`, since agnids checks a caller only through
  agni serve's connections.

```yaml
access:
  - source: github://acme/board
    allow: ["local:*", "oidc:group:hw", "github:org:hw"]
```

### Signing in with GitHub

Pasting tokens works, but each person needs a token from the operator and a GitHub token of their
own. With a GitHub App, they sign in with GitHub instead, and the server keeps the GitHub token it
gets as their own connection (agni issue 1772).

The operator registers a GitHub App first. Its callback URLs are the server's
`/signin/github/callback/` and `/connect/github/callback`, and it has "Enable Device Flow" ticked
for `agni login`. The App needs
read access to Contents and Metadata on the repos people link from, and an org installs it there.
A person's token then reads only repos the App is installed on, and only those the person can see.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --connections-key env:AGNI_CONNECTIONS_KEY --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem \
  --public-url https://agni.example.com --github-client-id Iv1.0123456789abcdef \
  --github-client-secret env:AGNI_GITHUB_CLIENT_SECRET --github-allow org:acme
agni login --remote https://agni.example.com
```

- `/signin` leads with a "Sign in with GitHub" button that carries the GitHub mark. The token form
  folds under "Sign in with a token" (agni issue 1986). An `--oidc-issuer` button shows Microsoft's
  or Google's mark for those issuers, and a key for any other. GitHub sends the browser back to
  `--public-url`, and the server checks the person against `--github-allow`. It then sets the
  session cookie and goes on to the page they asked for.
- `--github-allow` takes `org:<org>` for an org's members and `user:<login>` for one person, comma
  separated or repeated. Someone it leaves out gets a page saying so, and no session. Without it
  the App signs no one in, and only connects GitHub at `/connect/github` for an import (agni issue
  2036). The [deploying guide](../deploying/#import-a-design-from-github) walks through an import.
- An `org:` entry asks GitHub whether the person is in the org, through the App. That needs the
  App's Members organization permission at Read. Without it GitHub refuses to answer, so the server
  refuses each person the entry would let in, and its message names the permission (agni issue
  1841). A `user:` entry needs no permission.
- `agni login` signs in from a terminal through GitHub's device flow. It prints an address and a
  code, waits while the person types the code there, and keeps the token the server mints in
  `agni/credentials` in their config folder. Every `--remote` call to that server sends it when
  `AGNI_TOKEN` isn't set.
- A server with `--store` keeps each sign-in `agni login` has started in the store until it ends,
  so behind several replicas the CLI's poll for the token can reach any of them (agni issue 1827).
  The record holds GitHub's device code for those few minutes, and the next sign-in sweeps the
  ones that ran out.
- A person signed in as `alice` is the caller `github:alice`. The minted token works for 30 days,
  and `agni token ls` lists it as "github sign-in". The server deletes expired tokens when it starts
  and once a day (agni issue 1778).
- Their GitHub token becomes the connection `github-alice`, owned by `github:alice`, so a design
  linked from a private repo they can read opens for them. The next sign-in replaces the token.
  goapplib refreshes it through the App, since a GitHub App's user token lasts eight hours, and
  `agni connections rm github-alice` revokes it at GitHub.
- The add-mount form on `/mounts/` and on the designs page links a person with no connection to
  sign in, and back to the page they were on. `ListMounts` names the address as `sign_in_url`.
- On localhost `--public-url` can be left out, and the server uses the address it listens on.

### Signing in through your identity provider

Say the team signs in to everything through Entra ID or Okta, and its admins won't install a GitHub
App on the org, or the boards aren't on GitHub at all. The server can sign people in through any
OpenID Connect provider instead, or beside GitHub (agni issue 1811).

The operator registers a client with the provider first. Its redirect URI is the server's
`/signin/oidc/callback/`. Turn on the device flow there too, if the provider has one, for `agni login`.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem --public-url https://agni.example.com \
  --oidc-issuer https://login.microsoftonline.com/tenant-id/v2.0 --oidc-client-id agni-client \
  --oidc-client-secret env:AGNI_OIDC_SECRET --oidc-allow domain:example.com --oidc-label Entra
agni login --remote https://agni.example.com --with oidc
```

- The server reads the issuer's discovery document when it starts, so a wrong `--oidc-issuer` stops
  the start rather than the first sign-in. The issuer must be https, apart from a provider on
  localhost.
- `/signin` offers "Sign in with Entra", from `--oidc-label`, beside any GitHub button. The person
  signs in at the provider, and the server checks the claims of the verified ID token against
  `--oidc-allow`.
- `--oidc-allow` takes `domain:<domain>` for a verified email in a domain, `group:<id>` for a value
  in the groups claim, `sub:<sub>` for one person and `hd:<domain>` for a Google Workspace domain,
  comma separated or repeated. It can't be empty. Entra leaves the groups out of the token for
  someone in more than 200, and such a person is refused with a page saying their groups couldn't
  be checked.
- A person signed in this way is the caller `oidc:<sub>`. The minted token works for 30 days, and
  `agni token ls` lists it as "oidc sign-in" with their email. The server keeps no connection for
  them. A person who also needs private repos adds their own with `agni connections add --mine`.
- `agni login --with oidc` signs in through the provider's device flow. Without `--with`, it uses the
  server's only sign-in, and a server offering GitHub and OIDC asks which one. A provider with no
  device flow is refused by name, and the person signs in at `/signin` in a browser.
- `--oidc-client-secret` is empty for a public client. The enterprise bundle reads the `AGNI_OIDC_*`
  lines of its `.env`, and the chart its `oidc` values, and both offer GitHub alone while the issuer
  is empty.

#### Entra ID

Entra ID needs a few choices in the app registration that other providers make for you (agni issue
1992). In the Entra admin center, under App registrations:

1. **Register the app** for "Accounts in this organizational directory only". The issuer is then
   `https://login.microsoftonline.com/<tenant-id>/v2.0`, which is `--oidc-issuer`, and the
   Application (client) ID is `--oidc-client-id`.
2. **Add the redirect URI** as a Web platform URI, `https://agni.example.com/signin/oidc/callback/`.
   Keep the trailing slash, since Entra matches the URI exactly.
3. **Make a client secret** under Certificates & secrets, and pass its Value, not its Secret ID,
   through `--oidc-client-secret env:AGNI_OIDC_SECRET`.
4. **Allow public client flows** under Authentication, so `agni login --with oidc` can use the device
   flow.
5. **Add the optional claims** under Token configuration, for the ID token: `email`, and `xms_edov`,
   which says the tenant has verified the email's domain.

Entra leaves `email_verified` out of a work account's ID token. So `domain:` admits a person only when
the token carries `xms_edov`, and refuses everyone else with a page saying their email wasn't
verified. A server whose issuer is your own single tenant can pass
`--oidc-allow-unverified-email` instead, since the tenant controls every address in its domains.
Don't use it with a multi-tenant issuer such as `/common/`, where anyone could claim an address.

The other rules each need something of the registration.

- `group:<object-id>` needs a groups claim, added under Token configuration. "Groups assigned to the
  application" lists only the groups assigned to the app, so nobody runs past the 200-group limit.
  Then each group allowed in has to be assigned to the enterprise app.
- `sub:` matches one person, but Entra's `sub` differs for every app, so nobody knows theirs in
  advance. Read it off `agni token ls` after the person's first sign-in under another rule.

### Signing in with a local account

Say the server runs on a network with no way out, or the organisation won't approve an OAuth client,
and the team still wants each person to sign in as themselves. The operator can make local accounts
with a username and password instead (agni issue 1815). Nobody can sign themselves up.

```bash
printf '%s\n' "$ALICE_PASSWORD" | agni users add alice --store file:///srv/agni/meta --password-stdin
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --tls-cert /etc/agni/cert.pem --tls-key /etc/agni/key.pem --local-accounts
```

- `agni users` works on the `--store` directly, like `agni token`, so making an account takes access
  to the server's machine. It takes the same store URLs, and `ls`, `rm` and `passwd` sit beside
  `add`.
- A password comes only through `--password-stdin`, so it stays out of the shell history. It needs at
  least 8 characters, and the store keeps a bcrypt hash of it. A username is 3 to 20 letters, digits,
  dashes or underscores, and case doesn't matter.
- `/signin` shows a username and password form beside any GitHub or OIDC button, and the token form
  stays under it. A person signed in this way is the caller `local:<username>`. The minted token
  works for 30 days, and `agni token ls` lists it as "local sign-in".
- A wrong password and an unknown username get the same answer and take as long, so the form
  doesn't say which accounts exist. After 5 tries for one username, or 20 from one address, the form
  asks the person to wait. The address is the one `--trusted-proxy` reports.
- `agni users passwd` and `agni users rm` stop the next sign-in. A token minted at an earlier sign-in
  keeps working until it expires, and `agni token revoke` ends it sooner.
- `--local-accounts` needs `--auth tokens`, and in a `--config` file it's `local_accounts: true`.
- `agni login --with local --user alice --password-stdin` signs in from a terminal and keeps the
  token, as a GitHub or OIDC login does (agni issue 1879). The password comes on stdin.
- The CLI posts `{"username", "password"}` to `/signin/local` with `Content-Type: application/json`.
  The server answers `{"token", "subject", "expires"}` and sets no cookie. A refusal is
  `{"error"}` with a 401, a 429 or a 400. The JSON path shares the form's limits and its password
  check, and the form's own path is unchanged.

### Your server's own name

A company that runs agni for its people can call it by its own name, say Acme EDA, so nobody wonders
what Agni is (agni issue 1986).

```sh
agni serve --brand-name "Acme EDA" --brand-logo /etc/acme/logo.svg \
  --brand-note "Run by Acme's hardware team. Ask #eda-help for an account."
```

- `--brand-name` replaces Agni in every page title, the landing page's heading, the way home on each
  page, the sign-in page, and the check report the viewer downloads, whose file is then named like
  `board.acme-eda-check.html`.
- `--brand-logo` shows a logo beside the name. An `https://` URL is used as it is. A file of up to
  1 MB is read when the server starts and served at `/brand/logo`, which opens without signing in,
  since the sign-in page shows it. A file that isn't an image stops the server from starting.
- `--brand-note` adds one line under the sign-in page's heading.

The binary, its commands and its messages keep agni's name, so `agni token create` and
`agni login` read the same everywhere. A page the CLI writes for a server's answer carries the
server's name, as `agni check --format html --remote` and `agni query --format html --remote` do. The
same command run on your own machine says agni, since no server named it. The server gives its name
in `GetServerInfo`'s `brand`, so a client of your own can do the same.

## Analysing in the visitor's browser

The viewer's analysis can run in the visitor's browser instead of on the server. The engine is the
same Go code compiled to WebAssembly, and it answers the same calls the server does, so the panels
cannot tell which one answered. `make wasm` builds it, and then either the server or a single page
picks it:

```
agni serve --engine wasm --mount tut=examples/tutorial-project
```

A page's `?engine=wasm` or `?engine=server` overrides the server's choice for that page. On the
`wasm` engine the page fetches the design's files from the server once and analyses them in a worker,
and after that only listings and file reads reach the server. Files a visitor drops on the page stay
in the browser whichever engine is chosen.

A design whose files add up to more than `--wasm-max-bytes` (128 MB by default) goes to the server
engine instead, and the top bar says so. The default comes from measuring a 97 MB KiCad board, which
the browser read in 2.4 s and checked in 8.8 s.

The server lists a design's files for a browser up to `--design-files-max-bytes`, 256 MB by default
(agni issue 1998). An archive in the design's folder counts at its unpacked size, since the browser
fetches each member unpacked. A 32 MB `odb.tgz` that unpacks to 229 MB counts as 229 MB. A design over
the cap opens on the server engine whichever engine the page asked for, and the top bar says why it
fetched no file. `check --remote` cannot send such a design, so name it in a mount the server holds.
The same cap bounds a design sent as files.

A server also builds each design's seed, the store a browser worker would write for it, so a page
on the `wasm` engine restores the parsed board rather than parsing it itself (agni issue 1525). By
default it builds one in the background as soon as a request names the design, so a teammate's first
`wasm` visit finds it ready (agni issue 1572). The seed borrows the board the server parsed for its
viewers rather than parsing it again (agni issue 2129). It still reads the schematics and packs the
board's layers, and on Jetson's 81 MB board that takes one open's peak from 243 MiB to 322 MiB. A
server whose viewers read
on the server engine has no use for the seed, and `--warm-seeds=false` builds one only when a `wasm`
page asks for it (agni issue 2122). The Helm chart runs that way unless its `warmSeeds` value says
otherwise. The server keeps each listed file's hash by its size and modification time, so a design
listed again reads only the files that changed.

When the Load page can't read a design but the viewer can still open it, **Open the viewer anyway**
counts down from 5 and then opens the viewer. **Stay** keeps you on the page with the reason.

With no server at all, `agni site <outdir> --base <path> --seed <name>=<folder>` writes the viewer,
the engine and the seeded designs as static files for any web host to serve.
[The public demo](../../demo/) runs this way, since the project hosts no server for it. It holds
the tutorials' gateway board and a few open-source KiCad boards from the samples corpus. You can also
drop a folder or an archive (`.zip`, `.7z`, `.tar.gz` and the like) of your own files on its "Open files" page. They stay in your browser's
storage and are never sent anywhere. An agent can't move a demo tab, since that needs a server
running `--mcp --viewer-rooms`.

## Kept reads

The server keeps what it read between requests, so a second query, check or drawing on a design
costs its own work rather than another parse of every file. On a 1,834-component KiCad board, a
repeated net count went from 656 ms to 2.5 ms and a one-rule check from 1.35 s to 18 ms.

A kept read is checked on every use against each file it opened, walked or looked for and did not
find: the entry, every sub-sheet, a declared companion, the board and the symbol libraries. Edit any
of them and the next request reads the design again. A read whose project configuration cannot be
identified is never kept. A check also keeps each rule's findings on the kept model, so a later
check of the same design runs only the rules it has not run yet. `--cache-design-entries <n>` sets how many
reads are kept when no byte budget applies (default 75), and 0 keeps none. Each sheet's drawing and
each packed board layer is a read of its own, so a large board's open holds about 25.

The kept reads also have a byte budget, so the server's memory grows with its container rather than
with the designs people open (agni issue 1972). By default it is half of `GOMEMLIMIT`, or half of the
container's cgroup memory limit when that is unset. With neither, nothing bounds it.
`--cache-design-bytes <n>` sets it, and 0 turns it off. With a budget, the budget alone decides what
is kept, and `--cache-design-entries` stops counting (agni issue 2155). The sizes are estimates. A kept design or
board counts five times its encoded size, which is about what each held on two real boards. A model
counts six times its design and once its board. It reads the board the cache keeps rather than a
copy, so the board counts once (agni issue 2195). The fact base a query builds on a model adds three
times more. Past the budget the least recently used reads go
first. A read that cannot fit is refused with `resource_exhausted` before it runs. Before a parse,
the server counts the design's files on disk, with an archive's members at their expanded size.
Before a model, it counts the parsed design and board. Two large reads running at once each reserve
their room, so the second is refused rather than both running.

A check, query or review holds the parts it reads until it answers. Each kind of part may hold at
most its share of the budget: the board's layers half, and a schematic's sheets a quarter.
`--cache-design-board-share` and `--cache-design-sheets-share` set the two shares (agni issue 2334).

The cache settings sit in one `cache:` section of a serve.yaml. The old flag names, such as
`--design-cache-bytes` and `--uploads-cache`, still work and say which name replaced them.

```yaml
cache:
  design:
    entries: 75                 # --cache-design-entries, when no byte budget applies
    bytes: 2147483648           # --cache-design-bytes
    board_share: 0.5            # --cache-design-board-share
    sheets_share: 0.25          # --cache-design-sheets-share
  uploads:
    dir: /var/lib/agni/uploads-cache   # --cache-uploads-dir, in front of a bucket --uploads
    max_bytes: 5368709120              # --cache-uploads-max-bytes
  parts:
    dir: /var/lib/agni/parts-cache     # --cache-parts-dir, in front of a bucket --answers-store
```

With `--parts`, a check, query or review reads the board's parts one at a time and holds each until
it answers, so its rules decode a layer once (agni issue 2302). The parts one request holds may take
half the budget at most. A request whose parts would take more is refused with `resource_exhausted`
before it decodes the part that does not fit, and the server keeps none of its answer. Once the
request answers, the server drops the parts.

Say ten people open ten designs the morning after a restart. Each open misses the kept reads, and
ten parses at once would hold ten designs' worth of memory together. `--cold-opens <n>` reads at
most n designs at once on a miss, and the rest wait their turn (agni issue 1827). It defaults to 1,
and 0 lets any number run at once. A design takes one turn however many people open it, so five
viewers of one cold design still share one parse, and its schematic and board read side by side. A
read that waits says so in its timing, as `wait.cold`.

An archive in a mount is kept apart from these reads (agni issues 1966 and 1972). Listing a folder
reads only the first block of each archive in it. An archive that something opens is kept as its
member index, up to 256 MB of indexes per mount, and is opened again once it changes. A member read
goes back to the file on disk. An archive inside another archive holds its bytes too, and is opened
again when the outer one changes. A tar inside gzip, bzip2, xz or zstd can only be decoded from its
front, and so can a solid `.7z`, so reading one member decodes it all. The decoded members are held
for the reads that follow, at most 256 MB across the server, and let go a minute after the last one.

## Several replicas

Say three replicas run behind one ingress, and two people open the same design. If their requests
reach different replicas, each replica parses the design and holds it in memory. The server gives
each design a routing key so a router can send its requests to one replica (agni issue 1827).

- The key is a number agni hashes from the design's name, or from its netlist's URI for a design in
  a mounted folder. A design's folder, its entry and a declared companion all get one key. A stored
  design keeps its key when its files change.
- Every replica given one `--diagnostics-key-file` issues a design the same key. Without the file,
  each process draws its own key, which only a single server should do. The key file works without
  `--diagnostics`.
- The same file signs the tokens the viewer fetches a board's parts with. A viewer's catalog
  request can reach one replica and its part fetches another, and with one key file the second
  replica accepts the first's tokens. Without it the second answers 403, and the viewer asks again
  for the catalog (agni issue 2247).
- It also signs the access tokens MCP clients get when they sign in through the server, so one
  replica takes another's (agni issue 2272). The clients, codes and refresh tokens live in `--store`,
  and a revoked token goes on a list there that every replica checks. [Connecting to a shared
  server](../asking-with-an-llm/#connecting-to-a-shared-server) covers the sign-in.
- `GetDesign`, `ListDesigns` and `Ingest` return it as `routing_key`. The viewer page for a design
  carries it from the start, so the page's first request already names its design. The viewer sends
  it as the `X-Agni-Design` header on every request, its raw files and seed included, and so does
  `agni --remote`. A comparison goes where its open design goes.
- The router hashes that header. With ingress-nginx this is
  `nginx.ingress.kubernetes.io/upstream-hash-by: "$http_x_agni_design"`, a consistent hash, and the
  Helm chart sets it above one replica. A request naming no design, such as a page of the design
  list, hashes alike and reaches one replica. The hash keeps a design in one replica's caches, and
  nothing breaks without it: a replica answers a board's layers and keys from the snapshot the
  replica that handed them out stored (agni issue 2382). A replica that writes sweeps those
  records once their design is deleted, at start and hourly (agni issue 2395).

Replicas can start together on a fresh postgres database. Each one creates agni's tables as it
starts, and they take turns under one Postgres advisory lock, so the first makes the tables and the
rest find them. Before that, all but one replica failed with SQLSTATE 23505 and restarted (agni issue
2369). Datastore has no tables to make, and on sqlite the lock does nothing.

`make image kind-up exercise-multi-replica` runs the chart as three replicas on kind, over Postgres
and a SeaweedFS bucket. It checks that no agni pod restarts while the chart installs, each design's
requests reach one replica, a design reopens on another replica when its own is deleted, an `agni
login` started on one replica finishes on another, and each replica's diagnostics agree with `agni
trial --profile` within 20%.

## Keeping prepared answers in a store

Say a server restarts, or a second replica starts beside it. Each one reads every design again, and
the first person to open a design waits while its board is parsed and packed.
`serve --answers-store <url>` keeps those answers past the process (agni issue 2045). It takes a
`file://` URL naming a folder, created if absent, or a bucket, `s3://<bucket>/<prefix>`,
`gs://<bucket>/<prefix>` or `azblob://<account>/<container>/<prefix>`. A bucket signs in as
`--uploads` does, and `--s3-endpoint`, `--gcs-endpoint` and `--azblob-endpoint` point it at another
host. In a `--config` file the key is `answers_store`, and the Helm chart passes it the same way,
as `serve: {answers_store: s3://<bucket>/answers}`. The enterprise compose bundle sets it to
`file:///var/lib/agni/answers` in its data volume, and `AGNI_ANSWERS_STORE` in `.env` changes it.

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files \
  --answers-store file:///srv/agni/answers
```

The store keeps a design's parse and derived design, its drawings, its board, the board's packed
rows, layers and keys, its catalogs of parts, and each stored design's parts manifest. The parts themselves sit under `parts/` in the
folder or prefix, each with a brotli copy, and the server sends them from there (see
[A design as parts](../../architecture/parts/)). With no `--answers-store`, the parts and the answers go in
temp folders the server removes when it stops. The cache then drops a parsed board once its parts
are written, and restores it for the next check rather than parsing it (agni issue 2297). Each entry records the content of every file its read touched. A
server restores an entry only when those files read the same now, so an edited design is read
again. An entry names its files by their paths on the server. A replica restores it when it mounts
the same folders at the same paths, and builds its own otherwise. A new pod over a bucket `--uploads`
rebuilds each design's folder from the blobs at the same path, and restores its answers (agni issue
2293). Each entry is also keyed by the build that wrote it, so a new release builds its own answers and never reads an older release's. A
plain `go build` from a dirty tree names no build and keeps nothing in the store, and `make agni`
stamps one.

With the flag set, or with `--parts`, which is on by default, a design written to `--store` is
prepared in the background. An upload, a link, an import, a sync and an added design all count. The
server ingests the design with its board and makes its board layers and schematic sheets into parts,
one design at a time, so the stores hold its answers before anyone opens it. A write that sets
`wait_prepared`, as `agni designs push` and `replace` do, answers once that is done, or after
`--prepare-wait`. Then
it drops the design from its own cache. Behind a router, the replica that took the write is rarely
the one the design's viewers reach, so it keeps none of the design, and the first open on any
replica restores it (agni issue 1827). Any other write answers before the preparing starts. A failed
preparation is logged, and the write stands. A design in a mounted folder is stored when someone
first opens it, unless its mount is an `--ingest-mount` (see [Azure Blob Storage](#azure-blob-storage)).

A design stored before parts existed, or packed by an earlier release, is prepared when the server
starts (agni issue 2274). The server logs `preparing designs/<id>, whose parts this version has not
made` for each one, and one replica does this for all of them.

With a bucket `--answers-store`, `--cache-parts-dir <dir>` keeps the server's local copy of each part
past a restart, so a restarted server sends the parts from disk (agni issue 2277). Point it at a
persistent volume. The Helm chart sets it to `/var/lib/agni/parts-cache` on its data volume.

Under `--parts=false`, the compressed bytes a server sends for a board's layers stay in
memory, and a restored server compresses each layer again the first time someone asks for it.

## Where a server's memory goes

`--pprof localhost:6060` serves Go's runtime profiles on a listener of its own. On a pod, forward
the port and ask for the heap:

```
kubectl port-forward pod/agni-0 6060:6060
go tool pprof -top http://localhost:6060/debug/pprof/heap
```

The profiles ask nobody who they are, and a heap profile shows what the server holds, so an address
off loopback is refused. `GOMEMLIMIT` makes Go collect sooner as the process nears it, but cannot
free what is still referenced, and a profile shows what references it. With `GOMEMLIMIT` unset,
`agni serve` sets the same limit to 90% of the container's cgroup memory limit, keeping at least
64 MiB below it, and says so on stderr (agni issue 2195). Without it Go collects only when the heap
doubles, and a server's peak ran three times its live heap.

Read the heap with `?gc=1` once no request is running. An answer the server has just sent stays live
for a short while, and on Jetson a check answer is about 10 MB. A reading taken right after a check
counts it, and it looks like memory the server keeps per viewer. Several viewers on one design share
one kept check run (agni issue 2122). Four Jetson viewers hold what two do.

## A work budget for served queries

A query that joins two large relations can run for minutes on a big board, and a shared server
answers everyone's queries from one process. `--query-budget <work>` stops any query, and any
query-backed rule a check or review runs, once it has done that much work. A query stopped this way
returns `resource_exhausted` naming the budget, and a rule stopped this way reports one inconclusive
finding saying so, since it never decided. A request can ask for a smaller budget with
`work_budget` and never for a larger one.

No budget is enforced by default, because the right number depends on the boards a deployment
serves. Instead the server logs every query costing more than `--query-budget-warn` (10,000,000
units by default) with the query and a budget ten times its cost, so a deployment can watch what
its users ask before choosing one.
This line is from the tutorial project's board with `--query-budget-warn 100`:

```
query cost: /agni.v1.webapi.QueryService/RunQuery spent 394 work units, over the 100 warning threshold; no budget is enforced, and --query-budget 3940 would allow ten times this cost: component.net(?a, ?n), component.net(?b, ?n) => ?a, ?b
```

One unit is one tuple a rule derives or one fact a lookup reads, and a circuit walk such as
`net.reaches` adds one for each connection it examines, so the number grows with the board. On a public 1,123-part sample board the heaviest shipped example query cost about one
million units. `agni query --format json` and the `RunQuery` response report what an answer cost
as `work`. A served request also stops when its caller goes away, which returns `canceled` rather
than an error about the request.

## Where a request's time goes

A slow request can say where its time went. `--slow-request <duration>` logs one line for every
request over it, naming the stage that took the most, the tier that answered each cached read, and
the slowest rules. A request that carried a routing key in `X-Agni-Design` names it as `routed
<key>`, so a replica's log says which design a slow request was routed by. These two lines are the tutorial project's board, asked twice with
`--slow-request 1ms`:

```
slow request: /agni.v1.webapi.CheckService/CheckDesign took 87ms, over 1ms; slowest stage resolve.overlay 44ms; cache model=built design=built board=built geometry=built; slowest rules profile/emmc-signal-missing 3ms, profile/spi_nor-signal-missing 3ms, dl/power-pin-mistyped 2ms, profile/pcie-signal-missing 2ms, profile/emmc-host-incomplete 2ms
slow request: /agni.v1.webapi.CheckService/CheckDesign took 29ms, over 1ms; slowest stage resolve.overlay 17ms; cache model=memory geometry=memory; slowest rules profile/emmc-signal-missing 2ms, profile/emmc-signal-dangling 1ms, profile/emmc-host-incomplete 1ms, gateway-profiles/can-host-incomplete 1ms, gateway-profiles/can-esd-missing 1ms
```

The second request found the model in memory, so it read nothing, and the cache column says so. If
a cache layer reads `built` on every request, the server is failing to keep that design. When
evaluating a query was the slowest stage, the line carries that query's plan as well.

Any client can ask for the same breakdown on a single request by sending an `Agni-Timing: 1` header
(`Agni-Timing: explain` adds each query's plan). The response then carries it in an `Agni-Timing`
header, as the `RequestTiming` message in protojson, and as a `Server-Timing` header. A browser's
network panel draws that header as a bar per stage. The breakdown travels in headers rather than in
the response, because a number that varied on every run would make every saved answer differ from
the last. The viewer asks for it when its address carries `?timing` (or `?timing=explain`) and logs
each request's breakdown to the console, and the browser engine answers it just as the server does.
The CLI's `--timing` on `check`, `query`, `trace` and `review` prints it from the same record, and
`query --explain` prints the plans alone.

To find which stage raised the memory peak, send `Agni-Timing: memory` instead, or open the page with
`?timing=memory`, or pass `--timing-memory` on the CLI. Each stage then carries the process's memory
as it ended, and each rule what it allocated.

Stages nest, so `build.model` includes the reads beneath it (`read.netlist`, `read.board`) and the
model it builds, and the stage list says when each started as well as how long it took.

A request that packs a board also lists each copper plane too large to triangulate whole (agni
2014). The packer cuts such a plane into cells, and `tiled_shapes` gives each one's layer, net,
vertex count, holes, cells, its largest cell and its time. Two numbers say tiling fell short.
`uncut` counts cells that no cut could split without crossing a hole, and each one costs what the
whole plane cost before. `slit_pairs` counts zero-width slits that the format's reader left in the
outline. The `--slow-request` line names a plane only when one of them is above zero, as
`tiling fell short on In2.Cu +3V3: 63507 vertices, 1169 holes, 42 cells, largest 10753, 31.8ms, 1 uncut`.
The packed board is kept, so only the request that packed it lists its planes.

`?timing` also times the drawing (agni issue 1331). Say a board lags when you pan it. Open the page
with `?timing`, open the board, and pan and zoom for a few seconds. Each drawing logs one line when
it opens a sheet and one more each time you stop moving it. Each line covers every pan since the
sheet opened, so the last one is enough. This one is Jetson's board on an M5 Pro, folded here one
key per line, though the console prints it on one.

```text
agni draw canvas: {
  "renderer": "webgl",
  "env": {"gpu":"ANGLE (Apple, ANGLE Metal Renderer: Apple M5 Pro, Unspecified Version)","gpuVendor":"Google Inc. (Apple)","dpr":1,"cores":18,"memoryGb":32,"cssWidth":930,"cssHeight":608},
  "scene": {"primitives":40937,"vertices":778326,"labels":5732,"images":0,"elements":0,"buildMs":56.2},
  "bursts": 1,
  "frame": {"n":19,"p50":8.3,"p95":9.3,"max":9.3},
  "draw": {"n":20,"p50":0.6,"p95":0.9,"max":1.4},
  "text": {"n":20,"p50":0,"p95":0.1,"max":0.1},
  "drawCalls": {"n":20,"p50":5069,"p95":37591,"max":39817}
}
```

`frame` is the time from one animation frame to the next one after an input, so it counts everything
the browser did to show that input. `draw` and `text` are what the WebGL drawing itself spent per
frame, in its draw calls and in moving its text layer. So when `frame` is far above `draw` plus `text`, the
browser spent the frame on layout and compositing, which on a board often means the text layer.
An SVG drawing reports `frame` and `scene.elements` alone. The line holds numbers, the renderer's
name and the GPU's name. It has no field that could carry a net name, a part or a sheet name, so a
line from a private board can go in a public issue. Send the request timings above with it, since a
slow first open shows up in those.
