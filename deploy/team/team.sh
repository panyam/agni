#!/usr/bin/env bash
# A team's install on this machine (agni issues 2472, 2467): agni's chart on a kind cluster of its
# own, as two serve replicas and an ingest pod behind ingress-nginx, over Postgres and a SeaweedFS
# bucket, with local accounts for sign-in. Postgres and the bucket keep their data in TEAM_DATA on
# this machine, so down, delete and a restart of Docker keep it. deploy/team/README.md is the guide.
#
#   team.sh up        make or keep the cluster, then install or upgrade agni at AGNI_VERSION
#   team.sh down      delete the namespace, keeping the cluster and the data
#   team.sh delete    delete the cluster, keeping the data
#   team.sh reset     down, delete the data, then up: a server that holds nothing
#   team.sh status    the pods, the URL and how to sign in
#   team.sh seed      push agni-samples' team/team.seed; ONE=<folder> pushes that folder alone
#   team.sh reload    build this checkout into the running dev install and restart its pods
#   team.sh watch     reload each time a Go, template or web source file changes
#   team.sh ca        print how to make this machine's browser trust the install's CA
#
# AGNI_VERSION=dev, the default, runs this checkout: the image gives the symbol libraries, and the
# binary and web assets come from TEAM_DATA/node/dev, which reload rebuilds. A release tag runs that
# release's image and the chart from that tag.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
cluster=${TEAM_CLUSTER:-agni-team}
port=${TEAM_PORT:-9443}
http_port=${TEAM_HTTP_PORT:-9080}
data=${TEAM_DATA:-$HOME/.cache/agni/team}
version=${AGNI_VERSION:-dev}
image=${AGNI_IMAGE:-ghcr.io/panyam/agni}
samples=${SAMPLES_DIR:-$root/../agni-samples}
agni=${AGNI:-$root/bin/agni}
namespace="agni-team"
url=https://localhost:$port
store_url="postgres://agni@postgres:5432/agni?sslmode=disable"

mkdir -p "$data/state" "$data/node"
data=$(cd "$data" && pwd -P)
out=$data/state
node=$data/node
export KUBECONFIG=$data/kubeconfig
export AGNI_CA_FILE=$out/ca.pem

step() { printf '\n== %s\n' "$*"; }
pass() { echo "ok: $*"; }
no() { echo "error: $*" >&2; }
die() { no "$*"; exit 1; }
pids=()
kindstack_github=0 kindstack_keep=1 kindstack_volume=/team
# shellcheck source=hack/lib/kindstack.sh
. "$root/hack/lib/kindstack.sh"
trap 'for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done' EXIT

cluster_up() { grep -qx "$cluster" <<<"$(kind get clusters 2>/dev/null || true)"; }
has_namespace() { cluster_up && kubectl get namespace "$namespace" >/dev/null 2>&1; }

# build_dev cross-compiles this checkout for the node into node/dev/agni and copies the viewer's
# templates and built assets into node/dev/web. The pods mount both in place of the image's.
build_dev() {
  local arch stamp
  arch=$(docker version -f '{{.Server.Arch}}')
  stamp=${AGNI_STAMP:-dev-$(git -C "$root" rev-parse --short HEAD)-$(date +%Y%m%d%H%M%S)}
  mkdir -p "$node/dev/web"
  [ -d "$root/web/node_modules" ] || make -C "$root" web-install
  (cd "$root/web" && pnpm build) >"$out/web-build.log" 2>&1 || die "the viewer didn't build; see $out/web-build.log"
  (cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-X github.com/panyam/agni/internal/version.stamped=$stamp" -o "$node/dev/agni.new" ./cmd/agni) ||
    die "agni didn't build for linux/$arch"
  # A new file, so a pod still running keeps the binary it started with until it restarts.
  mv -f "$node/dev/agni.new" "$node/dev/agni"
  rsync -a --delete "$root/web/templates" "$root/web/static" "$node/dev/web/"
  echo "$stamp" >"$node/dev/stamp"
  pass "built $stamp for linux/$arch"
}

# chart prints the chart folder for this version: this checkout's for dev, else the tag's, taken
# from git into TEAM_DATA/charts.
chart() {
  if [ "$version" = dev ]; then
    echo "$root/deploy/helm/agni"
    return
  fi
  local dir=$data/charts/$version
  if [ ! -f "$dir/deploy/helm/agni/Chart.yaml" ]; then
    git -C "$root" rev-parse -q --verify "refs/tags/$version" >/dev/null || git -C "$root" fetch -q origin tag "$version" ||
      die "no tag $version in this checkout or on origin"
    mkdir -p "$dir"
    git -C "$root" archive "$version" deploy/helm/agni | tar -x -C "$dir"
  fi
  echo "$dir/deploy/helm/agni"
}

# values prints the chart values team-up layers over deploy/team/values.yaml.
values() {
  cat <<VALUES
image:
  repository: $image
  tag: "$version"
replicas: 2
publicURL: $url
trustedProxies: [10.244.0.0/16]
localAccounts: true
# Two replicas route each design to one pod by a key every pod shares.
diagnostics:
  key: true
brand:
  note: "The team install on this machine, at $version"
VALUES
  if [ "$version" = dev ]; then
    cat <<VALUES
extraVolumes:
  - {name: dev-bin, hostPath: {path: /team/dev/agni, type: File}}
  - {name: dev-web, hostPath: {path: /team/dev/web, type: Directory}}
extraVolumeMounts:
  - {name: dev-bin, mountPath: /usr/local/bin/agni, readOnly: true}
  - {name: dev-web, mountPath: /srv/agni/web, readOnly: true}
VALUES
  fi
}

# accounts makes alice and bob as local accounts, each with a password kept in
# state/accounts/<name>, unless the store already holds them.
accounts() {
  local who have
  mkdir -p "$out/accounts"
  have=$(kube exec deploy/agni -- agni users ls --store "$store_url" 2>/dev/null || true)
  for who in alice bob; do
    [ -s "$out/accounts/$who" ] || openssl rand -hex 12 >"$out/accounts/$who"
    grep -qx "$who" <<<"$(awk '{print $1}' <<<"$have")" && continue
    kube exec -i deploy/agni -- agni users add "$who" --store "$store_url" --password-stdin <"$out/accounts/$who" >/dev/null ||
      die "couldn't make the local account $who"
  done
  kube exec deploy/agni -- agni token create team --store "$store_url" >"$out/admin.token" 2>/dev/null ||
    die "couldn't make the team token"
}

up() {
  local ref=$image:$version
  step "the image, $ref"
  if [ "$version" = dev ]; then
    make -C "$root" image-present IMAGE="$ref" >/dev/null
    build_dev
  else
    docker image inspect "$ref" >/dev/null 2>&1 || docker pull -q "$ref" >/dev/null || die "no image $ref"
  fi
  step "the kind cluster $cluster, with $node at /team"
  local load=("$ref")
  [ "$version" = dev ] || load=()
  KIND_CLUSTER=$cluster KIND_HTTP_PORT=$http_port KIND_HTTPS_PORT=$port KIND_MOUNT=$node \
    KIND_KUBECONFIG=$KUBECONFIG "$root/hack/kind_up.sh" ${load[@]+"${load[@]}"} >"$out/kind.log" 2>&1 || { cat "$out/kind.log" >&2; exit 1; }
  if [ "$version" != dev ]; then
    # A pulled release is a multi-platform image with only this machine's layers, and kind load
    # imports every platform, so it loads an archive of the node's platform alone.
    local arch
    arch=$(docker version -f '{{.Server.Arch}}')
    docker save --platform "linux/$arch" "$ref" -o "$out/image.tar" &&
      kind load image-archive "$out/image.tar" --name "$cluster" >>"$out/kind.log" 2>&1 || die "couldn't load $ref into kind; see $out/kind.log"
    rm -f "$out/image.tar"
  fi
  if ! has_namespace; then
    step "Postgres, the bucket and the secrets"
    kindstack_up || die "see $out/kube-apply.log"
    for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done
    pids=()
  fi
  step "agni at $version"
  values >"$out/values.yaml"
  helm upgrade --install agni "$(chart)" -n "$namespace" -f "$root/deploy/team/values.yaml" -f "$out/values.yaml" \
    --wait --timeout 6m >"$out/helm.log" 2>&1 || die "the chart didn't install; see $out/helm.log"
  local ok=0
  for _ in $(seq 1 150); do
    curl -s -f -o /dev/null --cacert "$out/ca.pem" "$url/healthz" && { ok=1; break; }
    sleep 0.2
  done
  [ "$ok" = 1 ] || die "agni didn't answer at $url/healthz"
  # /healthz can answer before ingress-nginx routes the API paths of a new Ingress, and a call then
  # gets the controller's 404. Any other answer, such as 401 with no token, means the route is in.
  ok=0
  for _ in $(seq 1 150); do
    [ "$(curl -s -o /dev/null -w '%{http_code}' --cacert "$out/ca.pem" -H 'Content-Type: application/json' -d '{}' \
      "$url/agni.v1.webapi.DesignService/ListDesigns")" != 404 ] && { ok=1; break; }
    sleep 0.2
  done
  [ "$ok" = 1 ] || die "the ingress routes no API call to agni at $url"
  accounts
  status
}

down() {
  cluster_up || { echo "no cluster $cluster"; return 0; }
  helm uninstall agni -n "$namespace" --wait >/dev/null 2>&1 || true
  kubectl delete namespace "$namespace" --wait --timeout 3m >/dev/null 2>&1 || true
  pass "the namespace is gone; the data stays in $node"
}

reset() {
  down
  if cluster_up; then
    # Postgres's files belong to its own user in the node, so the node deletes them.
    docker exec "$cluster-control-plane" rm -rf /team/postgres /team/s3
  else
    rm -rf "$node/postgres" "$node/s3"
  fi
  rm -rf "$data/seed" "$out/admin.token"
  pass "deleted the store, the bucket and the seed copies"
  up
}

status() {
  cluster_up || { echo "no cluster $cluster; make team-up makes it"; return 0; }
  kubectl -n "$namespace" get pods 2>/dev/null || true
  cat <<EOF

$url                  agni at $version, from cluster $cluster
  sign in as alice or bob; their passwords are in $out/accounts/
  the CLI: AGNI_CA_FILE=$out/ca.pem AGNI_TOKEN=\$(cat $out/admin.token) agni series list --remote $url
  kubectl: KUBECONFIG=$KUBECONFIG kubectl -n $namespace get pods
  a browser warns until it trusts the CA: make team-ca prints how
EOF
}

seed() {
  [ -s "$out/admin.token" ] || die "no team token; make team-up first"
  AGNI=$agni REMOTE=$url SAMPLES_DIR=$samples SEED_DIR=$data/seed AGNI_TOKEN=$(cat "$out/admin.token") \
    "$root/deploy/team/seed.sh" ${ONE:+"$ONE"}
}

reload() {
  [ "$version" = dev ] || die "reload builds this checkout, so it needs AGNI_VERSION=dev"
  has_namespace || die "no install to reload; make team-up first"
  build_dev
  kube rollout restart deploy -l app.kubernetes.io/name=agni >/dev/null
  local d
  for d in $(kube get deploy -l app.kubernetes.io/name=agni -o name); do
    kube rollout status "$d" --timeout 3m >/dev/null || die "$d didn't roll out"
  done
  pass "every agni pod runs $(cat "$node/dev/stamp")"
}

watch() {
  local marker=$out/watch.marker
  touch "$marker"
  echo "watching $root for Go, template and web source changes; ctrl-c stops"
  while sleep 2; do
    if [ -n "$(find "$root" \( -path "$root/.git" -o -path "$root/tools" -o -path "$root/bin" -o -name node_modules -o -path "$root/web/static" \) -prune -o \
      \( -name '*.go' -o -path "$root/web/templates/*" -o -path "$root/web/src/*" \) -newer "$marker" -print -quit)" ]; then
      touch "$marker"
      reload || echo "reload failed; fix it and save again"
    fi
  done
}

ca() {
  [ -s "$out/ca.pem" ] || die "no CA yet; make team-up makes it"
  case "$(uname -s)" in
    Darwin) echo "sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain $out/ca.pem" ;;
    *) echo "sudo cp $out/ca.pem /usr/local/share/ca-certificates/agni-team.crt && sudo update-ca-certificates" ;;
  esac
}

case ${1:-} in
  up) up ;;
  down) down ;;
  delete) kind delete cluster --name "$cluster" && pass "the data stays in $node" ;;
  reset) reset ;;
  status) status ;;
  seed) seed ;;
  reload) reload ;;
  watch) watch ;;
  ca) ca ;;
  values) values ;;
  *) sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 2 ;;
esac
