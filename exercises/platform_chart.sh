#!/usr/bin/env bash
# The platform-chart mission's exercise (agni issues 2378 and 2379). A team's platform deploys every
# app through its own Helm chart, exercises/platform-chart here, which runs agni's serve pods. agni's
# chart renders only the ingest and hub pods (render.only, agni issue 2375), and the platform chart
# pastes them into its release. The steps check that one serve.yaml starts every role, the chart
# renders only those pieces, the release installs, a push through the public route reaches ingest,
# a design with a library opens from its file link on a serve pod,
# Jetson opens through it, an upgrade to another build keeps it open, and the hub's tap names each
# pod and its role.
#
# Step 1 runs bin/agni on this machine. The rest need the cluster kubectl points at to have
# ingress-nginx on port 443, and AGNI_IMAGE at AGNI_VERSION and at AGNI_NEXT_VERSION loaded, as the
# exercise's make rule leaves it.
#
# A step a mission ticket still has to fix prints WAIT #N and doesn't fail the run. Once GitHub
# reports #N closed, the same step has to pass, and a failure prints FAIL. Without gh every wait
# stands. The exercise exits non-zero on any FAIL, kills only what it started, and deletes the
# namespace it made.
set -euo pipefail

agni=${AGNI:-bin/agni}
case $agni in /*) ;; *) agni=$PWD/$agni ;; esac
boards=${SAMPLES_BOARDS:-tools/samples/boards}
board_list=${EXERCISE_BOARDS:-glasgow-revC3 jetson-agx-thor-baseboard}
out=${EXERCISE_OUT:-/tmp/agni-exercise}/platform-chart
root=$(cd "$(dirname "$0")/.." && pwd)
mr="python3 $root/exercises/multi_replica.py"
check="python3 $root/exercises/platform_chart.py"
image=${AGNI_IMAGE:-ghcr.io/panyam/agni}
version=${AGNI_VERSION:-dev}
next_version=${AGNI_NEXT_VERSION:-$version-next}
namespace=agni-platform-$$
url=https://localhost

# shellcheck source=hack/lib/kindstack.sh
. "$root/hack/lib/kindstack.sh"
helm_releases=(web)

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)
read -r -a board_names <<<"$board_list"
jetson=$(tr '[:upper:]' '[:lower:]' <<<"${board_names[${#board_names[@]}-1]}")

step() { printf '\n== %s\n' "$*"; }
fail=0
pass() { echo "PASS: $*"; }
no() { echo "FAIL: $*" >&2; fail=1; }

pids=()
cleanup() {
  if [ -n "${made_namespace:-}" ]; then
    kube logs -l app=web --prefix --tail=-1 >"$out/web.log" 2>&1 || true
  fi
  kindstack_cleanup
}
trap cleanup EXIT

# The tickets the steps wait on, and which of them GitHub reports closed.
closed=" "
if command -v gh >/dev/null 2>&1; then
  for n in 2372 2373 2374 2377 2380 2382 2385 2390; do
    [ "$(gh issue view "$n" --repo panyam/agni --json state -q .state 2>/dev/null)" = CLOSED ] && closed+="$n "
  done
else
  echo "no gh on the PATH, so every WAIT stands"
fi

# waits reports a step that fails while tickets $1 (space-separated) are open: WAIT while any is
# open, FAIL once all are closed.
waits() {
  local tickets=$1 n open=()
  shift
  for n in $tickets; do [[ $closed == *" $n "* ]] || open+=("#$n"); done
  if [ ${#open[@]} -gt 0 ]; then
    echo "WAIT ${open[*]}: $*"
  else
    no "$* (#${tickets// /, #} closed, so this step has to pass)"
  fi
}

# free_port prints a port nothing on loopback listens on.
free_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])'; }

step "one serve.yaml starts the ingest and the serve role"
# Every key a platform keeps in one file, the ingest-only poll among them. --role is the only thing
# that differs between the pods.
mkdir -p "$out/one/files"
cat >"$out/one/serve.yaml" <<EOF
store: sqlite://$out/one/agni.db
uploads: file://$out/one/files
answers_store: file://$out/one/answers
poll: 5m
warm_seeds: false
EOF
refused=()
for role in ingest serve; do
  port=$(free_port)
  # From inside $out/one, so it finds no ./web and serves the API alone, whatever the checkout holds.
  (cd "$out/one" && exec "$agni" serve --role "$role" --config "$out/one/serve.yaml" --addr "127.0.0.1:$port") >"$out/one/$role.log" 2>&1 &
  srv=$!
  up=0
  for _ in $(seq 1 100); do
    kill -0 "$srv" 2>/dev/null || break
    curl -s -f -o /dev/null "http://127.0.0.1:$port/healthz" && { up=1; break; }
    sleep 0.1
  done
  kill "$srv" 2>/dev/null || true
  wait "$srv" 2>/dev/null || true
  [ "$up" = 1 ] || refused+=("--role $role: $(grep -m1 '^error:' "$out/one/$role.log" || tail -1 "$out/one/$role.log")")
done
if [ ${#refused[@]} = 0 ]; then
  pass "--role ingest and --role serve both start from one serve.yaml that names poll"
else
  waits 2374 "one serve.yaml doesn't start every role. ${refused[*]}"
fi

# agni_values writes the values agni's chart renders the ingest and hub pods with, at image tag $1.
agni_values() {
  cat >"$out/agni-values.yaml" <<VALUES
image:
  repository: $image
  tag: "$1"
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
}

# render writes agni's ingest and hub pieces at image tag $1 to $out/agni-pieces.yaml. They hold the
# one serve.yaml, agni-serve, that the platform's serve pods read too (agni issue 2374).
render() {
  agni_values "$1"
  helm template agni "$root/deploy/helm/agni" -n "$namespace" -f "$out/agni-values.yaml" \
    --set 'render.only={ingest,hub}' >"$out/agni-pieces.yaml" 2>"$out/render.err"
}

# platform installs or upgrades the platform's release, web, running agni's serve role at image
# tag $1, with agni's pieces pasted in.
platform() {
  render "$1" || return 1
  helm upgrade --install web "$root/exercises/platform-chart" -n "$namespace" --wait --timeout 6m \
    --set image="$image:$1" \
    --set-json 'args=["serve","--config=/etc/app/serve.yaml","--role=serve","--ingest-url=http://agni-ingest:80"]' \
    --set configMap=agni-serve \
    --set 'secretMounts[0].name=agni' --set 'secretMounts[0].path=/run/secrets/agni' \
    --set 'secretMounts[1].name=agni-ca' --set 'secretMounts[1].path=/etc/agni/ca' \
    --set env.PGPASSWORD=agni --set env.AWS_ACCESS_KEY_ID=exercise --set env.AWS_SECRET_ACCESS_KEY=exercise \
    --set env.AWS_REGION=us-east-1 --set env.SSL_CERT_DIR=/etc/ssl/certs:/etc/agni/ca \
    --set env.OTEL_EXPORTER_OTLP_ENDPOINT=http://agni-telemetry:4318 \
    --set host=localhost --set tlsSecret=agni-tls \
    --set-string 'ingressAnnotations.nginx\.ingress\.kubernetes\.io/upstream-hash-by=$http_x_agni_design' \
    --set-file extraManifests="$out/agni-pieces.yaml" >>"$out/helm.log" 2>&1
}

pods_of() { kube get pods -l "$1" --field-selector=status.phase=Running -o name; }
serve_pods() { pods_of app=web; }
ingest_pods() { pods_of app.kubernetes.io/name=agni,app.kubernetes.io/component=ingest; }

cluster() {
  step "agni's chart renders only the ingest and hub pieces"
  kindstack_up || return 1
  kube create secret generic agni-ca --from-file=exercise-ca.pem="$out/ca.pem" >/dev/null
  if ! render "$version"; then
    no "helm template refused render.only={ingest,hub}: $(cat "$out/render.err")"
    return 1
  fi
  local got want="ConfigMap/agni-serve Deployment/agni-ingest Deployment/agni-telemetry Service/agni-ingest Service/agni-telemetry"
  got=$(awk '/^kind:/{k=$2} /^  name:/&&k{print k"/"$2; k=""}' "$out/agni-pieces.yaml" | sort | xargs)
  if [ "$got" = "$want" ]; then
    pass "render.only={ingest,hub} renders $got"
  else
    no "render.only={ingest,hub} renders $got; want $want"
  fi

  step "the platform's chart installs agni's serve pods, with agni's pieces pasted in"
  if ! platform "$version"; then
    no "the platform's release didn't install; see $out/helm.log"
    return 1
  fi
  local ready=0
  for _ in $(seq 1 100); do
    curl -s -f -o /dev/null --cacert "$out/ca.pem" "$url/healthz" && { ready=1; break; }
    sleep 0.2
  done
  [ "$ready" = 1 ] || { no "nothing answered $url/healthz through the platform's route"; return 1; }
  pass "$(serve_pods | wc -l | tr -d ' ') serve pods from the platform's chart and $(ingest_pods | wc -l | tr -d ' ') ingest pod from agni's pieces, behind one route for every path"
  kube exec deploy/agni-ingest -- agni token create admin --store "$store_url" >"$out/admin.token" 2>>"$out/helm.log" ||
    { no "no admin token; see $out/helm.log"; return 1; }
  local token
  token=$(cat "$out/admin.token")

  step "a push through the public route reaches ingest"
  local b id ip
  for b in "${board_names[@]}"; do
    id=$(tr '[:upper:]' '[:lower:]' <<<"$b")
    # Each board is the first revision of a series of its own, named so a second push finds it, and
    # push writes nothing into the fetched samples (agni issue 2432).
    AGNI_TOKEN=$token "$agni" series create --id "$id" --title "$b" --remote "$url" >/dev/null 2>&1 || true
    if AGNI_TOKEN=$token "$agni" designs push "$boards/$b" --id "$id" --series "series/$id" --remote "$url" >"$out/push-$id.log" 2>&1; then
      pass "$b: pushed through $url, which sends every path to the serve pods"
    else
      waits 2372 "$b: the push through $url failed, since the route sends writes to the serve pods: $(grep -m1 -io 'failed_precondition[^"]*' "$out/push-$id.log" || tail -1 "$out/push-$id.log")"
      # Until a serve pod passes writes on, push straight to the ingest Service, so the steps after
      # this one run. SeaweedFS in kind resets about one large upload in three, so it tries three times.
      ip=${ip:-$(forward svc/agni-ingest 80)} || { no "no port-forward to agni-ingest"; return 1; }
      local tries=0
      until AGNI_TOKEN=$token "$agni" designs push "$boards/$b" --id "$id" --series "series/$id" --remote "http://127.0.0.1:$ip" >"$out/push-$id.direct.log" 2>&1; do
        tries=$((tries + 1))
        [ "$tries" -lt 3 ] || { no "$b: the push to agni-ingest failed three times; see $out/push-$id.direct.log"; continue 2; }
      done
    fi
    if AGNI_TOKEN=$token "$agni" operations list --design "$id" --state "done" --remote "$url" >"$out/ops-$id.log" 2>&1 && [ -s "$out/ops-$id.log" ]; then
      pass "$b: ingest prepared it as $(head -1 "$out/ops-$id.log" | cut -d' ' -f1)"
    else
      no "$b: no done operation after the push; see $out/ops-$id.log"
    fi
  done

  step "a design with a library opens from its file link on a serve pod"
  # gateway's design.yaml extends the tutorial project, so push keeps that project as a library and
  # a rule set, and the design reads under the library. A link to the design's file has to read the
  # design by name, libraries and all, or a serve pod looks for its parts under a key ingest never
  # wrote (agni issue 2385). A serve pod that started before the library was pushed also needs its
  # view (agni issue 2390).
  ip=${ip:-$(forward svc/agni-ingest 80)} || { no "no port-forward to agni-ingest"; return 1; }
  AGNI_TOKEN=$token "$agni" series create --id gateway --title gateway --remote "http://127.0.0.1:$ip" >/dev/null 2>&1 || true
  if ! AGNI_TOKEN=$token "$agni" designs push "$root/examples/tutorial-project/boards/gateway" --id gateway --series series/gateway --remote "http://127.0.0.1:$ip" >"$out/push-gateway.log" 2>&1; then
    no "gateway: the push to agni-ingest failed; see $out/push-gateway.log"
  elif ! AGNI_TOKEN=$token "$agni" operations list --design gateway --state "done" --remote "$url" >"$out/ops-gateway.log" 2>&1 || ! [ -s "$out/ops-gateway.log" ]; then
    no "gateway: no done operation after the push; see $out/ops-gateway.log"
  elif $check file-link --base "$url" --token "$token" --ca "$out/ca.pem" --id gateway >"$out/file-link.out" 2>"$out/file-link.err"; then
    pass "$(cat "$out/file-link.out")"
  else
    waits "2385 2390" "$(tail -1 "$out/file-link.err")"
  fi

  step "Jetson opens through the public route"
  if $mr open --base "$url" --token "$token" --ca "$out/ca.pem" --id "$jetson" --opens 1 --snapshot-id exercise >/dev/null 2>"$out/open.err"; then
    pass "designs/$jetson opened from a serve pod of the platform's chart"
  else
    no "designs/$jetson didn't open: $(cat "$out/open.err")"
  fi

  step "Jetson opens across two serve pods, with no design affinity"
  # A route that can't hash on X-Agni-Design may send a board's catalog to one serve pod and its
  # layers to another. The second finds the snapshot in the store (agni issue 2382).
  local p1 p2 f1 f2
  read -r p1 p2 <<<"$(serve_pods | head -2 | xargs)"
  if [ -z "$p2" ]; then
    no "fewer than two serve pods to split Jetson's open across"
  elif ! f1=$(forward "$p1" 8080) || ! f2=$(forward "$p2" 8080); then
    no "no port-forward to the serve pods"
  elif $check split-open --first "http://127.0.0.1:$f1" --second "http://127.0.0.1:$f2" --token "$token" --id "$jetson" >"$out/split.out" 2>"$out/split.err"; then
    pass "$(cat "$out/split.out")"
  else
    waits 2382 "$(tail -1 "$out/split.err")"
  fi

  step "an upgrade to another build keeps Jetson open"
  rm -f "$out/loop.stop"
  $check loop --base "$url" --token "$token" --ca "$out/ca.pem" --id "$jetson" --stop "$out/loop.stop" \
    --result "$out/loop.json" --settle "${EXERCISE_SETTLE:-120}" 2>"$out/loop.err" &
  local loop=$!
  pids+=("$loop")
  sleep 3
  if ! platform "$next_version"; then
    no "the upgrade to $next_version didn't finish; see $out/helm.log"
  fi
  touch "$out/loop.stop"
  wait "$loop" || true
  local summary
  summary=$(python3 -c 'import json,sys; c=json.load(open(sys.argv[1])); print("%d opens ok, %d FAILED_PRECONDITION, %d other errors, the last %s" % (c["ok"], c["failed_precondition"], c["other"], c["last"]))' "$out/loop.json" 2>/dev/null || echo "no result; see $out/loop.err")
  if python3 -c 'import json,sys; c=json.load(open(sys.argv[1])); sys.exit(0 if c["ok"] and not c["failed_precondition"] and not c["other"] else 1)' "$out/loop.json" 2>/dev/null; then
    pass "from $version to $next_version while Jetson opened in a loop: $summary"
  else
    waits "2373 2380" "from $version to $next_version while Jetson opened in a loop: $summary. $(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["first_error"])' "$out/loop.json" 2>/dev/null)"
  fi

  step "the hub's tap names each pod and its role"
  local tp pods=()
  tp=$(forward svc/agni-telemetry 9464) || { no "no port-forward to the hub's tap"; return 1; }
  for p in $(serve_pods); do pods+=("$p=serve"); done
  for p in $(ingest_pods); do pods+=("$p=ingest"); done
  if $check tap-roles --base "http://127.0.0.1:$tp" --timeout 60 "${pods[@]}" >"$out/tap.out" 2>"$out/tap.err"; then
    pass "$(cat "$out/tap.out")"
  else
    waits 2377 "$(cat "$out/tap.err")"
  fi
}

cluster || true
exit "$fail"
