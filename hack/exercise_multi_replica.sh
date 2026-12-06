#!/usr/bin/env bash
# The multi-replica mission's exercise (agni issue 2124). Step 1 profiles three sample boards with
# `agni trial --profile`, a small, a mid and a large one, and prints what each costs a server
# (agni issue 2123). Step 2 serves each board with `agni serve --diagnostics` and checks its lines
# against the profile. The steps after it run agni serve as three replicas behind one ingress and
# wait on #1827: until it lands each prints FAIL (waits on #1827).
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
step "a running server's diagnostics agree with step 1 within 20%"
# One agni serve per board, with --diagnostics, walked as the viewer walks a design over Connect JSON.
# The live heap its interval line reports above the idle server's should match the profile's "one
# viewer holds". Running every replica waits on #1827.
port=${EXERCISE_DIAG_PORT:-18930}
for b in glasgow-revC3 mnt-reform-motherboard30 jetson-agx-thor-baseboard; do
  [ -f "$out/$b.json" ] || { no "$b: no profile from step 1 to compare with"; continue; }
  diag="$out/$b.diag.jsonl"
  "$agni" serve --mount-root "$boards" --addr "127.0.0.1:$port" ${WEB_DIR:+--web-dir "$WEB_DIR"} \
    --diagnostics "$diag" --diagnostics-interval 1s >/dev/null 2>"$out/$b.serve.err" &
  srv=$!
  if ! python3 - "http://127.0.0.1:$port" "mount://$b/" "$diag" "$out/$b.json" "$b" <<'PY'; then
import json, sys, time, urllib.request

base, uri, diag, profile, name = sys.argv[1:]

def call(proc, body):
    req = urllib.request.Request(f"{base}/agni.v1.webapi.{proc}", json.dumps(body).encode(),
                                 {"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=600) as r:
        return json.load(r)

for _ in range(200):
    try:
        urllib.request.urlopen(f"{base}/healthz", timeout=1)
        break
    except Exception:
        time.sleep(0.1)
snap = call("SnapshotService/Ingest", {"snapshot": {"uri": uri}, "snapshotId": "exercise"})["name"]
sheets = call("DesignViewService/GetSummary", {"snapshot": snap}).get("sheets", [])
for sh in sheets:
    if sh["id"] != "board":
        call("DesignViewService/GetSheet", {"snapshot": snap, "sheet": sh["id"]})
if any(sh["id"] == "board" for sh in sheets):
    call("SnapshotService/Ingest", {"snapshot": {"uri": uri}, "snapshotId": "exercise", "readBoard": True})
    cat = call("DesignViewService/GetBoardCatalog", {"snapshot": snap})
    call("DesignViewService/GetBoardLayers", {"geometryKey": cat["geometryKey"],
                                              "layers": [l["name"] for l in cat.get("boardLayers", [])]})
call("CheckService/CheckDesign", {"snapshot": snap})
time.sleep(2.5)

lines = [json.loads(l) for l in open(diag)]
last = [l for l in lines if l["kind"] == "interval"][-1]
designs = [l for l in lines if l["kind"] == "design"]
held = last["live_bytes"] - last["idle_live_bytes"]
p = json.load(open(profile))["profile"]
want = {s["step"]: s for s in p["steps"]}["run every rule"]["live_bytes"]
mib = lambda n: f"{n / 2**20:.0f} MiB"
if not designs:
    print(f"{name}: the server wrote no design line", file=sys.stderr)
    sys.exit(1)
if abs(held - want) > 0.2 * want:
    print(f"{name}: the server holds {mib(held)} above idle, against the profile's {mib(want)}", file=sys.stderr)
    sys.exit(1)
print(f"PASS: {name}: the server holds {mib(held)} above idle, against the profile's {mib(want)}; "
      f"{len(designs)} design lines, the design's kept reads {mib(max(d['held_bytes'] for d in designs))}")
PY
    no "$b: diagnostics disagree with the profile; see $diag and $out/$b.serve.err"
  fi
  kill "$srv" 2>/dev/null; wait "$srv" 2>/dev/null || true
done
step "every replica's diagnostics agree with step 1 within 20%"
waits 1827 "the chart runs one replica"

step "result"
echo "reports in $out"
if [ "$fail" = 0 ] && [ "$waiting" = 0 ]; then
  echo "exercise-multi-replica: ok"
elif [ "$fail" = 0 ]; then
  echo "exercise-multi-replica: every step passes but those that wait on an open ticket"
  [ "${EXERCISE_ALLOW_WAITS:-}" = 1 ] || fail=1
fi
exit "$fail"
