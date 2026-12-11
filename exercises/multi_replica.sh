#!/usr/bin/env bash
# The multi-replica mission's exercise (agni issue 2124). Step 1 profiles three sample boards with
# `agni trial --profile`, a small, a mid and a large one, and prints what each costs a server
# (agni issue 2123). Step 2 serves each board with `agni serve --diagnostics` and checks its lines
# against the profile. The steps after it run the Helm chart on kind as two serve replicas and one
# ingest pod (agni issue 2331), over Postgres and a SeaweedFS bucket. They check that the ingress
# sends the writes to ingest and a serve pod refuses one, each push's preparation finishes as an
# operation (agni issue 2318), the router sends each design to one serve replica, a design reopens
# when its replica dies, a sign-in finishes on another replica, and each replica's diagnostics agree
# with step 1 (agni issue 1827).
#
# The replica steps need the cluster kubectl points at to have ingress-nginx on this machine's port
# 443 and AGNI_IMAGE:AGNI_VERSION loaded, as `make image kind-up` or ci-actions' kind-ingress leave
# it. They sign people in through goapplib's fake GitHub Enterprise Server, as the enterprise
# exercise does (hack/lib/fakegithub.sh).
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
# Postgres and SeaweedFS, pinned by their multi-platform index digests (C37). MinIO no longer
# publishes images, so the bucket is SeaweedFS's S3 API.
postgres_image=postgres:17-alpine@sha256:f9cf3e1f0066f0eb0c48707d864f0ac5941e9ff454a072077d97a4d278d07d73
seaweedfs_image=chrislusf/seaweedfs:4.03@sha256:d24be3bc1d6e8e305c095c446cb9a00d40e3afdac82fb2a1cc96f2d42c4a8e80
# shellcheck source=hack/lib/fakegithub.sh
. "$root/hack/lib/fakegithub.sh"

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)
read -r -a board_names <<<"$board_list"

step() { printf '\n== %s\n' "$*"; }
fail=0
pass() { echo "PASS: $*"; }
no() { echo "FAIL: $*" >&2; fail=1; }

pids=()
kube() { kubectl -n "$namespace" "$@"; }
# restarts writes each agni pod's restart count and last exit to $out/restarts.log, and the log of
# each restarted container's previous run to $out/previous/<pod>.log (agni issue 2369). It prints
# the pods that restarted.
restarts() {
  mkdir -p "$out/previous"
  kube get pods -l app.kubernetes.io/name=agni -o jsonpath='{range .items[*]}{.metadata.name}{" restarts="}{.status.containerStatuses[0].restartCount}{" last="}{.status.containerStatuses[0].lastState.terminated.reason}{" exit="}{.status.containerStatuses[0].lastState.terminated.exitCode}{"\n"}{end}' \
    >"$out/restarts.log" 2>&1 || return 0
  local pod n
  while read -r pod n _; do
    [ "${n#restarts=}" != 0 ] || continue
    kube logs "pod/$pod" --previous >"$out/previous/$pod.log" 2>&1 || true
    echo "$pod"
  done <"$out/restarts.log"
}
cleanup() {
  if [ -n "${made_namespace:-}" ]; then
    restarts >/dev/null || true
    kube logs -l app.kubernetes.io/name=agni --prefix --tail=-1 >"$out/serve.log" 2>&1 || true
    kube logs deploy/s3 --tail=-1 >"$out/s3.log" 2>&1 || true
    kube logs deploy/postgres --tail=-1 >"$out/postgres.log" 2>&1 || true
    kube get pods,events >"$out/kube.log" 2>&1 || true
    helm uninstall agni -n "$namespace" >/dev/null 2>&1 || true
    kubectl delete namespace "$namespace" --wait=false >/dev/null 2>&1 || true
  fi
  for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done
}
trap cleanup EXIT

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

# forward port-forwards to $1's port $2 from a free local port, and prints the port.
forward() {
  local log p
  log=$(mktemp "$out/forward.XXXXXX")
  kube port-forward "$1" ":$2" >"$log" 2>&1 &
  pids+=($!)
  for _ in $(seq 1 100); do
    p=$(sed -n 's/^Forwarding from 127\.0\.0\.1:\([0-9]*\).*/\1/p' "$log" | head -1)
    [ -n "$p" ] && { echo "$p"; return 0; }
    sleep 0.1
  done
  return 1
}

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

# replicas runs steps 3 to 6. It returns 1 when the cluster can't run them, and each step's own
# failure goes through no.
replicas() {
  step "two serve replicas and an ingest pod behind one ingress, over Postgres and a bucket"
  if ! kubectl get nodes >/dev/null 2>&1; then
    no "kubectl reaches no cluster; run make image kind-up first"
    return 1
  fi
  local host
  host=$(exercise_host kind)
  [ -n "$host" ] || { no "found no address the cluster reaches; set EXERCISE_HOST"; return 1; }
  exercise_ca "$out"
  export AGNI_CA_FILE=$out/ca.pem
  local client_secret
  client_secret=$(openssl rand -hex 20)
  cat >"$out/seed.json" <<EOF
{"app": {"client_id": "Iv1.exercise", "client_secret": "$client_secret", "permissions": {"contents": "read"}, "installations": [{"account": "hw"}]},
 "users": [{"login": "alice", "orgs": ["acme"]}], "tokens": [], "repos": []}
EOF
  fake_github_start "$out" "$root" "$out/seed.json" "$host" || { no "the fake GitHub didn't start; see $out/fakegithub.log"; return 1; }
  pids+=("$fake_pid")

  kubectl create namespace "$namespace" >/dev/null && made_namespace=1
  openssl rand -hex 32 >"$out/connections.key"
  printf '%s' "$client_secret" >"$out/github-client-secret"
  openssl rand -hex 32 >"$out/github-webhook-secret"
  openssl rand -hex 32 >"$out/diagnostics-key"
  kube create secret generic agni --from-file=connections-key="$out/connections.key" \
    --from-file=github-client-secret="$out/github-client-secret" --from-file=github-webhook-secret="$out/github-webhook-secret" \
    --from-file=diagnostics-key="$out/diagnostics-key" >/dev/null
  kube create secret tls agni-tls --cert="$out/server.pem" --key="$out/server.key" >/dev/null
  kube create configmap agni-ca --from-file=exercise-ca.pem="$out/ca.pem" >/dev/null
  kube apply -f - >>"$out/kube-apply.log" <<YAML
apiVersion: apps/v1
kind: Deployment
metadata: {name: postgres}
spec:
  selector: {matchLabels: {app: postgres}}
  template:
    metadata: {labels: {app: postgres}}
    spec:
      containers:
        - name: postgres
          image: $postgres_image
          env:
            - {name: POSTGRES_USER, value: agni}
            - {name: POSTGRES_PASSWORD, value: agni}
            - {name: POSTGRES_DB, value: agni}
          ports: [{containerPort: 5432}]
          readinessProbe: {exec: {command: [pg_isready, -U, agni]}, periodSeconds: 2}
---
apiVersion: v1
kind: Service
metadata: {name: postgres}
spec: {selector: {app: postgres}, ports: [{port: 5432}]}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: s3}
spec:
  selector: {matchLabels: {app: s3}}
  template:
    metadata: {labels: {app: s3}}
    spec:
      containers:
        - name: s3
          image: $seaweedfs_image
          # Many small volumes, since with few a burst of uploads finds none writable and is reset.
          args: [server, -dir=/data, -s3, -s3.port=8333, -volume.max=100, -master.volumeSizeLimitMB=64]
          ports: [{containerPort: 8333}]
          readinessProbe: {tcpSocket: {port: 8333}, periodSeconds: 2}
          volumeMounts: [{name: data, mountPath: /data}]
      volumes: [{name: data, emptyDir: {}}]
---
apiVersion: v1
kind: Service
metadata: {name: s3}
spec: {selector: {app: s3}, ports: [{port: 8333}]}
YAML
  if ! kube rollout status deploy/postgres --timeout 3m >>"$out/kube-apply.log" 2>&1 ||
    ! kube rollout status deploy/s3 --timeout 3m >>"$out/kube-apply.log" 2>&1; then
    no "Postgres or SeaweedFS didn't start; see $out/kube-apply.log"
    return 1
  fi
  # The bucket is made once, as an operator makes it before installing.
  local s3port
  s3port=$(forward svc/s3 8333) || { no "no port-forward to SeaweedFS"; return 1; }
  for _ in $(seq 1 100); do
    curl -s -f -o /dev/null -X PUT "http://127.0.0.1:$s3port/agni" && break
    sleep 0.2
  done
  curl -s -f -o /dev/null "http://127.0.0.1:$s3port/agni" || { no "SeaweedFS made no bucket agni"; return 1; }
  # SeaweedFS answers on its S3 port before its volume server joins, and grows its volumes on the
  # first large upload. An upload it can't place is reset, so this waits until a 16 MiB object, two
  # chunks, goes in.
  head -c 16777216 /dev/zero >"$out/probe.bin"
  local stored=0
  for _ in $(seq 1 150); do
    curl -s -f -o /dev/null -X PUT --data-binary @"$out/probe.bin" "http://127.0.0.1:$s3port/agni/probe" && { stored=1; break; }
    sleep 0.2
  done
  [ "$stored" = 1 ] || { no "SeaweedFS stored no 16 MiB object within 30s"; return 1; }

  local store_url="postgres://agni@postgres:5432/agni?sslmode=disable"
  cat >"$out/values.yaml" <<VALUES
image:
  repository: $image
  tag: "$version"
replicas: 2
ingest:
  enabled: true
store: "$store_url"
uploads: s3://agni/uploads
publicURL: $url
trustedProxies: [${EXERCISE_POD_CIDR:-10.244.0.0/16}]
github:
  api: $ghes/api/v3
  clientID: Iv1.exercise
  allow: ["user:alice"]
caConfigMap: agni-ca
ingress:
  host: localhost
diagnostics:
  enabled: true
  interval: 5s
  key: true
telemetryHub:
  enabled: true
serve:
  s3_endpoint: http://s3:8333
  answers_store: s3://agni/answers
env:
  - {name: PGPASSWORD, value: agni}
  - {name: AWS_ACCESS_KEY_ID, value: exercise}
  - {name: AWS_SECRET_ACCESS_KEY, value: exercise}
  - {name: AWS_REGION, value: us-east-1}
VALUES
  if ! helm install agni "$root/deploy/helm/agni" -n "$namespace" -f "$out/values.yaml" --wait --timeout 5m >>"$out/helm.log" 2>&1; then
    no "the chart didn't install; see $out/helm.log"
    return 1
  fi
  local ready=0
  for _ in $(seq 1 100); do
    curl -s -f -o /dev/null --cacert "$out/ca.pem" "$url/healthz" && { ready=1; break; }
    sleep 0.2
  done
  [ "$ready" = 1 ] || { no "the chart's agni serve didn't answer through the ingress; see $out/helm.log"; return 1; }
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

  step "a serve pod refuses a write, and the ingress sends it to ingest"
  local sp code
  if ! sp=$(forward "$(agni_pods | head -1)" 8080); then
    no "no port-forward to a serve pod"
  else
    code=$(curl -s -o "$out/serve-write.json" -w '%{http_code}' -H "Authorization: Bearer $token" -H 'Content-Type: application/json' \
      -d '{"designId":"refused","design":{"title":"refused"}}' "http://127.0.0.1:$sp/agni.v1.webapi.DesignService/CreateDesign")
    if [ "$code" = 400 ] && grep -q failed_precondition "$out/serve-write.json"; then
      pass "a serve pod refuses CreateDesign with FAILED_PRECONDITION"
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
    local tries=0
    until AGNI_TOKEN=$token "$agni" designs push "$boards/$b" --id "$id" --remote "$url" >"$out/push-$id.log" 2>&1; do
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
}

replicas || true

step "result"
echo "reports in $out"
[ "$fail" = 0 ] && echo "exercise-multi-replica: ok"
exit "$fail"
