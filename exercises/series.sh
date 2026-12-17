#!/usr/bin/env bash
# The series mission's exercise (agni issues 2427, 2428). It drives agni serve's API with curl, as
# Connect JSON, the way a web or API customer would, and uses no agni command but serve. It makes a
# project "MotherBoard" holding series "DV0", saves one board as revisions @1 to @4, renames the
# series, starts series DV1 from DV0 @3, diffs DV1 @1 against its predecessor, refuses a plain delete
# of DV0 @3 and archives it, force-deletes DV0 @2, freezes DV0 @4 with a ship report, changes the rules it shipped against, and
# reads everything back after a restart. Step 9 opens a store written before series existed.
#
# Steps 1 to 6 and 9, and step 7's read config and rule sets, use the calls agni issues 2429, 2430,
# 2431, 2433, 2435, 2451 and 2678 built. The rest are proposals
# from docsite/content/architecture/series-and-revisions.md, and each ticket settles its own calls
# and changes its step here in the same PR.
#
# A check a mission ticket still has to make pass prints WAIT #N and doesn't fail the run. Once
# GitHub reports #N closed, the same check has to pass, and a failure prints FAIL. Without gh every
# wait stands. EXERCISE_CLOSED=2429,2430 treats those tickets as closed, to see their checks fail
# before the work lands. The exercise exits non-zero on any FAIL and kills only the server it
# started.
#
# EXERCISE_STORE=sqlite keeps the store in one sqlite file, and EXERCISE_STORE_URL names any other
# store, which should start empty. Step 9 needs the file store, and is skipped on any other.
# The checks read e1, refused and d5 inside single-quoted strings that check runs with eval.
# shellcheck disable=SC2034
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
agni=${AGNI:-bin/agni}
case $agni in /*) ;; *) agni=$PWD/$agni ;; esac
kind=${EXERCISE_STORE:-file}
[ -n "${EXERCISE_STORE_URL:-}" ] && kind=${EXERCISE_STORE_URL%%://*}
case $kind in
  file) out=${EXERCISE_OUT:-/tmp/agni-exercise}/series ;;
  sqlite | postgres | postgresql | datastore) out=${EXERCISE_OUT:-/tmp/agni-exercise}/series-$kind ;;
  *) echo "EXERCISE_STORE=$kind: want file or sqlite, or a URL in EXERCISE_STORE_URL" >&2; exit 1 ;;
esac
port=${EXERCISE_PORT:-18728}
url=http://127.0.0.1:$port

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)
store=$out/store
uploads=$out/uploads
storeURL=file://$store
[ "$kind" = sqlite ] && storeURL=sqlite://$store/agni.db
[ -n "${EXERCISE_STORE_URL:-}" ] && storeURL=$EXERCISE_STORE_URL

# The tickets the checks wait on, and which of them count as closed.
want_closed=${EXERCISE_CLOSED:-}
closed=" ${want_closed//,/ } "
if [ -z "$want_closed" ]; then
  if command -v gh >/dev/null 2>&1; then
    for n in 2429 2430 2431 2432 2433 2434 2435 2451; do
      [ "$(gh issue view "$n" --repo panyam/agni --json state -q .state 2>/dev/null)" = CLOSED ] && closed+="$n "
    done
  else
    echo "no gh on the PATH, so every WAIT stands"
  fi
fi

pid=
serve() {
  local s=${1:-$storeURL} u=${2:-$uploads}
  # From $out, so a checkout's unbuilt web/ is not taken for the viewer. The server answers the API.
  (cd "$out" && exec "$agni" serve --store "$s" --uploads "file://$u" --addr "127.0.0.1:$port") >>"$out/serve.log" 2>&1 &
  pid=$!
  for _ in $(seq 1 100); do
    curl -fs -o /dev/null "$url/" && return 0
    sleep 0.1
  done
  echo "agni serve did not answer at $url; see $out/serve.log" >&2
  exit 1
}
stop() { [ -n "$pid" ] && kill "$pid" 2>/dev/null && wait "$pid" 2>/dev/null; pid=; }
trap stop EXIT

# rpc Service/Method JSON calls the API and keeps the answer in $out/last.json. It succeeds when the
# server answers 200. Each call and its answer go to $out/calls.log.
calls=0
rpc() {
  calls=$((calls + 1))
  local code
  code=$(curl -s -o "$out/last.json" -w '%{http_code}' -H 'Content-Type: application/json' \
    -d "$2" "$url/agni.v1.webapi.$1") || code=000
  printf '%d %s %s\n  -> %s %s\n' "$calls" "$1" "$2" "$code" "$(head -c 400 "$out/last.json")" >>"$out/calls.log"
  [ "$code" = 200 ]
}
# get PATH prints a field of the last answer, such as name or designs.0.name, or nothing.
get() {
  python3 -c 'import json,sys
try: v=json.load(open(sys.argv[1]))
except Exception: sys.exit(0)
for k in sys.argv[2].split("."):
    if isinstance(v,list): v=v[int(k)] if k.isdigit() and int(k)<len(v) else None
    elif isinstance(v,dict): v=v.get(k)
    else: v=None
    if v is None: sys.exit(0)
print(json.dumps(v) if isinstance(v,(dict,list)) else v)' "$out/last.json" "$1"
}
# names prints the name of each design in the last ListDesigns answer, one per line.
names() { python3 -c 'import json,sys; [print(d["name"]) for d in json.load(open(sys.argv[1])).get("designs",[])]' "$out/last.json" 2>/dev/null || true; }

fail=0
rows=()
step() { printf '\n== %s\n' "$*"; }
# check TICKETS DESCRIPTION CONDITION... runs CONDITION. It passes, or waits while any of TICKETS
# (space-separated, or "-" for none) is open, or fails.
check() {
  local tickets=$1 what=$2 n open=()
  shift 2
  if "$@" >/dev/null 2>&1; then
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
    echo "FAIL: $what" >&2
    rows+=("FAIL  $what")
    fail=1
  fi
}
is() { [ -n "$1" ] && [ "$1" = "$2" ]; }
set_() { [ -n "$1" ]; }

# The board is a Telesis netlist, written here. Each revision adds a resistor and moves SDA, so each
# revision's diff has a part and a net to report.
board() {
  local n=$1 dir=$2 entry=${3:-mb.tel} parts="R1 R2" i
  for i in $(seq 3 $((n + 2))); do parts+=" R$i"; done
  mkdir -p "$dir"
  {
    printf '$PACKAGES\n'
    printf "'RES-10K' ! 'RC0603FR-0710KL' ;  %s\n" "$parts"
    printf "'IC-MCU' ! 'STM32G0B1' ;  U1\n"
    printf '$NETS\n'
    printf "'+3V3' ;  U1.1 R1.1 R2.1\n"
    printf "'SDA' ;  U1.2 R1.2 R$((n + 2)).1\n"
    printf "'SCL' ;  U1.3 R2.2\n"
    printf "'GND' ;  U1.4 R$((n + 2)).2\n"
    printf '$END\n'
  } >"$dir/$entry"
}
# sha256 FILE prints the file's SHA-256 in hex. Linux has sha256sum, and macOS has shasum.
sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }
# files DIR uploads every file in DIR and prints them as a SnapshotFile list.
files() {
  local dir=$1 f list="" b64 h
  for f in "$dir"/*; do
    b64=$(base64 <"$f" | tr -d '\n')
    h=$(sha256 "$f")
    [ -n "$h" ] || return 1
    rpc SnapshotService/UploadBlobs "{\"contents\":[\"$b64\"]}" || return 1
    list+="${list:+,}{\"path\":\"$(basename "$f")\",\"sha256\":\"sha256:$h\",\"size\":$(wc -c <"$f" | tr -d ' ')}"
  done
  echo "[$list]"
}
# save SERIES N [PREDECESSOR] saves revision N of the board into SERIES and prints the new design's
# name. Saving creates a design in the series (agni issue 2430), then imports the board's files.
save() {
  local series=$1 n=$2 pred=${3:-} dir=$out/board/r$2 list design
  board "$n" "$dir"
  list=$(files "$dir") || return 1
  rpc DesignService/CreateDesign "{\"design\":{\"series\":\"$series\"${pred:+,\"predecessor\":\"$pred\"}}}" || return 1
  design=$(get name)
  [ -n "$design" ] || return 1
  rpc DesignService/ImportDesignFiles "{\"parent\":\"$design\",\"files\":$list,\"waitPrepared\":true}" || return 1
  echo "$design"
}
# at NAME prints the design NAME resolves to, such as projects/p/series/s@3, or nothing.
at() { rpc DesignService/GetDesign "{\"name\":\"$1\"}" && get name; }

serve

step "1. create project MotherBoard and series DV0, each with a title only"
project=; dv0=
rpc ProjectService/CreateProject '{"project":{"title":"MotherBoard"}}' && project=$(get name)
check 2429 "CreateProject with no id answers a server-assigned name" \
  eval '[[ $project == projects/?* ]] && [ "$project" != projects/motherboard ]'
rpc ProjectService/CreateSeries "{\"series\":{\"title\":\"DV0\",\"project\":\"$project\"}}" && dv0=$(get name)
echo "project: ${project:-none}; series DV0: ${dv0:-none}"
check 2429 "CreateSeries under the project answers a server-assigned name" \
  eval '[[ $dv0 == series/s?* ]] && rpc ProjectService/GetSeries "{\"name\":\"$dv0\"}" && is "$(get project)" "$project"'

step "2. upload the board and save revisions @1, @2 and @3 into DV0"
board 1 "$out/board/probe"
check - "UploadBlobs keeps the board's files" files "$out/board/probe"
d1=$(save "$dv0" 1 || true)
d2=$(save "$dv0" 2 || true)
d3=$(save "$dv0" 3 || true)
echo "saved: ${d1:-none} ${d2:-none} ${d3:-none}"
check 2430 "three saves make three designs" eval '[ -n "$d1" ] && [ -n "$d2" ] && [ -n "$d3" ] && [ "$d1" != "$d2" ] && [ "$d2" != "$d3" ]'
check 2430 "DV0 @1, @2 and @3 resolve to the three designs" \
  eval 'is "$(at "$dv0@1")" "$d1" && is "$(at "$dv0@2")" "$d2" && is "$(at "$dv0@3")" "$d3"'
check 2430 "@3 names @2 as its predecessor" eval 'rpc DesignService/GetDesign "{\"name\":\"$d3\"}" && is "$(get predecessor)" "$d2" && is "$(get revision)" 3'
# The same board as a folder on a laptop: agni designs push saves it as revisions of a series it
# records in design.yaml (agni issue 2432). It runs on a copy under $out, so nothing in the repo is
# written.
cli=$out/cli/mb-dv0
board 1 "$cli"
printf 'name: mb-cli\ntitle: MotherBoard CLI\nentry: mb.tel\n' >"$cli/design.yaml"
cli_push() { "$agni" designs push "$@" --remote "$url" >>"$out/push.log" 2>&1; }
cli_push "$cli" --yes || true
cli_series=$(sed -n 's/^series: //p' "$cli/design.yaml")
board 2 "$cli"
cli_push "$cli" || true
cli_push "$cli" || true
check 2432 "push prints the revision it appends, such as 'append revision 1 to DV0', and writes the series id into design.yaml once" \
  eval '[[ $cli_series == series/s?* ]] && [ "$(grep -c "^series:" "$cli/design.yaml")" = 1 ] &&
        grep -q -F "append revision 1 to MotherBoard CLI ($cli_series)" "$out/push.log" &&
        grep -q -F "append revision 2 to MotherBoard CLI ($cli_series)" "$out/push.log" &&
        grep -q -F "nothing changed since $cli_series@2" "$out/push.log"'
copy=$out/cli/mb-dv1
mkdir -p "$copy"
sed 's/^entry: mb.tel$/entry: mb-dv1.tel/' "$cli/design.yaml" >"$copy/design.yaml"
cp "$cli/mb.tel" "$copy/mb-dv1.tel"
copy_refused=no
cli_push "$copy" || copy_refused=yes
check 2432 "push stops on a copied folder whose entry file changed, and asks" \
  eval '[ "$copy_refused" = yes ] && grep -q "looks like another board" "$out/push.log" && grep -q -F "series: $cli_series" "$copy/design.yaml"'

step "3. rename DV0, then save @4 into the same series"
rpc ProjectService/UpdateSeries "{\"series\":{\"name\":\"$dv0\",\"title\":\"DV0 EVT\"},\"updateMask\":\"title\"}" || true
check 2429 "UpdateSeries renames it and keeps its name" eval 'rpc ProjectService/GetSeries "{\"name\":\"$dv0\"}" && is "$(get title)" "DV0 EVT"'
d4=$(save "$dv0" 4 || true)
check 2429 "the rename moved no revision: DV0 @3 is the same design" eval 'is "$(at "$dv0@3")" "$d3"'
check 2430 "the save after the rename is DV0 @4" eval 'is "$(at "$dv0@4")" "$d4"'

step "4. start DV1 from DV0 @3"
dv1=
rpc ProjectService/CreateSeries "{\"series\":{\"title\":\"DV1\",\"project\":\"$project\"}}" && dv1=$(get name)
e1=$(save "$dv1" 1 "$d3" || true)
check 2430 "DV1 @1 names DV0 @3 as its predecessor, across series" \
  eval 'rpc DesignService/GetDesign "{\"name\":\"$dv1@1\"}" && is "$(get name)" "$e1" && is "$(get predecessor)" "$d3"'

step "5. diff DV1 @1 against its predecessor"
# A diff reads two snapshots (C22), so the client reads the predecessor, ingests both by name and
# diffs them. DV0 @3 holds R1 to R5 and DV1 @1 holds R1 to R3, so R5 is removed.
pred=; sa=; sb=
rpc DesignService/GetDesign "{\"name\":\"$dv1@1\"}" && pred=$(get predecessor)
rpc SnapshotService/Ingest "{\"snapshot\":{\"design\":\"${pred:-none}\"}}" && sa=$(get name)
rpc SnapshotService/Ingest "{\"snapshot\":{\"design\":\"$dv1@1\"}}" && sb=$(get name)
check 2430 "the diff of DV1 @1 against its predecessor compares DV0 @3, not @4, and finds R5 removed" \
  eval 'is "$pred" "$d3" && rpc DiffService/DiffDesigns "{\"aSnapshot\":\"$sa\",\"bSnapshot\":\"$sb\"}" && is "$(get componentStatus.R5)" removed'

step "6. delete DV0 @3, then archive it, then force a delete of DV0 @2"
refused=
rpc DesignService/DeleteDesign "{\"name\":\"$d3\"}" || refused=$(get code)
check 2431 "a plain delete of DV0 @3 is refused, naming DV1 @1" \
  eval '[ "$refused" = failed_precondition ] && grep -q -F "$e1" "$out/last.json"'
# Archiving is an update of the design's archived field (agni issue 2431).
rpc DesignService/UpdateDesign "{\"design\":{\"name\":\"$d3\",\"archived\":true},\"updateMask\":\"archived\"}" || true
check 2431 "the archived DV0 @3 drops out of ListDesigns" \
  eval 'rpc DesignService/GetDesign "{\"name\":\"$d3\"}" && is "$(get archived)" True &&
        rpc DesignService/ListDesigns "{\"filter\":\"series = \\\"$dv0\\\"\"}" && grep -q -F -x "$d4" <<<"$(names)" && ! grep -q -F -x "$d3" <<<"$(names)"'
check 2431 "the archived DV0 @3 still resolves, by its name and as DV0 @3" \
  eval 'rpc DesignService/GetDesign "{\"name\":\"$d3\"}" && is "$(get archived)" True && is "$(at "$dv0@3")" "$d3"'
# A forced delete unlinks each design naming DV0 @2, here the archived @3, and then deletes it.
rpc DesignService/DeleteDesign "{\"name\":\"$d2\",\"force\":true}" || true
check 2431 "a forced delete of DV0 @2 deletes it, and @3 records the removed id" \
  eval '! rpc DesignService/GetDesign "{\"name\":\"$d2\"}" && rpc DesignService/GetDesign "{\"name\":\"$d3\"}" && [ -z "$(get predecessor)" ] && is "$(get removedPredecessor.design)" "$d2"'

step "7. read DV0 @4 under a lexicon, check it against a rule set, freeze it, then change the rules"
# A design names the lexicon it reads under in its read_config, and its next revision names it too.
# Rules are chosen per check: a report names rule sets (agni issues 2433, 2451, 2678).
pack=; lex=; ship=
mkdir -p "$out/pack"
# The team's one rule allows every net name, until step 7 narrows it.
team_rules() { printf 'name: team\ntitle: Team rules\nconventions:\n  name: team\n  rules:\n    - name: net-prefix\n      allow: ["%s"]\n' "$1" >"$out/pack/project.yaml"; }
team_rules '.*'
plist=$(files "$out/pack" || true)
check - "CreateLexicon keeps a lexicon, and ImportRuleSetFiles a rule set" \
  eval 'rpc LexiconService/CreateLexicon "{\"lexiconId\":\"mb\",\"lexicon\":{\"title\":\"MotherBoard names\",\"lexicon\":{\"net\":{\"rail\":{\"patterns\":[\"^VCC_\"]}}}}}" && rpc RuleSetService/ImportRuleSetFiles "{\"ruleSetId\":\"team\",\"files\":$plist}"'
lex=lexicons/mb; pack=rulesets/team
rpc DesignService/UpdateDesign "{\"design\":{\"name\":\"$d4\",\"readConfig\":{\"lexicon\":\"$lex\"}},\"updateMask\":\"readConfig\"}" || true
d5=$(save "$dv0" 5 || true)
check 2433 "DV0 @5 reads under @4's lexicon" eval 'rpc DesignService/GetDesign "{\"name\":\"$d5\"}" && is "$(get readConfig.lexicon)" "$lex"'
check 2451 "a report on DV0 @4 names the team's rule set, and reads @4 under its lexicon" \
  eval 'rpc DesignService/CreateReport "{\"parent\":\"$d4\",\"report\":{\"ruleSets\":[\"$pack\"]}}" && [[ $(get readConfig.lexicon) == "$lex@"* ]] && is "$(get ruleSets.0)" "$pack"'
check 2451 "a lexicon named as a rule set is refused" \
  eval '! rpc DesignService/CreateReport "{\"parent\":\"$d4\",\"report\":{\"ruleSets\":[\"$lex\"]}}"'
rpc DesignService/FreezeDesign "{\"name\":\"$d4\",\"ruleSets\":[\"$pack\"]}" && ship=$(get shipReport)
echo "ship report: ${ship:-none}"
check 2434 "freezing DV0 @4 keeps a ship report" eval 'set_ "$ship" && rpc DesignService/GetReport "{\"name\":\"$ship\"}"'
check 2434 "frozen DV0 @4 reads under the version of its lexicon it shipped with" \
  eval 'rpc DesignService/GetDesign "{\"name\":\"$d4\"}" && [[ $(get readConfig.lexicon) == "$lex@"* ]]'
check 2434 "frozen DV0 @4 takes no change to its read config" \
  eval '! rpc DesignService/UpdateDesign "{\"design\":{\"name\":\"$d4\",\"readConfig\":{\"lexicon\":\"$lex\"}},\"updateMask\":\"readConfig\"}"'
# The team narrows its rule after DV0 @4 shipped, so every net @4 has is a new finding.
team_rules '^MB_'
plist=$(files "$out/pack" || true)
rpc RuleSetService/ImportRuleSetFiles "{\"ruleSetId\":\"team\",\"files\":$plist}" || true
check 2434 "after the rule set changed, DV0 @4 reports what changed since its ship report, naming the rule set" \
  eval 'rpc DesignService/GetShipDelta "{\"name\":\"$d4\"}" && grep -q -F "$pack" <<<"$(get ruleSetChanges)" && grep -q -F "from $pack changes" <<<"$(get summary)" && is "$(get newFindings.0.ruleSets.0)" "$pack"'
rpc DesignService/GetShipDelta "{\"name\":\"$d4\"}" && echo "since shipped: $(get summary)"
d6=$(save "$dv0" 6 "$d4" || true)
check 2434 "DV0 @6, saved after frozen @4, follows the lexicon's latest version" \
  eval 'rpc DesignService/GetDesign "{\"name\":\"$d6\"}" && is "$(get readConfig.lexicon)" "$lex" && [ -z "$(get shipReport)" ]'

step "8. restart the server and read everything back"
stop
serve
check 2429 "the project and both series read back, with their titles" \
  eval 'rpc ProjectService/GetProject "{\"name\":\"$project\"}" && is "$(get title)" MotherBoard &&
        rpc ProjectService/GetSeries "{\"name\":\"$dv0\"}" && is "$(get title)" "DV0 EVT" &&
        rpc ProjectService/GetSeries "{\"name\":\"$dv1\"}" && is "$(get title)" DV1'
# Until agni issue 2431 refuses it, step 6's plain delete takes DV0 @3 away.
check "2430 2431" "every revision resolves as before: DV0 @1, @3 and @4, and DV1 @1" \
  eval 'is "$(at "$dv0@1")" "$d1" && is "$(at "$dv0@3")" "$d3" && is "$(at "$dv0@4")" "$d4" && is "$(at "$dv1@1")" "$e1"'
check 2431 "DV0 @3 is still archived, and DV1 @1 still names it" \
  eval 'rpc DesignService/GetDesign "{\"name\":\"$d3\"}" && is "$(get archived)" True && rpc DesignService/GetDesign "{\"name\":\"$e1\"}" && is "$(get predecessor)" "$d3"'
check 2434 "DV0 @4's ship report survives the restart" eval 'set_ "$ship" && rpc DesignService/GetReport "{\"name\":\"$ship\"}"'
check 2434 "after the restart, DV0 @4 is still frozen, and still reports the rule set's change" \
  eval 'rpc DesignService/GetDesign "{\"name\":\"$d4\"}" && is "$(get shipReport)" "$ship" && rpc DesignService/GetShipDelta "{\"name\":\"$d4\"}" && grep -q -F "$pack" <<<"$(get ruleSetChanges)"'
stop

step "9. open a store written before series"
if [ "$kind" = file ]; then
  legacy=$out/legacy
  cp -R "$root/exercises/series-legacy" "$legacy"
  serve "file://$legacy/store" "$legacy/uploads"
  check - "the old store's design designs/mb-dv0 opens by its id" eval 'rpc DesignService/GetDesign "{\"name\":\"designs/mb-dv0\"}"'
  check 2435 "designs/mb-dv0 keeps its id and is @1 of a series titled DV0" \
    eval 'rpc DesignService/GetDesign "{\"name\":\"designs/mb-dv0\"}" && s=$(get series) && [[ $s == series/* ]] && is "$(at "$s@1")" designs/mb-dv0 &&
          rpc ProjectService/GetSeries "{\"name\":\"$s\"}" && is "$(get title)" DV0'
  stop
else
  echo "skipped: step 9 copies a file store"
fi

step "result"
printf '%s\n' "${rows[@]}"
printf '\n%d pass, %d wait, %d fail. Calls: %s\n' \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^PASS' || true)" "$(printf '%s\n' "${rows[@]}" | grep -c '^WAIT' || true)" \
  "$(printf '%s\n' "${rows[@]}" | grep -c '^FAIL' || true)" "$out/calls.log"
exit $fail
