#!/usr/bin/env bash
# A team's install on this machine (agni issues 2472, 2467): agni's chart on a kind cluster of its
# own, as two serve replicas and an ingest pod behind ingress-nginx, over Postgres and a SeaweedFS
# bucket, with local accounts for sign-in. Postgres and the bucket keep their data in TEAM_DATA on
# this machine, so down, delete and a restart of Docker keep it. deploy/team/README.md is the guide.
#
#   team.sh up        make or keep the cluster, then install or upgrade agni and the datasheet side
#                     at AGNI_VERSION
#   team.sh down      delete both namespaces, keeping the cluster and the data
#   team.sh delete    delete the cluster, keeping the data
#   team.sh reset     down, delete the database, then up: a server that holds nothing, the
#                     datasheet corpus included, over blobs that keep their files
#   team.sh status    the pods, the URL and how to sign in
#   team.sh seed      push agni-samples' team/team.seed; ONE=<folder> pushes that folder alone
#   team.sh reload    build this checkout into the running dev install and restart its pods
#   team.sh watch     reload each time a Go, template or web source file changes
#   team.sh ca        print how to make this machine's browser trust the install's CA
#   team.sh ds-up     install the datasheet side again, as up does: read pods and a workbench over
#                     the corpus in agni's Postgres, which agni's pods then read
#   team.sh ds-down   take the datasheet side down, agni first, keeping the corpus
#   team.sh ds-reset  ds-down, delete the corpus, then ds-up
#
# AGNI_VERSION=dev, the default, runs this checkout: the image gives the symbol libraries, and the
# binary and web assets come from TEAM_DATA/node/dev, which reload rebuilds. A release tag runs that
# release's image and the chart from that tag.
#
# The datasheet corpus is records in agni's Postgres (agni issue 2537). TEAM_BLOBS=folder, the
# default, keeps the designs' files and ingest's answers in TEAM_DATA/node/blobs, which every pod
# mounts at /team/blobs (the chart's sharedFiles, agni issue 2546). TEAM_BLOBS=s3 keeps them in a
# SeaweedFS bucket, as the exercises do.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
cluster=${TEAM_CLUSTER:-agni-team}
port=${TEAM_PORT:-9443}
http_port=${TEAM_HTTP_PORT:-9080}
data=${TEAM_DATA:-$HOME/.cache/agni/team}
version=${AGNI_VERSION:-dev}
blobs=${TEAM_BLOBS:-folder}
case $blobs in folder | s3) ;; *) echo "error: TEAM_BLOBS is folder or s3, not $blobs" >&2; exit 1 ;; esac
image=${AGNI_IMAGE:-ghcr.io/panyam/agni}
samples=${SAMPLES_DIR:-$root/../agni-samples}
agni=${AGNI:-$root/bin/agni}
agnids=${AGNIDS:-$root/bin/agnids}
namespace="agni-team"
url=https://localhost:$port
store_url="postgres://agni@postgres:5432/agni?sslmode=disable"
# The datasheet side is a release of its own (agni issue 2502), in a namespace of its own, over the
# same Postgres, so the team's tokens sign people in there too, and the same bucket.
ds_namespace="agni-team-ds"
ds_release="agni-ds"
# The workbench answers under /datasheets/ on agni's own host, so one sign-in covers both (agni
# issue 2528). ds_api is where its Connect services answer there.
ds_url=$url/datasheets
ds_api=$ds_url/api
ds_params_url="http://$ds_release-params.$ds_namespace.svc:8090"

mkdir -p "$data/state" "$data/node"
data=$(cd "$data" && pwd -P)
out=$data/state
node=$data/node
export KUBECONFIG=$data/kubeconfig
export AGNI_CA_FILE=$out/ca.pem
# ds.on says the datasheet side is up, so agni's pods read its corpus.
ds_on=$out/ds.on

step() { printf '\n== %s\n' "$*"; }
pass() { echo "ok: $*"; }
no() { echo "error: $*" >&2; }
die() { no "$*"; exit 1; }
pids=()
kindstack_github=0 kindstack_keep=1 kindstack_volume=/team
kindstack_s3=1
[ "$blobs" = folder ] && kindstack_s3=0
# shellcheck source=hack/lib/kindstack.sh
. "$root/hack/lib/kindstack.sh"
trap 'for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done' EXIT

cluster_up() { grep -qx "$cluster" <<<"$(kind get clusters 2>/dev/null || true)"; }

# blob_url prints where the install keeps the files under prefix: a folder every pod mounts, or the
# bucket.
blob_url() {
  if [ "$blobs" = folder ]; then echo "file:///team/blobs/$1"; else echo "s3://agni/$1"; fi
}

# volumes prints extraVolumes and extraVolumeMounts, indented by $1, for a release's pods: the dev
# build's files, named by the remaining arguments as name:host-path:mount-path:type:ro or :rw, and
# the blobs folder, which the pods write, when the install keeps its files there.
volumes() {
  local pad=$1 v name host mount type mode
  shift
  local specs=("$@")
  [ "$blobs" = folder ] && specs+=("blobs:/team/blobs:/team/blobs:Directory:rw")
  [ ${#specs[@]} -gt 0 ] || return 0
  echo "${pad}extraVolumes:"
  for v in "${specs[@]}"; do
    IFS=: read -r name host mount type mode <<<"$v"
    echo "${pad}  - {name: $name, hostPath: {path: $host, type: $type}}"
  done
  echo "${pad}extraVolumeMounts:"
  for v in "${specs[@]}"; do
    IFS=: read -r name host mount type mode <<<"$v"
    echo "${pad}  - {name: $name, mountPath: $mount$([ "$mode" = ro ] && echo ", readOnly: true")}"
  done
}

# blobs_mode is the record of where the files of the designs in the database live, so an install
# never comes up looking in the other place (agni issue 2549). reset deletes it with the database.
blobs_mode=$out/blobs.mode

# blobs_check refuses an up whose TEAM_BLOBS differs from the mode that filled the database. An install
# from before the record existed kept its files in the bucket, and a SeaweedFS deployment says so.
blobs_check() {
  local was=""
  if [ -s "$blobs_mode" ]; then
    was=$(cat "$blobs_mode")
  elif has_namespace && kubectl -n "$namespace" get deploy s3 >/dev/null 2>&1; then
    was=s3
  fi
  [ -z "$was" ] || [ "$was" = "$blobs" ] && return 0
  local where="the SeaweedFS bucket"
  [ "$was" = folder ] && where="$node/blobs"
  die "this install's designs keep their files in $where, and TEAM_BLOBS is $blobs, so every agni pod would find them missing. Start over in $blobs with make team-reset && make team-seed, or keep them with TEAM_BLOBS=$was (agni issue 2549)"
}

# blobs_ready makes the folders the pods write into on the node, writable by the pods' users.
blobs_ready() {
  [ "$blobs" = folder ] || return 0
  docker exec "$cluster-control-plane" sh -c 'mkdir -p /team/blobs/uploads /team/blobs/answers /team/blobs/datasheets && chmod a+rwx /team/blobs /team/blobs/uploads /team/blobs/answers /team/blobs/datasheets' ||
    die "couldn't make /team/blobs on the node"
}
has_namespace() { cluster_up && kubectl get namespace "$namespace" >/dev/null 2>&1; }

# build_dev cross-compiles this checkout for the node into node/dev/agni and node/dev/agnids. It
# copies the viewer's templates and built assets into node/dev/web, and the workbench's into
# node/dev/ds-web. The pods mount them in place of the image's.
build_dev() {
  local arch stamp
  arch=$(docker version -f '{{.Server.Arch}}')
  stamp=${AGNI_STAMP:-dev-$(git -C "$root" rev-parse --short HEAD)-$(date +%Y%m%d%H%M%S)}
  mkdir -p "$node/dev/web" "$node/dev/ds-web"
  [ -d "$root/web/node_modules" ] && [ -d "$root/datasheet/web/node_modules" ] || make -C "$root" web-install
  (cd "$root/web" && pnpm build) >"$out/web-build.log" 2>&1 || die "the viewer didn't build; see $out/web-build.log"
  (cd "$root/datasheet/web" && pnpm build) >"$out/ds-web-build.log" 2>&1 || die "the workbench didn't build; see $out/ds-web-build.log"
  (cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-X github.com/panyam/agni/internal/version.stamped=$stamp" -o "$node/dev/agni.new" ./cmd/agni) ||
    die "agni didn't build for linux/$arch"
  (cd "$root/datasheet" && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-X github.com/panyam/agni/internal/version.stamped=$stamp" -o "$node/dev/agnids.new" ./cmd/agnids) ||
    die "agnids didn't build for linux/$arch"
  # A new file, so a pod still running keeps the binary it started with until it restarts.
  mv -f "$node/dev/agni.new" "$node/dev/agni"
  mv -f "$node/dev/agnids.new" "$node/dev/agnids"
  rsync -a --delete "$root/web/templates" "$root/web/static" "$node/dev/web/"
  rsync -a --delete "$root/datasheet/web/templates" "$root/datasheet/web/static" "$node/dev/ds-web/"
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
  # serve collects the serve: keys, so the section prints once.
  local serve=()
  if [ -f "$ds_on" ]; then
    printf 'datasheets:\n  url: %s\n' "$ds_params_url"
    # The datasheet release runs the workbench, so the chart can't tell agni where it is. It answers
    # under /datasheets/ on agni's host, and the landing page's Datasheets card links there.
    serve+=("workbench_url: $url")
  fi
  if [ "$blobs" = folder ]; then
    cat <<VALUES
# Every pod mounts /team/blobs, a folder on the one kind node (agni issue 2546).
sharedFiles: true
uploads: $(blob_url uploads)
VALUES
    serve+=("answers_store: $(blob_url answers)" "s3_endpoint: null")
  fi
  if [ ${#serve[@]} -gt 0 ]; then
    echo "serve:"
    printf '  %s\n' "${serve[@]}"
  fi
  local dev=()
  [ "$version" = dev ] && dev=("dev-bin:/team/dev/agni:/usr/local/bin/agni:File:ro" "dev-web:/team/dev/web:/srv/agni/web:Directory:ro")
  volumes "" ${dev[@]+"${dev[@]}"}
}

# ds_values prints the chart values of the datasheet release: the chart's datasheet piece alone, over
# agni's Postgres and a corpus under the bucket's datasheets/ prefix. At dev the workbench and the
# read pods run the agnids that build_dev made, in the agni image, with PDF extraction off.
ds_values() {
  cat <<VALUES
render:
  only: [datasheets]
publicURL: $url
trustedProxies: [10.244.0.0/16]
store: "postgres://agni@postgres.$namespace.svc:5432/agni?sslmode=disable"
uploads: $(blob_url uploads)
caConfigMap: agni-ca
image:
  repository: $image
  tag: "$version"
VALUES
  if [ "$blobs" = folder ]; then
    echo "sharedFiles: true"
  else
    printf 'serve:\n  s3_endpoint: http://s3.%s.svc:8333\n' "$namespace"
  fi
  cat <<VALUES
env:
  - {name: PGPASSWORD, value: agni}
  - {name: AWS_ACCESS_KEY_ID, value: exercise}
  - {name: AWS_SECRET_ACCESS_KEY, value: exercise}
  - {name: AWS_REGION, value: us-east-1}
ingress:
  host: localhost
datasheets:
  enabled: true
  sameHost: true
  corpus: $(blob_url datasheets)
  params:
    replicas: 2
VALUES
  local dev=()
  if [ "$version" = dev ]; then
    cat <<VALUES
  image:
    repository: $image
    tag: "$version"
  command: [/usr/local/bin/agnids]
VALUES
    # The agni image holds no workbench page, so agnids reads this checkout's at its default
    # --web-dir, datasheet/web under the image's working directory.
    dev=("dev-agnids:/team/dev/agnids:/usr/local/bin/agnids:File:ro" "dev-ds-web:/team/dev/ds-web:/srv/agni/datasheet/web:Directory:ro")
  fi
  volumes "  " ${dev[@]+"${dev[@]}"}
}

# agni_release installs or upgrades the agni release with values(), and waits for it.
agni_release() {
  values >"$out/values.yaml"
  helm upgrade --install agni "$(chart)" -n "$namespace" -f "$root/deploy/team/values.yaml" -f "$out/values.yaml" \
    --wait --timeout 6m >"$out/helm.log" 2>&1 || die "the chart didn't install; see $out/helm.log"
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
  # A release tagged before sharedFiles has no way to share a folder between pods, so it keeps its
  # files in the bucket.
  if [ "$blobs" = folder ] && [ "$version" != dev ] && ! grep -q '^sharedFiles:' "$(chart)/values.yaml"; then
    echo "note: $version's chart predates sharedFiles (agni issue 2546), so this install keeps its files in a SeaweedFS bucket"
    blobs=s3 kindstack_s3=1
  fi
  blobs_check
  local fresh=1
  has_namespace && fresh=0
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
    if [ "$blobs" = folder ]; then step "Postgres and the secrets, with the files in $node/blobs"; else step "Postgres, the bucket and the secrets"; fi
    kindstack_up || die "see $out/kube-apply.log"
    for p in ${pids[@]+"${pids[@]}"}; do kill "$p" 2>/dev/null || true; done
    pids=()
  fi
  blobs_ready
  # The datasheet side goes first, since agni serve refuses to start over a corpus it can't reach.
  if ds_fits; then
    ds_install
    touch "$ds_on"
  else
    rm -f "$ds_on"
    echo "note: $version's chart predates the workbench on agni's host (agni issue 2528), so up brings up agni alone"
  fi
  step "agni at $version"
  agni_release
  # helm leaves a pod whose spec is unchanged running, and at dev that pod runs the binary build_dev
  # just replaced.
  [ "$version" = dev ] && [ "$fresh" = 0 ] && restart_pods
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
  echo "$blobs" >"$blobs_mode"
  accounts
  status
}

down() {
  cluster_up || { echo "no cluster $cluster"; return 0; }
  # The datasheet side reads agni's Postgres and bucket, so it goes first.
  if kubectl get namespace "$ds_namespace" >/dev/null 2>&1; then
    helm uninstall "$ds_release" -n "$ds_namespace" --wait >/dev/null 2>&1 || true
    kubectl delete namespace "$ds_namespace" --wait --timeout 3m >/dev/null 2>&1 || true
  fi
  rm -f "$ds_on"
  helm uninstall agni -n "$namespace" --wait >/dev/null 2>&1 || true
  kubectl delete namespace "$namespace" --wait --timeout 3m >/dev/null 2>&1 || true
  pass "the namespace is gone; the data stays in $node"
}

reset() {
  down
  # Only the database goes. The bucket keeps every file: the corpus, and the designs' files, which
  # are kept by hash, so a seed after the reset pushes the same ones again (agni issue 2528).
  if cluster_up; then
    # Postgres's files belong to its own user in the node, so the node deletes them.
    docker exec "$cluster-control-plane" rm -rf /team/postgres
  else
    rm -rf "$node/postgres"
  fi
  rm -rf "$data/seed" "$out/admin.token" "$blobs_mode"
  pass "deleted the store and the seed copies; the bucket keeps its files"
  up
}

status() {
  cluster_up || { echo "no cluster $cluster; make team-up makes it"; return 0; }
  kubectl -n "$namespace" get pods 2>/dev/null || true
  [ -f "$ds_on" ] && kubectl -n "$ds_namespace" get pods 2>/dev/null
  [ -f "$ds_on" ] && echo "
$ds_url/       the datasheet workbench, signed in as you are on agni; agni's pods read its corpus at $ds_params_url"
  cat <<EOF

$url                  agni at $version, from cluster $cluster
  its files: $([ "$blobs" = folder ] && echo "$node/blobs" || echo "the SeaweedFS bucket agni")
  sign in as alice or bob; their passwords are in $out/accounts/
  the CLI: AGNI_CA_FILE=$out/ca.pem AGNI_TOKEN=\$(cat $out/admin.token) agni series list --remote $url
  kubectl: KUBECONFIG=$KUBECONFIG kubectl -n $namespace get pods
EOF
  if ca_trusted; then
    echo "  this machine trusts the CA, so a browser opens $url without a warning"
  else
    echo "  a browser warns until this machine trusts the CA. Run this once, then restart the browser:"
    echo "    $(trust_command)"
  fi
}

seed() {
  [ -s "$out/admin.token" ] || die "no team token; make team-up first"
  local ds=""
  [ -f "$ds_on" ] && ds=$ds_api
  AGNI=$agni AGNIDS=$agnids REMOTE=$url DS_URL=$ds SAMPLES_DIR=$samples SEED_DIR=$data/seed AGNI_TOKEN=$(cat "$out/admin.token") \
    "$root/deploy/team/seed.sh" ${ONE:+"$ONE"}
}

reload() {
  [ "$version" = dev ] || die "reload builds this checkout, so it needs AGNI_VERSION=dev"
  has_namespace || die "no install to reload; make team-up first"
  build_dev
  restart_pods
  pass "every agni pod runs $(cat "$node/dev/stamp")"
}

# restart_pods restarts every agni pod, in both namespaces, and waits for them. A dev pod mounts the
# binary build_dev writes as a file, and a new build replaces that file, so a pod that started on the
# old one fails every exec until it restarts.
restart_pods() {
  local ns d
  for ns in "$namespace" "$ds_namespace"; do
    kubectl get namespace "$ns" >/dev/null 2>&1 || continue
    kubectl -n "$ns" rollout restart deploy -l app.kubernetes.io/name=agni >/dev/null
    for d in $(kubectl -n "$ns" get deploy -l app.kubernetes.io/name=agni -o name); do
      kubectl -n "$ns" rollout status "$d" --timeout 3m >/dev/null || die "$d didn't roll out"
    done
  done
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

# ds_up installs the datasheet release beside agni, then has agni's pods read its corpus. agni serve
# refuses to start over a corpus it can't reach, so the read pods answer first.
ds_up() {
  has_namespace || die "no agni install; make team-up first"
  ds_fits || die "$version's chart predates the workbench on agni's host (agni issue 2528); run a later release"
  ds_install
  step "agni reads the corpus at $ds_params_url"
  touch "$ds_on"
  agni_release
  pass "the workbench is at $ds_url/, and agni's pods read its corpus"
}

# ds_fits says whether the chart serves the workbench under /datasheets/ on agni's host. A release
# tagged before it has no datasheets.sameHost, and its chart would ask for a host of its own.
ds_fits() { grep -q '^  sameHost:' "$(chart)/values.yaml"; }

# ds_install installs or upgrades the datasheet release and waits until the workbench answers. It
# needs what kindstack makes in agni's namespace, and not agni's own release.
ds_install() {
  if [ "$version" != dev ]; then
    local ds_image=ghcr.io/panyam/agnids:$version arch
    docker image inspect "$ds_image" >/dev/null 2>&1 || docker pull -q "$ds_image" >/dev/null || die "no image $ds_image"
    arch=$(docker version -f '{{.Server.Arch}}')
    if ! docker save --platform "linux/$arch" "$ds_image" -o "$out/ds-image.tar" ||
      ! kind load image-archive "$out/ds-image.tar" --name "$cluster" >>"$out/kind.log" 2>&1; then
      die "couldn't load $ds_image into kind"
    fi
    rm -f "$out/ds-image.tar"
  fi
  step "the datasheet side, $ds_release in $ds_namespace"
  kubectl create namespace "$ds_namespace" >/dev/null 2>&1 || true
  # The workbench checks the team's tokens and people's sealed connections, so it takes agni's
  # Secret, and the team's CA. It answers on agni's host, so it takes agni's certificate too.
  local copy
  for copy in secret/agni configmap/agni-ca secret/agni-tls; do
    kubectl -n "$namespace" get "$copy" -o json | jq 'del(.metadata.namespace,.metadata.resourceVersion,.metadata.uid,.metadata.creationTimestamp)' |
      kubectl -n "$ds_namespace" apply -f - >/dev/null
  done
  ds_values >"$out/ds-values.yaml"
  helm upgrade --install "$ds_release" "$(chart)" -n "$ds_namespace" -f "$out/ds-values.yaml" \
    --wait --timeout 6m >"$out/ds-helm.log" 2>&1 || die "the datasheet release didn't install; see $out/ds-helm.log"
  local ok=0
  for _ in $(seq 1 150); do
    curl -s -f -o /dev/null --cacert "$out/ca.pem" "$ds_url/healthz" && { ok=1; break; }
    sleep 0.2
  done
  [ "$ok" = 1 ] || die "the workbench didn't answer at $ds_url/healthz"
}

# ds_down has agni stop reading the corpus, then uninstalls the datasheet release. The corpus stays
# in agni's Postgres (agni issue 2537).
ds_down() {
  cluster_up || { echo "no cluster $cluster"; return 0; }
  if [ -f "$ds_on" ]; then
    rm -f "$ds_on"
    has_namespace && agni_release
  fi
  helm uninstall "$ds_release" -n "$ds_namespace" --wait >/dev/null 2>&1 || true
  kubectl delete namespace "$ds_namespace" --wait --timeout 3m >/dev/null 2>&1 || true
  pass "the datasheet side is gone; the corpus stays in agni's Postgres"
}

# ds_reset takes the datasheet side down, deletes the corpus, and brings it up. The corpus is records
# in agni's Postgres. The folder or bucket prefix an earlier install kept it in goes too, or the
# workbench would load it back at its next start (agni issue 2537).
ds_reset() {
  ds_down
  kube exec deploy/postgres -- psql -q -U agni -d agni -c "DELETE FROM agni_records WHERE record_key LIKE 'corpus/%' OR record_key LIKE 'blobrefs/corpus/%'" >/dev/null ||
    die "couldn't delete the corpus from Postgres"
  if [ "$blobs" = folder ]; then
    docker exec "$cluster-control-plane" rm -rf /team/blobs/datasheets || die "couldn't delete the corpus folder"
    blobs_ready
  else
    kube exec deploy/s3 -- sh -c 'echo "fs.rm -r /buckets/agni/datasheets" | weed shell' >/dev/null 2>&1 ||
      no "couldn't delete the corpus from the bucket; it may hold nothing yet"
  fi
  pass "deleted the corpus"
  ds_up
}

# trust_command prints the command that makes this machine trust the install's CA.
trust_command() {
  case "$(uname -s)" in
    Darwin) echo "sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain $out/ca.pem" ;;
    *) echo "sudo cp $out/ca.pem /usr/local/share/ca-certificates/agni-team.crt && sudo update-ca-certificates" ;;
  esac
}

# ca_trusted says whether this machine already trusts the CA. Only a Mac can tell, from its
# keychain, so elsewhere it says no and status shows the command.
ca_trusted() {
  [ "$(uname -s)" = Darwin ] && security verify-cert -q -c "$out/ca.pem" >/dev/null 2>&1
}

ca() {
  [ -s "$out/ca.pem" ] || die "no CA yet; make team-up makes it"
  trust_command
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
  ds-up) ds_up ;;
  ds-down) ds_down ;;
  ds-reset) ds_reset ;;
  ds-values) ds_values ;;
  values) values ;;
  *) sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 2 ;;
esac
