# 02: Observability: metrics, logs, traces, SLOs

**Goal:** own the stack. Go from "an alert fired" to "this exact request" in 3 clicks.

## A. Metrics (PromQL)
Run these in Grafana → Explore → Prometheus, and explain each one out loud:
```promql
sum by (status) (rate(gs_telemetry_frames_total[5m]))
histogram_quantile(0.95, sum by (le) (rate(gs_telemetry_frame_latency_seconds_bucket[5m])))
time() - sat_last_seen_timestamp_seconds
sum by (sat_id) (increase(gs_telemetry_seq_gaps_total[1h]))
# requests vs actual usage: the basis of right-sizing (exercise 09)
sum by (pod) (rate(container_cpu_usage_seconds_total{namespace="ground-segment"}[5m]))
```
**Task:** add a panel "Battery: minimum in the last orbit per satellite" (`min_over_time`, 10m).

## B. Logs (LogQL)
```logql
{namespace="ground-segment"} | json | level="WARN"
sum by (sat_id) (count_over_time({app="telemetry-gateway"} | json | msg="sequence gap" [5m]))
```
**Task:** explain why `level` is a Loki *label* but `sat_id` is not (cardinality). What would happen with 5,000 satellites?

## C. Traces and correlation
1. Open the "Frame latency" panel and turn on exemplars. Click a dot: it opens the trace in Tempo.
2. From the span, jump to the logs with the same `trace_id`.
3. Look at Tempo's service graph.
**Task:** add a child span in `handleTelemetry` around validation (`otel.Tracer("gw").Start(ctx, "validate")`), redeploy with `make redeploy`, and find it.

## D. SLOs and alerting
Read `deploy/base/alerts.yaml`.
- Compute the error budget: 99.5% over 30 days is how many minutes of full outage?
- Why 2 windows (5m and 1h) in the burn-rate alert? What false positive does each one prevent?
- Should invalid frames (a noisy RF link) count against the gateway SLO? Argue both sides.
**Task:** add a *slow-burn* alert (6x over 6h and 30m) and route `severity=page` vs `ticket` to two Alertmanager receivers.

## E. Platform metrics
Enable the Cilium/Hubble ServiceMonitors (`prometheus.serviceMonitor.enabled` and `hubble.metrics.serviceMonitor.enabled` in `platform/cilium/values.yaml`, then `helm upgrade`). The "dropped flows" panel comes alive in exercise 03.
