---
title: "Live reload on your machine"
description: "make dev runs agni's ingest and serve roles behind a dev ingress over a shared Postgres, and rebuilds and restarts them on each edit."
---

Suppose you change how the serve role answers a read, and want to see it in a browser. `make serve`
runs one process that does both roles, over a file store, and rebuilds the viewer and relinks on
every start. `make team-up` runs the real shape, but a reload takes minutes. `make dev` runs the
team's shape as plain processes on this machine and reloads in about fifteen seconds (agni issue
2729).

## What runs

| Address | Process | On a team install |
|---|---|---|
| `:8080` | `tools/devingress`, the page you open | the ingress |
| `127.0.0.1:8081` | `agni serve --role serve --ingest-url http://127.0.0.1:8082` | the serve pods |
| `127.0.0.1:8082` | `agni serve --role ingest` | the ingest pod |
| `localhost:5432` | goapplib devstack's shared Postgres, database `agni` | the Postgres pod |

The ingress sends each rpc in `server.WriteProcedures` and each path in `server.HookPaths` to
ingest, and everything else to serve. The chart's ingress routes by the same lists. Each answer
has the header `X-Agni-Dev-Route`, set to `ingest` or `serve`. A write sent to `:8081` directly reaches
ingest too, through `--ingest-url`.

Both roles keep uploads and answers in `.agni/dev`, as the chart's pods share one folder. They
mount the folders the browser tests mount, such as `jetson`, `tut` and `boards`, so a journey finds
its designs.

## Starting it

Once per machine, install devloop and the web packages, and fetch the samples:

```sh
go install github.com/panyam/devloop@latest
make web-install
make samples-oracle
```

Docker runs the shared Postgres. Then:

```sh
make dev
```

It builds `bin/dev/agni` and `agnids`, starts Postgres if it isn't running, creates the database
`agni` the first time, and runs devloop over `.devloop.yaml` until Ctrl-C. The database and
`.agni/dev` keep their data for the next run.

- `make dev-seed` pushes agni-samples' `team/team.seed` through the ingress, as `make team-seed`
  does. `ONE=boards/hackrf-one` pushes one folder.
- `make dev DEV_AUTH=1` asks every caller who they are. It adds the account `dev`, password `agni-dev`,
  and writes an admin token to `.agni/dev/token`. `dev-seed` signs in with it.
- `make dev-reset` empties the database and `.agni/dev`. Stop `make dev` first.
- `make dbs-psql` opens `psql` on the database.

## What reloads

- A Go edit rebuilds both binaries with the build id `make try` uses, then restarts ingest and
  serve. Serve starts once ingest answers `/readyz`.
- A viewer edit is rebuilt by esbuild in watch mode. Reload the page.
- A template edit restarts both roles.
- The wasm engine builds only on `make dev-wasm`, since it takes most of a minute. Run it after a Go
  edit when you use the wasm engine.

The roles watch `bin/dev/built`, a stamp the build writes last, and not the binary. Running a
binary changes its access time, and devloop counts that as a change (panyam/devloop#126).

## Playing a journey against it

```sh
make try JOURNEY=find-a-part AGNI_URL=http://localhost:8082
```

`AGNI_URL` plays against the running server and builds nothing. Ingest's address opens a design at
once. Through `:8080` the serve role answers as a team's serve pods do. A design ingest hasn't
prepared opens a prompt asking whether to prepare it, and a large board takes a minute.

## What it leaves out

`make team-up` remains the check before a release. `make dev` has no datasheet workbench under
`/datasheets/`, no TLS, one replica of each role, and folders where a team has buckets.
