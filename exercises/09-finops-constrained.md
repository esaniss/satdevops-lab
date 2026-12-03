# 09: FinOps and constrained environments

## A. Right-sizing with data
```promql
# CPU: p95 usage over 1h vs request, per container
quantile_over_time(0.95, (sum by (namespace,pod,container) (rate(container_cpu_usage_seconds_total{container!=""}[5m])))[1h:5m])
  / on(namespace,pod,container) group_left
sum by (namespace,pod,container) (kube_pod_container_resource_requests{resource="cpu"})

# Memory: max working set vs request
max_over_time(container_memory_working_set_bytes{container!=""}[1h])
  / on(namespace,pod,container) group_left
kube_pod_container_resource_requests{resource="memory"}
```
**Task:** build a "Waste" dashboard (request − usage), find the 3 most over-provisioned workloads (often the observability stack itself), right-size them in git, and estimate the saving in vCPU and GiB.
Stretch: install the VPA in `Off` (recommendation-only) mode and compare its numbers with yours.

## B. Cloud cost levers (GCP)
For each one, find where it lives in `terraform/gcp` and explain the trade-off:
Spot pool · zonal cluster · cluster autoscaler min=1 · AR cleanup policies · VPC flow-log sampling 0.1 ·
Loki retention 48h · Prometheus retention 2d · budget alerts · GKE cost allocation (`cost_management_config`).
Then: what would you add at scale? (CUDs, Autopilot vs Standard, label-based showback per team or mission.)

## C. Orchestrating on a fixed budget (the ground node)
The ground node is like an edge or on-board computer: it has a fixed amount of capacity, and nothing will autoscale it.
1. Run `kubectl -n ground-segment describe quota,limitrange`.
2. Deploy a "reprocessing" batch Job with `priorityClassName: ground-best-effort` that requests 600m CPU.
   Then scale the gateway up. Who gets preempted, and why?
3. QoS classes: make the gateway **Guaranteed** (requests = limits). What changes for the OOM killer and the CPU manager?
4. Deploy a pod without resources in `ground-segment`. What does the LimitRange do to it?
5. Discuss: how would you orchestrate payload apps on a satellite computer with about 1 GB of RAM? (k3s or static pods, signed images
   pre-loaded because there's no registry in orbit, store-and-forward telemetry, watchdogs, A/B partitions for updates during a pass.)
