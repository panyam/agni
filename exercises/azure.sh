#!/usr/bin/env bash
# The azure_customer mission's exercise (agni issues 2266, 2275). It sets up a customer on their own
# Azure as an operator would, and walks six steps:
#
#   1. Write chart values whose Azure settings are one azure: section, install, and run agni serve
#      --check in the pod.
#   2. The server is ready behind the ingress.
#   3. Sign in as the person in the group.
#   4. Drop two boards into the design container. Each manifest says the board is prepared.
#   5. Restart the pod. Open both boards. --diagnostics shows no parse, and the uploads cache, bounded
#      at 1 byte, was trimmed.
#   6. The person outside the group is refused.
#
# By default it runs on kind with stand-ins: Azurite for Blob Storage, Postgres for the store, and
# oneauth's fake OIDC issuer labelled Entra, with one person in the allowed group and one outside it.
# It needs no Azure account. The cluster kubectl points at needs ingress-nginx on this machine's port
# 443 and AGNI_IMAGE:AGNI_VERSION loaded, as `make image kind-up` leaves it.
#
# AZURE=live runs the same steps against a sandbox subscription (agni issue 2266), by hand: steps 3
# and 6 sign in through Entra's device flow, and the operator types each code in a browser. It
# expects what "What to make in Azure first" in guide/deploying.md lists, named by the AZURE_*
# variables below, kubectl pointing at the AKS cluster, an `az login` with Storage Blob Data
# Contributor on the account, and bin/agni from `make agni`. It makes two containers, a namespace
# and a release, and removes them at the end unless KEEP=1. DRY_RUN=1 checks the variables and
# renders the chart, and touches no Azure.
#
# Each step prints PASS or FAIL with its reason, and the exercise exits non-zero on any FAIL. It kills
# only the processes it started, and deletes only what it made.
set -euo pipefail

out=${EXERCISE_OUT:-/tmp/agni-exercise}/azure
root=$(cd "$(dirname "$0")/.." && pwd)
check="python3 $root/exercises/azure.py"
image=${AGNI_IMAGE:-ghcr.io/panyam/agni}
version=${AGNI_VERSION:-dev}
namespace=agni-azure-$$
# The two boards a customer drops, from the repo's examples, so the exercise fetches nothing.
boards=("$root/examples/tutorial-project/boards/gateway" "$root/examples/cross-probe-project/boards/jetson-cut")
# shellcheck source=hack/lib/fakegithub.sh
. "$root/hack/lib/fakegithub.sh"

rm -rf "$out"
mkdir -p "$out"
out=$(cd "$out" && pwd)

step() { printf '\n== %s\n' "$*"; }
fail=0
pass() { echo "PASS: $*"; }
no() { echo "FAIL: $*" >&2; fail=1; }

pids=()
kube() { kubectl -n "$namespace" "$@"; }
# undo holds what cleanup runs, newest first, for what this run made beyond the namespace.
undo=()
cleanup() {
  if [ -n "${made_namespace:-}" ]; then
    kube logs -l app.kubernetes.io/name=agni --prefix --tail=-1 >"$out/serve.log" 2>&1 || true
    kube logs deploy/azurite --tail=-1 >"$out/azurite.log" 2>&1 || true
    kube get pods,events >"$out/kube.log" 2>&1 || true
  fi
  if [ "${KEEP:-}" = 1 ]; then
    echo "KEEP=1: left namespace $namespace and what it uses in place" >&2
  else
    local i
    for ((i = ${#undo[@]} - 1; i >= 0; i--)); do eval "${undo[$i]}" >/dev/null 2>&1 || true; done
    if [ -n "${made_namespace:-}" ]; then
      helm uninstall agni -n "$namespace" >/dev/null 2>&1 || true
      kubectl delete namespace "$namespace" --wait=false >/dev/null 2>&1 || true
    fi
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

# Each setup sets these for the steps: url, the public URL; ca, the CA file the steps trust, empty
# for the system's; store_url, the store a token is made in; designs, filled by step 4; and the
# functions drop (a board folder and the name to drop it under), signin_in and signin_out.
ca=
curl_ca() { if [ -n "$ca" ]; then printf '%s\n' --cacert "$ca"; fi; }

# --- kind ------------------------------------------------------------------------------------------

# Postgres and Azurite, pinned by digest (C37), the same images hack/test_stores.sh runs.
postgres_image=postgres:17-alpine@sha256:f9cf3e1f0066f0eb0c48707d864f0ac5941e9ff454a072077d97a4d278d07d73
azurite_image=mcr.microsoft.com/azure-storage/azurite@sha256:c26024d62bf4a5b88a40968afd217234c00e1fc9a4790dc6105d1ca7979f6eec
# Azurite's well-known account and key.
account=devstoreaccount1
account_key=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==
# The Entra group people must be in on kind.
group=g-boards-team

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

setup_kind() {
  url=https://localhost
  store_url="postgres://agni@postgres:5432/agni?sslmode=disable"
  if ! kubectl get nodes >/dev/null 2>&1; then
    no "kubectl reaches no cluster; run make image kind-up first"
    return 1
  fi
  local host
  host=$(exercise_host kind)
  [ -n "$host" ] || { no "found no address the cluster reaches; set EXERCISE_HOST"; return 1; }
  exercise_ca "$out"
  ca=$out/ca.pem
  fake_entra_start "$host" || { no "the fake Entra issuer didn't start; see $out/fakeoidc.log"; return 1; }
  pids+=("$entra_pid")

  kubectl create namespace "$namespace" >/dev/null && made_namespace=1
  openssl rand -hex 32 >"$out/connections.key"
  printf '%s' "$entra_secret" >"$out/oidc-client-secret"
  openssl rand -hex 32 >"$out/diagnostics-key"
  kube create secret generic agni --from-file=connections-key="$out/connections.key" \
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
  # An operator makes the containers before installing, and the design container starts empty. It is
  # readable by anyone, as agni's own Azurite tests make theirs, since agni mounts it through no
  # connection.
  $check container --endpoint "$azurite" --account "$account" --key "$account_key" --container agni ||
    { no "Azurite made no container agni"; return 1; }
  $check container --endpoint "$azurite" --account "$account" --key "$account_key" --container designs --public ||
    { no "Azurite made no container designs"; return 1; }

  # Every Azure setting is in azure:. The stand-ins differ from Azure in three keys: the Blob
  # endpoint is Azurite's, Postgres takes a password rather than an Entra token, and sign-in goes to
  # the fake issuer rather than the tenant's. env holds the two stand-in credentials, Azurite's key
  # and Postgres's password, where a customer's pod would sign in as its workload identity.
  cat >"$out/values.yaml" <<VALUES
image:
  repository: $image
  tag: "$version"
publicURL: $url
trustedProxies: [${EXERCISE_POD_CIDR:-10.244.0.0/16}]
caConfigMap: agni-ca
ingress:
  host: localhost
diagnostics:
  enabled: true
  interval: 2s
  key: true
azure:
  tenant: contoso.onmicrosoft.com
  identity: {clientId: 00000000-0000-0000-0000-000000000001}
  storage:
    account: $account
    endpoint: http://azurite:10000/{account}
    uploads: agni/uploads
    answers: agni/answers
    designs: [{name: boards, container: designs}]
  postgres: {host: postgres, port: "5432", database: agni, role: agni, auth: password, sslmode: disable}
  signin: {issuer: "$entra_issuer", clientId: agni-exercise, allow: ["group:$group"], label: Contoso}
$(common_values)
env:
  - {name: PGPASSWORD, value: agni}
  - {name: AZURE_STORAGE_KEY, value: "$account_key"}
VALUES
}

# drop_kind puts the board files in $1 into the design container under the folder $2.
drop_kind() {
  $check put --endpoint "$azurite" --account "$account" --key "$account_key" --container designs --prefix "$2" \
    "$1"/*.kicad_sch "$1"/*.kicad_pcb
}
signin_in_kind() { $check signin --base "$url" --ca "$ca" --ctl "$entra_ctl" --sub u-ada || no "ada, in $group, could not sign in"; }
signin_out_kind() { $check signin --base "$url" --ca "$ca" --ctl "$entra_ctl" --sub u-eve --refused || no "eve, outside $group, was not refused"; }

# --- live ------------------------------------------------------------------------------------------

# The sandbox the live run reads, each a variable an operator sets. The defaults are the guide's.
live_vars=(AZURE_TENANT AZURE_IDENTITY_CLIENT_ID AZURE_STORAGE_ACCOUNT AZURE_PG_HOST AZURE_PG_ROLE
  AZURE_SIGNIN_CLIENT_ID AZURE_SIGNIN_SECRET AZURE_GROUP AZURE_PUBLIC_URL AZURE_TLS_CERT AZURE_TLS_KEY AZURE_POD_CIDR)
# run is this run's suffix for the containers and the design folders it makes, so a store or an
# account that kept an earlier run's never collides with this one's.
run=$(date +%m%d%H%M)$$
agni=${AGNI:-$root/bin/agni}

setup_live() {
  local v missing=()
  for v in "${live_vars[@]}"; do [ -n "${!v:-}" ] || missing+=("$v"); done
  if [ ${#missing[@]} -gt 0 ]; then
    no "AZURE=live needs ${missing[*]}; see the comment at the top of this script"
    return 1
  fi
  url=${AZURE_PUBLIC_URL%/}
  local host=${url#https://}
  local db=${AZURE_PG_DATABASE:-agni} schema=${AZURE_PG_SCHEMA:-agni}
  store_url="postgres://$AZURE_PG_ROLE@$AZURE_PG_HOST/$db?azure_auth=entra&search_path=$schema&sslmode=require"
  live_agni=agni-ex-$run
  live_drop=designs-ex-$run
  # No stand-ins: Blob Storage and Postgres sign in as the workload identity, and people sign in
  # through the tenant's own issuer.
  cat >"$out/values.yaml" <<VALUES
image:
  repository: $image
  tag: "$version"
publicURL: $url
trustedProxies: [$AZURE_POD_CIDR]
ingress:
  host: $host
diagnostics:
  enabled: true
  interval: 2s
  key: true
azure:
  tenant: $AZURE_TENANT
  identity: {clientId: $AZURE_IDENTITY_CLIENT_ID}
  storage:
    account: $AZURE_STORAGE_ACCOUNT
    uploads: $live_agni/uploads
    answers: $live_agni/answers
    designs: [{name: boards, container: $live_drop}]
  postgres: {host: $AZURE_PG_HOST, database: $db, role: $AZURE_PG_ROLE, schema: $schema}
  signin: {clientId: $AZURE_SIGNIN_CLIENT_ID, allow: ["group:$AZURE_GROUP"], label: Sandbox}
$(common_values)
VALUES
  if [ "${DRY_RUN:-}" = 1 ]; then
    if helm template agni "$root/deploy/helm/agni" -n "$namespace" -f "$out/values.yaml" >"$out/rendered.yaml" 2>"$out/helm.log"; then
      pass "DRY_RUN: the chart renders from the azure: values in $out/values.yaml, into $out/rendered.yaml"
    else
      no "DRY_RUN: the chart refused the values; see $out/helm.log"
    fi
    cat <<EOF
DRY_RUN: a live run would make, and remove at the end unless KEEP=1:
  az storage container create --auth-mode login --account-name $AZURE_STORAGE_ACCOUNT --name $live_agni
  az storage container create --auth-mode login --account-name $AZURE_STORAGE_ACCOUNT --name $live_drop
  kubectl create namespace $namespace, with Secrets agni and agni-tls from AZURE_TLS_CERT and AZURE_TLS_KEY
  helm install agni deploy/helm/agni -n $namespace -f $out/values.yaml
and sign in twice with $agni login --remote $url --with oidc.
EOF
    return 1
  fi
  [ -x "$agni" ] || { no "no agni at $agni; run make agni"; return 1; }
  az account show >/dev/null 2>&1 || { no "az has no signed-in account; run az login"; return 1; }
  kubectl get nodes >/dev/null 2>&1 || { no "kubectl reaches no cluster; point it at the AKS cluster"; return 1; }
  local c
  for c in "$live_agni" "$live_drop"; do
    az storage container create --auth-mode login --account-name "$AZURE_STORAGE_ACCOUNT" --name "$c" >>"$out/az.log" 2>&1 ||
      { no "could not make the container $c; see $out/az.log"; return 1; }
    undo+=("az storage container delete --auth-mode login --account-name '$AZURE_STORAGE_ACCOUNT' --name '$c'")
  done
  kubectl create namespace "$namespace" >/dev/null && made_namespace=1
  openssl rand -hex 32 >"$out/connections.key"
  printf '%s' "$AZURE_SIGNIN_SECRET" >"$out/oidc-client-secret"
  openssl rand -hex 32 >"$out/diagnostics-key"
  kube create secret generic agni --from-file=connections-key="$out/connections.key" \
    --from-file=oidc-client-secret="$out/oidc-client-secret" --from-file=diagnostics-key="$out/diagnostics-key" >/dev/null
  kube create secret tls agni-tls --cert="$AZURE_TLS_CERT" --key="$AZURE_TLS_KEY" >/dev/null
  rm -f "$out/oidc-client-secret"
}

# drop_live uploads the board files in $1 to the design container under the folder $2, signed in as
# the operator's az login.
drop_live() {
  local f
  for f in "$1"/*.kicad_sch "$1"/*.kicad_pcb; do
    az storage blob upload --auth-mode login --account-name "$AZURE_STORAGE_ACCOUNT" --container-name "$live_drop" \
      --name "$2/$(basename "$f")" --file "$f" --overwrite >>"$out/az.log" 2>&1 || return 1
  done
}

# live_login signs in through the tenant's device flow as whoever the operator signs in as, with a
# config folder of its own, so the operator's own agni sign-ins are untouched. It prints agni login's
# output and returns its status.
live_login() {
  local who=$1 dir
  dir=$(mktemp -d "$out/login.XXXXXX")
  echo ">> Sign in as $who. Open the address below in a private browser window and type the code."
  AGNI_CONFIG_DIR=$dir "$agni" login --remote "$url" --with oidc 2>&1 | tee "$out/login-$2.log"
  return "${PIPESTATUS[0]}"
}
signin_in_live() {
  if live_login "a person in the group $AZURE_GROUP" in && grep -q "signed in to .* as oidc:" "$out/login-in.log"; then
    pass "$(grep -o 'as oidc:[^;]*' "$out/login-in.log" | head -1 | cut -c4-) signed in through Entra"
  else
    no "the person in $AZURE_GROUP could not sign in; see $out/login-in.log"
  fi
}
signin_out_live() {
  if live_login "a person outside the group $AZURE_GROUP" out; then
    no "the person outside $AZURE_GROUP signed in; see $out/login-out.log"
  else
    pass "the person outside $AZURE_GROUP is refused: $(tail -1 "$out/login-out.log")"
  fi
}

# --- the steps -------------------------------------------------------------------------------------

# common_values are the chart values both runs share.
common_values() {
  cat <<'YAML'
# A 1-byte bound makes every sweep trim the uploads cache, so step 5's opens show reads still answer
# from copies the bucket refills (agni issue 2305).
uploadsCache:
  maxBytes: 1
serve:
  # The run subscribes no Event Grid events, so the server polls the container.
  poll: 3s
YAML
}

steps() {
  step "1. write chart values whose Azure settings are one azure: section, install, and run agni serve --check in the pod"
  "setup_$mode" || return 1
  if ! helm install agni "$root/deploy/helm/agni" -n "$namespace" -f "$out/values.yaml" --wait --timeout 5m >>"$out/helm.log" 2>&1; then
    no "the chart didn't install from azure: values; see $out/helm.log"
    return 1
  fi
  if kube exec deploy/agni -- agni serve --config /etc/agni/serve.yaml --check >"$out/check.log" 2>&1; then
    pass "the chart installed from one azure: section, and agni serve --check passed in the pod"
  else
    no "agni serve --check failed in the pod: $(grep -m1 FAIL "$out/check.log" || tail -1 "$out/check.log")"
  fi

  step "2. the server is ready behind the ingress"
  local ready=0
  for _ in $(seq 1 150); do
    # shellcheck disable=SC2046
    curl -s -f -o /dev/null $(curl_ca) "$url/readyz" && { ready=1; break; }
    sleep 0.2
  done
  [ "$ready" = 1 ] || { no "agni serve wasn't ready through the ingress at $url; see $out/helm.log"; return 1; }
  pass "the chart serves behind the ingress at $url"
  kube exec deploy/agni -- agni token create admin --store "$store_url" >"$out/admin.token" 2>>"$out/helm.log" ||
    { no "no admin token; see $out/helm.log"; return 1; }
  local token
  token=$(cat "$out/admin.token")

  step "3. sign in as a person in the group"
  "signin_in_$mode"

  step "4. drop two boards into the design container, and each is prepared before anyone opens it"
  local b name
  designs=()
  for b in "${boards[@]}"; do
    name=$(basename "$b")
    [ "$mode" = live ] && name=$name-$run
    "drop_$mode" "$b" "$name" || { no "could not drop $name into the design container"; continue; }
    designs+=("designs/$name")
  done
  if [ "$mode" = live ]; then
    for name in "${designs[@]}"; do
      undo+=("AGNI_TOKEN='$token' '$agni' designs rm '${name#designs/}' --remote '$url'")
    done
  fi
  $check prepared --base "$url" --token "$token" --ca "$ca" --timeout 300 "${designs[@]}" ||
    no "a dropped board was not prepared before anyone opened it (agni issue 2268); see $out/serve.log"

  step "5. restart the pod, open both boards, and the diagnostics show no parse"
  # RESTARTS repeats the restart and the opens, to catch a restore that fails only sometimes (agni
  # issue 2309). Each round's log is kept as restarted-<n>.log.
  local round since
  for round in $(seq 1 "${RESTARTS:-1}"); do
    kube rollout restart deploy/agni >/dev/null
    kube rollout status deploy/agni --timeout 3m >>"$out/helm.log" 2>&1 || { no "the restarted pod didn't come up"; return 1; }
    # shellcheck disable=SC2046
    for _ in $(seq 1 150); do curl -s -f -o /dev/null $(curl_ca) "$url/readyz" && break; sleep 0.2; done
    since=$(python3 -c 'import time; print(time.time())')
    $check open --base "$url" --token "$token" --ca "$ca" "${designs[@]}" || no "a board didn't open from its parts after restart $round"
    # A design line comes with the next interval, 2s on.
    sleep 5
    kube logs deploy/agni --tail=-1 >"$out/restarted-$round.log" 2>&1 || true
    $check no-parse --since "$since" "$out/restarted-$round.log" || no "restart $round: the pod parsed a board it should have opened from parts"
  done
  # The sweep at start trims the cache to its bound, or says the views still read link the rest.
  if grep -q -e "trimmed --cache-uploads-dir" -e "warning: --cache-uploads-dir holds" "$out/restarted-${RESTARTS:-1}.log"; then
    pass "the restarted pod bounded its uploads cache, and the boards still opened"
  else
    no "the restarted pod's log shows no trim of its uploads cache (agni issue 2305)"
  fi

  step "6. a person outside the group is refused"
  "signin_out_$mode"
}

mode=kind
[ "${AZURE:-}" = live ] && mode=live
steps || true

step "result"
echo "reports in $out"
[ "$fail" = 0 ] && echo "exercise-azure: ok"
exit "$fail"
