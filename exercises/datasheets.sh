#!/usr/bin/env bash
# The datasheets mission's exercise (mission #1711, agni issue 2524). It walks RP Micro's RP2040, U1
# on agni-samples' boards/rp-micro, from a check blocked on its datasheet to a judged one, over the
# RP2040 datasheet agni-samples pins by URL and sha256 (remote/datasheets.pin). Nothing it reads is
# committed: `make samples-oracle` fetches the board and the PDF.
#
#   0  fixture sanity: the board reads with U1 as RP2040, and the PDF is the pinned one
#   1  blocked: a review lists U1 as unmet, NEEDS_PERSON, naming its datasheet
#   2  proposed: ProposeCandidates offers Table 643's IOVDD row, cited to its cell
#   3  confirmed: a person accepts the row and publishes it, by the SaveDraft and PublishDraft calls
#      the workbench's Accept and Publish make (agni issue 261)
#   4  judged: the same review judges U1, and its IOVDD pins pass against 3.63 V
#
# It runs agnids over a corpus it builds under EXERCISE_OUT: an index.yaml listing the PDF for RP2040,
# the doc-IR of pages 590 to 592 (pdf2doc --pages, needs docling: make setup), and no published spec.
# agni serve reads it with --datasheets, and the review goes to agni serve with --remote, as a team
# runs it. A step whose ticket is open prints WAIT #N, and FAIL once GitHub reports it closed. The
# exercise exits 1 on any FAIL. It writes only under EXERCISE_OUT.
#
# KEEP=1 leaves agni serve and agnids running at the end and prints where, so the judged board can be
# opened in the viewer and the workbench, as for a demo or a screenshot (agni issue 762).
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
agni=${AGNI:-$root/bin/agni}
agnids=${AGNIDS:-$root/bin/agnids}
py=${PDF2DOC_PY:-python3}
out=${EXERCISE_OUT:-/tmp/agni-exercise}/datasheets
dport=${EXERCISE_DS_PORT:-18692}
aport=${EXERCISE_PORT:-18693}
dsurl=http://127.0.0.1:$dport
url=http://127.0.0.1:$aport

boards=$root/tools/samples/boards
sheets=$root/tools/samples/remote/datasheets
pdfrel=rp2040/RP-008371-DS-2-rp2040-datasheet.pdf
pdfsum=a4c31537d6052d2b83a12c0d550b1e0a172ca12a342d3dee40d8d03416028b4d
doc=mount://ds/$pdfrel

rm -rf "$out"
mkdir -p "$out"
corpus=$out/corpus
mkdir -p "$corpus"

closed=" "
if command -v gh >/dev/null 2>&1; then
  # The tickets a step waits on. None is left since #261 closed.
  for n in ; do
    [ "$(gh issue view "$n" --repo panyam/agni --json state -q .state 2>/dev/null)" = CLOSED ] && closed+="$n "
  done
else
  echo "no gh on the PATH, so every WAIT stands"
fi
fail=0
rows=()
step() { printf '\n== %s. %s\n' "$1" "$2"; cur=$1; }
row() { rows+=("$(printf '%-4s %s' "$cur" "$*")"); echo "$*"; }
pass() { row "PASS: $*"; }
no() { row "FAIL: $*"; fail=1; }
waits() {
  local tickets=$1 n open=()
  shift
  for n in $tickets; do [[ $closed == *" $n "* ]] || open+=("#$n"); done
  if [ ${#open[@]} -gt 0 ]; then row "WAIT ${open[*]}: $*"; else no "$* (#${tickets// /, #} closed, so this step has to pass)"; fi
}
summary() {
  printf '\n== datasheets exercise\n' | tee "$out/datasheets.md"
  printf '%s\n' "${rows[@]}" | tee -a "$out/datasheets.md"
}

pids=()
stop() { for p in "${pids[@]}"; do kill "$p" 2>/dev/null || true; done; }
trap '[ "${KEEP:-}" = 1 ] || stop' EXIT
wait_up() {
  for _ in $(seq 1 150); do
    curl -fs -o /dev/null "$1/healthz" && return 0
    sleep 0.2
  done
  return 1
}

# json reads one value out of a JSON file with a Python expression over `d`.
json() { python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); print(eval(sys.argv[2]))' "$1" "$2"; }

review() {
  "$agni" review mount://boards/rp-micro --mount "boards=$boards" --remote "$url" --checklist "$out/checklist.yaml" \
    --format json -o "$1" >"$1.log" 2>&1
}

cat >"$out/checklist.yaml" <<'EOF'
name: datasheets exercise
areas:
  - name: Power
    items:
      - id: abs
        title: no part is operated above its absolute-maximum supply voltage
        rule: supply-exceeds-abs-max
EOF

step 0 "fixture sanity"
if [ ! -f "$boards/rp-micro/design.yaml" ] || [ ! -f "$sheets/$pdfrel" ]; then
  no "rp-micro or the RP2040 datasheet is missing; run make samples-oracle"
  summary; exit 1
fi
got=$(shasum -a 256 "$sheets/$pdfrel" | cut -d' ' -f1)
[ "$got" = "$pdfsum" ] && pass "the RP2040 datasheet is the pinned RP-008371-DS-2" || no "the RP2040 datasheet hashes $got, not the pinned $pdfsum"
if "$agni" check "$boards/rp-micro" --format json -o "$out/check.json" >"$out/check.log" 2>&1; then
  pass "rp-micro reads through its design.yaml, BOM included"
else
  no "rp-micro does not read through its design.yaml (see $out/check.log)"
fi
if ! "$py" -c 'import docling' 2>/dev/null; then
  no "no docling for $py, so the datasheet cannot be decomposed; run make setup"
  summary; exit 1
fi

# The corpus: the listing names the datasheet for RP2040, the doc-IR sits where agnids keeps what it
# derives (derived/<sha256 of the PDF>/doc.txtpb), and nothing is published.
cat >"$corpus/index.yaml" <<EOF
documents:
  - pdf: "$pdfrel"
    vendor: raspberrypi
    kind: datasheet
    revised: "RP-008371-DS-2"
    title: "RP2040 Datasheet"
    source_url: "https://pip-assets.raspberrypi.com/categories/814-rp2040/documents/RP-008371-DS-2-rp2040-datasheet.pdf"
    covers: [RP2040]
    variants: [RP2040]
EOF
mkdir -p "$corpus/derived/$pdfsum"
"$py" "$root/datasheet/tools/pdf2doc/pdf2doc.py" "$sheets/$pdfrel" --pages 590-592 \
  -o "$corpus/derived/$pdfsum/doc.txtpb" >"$out/pdf2doc.log" 2>&1 || { no "pdf2doc failed (see $out/pdf2doc.log)"; summary; exit 1; }

(cd "$out" && exec "$agnids" serve --addr "127.0.0.1:$dport" --corpus "$corpus" \
  --recipes "$root/exercises/datasheets/recipes" --mount "ds=$sheets" --documents-mount ds) >"$out/agnids.log" 2>&1 &
pids+=($!)
wait_up "$dsurl" || { no "agnids did not answer at $dsurl (see $out/agnids.log)"; summary; exit 1; }
(cd "$out" && exec "$agni" serve --addr "127.0.0.1:$aport" --mount "boards=$boards" --datasheets "$dsurl") >"$out/serve.log" 2>&1 &
pids+=($!)
wait_up "$url" || { no "agni serve did not answer at $url (see $out/serve.log)"; summary; exit 1; }

step 1 "blocked: the review names U1's datasheet"
if review "$out/review-1.json"; then
  u1=$(json "$out/review-1.json" '[u for a in d["results"]["areas"] for i in a["items"] for u in i.get("unmet",[]) if u.get("mpn")=="RP2040"]')
  echo "U1's unmet entries: $u1"
  if [[ $u1 == *NEEDS_PERSON* && $u1 == *"$doc"* ]]; then
    pass "U1 (RP2040) is unmet, NEEDS_PERSON, naming $doc"
  else
    no "U1 is not listed as NEEDS_PERSON naming $doc (see $out/review-1.json)"
  fi
else
  no "the review failed (see $out/review-1.json.log)"
fi

step 2 "proposed: a cited IOVDD row"
curl -fsS -H 'Content-Type: application/json' \
  -d "{\"uri\":\"$doc\",\"mpn\":\"RP2040\",\"symbol\":\"IOVDD\",\"docRef\":\"ds\"}" \
  "$dsurl/agni.v1.dsapi.DatasheetService/ProposeCandidates" >"$out/propose.json" 2>"$out/propose.log" || true
cand=$(json "$out/propose.json" '[c for c in d.get("candidates",[]) if c["parameter"].get("value",{}).get("max")==3.63]' 2>/dev/null || echo "[]")
if [[ $cand == *"'quote': '3.63'"* && $cand == *"'page': 591"* ]]; then
  pass "Table 643's IOVDD row, maximum 3.63 V, cited on page 591 and quoting \"3.63\""
else
  no "no IOVDD candidate with maximum 3.63 V cited on page 591 (see $out/propose.json)"
fi

step 3 "confirmed: a person accepts the row and publishes it"
# The workbench's Accept, by its rpcs (acceptedParameter in datasheet/web/src/bank.ts). The candidate's
# row keeps the proposer's method and confidence. The person names its condition (TA over the
# operating range, so unconditional), and their verification pins the datasheet's revision.
python3 -I - "$out/propose.json" "$out/draft.json" "$doc" "$pdfsum" <<'EOF'
import datetime, json, sys
prop, dst, doc, sha = sys.argv[1:5]
cand = next(c for c in json.load(open(prop)).get("candidates", [])
            if c["parameter"].get("value", {}).get("max") == 3.63)
row = cand["parameter"]
row.setdefault("name", row["symbol"])
row.setdefault("attributes", {})["region"] = cand["candidate"]["citation"]["regionId"]
row["conditionCoverage"] = "CONDITION_COVERAGE_UNCONDITIONAL"
title = "RP2040 Datasheet, RP-008371-DS-2"
row["verification"] = {"by": "datasheets-exercise", "docContentHash": "sha256:" + sha, "docRevision": title,
                       "at": datetime.date.today().isoformat()}
spec = {"mpn": "RP2040", "manufacturer": "Raspberry Pi Ltd",
        "docs": [{"id": "ds", "title": title, "vendor": "Raspberry Pi Ltd",
                  "locator": doc, "contentHash": "sha256:" + sha}],
        "parameters": [row]}
json.dump({"draft": {"mpn": "RP2040", "spec": spec, "documentUris": [doc]}, "baseVersion": ""}, open(dst, "w"))
EOF
if curl -fsS -H 'Content-Type: application/json' -d @"$out/draft.json" \
     "$dsurl/agni.v1.dsapi.DatasheetService/SaveDraft" >"$out/save.json" 2>"$out/save.log" &&
   curl -fsS -H 'Content-Type: application/json' -d '{"mpn":"RP2040"}' \
     "$dsurl/agni.v1.dsapi.DatasheetService/PublishDraft" >"$out/publish.json" 2>"$out/publish.log"; then
  published=$(json "$out/publish.json" 'd.get("published", False)' 2>/dev/null || echo False)
  if [[ $published == True ]]; then
    pass "RP2040's IOVDD row published, verified, keeping the proposer's method"
  else
    no "PublishDraft refused the accepted row (see $out/publish.json)"
  fi
else
  no "saving or publishing the confirmed row failed (see $out/save.json, $out/publish.json)"
fi

step 4 "judged: U1's IOVDD pins pass against 3.63 V"
# agni serve re-checks the corpus generation every 5 s.
judged=
for _ in $(seq 1 10); do
  sleep 2
  review "$out/review-4.json" || continue
  # The item's outcome, U1's passing pins, and any U1 pin left unjudged for want of a datasheet value.
  # U1's exposed pad is typed power_in on GND, which states no voltage, so it is rightly not judged.
  judged=$(json "$out/review-4.json" '(lambda vs, items: "%s %d %d" % (items[0]["outcome"], sum(v["outcome"]=="OUTCOME_PASS" for v in vs), sum(v["outcome"]=="OUTCOME_FAIL" or "datasheet" in v.get("reason","") for v in vs)))([v for a in d["results"]["areas"] for i in a["items"] for v in i.get("verdictOutcomes",[]) if "(pin:U1." in v["id"]], [i for a in d["results"]["areas"] for i in a["items"]])')
  [[ $judged == "pass "* ]] && break
done
read -r outcome passed lacking <<<"${judged:-none 0 0}"
if [ "$outcome" = pass ] && [ "$passed" -gt 0 ] && [ "$lacking" -eq 0 ]; then
  pass "the item passes, and $passed of U1's supply pins pass against IOVDD's 3.63 V"
else
  no "U1 is not judged (item $outcome, $passed pins pass, $lacking fail or lack a datasheet value; see $out/review-4.json)"
fi

summary
if [ "${KEEP:-}" = 1 ]; then
  printf '\nKEEP=1: agni serve is at %s, with the board as mount://boards/rp-micro, and the workbench\n' "$url"
  printf 'is at %s. Stop them with: kill %s\n' "$dsurl" "${pids[*]}"
fi
exit $fail
