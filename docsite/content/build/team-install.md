---
title: "A team's install on your machine"
description: "Run agni the way a team's server runs it, on kind, seeded from agni-samples, and walk a change through it before tagging a release."
---

Suppose a change passes the gate and every exercise, and then misbehaves at a team's install. Their
server runs two serve replicas and an ingest pod behind an ingress, over Postgres and an object
store, with sign-in. `make serve` runs one process over a file store, so it never meets the replica
routing, the ingest split or the shared store. `make team-up` runs the team's shape on this machine,
and keeps it running so you can walk it like a customer (agni issue 2472).

## Bring it up

```bash
make team-up        # the cluster, Postgres, the datasheet side and agni at this checkout
make team-seed      # the corpus, then projects, series and revisions from ../agni-samples
make team-ca        # prints the one command that makes your browser trust it
make team-help      # lists every team target
```

`team-up` and `team-status` end by saying whether this machine trusts the install's CA. When it
does not, they print the one command that makes it trust the CA. Run it once, and restart the browser.
On a Mac they read the keychain, and elsewhere they always print the command.

Sign in once at `https://localhost:9443`, and the datasheet workbench opens at
`https://localhost:9443/datasheets/` with the same session. A deployed install has both behind one
sign-in, such as Entra, and the local one does the same with its local accounts (agni issue 2528).

`team-up` makes a kind cluster called `agni-team`, with its ingress on port 9443, beside the
`agni` cluster the exercises use on 443. Its context goes to `TEAM_DATA/kubeconfig`, so it never
changes the context your shell's kubectl points at. It installs agni's chart from
`deploy/helm/agni` with `deploy/team/values.yaml`, the values the multi-replica and platform-chart
exercises install too. It prints the URL, `https://localhost:9443`, and where alice's and bob's
passwords are. They are local accounts, and the CLI signs in with
`agni login --with local --user alice --password-stdin`.

`team-seed` reads agni-samples' `team/team.seed`. Each line names a project, the folder of its
`project.yaml`, a series and one design folder. The seeder pushes a copy of each folder, so nothing
in agni-samples changes. The Jetson baseboard at 1.1.0, 1.1.2 and 1.1.3 becomes DV0 `@1` to `@3`,
and the Jetson project checks under `rulesets/jetson`. `make team-seed ONE=boards/hackrf-one`
pushes one folder.

A project's folder goes with its `project.yaml`, so the Jetson project's datasheet params, its fan
header profile and its bring-up query set reach the server in `rulesets/jetson`. The seeder attaches
that rule set right after the project's first push, as a team sets a project up before its later
revisions arrive. Files in agni-samples' `team/overlay/<design folder>/` go into that design's copy,
and an overlay `design.yaml` is added to the copy's own. That is how Glasgow revC3 gets a BOM to
reconcile against its schematic. Once seeding has pushed every folder, it waits until no operation
is queued or running, and then names any that failed. A seed should leave none.

## The datasheet side

```bash
make team-ds-down    # agni stops reading the corpus, then the datasheet side goes
make team-ds-up      # brings it back, as team-up does
make team-ds-reset   # down, delete the corpus, up
```

`team-up` installs the chart's datasheet piece as a release of its own, `agni-ds` in
`agni-team-ds`, as a company would run one datasheet service for several teams' installs. It goes in
before agni, since agni serve refuses to start over a corpus it can't reach. Two read pods of
`agnids params serve` and the workbench share a corpus in agni's Postgres, as records beside the
install's accounts and tokens (agni issue 2537). An install that kept its corpus in the
`datasheets/` folder, before that, has the workbench load the folder into Postgres once, at its
first start.
Then agni's pods read the read pods' corpus with `datasheets.url`, and agni's `workbench_url` links
the landing page's Datasheets card to the workbench.

The workbench answers under `/datasheets/` on agni's host, with agni's certificate, through the
chart's `datasheets.sameHost`. agni's session cookie reaches it there. With no session, it sends the
browser to `/signin`, which is agni's sign-in, and agni sends it back. It checks the same tokens agni
does, since it reads agni's Postgres. At `AGNI_VERSION=dev` the workbench runs this checkout's agnids
in the agni image, with PDF extraction off, and reads this checkout's workbench page. A release tag
runs that release's agnids image.

`team-seed` publishes each spec in agni-samples' `team/corpus` through the workbench's API, as a draft
and then a publication, before it pushes a board. Then it writes the folder's `index.yaml` as the
corpus's listing. The Jetson baseboard's SiC431 regulators read as regulators from that corpus. Its
SiC437, on rev 1.1.3, has no spec, so a review names Vishay's SiC437 datasheet as the one to read. `make -C exercises corpus` walks the rest: a fact published in the
workbench reaches both serve pods, and the board's class layer, with no restart and no board packed
again.

`deploy/team/publish_specs.sh <spec>...` publishes spec files the same way to any server, given
`DS_URL`, such as `https://<host>/datasheets/api`, and an `AGNI_TOKEN` that may publish.

## Change it and look again

At `AGNI_VERSION=dev`, the default, the pods run a binary and web assets from `TEAM_DATA/node/dev`
in place of the image's. The image still gives the symbol libraries.

```bash
make team-reload    # build this checkout into the pods and restart them
make team-watch     # reload each time a Go, template or web source file changes
```

`team-reload` cross-compiles `cmd/agni` for the node, builds the viewer, copies both into that
folder and restarts every agni pod. It builds no image, so it takes as long as `go build` and
`pnpm build`. `agni version` in a pod names the build. `team-up` at dev builds the same way, and on an install already up it
restarts the pods too, since each pod mounts the binary as a file and a build replaces it.

## Keep it, reset it, or try a release

| target | what it does | what stays |
|---|---|---|
| `make team-down` | deletes both namespaces | the cluster, the store and the files |
| `make team-delete` | deletes the cluster | the store and the files |
| `make team-reset` | deletes the store, then runs `team-up` | the cluster, and every file, the corpus included |
| `make team-ds-reset` | deletes the corpus from Postgres and the folder it came from, then brings the datasheet side back | the cluster, the rest of the store, and the designs' files |
| `make team-status` | lists the pods and how to reach them | everything |

Postgres keeps its files in `TEAM_DATA/node`, which defaults to `~/.cache/agni/team`. kind mounts
that folder at `/team` on its node. The designs' files and the answers ingest prepares go in
`TEAM_DATA/node/blobs`, which every agni and datasheet pod mounts at
`/team/blobs`. The chart's `sharedFiles` lets the pods share that folder, as they would share a
bucket. `TEAM_BLOBS=s3` keeps those files in a SeaweedFS bucket in place of the folder, as the team
and corpus exercises do. A release whose chart predates `sharedFiles` uses the bucket too (agni
issue 2546). `team-up` remembers which of the two filled the database, and refuses to come up in the other,
since the designs' files would be missing. `make team-reset` and `make team-seed` start over in the new
one (agni issue 2549). The folder sits outside the
checkout on purpose. agni is public, and a real board you push to try something turns that folder
into customer data.

`make team-up AGNI_VERSION=v0.18.3` runs a release. It pulls that release's image and takes the
chart from that tag with `git archive`, so you can walk a tag before it goes to a team.
`team-reload` refuses a release, since it builds this checkout.

## The exercise

`make -C exercises team` runs every step above on a cluster of its own, `agni-team-exercise` on
port 9444, with its data under `EXERCISE_OUT`. It never touches the install you keep. It deletes
its cluster at the end unless `EXERCISE_KEEP=1`.

## Variables

| variable | default | |
|---|---|---|
| `AGNI_VERSION` | `dev` | this checkout, or a release tag |
| `TEAM_DATA` | `~/.cache/agni/team` | the store, the files, the CA, the accounts and the kubeconfig |
| `TEAM_PORT` | `9443` | the ingress's HTTPS port, and `TEAM_HTTP_PORT` its HTTP port, 9080 |
| `TEAM_CLUSTER` | `agni-team` | the kind cluster's name |
| `TEAM_BLOBS` | `folder` | where the files go: `folder` for `TEAM_DATA/node/blobs`, or `s3` for a SeaweedFS bucket |
| `SAMPLES_DIR` | `../agni-samples` | the agni-samples checkout `team-seed` reads |

kind mounts `TEAM_DATA/node` only when it makes the cluster. A new `TEAM_DATA` therefore needs a
new cluster, and `team-up` refuses a running cluster that lacks the mount and says so.
