#!/usr/bin/env bash
# The multi-replica mission's exercise (agni issue 2124). Step 1 profiles three sample boards with
# `agni trial --profile`, a small, a mid and a large one, and prints what each costs a server
# (agni issue 2123). Step 2 serves each board with `agni serve --diagnostics` and checks its lines
# against the profile. The steps after it run the Helm chart on kind as two serve replicas and one
# ingest pod (agni issue 2331), over Postgres and a SeaweedFS bucket. They check that the ingress
# sends the writes to ingest and a serve pod refuses one, each push's preparation finishes as an
# operation (agni issue 2318), the router sends each design to one serve replica, a design reopens
# when its replica dies, a sign-in finishes on another replica, each replica's diagnostics agree with
# step 1 (agni issue 1827), and a serve pod refuses a revision whose answers are gone and prepares it
# through ingest (agni issue 2691).
#
# The replica steps need the cluster kubectl points at to have ingress-nginx on this machine's port
# 443 and AGNI_IMAGE:AGNI_VERSION loaded, as `make image kind-up` or ci-actions' kind-ingress leave
# it. They sign people in through goapplib's fake GitHub Enterprise Server, as the enterprise
#
# EXERCISE_BOARDS names the boards under SAMPLES_BOARDS, largest last, since step 4 deletes the pod
# holding the last one. Each step prints PASS or FAIL with its reason, and the exercise exits
# non-zero on any FAIL. It kills only the processes it started, and deletes the namespace it made.
set -euo pipefail

agni=${AGNI:-bin/agni}
boards=${SAMPLES_BOARDS:-tools/samples/boards}
board_list=${EXERCISE_BOARDS:-glasgow-revC3 mnt-reform-motherboard30 jetson-agx-thor-baseboard}
out=${EXERCISE_OUT:-/tmp/agni-exercise}/multi-replica
viewers=${EXERCISE_VIEWERS:-5}
root=$(cd "$(dirname "$0")/.." && pwd)
check="python3 $root/exercises/multi_replica.py"
image=${AGNI_IMAGE:-ghcr.io/panyam/agni}
version=${AGNI_VERSION:-dev}
namespace=agni-replicas-$$
url=https://localhost

# shellcheck source=hack/lib/kindstack.sh
. "$root/hack/lib/kindstack.sh"

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)
read -r -a board_names <<<"$board_list"

step() { printf '\n== %s\n' "$*"; }
fail=0
pass() { echo "PASS: $*"; }
no() { echo "FAIL: $*" >&2; fail=1; }

pids=()
trap kindstack_cleanup EXIT

# Every profile and server here runs with --warm-seeds=false, as the chart's pods do, so the figures
# step 6 compares hold no browser-engine seed.
step "profile a small, a mid and a large board with $viewers viewers each"
for b in "${board_names[@]}"; do
  [ -d "$boards/$b" ] || { no "missing $boards/$b; run make samples"; continue; }
  if ! "$agni" trial "$boards/$b" --profile --viewers "$viewers" --warm-seeds=false --format json -o "$out/$b.json" 2>"$out/$b.err"; then
    no "$b: agni trial --profile failed; see $out/$b.err"
    continue
  fi
  "$agni" trial "$boards/$b" --profile --viewers "$viewers" --warm-seeds=false -o "$out/$b.md" 2>/dev/null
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
if "restored" not in runs or runs["restored"]["failed"] or not runs["restored"]["restored"]:
    print(f"no restored run that restored from the answers store: {runs.get('restored')}", file=sys.stderr)
    sys.exit(1)
print(f"PASS: {sys.argv[2]}: {p['pins']} pins, board {mib(p['inputs']['board_bytes'])}; "
      f"one viewer holds {mib(held)} and peaks at {mib(max(s['peak_bytes'] for s in p['steps']))}; "
      f"{runs['warm']['viewers']} warm viewers hold {mib(runs['warm']['live_bytes'])}, "
      f"{runs['cold']['viewers']} cold ones peak at {mib(runs['cold']['peak_bytes'])}; "
      f"one viewer restoring from an answers store holds {mib(runs['restored']['live_bytes'])}")
PY
done

step "a running server's diagnostics agree with step 1 within 20%"
# One agni serve per board, with --diagnostics, walked as the viewer walks a design over Connect JSON.
# The live heap its interval line reports above the idle server's should match the profile's "one
# viewer holds".
port=${EXERCISE_DIAG_PORT:-18930}
for b in "${board_names[@]}"; do
  [ -f "$out/$b.json" ] || { no "$b: no profile from step 1 to compare with"; continue; }
  diag="$out/$b.diag.jsonl"
  "$agni" serve --mount-root "$boards" --addr "127.0.0.1:$port" ${WEB_DIR:+--web-dir "$WEB_DIR"} --warm-seeds=false \
    --diagnostics "$diag" --diagnostics-interval 1s >/dev/null 2>"$out/$b.serve.err" &
  srv=$!
  $check local "http://127.0.0.1:$port" "mount://$b/" "$diag" "$out/$b.json" "$b" ||
    no "$b: diagnostics disagree with the profile; see $diag and $out/$b.serve.err"
  kill "$srv" 2>/dev/null || true
  wait "$srv" 2>/dev/null || true
done


# agni_pods prints each running agni serve pod as pod/<name>, and ingest_pods each ingest pod.
agni_pods() {
  kube get pods -l app.kubernetes.io/name=agni,app.kubernetes.io/component=server --field-selector=status.phase=Running -o name
}
ingest_pods() {
  kube get pods -l app.kubernetes.io/name=agni,app.kubernetes.io/component=ingest --field-selector=status.phase=Running -o name
}

# pod_logs writes each running agni pod's log to $out/pods/<pod>.log, and sets pod_args to pod=log
# for each.
pod_logs() {
  rm -rf "$out/pods"
  mkdir -p "$out/pods"
  pod_args=()
  local p
  for p in $(agni_pods); do
    kube logs "$p" --tail=-1 >"$out/pods/${p#pod/}.log" 2>/dev/null || true
    pod_args+=("${p#pod/}=$out/pods/${p#pod/}.log")
  done
}

# key_of prints the routing key step 3 recorded for board $1.
key_of() {
  python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get(sys.argv[2], ""))' "$out/keys.json" "$1"
}

# series makes series/$1 titled $2, or finds it there from an earlier try, and says why when it can
# do neither, so a push never fails on "no series" with the cause thrown away (agni issue 2704).
series() {
  AGNI_TOKEN=$token "$agni" series create --id "$1" --title "$2" --remote "$url" >"$out/series-$1.log" 2>&1 ||
    AGNI_TOKEN=$token "$agni" series get "series/$1" --remote "$url" >>"$out/series-$1.log" 2>&1 ||
    { no "series/$1 is neither made nor there; see $out/series-$1.log"; return 1; }
}

# replicas runs steps 3 to 6. It returns 1 when the cluster can't run them, and each step's own
# failure goes through no.
replicas() {
  step "two serve replicas and an ingest pod behind one ingress, over Postgres and a bucket"
  kindstack_up || return 1

  cat >"$out/values.yaml" <<VALUES
image:
  repository: $image
  tag: "$version"
replicas: 2
publicURL: $url
trustedProxies: [${EXERCISE_POD_CIDR:-10.244.0.0/16}]
github:
  api: $ghes/api/v3
  clientID: Iv1.exercise
  allow: ["user:alice"]
diagnostics:
  enabled: true
  interval: 5s
  key: true
telemetryHub:
  enabled: true
VALUES
  if ! helm install agni "$root/deploy/helm/agni" -n "$namespace" -f "$root/deploy/team/values.yaml" -f "$out/values.yaml" --wait --timeout 5m >>"$out/helm.log" 2>&1; then
    no "the chart didn't install; see $out/helm.log"
    return 1
  fi
  local ready=0
  for _ in $(seq 1 100); do
    curl -s -f -o /dev/null --cacert "$out/ca.pem" "$url/healthz" && { ready=1; break; }
    sleep 0.2
  done
  [ "$ready" = 1 ] || { no "the chart's agni serve didn't answer through the ingress; see $out/helm.log"; return 1; }
  # healthz reaches a serve pod. The ingress sends writes to ingest, and right after the install it
  # can still answer them 503 (agni issue 2704). A DeleteDesign with no token writes nothing, and
  # ingest refuses it with a Connect error, so any answer but nginx's 502, 503 or 504 means ingest
  # is reachable.
  local code
  ready=0
  for _ in $(seq 1 150); do
    code=$(curl -s -o /dev/null -w '%{http_code}' --cacert "$out/ca.pem" -H 'Content-Type: application/json' -d '{}' \
      "$url/agni.v1.webapi.DesignService/DeleteDesign" || true)
    case "$code" in 000 | 502 | 503 | 504) sleep 0.2 ;; *) ready=1; break ;; esac
  done
  [ "$ready" = 1 ] || { no "the ingress didn't reach the ingest pod within 30s; it last answered $code; see $out/helm.log"; return 1; }
  local pods ingests
  pods=$(agni_pods | wc -l | tr -d ' ')
  ingests=$(ingest_pods | wc -l | tr -d ' ')
  if [ "$pods" = 2 ] && [ "$ingests" = 1 ]; then
    pass "2 serve pods and 1 ingest pod share one store and one bucket behind the ingress"
  else
    no "$pods serve and $ingests ingest pods are running, want 2 and 1; see $out/helm.log"
  fi
  local restarted
  restarted=$(restarts)
  if [ -z "$restarted" ]; then
    pass "no agni pod restarted while the chart installed"
  else
    no "agni pods restarted while the chart installed: ${restarted//$'\n'/ }; see $out/restarts.log and $out/previous/"
  fi
  kube exec deploy/agni -- agni token create admin --store "$store_url" >"$out/admin.token" 2>>"$out/helm.log" ||
    { no "no admin token; see $out/helm.log"; return 1; }
  local token
  token=$(cat "$out/admin.token")

  # A serve pod takes no write itself. Since agni issue 2372 it passes one on to ingest through
  # --ingest-url, so a client that reached it directly still makes the design.
  step "a serve pod passes a write on to ingest, and the ingress sends one to ingest"
  local sp
  if ! sp=$(forward "$(agni_pods | head -1)" 8080); then
    no "no port-forward to a serve pod"
  else
    code=$(curl -s -o "$out/serve-write.json" -w '%{http_code}' -H "Authorization: Bearer $token" -H 'Content-Type: application/json' \
      -d '{"designId":"forwarded","design":{"title":"forwarded"}}' "http://127.0.0.1:$sp/agni.v1.webapi.DesignService/CreateDesign")
    if [ "$code" = 200 ] && AGNI_TOKEN=$token "$agni" designs get forwarded --remote "$url" >/dev/null 2>&1; then
      pass "a serve pod passes CreateDesign on to ingest, and the design is there through the ingress"
      AGNI_TOKEN=$token "$agni" designs rm forwarded --remote "$url" >/dev/null 2>&1 || true
    else
      no "a serve pod answered CreateDesign with $code: $(cat "$out/serve-write.json")"
    fi
  fi
  code=$(curl -s -o "$out/ingress-write.json" -w '%{http_code}' --cacert "$out/ca.pem" -H "Authorization: Bearer $token" -H 'Content-Type: application/json' \
    -d '{"designId":"routed","design":{"title":"routed"}}' "$url/agni.v1.webapi.DesignService/CreateDesign")
  if [ "$code" = 200 ]; then
    pass "the ingress sends CreateDesign to ingest, which makes the design"
    AGNI_TOKEN=$token "$agni" designs rm routed --remote "$url" >/dev/null 2>&1 || true
  else
    no "CreateDesign through the ingress answered $code: $(cat "$out/ingress-write.json")"
  fi

  step "push the boards, and open each in the viewer and $viewers times over the API with its routing key"
  echo '{}' >"$out/keys.json"
  local b id key
  for b in "${board_names[@]}"; do
    id=$(tr '[:upper:]' '[:lower:]' <<<"$b")
    # SeaweedFS in kind resets about one 11.7 MB upload in three, with nothing in its log. A push
    # writes blobs by hash and the design by id, so pushing again repeats nothing, and a retry
    # says so.
    # Each board is the first revision of a series of its own, named so a retry finds it, and push
    # writes nothing into the fetched samples (agni issue 2432).
    series "$id" "$b" || continue
    local tries=0
    until AGNI_TOKEN=$token "$agni" designs push "$boards/$b" --id "$id" --series "series/$id" --remote "$url" >"$out/push-$id.log" 2>&1; do
      tries=$((tries + 1))
      cp "$out/push-$id.log" "$out/push-$id.$tries.log"
      [ "$tries" -lt 3 ] || break
      echo "  $b: the push failed, trying again; see $out/push-$id.$tries.log"
    done
    if [ "$tries" -ge 3 ]; then
      no "$b: the push failed three times; see $out/push-$id.log"
      continue
    fi
    # The push waited on its write's operation, which ingest ran (agni issue 2318).
    if AGNI_TOKEN=$token "$agni" operations list --design "$id" --state "done" --remote "$url" >"$out/ops-$id.log" 2>&1 && [ -s "$out/ops-$id.log" ]; then
      pass "$b: its preparation finished as $(head -1 "$out/ops-$id.log" | cut -d' ' -f1)"
    else
      no "$b: no done operation after the push; see $out/ops-$id.log"
    fi
    if ! key=$($check open --base "$url" --token "$token" --ca "$out/ca.pem" --id "$id" --opens "$viewers" --snapshot-id "exercise-$id" 2>"$out/open-$id.err"); then
      no "$b: $(cat "$out/open-$id.err")"
      continue
    fi
    python3 -c 'import json,sys; k=json.load(open(sys.argv[1])); k[sys.argv[2]]=sys.argv[3]; json.dump(k, open(sys.argv[1],"w"))' "$out/keys.json" "$b" "$key"
    pass "$b: pushed as designs/$id, opened with routing key $key, and its viewer page carries the key"
  done
  # A design line comes with the next interval, 5s on.
  sleep 6
  pod_logs
  $check spread --keys "$out/keys.json" "${pod_args[@]}" || no "a design's requests reached more than one pod; see $out/pods"

  local last=${board_names[${#board_names[@]}-1]} holder since
  step "the pod holding $last dies, and the design reopens on another"
  id=$(tr '[:upper:]' '[:lower:]' <<<"$last")
  key=$(key_of "$last")
  if [ -z "$key" ] || ! holder=$($check holder --key "$key" "${pod_args[@]}" 2>"$out/holder.err"); then
    no "$last: no one pod holds it to delete; $(cat "$out/holder.err" 2>/dev/null)"
  else
    since=$(python3 -c 'import time; print(time.time())')
    kube delete pod "$holder" --wait=false >/dev/null
    $check recover --base "$url" --token "$token" --ca "$out/ca.pem" --id "$id" --key "$key" \
      --snapshot "snapshots/exercise-$id" --snapshot-id "exercise-$id" --since "$since" --limit "${EXERCISE_RECOVERY_LIMIT:-30}" ||
      no "$last didn't reopen in time after $holder was deleted"
    kube rollout status deploy/agni --timeout 3m >>"$out/helm.log" 2>&1 || no "the deployment didn't replace $holder"
    # The design's pod walks it whole now, so its heap holds what step 6 compares.
    $check open --base "$url" --token "$token" --ca "$out/ca.pem" --id "$id" --opens 1 --snapshot-id "exercise-$id" >/dev/null 2>"$out/reopen.err" ||
      no "$last: the walk after recovery failed: $(cat "$out/reopen.err")"
  fi

  step "agni login finishes when its poll reaches another replica"
  local first second pa pb handle code
  read -r first second < <(agni_pods | head -2 | tr '\n' ' ')
  if [ -z "${second:-}" ]; then
    no "fewer than two pods to sign in across"
  elif ! pa=$(forward "$first" 8080) || ! pb=$(forward "$second" 8080); then
    no "no port-forward to $first and $second"
  elif ! read -r handle code < <($check login-start --base "http://127.0.0.1:$pa" 2>"$out/login.err"); then
    no "${first#pod/} started no sign-in: $(cat "$out/login.err")"
  elif ! fake_github_approve alice "$code"; then
    no "the fake refused alice's code $code; see $out/fakegithub.log"
  else
    $check login-poll --base "http://127.0.0.1:$pb" --handle "$handle" --router "$url" --ca "$out/ca.pem" \
      --started "${first#pod/}" --polled "${second#pod/}" || no "the sign-in didn't finish on ${second#pod/}"
  fi

  step "one tap through the telemetry hub, on agni's own image, shows every pod"
  local hubimg tp
  hubimg=$(kube get deploy agni-telemetry -o jsonpath='{.spec.template.spec.containers[0].image} {.spec.template.spec.containers[0].command}')
  case "$hubimg" in
    "$image:$version "*agni*telemetry*hub*) ;;
    *) no "the hub runs $hubimg; want $image:$version as agni telemetry hub" ;;
  esac
  if ! tp=$(forward svc/agni-telemetry 9464); then
    no "no port-forward to the hub's tap"
  else
    # shellcheck disable=SC2046
    $check tap --base "http://127.0.0.1:$tp" --timeout 60 $(agni_pods) $(ingest_pods) || no "the hub's tap missed a pod"
  fi

  step "every replica's diagnostics agree with step 1 within 20%"
  sleep 6
  pod_logs
  $check agree --keys "$out/keys.json" --profiles "$out" "${pod_args[@]}" || no "a replica's diagnostics disagree with the profiles; see $out/pods"

  # A revision whose answers are gone reads as one saved before ingest prepared it. A serve pod
  # refuses its board with PartsUnprepared, and PrepareSnapshot through that pod goes on to ingest
  # (agni issue 2691). The revision is the first board with a newline added to its board file, since a
  # push of the same files appends nothing, and no serve pod has opened it. A serve pod reads a board
  # from the answers store's persisted entries, or from the design's parts manifest there, so the
  # step drops every entry at the top of the store, as PR 2630's Go test empties its folder. The
  # step runs last, since every design is unprepared after it.
  local rboard=${board_names[0]} rseries rid pcb s3port found=0 dropped
  rseries=$(tr '[:upper:]' '[:lower:]' <<<"$rboard")
  rid=$rseries-r2
  step "a serve pod refuses $rboard's revision 2 with its answers gone, and prepares it through ingest"
  rm -rf "${out:?}/$rid"
  cp -R "$boards/$rboard" "$out/$rid"
  pcb=$(find "$out/$rid" -maxdepth 1 -name '*.kicad_pcb' | head -1)
  [ -n "$pcb" ] && printf '\n' >>"$pcb"
  if [ -z "$pcb" ]; then
    no "$rboard has no .kicad_pcb to make a second revision of"
  elif ! series "$rseries" "$rboard"; then
    :
  elif ! AGNI_TOKEN=$token "$agni" designs push "$out/$rid" --id "$rid" --series "series/$rseries" --remote "$url" >"$out/push-$rid.log" 2>&1 &&
    ! AGNI_TOKEN=$token "$agni" designs push "$out/$rid" --id "$rid" --series "series/$rseries" --remote "$url" >"$out/push-$rid.log" 2>&1; then
    no "$rboard: the second revision's push failed twice; see $out/push-$rid.log"
  elif ! s3port=$(forward svc/s3 8333); then
    no "no port-forward to SeaweedFS to drop the answers store's entries"
  else
    for _ in $(seq 1 60); do
      done_ops=$(AGNI_TOKEN=$token "$agni" operations list --design "$rid" --state "done" --remote "$url" 2>/dev/null || true)
      [ -n "$done_ops" ] && { found=1; break; }
      sleep 1
    done
    if [ "$found" != 1 ]; then
      AGNI_TOKEN=$token "$agni" operations list --design "$rid" --remote "$url" >"$out/ops-$rid.log" 2>&1 || true
      no "$rid: its preparation didn't finish within 60s; see $out/ops-$rid.log"
    elif ! dropped=$($check drop-answers --s3 "http://127.0.0.1:$s3port/agni" 2>"$out/drop-$rid.err"); then
      no "the answers store's entries didn't go: $(cat "$out/drop-$rid.err")"
    else
      echo "  dropped $dropped entries from the answers store"
      $check prepare --base "$url" --token "$token" --ca "$out/ca.pem" --id "$rid" 2>"$out/prepare-$rid.err" ||
        no "$rid: $(cat "$out/prepare-$rid.err")"
    fi
  fi
}

replicas || true

step "result"
echo "reports in $out"
[ "$fail" = 0 ] && echo "exercise-multi-replica: ok"
exit "$fail"
