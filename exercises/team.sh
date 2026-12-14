#!/usr/bin/env bash
# The team mission's exercise (agni issues 2472, 2466). It brings up a team's install on kind with
# deploy/team, seeds it from agni-samples, signs in and walks it with the CLI as a team's engineer
# would, takes it down and up again, reloads a new build into it, resets it and seeds it again one
# folder at a time, and brings up the latest release.
#
# It runs on a cluster of its own, agni-team-exercise on port 9444, with TEAM_DATA under
# EXERCISE_OUT, so it never touches the team install `make team-up` keeps on port 9443. At the end it
# deletes that cluster, unless EXERCISE_KEEP=1 leaves it up to look at.
#
# A check a mission ticket still has to make pass prints WAIT #N and doesn't fail the run. Once
# GitHub reports #N closed, the same check has to pass, and a failure prints FAIL. Without gh every
# wait stands. EXERCISE_CLOSED=2467,2468 treats those tickets as closed. The exercise exits non-zero
# on any FAIL.
#
# SAMPLES_DIR is the agni-samples checkout, ../agni-samples by default. EXERCISE_RELEASE names the
# release step 8 brings up, the latest by default, and EXERCISE_RELEASE=none skips it.
# The checks read d2, d3 and stamp inside single-quoted strings that check runs with eval.
# shellcheck disable=SC2016,SC2034
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
agni=${AGNI:-bin/agni}
case $agni in /*) ;; *) agni=$PWD/$agni ;; esac
out=${EXERCISE_OUT:-/tmp/agni-exercise}/team
samples=${SAMPLES_DIR:-$root/../agni-samples}

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)

# The exercise keeps the install's files in a SeaweedFS bucket, as a team's cluster keeps them in one,
# so the bucket path stays covered while a local install defaults to a folder (agni issue 2546).
export TEAM_CLUSTER=agni-team-exercise TEAM_PORT=9444 TEAM_HTTP_PORT=9081 TEAM_DATA=$out/data
export TEAM_BLOBS=s3
export SAMPLES_DIR=$samples AGNI=$agni
url=https://localhost:$TEAM_PORT
export AGNI_CA_FILE=$TEAM_DATA/state/ca.pem
export KUBECONFIG=$TEAM_DATA/kubeconfig

want_closed=${EXERCISE_CLOSED:-}
closed=" ${want_closed//,/ } "
if [ -z "$want_closed" ]; then
  if command -v gh >/dev/null 2>&1; then
    for n in 2467 2468 2469 2470 2471 2476; do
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
# team runs one deploy/team target, such as up or seed, logging to $out/team-<target>.log.
team() { make -C "$root" "team-$1" "${@:2}" >>"$out/team-$1.log" 2>&1; }
kube() { kubectl -n agni-team "$@"; }
running() { kube get pods -l "$1" --field-selector=status.phase=Running -o name 2>/dev/null | wc -l | tr -d ' '; }
as_admin() { AGNI_TOKEN=$(cat "$TEAM_DATA/state/admin.token") "$agni" "$@" --remote "$url"; }
# revision N prints the design that is DV0's revision N, from agni series get, and revision_of
# SERIES N another series' revision N.
revision_of() { as_admin series get "$1" 2>/dev/null | awk -v at="@$2;" '$0 ~ at {print $1; exit}'; }
revision() { revision_of DV0 "$1"; }
latest_is() { local l; l=$(as_admin series get DV0) && grep -q "@$1\$" <<<"${l%%$'\n'*}"; }
healthy() { curl -s -f -o /dev/null --cacert "$AGNI_CA_FILE" "$url/healthz"; }
# series_titles prints each series title the manifest names, once.
series_titles() { grep -v '^[[:space:]]*#' "$samples/team/team.seed" | awk -F'|' 'NF==4 {gsub(/^ +| +$/, "", $3); print $3}' | sort -u; }
every_series() {
  local t
  while read -r t; do as_admin series get "$t" >/dev/null || { echo "no series $t"; return 1; }; done < <(series_titles)
}
# all_run succeeds when the three agni pods, two serve and one ingest, each run build $1. A pod a
# rollout is replacing still reports Running while it stops, so a pod being deleted is left out.
all_run() {
  local p n=0
  for p in $(kube get pods -l app.kubernetes.io/name=agni --field-selector=status.phase=Running \
    -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.metadata.name}}{{"\n"}}{{end}}{{end}}'); do
    grep -q "$1" <<<"$(kube exec "$p" -- agni version)" || return 1
    n=$((n + 1))
  done
  [ "$n" = 3 ]
}
cleanup() {
  [ "${EXERCISE_KEEP:-0}" = 1 ] && { echo "left $TEAM_CLUSTER up at $url; make team-delete TEAM_CLUSTER=$TEAM_CLUSTER removes it"; return; }
  make -C "$root" team-delete >>"$out/team-delete.log" 2>&1 || true
}
trap cleanup EXIT

step "0. the fixtures"
check - "agni-samples at $samples names its team in team/team.seed" test -f "$samples/team/team.seed"

step "1. bring up a team's install at this checkout"
team up AGNI_VERSION=dev || true
check 2467 "the ingress answers $url/healthz over the team's own CA" healthy
check 2467 "two serve pods and one ingest pod run beside Postgres and the bucket" \
  eval '[ "$(running app.kubernetes.io/component=server)" = 2 ] && [ "$(running app.kubernetes.io/component=ingest)" = 1 ] && [ "$(running app=postgres)" = 1 ] && [ "$(running app=s3)" = 1 ]'

step "2. the data lives in host folders"
check 2468 "the kind node mounts TEAM_DATA's node folder" \
  eval 'm=$(docker inspect "$TEAM_CLUSTER-control-plane" --format "{{range .Mounts}}{{if eq .Destination \"/team\"}}{{.Source}}{{end}}{{end}}") && [ "${m#/host_mnt}" = "$(cd "$TEAM_DATA/node" && pwd -P)" ]'
check 2468 "Postgres keeps its files in TEAM_DATA" test -f "$TEAM_DATA/node/postgres/pgdata/PG_VERSION"

step "3. seed it from agni-samples"
team seed || true
check "2469 2471" "every series the manifest names is on the server" every_series
check "2469 2471" "DV0 holds three revisions" latest_is 3
check 2476 "DV0's revisions are @1, @2 and @3, with no gap a failed push left" \
  eval '[ -n "$(revision 1)" ] && [ -n "$(revision 2)" ] && [ -n "$(revision 3)" ]'
check 2476 "seeding leaves no failed operation" \
  eval '[ -n "$(as_admin operations list)" ] && failed=$(as_admin operations list --state failed) && [ -z "$failed" ]'

step "4. sign in as alice and walk it"
check 2467 "alice signs in with her local account" \
  eval 'HOME=$out/alice XDG_CONFIG_HOME=$out/alice/.config "$agni" login --remote "$url" --with local --user alice --password-stdin <"$TEAM_DATA/state/accounts/alice"'
check "2467 2471" "alice lists DV0" \
  eval 'grep -q "\"DV0\"" <<<"$(HOME=$out/alice XDG_CONFIG_HOME=$out/alice/.config "$agni" series list --remote "$url")"'
d2=$(revision 2 || true) d3=$(revision 3 || true)
check 2471 "DV0 @3 diffs against @2 on the server" \
  eval '[ -n "$d2" ] && [ -n "$d3" ] && as_admin diff "$d2" "$d3" --format json >"$out/diff.txt" && [ -s "$out/diff.txt" ]'
check 2471 "the Jetson project checks under rulesets/jetson" \
  eval 'grep -q "rulesets/jetson" <<<"$(as_admin projects get "Jetson AGX Thor baseboard")"'
check 2476 "a check of DV0 @3 by name runs on the server" eval '[ -n "$d3" ] && as_admin check "$d3" >"$out/check.txt"'
check 2469 "the Jetson project's fan profile checks DV0 @3's fan header" \
  eval '[ -n "$d3" ] && grep -q "considered by 2 rule(s)" <<<"$(as_admin check "$d3" --rule jetson-profiles/fan-signal-missing --rule jetson-profiles/fan-signal-dangling)"'
check 2469 "Glasgow revC3's BOM reconciles against its schematic on the server" \
  eval 'g=$(revision_of "Glasgow revC3" 1) && [ -n "$g" ] && grep -q "4 rule(s) run" <<<"$(as_admin check "$g" --rule bom-designator-twice --rule bom-line-not-on-board --rule bom-part-not-ordered --rule bom-quantity-mismatch)"'

step "5. take it down and bring it up again"
team down || true
check 2468 "down deletes the namespace and keeps the cluster" eval 'kubectl get nodes && ! kubectl get namespace agni-team'
team up AGNI_VERSION=dev || true
check 2468 "after down and up, DV0 still holds three revisions" latest_is 3

step "6. reload a new build into the running install"
stamp=reload-$(date +%s)
team reload AGNI_STAMP="$stamp" || true
check 2467 "every agni pod runs the reloaded build" \
  all_run "$stamp"
check 2467 "the reloaded install still answers" healthy

step "7. reset to a clean slate and seed one folder at a time"
# bucket_top lists the bucket's top-level folders, such as uploads/ and datasheets/.
bucket_top() { kube exec deploy/s3 -- sh -c 'echo "fs.ls /buckets/agni" | weed shell' 2>/dev/null | grep -Eo '(uploads|datasheets)' | sort -u | tr '\n' ' '; }
before=$(bucket_top)
check 2528 "before reset the bucket holds the designs' files and the corpus (the control)" eval '[ "$before" = "datasheets uploads " ]'
team reset || true
check 2467 "after reset the server answers and holds no series DV0" eval 'as_admin series list && ! as_admin series get DV0'
check 2528 "reset keeps every file in the bucket, the corpus included" eval '[ "$(bucket_top)" = "$before" ]'
team seed ONE=boards/jetson-agx-thor-baseboard || true
check 2471 "one folder makes DV0 @1" latest_is 1
team seed ONE=revisions/jetson-agx-thor-baseboard-1.1.2 || true
check 2471 "the next folder appends DV0 @2 after @1" \
  eval 'latest_is 2 && grep -q "@2; after $(revision 1);" <<<"$(as_admin series get DV0)"'

step "8. bring up the latest release"
release=${EXERCISE_RELEASE:-}
if [ -z "$release" ] && command -v gh >/dev/null 2>&1; then
  release=$(gh release view --repo panyam/agni --json tagName -q .tagName 2>/dev/null || true)
fi
if [ -n "$release" ] && [ "$release" != none ]; then
  team up AGNI_VERSION="$release" || true
  check 2467 "the install runs $release's image and chart" \
    eval 'healthy && grep -q "${release#v}" <<<"$(kube exec deploy/agni -- agni version)"'
else
  echo "skipped: no release named, and gh named none"
fi

step "result"
printf '%s\n' "${rows[@]}"
printf '\n%d pass, %d wait, %d fail. Logs: %s\n' \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^PASS' || true)" "$(printf '%s\n' "${rows[@]}" | grep -c '^WAIT' || true)" \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^FAIL' || true)" "$out"
exit $fail
