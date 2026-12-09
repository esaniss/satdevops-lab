# 00: Setup and tour

**Goal:** get the lab running and understand each piece before touching it.

## Steps
1. Follow the README Quick start.
2. Check the network layer:
   ```bash
   cilium status --wait
   kubectl -n kube-system exec ds/cilium -- cilium-dbg status | grep KubeProxyReplacement
   kubectl get nodes -L segment
   kubectl describe node satdevops-worker2 | grep Taints
   ```
3. In ArgoCD, wait until every app is **Synced / Healthy**. Note the order the waves ran in.
4. Check that telemetry is flowing:
   ```bash
   kubectl -n mission-ops exec deploy/ops-console -- curl -s telemetry-gateway.ground-segment:8080/v1/satellites
   ```
5. Open Grafana, then the **Ground Segment** dashboard. Find the battery cycling through eclipses and a satellite entering SAFE mode.

## Check yourself
- Why does `telemetry-gateway` land on the ground node while `sat-sim` doesn't? Name the 2 mechanisms involved (taint/toleration vs nodeSelector) and explain why you need both.
- What replaced kube-proxy, and how are Services implemented now? (eBPF maps instead of iptables chains)
