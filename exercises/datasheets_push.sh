#!/usr/bin/env bash
# Pushing a datasheet as per-page parts (mission #1711, agni issue 2577). A person pushes a PDF to
# agnids with `agnids push`, which reads it with pdf2doc on their machine and sends one part per
# page. It reads the pages back by name and by hash, removes the PDF's blob as a team that may not
# keep it would, and reads the pages again.
#
#   0  fixture sanity: a synthetic PDF of 45 pages, and agnids serve over a store, uploads and an
#      answers store in EXERCISE_OUT
#   1  push --no-pdf: 45 pages read in runs of 20, 45 parts sent, the record says the PDF isn't kept
#   2  push again with the PDF: no part sent, the PDF sent
#   3  push a third time: nothing sent
#   4  find it by an ordering code, and read page 23 by its name and its part
#   5  remove the PDF's blob: the PDF answers 404, and every page is still served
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
push() { "$agnids" push "$out/SYNTH0104.pdf" --remote "$url" --pdf2doc "$pdf2doc" --mpn SYNTH0104PWR --cover SYNTH0104 \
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

step 1 "push --no-pdf"
push --no-pdf >"$out/push1.out" 2>"$out/push1.err"
cat "$out/push1.err" "$out/push1.out"
if grep -q "read 20 of 45 pages" "$out/push1.err" && grep -q "pushed: 45 pages, 45 parts sent, 0 the server held, PDF sent: false" "$out/push1.err" &&
  grep -q "PDF stored: false" "$out/push1.out"; then
  pass "45 pages read in runs of 20, 45 parts sent, and the record keeps no PDF"
else
  no "the first push reported otherwise"
fi

step 2 "push again with the PDF"
push >"$out/push2.out" 2>"$out/push2.err"
cat "$out/push2.err"
if grep -q "pushed: 45 pages, 0 parts sent, 45 the server held, PDF sent: true" "$out/push2.err"; then
  pass "no part sent, and the PDF sent"
else
  no "the second push sent parts, or no PDF"
fi

step 3 "push a third time"
push >"$out/push3.out" 2>"$out/push3.err"
cat "$out/push3.err"
if grep -q "pushed: 45 pages, 0 parts sent, 45 the server held, PDF sent: false" "$out/push3.err"; then
  pass "nothing sent"
else
  no "the third push sent something"
fi

step 4 "find it and read a page"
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

step 5 "remove the PDF's blob"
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
