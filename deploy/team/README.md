# deploy/team

A team's install on this machine, on kind: two serve replicas and an ingest pod behind an ingress,
over Postgres and a SeaweedFS bucket, with local accounts (agni issue 2472).

```bash
make team-up && make team-seed     # from the repo root
make team-reload                   # this checkout's build into the running pods
make team-reset                    # a server that holds nothing
```

The guide is `docsite/content/build/team-install.md`.

- `team.sh` runs every target, and its header lists them. The `Makefile` here and the root's
  `team-%` rule call it.
- `seed.sh` pushes agni-samples' `team/team.seed`.
- `values.yaml` holds the chart values every install over `hack/lib/kindstack.sh` shares, this one
  and the multi-replica and platform-chart exercises.
- `make -C exercises team` is the mission's exercise.

Nothing here writes into the checkout. The store, the bucket, the CA and the accounts live in
`TEAM_DATA`, `~/.cache/agni/team` by default.
