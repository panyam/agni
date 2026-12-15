---
title: "Keeping designs on a server"
description: "Keep designs, revisions and runs in a server's store, and link them to the repos and buckets they come from."
---

A server started with `--store` and `--uploads` keeps designs of its own: their revisions, their links to repos and buckets, review runs and acknowledgements. [Running the server](../running-the-server/) brings one up.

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
