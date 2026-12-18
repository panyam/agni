#!/usr/bin/env bash
# make dev's ingest and serve rules (agni issue 2729): runs bin/dev/agni serve as one role, the way the
# chart runs its ingest and serve pods, over the store and folders make dev names.
#
#   hack/dev/role.sh ingest    --role ingest on DEV_INGEST_ADDR (127.0.0.1:8082)
#   hack/dev/role.sh serve     --role serve on DEV_SERVE_ADDR (127.0.0.1:8081), once ingest is ready,
#                              passing writes on to ingest with --ingest-url
#
# make dev sets DEV_STORE (a postgres:// URL with no password) and PGPASSWORD. DEV_DATA holds the
# uploads and answers both roles share (.agni/dev). DEV_AUTH=1 asks every caller who they are.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
role=${1:?usage: hack/dev/role.sh ingest|serve}
: "${DEV_STORE:?make dev sets DEV_STORE}"
data=${DEV_DATA:-.agni/dev}
ingest_addr=${DEV_INGEST_ADDR:-127.0.0.1:8082}
serve_addr=${DEV_SERVE_ADDR:-127.0.0.1:8081}
mkdir -p "$data/files" "$data/answers"
abs=$(cd "$data" && pwd)

# The mounts the browser tests' server names (web/browser/serve.ts), so make try's journeys find
# their designs here. tools/samples comes from make samples-oracle, and a mount whose folder is
# missing is left out with a note.
mounts=()
for m in kicad=readers/kicad/testdata render=core/render/testdata edif=readers/edif/testdata \
  conformance=cmd/agni/testdata/conformance tut=examples/tutorial-project jetson=examples/jetson-project \
  probe=examples/cross-probe-project common=examples/common/boards boards=tools/samples/boards \
  cadence=tools/samples/cadence allegro=tools/samples/allegro altium=tools/samples/altium; do
  if [ -d "${m#*=}" ]; then mounts+=(--mount "$m"); else echo "$role: no ${m#*=}, so no mount ${m%%=*} (make samples-oracle fetches it)"; fi
done

args=(serve --role "$role" --store "$DEV_STORE" --uploads "file://$abs/files" --answers-store "file://$abs/answers"
  --web-dir web --model-path tools/samples/remote/kicad-models
  --model-var ANT3DMDL=tools/samples/remote/antmicro-models/hardware-components "${mounts[@]}")
[ "${DEV_AUTH:-}" = 1 ] && args+=(--auth tokens --local-accounts)

case $role in
  ingest) args+=(--addr "$ingest_addr") ;;
  serve)
    args+=(--addr "$serve_addr" --ingest-url "http://$ingest_addr")
    # serve answers from the parts ingest prepares, so it starts once ingest answers.
    i=0
    until curl -fsS -o /dev/null "http://$ingest_addr/readyz" 2>/dev/null; do
      i=$((i + 1))
      [ "$i" -le 120 ] || { echo "serve: ingest at $ingest_addr isn't ready after 120s" >&2; exit 1; }
      sleep 1
    done
    ;;
  *) echo "usage: hack/dev/role.sh ingest|serve" >&2; exit 2 ;;
esac
# agni finds agnids beside itself for a project's datasheets: [file://./params].
exec bin/dev/agni "${args[@]}"
