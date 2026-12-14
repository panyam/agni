# deploy/team

A team's install on this machine, on kind: two serve replicas and an ingest pod behind an ingress,
over Postgres and a folder of files every pod mounts, with local accounts (agni issues 2472, 2546). The datasheet side runs
beside it as a release of its own, and its workbench answers under `/datasheets/` on agni's host, so
one sign-in covers both (agni issue 2528).

```bash
make team-up && make team-seed     # from the repo root
make team-reload                   # this checkout's build into the running pods
make team-reset                    # a database that holds nothing; the files and corpus stay
make team-ds-reset                 # deletes the corpus
```

The guide is `docsite/content/build/team-install.md`.

- `team.sh` runs every target, and its header lists them. The `Makefile` here and the root's
  `team-%` rule call it.
- `seed.sh` publishes agni-samples' `team/corpus` through the workbench when the datasheet side is
  up, specs first and then its `index.yaml` listing, then pushes `team/team.seed`.
- `values.yaml` holds the chart values every install over `hack/lib/kindstack.sh` shares, this one
  and the multi-replica and platform-chart exercises.
- `make -C exercises team` walks the install, and `make -C exercises corpus` the datasheet side.

Nothing here writes into the checkout. The store, the files, the CA and the accounts live in
`TEAM_DATA`, `~/.cache/agni/team` by default.
