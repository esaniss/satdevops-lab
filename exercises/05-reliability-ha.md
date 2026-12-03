# 05: Reliability and HA drills

**Goal:** prove the telemetry path survives maintenance, load and shutdowns without losing frames.

Keep a terminal open with:
```bash
watch -n2 'kubectl -n ground-segment get pods -o wide; kubectl -n ground-segment get hpa'
```
and the dashboard's "Frames/s by status" panel. A drill passes when the `error` status stays flat.

## Drills
1. **Node drain:** `kubectl drain satdevops-worker3 --ignore-daemonsets --delete-emptydir-data`.
   The PDB blocks it. Why? With a single ground node, what is the real HA story? (On GKE the ground pool has 2 nodes plus `DoNotSchedule` spreading.) Then `kubectl uncordon`.
2. **Rolling update under load:** `make redeploy` while traffic flows. Zero 5xx? Read the shutdown sequence in `main.go` (readiness flip → sleep → drain) and explain why the sleep exists.
   Experiment: set `terminationGracePeriodSeconds: 3` and watch errors appear.
3. **Load and autoscaling:** set `SAT_COUNT=150`, `INTERVAL_S=0.2`. Watch the HPA. Where does it stop, and why? (ResourceQuota and maxReplicas.) Look at `kubectl -n ground-segment describe quota`.
4. **Liveness vs readiness:** what would happen if `/healthz` checked a downstream dependency? (Cascading restarts.)
5. **Pod kill:** `kubectl -n ground-segment delete pod -l app.kubernetes.io/name=telemetry-gateway --wait=false` (all pods at once). How long is telemetry interrupted? What does `sat-sim` do with failed frames? (They're lost.) Design an improvement: a client-side buffer with retry, or a queue such as Pub/Sub or NATS between the RF front-end and processing.

## Deliverable
A short "reliability review" in markdown: 3 risks you found, ranked by impact, each with a proposed fix.
