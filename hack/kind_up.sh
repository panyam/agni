#!/usr/bin/env bash
# Makes a kind cluster as panyam/ci-actions' kind-ingress makes one in CI (agni issue 1803):
# ingress-nginx on this machine's ports 80 and 443, and the images given loaded into it. A cluster
# that is already up is kept, and the images are loaded again.
#
#   KIND_CLUSTER=agni hack/kind_up.sh ghcr.io/panyam/agni:dev
#
# deploy/team sets four more (agni issue 2468), and an exercise leaves them unset.
#   KIND_HTTP_PORT, KIND_HTTPS_PORT  the host ports the ingress answers on, 80 and 443 by default.
#   KIND_MOUNT=<host folder>         mounts that folder at /team on the node. kind mounts a folder
#                                    only when it makes the cluster, so a cluster already up without
#                                    it is refused, rather than letting data land on the node's disk.
#   KIND_KUBECONFIG=<file>           writes the cluster's context to that file and leaves
#                                    ~/.kube/config and its current context alone.
set -euo pipefail
name=${KIND_CLUSTER:-agni}
http=${KIND_HTTP_PORT:-80}
https=${KIND_HTTPS_PORT:-443}
mount=${KIND_MOUNT:-}
if [ -n "$mount" ]; then
  mkdir -p "$mount"
  mount=$(cd "$mount" && pwd -P)
fi
# The same controller release kind-ingress installs.
ingress=https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.15.1/deploy/static/provider/kind/deploy.yaml

kubeconfig=()
if [ -n "${KIND_KUBECONFIG:-}" ]; then
  export KUBECONFIG=$KIND_KUBECONFIG
  kubeconfig=(--kubeconfig "$KIND_KUBECONFIG")
fi

if ! grep -qx "$name" <<<"$(kind get clusters 2>/dev/null || true)"; then
  mounts=""
  [ -n "$mount" ] && mounts="
    extraMounts:
      - { hostPath: \"$mount\", containerPath: /team }"
  kind create cluster --name "$name" ${kubeconfig[@]+"${kubeconfig[@]}"} --wait 120s --config - <<YAML
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
    labels:
      ingress-ready: "true"
    extraPortMappings:
      - { containerPort: 80, hostPort: $http, protocol: TCP }
      - { containerPort: 443, hostPort: $https, protocol: TCP }$mounts
YAML
  kubectl --context "kind-$name" apply -f "$ingress"
  kubectl --context "kind-$name" wait -n ingress-nginx --for=condition=ready pod \
    --selector app.kubernetes.io/component=controller --timeout 180s
  # The admission jobs patch the webhook's CA after the controller is ready, and an Ingress applied
  # before that is refused.
  kubectl --context "kind-$name" wait -n ingress-nginx --for=condition=complete job --all --timeout 120s || true
else
  if [ -n "$mount" ]; then
    # Docker Desktop names a Mac folder under /host_mnt.
    team=$(docker inspect "$name-control-plane" --format '{{range .Mounts}}{{if eq .Destination "/team"}}{{.Source}}{{end}}{{end}}')
    if [ "${team#/host_mnt}" != "$mount" ]; then
      echo "kind cluster $name is up without $mount mounted, so its data would stay on the node." >&2
      echo "kind mounts a folder only when it makes a cluster. kind delete cluster --name $name, then run this again." >&2
      exit 1
    fi
  fi
  [ -n "${KIND_KUBECONFIG:-}" ] && kind export kubeconfig --name "$name" --kubeconfig "$KIND_KUBECONFIG" >/dev/null 2>&1
fi
kubectl config use-context "kind-$name" >/dev/null
[ "$#" -gt 0 ] && kind load docker-image --name "$name" "$@"
echo "kind cluster $name is up, with ingress-nginx on ports $http and $https"
