#!/usr/bin/env bash
# The datasheet work list across stored boards (mission #1711, agni issue 2578). A team keeps
# Antmicro's Jetson baseboard on a server as two revisions of one series, rev 1.1.0 and rev 1.1.3,
# and seeds its corpus by hand. ListDatasheetWork lists the parts the boards need facts for, read as
# Connect JSON the way the workbench page reads it.
#
#   0  fixture sanity: both revisions in tools/samples, a corpus folder with the project's specs, and
#      agni serve over a store, uploads and an answers store in EXERCISE_OUT
#   1  push rev 1.1.0, then rev 1.1.3 into its series
#   2  the list: rev 1.1.3's SiC437 regulator, SIC437AED-T1-GE3, placed by rev 1.1.3 alone and
#      blocking supply-exceeds-abs-max; rev 1.1.0's SIC431AED-T1-GE3 is not listed
#   3  all_revisions: SIC431AED-T1-GE3 placed by rev 1.1.0, and a part both place names both
#   4  publish a spec for SIC437AED-T1-GE3 to the corpus: it leaves the list with no push
#
# It needs make samples-oracle samples-revisions, writes only under EXERCISE_OUT, and takes
# EXERCISE_WORK_PORT.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
agni=${AGNI:-$root/bin/agni}
agnids=${AGNIDS:-$root/bin/agnids}
out=${EXERCISE_OUT:-/tmp/agni-exercise}/datasheet-work
port=${EXERCISE_WORK_PORT:-9502}
url=http://127.0.0.1:$port
rev0=$root/tools/samples/boards/jetson-agx-thor-baseboard
rev3=$root/tools/samples/revisions/jetson-agx-thor-baseboard-1.1.3

rm -rf "$out"
mkdir -p "$out/store" "$out/uploads" "$out/answers"
fail=0
rows=()
step() { printf '\n== %s. %s\n' "$1" "$2"; cur=$1; }
row() { rows+=("$(printf '%-4s %s' "$cur" "$*")"); echo "$*"; }
pass() { row "PASS: $*"; }
no() { row "FAIL: $*"; fail=1; }
summary() {
  printf '\n== datasheet-work exercise\n' | tee "$out/datasheet-work.md"
  printf '%s\n' "${rows[@]}" | tee -a "$out/datasheet-work.md"
}
pids=()
stop() { for p in "${pids[@]}"; do kill "$p" 2>/dev/null || true; done; }
trap 'stop' EXIT
# placed FILE MPN prints the designs the list says place MPN, comma-joined, or "absent".
placed() {
  python3 -I -c '
import json, sys
items = json.load(open(sys.argv[1])).get("items", [])
hit = [i for i in items if i["mpn"] == sys.argv[2]]
print(",".join(d["name"] for d in hit[0]["designs"]) if hit else "absent")' "$1" "$2"
}
blocks() {
  python3 -I -c '
import json, sys
items = json.load(open(sys.argv[1])).get("items", [])
hit = [i for i in items if i["mpn"] == sys.argv[2]]
print(",".join(hit[0].get("blocked", [])) if hit else "")' "$1" "$2"
}
work() { curl -fsS -X POST -H 'Content-Type: application/json' -d "$1" "$url/agni.v1.webapi.DesignService/ListDatasheetWork" >"$2"; }

step 0 "fixture sanity"
if [ ! -d "$rev0" ] || [ ! -d "$rev3" ]; then
  no "Jetson rev 1.1.0 or 1.1.3 is missing from tools/samples; run make samples-oracle samples-revisions"
  summary
  exit 1
fi
cp -R "$root/examples/jetson-project" "$out/project"
for v in jetson:"$rev0" jetson-1.1.3:"$rev3"; do
  dir=${v%%:*} src=${v#*:}
  for f in "$src"/*; do [ "$(basename "$f")" = design.yaml ] || cp -R "$f" "$out/project/boards/$dir/"; done
done
mkdir -p "$out/corpus"
cp "$root"/examples/jetson-project/params/*.textproto "$out/corpus/"
"$agnids" index "$out/corpus" >"$out/index.log" 2>&1
(cd "$out" && exec "$agni" serve --addr "127.0.0.1:$port" --store "file://$out/store" --uploads "file://$out/uploads" \
  --answers-store "file://$out/answers" --datasheets "$out/corpus") >"$out/serve.log" 2>&1 &
pids+=($!)
for _ in $(seq 1 300); do curl -fs -o /dev/null "$url/readyz" && break; sleep 0.2; done
if curl -fs -o /dev/null "$url/readyz"; then
  pass "both revisions present, a corpus of $(ls "$out"/corpus/*.textproto | wc -l | tr -d ' ') specs, and agni serve at $url"
else
  no "agni serve did not answer at $url; see $out/serve.log"
  summary
  exit 1
fi

step 1 "push rev 1.1.0, then rev 1.1.3 into its series"
"$agni" designs push "$out/project/boards/jetson" --remote "$url" --id jetson-1-1-0 --yes >"$out/push0.log" 2>&1
series=$(curl -fsS -X POST -H 'Content-Type: application/json' -d '{"name":"designs/jetson-1-1-0"}' \
  "$url/agni.v1.webapi.DesignService/GetDesign" | python3 -I -c 'import json,sys; print(json.load(sys.stdin)["series"])')
"$agni" designs push "$out/project/boards/jetson-1.1.3" --remote "$url" --id jetson-1-1-3 --series "$series" --yes >"$out/push3.log" 2>&1
rev=$(curl -fsS -X POST -H 'Content-Type: application/json' -d '{"name":"designs/jetson-1-1-3"}' \
  "$url/agni.v1.webapi.DesignService/GetDesign" | python3 -I -c 'import json,sys; print(json.load(sys.stdin).get("revision", 0))')
if [ "$rev" = 2 ]; then
  pass "rev 1.1.3 is revision 2 of $series"
else
  no "rev 1.1.3 is revision $rev of $series, want 2; see $out/push3.log"
fi

step 2 "the latest revision's list"
work '{}' "$out/latest.json"
got=$(placed "$out/latest.json" SIC437AED-T1-GE3)
if [ "$got" = designs/jetson-1-1-3 ] && [[ ",$(blocks "$out/latest.json" SIC437AED-T1-GE3)," == *,supply-exceeds-abs-max,* ]]; then
  pass "SIC437AED-T1-GE3 is placed by $got and blocks $(blocks "$out/latest.json" SIC437AED-T1-GE3)"
else
  no "SIC437AED-T1-GE3 is placed by $got, blocking $(blocks "$out/latest.json" SIC437AED-T1-GE3); want designs/jetson-1-1-3 and supply-exceeds-abs-max"
fi
got=$(placed "$out/latest.json" SIC431AED-T1-GE3)
if [ "$got" = absent ]; then
  pass "rev 1.1.0's SIC431AED-T1-GE3 is not listed"
else
  no "SIC431AED-T1-GE3 is placed by $got; want it left out with rev 1.1.0"
fi

step 3 "every revision"
work '{"allRevisions":true}' "$out/all.json"
got=$(placed "$out/all.json" SIC431AED-T1-GE3)
both=$(placed "$out/all.json" TPS564247DRLR)
if [ "$got" = designs/jetson-1-1-0 ] && [ "$both" = designs/jetson-1-1-0,designs/jetson-1-1-3 ]; then
  pass "SIC431AED-T1-GE3 is placed by $got, and TPS564247DRLR by $both"
else
  no "SIC431AED-T1-GE3 is placed by $got and TPS564247DRLR by $both; want rev 1.1.0, and both revisions"
fi

step 4 "publish a spec for SIC437AED-T1-GE3"
printf 'mpn: "SIC437AED-T1-GE3"\nmanufacturer: "Vishay Siliconix"\n' >"$out/corpus/sic437aed.textproto"
"$agnids" index "$out/corpus" >>"$out/index.log" 2>&1
got=present
for _ in $(seq 1 60); do
  work '{}' "$out/published.json"
  got=$(placed "$out/published.json" SIC437AED-T1-GE3)
  [ "$got" = absent ] && break
  sleep 0.5
done
if [ "$got" = absent ]; then
  pass "SIC437AED-T1-GE3 left the list, with no push"
else
  no "SIC437AED-T1-GE3 is still placed by $got 30s after its spec was published"
fi

summary
exit "$fail"
