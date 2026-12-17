#!/usr/bin/env bash
# The design-store mission's exercise (agni issues 1691, 1696, 1739, 1746). It starts its own agni
# serve over a fresh --store and --uploads in separate folders. It pushes Jetson 1.1.2 and 1.1.3 from
# examples/jetson-project as the first two revisions of the series jetson. The push keeps the project
# they extend as the lexicon and the rule set jetson, and the designs read under the lexicon (agni
# issues 2451, 2692). It makes a project holding both with that
# rule set as its default, and keeps a report on 1.1.3 through the project. It checks and diffs the stored designs by name (agni issue 1695) and
# compares each answer with the same command on the folders. Then it replaces 1.1.3's schematic,
# restarts the server over the same store, and lists everything again. It checks that the report says
# it ran on earlier files, and that the store holds records and no board file. It kills only the
# server it started. EXERCISE_STORE=sqlite keeps the store in one sqlite file, sqlite://<out>/store/agni.db,
# in place of a folder of records (agni issue 1733). EXERCISE_STORE_URL names any other store, such as
# a postgres:// database or a datastore:// namespace, which should start empty.
set -euo pipefail

agni=${AGNI:-bin/agni}
revs=${SAMPLES_REVISIONS:-tools/samples/revisions}
# The project's design folders hold each revision's files beside a design.yaml that extends the
# project; `make -C examples/jetson-project revision` copies them in.
proj=${JETSON_PROJECT:-examples/jetson-project}
kind=${EXERCISE_STORE:-file}
[ -n "${EXERCISE_STORE_URL:-}" ] && kind=${EXERCISE_STORE_URL%%://*}
case $kind in
  file) out=${EXERCISE_OUT:-/tmp/agni-exercise}/design-store ;;
  sqlite | postgres | postgresql | datastore) out=${EXERCISE_OUT:-/tmp/agni-exercise}/design-store-$kind ;;
  *) echo "EXERCISE_STORE=$kind: want file or sqlite, or a URL in EXERCISE_STORE_URL" >&2; exit 1 ;;
esac
port=${EXERCISE_PORT:-18691}
url=http://127.0.0.1:$port

for r in 1.1.2 1.1.3; do
  [ -d "$revs/jetson-agx-thor-baseboard-$r" ] || { echo "missing $revs/jetson-agx-thor-baseboard-$r; run make samples-revisions" >&2; exit 1; }
  [ -f "$proj/boards/jetson-$r/jetson-agx-thor-baseboard.kicad_sch" ] || { echo "missing $proj/boards/jetson-$r's files; run make -C $proj revision" >&2; exit 1; }
done
rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)
agni=$(cd "$(dirname "$agni")" && pwd)/$(basename "$agni")
store=$out/store
uploads=$out/uploads
db=$store/agni.db
storeURL=file://$store
[ "$kind" = sqlite ] && storeURL=sqlite://$db
[ -n "${EXERCISE_STORE_URL:-}" ] && storeURL=$EXERCISE_STORE_URL
pid=

serve() {
  # From $out, so a checkout's unbuilt web/ is not taken for the viewer. The server answers the API.
  (cd "$out" && exec "$agni" serve --store "$storeURL" --uploads "file://$uploads" --addr "127.0.0.1:$port") >"$out/serve.log" 2>&1 &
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

step() { printf '\n== %s\n' "$*"; }

serve
step "make the series jetson, then push 1.1.2 and 1.1.3 as its first two revisions, and their project as the lexicon and rule set jetson"
# The CLI makes no series yet, so the series comes from the API (agni issues 2429, 2432).
curl -fsS -H 'Content-Type: application/json' -d '{"seriesId":"jetson","series":{"title":"Jetson"}}' \
  "$url/agni.v1.webapi.ProjectService/CreateSeries" >"$out/series.json"
"$agni" designs push "$proj/boards/jetson-1.1.2" --id bb-1.1.2 --series series/jetson --remote "$url" | tee "$out/push-1.1.2.txt"
"$agni" designs push "$proj/boards/jetson-1.1.3" --id bb-1.1.3 --series series/jetson --remote "$url" | tee "$out/push-1.1.3.txt"

step "list the series"
"$agni" designs list --series series/jetson --remote "$url" | tee "$out/series-before.txt"

"$agni" designs artifacts bb-1.1.3 --remote "$url" | grep /schematic | tee "$out/schematic-before.txt"

# findings counts a check's findings, and changes lists a diff's changed parts and nets, from JSON.
findings() { python3 -c 'import json,sys; print(len(json.load(sys.stdin)["findings"]))'; }
changes() { python3 -c 'import json,sys
d=json.load(sys.stdin)
for k in ("componentStatus","netStatus"):
    for n,v in sorted(d.get(k,{}).items()):
        if v!="equal": print(k,n,v)'; }

step "check bb-1.1.3 by name under the rule set, against agni check on the folder in its project"
f3=$revs/jetson-agx-thor-baseboard-1.1.3
stored=$("$agni" check designs/bb-1.1.3 --rule-set jetson --remote "$url" --format json | findings)
folder=$("$agni" check "$proj/boards/jetson-1.1.3" --format json | findings)
echo "stored: $stored findings; folder: $folder findings"

step "make the project bench, move both designs' series into it, with the rule set jetson as its default"
"$agni" projects create bench --title "Jetson bench" --remote "$url"
"$agni" projects add bench bb-1.1.2 bb-1.1.3 --remote "$url"
"$agni" projects rulesets bench jetson --remote "$url"

step "keep a report on bb-1.1.3 through the project"
"$agni" reports create designs/bb-1.1.3 --project bench --id via-bench --remote "$url" | tee "$out/report.txt"
reported=$(awk -F'\t' '{ print $3 }' "$out/report.txt" | grep -o '^[0-9]*')
echo "report: $reported findings; folder: $folder findings"

step "diff 1.1.2 and 1.1.3 by name against agni diff on the folders"
"$agni" diff designs/bb-1.1.2 designs/bb-1.1.3 --remote "$url" --format json | changes >"$out/diff-stored.txt"
"$agni" diff "$revs/jetson-agx-thor-baseboard-1.1.2" "$f3" --format json | changes >"$out/diff-folder.txt"
echo "stored: $(wc -l <"$out/diff-stored.txt" | tr -d " ") changes; folder: $(wc -l <"$out/diff-folder.txt" | tr -d " ") changes"

step "replace 1.1.3's schematic, every sheet in one write"
edited=$out/schematic-1.1.3
mkdir -p "$edited"
for f in "$revs/jetson-agx-thor-baseboard-1.1.3"/*.kicad_*; do
  case $f in *.kicad_pcb) ;; *) cp "$f" "$edited/" ;; esac
done
printf '\n' >>"$edited/power.kicad_sch"
"$agni" designs replace bb-1.1.3 schematic "$edited" --remote "$url"
"$agni" designs get bb-1.1.3 --remote "$url" | tee "$out/bb-1.1.3-after-put.txt"

step "restart the server over the same store"
stop
serve
"$agni" designs list --series series/jetson --remote "$url" | tee "$out/series-after-restart.txt"
"$agni" designs artifacts bb-1.1.3 --remote "$url" | tee "$out/artifacts-after-restart.txt"
"$agni" projects get bench --remote "$url" | tee "$out/project-after-restart.txt"
"$agni" reports list designs/bb-1.1.3 --remote "$url" | tee "$out/reports-after-restart.txt"

step "result"
before=$(grep -o 'content [0-9a-f]*' "$out/schematic-before.txt")
after=$(grep /schematic "$out/artifacts-after-restart.txt" | grep -o 'content [0-9a-f]*')
fail=0
if [ "$(wc -l <"$out/series-after-restart.txt")" -eq 2 ] && grep -q 'bb-1.1.3.*series/jetson@2.*after designs/bb-1.1.2' "$out/series-after-restart.txt" &&
  [ -n "$before" ] && [ -n "$after" ] && [ "$before" != "$after" ]; then
  echo "PASS: both designs and the series survived the restart, 1.1.3 is series/jetson@2 after 1.1.2, and its schematic holds the replaced files ($before, now $after)"
else
  echo "FAIL: the series after the restart differs; see $out" >&2
  fail=1
fi
if [ "$stored" -gt 0 ] && [ "$stored" = "$folder" ]; then
  echo "PASS: a check on designs/bb-1.1.3 gives the folder's $folder findings"
else
  echo "FAIL: a check on designs/bb-1.1.3 gives $stored findings, and the folder $folder" >&2
  fail=1
fi
if [ -n "$reported" ] && [ "$reported" = "$folder" ]; then
  echo "PASS: the report through projects/bench holds the folder's $folder findings"
else
  echo "FAIL: the report through projects/bench holds ${reported:-no} findings, and the folder $folder" >&2
  fail=1
fi
if grep -q "via-bench.*lexicons/jetson,rulesets/jetson.*run on earlier design files" "$out/reports-after-restart.txt" &&
  grep -q "series	series/jetson" "$out/project-after-restart.txt" && grep -q "designs/bb-1.1.2" "$out/series-after-restart.txt" &&
  grep -q "designs/bb-1.1.3" "$out/series-after-restart.txt" && grep -q "rule set	rulesets/jetson" "$out/project-after-restart.txt"; then
  echo "PASS: after the schematic was replaced and the server restarted, the report says it ran on earlier files, and bench still holds series/jetson with both designs, and rulesets/jetson"
else
  echo "FAIL: after the restart, the report or the project differs; see $out/reports-after-restart.txt and $out/project-after-restart.txt" >&2
  fail=1
fi
if [ -s "$out/diff-stored.txt" ] && cmp -s "$out/diff-stored.txt" "$out/diff-folder.txt"; then
  echo "PASS: the diff by name lists the folders' $(wc -l <"$out/diff-folder.txt" | tr -d ' ') changes"
else
  echo "FAIL: the diff by name and the folders' diff differ; see $out/diff-stored.txt and $out/diff-folder.txt" >&2
  fail=1
fi
# The store keeps records alone. Any file there that is not a YAML or JSON record is a design's
# bytes in the wrong place. A sqlite store is one database file beside its WAL, which holds no
# KiCad file's text; a path to a .kicad_sch never has a parenthesis in it.
blobs=$(find "$uploads/blobs" -type f | wc -l | tr -d ' ')
if [ -n "${EXERCISE_STORE_URL:-}" ]; then
  # A database or a namespace elsewhere has no folder here to look in, and the uploads must still
  # hold every file.
  strays=0
  records=$(wc -l <"$out/series-after-restart.txt" | tr -d ' ')
elif [ "$kind" = sqlite ]; then
  strays=$(find "$store" -type f ! -name 'agni.db' ! -name 'agni.db-wal' ! -name 'agni.db-shm' | wc -l | tr -d ' ')
  strays=$((strays + $(cat "$store"/agni.db* | LC_ALL=C grep -a -c -F '(kicad_' || true)))
  records=$(wc -l <"$out/series-after-restart.txt" | tr -d ' ')
else
  # An operation's, a lease's or a datasheet work list's record has no extension (agni issues 2318,
  # 2435, 2578), and holds no design's bytes either.
  strays=$(find "$store" -type f ! -name '*.yaml' ! -name '*.json' ! -path "$store/operations/*" ! -path "$store/leases/*" ! -path "$store/worklist/*" | wc -l | tr -d ' ')
  records=$(find "$store/designs" -name '*.yaml' | wc -l | tr -d ' ')
fi
if [ "$strays" -eq 0 ] && [ "$records" -eq 2 ] && [ "$blobs" -gt 0 ]; then
  echo "PASS: the store holds $records design records and no other file, and the uploads hold $blobs files by hash"
else
  echo "FAIL: the store holds $strays files that are not records and $records design records, and the uploads $blobs files; see $store" >&2
  fail=1
fi
exit $fail
