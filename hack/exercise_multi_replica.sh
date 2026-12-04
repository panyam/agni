#!/usr/bin/env bash
# The multi-replica mission's exercise (agni issue 2124). Step 1 profiles three sample boards with
# `agni trial --profile`, a small, a mid and a large one, and prints what each costs a server
# (agni issue 2123). The steps after it run agni serve as three replicas behind one ingress and wait
# on #1827: until it lands each prints FAIL (waits on #1827).
#
# Each step prints PASS, FAIL with its reason, or FAIL (waits on #N). The exercise exits non-zero
# unless every step passes, or EXERCISE_ALLOW_WAITS=1 and only waiting steps failed.
set -euo pipefail

agni=${AGNI:-bin/agni}
boards=${SAMPLES_BOARDS:-tools/samples/boards}
out=${EXERCISE_OUT:-/tmp/agni-exercise}/multi-replica
viewers=${EXERCISE_VIEWERS:-5}

rm -rf "$out"
mkdir -p "$out"

step() { printf '\n== %s\n' "$*"; }
fail=0
waiting=0
pass() { echo "PASS: $*"; }
no() { echo "FAIL: $*" >&2; fail=1; }
waits() { echo "FAIL (waits on #$1): ${*:2}" >&2; waiting=1; }

step "profile a small, a mid and a large board with $viewers viewers each"
for b in glasgow-revC3 mnt-reform-motherboard30 jetson-agx-thor-baseboard; do
  [ -d "$boards/$b" ] || { no "missing $boards/$b; run make samples"; continue; }
  if ! "$agni" trial "$boards/$b" --profile --viewers "$viewers" --format json -o "$out/$b.json" 2>"$out/$b.err"; then
    no "$b: agni trial --profile failed; see $out/$b.err"
    continue
  fi
  "$agni" trial "$boards/$b" --profile --viewers "$viewers" -o "$out/$b.md" 2>/dev/null
  python3 - "$out/$b.json" "$b" <<'PY' || no "$b: the profile is incomplete"
import json, sys
p = json.load(open(sys.argv[1]))["profile"]
mib = lambda n: f"{n / 2**20:.0f} MiB"
steps = {s["step"]: s for s in p["steps"]}
bad = [s["step"] for s in p["steps"] if s["status"] == "failed"]
runs = {v["warmth"]: v for v in p["viewers"]}
if bad or "warm" not in runs or "cold" not in runs or any(v["failed"] for v in runs.values()):
    print(f"failed steps {bad}, viewer runs {runs}", file=sys.stderr)
    sys.exit(1)
held = steps["run every rule"]["live_bytes"]
print(f"PASS: {sys.argv[2]}: {p['pins']} pins, board {mib(p['inputs']['board_bytes'])}; "
      f"one viewer holds {mib(held)} and peaks at {mib(max(s['peak_bytes'] for s in p['steps']))}; "
      f"{runs['warm']['viewers']} warm viewers hold {mib(runs['warm']['live_bytes'])}, "
      f"{runs['cold']['viewers']} cold ones peak at {mib(runs['cold']['peak_bytes'])}")
PY
done

step "three replicas behind one ingress, a design's viewers on one of them"
waits 1827 "the chart runs one replica"
step "a replica dies and its designs reopen on another"
waits 1827 "the chart runs one replica"
step "agni login finishes when its poll reaches another replica"
waits 1827 "device flows live in the replica that started them"
step "every replica's diagnostics agree with step 1 within 20%"
waits 2123 "agni serve --diagnostics comes in the issue's second PR"

step "result"
echo "reports in $out"
if [ "$fail" = 0 ] && [ "$waiting" = 0 ]; then
  echo "exercise-multi-replica: ok"
elif [ "$fail" = 0 ]; then
  echo "exercise-multi-replica: every step passes but those that wait on an open ticket"
  [ "${EXERCISE_ALLOW_WAITS:-}" = 1 ] || fail=1
fi
exit "$fail"
