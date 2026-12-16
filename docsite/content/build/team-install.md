---
title: "A team's install on your machine"
description: "Run agni the way a team's server runs it, on kind, seeded from agni-samples, and walk a change through it before tagging a release."
---

Suppose a change passes the gate and every exercise, and then misbehaves at a team's install.
`make serve` runs one process over a file store, so it never meets a team's replicas, ingest pod
and shared store. `make team-up` runs that shape on this machine and keeps it running, so you can
walk it like a customer (agni issue 2472).

{{ includeFile "figures/build-team-install-cluster.svg" }}

## Bring it up

```bash
make team-up        # the cluster, Postgres, the datasheet side and agni at this checkout
make team-seed      # the corpus, then projects, series and revisions from ../agni-samples
make team-ca        # prints the one command that makes your browser trust it
make team-help      # lists every team target
```

`team-up` and `team-status` print the command to trust the install's CA when this machine does not.
Run it once and restart the browser.

- Sign in once at `https://localhost:9443`. The workbench at `/datasheets/` takes the same session
  (agni issue 2528).
- alice and bob are local accounts, and `team-up` prints where their passwords are. The CLI signs
  in with `agni login --with local --user alice --password-stdin`.
- The cluster's context goes to `TEAM_DATA/kubeconfig`, so your shell's kubectl context never
  changes.
- The chart comes from `deploy/helm/agni` with `deploy/team/values.yaml`. The multi-replica and
  platform-chart exercises install the same values.

### Seeding

{{ includeFile "figures/build-team-install-seed.svg" }}

`team-seed` reads agni-samples' `team/team.seed`. Each line names a project, the folder of its
`project.yaml`, a series and one design folder. `make team-seed ONE=boards/hackrf-one` pushes one
folder.

- The Jetson baseboard at 1.1.0, 1.1.2 and 1.1.3 becomes DV0 `@1` to `@3`.
- The Jetson project's folder carries its datasheet params, its fan header profile and its bring-up
  query set to `rulesets/jetson`. The seeder attaches that rule set right after the project's first push, as
  a team sets a project up before later revisions arrive.
- `team/overlay/<design folder>/` adds files to that design's copy, and an overlay `design.yaml`
  is added to the copy's own. Glasgow revC3 gets a BOM this way.
- After the last push the seeder waits for every operation to finish and names any that failed. A seed should leave none.

## The datasheet side

```bash
make team-ds-down    # agni stops reading the corpus, then the datasheet side goes
make team-ds-up      # brings it back, as team-up does
make team-ds-reset   # down, delete the corpus, up
```

`team-up` installs the datasheet side as its own release, `agni-ds` in `agni-team-ds`. It goes in
first, because agni serve refuses to start over a corpus it can't reach.

- The corpus is records in agni's Postgres (agni issue 2537). The workbench loads an older
  install's `datasheets/` folder into Postgres once, at its first start.
- agni's pods read the corpus with `datasheets.url`. agni's `workbench_url` links the landing
  page's Datasheets card to the workbench.
- The chart's `datasheets.sameHost` serves the workbench under `/datasheets/` on agni's host, so
  agni's session cookie reaches it. With no session it sends the browser to agni's `/signin`. It
  checks agni's tokens in agni's Postgres.
- At `AGNI_VERSION=dev` the workbench runs this checkout's agnids and workbench page, with PDF
  extraction off. A release tag runs that release's agnids image.

On the seeded Jetson baseboard the SiC431 regulators read as regulators. The SiC437 on rev 1.1.3
has no spec, so a review names its datasheet. `make -C exercises corpus` shows a fact published in
the workbench reaching both serve pods and the class layer, with no restart and no repack.

`deploy/team/publish_specs.sh <spec>...` publishes specs to any server, given `DS_URL`, such as
`https://<host>/datasheets/api`, and an `AGNI_TOKEN` that may publish.

## Change it and look again

```bash
make team-reload    # build this checkout into the pods and restart them
make team-watch     # reload each time a Go, template or web source file changes
```

At `AGNI_VERSION=dev` the pods run a binary and web assets from `TEAM_DATA/node/dev`, and the image
gives only the symbol libraries. `team-reload` cross-compiles `cmd/agni`, builds the viewer, copies
both there and restarts every agni pod. It builds no image. `agni version` in a pod names the
build. `team-up` at dev does the same, and restarts the pods of an install already up.

## Keep it, reset it, or try a release

| target | what it does | what stays |
|---|---|---|
| `make team-down` | deletes both namespaces | the cluster, the store and the files |
| `make team-delete` | deletes the cluster | the store and the files |
| `make team-reset` | deletes the store, then runs `team-up` | the cluster, and every file, the corpus included |
| `make team-ds-reset` | deletes the corpus from Postgres and the folder it came from, then brings the datasheet side back | the cluster, the rest of the store, and the designs' files |
| `make team-status` | lists the pods and how to reach them | everything |

Postgres keeps its files in `TEAM_DATA/node`, which kind mounts at `/team`. The designs' files and
ingest's answers go in `TEAM_DATA/node/blobs`, and the chart's `sharedFiles` lets every pod share it.

- `TEAM_BLOBS=s3` uses a SeaweedFS bucket instead, as the team and corpus exercises do. A release
  whose chart predates `sharedFiles` uses the bucket too (agni issue 2546).
- `team-up` remembers whether the folder or the bucket filled the database, and refuses the other.
  `make team-reset` and `make team-seed` start over in the new one (agni issue 2549).
- `TEAM_DATA` sits outside the checkout on purpose. agni is public, and a real board you push turns
  that folder into customer data.

`make team-up AGNI_VERSION=v0.18.3` runs a release's image with the chart from that tag, through
`git archive`, so you can walk a tag before it goes to a team. `team-reload` refuses a release.

## The exercise

`make -C exercises team` runs every step above on its own cluster, `agni-team-exercise` on port
9444, with its data under `EXERCISE_OUT`. It never touches the install you keep, and deletes its
cluster at the end unless `EXERCISE_KEEP=1`.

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
