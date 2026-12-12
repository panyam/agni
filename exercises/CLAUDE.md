# exercises/

Each mission has one exercise: a run of the product that walks the mission's steps and prints a step
table. They live here (agni issue 2284).

## Layout

- `exercises.mk` holds the rules. The top-level Makefile includes it, so each one runs from the repo
  root as `make exercise-<name>`, with the root's variables and prerequisites.
- `Makefile` runs them by their short names: `make -C exercises viewer-review` is
  `make exercise-viewer-review`. Any `VAR=value` passes through. `make -C exercises` lists them.
- A rule keeps the `exercise-` prefix inside `exercises.mk`, since the root already has targets such
  as `walk`, `formats` and `checks`.
- The shell and Python scripts an exercise runs sit here beside it, named without the prefix. Each
  finds the repo root as `$(dirname "$0")/..`, and recipes run from the root.
- A browser exercise's spec stays in `web/browser/`. `web/browser/CLAUDE.md` covers the walks, their
  `waitsOn` tickets and `hack/closed_tickets.sh`.

## Adding one

- Add the rule and its comment to `exercises.mk`: the mission, the ticket, what it runs and the
  variables it takes. A rule in the root Makefile fails `make exercises-check`, in the gate.
- Write under `$(EXERCISE_OUT)`, which is `/tmp/agni-exercise` by default, never into the repo.
- Its first version may fail. Each failing step is a ticket on the mission. A check that waits on
  one prints `WAIT #N` while GitHub reports #N open, and FAIL once it is closed (`series.sh`,
  `platform_chart.sh`). `series.sh` takes `EXERCISE_CLOSED=N,M`, so a check can be seen failing
  before its ticket lands.
- A mission about the server drives its API with curl as Connect JSON, as a customer would, and
  leaves the CLI's checks for later (`series.sh`, agni issue 2428).
- An exercise that needs a fake only a test can start, such as oidctest's issuer, is a Go test its rule runs with `-run`, as `rules` and `mcp-oauth` are. The gate runs it too.
- The mission issue's Exercise section names it by its short form, `make -C exercises <name>`.

## Traps

- `exercises.mk` is included where the exercises used to start in the root Makefile, before the dev
  server's `STORE` and the demo's `DEMO_OUT`. `make` keeps the first `?=`, so moving the include
  changes `STORE` for `design-store` and `DEMO_OUT` for `public-demo`.
- A Go-test exercise reads what it set up through the server's API, never the store's files.
  `make test-stores` runs it again on sqlite, postgres and Datastore, where no `designs/*.yaml`
  exists (agni 2292).
- A browser exercise in a fresh worktree needs `make web-install` first, since its `ui` prerequisite
  builds with the worktree's own `web/node_modules`.
- A `--diagnostics` line's `time` is the end of its interval, in whole seconds. Compare it with a
  start time rounded down to the second, or the line that closes that second is skipped (agni 2293).
