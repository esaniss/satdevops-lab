# 01: GitOps with ArgoCD

**Goal:** git is the only way changes reach the cluster. Practise drift, self-heal, rollback and promotion.

## Tasks
1. **Pin every chart.** Replace `targetRevision: "*"` in `gitops/apps/platform.yaml` with the versions now
   deployed (`helm search repo <chart>` or the ArgoCD UI). Pin Cilium in `bootstrap.sh` too. Push and resync.
   *Why:* "*" means an upstream release can change production without any commit on your side.
2. **Drift:** `kubectl -n ground-segment scale deploy/telemetry-gateway --replicas=0`. What happens, and why?
   (Hint: HPA + `ignoreDifferences` + selfHeal.) Then try `kubectl -n space-sim set env deploy/sat-sim SAT_COUNT=1`.
3. **Change via git:** set `SAT_COUNT=10` in `deploy/base/sat-sim.yaml`, push, and watch the sync.
4. **Bad release and rollback:** commit a broken readiness probe path (`/readyzz`). See that the rollout
   stalls (`maxUnavailable: 0` keeps the old pods serving), then fix it with `git revert` rather than kubectl.
5. **Sync waves:** explain why `kube-prometheus-stack` is at wave -2 and the workloads at 1. What breaks if
   the ServiceMonitor CRD doesn't exist yet? (Look at `SkipDryRunOnMissingResource`.)
6. Stretch: turn the static apps into an **ApplicationSet** with a cluster generator, so the same app targets
   both kind and GKE.

## Interview talking points
Pull vs push CD, no cluster credentials in CI, auditability (git log = change log), how you would handle secrets (External Secrets + Secret Manager, SOPS).
