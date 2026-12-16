#!/usr/bin/env bash
# The shared-corpus mission's exercise (agni issues 2505, 2504). It brings up a team's install on kind
# with deploy/team, and the datasheet side beside it as its own release: read pods and a workbench
# over one corpus. It seeds both from agni-samples, then publishes a datasheet fact through the
# workbench's API and follows it to every serve pod, with no restart, and with only the board's class
# layer made again.
#
# It runs on a cluster of its own, agni-corpus-exercise on port 9445, with TEAM_DATA under
# EXERCISE_OUT, so it never touches the install `make team-up` keeps. At the end it deletes that
# cluster, unless EXERCISE_KEEP=1 leaves it up to look at. A second session runs it beside the first
# with EXERCISE_CLUSTER, EXERCISE_PORT, EXERCISE_HTTP_PORT and EXERCISE_OUT of its own. A run whose
# cluster already exists stops before it touches anything, since the cluster is another run's
# (agni issue 2515).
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
export TEAM_CLUSTER=${EXERCISE_CLUSTER:-agni-corpus-exercise}
export TEAM_PORT=${EXERCISE_PORT:-9445} TEAM_HTTP_PORT=${EXERCISE_HTTP_PORT:-9082}

if grep -qx "$TEAM_CLUSTER" <<<"$(kind get clusters 2>/dev/null || true)"; then
  echo "error: kind cluster $TEAM_CLUSTER is up, probably another run's, so this run stops before touching it or $out." >&2
  echo "Run beside it with EXERCISE_CLUSTER, EXERCISE_PORT, EXERCISE_HTTP_PORT and EXERCISE_OUT of your own," >&2
  echo "or remove it with: make team-delete TEAM_CLUSTER=$TEAM_CLUSTER" >&2
  exit 2
fi

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)

# The exercise keeps the install's files in a SeaweedFS bucket, as a team's cluster keeps them in one,
# so the bucket path stays covered while a local install defaults to a folder (agni issue 2546).
export TEAM_DATA=$out/data
export TEAM_BLOBS=s3
export SAMPLES_DIR=$samples AGNI=$agni
url=https://localhost:$TEAM_PORT
# The workbench answers under /datasheets/ on agni's own host, so one sign-in covers both (agni
# issue 2528). Its Connect services answer under dsapi.
dsurl=$url/datasheets
dsapi=$dsurl/api
export AGNI_CA_FILE=$TEAM_DATA/state/ca.pem
export KUBECONFIG=$TEAM_DATA/kubeconfig

want_closed=${EXERCISE_CLOSED:-}
closed=" ${want_closed//,/ } "
if [ -z "$want_closed" ]; then
  if command -v gh >/dev/null 2>&1; then
    # Every ticket a check line names, read from this script, so a new check's ticket is asked too.
    for n in $(sed -nE 's/^check "?([0-9][0-9 ]*)"? .*/\1/p' "$0" | tr ' ' '\n' | sort -u); do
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
  printf '\n== %s\n' "$what" >>"$out/checks.log"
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
# bodies carry the class tvs, on one line.
board_keys() {
  local snap cat keys
  snap=$(rpc "$url" agni.v1.webapi.SnapshotService/Ingest "{\"snapshot\":{\"design\":\"$1\"},\"readBoard\":true}" | jq -r .name) || return 1
  cat=$(rpc "$url" agni.v1.webapi.DesignViewService/GetBoardCatalog "{\"snapshot\":\"$snap\"}") || return 1
  keys=$(rpc "$url" agni.v1.webapi.DesignViewService/GetBoardKeys "{\"keysKey\":$(jq .keysKey <<<"$cat"),\"stack\":true}") || return 1
  printf '%s %s %s\n' "$(jq -r .geometryKey <<<"$cat")" "$(jq -r .keysKey <<<"$cat")" \
    "$(jq '[.stackKeys.bodies[]? | select(.partClass == "tvs")] | length' <<<"$keys")"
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
# catalogs DESIGN prints the hash of the design's board catalog, and the corpus half of its class
# layer's inputs, from its parts manifest.
catalogs() {
  rpc "$url" agni.v1.webapi.DesignService/GetPartsManifest "{\"name\":\"$1/partsManifest\"}" |
    jq -r '[(.entries[] | select(.producer == "board") | .catalog.hash), (.entries[] | select(.producer == "boardclasses") | .inputs | split("+")[1])] | join(" ")'
}
# published MPN SPEC saves SPEC as the MPN's draft and publishes it through the workbench, and fails
# when the workbench refuses, which it answers with a reason and a 200.
published() {
  local answer
  rpc "$dsapi" agni.v1.dsapi.DatasheetService/SaveDraft "{\"draft\":{\"mpn\":\"$1\",\"spec\":$2}}" >/dev/null || return 1
  answer=$(rpc "$dsapi" agni.v1.dsapi.DatasheetService/PublishDraft "{\"mpn\":\"$1\"}") || return 1
  [ -z "$(jq -r '.reason // empty' <<<"$answer")" ] || { echo "the workbench refused: $answer"; return 1; }
}
cleanup() {
  [ "${EXERCISE_KEEP:-0}" = 1 ] && { echo "left $TEAM_CLUSTER up at $url and $dsurl; make team-delete TEAM_CLUSTER=$TEAM_CLUSTER removes it"; return; }
  make -C "$root" team-delete >>"$out/team-delete.log" 2>&1 || true
}
trap cleanup EXIT

step "0. the fixtures"
check 2502 "agni-samples at $samples carries a team corpus in team/corpus" test -d "$samples/team/corpus"

step "1. bring up a team's install, which brings up the datasheet side as its own release"
team up AGNI_VERSION=dev || true
check - "the ingress answers $url/healthz over the team's own CA" healthy "$url"
check "2481 2502" "two read pods and one workbench pod run in the datasheet release" \
  eval '[ "$(running kubeds app.kubernetes.io/component=params)" = 2 ] && [ "$(running kubeds app.kubernetes.io/component=datasheets)" = 1 ]'
check "2481 2502" "the agni release's serve and ingest pods read the corpus from the read service" \
  eval 'grep -q -- "- http://[a-z0-9-]*-params\.agni-team-ds\.svc:8090" <<<"$(kube get configmap -o yaml)"'
check 2502 "the workbench answers $dsurl over the team's CA" healthy "$dsurl"

step "2. seed it, the corpus first"
team seed || true
d1=$(revision 1 || true) d3=$(revision 3 || true)
# Rev 1.1.0, DV0 @1, places six SiC431s. Its project no longer seeds their facts, so only the corpus
# makes them regulators.
check 2502 "DV0 @1's six SiC431s read as regulators from the corpus" \
  eval '[ -n "$d1" ] && [ "$(as_admin query "$d1" "component.mpn(?u, ?m), str.glob(?m, \"SIC431*\"), component.class(?u, \"regulator\") => ?u" --format csv | tail -n +2 | wc -l | tr -d " ")" = 6 ]'

step "2b. which datasheet covers a part"
# Rev 1.1.3, DV0 @3, places the SiC437, which has no spec in the corpus. The seed wrote agni-samples'
# index.yaml as the corpus's listing, so a review names the SiC437's sheet as the one to read where it
# named nothing.
sic437=https://www.vishay.com/docs/75921/sic437.pdf
check 2516 "the workbench lists the SiC437's datasheet by its ordering code, and not by the name it covers" \
  eval '[ "$(rpc "$dsapi" agni.v1.param.DatasheetListingService/ListDatasheets "{\"variant\":\"SIC437AED-T1-GE3\"}" | jq ".datasheets | length")" = 1 ] &&
        [ "$(rpc "$dsapi" agni.v1.param.DatasheetListingService/ListDatasheets "{\"variant\":\"SiC437\"}" | jq ".datasheets | length")" = 0 ]'
review_d3=$(as_admin review "$d3" --checklist review --format json 2>>"$out/checks.log" || true)
check - "DV0 @3's review asks about the SiC437 (the control)" eval 'grep -q SIC437AED-T1-GE3 <<<"$review_d3"'
check 2516 "DV0 @3's review names the SiC437's datasheet, for a part the corpus has no spec for" \
  eval 'grep -qF "$sic437" <<<"$review_d3"'

step "3. publish a fact in the workbench, and follow it to every serve pod"
# U7 and U69 are TI TPS564247 synchronous buck converters, which nothing classes a regulator before
# the corpus says so. A regulator ranks behind the library's ic, so the board's class layer shows the
# same classes after the publish: the layer is made again from the new corpus and comes out the same,
# and the board's geometry stays as prepared. TestAPublishedFactReachesTheServeRolesClassLayer shows a
# class that does change a body.
before=$(board_keys "$d3" || true)
restarts_before=$(restarts)
catalogs_before=$(catalogs "$d3" || true)
check - "before the publish, U7 on DV0 @3 is not a regulator (the control)" \
  eval '[ -n "$d3" ] && ! grep -q yes <<<"$(as_admin query "$d3" "component.class(\"U7\", \"regulator\") => \"yes\"" --format csv | tail -n +2)"'
spec=$(cat <<'JSON'
{"mpn":"TPS564247DRLR","manufacturer":"Texas Instruments","deviceClass":"regulator",
 "docs":[{"id":"tps564247","title":"TPS564247 synchronous step-down converter datasheet","vendor":"Texas Instruments"}]}
JSON
)
check "2481 2502" "the workbench saves a draft and publishes it" published TPS564247DRLR "$spec"
# The team install keeps its corpus in agni's Postgres, so the publish wrote a spec record there.
spec_records() { kube exec deploy/postgres -- psql -tA -U agni -d agni -c "SELECT count(*) FROM agni_records WHERE record_key LIKE 'corpus/specs/TPS564247%'" 2>/dev/null; }
check 2537 "the published spec is a record in agni's Postgres" eval '[ "$(spec_records)" -ge 1 ]'
# A read pod reloads when the store's generation moves, ingest asks the generation every few seconds,
# and a serve pod asks it at most as often.
seen=0
for _ in $(seq 1 45); do
  seen=0
  for p in $(serve_pods); do grep -qx regulator <<<"$(classes_on "$p" "$d3" U7)" && seen=$((seen + 1)); done
  [ "$seen" -ge 2 ] && [ "$(catalogs "$d3" | cut -d' ' -f2)" != "$(cut -d' ' -f2 <<<"$catalogs_before")" ] && break
  sleep 4
done
check "2501 2481 2502" "both serve pods read U7 as a regulator within one corpus refresh" eval '[ "$seen" -ge 2 ]'
after=$(board_keys "$d3" || true)
check 2501 "the board's geometry key is unchanged" \
  eval 'read -r g0 _ _ <<<"$before"; read -r g1 _ _ <<<"$after"; [ -n "$g0" ] && [ "$g0" = "$g1" ]'
check 2501 "ingest made the class layer again from the new corpus, and left the board's catalog" \
  eval 'read -r b0 c0 <<<"$catalogs_before"; read -r b1 c1 <<<"$(catalogs "$d3")"; [ -n "$b0" ] && [ "$b0" = "$b1" ] && [ -n "$c0" ] && [ "$c0" != "$c1" ]'
check - "no pod restarted" eval '[ "$(restarts)" = "$restarts_before" ]'

step "4. a part's maker, the parts with no part number, and approved alternates"
# DV0 @1's SiC431s name their maker as Vishay, and the corpus's entry names Vishay Siliconix. A part is
# judged against its own maker's entry, so the two spellings have to match, and each datasheet
# citation names the maker whose entry it came from. DV0 places no part number several makers sell, so
# judging a part against each maker's entry is TestAPartNamingNoMakerIsJudgedAgainstEveryMakersEntry's.
# The citations are read off the verdicts, a pass's included, since a board whose parts are within
# their ratings has no finding to cite. agni-samples' design.yaml declares the board's 24 V input,
# VCC_IN, so the SiC431 on it is judged against its 25 V VIN rating (agni issue 2612).
check_d1=$(as_admin check "$d1" --verdicts --format json 2>>"$out/checks.log" || true)
check - "DV0 @1's verdicts cite a datasheet entry (the control)" \
  eval '[ "$(jq "[.. | objects | select(has(\"docRef\"))] | length" <<<"$check_d1")" -gt 0 ]'
check 2503 "DV0 @1's SiC431s, which name Vishay, are judged on Vishay Siliconix's entry, and every citation names its entry's maker" \
  eval '[ "$(jq "[.. | objects | select(has(\"docRef\")) | select(.manufacturer == \"Vishay Siliconix\")] | length" <<<"$check_d1")" -gt 0 ] &&
        [ "$(jq "[.. | objects | select(has(\"docRef\")) | select((.manufacturer // \"\") == \"\")] | length" <<<"$check_d1")" = 0 ]'
summary_d3() {
  local snap
  snap=$(rpc "$url" agni.v1.webapi.SnapshotService/Ingest "{\"snapshot\":{\"design\":\"$d3\"}}" | jq -r .name) || return 1
  rpc "$url" agni.v1.webapi.DesignViewService/GetSummary "{\"snapshot\":\"$snap\"}"
}
unnumbered=$(summary_d3 | jq -r '.unnumberedParts // [] | join(" ")' || true)
check 2503 "DV0 @3's summary lists its placements with no part number, the test points among them" \
  eval 'grep -qw TP1 <<<"$unnumbered" && [ "$(wc -w <<<"$unnumbered")" -ge 100 ]'
check - "U11, which names its SiC437, is not among them (the control)" eval '! grep -qw U11 <<<"$unnumbered"'
# agni-samples' Jetson project approves Samsung's CL05B104KB5NNNC beside Murata's GRM155R61H104KE14D,
# the 100 nF cap DV0 places, and team/corpus has an entry for each. So cap-voltage judges each placement
# against both makers' rated voltage and cites each (agni issues 2503, 2639).
check 2639 "the 100 nF capacitor is judged against both approved alternates, and cites each maker" \
  eval '[ "$(jq "[.. | objects | select(has(\"docRef\")) | select(.manufacturer == \"Murata\")] | length" <<<"$check_d1")" -gt 0 ] &&
        [ "$(jq "[.. | objects | select(has(\"docRef\")) | select(.manufacturer == \"Samsung Electro-Mechanics\")] | length" <<<"$check_d1")" -gt 0 ]'

step "5. one sign-in covers agni and the workbench"
# alice signs in at agni with her password, as a browser does, and the session cookie it sets opens
# the workbench under /datasheets/ on the same host (agni issue 2528).
jar=$out/alice.cookies
signin() {
  curl -s -o /dev/null -w '%{http_code}' --cacert "$AGNI_CA_FILE" -c "$jar" \
    --data-urlencode username=alice --data-urlencode "password=$(cat "$TEAM_DATA/state/accounts/alice")" \
    --data-urlencode next=/datasheets/ "$url/signin/local"
}
check 2528 "alice signs in at agni with her password" eval '[ "$(signin)" = 303 ]'
check 2528 "her session opens the workbench at $dsurl/ with no second sign-in" \
  eval 'grep -q "Agni datasheets" <<<"$(curl -s -f --cacert "$AGNI_CA_FILE" -H "Accept: text/html" -b "$jar" "$dsurl/")"'
check 2528 "with no session the workbench sends a browser to agni's sign-in (the control)" \
  eval '[ "$(curl -s -o /dev/null -w "%{http_code} %{redirect_url}" --cacert "$AGNI_CA_FILE" -H "Accept: text/html" "$dsurl/")" = "303 $url/signin?next=%2Fdatasheets%2F" ]'

step "6. the workbench takes the team's tokens"
# The workbench reads agni's Postgres, so a token agni minted signs a person in there too.
check 2502 "the team's token reads the workbench's drafts" \
  eval 'rpc "$dsapi" agni.v1.dsapi.DatasheetService/GetDraft "{\"mpn\":\"NO-SUCH-PART\"}" >/dev/null'
check 2502 "a call with no token is refused (the control)" \
  eval '[ "$(curl -s -o /dev/null -w "%{http_code}" --cacert "$AGNI_CA_FILE" -H "Content-Type: application/json" -d "{\"mpn\":\"NO-SUCH-PART\"}" "$dsapi/agni.v1.dsapi.DatasheetService/GetDraft")" = 401 ]'

printf '\n%s pass, %s wait, %s fail. Logs: %s\n' \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^PASS' || true)" "$(printf '%s\n' "${rows[@]}" | grep -c '^WAIT' || true)" \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^FAIL' || true)" "$out"
exit "$fail"
