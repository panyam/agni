#!/usr/bin/env bash
# make dev with DEV_AUTH=1 (agni issue 2729): the local account dev, password agni-dev, and an admin token
# in DEV_DATA/token, as team-up makes its accounts and token. A second run keeps both.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
: "${DEV_STORE:?make dev sets DEV_STORE}"
data=${DEV_DATA:-.agni/dev}
mkdir -p "$data"
if ! out=$(printf 'agni-dev\n' | bin/dev/agni users add dev --store "$DEV_STORE" --password-stdin 2>&1); then
  case $out in *exist*) ;; *) echo "auth: $out" >&2; exit 1 ;; esac
fi
if [ ! -s "$data/token" ]; then
  bin/dev/agni token create dev --store "$DEV_STORE" >"$data/token"
  chmod 600 "$data/token"
fi
echo "auth: sign in as dev / agni-dev; the admin token is in $data/token"
