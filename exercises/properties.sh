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
# PMIC_CORE_3V3 has a voltage token, an intent row and a regulator, U2, seeded in params/. VBAT has
# no token. PMIC_IO_1V8 has a token, an intent row and U3.
explained=1
for net in PMIC_CORE_3V3 VBAT PMIC_IO_1V8; do
  "$agni" explain "$rev1" --net "$net" >"$out/explain-$net.txt" 2>&1 || explained=0
done
if [ "$explained" = 0 ]; then
  waits "2420 2417" "agni explain does not run yet: $(head -1 "$out/explain-VBAT.txt")"
elif ! grep -qi 'SYN-BUCK-3V3' "$out/explain-PMIC_CORE_3V3.txt"; then
  waits 2417 "agni explain lists no datasheet claim from U2, SYN-BUCK-3V3, on PMIC_CORE_3V3"
elif ! grep -qi 'intent\|declared' "$out/explain-VBAT.txt"; then
  no "agni explain lists no declared claim on VBAT. See $out/explain-VBAT.txt"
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
# A copy of the project whose lexicon adds a rail pattern for every net that starts with a voltage.
# It overlaps the feedback pattern on 12V_FB and 3V3_FB, and the switching pattern on 12V_SW and
# 3V3_SW.
overlap=$out/overlap
cp -R "$project" "$overlap"
sed -i.orig 's|patterns: \["_\[0-9\]+V\[0-9\]\$"\]|patterns: ["_[0-9]+V[0-9]$", "^[0-9]+V[0-9]*_"]|' "$overlap/project.yaml"
rm -f "$overlap/project.yaml.orig"
grep -q '"\^\[0-9\]+V\[0-9\]\*_"' "$overlap/project.yaml" || no "the overlapping pattern did not go into $overlap/project.yaml"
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

step 5 "overrides: resolves the overlap, and the findings match step 1's board"
if [[ $closed == *" 2414 "* && $closed == *" 2415 "* ]]; then
  # The pack syntax for overrides: lands with agni issue 2414. Write this step with it.
  no "step 5 is not written yet. agni issue 2414 writes it with the overrides: syntax"
else
  waits "2414 2415" "no pack takes overrides: yet, so the overlap in step 4 cannot be resolved"
fi

step 6 "rule names and verdicts on rev 1 match today's agni check through the default pack"
# Today's half: every rule's verdict on every subject, sorted, as the baseline the default pack has
# to reproduce. The run through the default pack lands with agni issue 2414, and this step then
# compares it with verdicts-today.csv.
"$agni" check "$rev1" --verdicts --format csv -o "$out/verdicts-raw.csv" >"$out/verdicts.log" 2>&1 || true
python3 -c '
import csv, sys
rows = sorted({(r["rule"], r["outcome"], r["subjects"]) for r in csv.DictReader(open(sys.argv[1]))})
with open(sys.argv[2], "w") as f:
    f.writelines(",".join(r) + "\n" for r in rows)
' "$out/verdicts-raw.csv" "$out/verdicts-today.csv" 2>>"$out/verdicts.log" || true
waits 2414 "the shipped lexicon is not a pack yet, so nothing reads rev 1 through a default pack to compare with today's $(wc -l <"$out/verdicts-today.csv" 2>/dev/null | tr -d ' ' || echo 0) verdicts"

step 7 "a browser walk reads PMIC_IO_1V8's claims on rev 2b, its domain lens, and a Pack panel draft"
waits "2423 2424 2425" "the Pack panel, the claims section and the colour-by lens are not built, and the walk is not written"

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
