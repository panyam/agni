#!/usr/bin/env bash
# The properties mission's exercise (agni issues 2409 and 2410). It walks the mission's seven steps
# over examples/properties-project, one synthetic board in three revisions, and prints a step table.
#
#   rev-1   PMIC_IO_1V8 is a 1.8 V rail from U3, SYN-LDO-1V8.
#   rev-2   U3 is SYN-LDO-3V0, and its net is renamed BLAH_3V0.
#   rev-2b  U3 is SYN-LDO-3V0, and its net keeps the name PMIC_IO_1V8.
#
# The first row, fixture sanity, checks only what the mission's tickets do not change: each revision
# reads and holds its nets, today's lexicon finds a rail, and agni check runs on rev 1. A bad fixture
# fails there and nowhere else. Steps 1 to 7 ask for what the mission builds. A step whose tickets
# are open prints WAIT #N and what is missing. Once GitHub reports every ticket of a step closed, the
# same step has to pass, and a failure prints FAIL. Without gh every wait stands. The exercise exits
# 1 on any FAIL. It writes only under EXERCISE_OUT.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
agni=${AGNI:-$root/bin/agni}
case $agni in /*) ;; *) agni=$PWD/$agni ;; esac
out=${EXERCISE_OUT:-/tmp/agni-exercise}/properties
project=$root/examples/properties-project
rev1=$project/boards/rev-1
rev2=$project/boards/rev-2
rev2b=$project/boards/rev-2b

rm -rf "$out"
mkdir -p "$out"

# The tickets the steps wait on, and which of them GitHub reports closed.
closed=" "
if command -v gh >/dev/null 2>&1; then
  for n in 2414 2415 2416 2417 2418 2420 2423 2424 2425; do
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

# waits reports a step that fails while tickets $1 (space-separated) are open: WAIT while any is
# open, FAIL once all are closed.
waits() {
  local tickets=$1 n open=()
  shift
  for n in $tickets; do [[ $closed == *" $n "* ]] || open+=("#$n"); done
  if [ ${#open[@]} -gt 0 ]; then
    row "WAIT ${open[*]}: $*"
  else
    no "$* (#${tickets// /, #} closed, so this step has to pass)"
  fi
}

# first_line prints the first line of file $2 that matches pattern $1, or "nothing".
first_line() { grep -m1 -E "$1" "$2" 2>/dev/null | sed 's/^ *//' || echo nothing; }

step 0 "fixture sanity"
# Each revision reads, and each net the steps name is in it.
bad=()
for spec in "rev-1:PMIC_CORE_3V3 VBAT 12V_FB 3V3_FB 12V_SW PMIC_IO_1V8" \
  "rev-2:PMIC_CORE_3V3 VBAT 12V_FB BLAH_3V0" "rev-2b:PMIC_CORE_3V3 VBAT 12V_FB PMIC_IO_1V8"; do
  rev=${spec%%:*}
  "$agni" stats "$project/boards/$rev" >"$out/stats-$rev.txt" 2>&1 || bad+=("$rev does not read")
  for net in ${spec#*:}; do
    "$agni" lexicon "$project/boards/$rev" --net "$net" >"$out/lexicon-$rev-$net.txt" 2>&1 || bad+=("$rev has no net $net")
  done
done
grep -q '^  rail' "$out/lexicon-rev-1-PMIC_CORE_3V3.txt" 2>/dev/null || bad+=("agni lexicon gives PMIC_CORE_3V3 no rail role")
"$agni" check "$rev1" >"$out/check-rev-1.txt" 2>&1 || bad+=("agni check does not run on rev 1")
if [ ${#bad[@]} = 0 ]; then
  pass "the three revisions read and hold their nets, PMIC_CORE_3V3 is a rail, and agni check runs on rev 1"
else
  no "$(IFS=';'; echo "${bad[*]}")"
fi

step 1 "agni explain lists every claim on three rails of rev 1, each with its source"
# PMIC_CORE_3V3 has a voltage token, an intent row and a buck, U2, seeded in params/. U2 drives it from
# SW through L2, and its feedback reads it through R3. VBAT has no token. PMIC_IO_1V8 has a token, an
# intent row and U3.
explained=1
for net in PMIC_CORE_3V3 VBAT PMIC_IO_1V8; do
  "$agni" explain "$rev1" --net "$net" >"$out/explain-$net.txt" 2>&1 || explained=0
done
if [ "$explained" = 0 ]; then
  no "agni explain failed: $(head -1 "$out/explain-VBAT.txt")"
elif ! grep -q 'declared *intent:VBAT' "$out/explain-VBAT.txt"; then
  no "agni explain lists no declared claim on VBAT. See $out/explain-VBAT.txt"
elif ! grep -q 'datasheet:SYN-LDO-1V8' "$out/explain-PMIC_IO_1V8.txt"; then
  no "agni explain lists no datasheet claim from U3, SYN-LDO-1V8, on PMIC_IO_1V8. See $out/explain-PMIC_IO_1V8.txt"
elif ! grep -q 'volts .*datasheet:SYN-BUCK-3V3' "$out/explain-PMIC_CORE_3V3.txt"; then
  no "agni explain lists no datasheet volts claim from U2, SYN-BUCK-3V3, on PMIC_CORE_3V3. See $out/explain-PMIC_CORE_3V3.txt"
else
  pass "agni explain lists the name, intent and datasheet claims, in $out/explain-*.txt"
fi

step 2 "rev 2 renames PMIC_IO_1V8 to BLAH_3V0 at 3.0 V, and selector-keyed intent reports the move"
"$agni" check "$rev2" --format json -o "$out/check-rev-2.json" >"$out/check-rev-2.log" 2>&1 || true
"$agni" check "$rev2" >"$out/check-rev-2.txt" 2>&1 || true
if grep -q 'not present on the design' "$out/check-rev-2.txt"; then
  waits 2416 "intent is keyed by name, so today's check says $(first_line 'not present' "$out/check-rev-2.txt")"
elif grep -q 'BLAH_3V0' "$out/check-rev-2.txt" && grep -q '1\.8' "$out/check-rev-2.txt" && grep -q '3\.0\|3V0' "$out/check-rev-2.txt"; then
  pass "$(first_line 'BLAH_3V0' "$out/check-rev-2.txt")"
else
  waits 2416 "no finding on rev 2 reports the IO rail moving from 1.8 V to 3.0 V. See $out/check-rev-2.txt"
fi

step 3 "rev 2b keeps the name PMIC_IO_1V8 on a 3.0 V regulator, and name against derived fails"
"$agni" check "$rev2b" >"$out/check-rev-2b.txt" 2>&1 || true
if grep -q '3\.0\|SYN-LDO-3V0' <<<"$(grep -E 'PMIC_IO_1V8' "$out/check-rev-2b.txt" || true)"; then
  pass "$(grep -m1 -E 'PMIC_IO_1V8' "$out/check-rev-2b.txt" | sed 's/^ *//')"
else
  waits "2417 2418" "today's check reports nothing on PMIC_IO_1V8, since its name and its intent agree on 1.8 V and nothing reads U3's datasheet"
fi

step 4 "a rail pattern that overlaps the feedback pattern is one error per pair, and rail rules skip the nets"
# A copy of the project whose lexicon adds an assignment, rail-prefix, that claims a rail for every
# net that starts with a voltage. It overlaps the feedback assignment on 12V_FB and 3V3_FB, and the
# switching assignment on 12V_SW and 3V3_SW. It is an assignment of its own, since a pattern in the
# rail vocabulary block joins the default pack's rail assignment, which feedback already overrides
# (agni 2414). The project's assign list is the last block of its file, so the entry is appended.
overlap=$out/overlap
cp -R "$project" "$overlap"
cat >>"$overlap/project.yaml" <<'YAML'
      - name: rail-prefix
        match: ['^[0-9]+V[0-9]*_']
        sets: {role: rail}
YAML
grep -q 'name: rail-prefix' "$overlap/project.yaml" || no "the overlapping assignment did not go into $overlap/project.yaml"
"$agni" check "$overlap/boards/rev-1" >"$out/check-overlap.txt" 2>&1 || true
"$agni" check "$overlap/boards/rev-1" --verdicts >"$out/verdicts-overlap.txt" 2>&1 || true
"$agni" lexicon "$overlap/boards/rev-1" --net 3V3_FB >"$out/lexicon-overlap.txt" 2>&1 || true
overlaps=$(grep -ci 'overlap\|both set' "$out/check-overlap.txt" || true)
if [ "$overlaps" -ge 1 ] && grep -q '12V_FB.*3V3_FB\|3V3_FB.*12V_FB' <<<"$(grep -i 'feedback' "$out/check-overlap.txt" || true)" &&
  grep -qi 'not applicable.*ambiguous\|ambiguous' "$out/verdicts-overlap.txt"; then
  pass "$(grep -m1 -i 'feedback' "$out/check-overlap.txt" | sed 's/^ *//')"
else
  waits 2415 "today 3V3_FB takes both roles with no error: $(grep -A2 '^3V3_FB' "$out/lexicon-overlap.txt" | tail -2 | sed 's/^ *//' | paste -sd ';' -)"
fi

step 5 "yields_to resolves the overlap, and rev 1's findings come back"
# The same copy of the project, with rail-prefix yielding to the pack's feedback and switching
# assignments. A project cannot edit the pack's overrides, so the losing assignment says yields_to
# (agni 2415). rail-prefix then beats nothing it overlaps, and agni check gives rev 1's findings.
resolved=$out/resolved
cp -R "$project" "$resolved"
cat >>"$resolved/project.yaml" <<'YAML'
      - name: rail-prefix
        match: ['^[0-9]+V[0-9]*_']
        sets: {role: rail}
        yields_to: [feedback, switching]
YAML
"$agni" check "$resolved/boards/rev-1" --format json -o "$out/check-resolved.json" >"$out/check-resolved.log" 2>&1 || true
"$agni" check "$rev1" --format json -o "$out/check-rev-1.json" >"$out/check-rev-1.log" 2>&1 || true
python3 -c '
import json, sys
def findings(p):
    try:
        d = json.load(open(p))
    except Exception:
        return None
    return sorted({(f.get("rule", ""), json.dumps(f.get("subject", {}), sort_keys=True), f.get("message", "")) for f in d.get("findings", [])})
a, b = findings(sys.argv[1]), findings(sys.argv[2])
open(sys.argv[3], "w").write("same" if a is not None and a == b else "differ: %s" % sorted(set(a or []) ^ set(b or []))[:3])
' "$out/check-resolved.json" "$out/check-rev-1.json" "$out/findings-resolved.txt" 2>>"$out/check-resolved.log" || true
if [ "$(cat "$out/findings-resolved.txt" 2>/dev/null)" = same ]; then
  pass "with yields_to: [feedback, switching] the overlap error is gone, and agni check gives rev 1's findings"
else
  waits 2415 "with yields_to on rail-prefix, rev 1's findings do not come back: $(cat "$out/findings-resolved.txt" 2>/dev/null || echo 'no comparison')"
fi

step 6 "rule names and verdicts on rev 1 match today's agni check through the default pack"
# Every rule's verdict on every subject of rev 1, sorted. The baseline is what agni check gave before
# the built-in lexicon became the default pack (agni 2414), captured by main at 0ad79c54d with this
# same reduction. Main gives two more rows, esd-protection and esd-clamp-not-tvs on MY_HAPPY_ELEPHANT.
# The project's elephant assignment makes that net a rail, and the ESD rules skip rails, so the
# baseline leaves those two out. intent/voltage-domain-mismatch on VBAT is pass rather than
# not-considered, since that rule decides presence now and volts-agreement the voltage (agni 2416).
# rail-nominal-out-of-recommended and supply-exceeds-abs-max are not-considered on U1.1, U4.1 and
# U4.16, since a part with no datasheet spec is reported rather than skipped (agni issue 1207).
"$agni" check "$rev1" --verdicts --format csv -o "$out/verdicts-raw.csv" >"$out/verdicts.log" 2>&1 || true
# A rule added since the baseline adds rows of its own, so only the baseline's rules are compared.
baseline=$root/exercises/properties-rev1-verdicts.csv
python3 -c '
import csv, sys
known = {l.split(",", 1)[0] for l in open(sys.argv[3])}
rows = sorted({(r["rule"], r["outcome"], r["subjects"]) for r in csv.DictReader(open(sys.argv[1])) if r["rule"] in known})
with open(sys.argv[2], "w") as f:
    f.writelines(",".join(r) + "\n" for r in rows)
' "$out/verdicts-raw.csv" "$out/verdicts-today.csv" "$baseline" 2>>"$out/verdicts.log" || true
if [ -s "$out/verdicts-today.csv" ] && cmp -s "$out/verdicts-today.csv" "$baseline"; then
  pass "rev 1's $(wc -l <"$baseline" | tr -d ' ') verdicts through the default pack match the ones agni check gave before it"
else
  diff "$baseline" "$out/verdicts-today.csv" >"$out/verdicts.diff" 2>&1 || true
  no "rev 1's verdicts through the default pack differ from exercises/properties-rev1-verdicts.csv: $(head -3 "$out/verdicts.diff" | paste -sd ';' -)"
fi

step 7 "a browser walk reads PMIC_IO_1V8's claims on rev 2b, its domain lens, and a Pack panel draft"
# web/browser/pack-walk.spec.ts walks it in a browser against this checkout's pages, which `make ui`
# builds (agni issues 2423, 2424 and 2425): PMIC_IO_1V8's claims on rev 2b with the disagreement, rev
# 1 coloured by domain with its 1.8 V and 3.3 V nets in two colours and PMIC_IO_1V8 hatched on rev
# 2b, and a Pack panel draft whose Try matches CompareAssignments row for row.
if [ ! -f "$root/web/static/app.js" ]; then
  no "the viewer's pages are not built: run make ui, then this step again"
elif (cd "$root/web" && pnpm exec vitest run --config vitest.browser.config.ts browser/pack-walk.spec.ts) >"$out/walk.log" 2>&1; then
  pass "the browser walk read PMIC_IO_1V8's claims, coloured rev 1 by domain and hatched rev 2b's PMIC_IO_1V8, and tried a Pack panel draft; see $out/walk.log"
else
  no "the browser walk failed: $(grep -m1 -E 'FAIL|Error' "$out/walk.log" | sed 's/^ *//'); see $out/walk.log"
fi

{
  echo "# make -C exercises properties"
  echo
  for r in "${rows[@]}"; do echo "    $r"; done
} >"$out/properties.md"
printf '\n== step table\n'
printf '%s\n' "${rows[@]}"
echo
echo "wrote $out"
exit "$fail"
