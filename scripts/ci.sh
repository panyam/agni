#!/usr/bin/env bash
# All of CI, in one place, so GitHub's runs and local runs run the same commands
# (panyam/ci-actions local-ci). Each job in .github/workflows/ci.yml sets up tools and runs one
# `make ci-<group>`. `make ci` runs every group but windows, one after another.
#
#   scripts/ci.sh scan           the workflows check and make testall-scan (job scan)
#   scripts/ci.sh go             make testall-go (job testall-go)
#   scripts/ci.sh web-docs       make testall-web and make testall-docs (job testall-web-docs)
#   scripts/ci.sh dist           make testall-dist (job testall-dist)
#   scripts/ci.sh stores         make testall-stores, on containers of its own, one backend when
#                                BACKENDS is set (Docker; job testall-stores)
#   scripts/ci.sh browser-test   make browser-test, one shard when SHARD=i/n is set (job browser-test)
#   scripts/ci.sh clients        the TS, Rust, C++ and Java clients, and the enterprise and series exercises (job clients)
#   scripts/ci.sh windows        the Go tests and an agni.exe smoke test, on Windows (windows.yml)
#   scripts/ci.sh all            every group but windows
#
# Each step prints `ci: <step> start`, then `ci: <step> pass|FAIL, <details>`, with its output in
# $log_dir/<step>.log. A failed step doesn't stop the others; the script exits 1 at the end. The
# run ends with one `local-ci-summary:` line, also written to $GITHUB_STEP_SUMMARY on GitHub.
set -uo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
# A run from a git hook inherits GIT_DIR, which would point git in the targets at the wrong repo.
# shellcheck disable=SC2046
unset $(git rev-parse --local-env-vars)

groups_all=(scan go web-docs dist stores browser-test clients)
group=${1:-all}
case " all windows ${groups_all[*]} " in *" $group "*) ;; *) echo "usage: $0 [all|windows|${groups_all[*]// /|}]" >&2; exit 2 ;; esac

log_dir=${LOCAL_CI_ARTIFACTS:-$(mktemp -d)}
mkdir -p "$log_dir"
failed=0 steps=0 failed_steps=()

# step <name> <command...>: runs it with its output in $log_dir/<name>.log, and prints one line.
step() {
  local name=$1 start=$SECONDS
  shift
  steps=$((steps + 1))
  echo "ci: $name start"
  if "$@" >"$log_dir/$name.log" 2>&1; then
    echo "ci: $name pass, $((SECONDS - start))s"
  else
    echo "ci: $name FAIL, $((SECONDS - start))s. Log: $log_dir/$name.log" >&2
    { grep -E '^(FAIL|--- FAIL|panic:)' "$log_dir/$name.log" || tail -20 "$log_dir/$name.log"; } | head -20 | sed 's/^/  /' >&2
    # On GitHub the log folder goes away with the runner, so the whole log goes in the job output.
    [ -z "${GITHUB_ACTIONS:-}" ] || cat "$log_dir/$name.log" >&2
    failed=1
    failed_steps+=("$name")
  fi
}

free_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'; }
cores() { getconf _NPROCESSORS_ONLN 2>/dev/null || echo 2; }

# The pnpm workspace's one install. On GitHub the setup action has run it already.
# A merge-queue batch (mq/batch-<sha>) reruns every Go test rather than reusing cached results. go
# test checks only the files inside the module, so a result can outlive a change to the samples in
# ~/.cache/agni or a Docker image. The batch tests the exact commit main moves to, so it runs them
# all, and a PR keeps the cached ones (agni issue 2544). Other go commands ignore -count.
case "${GITHUB_REF:-}" in refs/heads/mq/*) export GOFLAGS="${GOFLAGS:+$GOFLAGS }-count=1" ;; esac

# On CI, deps also gives every tracked file an mtime from its content, so go test can reuse the
# results the job's Go cache holds (agni issue 2544). A laptop keeps its real mtimes.
deps() {
  step deps pnpm install --frozen-lockfile
  [ -z "${GITHUB_ACTIONS:-}" ] || step stable-mtimes python3 -I hack/stable_mtimes.py .
}
# hack/go_test.sh stamps again after the builds make runs before the tests.
[ -z "${GITHUB_ACTIONS:-}" ] || export STABLE_MTIMES=1

# --- stores ---------------------------------------------------------------------------------------

# hack/test_stores.sh starts postgres, the Datastore emulator and Azurite in containers of its own,
# on ports Docker picks, and removes them when it exits.
need_docker() {
  if ! docker info >/dev/null 2>&1; then
    echo "The stores group needs Docker, and Docker isn't running. Start Docker Desktop (or the docker daemon) and run make ci-stores again."
    return 1
  fi
}

group_stores() {
  step docker need_docker || return 0
  deps
  step testall-stores make testall-stores ${BACKENDS:+BACKENDS="$BACKENDS"}
}

# --- clients --------------------------------------------------------------------------------------

clients_bin=
build_agni() {
  clients_bin=$(mktemp -d)
  go build -o "$clients_bin/agni" ./cmd/agni
}

cpp_client() {
  cmake -S clients/cpp -B clients/cpp/build -DAGNI_BINARY="$clients_bin/agni" &&
    cmake --build clients/cpp/build -j "$(cores)" &&
    ctest --test-dir clients/cpp/build --output-on-failure
}

# The enterprise exercise serves on a free port. A step that waits on an open ticket doesn't fail it.
exercise_enterprise() {
  EXERCISE_ALLOW_WAITS=1 EXERCISE_OUT="${EXERCISE_OUT:-$log_dir/exercise}" EXERCISE_PORT="$(free_port)" \
    make exercise-enterprise
}

# The series exercise drives the API with curl, on the file store and on sqlite, each on a free port.
# A check that waits on an open ticket doesn't fail it, and a check whose ticket is closed does.
exercise_series() {
  local out=${EXERCISE_OUT:-$log_dir/exercise}
  EXERCISE_OUT="$out" EXERCISE_PORT="$(free_port)" make exercise-series &&
    EXERCISE_OUT="$out" EXERCISE_PORT="$(free_port)" make exercise-series STORE=sqlite
}

group_clients() {
  deps
  step cpp-deps hack/setup_cpp_deps.sh
  step build-agni build_agni
  step ts-client-test make ts-client-test
  step rust-fmt bash -c 'cd clients/rust && cargo fmt --all --check'
  step rust-clippy bash -c 'cd clients/rust && cargo clippy --workspace --all-targets --locked -- -D warnings'
  step rust-test env AGNI_BIN="$clients_bin/agni" bash -c 'cd clients/rust && cargo test --workspace --locked'
  step cpp-client cpp_client
  step java-client env AGNI_BIN="$clients_bin/agni" bash -c 'cd clients/java && ./gradlew build'
  step exercise-enterprise exercise_enterprise
  step exercise-series exercise_series
  [ -z "$clients_bin" ] || rm -rf "$clients_bin"
}

# --- windows --------------------------------------------------------------------------------------

# It lists every skipped test with its reason, so a test that quietly stops running on Windows
# shows in the log. go test's whole output goes to $log_dir/windows/go-test.log.
windows_go_test() {
  local root=$PWD
  mkdir -p "$log_dir/windows" && cd "$log_dir/windows" || return 1
  (cd "$root" && go test -v ./...) > go-test.log 2>&1 || true
  { echo "Skipped on Windows:"; grep -E -B2 "^\s*--- SKIP" go-test.log || echo "  none"; } | tee skipped.log
  grep -E "^(--- FAIL|FAIL|panic)" go-test.log > failures.log || true
  # A failure's messages come just before its --- FAIL line.
  grep -E -B30 "^\s*--- FAIL" go-test.log || true
  cat failures.log; test ! -s failures.log
  local rc=$?
  cd "$root"
  return $rc
}

# agni.exe in a browser, opening the tutorial project through a drive-letter path.
windows_smoke() {
  local bin
  bin=$(mktemp -d)
  go build -tags embedweb -o "$bin/agni.exe" ./cmd/agni || return 1
  (cd web && pnpm exec playwright-core install chromium) || return 1
  (cd web && node browser/smoke.mjs "$(cygpath -w "$bin/agni.exe")" "$(cygpath -w "$PWD/../examples/tutorial-project")" boards/gateway)
}

# GitHub's Windows runner has no unzip, which hack/fetch_remote.sh extracts with, so an unzip that
# calls Python's zipfile goes on the PATH (agni issue 2585).
unzip_on_path() {
  command -v unzip >/dev/null 2>&1 && return 0
  local bin
  bin=$(mktemp -d)
  cp hack/unzip_shim.sh "$bin/unzip"
  export PATH="$bin:$PATH"
}

group_windows() {
  deps
  unzip_on_path
  # remote-boards is left out: its 235 downloads from the publishers' repos ran past the job's hour,
  # so the tests that read it skip here and say so (internal/sampletest, agni issue 2585). The other
  # sets take seconds. They stay in one call, since fetch_samples checks what the call extracted as a
  # whole, and the Allegro or Altium set alone holds no schematic.
  step fetch-samples ./hack/fetch_samples.sh tutorial-board oracle-corpus odb-altium allegro cadence-exports altium
  step viewer-bundle bash -c 'cd web && pnpm build'
  step windows-go-test windows_go_test
  cat "$log_dir/windows/skipped.log" 2>/dev/null
  step smoke windows_smoke
}

run_group() {
  case "$1" in
    scan)
      step check-workflows scripts/local-ci check-workflows
      step testall-scan make testall-scan
      ;;
    go)
      deps
      step testall-go make testall-go
      ;;
    web-docs)
      deps
      step testall-web make testall-web
      step testall-docs make testall-docs
      ;;
    dist)
      deps
      step testall-dist make testall-dist
      ;;
    stores) group_stores ;;
    browser-test)
      deps
      step browser-test make browser-test ${SHARD:+SHARD=$SHARD}
      ;;
    clients) group_clients ;;
    windows) group_windows ;;
  esac
}

echo "ci: $group (logs in $log_dir)"
if [ "$group" = all ]; then
  for g in "${groups_all[@]}"; do run_group "$g"; done
else
  run_group "$group"
fi

# make ci leaves the tracked files as it found them.
dirty=$(git status --porcelain)
if [ -n "$dirty" ]; then
  echo "ci: the run left the tree dirty:" >&2
  echo "$dirty" | sed 's/^/  /' >&2
  failed=1
  failed_steps+=("clean-tree")
fi

go_pkgs=$(cat "$log_dir"/*.log 2>/dev/null | grep -cE '^ok[[:space:]]' || true)
line="local-ci-summary: $group: $steps steps, $go_pkgs Go packages passed"
[ "$failed" = 0 ] || line="$line, FAILED: ${failed_steps[*]}"
echo "$line"
[ -z "${GITHUB_STEP_SUMMARY:-}" ] || echo "$line" >>"$GITHUB_STEP_SUMMARY"
exit "$failed"
