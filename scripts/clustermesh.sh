#!/usr/bin/env bash
# Exercise 04: two clusters (cloud + ground station) joined by Cilium ClusterMesh.
set -euo pipefail
cd "$(dirname "$0")/.."

create() { # name id
  local name=$1 id=$2
  kind get clusters | grep -qx "$name" || kind create cluster --config "kind/clustermesh/${name#mesh-}.yaml"
  cilium install --context "kind-$name" \
    --set cluster.name="$name" --set cluster.id="$id" \
    --set ipam.mode=kubernetes --set kubeProxyReplacement=true \
    --set k8sServiceHost="$name-control-plane" --set k8sServicePort=6443
  cilium status --context "kind-$name" --wait
}

create mesh-cloud 1
create mesh-ground 2

# Both clusters must share the same CA for mutual TLS between clustermesh-apiservers.
kubectl --context kind-mesh-ground -n kube-system delete secret cilium-ca --ignore-not-found
kubectl --context kind-mesh-cloud -n kube-system get secret cilium-ca -o yaml \
  | kubectl --context kind-mesh-ground -n kube-system create -f -
kubectl --context kind-mesh-ground -n kube-system rollout restart ds/cilium

for c in mesh-cloud mesh-ground; do
  cilium clustermesh enable --context "kind-$c" --service-type NodePort
done
for c in mesh-cloud mesh-ground; do cilium clustermesh status --context "kind-$c" --wait; done
cilium clustermesh connect --context kind-mesh-cloud --destination-context kind-mesh-ground
cilium clustermesh status --context kind-mesh-cloud --wait
echo "ClusterMesh up. Continue with exercises/04-hybrid-clustermesh.md"
