#!/usr/bin/env bash
# Creates the local lab: kind cluster -> Cilium -> ArgoCD -> app-of-apps.
# Usage: REPO_URL=https://github.com/<you>/satdevops-lab.git ./scripts/bootstrap.sh
set -euo pipefail
cd "$(dirname "$0")/.."

# On any failure, print what the cluster looks like instead of failing silently.
diagnose() {
  echo; echo "!! bootstrap failed at line $1 — cluster state:"
  kubectl get nodes -o wide || true
  kubectl get pods -A -o wide | grep -v -E 'Running|Completed' || true
  echo "-- recent warning events --"
  kubectl get events -A --field-selector type=Warning --sort-by=.lastTimestamp 2>/dev/null | tail -20 || true
  echo "Fix the cause, then re-run: it skips what's already done."
}
trap 'diagnose $LINENO' ERR

: "${REPO_URL:?Set REPO_URL to your fork, e.g. https://github.com/<you>/satdevops-lab.git}"

echo ">> 1/6 kind cluster"
kind get clusters | grep -qx satdevops || kind create cluster --config kind/cluster.yaml

echo ">> 2/6 taint the ground-station node (only ground workloads may land there)"
kubectl taint nodes -l segment=ground segment=ground:NoSchedule --overwrite

echo ">> 3/6 Cilium (nodes stay NotReady until a CNI is installed)"
helm repo add cilium https://helm.cilium.io --force-update
helm repo add argo https://argoproj.github.io/argo-helm --force-update
helm repo update
# First install pulls several hundred MB of images on EACH node: allow 15 min.
helm upgrade --install cilium cilium/cilium --version 1.20.5 -n kube-system -f platform/cilium/values.yaml \
  --wait --timeout 15m
kubectl -n kube-system get pods -l app.kubernetes.io/part-of=cilium -o wide
kubectl wait --for=condition=Ready nodes --all --timeout=300s
echo "   Cilium chart version: $(helm list -n kube-system -f cilium -o json | sed -E 's/.*"chart":"([^"]+)".*/\1/')  <- pin it (exercise 01)"

echo ">> 4/6 build & load app images"
make images kind-load

echo ">> 5/6 ArgoCD"
helm upgrade --install argocd argo/argo-cd --version 10.20.4 -n argocd --create-namespace \
  --set configs.params."server\.insecure"=true --wait --timeout 10m

echo ">> 6/6 point GitOps at your fork and apply the root app"
./scripts/set-repo.sh "$REPO_URL"
kubectl apply -f gitops/root-app.yaml

cat <<EOF

Done. Next:
  ArgoCD UI : kubectl -n argocd port-forward svc/argocd-server 8081:80   (admin / see below)
  password  : kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d
  Grafana   : kubectl -n observability port-forward svc/kube-prometheus-stack-grafana 3000:80  (admin / satdevops)
  Hubble UI : cilium hubble ui
Remember to commit & push the repo URL change so ArgoCD can sync.
EOF
