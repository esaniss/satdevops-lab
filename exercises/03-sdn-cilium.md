# 03: SDN with Cilium: zero-trust and L7

**Goal:** understand what an SDN brings: identity-based policies (labels, not IPs), L7 awareness, and full flow visibility.

## A. See the traffic first
```bash
cilium hubble port-forward &
hubble observe -n ground-segment --follow
hubble observe -n ground-segment --protocol http -o compact     # empty for now: no L7 visibility yet
```
Today, anyone can send a telecommand:
```bash
kubectl -n space-sim exec deploy/sat-sim -- python -c "import urllib.request as u;print(u.urlopen(u.Request('http://telemetry-gateway.ground-segment:8080/v1/commands',data=b'{\"sat_id\":\"sat-01\",\"cmd\":\"DEORBIT\"}',method='POST')).status)"
```
A compromised spacecraft simulator can command the fleet. Fix that.

## B. Enforce policies via GitOps
```bash
git mv gitops/disabled/network-policies.yaml gitops/apps/ && git commit -m "zero-trust ground segment" && git push
```
Read `deploy/policies/cilium/ground-segment.yaml`, then check:
1. The `DEORBIT` call above now gets **403 from the Envoy proxy** (L7 deny), not a timeout. Why a 403 and not a drop?
2. `hubble observe -n ground-segment --verdict DROPPED` while you try `curl` from a random pod: `kubectl run tmp --rm -it --image=curlimages/curl -- sh`.
3. `hubble observe -n ground-segment --protocol http`: you now see method, path and status of every request.
4. From the ops console: `GET /v1/satellites` works, `DELETE` doesn't.

## C. Egress and DNS
1. From the sat-sim pod, try to reach `example.com`. Where is it blocked, and what does Hubble show?
2. Write a `toFQDNs` rule that lets the gateway reach only `*.googleapis.com` on 443 (for example, a future upload to GCS).

## D. Under the hood
```bash
kubectl -n kube-system exec ds/cilium -- cilium-dbg endpoint list          # security identities
kubectl -n kube-system exec ds/cilium -- cilium-dbg bpf lb list | head     # Services as eBPF maps
kubectl -n kube-system exec ds/cilium -- cilium-dbg policy get | head -50
```
Explain the difference between an IP-based firewall rule and an identity-based one when pods churn.

## E. Portability
Compare with `deploy/policies/k8s/`. What is lost when you go back to vanilla NetworkPolicy (it can't express L7)? This is what you get on GKE Dataplane V2 (exercise 08).

## Interview talking points
SDN = control plane separated from data plane. In Cilium, the agent and operator program eBPF on each node. Overlay (VXLAN/Geneve) vs native routing. kube-proxy replacement. Where Envoy steps in for L7. Policy audit mode for safe rollout (`policyAuditMode`).
