#!/usr/bin/env bash
# The azure_customer mission's exercise (agni issues 2266, 2275). It sets up a customer on their own
# Azure as an operator would, on kind with stand-ins: Azurite for Blob Storage, Postgres for the
# store, and oneauth's fake OIDC issuer labelled Entra, with one person in the allowed group and one
# outside it. It needs no Azure account.
#
#   1. Write the config with only an azure: section, and run agni serve --check on it.
#   2. Install the chart.
#   3. Sign in as the person in the group.
#   4. Drop two boards into the design container. Each manifest says the board is prepared.
#   5. Restart the pod. Open both boards. --diagnostics shows no parse.
#   6. The person outside the group is refused.
#
# The cluster kubectl points at needs ingress-nginx on this machine's port 443 and
# AGNI_IMAGE:AGNI_VERSION loaded, as `make image kind-up` leaves it. Each step prints PASS or FAIL
# with its reason, and the exercise exits non-zero on any FAIL. A step that waits on a ticket says
# which. It kills only the processes it started, and deletes the namespace it made.
#
# AZURE=live runs the same steps by hand against a sandbox subscription. It is not written yet; see
# agni issue 2266.
set -euo pipefail

agni=${AGNI:-bin/agni}
out=${EXERCISE_OUT:-/tmp/agni-exercise}/azure
root=$(cd "$(dirname "$0")/.." && pwd)
check="python3 $root/exercises/azure.py"
image=${AGNI_IMAGE:-ghcr.io/panyam/agni}
version=${AGNI_VERSION:-dev}
namespace=agni-azure-$$
url=https://localhost
# Postgres and Azurite, pinned by digest (C37), the same images hack/test_stores.sh runs.
postgres_image=postgres:17-alpine@sha256:f9cf3e1f0066f0eb0c48707d864f0ac5941e9ff454a072077d97a4d278d07d73
azurite_image=mcr.microsoft.com/azure-storage/azurite@sha256:c26024d62bf4a5b88a40968afd217234c00e1fc9a4790dc6105d1ca7979f6eec
# Azurite's well-known account and key.
account=devstoreaccount1
account_key=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==
# The two boards a customer drops, from the repo's examples, so the exercise fetches nothing.
boards=("$root/examples/tutorial-project/boards/gateway" "$root/examples/cross-probe-project/boards/jetson-cut")
# The Entra group people must be in, and the two people.
group=g-boards-team
# shellcheck source=hack/lib/fakegithub.sh
. "$root/hack/lib/fakegithub.sh"

if [ "${AZURE:-}" = live ]; then
  echo "AZURE=live is not written yet (agni issue 2266)" >&2
  exit 1
fi

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)

step() { printf '\n== %s\n' "$*"; }
fail=0
pass() { echo "PASS: $*"; }
no() { echo "FAIL: $*" >&2; fail=1; }

pids=()
kube() { kubectl -n "$namespace" "$@"; }
cleanup() {
  if [ -n "${made_namespace:-}" ]; then
    kube logs -l app.kubernetes.io/name=agni --prefix --tail=-1 >"$out/serve.log" 2>&1 || true
    kube logs deploy/azurite --tail=-1 >"$out/azurite.log" 2>&1 || true
    kube get pods,events >"$out/kube.log" 2>&1 || true
    helm uninstall agni -n "$namespace" >/dev/null 2>&1 || true
    kubectl delete namespace "$namespace" --wait=false >/dev/null 2>&1 || true
  fi
  for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done
}
trap cleanup EXIT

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

# fake_entra_start starts oneauth's fake OIDC issuer (cmd/fakeoidc) on $host over HTTPS with a
# certificate from the exercise CA, seeded with the chart's client and the two people. It sets
# entra_pid, entra_ctl (its control URL on loopback) and entra_issuer (the issuer URL a pod reaches).
fake_entra_start() {
  local host=$1 san port ctl_port
  case "$host" in *[!0-9.]*) san=DNS:$host ;; *) san=IP:$host ;; esac
  openssl req -newkey rsa:2048 -nodes -subj "/CN=$host" -keyout "$out/entra.key" -out "$out/entra.csr" 2>/dev/null
  printf 'subjectAltName=%s\n' "$san" >"$out/entra-san.ext"
  openssl x509 -req -in "$out/entra.csr" -CA "$out/ca.pem" -CAkey "$out/ca.key" -CAcreateserial -days 1 \
    -extfile "$out/entra-san.ext" -out "$out/entra.pem" 2>/dev/null
  port=$(python3 -c 'import socket,sys; s=socket.socket(); s.bind((sys.argv[1],0)); print(s.getsockname()[1])' "$host")
  ctl_port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')
  entra_secret=$(openssl rand -hex 20)
  cat >"$out/entra-seed.json" <<EOF
{"clients": [{"id": "agni-exercise", "secret": "$entra_secret", "redirect_uris": ["$url/signin/oidc/callback/"]}],
 "users": [{"sub": "u-ada", "claims": {"email": "ada@contoso.example", "email_verified": true, "groups": ["$group"]}},
           {"sub": "u-eve", "claims": {"email": "eve@contoso.example", "email_verified": true, "groups": ["g-other"]}}]}
EOF
  (cd "$root" && go build -o "$out/fakeoidc" github.com/panyam/oneauth/oauth2/oidc/oidctest/cmd/fakeoidc) || return 1
  "$out/fakeoidc" --seed "$out/entra-seed.json" --addr "127.0.0.1:$ctl_port" --listen "$host:$port" \
    --base-url "https://$host:$port" --tls-cert "$out/entra.pem" --tls-key "$out/entra.key" >>"$out/fakeoidc.log" 2>&1 &
  entra_pid=$!
  entra_ctl=http://127.0.0.1:$ctl_port
  for _ in $(seq 1 100); do
    curl -s -o /dev/null "$entra_ctl/" && break
    sleep 0.1
  done
  entra_issuer=$(curl -s "$entra_ctl/" | python3 -c 'import json,sys; print(json.load(sys.stdin)["issuer"])') || return 1
}

step "1. write the config with only an azure: section, and run agni serve --check on it"
# The block #2267 proposes. Every Azure setting lives in it, and nothing else names one.
cat >"$out/serve.yaml" <<YAML
azure:
  tenant: contoso.onmicrosoft.com
  identity: {client_id: 00000000-0000-0000-0000-000000000001}
  storage:
    account: $account
    endpoint: http://azurite:10000/{account}
    uploads: agni/uploads
    answers: agni/answers
    designs: [{name: boards, container: designs, prefix: ""}]
  postgres: {host: postgres, database: agni, role: agni, schema: agni}
  signin: {client_id: agni-exercise, client_secret: env:AGNI_OIDC_SECRET, allow: [group:$group], label: Contoso}
YAML
if "$agni" serve --config "$out/serve.yaml" --check >"$out/check.log" 2>&1; then
  pass "agni serve --check passed on a config with only an azure: section"
else
  no "agni serve --check refused the azure: section (agni issues 2267 and 2269): $(head -1 "$out/check.log")"
fi

# The steps after this run the chart with the flat settings the azure: section stands for, so they
# test the rest of the setup while step 1 waits on #2267.
cluster() {
  step "2. install the chart over Azurite, Postgres and a fake Entra issuer"
  if ! kubectl get nodes >/dev/null 2>&1; then
    no "kubectl reaches no cluster; run make image kind-up first"
    return 1
  fi
  local host
  host=$(exercise_host kind)
  [ -n "$host" ] || { no "found no address the cluster reaches; set EXERCISE_HOST"; return 1; }
  exercise_ca "$out"
  fake_entra_start "$host" || { no "the fake Entra issuer didn't start; see $out/fakeoidc.log"; return 1; }
  pids+=("$entra_pid")

  kubectl create namespace "$namespace" >/dev/null && made_namespace=1
  openssl rand -hex 32 >"$out/connections.key"
  printf 'unused' >"$out/github-client-secret"
  printf 'unused' >"$out/github-webhook-secret"
  printf '%s' "$entra_secret" >"$out/oidc-client-secret"
  openssl rand -hex 32 >"$out/diagnostics-key"
  kube create secret generic agni --from-file=connections-key="$out/connections.key" \
    --from-file=github-client-secret="$out/github-client-secret" --from-file=github-webhook-secret="$out/github-webhook-secret" \
    --from-file=oidc-client-secret="$out/oidc-client-secret" --from-file=diagnostics-key="$out/diagnostics-key" >/dev/null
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
metadata: {name: azurite}
spec:
  selector: {matchLabels: {app: azurite}}
  template:
    metadata: {labels: {app: azurite}}
    spec:
      containers:
        - name: azurite
          image: $azurite_image
          args: [azurite-blob, --blobHost, 0.0.0.0, --skipApiVersionCheck, --loose]
          ports: [{containerPort: 10000}]
          readinessProbe: {tcpSocket: {port: 10000}, periodSeconds: 2}
---
apiVersion: v1
kind: Service
metadata: {name: azurite}
spec: {selector: {app: azurite}, ports: [{port: 10000}]}
YAML
  if ! kube rollout status deploy/postgres --timeout 3m >>"$out/kube-apply.log" 2>&1 ||
    ! kube rollout status deploy/azurite --timeout 3m >>"$out/kube-apply.log" 2>&1; then
    no "Postgres or Azurite didn't start; see $out/kube-apply.log"
    return 1
  fi
  local azport
  azport=$(forward svc/azurite 10000) || { no "no port-forward to Azurite"; return 1; }
  azurite="http://127.0.0.1:$azport/{account}"
  for _ in $(seq 1 100); do curl -s -o /dev/null "http://127.0.0.1:$azport/" && break; sleep 0.2; done
  # An operator makes the containers before installing. The design container is readable by anyone,
  # as agni's own Azurite tests make theirs, since agni mounts it through no connection.
  $check container --endpoint "$azurite" --account "$account" --key "$account_key" --container agni ||
    { no "Azurite made no container agni"; return 1; }
  $check container --endpoint "$azurite" --account "$account" --key "$account_key" --container designs --public ||
    { no "Azurite made no container designs"; return 1; }
  # A mount over an empty container is refused, and the chart then never turns ready, so the drop
  # container holds a note before the install, as an operator's first file might.
  printf 'Drop each board in a folder of its own.\n' >"$out/README.txt"
  $check put --endpoint "$azurite" --account "$account" --key "$account_key" --container designs --prefix _about "$out/README.txt" ||
    { no "could not put a note into the design container"; return 1; }

  local store_url="postgres://agni@postgres:5432/agni?sslmode=disable"
  cat >"$out/values.yaml" <<VALUES
image:
  repository: $image
  tag: "$version"
store: "$store_url"
uploads: azblob://$account/agni/uploads
publicURL: $url
trustedProxies: [${EXERCISE_POD_CIDR:-10.244.0.0/16}]
# The chart refuses to install without a GitHub App, even when people sign in with Entra alone. With
# no allow list the App signs no one in, so a placeholder stands in until the chart takes none.
github:
  clientID: Iv1.unused-exercise
oidc:
  issuer: $entra_issuer
  clientID: agni-exercise
  allow: ["group:$group"]
  label: Contoso
caConfigMap: agni-ca
ingress:
  host: localhost
diagnostics:
  enabled: true
  interval: 2s
  key: true
azure:
  azblobEndpoint: http://azurite:10000/{account}
bootstrap:
  mounts:
    - {id: boards, source: azblob://$account/designs}
serve:
  answers_store: azblob://$account/agni/answers
  ingest_mount: [boards]
  # Azurite sends no Event Grid events, so the server polls the container.
  poll: 3s
env:
  - {name: PGPASSWORD, value: agni}
  - {name: AZURE_STORAGE_KEY, value: "$account_key"}
VALUES
  if ! helm install agni "$root/deploy/helm/agni" -n "$namespace" -f "$out/values.yaml" --wait --timeout 5m >>"$out/helm.log" 2>&1; then
    no "the chart didn't install; see $out/helm.log"
    return 1
  fi
  local ready=0
  for _ in $(seq 1 150); do
    curl -s -f -o /dev/null --cacert "$out/ca.pem" "$url/readyz" && { ready=1; break; }
    sleep 0.2
  done
  [ "$ready" = 1 ] || { no "the chart's agni serve wasn't ready through the ingress; see $out/helm.log"; return 1; }
  pass "the chart serves behind the ingress over Postgres and Azurite, signing in through the fake Entra issuer"
  kube exec deploy/agni -- agni token create admin --store "$store_url" >"$out/admin.token" 2>>"$out/helm.log" ||
    { no "no admin token; see $out/helm.log"; return 1; }
  local token
  token=$(cat "$out/admin.token")

  step "3. sign in as a person in the group"
  $check signin --base "$url" --ca "$out/ca.pem" --ctl "$entra_ctl" --sub u-ada || no "ada, in $group, could not sign in"

  step "4. drop two boards into the design container, and each is prepared before anyone opens it"
  local b designs=()
  for b in "${boards[@]}"; do
    local name
    name=$(basename "$b")
    $check put --endpoint "$azurite" --account "$account" --key "$account_key" --container designs --prefix "$name" \
      "$b"/*.kicad_sch "$b"/*.kicad_pcb || { no "could not drop $name into the design container"; continue; }
    designs+=("designs/$name")
  done
  $check prepared --base "$url" --token "$token" --ca "$out/ca.pem" --timeout 300 "${designs[@]}" ||
    no "a dropped board was not prepared before anyone opened it (agni issue 2268); see $out/serve.log"

  step "5. restart the pod, open both boards, and the diagnostics show no parse"
  kube rollout restart deploy/agni >/dev/null
  kube rollout status deploy/agni --timeout 3m >>"$out/helm.log" 2>&1 || { no "the restarted pod didn't come up"; return 1; }
  for _ in $(seq 1 150); do curl -s -f -o /dev/null --cacert "$out/ca.pem" "$url/readyz" && break; sleep 0.2; done
  local since
  since=$(python3 -c 'import time; print(time.time())')
  $check open --base "$url" --token "$token" --ca "$out/ca.pem" "${designs[@]}" || no "a board didn't open from its parts after the restart"
  # A design line comes with the next interval, 2s on.
  sleep 5
  kube logs deploy/agni --tail=-1 >"$out/restarted.log" 2>&1 || true
  $check no-parse --since "$since" "$out/restarted.log" || no "the restarted pod parsed a board it should have opened from parts"

  step "6. a person outside the group is refused"
  $check signin --base "$url" --ca "$out/ca.pem" --ctl "$entra_ctl" --sub u-eve --refused || no "eve, outside $group, was not refused"
}

cluster || true

step "result"
echo "reports in $out"
[ "$fail" = 0 ] && echo "exercise-azure: ok"
exit "$fail"
