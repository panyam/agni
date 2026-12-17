---
title: "Keeping designs on a server"
description: "Keep designs, revisions and runs in a server's store, and link them to the repos and buckets they come from."
---

A server started with `--store` and `--uploads` keeps designs of its own. A user pushes a board
once, then checks, diffs and reviews it by name, with no folder on their machine. The server keeps
each design's revisions, its links to repos and buckets, review runs and acknowledgements.
[Running the server](../running-the-server/) brings one up.

{{ includeFile "figures/server-designs-store.svg" }}

A project holds series, a series holds a design's revisions, and a revision holds artifacts such as
a schematic and a board. The store keeps those records. The uploads keep the files, once each, by
hash.

## The store and the uploads

`serve --store <url>` names where the server keeps its records, and `serve --uploads <url>` where
it keeps uploaded files (agni issues 1732, 1739). `--store` takes four kinds of URL (agni issue
1733), and refuses a bare path with the `file://` form it meant:

- `--store file:///srv/agni/meta` keeps each record as a small YAML or JSON file in that folder.
- `--store sqlite:///srv/agni/agni.db` keeps every record in one sqlite file. The file and its
  folder are created if absent, and only the server's user can read the file.
- `--store postgres://agni@db.internal:5432/agni?sslmode=require` keeps them in a postgres database,
  which must exist. The password comes from `PGPASSWORD` or a passfile (`PGPASSFILE`, or
  `~/.pgpass`). A URL with a password is refused, since it would show in `ps`. Options such as
  `sslmode` and `search_path` pass to the driver. `azure_auth=entra` signs in with an Entra ID
  token, as the [deploying guide](../deploying/#a-postgres-server-that-takes-entra-id-sign-in-only)
  sets up.
- `--store datastore://my-project?namespace=agni` keeps them in Cloud Datastore, or Firestore in
  Datastore mode, with Application Default Credentials. `datastore://?namespace=agni` takes the
  project from them, and `DATASTORE_EMULATOR_HOST` points it at the emulator.

All four keep the same records, so the rest of this page applies to any of them. Runtime mounts,
connections, sealed tokens and `--auth` tokens go in the same store. `agni token` and `agnids serve
--store` take the same URL. sqlite and postgres go through GORM, and the server creates its tables
on start. A server doesn't move records between kinds of store, so pick one at the start.

`--uploads` takes a folder, `file:///srv/agni/files`, created if absent, or a bucket,
`s3://<bucket>/<prefix>` or `gs://<bucket>/<prefix>` (agni issue 1730). A bucket signs in with the
AWS default chain or Application Default Credentials. `--s3-endpoint` or `--gcs-endpoint` points it
at another host, such as MinIO.

The engine reads a design through a folder. So in front of a bucket, `--cache-uploads-dir` keeps a
copy of each file the server reads and every view the engine reads. A pod on a fresh node fetches
each file again when it needs it, and rebuilds the views at start. `--cache-uploads-max-bytes`
bounds that folder (agni issue 2305):

- The hourly sweep trims the copies read longest ago. Then it drops the views of designs no one read
  in the last hour, and trims again.
- A dropped copy or view comes back from the bucket on its next read.
- The default is half of the cache's copies plus the volume's free space at start. 0 bounds nothing.
- `agni serve --check` prints the folder's size against its bound, and fails when the volume can't
  hold that much.

The store holds no file bytes. It holds each design's record with every artifact's paths and hashes,
the projects, the snapshot definitions and the review runs. The uploads keep each file once, under
its SHA-256, and never change it. A store alone keeps snapshots and review runs. A server without
`--uploads` refuses a design's files, and `--uploads` without `--store` is refused.

## Keeping snapshots across a restart

A client asks its questions about a snapshot, a design the server ingested and holds under a name.
The server keeps each snapshot's definition, and ingests an evicted one again when asked. With
`--store` the definitions go on disk, so a snapshot made before a restart answers too (agni issue
1639). Uploaded files go to `--uploads`, so a snapshot sent as files also comes back.

## Keeping designs

With `--store` and `--uploads`, the server keeps designs and projects of its own (agni issues 1693,
1694, 1696, 1739).

### Pushing a revision

Say a user keeps a board `memory_unit` from a KiCad folder as the revisions of a series titled B200
(agni issues 2429, 2432):

```bash
agni series create --title B200 --remote http://localhost:8080
agni designs push ./memory_unit --series B200 --remote http://localhost:8080
agni designs list --series B200 --remote http://localhost:8080
agni designs replace memory_unit schematic ./memory_unit-fixed/ --type schematic --remote http://localhost:8080
```

`push` saves the folder as the series' next revision and prints `append revision 1 to B200
(series/s4qd2m7x) in Global`. The schematic, with its sheets, and the board are two artifacts.

- With no `--series`, push makes a series titled after the design. It writes `series: series/<id>`
  into `design.yaml`, after asking or with `--yes`, so later pushes and clones append to it. A
  read-only folder gets no write, and push prints the `--series` to pass next time.
- A folder that matches the latest revision appends nothing.
- A copied folder, with its entry gone or most files new, asks whether to `--append` or start a
  `--new-series`.

`replace` swaps the schematic, every sheet in one write, and leaves the board alone. With `--type
schematic` the server refuses files that read as a board or a netlist (agni issue 2217). Both
commands wait while the server makes the design into parts, and push prints `parts: board ready,
109 parts in 4200 ms` (see [A design as parts](../../architecture/parts/), agni issue 2240).

`check`, `diff` and `query` then name the stored design, and the server reads its own copy (agni
issue 1695):

```bash
agni check designs/memory_unit --remote http://localhost:8080
agni diff designs/memory_unit designs/memory_unit-rev-b --remote http://localhost:8080 --format json
```

A stored design keeps four keys of `design.yaml` and nothing else:

- `entry:` and `companions:` pick its artifacts and the one analysis reads. An ODB++ board and an
  EDIF schematic export declared together are one design.
- `intent:` and `flatten_hierarchy:` become the design's own. A later push, add or link replaces
  them, and a missing key leaves the design's value. So `flatten_hierarchy: false` turns a whole read
  off, and deleting the line does not (agni issue 1887).

### Read configs and rule sets

A project goes up as resources, each named after the project (agni issues 2451, 2677):

- A lexicon, a BOM mapping, a part list and symbol packs say how to read a design. A design's or a
  project's read config names them.
- Datalog modules, `modules/<path>`, hold the `lib:` relations.
- A rule set, `rulesets/<id>`, says what to check. It holds profiles, params, query sets, rules,
  checklists and naming rules.

`agni config push` writes a whole `project.yaml` into them. It writes the lexicon to
`lexicons/<id>`, the BOM mapping to `bomMappings/<id>`, the approved parts to `partLists/<id>`, each
`symbols:` folder as a symbol pack, each `lib:` module as `modules/<path>`, and the checking sections
as `rulesets/<id>`. It prints every reference:

```sh
agni config push ./b200 --remote http://localhost:8080
agni projects config b200 --lexicon b200 --bom-mapping b200 --rule-set b200 --remote http://localhost:8080
agni designs config b200-rev-a --part-list b200 --remote http://localhost:8080
agni checklists rulesets/b200 --remote http://localhost:8080
agni review designs/memory_unit --rule-set b200 --remote http://localhost:8080
```

- A push of an unchanged file changes nothing. A changed lexicon, mapping or module is committed
  through a draft.
- `projects config` and `designs config` change only the flags given. An empty flag such as
  `--part-list=` clears that field.
- `review` takes the rule sets' first checklist unless `--checklist` names another.
  `agni checklists` lists them, the default first.
- A `project.yaml` that declares `intent:` is refused. Intent belongs in each `design.yaml`.
- When `design.yaml` extends the project, `designs push` keeps the project's sections the same way,
  under the project's `name:`. Profile rules are then named `b200-profiles/...` as on the folder. A
  resource with the same content is left alone, and `--no-project` skips them all.
- On a stored design the server's catalog decides the rules. `--rule` names go as written, `--tag` is
  refused, and each repeated `--rule-set` layers over the one before.

The server holds these resources, and yaml is only a way in and out. `PackDraftService.RenderPack`
writes a lexicon, a BOM mapping, a part list or a rule set back out as a `project.yaml`.

Each of these has a page, `/lexicons/<id>`, `/bomMappings/<id>`, `/partLists/<id>`,
`/symbolPacks/<id>` and `/modules/<id>`. An edit there goes into the record's draft, and the draft
bar tries it on every design that reads under the record, then commits it. A symbol pack's page
adds, replaces and removes symbols by key, such as `devices/res.sym`, and moves the pack onto a
mount folder. A mount pack's symbols change at the mount, so its page lists them read-only. A
module's page edits its path and text. The server refuses text that does not load, and the modal
shows the line and the clause it refused. The list pages of symbol packs and modules make a new one, so a team
can start either one without a `project.yaml` (agni issue 2683).

A rule set's page, `/rulesets/<id>`, works the same way for its asserts, edge classes and group kinds
(agni issue 2647). The assert form shows only the arguments its template reads, and offers the
draft's own group kinds, roles and edge classes. A change the rule set would not load with, such as
removing a group kind an assert still runs over, is refused, and the message names the assert. The
overview still lists the rule set's files, its profiles, params, query sets, rules, checklists and
naming rules, which change only through Replace from a project folder or a push.

A check reads the design under these (agni issues 2433, 2451, 2678):

1. its read config, each field from the design, else its project, else the server's default read
   config, whose lexicon is `lexicons/default`
2. its rule sets, from the design's check config, else the project's check config, else the
   project's default rule sets
3. the `--rule-set` ones

A rule set named twice applies once, and `--ignore-default-rule-sets` drops the project's. The
design's read config always applies, and a new revision that names none starts with its
predecessor's. `agni projects rulesets <project> <id>...` sets the default rule sets, and
`agni projects config <project>` sets the read config.

`lexicons/default` holds the built-in vocabulary (agni issue 2679). The server makes it at start
when it is missing, and a team edits it on its page like any lexicon. A release can ship a newer
built-in vocabulary. `agni config reset-lexicon` writes it into a draft of `lexicons/default`, so
the team tries it on every design before it commits:

```sh
agni config reset-lexicon --remote http://localhost:8080
```

A project is a title and its default rule sets, kept as `projects/<id>.json`. Its designs are those
in its series (agni issue 2441). `agni projects create` makes one, and `agni projects add` moves a
design's series into it with every revision.

### Which project a new series joins

Picture a server that mounts the team's folder and links the folder's rule set. The
folder's `project.yaml` declares a project of the same `name:`, served read-only. It applies every
rule set linked from its folder, at any ref, after its own defaults (agni issue 2599). Both pushes
put the board there, with the folder's checklists:

```bash
agni designs push boards/gateway --project gateway --yes --remote http://localhost:8080
agni designs push boards/gateway-rev-b --new-series --yes --remote http://localhost:8080
```

Without `--project`, push and `designs add` put a new series in the first of these (agni issue
2603):

1. the project whose id `project.yaml` declares, if it applies the rule set
2. the first project that applies the rule set
3. a new project

A `--project` that doesn't apply the rule set refuses a new series and names `agni projects
rulesets`. An append to such a series warns, and `agni projects add <project> <design>` moves it.
push ends by naming the series' project.

### Reports and shipped revisions

A report keeps a check under the design, and says later whether its files, a resource its read
config names, or a rule set changed:

```bash
agni reports create designs/memory_unit --rule-set b200 --remote http://localhost:8080
agni reports list designs/memory_unit --remote http://localhost:8080
```

`agni designs freeze` keeps the report a revision ships with, running one or taking `--report`, and
pins in the design's read config the version of each resource it read (agni issue 2434):

```bash
agni designs freeze memory_unit --rule-set b200 --remote http://localhost:8080
agni designs since-shipped memory_unit --remote http://localhost:8080
```

A frozen revision takes no artifact write, so a fix goes in the next revision. It still follows its
rule sets. After the team changes `b200`, `since-shipped` prints "ship report under
rulesets/b200@2d1dc4965d8f, 4 new findings since, from rulesets/b200 changes" and each new finding.
The design and series pages show the same. `--pin-rule-sets` also pins the rule sets, as
`rulesets/b200@<version>`.

### Where the files go

The store keeps `designs/memory_unit.yaml`. The uploads keep the files under `blobs/` and serve them
as the mount `uploads`, at `designs/memory_unit/<rev>/<artifact>/<path>`, with a `design.yaml`
written from the record.

- Each write makes a new revision folder, named by a hash of its contents, and leaves old ones. A
  snapshot of an older revision keeps answering.
- At startup and hourly, the server removes revisions and files over an hour old that nothing names
  (agni issue 1742).
- A snapshot can name its design, `Snapshot.design`. Every client then shares one snapshot, with the
  id `DesignSnapshotID` gives, and a restart rebuilds it from the name.

Over the wire, `DesignService` and `ProjectService` create, change and delete designs and projects.
A client sends an artifact as paths and hashes, and the contents the server asks for with
`SnapshotService.UploadBlobs`. A project in a mounted folder refuses writes.

### In the browser

`/designs/` lists every stored design by series, with its id, revision number and when it changed
(agni issues 1719, 2568). **View** opens it in the viewer, and **Details** opens its page.

**New**
takes an optional folder and title (agni issues 2186, 2203). An empty title takes the folder's name,
and no folder makes an empty design. **More** holds a series and a predecessor. **Import from GitHub
instead** copies one commit of a repo, named after the repo and folder, so a second import adds a
revision.

A design's page, `/designs/<id>`, has **Open in viewer** and a revision picker, newest first. The
address follows the pick. **New revision…** uploads the series' next revision. Archive and Delete
act on the revision shown. Each artifact row has **Replace…** and **Delete**, and **Add files…**
adds an artifact. `/mounts/` browses folders.

**Add files…** asks what the files hold (agni issue 2568). A design reads one netlist, one schematic
and one board (agni issue 2218).

- A kind the design lacks adds an artifact. A kind it holds replaces that artifact whole.
- The server refuses files that read as another type, naming the file and the type it found (agni
  issue 2205). A `.kicad_pcb`, alone or with its `.kicad_pro`, is a board.
- Symbol libraries and other files may be added any number of times. "Whole design folder" groups,
  as New does.
- A linked artifact takes no upload until it is unlinked.

In the viewer, `/designs/<id>/view` shows the three slots at the top of the Sheets drawer (agni issue
2219), and a **Files** menu in the top bar. **Board…** picks a `.kicad_pcb` with its `.kicad_pro`,
or the board's folder.

The viewer waits for the server to prepare the design, then reopens on it,
and the notice line names any file left out. A refusal leaves the page as it was. A revision at
`/designs/<id>@<ref>/view` and a design declared in a mounted folder can't change, so they show the
"Use a board…" strip instead. A frozen revision shows no Files menu.

The top bar's **Open** menu lists stored designs by series, with a search box (agni issue 2569).
**From your machine…** opens the Load page. `GetServerInfo` tells the page what the server keeps,
as `design_store`, `design_files` and `design_import` (agni issue 2202). With no store, New is off.
With no uploads, New makes empty designs and asks for no folder.

### What an upload sends

An upload, and `agni designs push`, send only the files a design reads or keeps (agni issue 2204).
The server answers the manifest with the hashes it needs and never asks for files no reader opens,
such as a README or `node_modules`. A KiCad root sheet goes before the sheets it names, so it can
take a few rounds.

- A folder of more than 500 files or 1 GB is refused before anything goes up. `--import-max-files`
  and `--import-max-bytes` raise the caps, and 0 lifts them. One artifact's upload has the same caps.
- A schematic, board or netlist keeps what its reader opens. Symbol libraries and other files keep
  every file picked (agni issue 2212).

### Adding designs from a mount

A folder in a mount is not a design until you add it (agni issue 1736). `add` lists the boards it
finds and keeps the ones you name:

```bash
agni designs add boards/memory_unit --remote http://localhost:8080
agni designs add boards/memory_unit --yes --series series/b200 --remote http://localhost:8080
```

The server copies each board's files, records the mount and folder on each artifact, and reads
`design.yaml` as push does.

- A refused board gets a `refused` line with the reason. The command keeps the rest, then exits 1.
- `--only` narrows what `--yes` keeps.
- A board the server holds is refused. `--skip-existing` leaves it, and `--update` rewrites it when
  its files, `intent:` or `flatten_hierarchy:` changed, so `add` can run on every start (agni issues
  1860, 1864).
- gEDA, Lepton and xschem read pins from `.sym` folders under `symbols:` (agni issue 1756). `add`
  keeps each as a symbol library artifact, even beside the board's folder, so the design reads
  alone. `--no-symbol-copy` leaves them out, for symbols a symbol pack holds.
- A `design.yaml` that extends a project keeps the project's sections as resources and a rule set,
  as push does. Every design added from it shares them, and the next `add --update` replaces one
  whose content changed.
- A `datasheets:` folder is not kept. The server reads datasheet facts from `serve --datasheets`, so
  publish them there (agni issue 2523). A stored Glasgow on a server without U15's TPD3S014 spec
  fails `input-protection` on its USB-C VBUS.
- The `bom:` file is kept as an artifact named `bom`, so `bom-*` rules run (agni issues 2106, 2114).
  It reads under the design's `bom_mapping:`, else the BOM mapping its read config names. A link of the entry links the BOM
  too. Dropping `bom:` drops it on the next push or `add --update`.

### In a container

Give the store and the uploads a volume. The image makes `/var/lib/agni/meta` and
`/var/lib/agni/files` owned by its user, so a named volume starts writable. `deploy/compose.yaml`
mounts one volume, `data`, on `/var/lib/agni` for both (agni issue 1698).

## Mounts made at runtime

A server with `--store` and `--uploads` can mount a GitHub repo while it runs (agni issue 1735). Say
the team keeps a board in a public repo and wants it in the browser, with no clone on the server.
The server resolves the ref to a commit, downloads the commit's tarball, and serves it read-only:

```
agni mounts add jetson github://antmicro/jetson-agx-thor-baseboard --ref main --remote http://localhost:8080
agni mounts ls --remote http://localhost:8080
agni mounts rm jetson --remote http://localhost:8080
```

{{ includeFile "figures/server-designs-mount.svg" }}

The mount is a snapshot of that commit until it is made again, so a later push changes nothing a
design or report pointed at. Its files go to the uploads by hash, its view to `mounts/<name>/<commit>/`,
and its record to `mounts/<name>.yaml`. A restart reads the record and rebuilds a lost view.

- `/mounts/` has "Add a GitHub mount", and a × on each runtime mount (agni issue 1749). Both call
  `WorkspaceService.CreateMount` and `DeleteMount`.
- A mount from `--mount` or `--mount-root`, or one with a linked artifact or rule set,
  can't be deleted.
- A runtime mount can't name a folder on the server's disk. A private repo reads through a
  [connection](#connections).

### Large repos and Git LFS

A mount whose commit passes the cap is lazy (agni issue 1877). Say a repo holds nine boards of up to
256 MB each, 483 MB in all. The server lists the tree and downloads nothing. A read fetches the
file's folder, or the file alone when the folder passes the cap. A restart serves what was fetched.
A lazy mount doesn't open archives as folders, so a project packed in an archive isn't found.

`--mount-max-bytes` and `--mount-max-files` set the cap, 256 MB and 100,000 files by default, or
`mount: {max_bytes: ..., max_files: ...}` in `--config`. A folder past it is refused with
`resource_exhausted`.

| Mount | The cap bounds |
|---|---|
| GitHub | a whole snapshot, or one read of a lazy mount |
| bucket or SharePoint | the whole mount, downloaded when it is made |

A Git LFS pointer reads as its file (agni issue 1809). The server fetches each object through the
repo's LFS batch API with the mount's connection, and checks its size and SHA-256. On GitHub
Enterprise Server the LFS host is `--github-api` without `/api/v3`.

An object it can't read fails
the mount or link with FAILED_PRECONDITION, naming the file, as with no LFS permission or a used-up
quota. A `--mount` folder refuses a pointer too, so a checkout without `git lfs pull` fails loudly.

### Buckets and SharePoint

A runtime mount can also come from an S3 bucket, a Cloud Storage bucket, or a SharePoint or OneDrive
folder (agni issues 1729, 1730). The server downloads every file into the uploads and serves it as
it does a repo:

```bash
agni mounts add boards s3://acme-boards/jetson --connection aws --remote http://localhost:8080
agni mounts add exports gs://acme-exports/hw --connection gcs --remote http://localhost:8080
agni mounts add sp msgraph://sites/<site-id>/drives/<drive-id>/root/hw --connection sp --remote http://localhost:8080
```

There are no refs. The snapshot pins each file at its object version, else its ETag, or at a
SharePoint item's content tag. A following link moves on `designs sync`, `--poll` or a Graph
notification. A public bucket needs no connection, and Graph always does. `--s3-endpoint`,
`--gcs-endpoint` and `--graph-api` point at MinIO or a national cloud.

Every caller the server lets in can open a bucket or SharePoint mount, since the server reads it as
itself. A private GitHub repo is different, as
[Who can open a design linked from a private repo](../server-sign-in/#who-can-open-a-design-linked-from-a-private-repo)
says.

### Azure Blob Storage

Say the platform team hands the hardware group a Blob Storage container, and agni runs on AKS as a
workload identity (agni issue 1910). A mount reads a prefix in the container:

```bash
agni connections add azure --entra-tenant contoso.onmicrosoft.com --entra-client <client-id> \
  --entra-auth workload-identity --key file:/var/run/secrets/azure/tokens/azure-identity-token \
  --remote https://agni.example.com
agni mounts add boards azblob://acmeboards/designs/boards --connection azure --remote https://agni.example.com
```

The source names the account, the container and the prefix. An Entra connection signs for Blob
Storage too, so the identity needs no key. Grant it a Storage Blob Data role on the container and
nothing else. A public container needs no connection. `--azblob-endpoint` names a national cloud,
`https://{account}.blob.core.chinacloudapi.cn`, or Azurite, `http://127.0.0.1:10000/{account}`. `--uploads azblob://<account>/<container>/<prefix>`
keeps uploads in a container, signed as the pod's identity or `AZURE_STORAGE_KEY`.

Say a customer's engineers drop boards into the container, a folder per board.
`--ingest-mount boards`, or `ingest_mount:` in serve.yaml, makes each folder a stored design and
prepares it before anyone opens it (agni issue 2268).

- The server looks at start, on each `--poll` pass and on each Event Grid delivery. A file that
  arrives late, such as a board after its schematic, joins on the next look.
- Each design follows its files, so a replaced board syncs and is prepared again. Projects and
  symbol folders in the same container read as they are now (agni issue 2293).
- The container may start empty. Designs the mount didn't make are left alone, and a folder that
  leaves keeps its design.

For changes within seconds, start the server with `--azure-event-secret env:AGNI_AZURE_EVENT_SECRET`.
Subscribe the account's `Microsoft.Storage.BlobCreated` and `BlobDeleted` events to
`https://agni.example.com/hooks/azure?key=<the secret>`. The server answers Event Grid's validation,
refuses a delivery without the secret, and syncs or marks the designs above each blob.

#### Publishing through agni

Say only agni's identity holds a role on the container, and the people who publish boards hold
none. They publish through agni, and a write grant decides who may:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --auth tokens \
  --grant-write azblob://acmeboards/designs/boards=github:org:hw-team
agni designs publish ./jetson-1.1.3 --to boards/jetson --message "rev 1.1.3" --remote https://agni.example.com
agni mounts writes boards --remote https://agni.example.com
```

The server writes every file under the folder with the mount's connection, or as itself. Designs
that follow the folder then move.

- serve.yaml takes the grant as `write:` in an `access:` entry, with the source as `agni mounts ls`
  spells it. Without `--auth` nobody may write.
- The files total at most `--design-files-max-bytes`, each at most `--mount-max-bytes`.
- `mounts writes` lists who published what, newest first. `agni mounts ls` marks mounts you can
  publish into.
- A GitHub mount takes one commit per file. S3 and Cloud Storage take a publish too (agni issue
  2005), as the server's own credentials when there is no connection.

The Files page publishes too (agni issue 2006). Say Priya's grant covers `boards/jetson`. She drops
the release folder on "Publish here", checks the files it adds and replaces, and confirms. A file
someone changed since the page read it refuses the whole publish. The page deletes nothing. The
calls are `WorkspaceService.StatMountFiles` and `WriteMountFiles`, with `if_match` or `if_absent`
per file.

`ListMounts` and `GetMount` report each mount's `kind`, `source`, `ref`, `commit` and `fixed`, and
`can_create_mounts`. `make exercise-mounts` mounts Antmicro's Jetson baseboard at 1.1.2, restarts,
and lists it again.

## Linking an artifact to a mount

A stored design's artifact can come from a mount instead of an upload (agni issue 1723). Say the
team wants a design that reads the Jetson repo at a release. They link its schematic and board at a
commit:

```bash
agni designs create bb --remote http://localhost:8080
agni designs link bb schematic jetson/jetson-agx-thor-baseboard.kicad_sch@3411086e --remote http://localhost:8080
agni designs link bb board jetson/jetson-agx-thor-baseboard.kicad_pcb@3411086e --remote http://localhost:8080
```

The source is `<mount>/<path>@<ref>`. An entry file, such as the root sheet, takes the files a
reader opens from it, so the schematic holds all its sheets. A folder takes every file under it, as
an ODB++ job needs. The server copies each file by hash, so a check never waits on GitHub.
`agni designs artifacts bb` names each artifact's source and commit.

When the path is the entry a `design.yaml` beside it names, the link also links each declared
companion, from the same ref, with the id push gives it (agni issue 1873). So
`agni designs link gw board lab/hw/odb.tgz` keeps the board and its schematic export. A companion
the design already has is left alone. A sync links one the descriptor adds, and keeps one it drops
until `agni designs rm gw schematic`.

{{ includeFile "figures/server-designs-follow.svg" }}

A tag or commit pins the artifact. A branch, or no ref, follows the branch, and `agni designs sync`
moves it to the newest commit:

```bash
agni designs sync bb --dry-run --remote http://localhost:8080
agni designs sync bb --remote http://localhost:8080
```

- A sync asks GitHub once per mount and ref, and moves a repo's artifacts to one commit in one
  write. It fetches only blobs it hasn't seen.
- Linking again at another ref moves a pinned artifact.
- A link to a `--mount` folder follows the folder, and a sync compares file hashes.
- `replace` and `push` refuse a linked artifact. `agni designs unlink` makes it uploaded again,
  keeping its files.
- A private repo links and syncs through its mount's connection.

The design's page links from **Add files…** (agni issues 1727, 2203). It picks a mount, or adds a
GitHub one, walks to a file, takes a ref and names the artifact by kind. Each linked row has Sync
for a followed branch, Move to another ref, and Unlink.

`make exercise-linked-sources` links Jetson
1.1.2, moves to 1.1.3, syncs, restarts and ends in a browser. `web/browser/linkdesign.spec.ts` runs
it in the gate against a fake GitHub. The calls are `DesignService.LinkArtifact`, `UnlinkArtifact`
and `SyncDesign`, and `Artifact.source`.

### Reading a design at another commit

Say the team wants to see what changed between two releases without a design for each. A linked
design reads at any ref as `designs/<id>@<ref>`, wherever a design name works (agni issue 1725):

```bash
agni diff designs/bb@3411086e designs/bb@8e087f4f --remote http://localhost:8080 --format json
agni check designs/bb@3411086e --remote http://localhost:8080
```

The server reads each linked artifact at that commit, fetches only files it lacks, and leaves the
design as it is. Uploaded artifacts and `--mount` folders have no history and read as they are. A
tag or commit needs no GitHub call next time, and a branch resolves on every read.

`agni designs revisions bb` lists kept revisions, newest first, with the refs that name each and
each artifact's commit. After the exercise links both at 1.1.2, moves them to 1.1.3 one at a time,
and diffs:

```
designs/bb@c82028f4036a	read 2026-11-20 00:40:17; current; refs 8e087f4f946a925041380699dcde51ae8519f621; board at 8e087f4f946a925041380699dcde51ae8519f621; schematic at 8e087f4f946a925041380699dcde51ae8519f621
designs/bb@584814cd1342	read 2026-11-20 00:40:04; refs 3411086e6d6ad2384d0609c53cd6b96323f97c24; board at 3411086e6d6ad2384d0609c53cd6b96323f97c24; schematic at 3411086e6d6ad2384d0609c53cd6b96323f97c24
```

Each link writes a revision, and the server keeps the ones something names (agni issue 1774). A ref
names a revision once every artifact is pinned there, so both at 1.1.2 makes revision 1.1.2. A read
or a report names its revision. The server drops unnamed revisions, so moving artifacts one at a
time leaves no half-moved step.

`--tags` lists the repo's tags instead, read or "not read yet", and `--commits` lists a branch's
commits (`--branch` picks it). Through a connection tags come newest commit first. A public mount
with no connection lists ten a page in GitHub's version order (agni issue 1788), under GitHub's 60
an hour, and a refused call is `unavailable`. A design linked to two repos lists neither's refs.

A report names each artifact's commit, such as `schematic at 8e087f4f946a`, and its revision, so it
holds after a sync. `agni reports create bb@1.1.2` reports on 1.1.2 beside the current ones. The
calls are `DesignService.ListDesignRevisions`, `CreateReport` with a `designs/{design}@{ref}` parent,
`Report.source_versions` and `Report.revision`.

### Following a branch without running sync

Say someone pushes a fix to `main`, and the design follows `main`. It should catch up with nobody
running `agni designs sync` (agni issue 1726). A webhook tells the server in seconds, and `--poll`
asks on a timer. The two work together.

```bash
export AGNI_WEBHOOK_SECRET=$(openssl rand -hex 32)
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --github-webhook-secret env:AGNI_WEBHOOK_SECRET
agni mounts webhook jetson --url https://agni.example.com/hooks/github --remote http://localhost:8080
```

`--url` is `/hooks/github` as GitHub reaches it. The server makes the hook through the mount's
connection, whose token needs repo admin or the webhooks permission, else `permission_denied`.
Running it again updates the hook. By hand, use the same URL, `application/json`, the secret and
the `push` event.

- A bad signature gets 401. The secret only proves the sender and grants no access.
- A delivery moves only artifacts that follow the pushed branch through that repo's mounts.
- The sync asks GitHub for the commit again. A forged delivery can only spend API calls, and a late
  one never moves a design backward.
- With `--auth`, the webhook needs no token.

For a server GitHub can't reach, or a `--mount` folder, poll:

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --poll 5m
```

Each pass asks each followed branch or folder once and syncs the designs whose source moved. Servers
sharing a store take turns through a lease, held until three passes after its last renewal (agni
issue 1827). Another lease picks one server to renew Graph subscriptions.

A SharePoint or OneDrive mount follows its drive through Graph change notifications (agni issue
1729):

```bash
agni serve --store file:///srv/agni/meta --uploads file:///srv/agni/files --msgraph-client-state env:AGNI_GRAPH_STATE
agni mounts webhook sp --url https://agni.example.com/hooks/msgraph --remote http://localhost:8080
```

- Graph validates the URL first, so the server must already answer there over https.
- The server drops a notification without the secret, and moves every design following a folder in
  the drive.
- A subscription ends after about 29 days. The server keeps it in `subscriptions/` and renews it
  three days early. `agni mounts rm` ends it.
- S3, Cloud Storage and servers Graph can't reach use `--poll`.

A design syncs when its source moves, unless it is set to mark:

```bash
agni designs update bb --on-source-change mark --remote http://localhost:8080
agni designs artifacts bb --remote http://localhost:8080
```

A marking design keeps what someone reviewed. `agni designs artifacts` ends a moved artifact's line
with `newer at the source: <commit>`, and the page shows a Sync button, until a person syncs. A link
through one person's own connection can't be read with no one viewing, so it marks too and the log
says why. An older report says `run on earlier design files`. The calls are
`Design.on_source_change`, `ArtifactSource.newer_version` and `WorkspaceService.CreateMountWebhook`.

### Linking a rule set to a repo

Say the team keeps its rules in a repo, with a `project.yaml`, profiles and datasheet parameters
at the top. A rule set can read them from there (agni issue 1801):

```bash
agni mounts add rules github://acme/agni-packs --ref main --connection acme --remote http://localhost:8080
agni rulesets link house rules@main --remote http://localhost:8080
agni check designs/bb --rule-set house --remote http://localhost:8080
```

The source is `<mount>[/<path>][@<ref>]`, naming the folder with `project.yaml` or the file. The server keeps only `project.yaml` and the files it names, so
boards beside it count against no limit (agni issue 1871).

- A branch is followed by the webhook, `--poll` or `agni rulesets sync house`. A commit that touches
  none of its files leaves it unchanged. A tag or commit pins it.
- A report names each rule set's commit, `rulesets/house at 3f2a9c1b04de`, and an older one says
  `rulesets/house changed since`.
- A rule set from a private repo opens only for people who can read the repo, even after
  `agni rulesets unlink house`. Linking needs read access.
- A linked rule set refuses `rulesets push` and edits. Unlink keeps its rules and stops following.

The calls are `RuleSetService.LinkRuleSet`, `UnlinkRuleSet` and `SyncRuleSet`, and
`RuleSet.source`. A lexicon, a BOM mapping, a part list and a module link to nothing. To follow a
repo, run `agni config push` from a checkout in the repo's CI.

## Connections

A private repo needs a sign-in, and a server with `--store` keeps one as a connection (agni issue
1724). The record names where the secret is, `env:NAME` or `file:/abs/path`, and the server reads it
there each time. A bare token is refused.

```bash
agni connections add acme --github-token env:GITHUB_TOKEN --remote http://localhost:8080
agni mounts add board github://acme/board --connection acme --remote http://localhost:8080
```

A GitHub App suits an organisation, since its token covers the installation's repos and no one
person. The server trades a token signed with the App's key for an installation token, and reuses it
until shortly before it expires:

```bash
agni connections add acme-app --github-app 12345 --installation 678 --key file:/run/secrets/app.pem --remote http://localhost:8080
```

A bucket or SharePoint folder reads through a cloud connection, signed as the server (agni issues
1729, 1730):

```bash
agni connections add aws --aws --role-arn arn:aws:iam::123456789012:role/agni-reader --region us-east-1 --remote http://localhost:8080
agni connections add aws-keys --aws --access-key-id AKIA... --key env:AWS_SECRET_ACCESS_KEY --remote http://localhost:8080
agni connections add gcs --gcp --key file:/run/secrets/sa.json --remote http://localhost:8080
agni connections add sp --entra-tenant contoso.onmicrosoft.com --entra-client <app-id> --entra-auth secret --key env:ENTRA_SECRET --remote http://localhost:8080
```

- `--aws` with no key uses the AWS default chain, such as an IRSA role. `--role-arn` assumes a role
  first.
- `--gcp` with no key uses Application Default Credentials, such as GKE workload identity.
- `--entra-auth` is `secret`, `certificate` (`--key` and `--cert`), `managed-identity`, or
  `workload-identity` with `--key` naming the token file. The app needs Graph's `Sites.Read.All` or
  `Files.Read.All`.

A server in a container has no environment the CLI can name. `--seal` reads the secret on the CLI's
machine and sends it once (agni issue 1802). The server seals it under `--connections-key` and never
sends it back. `agni connections ls` shows `sealed`, and `rotate` replaces the secret while mounts
keep reading:

```bash
agni connections add acme --seal --github-token env:GITHUB_TOKEN --remote https://agni.example.com
agni connections rotate acme --github-token env:GITHUB_TOKEN_NEXT --remote https://agni.example.com
```

`agni connections ls` also shows each secret's place and whether its last token request worked.
Several mounts can share a connection, and one in use can't be removed. Records live in
`connections/` under `--store`. A person can keep a connection of their own, which decides the
linked designs they may open, as
[Who can open a design linked from a private repo](../server-sign-in/#who-can-open-a-design-linked-from-a-private-repo)
says.

## Keeping review runs

With `--store`, the server keeps review runs in `reviews/`. Without it, the Review panel scores the
checklist with `CreateReview` and `validate_only`, and holds the run in the page, as the browser
engine does. Give the store its own volume, apart from the board folders:

```
docker run -p 8080:8080 \
  -v ~/boards:/workspace/boards \
  -v agni-data:/var/lib/agni/meta \
  ghcr.io/panyam/agni:latest \
  serve --addr :8080 --mount-root /workspace \
        --store file:///var/lib/agni/meta
```

- The server never saves a file beside your schematics, and a named volume survives `docker rm`.
- Each run is one file in the `agni review --results-out` format, readable and portable.
- A run records the checklist it scored, so a later edit never rewrites it.

Runs aren't scoped to a person. Every caller the server lets in sees every run: anyone on the
network without `--auth`, and anyone who signs in with it. That suits one team, and is no boundary
between teams. Nothing prunes the runs, so a CI job that
makes one per commit grows the volume until you delete them.

## Acknowledging findings

With `--store`, the Checks panel offers **acknowledge** beside each finding. Picture `bulk-cap` on a
rail whose load capacitor is fitted at assembly. You type "load cap fitted at assembly" and press
Enter or **ack**. The reason is optional, and without one it reads "no reason given".

- The finding moves to an Acknowledged section with the reason, your name on a server with sign-in,
  and the date.
- Failing counts leave it out. Its verdict is unchanged, so results and review runs keep it.
- **take back** removes it. Clicking it selects its subject, as a failing one does.

It holds on later revisions in the same series. It records what the check judged, such as the
capacitors and their values. When one changes, the finding fails again and says what changed, such
as "C38 value C_100n_0402 to C_220n_0402". When a later revision no longer raises the finding, it
moves to a "No longer raised" section. That section says "missing on this revision" when the
subject is gone.

On a server with sign-in, the form also asks who sees the acknowledgement.

- **everyone**, the default, groups the finding for anyone who can read the design.
- **only me** groups it for you alone. It reads "only you", and everyone else still sees it failing.
- Each group your sign-in carries, such as `oidc:group:hw`, groups it for that group. It reads
  "for oidc:group:hw".

A server with no sign-in, such as `agni open`, shows every acknowledgement to everyone and asks
nothing. Each acknowledgement is a record in `marks/`. A server with no `--store`, and the browser
engine, offer none.
[Marks and acknowledgements](../../architecture/design-marks/) has the design.
