#!/usr/bin/env bash
# Runs the store tests once on each backend --store takes besides a folder: sqlite, postgres and
# Datastore (agni issue 1733). `make test` already runs them on a folder. It starts postgres and the
# Datastore emulator in Docker, pinned by digest (C37), unless AGNI_TEST_POSTGRES or
# DATASTORE_EMULATOR_HOST already names one, and removes only the containers it started. It also
# starts Azurite, the Blob Storage emulator, unless AZURITE_BLOB_URL names one, so the azblob://
# mount, uploads, Event Grid and publishing tests run (agni issue 1910).
#
#   hack/test_stores.sh                 # every backend
#   hack/test_stores.sh postgres        # one
set -euo pipefail

postgres_image=postgres:17-alpine@sha256:f9cf3e1f0066f0eb0c48707d864f0ac5941e9ff454a072077d97a4d278d07d73
emulator_image=gcr.io/google.com/cloudsdktool/google-cloud-cli:emulators@sha256:c138242bdb2a18afe7433fad5f30aba7b296c3f3ed3a3f587d9176ff38237ecf
azurite_image=mcr.microsoft.com/azure-storage/azurite@sha256:c26024d62bf4a5b88a40968afd217234c00e1fc9a4790dc6105d1ca7979f6eec
pkgs=(./internal/records/... ./internal/sqlschema/... ./internal/projects/... ./internal/authgate/... ./internal/storeurl/... ./cmd/agni/...)
# GO_TEST_PKGS, from ciaffected on a PR, narrows them to the affected ones (agni issue 2544). When it
# names none of them, every one runs.
if [ -n "${GO_TEST_PKGS:-}" ] && [ "$GO_TEST_PKGS" != ./... ]; then
  picked=()
  for p in $GO_TEST_PKGS; do
    for q in "${pkgs[@]}"; do
      case "$p/" in "${q%...}"*) picked+=("$p"); break ;; esac
    done
  done
  [ "${#picked[@]}" -eq 0 ] || pkgs=("${picked[@]}")
fi
backends=("${@:-sqlite postgres datastore}")
backends=(${backends[*]})
go=${GO:-go}

started=()
cleanup() { for c in "${started[@]:-}"; do [ -n "$c" ] && docker rm -f "$c" >/dev/null 2>&1 || true; done; }
trap cleanup EXIT

wants() { for b in "${backends[@]}"; do [ "$b" = "$1" ] && return 0; done; return 1; }

if wants postgres && [ -z "${AGNI_TEST_POSTGRES:-}" ]; then
  pg=agni-test-pg-$$
  docker run -d --rm --name "$pg" -e POSTGRES_USER=agni -e POSTGRES_PASSWORD=agni -e POSTGRES_DB=agni \
    -p 127.0.0.1::5432 "$postgres_image" >/dev/null
  started+=("$pg")
  # Over TCP: the image first runs a server for initdb on the unix socket alone, then stops it, so a
  # socket check can pass against that one and the tests then meet a server shutting down.
  for _ in $(seq 1 60); do docker exec "$pg" pg_isready -h 127.0.0.1 -U agni -d agni >/dev/null 2>&1 && break; sleep 1; done
  docker exec "$pg" pg_isready -h 127.0.0.1 -U agni -d agni >/dev/null || { docker logs "$pg" >&2; exit 1; }
  export AGNI_TEST_POSTGRES="postgres://agni@127.0.0.1:$(docker port "$pg" 5432 | head -1 | sed 's/.*://')/agni?sslmode=disable"
  export PGPASSWORD=agni
fi

if wants datastore && [ -z "${DATASTORE_EMULATOR_HOST:-}" ]; then
  ds=agni-test-ds-$$
  docker run -d --rm --name "$ds" -p 127.0.0.1::8081 "$emulator_image" \
    gcloud beta emulators datastore start --host-port=0.0.0.0:8081 --no-store-on-disk --consistency=1.0 --project=agni-test >/dev/null
  started+=("$ds")
  export DATASTORE_EMULATOR_HOST="127.0.0.1:$(docker port "$ds" 8081 | head -1 | sed 's/.*://')"
  for _ in $(seq 1 120); do curl -sf "http://$DATASTORE_EMULATOR_HOST/" >/dev/null && break; sleep 1; done
  curl -sf "http://$DATASTORE_EMULATOR_HOST/" >/dev/null || { docker logs "$ds" >&2; exit 1; }
  export DATASTORE_PROJECT_ID=agni-test
fi

if [ -z "${AZURITE_BLOB_URL:-}" ]; then
  az=agni-test-az-$$
  docker run -d --rm --name "$az" -p 127.0.0.1::10000 "$azurite_image" \
    azurite-blob --blobHost 0.0.0.0 --skipApiVersionCheck --loose >/dev/null
  started+=("$az")
  port=$(docker port "$az" 10000 | head -1 | sed 's/.*://')
  for _ in $(seq 1 60); do curl -s -o /dev/null "http://127.0.0.1:$port/" && break; sleep 1; done
  curl -s -o /dev/null "http://127.0.0.1:$port/" || { docker logs "$az" >&2; exit 1; }
  export AZURITE_BLOB_URL="http://127.0.0.1:$port/{account}"
fi

# Each backend runs the packages through go_test.sh, so cmd/agni is sharded as `make test` shards it
# (agni issue 2054). Every test gets a schema or namespace of its own (recordstest.scope), so the
# shards and the backends can share one database and one emulator. TEST_STORE_JOBS is how many
# backends run at once. It defaults to all of them on 12 cores or more, and one at a time below that,
# where the shards already fill the cores.
cores=$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 1)
jobs=${TEST_STORE_JOBS:-$([ "$cores" -ge 12 ] && echo "${#backends[@]}" || echo 1)}
here=$(cd "$(dirname "$0")" && pwd)
out=$(mktemp -d)
trap 'rm -rf "$out"; cleanup' EXIT

run() {
  local st=0
  AGNI_TEST_RECORDS=$1 GO_TEST_PKGS="${pkgs[*]}" GO="$go" "$here/go_test.sh" -count=1 || st=1
  # agnids reads the same store, from the datasheet module.
  (cd "$here/../datasheet" && AGNI_TEST_RECORDS=$1 "$go" test -count=1 ./cmd/agnids/...) || st=1
  return $st
}

fail=0
pids=()
for b in "${backends[@]}"; do
  if [ "${#pids[@]}" -ge "$jobs" ]; then
    wait "${pids[0]}" || fail=1
    pids=("${pids[@]:1}")
  fi
  run "$b" >"$out/$b" 2>&1 &
  pids+=($!)
done
for p in "${pids[@]}"; do wait "$p" || fail=1; done
for b in "${backends[@]}"; do
  echo "== store tests on $b"
  cat "$out/$b"
done
exit $fail
