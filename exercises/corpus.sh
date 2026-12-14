#!/usr/bin/env bash
# The shared-corpus mission's exercise (agni issues 2505, 2504). It brings up a team's install on kind
# with deploy/team, and the datasheet side beside it as its own release: read pods and a workbench
# over one corpus. It seeds both from agni-samples, then publishes a datasheet fact through the
# workbench's API and follows it to every serve pod, with no restart and no design prepared again.
#
# It runs on a cluster of its own, agni-corpus-exercise on port 9445, with TEAM_DATA under
# EXERCISE_OUT, so it never touches the install `make team-up` keeps. At the end it deletes that
# cluster, unless EXERCISE_KEEP=1 leaves it up to look at.
#
# A check a mission ticket still has to make pass prints WAIT #N and doesn't fail the run. Once
# GitHub reports #N closed, the same check has to pass, and a failure prints FAIL. Without gh every
# wait stands. EXERCISE_CLOSED=2501,2481 treats those tickets as closed. The exercise exits non-zero
# on any FAIL. SAMPLES_DIR is the agni-samples checkout, ../agni-samples by default.
# The checks read variables inside single-quoted strings that check runs with eval.
# shellcheck disable=SC2016,SC2034
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
agni=${AGNI:-bin/agni}
case $agni in /*) ;; *) agni=$PWD/$agni ;; esac
out=${EXERCISE_OUT:-/tmp/agni-exercise}/corpus
samples=${SAMPLES_DIR:-$root/../agni-samples}

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)

export TEAM_CLUSTER=agni-corpus-exercise TEAM_PORT=9445 TEAM_HTTP_PORT=9082 TEAM_DATA=$out/data
export SAMPLES_DIR=$samples AGNI=$agni
url=https://localhost:$TEAM_PORT
# The workbench answers at its own host on the same ingress, under the team's CA.
dsurl=https://ds.localhost:$TEAM_PORT
export AGNI_CA_FILE=$TEAM_DATA/state/ca.pem
export KUBECONFIG=$TEAM_DATA/kubeconfig

want_closed=${EXERCISE_CLOSED:-}
closed=" ${want_closed//,/ } "
if [ -z "$want_closed" ]; then
  if command -v gh >/dev/null 2>&1; then
    for n in 2481 2501 2502 2503; do
      [ "$(gh issue view "$n" --repo panyam/agni --json state -q .state 2>/dev/null)" = CLOSED ] && closed+="$n "
    done
  else
    echo "no gh on the PATH, so every WAIT stands"
  fi
fi

fail=0
rows=()
step() { printf '\n== %s\n' "$*"; }
# check TICKETS DESCRIPTION CONDITION... runs CONDITION. It passes, or waits while any of TICKETS
# (space-separated, or "-" for none) is open, or fails.
check() {
  local tickets=$1 what=$2 n open=()
  shift 2
  if "$@" >>"$out/checks.log" 2>&1; then
    echo "PASS: $what"
    rows+=("PASS  $what")
    return 0
  fi
  if [ "$tickets" != - ]; then
    for n in $tickets; do [[ $closed == *" $n "* ]] || open+=("#$n"); done
  fi
  if [ ${#open[@]} -gt 0 ]; then
    echo "WAIT ${open[*]}: $what"
    rows+=("WAIT  $what (${open[*]})")
  else
    echo "FAIL: $what (see $out/checks.log)" >&2
    rows+=("FAIL  $what")
    fail=1
  fi
}
team() { make -C "$root" "team-$1" "${@:2}" >>"$out/team-$1.log" 2>&1; }
kube() { kubectl -n agni-team "$@"; }
kubeds() { kubectl -n agni-team-ds "$@"; }
running() { "$1" get pods -l "$2" --field-selector=status.phase=Running -o name 2>/dev/null | wc -l | tr -d ' '; }
token() { cat "$TEAM_DATA/state/admin.token"; }
as_admin() { AGNI_TOKEN=$(token) "$agni" "$@" --remote "$url"; }
# rpc BASE SERVICE/METHOD JSON posts one Connect call as the team's admin and prints the answer.
rpc() { curl -s -f --cacert "$AGNI_CA_FILE" -H "Authorization: Bearer $(token)" -H 'Content-Type: application/json' -d "$3" "$1/$2"; }
healthy() { curl -s -f -o /dev/null --cacert "$AGNI_CA_FILE" "$1/healthz"; }
revision() { as_admin series get DV0 2>/dev/null | awk -v at="@$1;" '$0 ~ at {print $1; exit}'; }
# board_keys DESIGN prints the design's board geometry key, its keys key, and how many of its board
# bodies carry the class regulator, on one line.
board_keys() {
  local snap cat keys
  snap=$(rpc "$url" agni.v1.webapi.SnapshotService/Ingest "{\"snapshot\":{\"design\":\"$1\"},\"readBoard\":true}" | jq -r .name) || return 1
  cat=$(rpc "$url" agni.v1.webapi.DesignViewService/GetBoardCatalog "{\"snapshot\":\"$snap\"}") || return 1
  keys=$(rpc "$url" agni.v1.webapi.DesignViewService/GetBoardKeys "{\"keysKey\":$(jq .keysKey <<<"$cat"),\"stack\":true}") || return 1
  printf '%s %s %s\n' "$(jq -r .geometryKey <<<"$cat")" "$(jq -r .keysKey <<<"$cat")" \
    "$(jq '[.stackKeys.bodies[]? | select(.partClass == "regulator")] | length' <<<"$keys")"
}
# classes_on POD DESIGN REF prints the classes a serve pod reads for one part of a design.
classes_on() {
  local port pid
  port=$((20000 + RANDOM % 20000))
  kube port-forward "$1" "$port:8080" >/dev/null 2>&1 &
  pid=$!
  sleep 2
  AGNI_TOKEN=$(token) "$agni" query "$2" "component.class(\"$3\", ?k) => ?k" --format csv --remote "http://127.0.0.1:$port" 2>/dev/null | tail -n +2 | cut -d, -f1
  kill "$pid" 2>/dev/null || true
}
serve_pods() { kube get pods -l app.kubernetes.io/component=server -o name --field-selector=status.phase=Running; }
restarts() { kube get pods -o jsonpath='{range .items[*]}{range .status.containerStatuses[*]}{.restartCount}{"\n"}{end}{end}' | awk '{s+=$1} END {print s+0}'; }
ops_of() { as_admin operations list 2>/dev/null | grep -c " $1 " || true; }
cleanup() {
  [ "${EXERCISE_KEEP:-0}" = 1 ] && { echo "left $TEAM_CLUSTER up at $url and $dsurl; make team-delete TEAM_CLUSTER=$TEAM_CLUSTER removes it"; return; }
  make -C "$root" team-delete >>"$out/team-delete.log" 2>&1 || true
}
trap cleanup EXIT

step "0. the fixtures"
check 2502 "agni-samples at $samples carries a team corpus in team/corpus" test -d "$samples/team/corpus"

step "1. bring up a team's install, and the datasheet side as its own release"
team up AGNI_VERSION=dev || true
check - "the ingress answers $url/healthz over the team's own CA" healthy "$url"
team ds-up AGNI_VERSION=dev || true
check "2481 2502" "two read pods and one workbench pod run in the datasheet release" \
  eval '[ "$(running kubeds app.kubernetes.io/component=params)" = 2 ] && [ "$(running kubeds app.kubernetes.io/component=datasheets)" = 1 ]'
check "2481 2502" "the agni release's serve and ingest pods read the corpus from the read service" \
  eval 'kube get configmap -o yaml | grep -q "params_url: http://"'
check 2502 "the workbench answers $dsurl over the team's CA" healthy "$dsurl"

step "2. seed it, the corpus first"
team seed || true
d3=$(revision 3 || true)
check 2502 "DV0 @3's six SiC431s read as regulators from the corpus" \
  eval '[ -n "$d3" ] && [ "$(as_admin query "$d3" "component.mpn(?u, ?m), str.glob(?m, \"SIC431*\"), component.class(?u, \"regulator\") => ?u" --format csv | tail -n +2 | wc -l | tr -d " ")" = 6 ]'

step "3. publish a fact in the workbench, and follow it to every serve pod"
# U7 is a TI TPS564247DRLR, a synchronous buck converter, which nothing classes a regulator before
# the corpus says so.
before=$(board_keys "$d3" || true)
restarts_before=$(restarts)
ops_before=$(ops_of "$d3")
check - "before the publish, U7 on DV0 @3 is not a regulator (the control)" \
  eval '[ -n "$d3" ] && ! as_admin query "$d3" "component.class(\"U7\", \"regulator\") => \"yes\"" --format csv | grep -q yes'
spec=$(cat <<'JSON'
{"mpn":"TPS564247DRLR","manufacturer":"Texas Instruments","deviceClass":"regulator",
 "docs":[{"id":"slusdz5","title":"TPS56424x 4.5-V to 17-V input, 4-A synchronous step-down converter","vendor":"Texas Instruments","locator":"SLUSDZ5"}]}
JSON
)
check "2481 2502" "the workbench saves a draft and publishes it" \
  eval 'rpc "$dsurl" agni.v1.dsapi.DatasheetService/SaveDraft "{\"draft\":{\"mpn\":\"TPS564247DRLR\",\"spec\":$spec}}" >/dev/null &&
        rpc "$dsurl" agni.v1.dsapi.DatasheetService/PublishDraft "{\"mpn\":\"TPS564247DRLR\"}" >/dev/null'
# A read pod reloads when the index's generation moves, and a serve pod asks the generation at most
# once a minute.
seen=0
for _ in $(seq 1 45); do
  seen=0
  for p in $(serve_pods); do grep -qx regulator <<<"$(classes_on "$p" "$d3" U7)" && seen=$((seen + 1)); done
  [ "$seen" -ge 2 ] && break
  sleep 4
done
check "2501 2481 2502" "both serve pods read U7 as a regulator within one corpus refresh" eval '[ "$seen" -ge 2 ]'
after=$(board_keys "$d3" || true)
check 2501 "the board's class layer shows one more regulator, and its geometry key is unchanged" \
  eval 'read -r g0 k0 n0 <<<"$before"; read -r g1 k1 n1 <<<"$after"; [ -n "$g0" ] && [ "$g0" = "$g1" ] && [ "$k0" != "$k1" ] && [ "$n1" = $((n0 + 1)) ]'
check 2501 "no design was prepared again" eval '[ "$(ops_of "$d3")" = "$ops_before" ]'
check 2501 "no pod restarted" eval '[ "$(restarts)" = "$restarts_before" ]'

step "4. one part number from two manufacturers, and approved alternates"
check 2503 "a 2N7002 with no maker named is judged against both makers' entries" \
  eval '[ -n "$d3" ] && [ "$(as_admin params 2N7002 --format json | jq -s length)" = 2 ]'

step "5. sign in to the workbench"
check 2502 "alice's token lists the workbench's drafts" \
  eval 'AGNI_TOKEN=$(cat "$TEAM_DATA/state/accounts/alice.token") curl -s -f --cacert "$AGNI_CA_FILE" -H "Authorization: Bearer $AGNI_TOKEN" -H "Content-Type: application/json" -d "{}" "$dsurl/agni.v1.dsapi.DatasheetService/ListDrafts" >/dev/null'

printf '\n%s pass, %s wait, %s fail. Logs: %s\n' \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^PASS' || true)" "$(printf '%s\n' "${rows[@]}" | grep -c '^WAIT' || true)" \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^FAIL' || true)" "$out"
exit "$fail"
