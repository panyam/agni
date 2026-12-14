# shellcheck shell=bash
# The sourcing script sets out and namespace, and reads store_url.
# shellcheck disable=SC2034,SC2154
# kindstack.sh is the kind setup the multi-replica and platform-chart exercises share (agni issues
# 2124 and 2379). A script sources it after setting root, out and namespace, an empty pids array,
# and step, pass and no. kindstack_up makes the namespace, its secrets, the fake GitHub, Postgres and
# a SeaweedFS bucket, and sets store_url. kindstack_cleanup, run on exit, keeps the pods' logs and
# deletes the namespace, after uninstalling each release helm_releases names.
#
# deploy/team sets three more before sourcing it, and an exercise leaves them unset.
#   kindstack_github=0   starts no fake GitHub, for a server that signs people in with local accounts.
#   kindstack_keep=1     reuses the CA, keys and secrets already in $out, and makes a new CA last a year.
#   kindstack_volume=/p  keeps Postgres's and SeaweedFS's data in /p/postgres and /p/s3 on the node,
#                        so deleting the namespace keeps it.
#   kindstack_s3=0       starts no SeaweedFS, for an install that keeps its files in a folder every
#                        pod mounts (agni issue 2546).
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

# kindstack_secret writes $2 random bytes, in hex, to $out/$1, ending in a newline unless $3 is
# bare. With kindstack_keep it keeps a file already there, so a restored server still decrypts what
# it stored.
kindstack_secret() {
  [ "${kindstack_keep:-0}" = 1 ] && [ -s "$out/$1" ] && return 0
  if [ "${3:-}" = bare ]; then
    printf '%s' "$(openssl rand -hex "$2")" >"$out/$1"
  else
    openssl rand -hex "$2" >"$out/$1"
  fi
}

# kindstack_pgdata prints Postgres's PGDATA line when its data is kept on the node. Postgres keeps
# its files one folder down, since initdb refuses a folder that already holds anything.
kindstack_pgdata() {
  [ -n "${kindstack_volume:-}" ] && printf '\n            - {name: PGDATA, value: /var/lib/postgresql/data/pgdata}'
  return 0
}

# kindstack_s3args prints SeaweedFS's extra arguments when its data is kept on the node. It records
# its own address in its data folder and dials it after a restart, and a new pod has a new IP, so it
# names itself by loopback and listens on every address.
kindstack_s3args() {
  [ -n "${kindstack_volume:-}" ] && printf ', -ip=127.0.0.1, -ip.bind=0.0.0.0'
  return 0
}

# kindstack_data prints a container's volume lines for its data at $2. With kindstack_volume the
# data goes in folder $1 under it on the node. Without, it goes in an emptyDir when $3 says so, and
# else in the container, as an exercise has always kept Postgres's.
kindstack_data() {
  if [ -n "${kindstack_volume:-}" ]; then
    printf '\n          volumeMounts: [{name: data, mountPath: %s}]' "$2"
    printf '\n      volumes: [{name: data, hostPath: {path: %s/%s, type: DirectoryOrCreate}}]' "$kindstack_volume" "$1"
  elif [ "${3:-}" = emptyDir ]; then
    printf '\n          volumeMounts: [{name: data, mountPath: %s}]' "$2"
    printf '\n      volumes: [{name: data, emptyDir: {}}]'
  fi
}

# kindstack_up brings up what an exercise's chart needs on the cluster kubectl points at. It returns
# 1, after saying why through no, when the cluster can't run the steps.
kindstack_up() {
  if ! kubectl get nodes >/dev/null 2>&1; then
    no "kubectl reaches no cluster; run make image kind-up first"
    return 1
  fi
  local keep=${kindstack_keep:-0}
  if [ "$keep" = 1 ]; then
    [ -s "$out/ca.pem" ] || exercise_ca "$out" 365
  else
    exercise_ca "$out"
  fi
  export AGNI_CA_FILE=$out/ca.pem
  kindstack_secret github-client-secret 20 bare
  if [ "${kindstack_github:-1}" = 1 ]; then
    local host
    host=$(exercise_host kind)
    [ -n "$host" ] || { no "found no address the cluster reaches; set EXERCISE_HOST"; return 1; }
    cat >"$out/seed.json" <<EOF
{"app": {"client_id": "Iv1.exercise", "client_secret": "$(cat "$out/github-client-secret")", "permissions": {"contents": "read"}, "installations": [{"account": "hw"}]},
 "users": [{"login": "alice", "orgs": ["acme"]}], "tokens": [], "repos": []}
EOF
    fake_github_start "$out" "$root" "$out/seed.json" "$host" || { no "the fake GitHub didn't start; see $out/fakegithub.log"; return 1; }
    pids+=("$fake_pid")
  fi

  kubectl create namespace "$namespace" >/dev/null && made_namespace=1
  kindstack_secret connections.key 32
  kindstack_secret github-webhook-secret 32
  kindstack_secret diagnostics-key 32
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
            - {name: POSTGRES_DB, value: agni}$(kindstack_pgdata)
          ports: [{containerPort: 5432}]
          readinessProbe: {exec: {command: [pg_isready, -U, agni]}, periodSeconds: 2}$(kindstack_data postgres /var/lib/postgresql/data)
---
apiVersion: v1
kind: Service
metadata: {name: postgres}
spec: {selector: {app: postgres}, ports: [{port: 5432}]}
YAML
  if ! kube rollout status deploy/postgres --timeout 3m >>"$out/kube-apply.log" 2>&1; then
    no "Postgres didn't start; see $out/kube-apply.log"
    return 1
  fi
  if [ "${kindstack_s3:-1}" = 1 ]; then
    kindstack_bucket || return 1
  fi
  store_url="postgres://agni@postgres:5432/agni?sslmode=disable"
}

# kindstack_bucket starts SeaweedFS and makes the bucket agni, grown up front.
kindstack_bucket() {
  kube apply -f - >>"$out/kube-apply.log" <<YAML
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
          args: [server, -dir=/data, -s3, -s3.port=8333, -volume.max=100, -master.volumeSizeLimitMB=64$(kindstack_s3args)]
          ports: [{containerPort: 8333}]
          readinessProbe: {tcpSocket: {port: 8333}, periodSeconds: 2}$(kindstack_data s3 /data emptyDir)
---
apiVersion: v1
kind: Service
metadata: {name: s3}
spec: {selector: {app: s3}, ports: [{port: 8333}]}
YAML
  if ! kube rollout status deploy/s3 --timeout 3m >>"$out/kube-apply.log" 2>&1; then
    no "SeaweedFS didn't start; see $out/kube-apply.log"
    return 1
  fi
  # The bucket is made once, as an operator makes it before installing. A bucket kept on the node
  # from an earlier install is already there.
  local s3port
  s3port=$(forward svc/s3 8333) || { no "no port-forward to SeaweedFS"; return 1; }
  for _ in $(seq 1 100); do
    [ -n "${kindstack_volume:-}" ] && curl -s -f -o /dev/null "http://127.0.0.1:$s3port/agni" && break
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
  # SeaweedFS grows the bucket's own volumes on its first uploads, and a push's burst of uploads
  # finds none writable and is refused. Every install grows them up front, as an operator sizes a
  # bucket before a team uses it (agni issue 2476).
  local master
  master=$(forward deploy/s3 9333) || { no "no port-forward to SeaweedFS's master"; return 1; }
  curl -s -f -o /dev/null "http://127.0.0.1:$master/vol/grow?collection=agni&count=8" ||
    { no "SeaweedFS grew no volumes for the bucket"; return 1; }
}
