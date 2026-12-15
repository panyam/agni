#!/usr/bin/env bash
# Keeping a datasheet as per-page parts (mission #1711, agni issue 2577). A person creates a datasheet
# on agnids from a PDF, then pushes its pages with `agnids push`, which reads them with pdf2doc on
# their machine and sends one part per page. Two pushes of disjoint ranges run at once. It reads the
# pages back by name and by hash, removes the PDF's blob as a team that may not keep it would, and
# reads the pages again.
#
#   0  fixture sanity: a synthetic PDF of 45 pages, and agnids serve over a store, uploads and an
#      answers store in EXERCISE_OUT
#   1  push before create: refused, since push never creates
#   2  create: the datasheet's URL, 0 of 45 pages read, the PDF stored; creating again prints the same
#   3  two pushes at once, pages 1-20 and 30-45: both land, 36 of 45 pages read, listed in page order
#      with 21-29 not read yet
#   4  push 21-29: the gap fills, 45 of 45 pages read
#   5  push every page again: nothing sent, every page unchanged
#   6  find it by an ordering code, and read page 23 by its name and its part
#   7  remove the PDF's blob: the PDF answers 404, and every page is still served
#
# The PDF is made by datasheets_push.py, and so is the doc-IR, by a pdf2doc stand-in, so the
# exercise needs no download and no docling. PDF2DOC runs the real one, such as
# "python3 datasheet/tools/pdf2doc/pdf2doc.py" after make setup. It writes only under EXERCISE_OUT,
# and takes EXERCISE_DS_PORT.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
agnids=${AGNIDS:-$root/bin/agnids}
out=${EXERCISE_OUT:-/tmp/agni-exercise}/datasheets-push
port=${EXERCISE_DS_PORT:-9491}
url=http://127.0.0.1:$port
helper=$root/exercises/datasheets_push.py
pdf2doc=${PDF2DOC:-python3 -I $helper pdf2doc}

rm -rf "$out"
mkdir -p "$out/store" "$out/uploads" "$out/answers"
fail=0
rows=()
step() { printf '\n== %s. %s\n' "$1" "$2"; cur=$1; }
row() { rows+=("$(printf '%-4s %s' "$cur" "$*")"); echo "$*"; }
pass() { row "PASS: $*"; }
no() { row "FAIL: $*"; fail=1; }
summary() {
  printf '\n== datasheets-push exercise\n' | tee "$out/datasheets-push.md"
  printf '%s\n' "${rows[@]}" | tee -a "$out/datasheets-push.md"
}
pids=()
stop() { for p in "${pids[@]}"; do kill "$p" 2>/dev/null || true; done; }
trap 'stop' EXIT
json() { python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); print(eval(sys.argv[2]))' "$1" "$2"; }
rpc() { curl -fsS -X POST -H 'Content-Type: application/json' -d "$2" "$url/datasheets/api/agni.v1.dsapi.DatasheetStoreService/$1"; }
create() { "$agnids" datasheets create "$out/SYNTH0104.pdf" --remote "$url" --mpn SYNTH0104PWR --cover SYNTH0104 \
  --maker "Example Semiconductor" --source-url https://example.com/synth0104.pdf "$@"; }

step 0 "fixture sanity"
python3 -I "$helper" pdf "$out/SYNTH0104.pdf" 45
sum=$(shasum -a 256 "$out/SYNTH0104.pdf" | cut -d' ' -f1)
"$agnids" serve --addr "127.0.0.1:$port" --web-dir "" --store "file://$out/store" --uploads "file://$out/uploads" \
  --answers-store "file://$out/answers" >"$out/agnids.log" 2>&1 &
pids+=($!)
for _ in $(seq 1 150); do curl -fs -o /dev/null "$url/healthz" && break; sleep 0.2; done
if curl -fs -o /dev/null "$url/healthz" && [ -n "$sum" ]; then
  pass "a 45-page PDF, sha256 ${sum:0:12}..., and agnids serve at $url"
else
  no "agnids serve did not come up (see $out/agnids.log)"
  summary
  exit 1
fi
name=datasheets/$sum
dsurl=$url/$name
push() { "$agnids" push "$dsurl" "$out/SYNTH0104.pdf" --remote "$url" --pdf2doc "$pdf2doc" "$@"; }

step 1 "push before create"
if push >"$out/push0.out" 2>"$out/push0.err"; then
  no "a push before the create was taken"
elif grep -q "not_found" "$out/push0.err"; then
  pass "refused: $(tail -1 "$out/push0.err" | cut -c1-90)"
else
  no "the push failed otherwise (see $out/push0.err)"
fi

step 2 "create"
create >"$out/create.out" 2>"$out/create.err"
create >"$out/create2.out" 2>&1
cat "$out/create.out"
if [ "$(head -1 "$out/create.out")" = "$dsurl" ] && grep -q "0 of 45 pages read, PDF stored: true" "$out/create.out" &&
  [ "$(head -1 "$out/create2.out")" = "$dsurl" ]; then
  pass "created at $dsurl with its PDF, and the same URL again"
else
  no "create printed otherwise"
fi

step 3 "two pushes at once, leaving a gap"
push --pages 1-20 >"$out/push1.out" 2>"$out/push1.err" &
p1=$!
push --pages 30-45 >"$out/push2.out" 2>"$out/push2.err" &
p2=$!
ok=1
wait "$p1" || ok=0
wait "$p2" || ok=0
tail -1 "$out/push1.err"
tail -1 "$out/push2.err"
cat "$out/push2.out"
rpc GetDatasheet "{\"name\":\"$name\"}" >"$out/datasheet.json"
rpc ListDatasheetPages "{\"parent\":\"$name\"}" >"$out/pages-gap.json"
present=$(json "$out/datasheet.json" 'd.get("pagesPresent", 0)')
order=$(json "$out/pages-gap.json" '",".join(str(p["number"]) for p in d["pages"])')
want=$(python3 -I -c 'print(",".join(str(n) for n in list(range(1, 21)) + list(range(30, 46))))')
echo "pages present: $present; listed: $order"
if [ "$ok" = 1 ] && grep -q "pushed 20 pages: 20 parts sent" "$out/push1.err" && grep -q "pushed 16 pages: 16 parts sent" "$out/push2.err" &&
  [ "$present" = 36 ] && [ "$order" = "$want" ]; then
  pass "pages 1-20 and 30-45 landed at once: 36 of 45 pages, listed in order, 21-29 not read yet"
else
  no "the parallel pushes answered otherwise, with $present pages present"
fi

step 4 "fill the gap"
push --pages 21-29 >"$out/push-gap.out" 2>"$out/push-gap.err"
tail -1 "$out/push-gap.err"
cat "$out/push-gap.out"
if grep -q "pushed 9 pages: 9 parts sent" "$out/push-gap.err" && grep -q "45 of 45 pages read" "$out/push-gap.out"; then
  pass "pages 21-29 filled the gap: 45 of 45 pages"
else
  no "the gap push answered otherwise"
fi

step 5 "push every page again"
push >"$out/push3.out" 2>"$out/push3.err"
tail -1 "$out/push3.err"
if grep -q "pushed 45 pages: 0 parts sent, 45 the server held; 0 pages recorded, 45 unchanged, 0 kept" "$out/push3.err"; then
  pass "nothing sent, every page unchanged"
else
  no "the push sent or changed something"
fi

step 6 "find it and read a page"
rpc ListDatasheets '{"filter":"part = \"synth0104pwr\""}' >"$out/list.json"
rpc GetDatasheetPage "{\"name\":\"$name/pages/23\"}" >"$out/page23.json"
found=$(json "$out/list.json" 'len(d.get("datasheets", []))')
raw=$(json "$out/page23.json" 'd["rawUri"]')
loc=$(curl -fsS -o /dev/null -w '%{http_code} %{redirect_url}' "$url/datasheets/pushed/$sum/pages/23/raw")
code=$(curl -fsS -o "$out/page23.bin" -w '%{http_code}' "$url$raw")
echo "listed $found; page 23 raw redirects: $loc; part: $code, $(wc -c <"$out/page23.bin") bytes"
if [ "$found" = 1 ] && [ "$loc" = "302 $url$raw" ] && [ "$code" = 200 ] && grep -q "SYNTH0104 page 23" "$out/page23.bin"; then
  pass "found by SYNTH0104PWR, and page 23 read by its name and by its part"
else
  no "the datasheet or its page 23 did not read back"
fi

step 7 "remove the PDF's blob"
pdfcode=$(curl -s -o /dev/null -w '%{http_code}' "$url/datasheets/pushed/$sum/pdf")
# The uploads keep a blob at blobs/sha256/<first two hex digits>/<the rest>.
blob=$(find "$out/uploads/blobs" -type f -path "*/${sum:0:2}/${sum:2}" | head -1)
if [ -n "$blob" ]; then rm "$blob"; fi
gone=$(curl -s -o /dev/null -w '%{http_code}' "$url/datasheets/pushed/$sum/pdf")
rpc ListDatasheetPages "{\"parent\":\"$name\"}" >"$out/pages.json"
served=0
for raw in $(json "$out/pages.json" '" ".join(p["rawUri"] for p in d["pages"])'); do
  [ "$(curl -s -o /dev/null -w '%{http_code}' "$url$raw")" = 200 ] && served=$((served + 1))
done
echo "PDF before: $pdfcode, after: $gone; pages served: $served of 45"
if [ "$pdfcode" = 200 ] && [ -n "$blob" ] && [ "$gone" = 404 ] && [ "$served" = 45 ]; then
  pass "the PDF went, and all 45 pages are still served"
else
  no "the PDF or the pages answered otherwise"
fi

summary
exit $fail
