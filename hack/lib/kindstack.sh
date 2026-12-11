# shellcheck shell=bash
# The sourcing script sets out and namespace, and reads store_url.
# shellcheck disable=SC2034,SC2154
# kindstack.sh is the kind setup the multi-replica and platform-chart exercises share (agni issues
# 2124 and 2379). A script sources it after setting root, out and namespace, an empty pids array,
# and step, pass and no. kindstack_up makes the namespace, its secrets, the fake GitHub, Postgres and
# a SeaweedFS bucket, and sets store_url. kindstack_cleanup, run on exit, keeps the pods' logs and
# deletes the namespace, after uninstalling each release helm_releases names.
# shellcheck source=hack/lib/fakegithub.sh
. "$root/hack/lib/fakegithub.sh"

# Postgres and SeaweedFS, pinned by their multi-platform index digests (C37). MinIO no longer
# publishes images, so the bucket is SeaweedFS's S3 API.
postgres_image=postgres:17-alpine@sha256:f9cf3e1f0066f0eb0c48707d864f0ac5941e9ff454a072077d97a4d278d07d73
seaweedfs_image=chrislusf/seaweedfs:4.03@sha256:d24be3bc1d6e8e305c095c446cb9a00d40e3afdac82fb2a1cc96f2d42c4a8e80
helm_releases=(agni)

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
kindstack_cleanup() {
  if [ -n "${made_namespace:-}" ]; then
    restarts >/dev/null || true
    kube logs -l app.kubernetes.io/name=agni --prefix --tail=-1 >"$out/serve.log" 2>&1 || true
    kube logs deploy/s3 --tail=-1 >"$out/s3.log" 2>&1 || true
    kube logs deploy/postgres --tail=-1 >"$out/postgres.log" 2>&1 || true
    kube get pods,events >"$out/kube.log" 2>&1 || true
    for r in "${helm_releases[@]}"; do helm uninstall "$r" -n "$namespace" >/dev/null 2>&1 || true; done
    kubectl delete namespace "$namespace" --wait=false >/dev/null 2>&1 || true
  fi
  for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done
}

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

# kindstack_up brings up what an exercise's chart needs on the cluster kubectl points at. It returns
# 1, after saying why through no, when the cluster can't run the steps.
kindstack_up() {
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
  store_url="postgres://agni@postgres:5432/agni?sslmode=disable"
}
