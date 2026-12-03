#!/usr/bin/env bash
# Exercise 06 — inject an incident. Run `./scripts/chaos.sh random` and DON'T look at
# which one was picked: investigate from Grafana/Loki/Tempo/Hubble like on-call would.
# `./scripts/chaos.sh reset` restores the nominal state.
#
# Note: these use kubectl directly, so ArgoCD will flag drift (and self-heal if enabled).
# That's intentional: part of the RCA is noticing "who changed what". Disable self-heal
# on the ground-segment app first:  argocd app set ground-segment --self-heal=false
set -euo pipefail
NS=ground-segment
GW=deploy/telemetry-gateway
SIM="-n space-sim deploy/sat-sim"

scenario=${1:-random}
scenarios=(latency errors leak link-noise link-loss netpol cpu-starve)
if [[ $scenario == random ]]; then scenario=${scenarios[$RANDOM % ${#scenarios[@]}]}; fi

case $scenario in
  latency)    kubectl -n $NS set env $GW FAULT_LATENCY_MS=1500 >/dev/null ;;
  errors)     kubectl -n $NS set env $GW FAULT_ERROR_RATE=0.2 >/dev/null ;;
  leak)       kubectl -n $NS set env $GW FAULT_LEAK_KB=64 >/dev/null ;;
  link-noise) kubectl set env $SIM FAULT_MALFORMED_RATE=0.3 >/dev/null ;;
  link-loss)  kubectl set env $SIM FAULT_SEQ_SKIP_RATE=0.25 >/dev/null ;;
  netpol)     kubectl apply -f - >/dev/null <<'EOF'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: { name: tighten-ingress, namespace: ground-segment }
spec:
  podSelector: { matchLabels: { app.kubernetes.io/name: telemetry-gateway } }
  policyTypes: [Ingress]
  ingress:
    - from: [{ namespaceSelector: { matchLabels: { kubernetes.io/metadata.name: mission-ops } } }]
EOF
  ;;
  cpu-starve) kubectl -n $NS patch $GW --type=json -p='[{"op":"replace","path":"/spec/template/spec/containers/0/resources/limits/cpu","value":"15m"}]' >/dev/null ;;
  reset)
    kubectl -n $NS set env $GW FAULT_LATENCY_MS- FAULT_ERROR_RATE- FAULT_LEAK_KB- >/dev/null || true
    kubectl set env $SIM FAULT_MALFORMED_RATE- FAULT_SEQ_SKIP_RATE- >/dev/null || true
    kubectl -n $NS delete networkpolicy tighten-ingress --ignore-not-found >/dev/null
    echo "Reset done. Re-enable ArgoCD self-heal and let it resync the CPU limit."; exit 0 ;;
  *) echo "unknown scenario: $scenario (${scenarios[*]} | random | reset)"; exit 1 ;;
esac
echo "$scenario" > /tmp/.satdevops-incident   # answer key, look only after your postmortem
echo "Incident injected at $(date -u +%H:%M:%SZ). Pager is ringing — go find it."
