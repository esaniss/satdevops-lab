# 02a: Prometheus and PromQL basics (do this before 02)

**Goal:** understand, by looking at real data from your lab, what Prometheus stores and how to query it.
By the end, the two "traps" (double counting, empty vector) will be things you've seen yourself.

**Time:** about 1h30. Do each step, look at the result, then answer the question before opening the answer.

## Setup
```bash
kubectl -n observability port-forward svc/kube-prometheus-stack-prometheus 9090:9090
```
Open http://localhost:9090. This is Prometheus's own UI: simpler than Grafana, but it shows the raw data.
For each query, use the **Table** tab first (current values), then the **Graph** tab (history).

---

## Step 1: What a pod actually exposes

Prometheus doesn't receive data: it **reads** a text page that each pod exposes, every 15 s.
Look at that page yourself. Get the IPs of the 2 gateway pods:
```bash
kubectl -n ground-segment get pods -o wide
```
Then read the metrics page of **each** pod, from the operator console (replace the IPs):
```bash
kubectl -n mission-ops exec deploy/ops-console -- curl -s http://<IP-POD-1>:8080/metrics | grep sat_battery
kubectl -n mission-ops exec deploy/ops-console -- curl -s http://<IP-POD-2>:8080/metrics | grep sat_battery
```
You see lines like `sat_battery_volts{sat_id="sat-01"} 26.43`.

**Question:** are the values identical on the two pods? Why not?
<details><summary>answer</summary>
No, or not exactly. Each frame goes to only ONE pod (the Service load-balances). Each pod remembers the last
frame IT received. So pod 1 may know sat-01's battery from 2 seconds ago, pod 2 from 4 seconds ago.
</details>

In Prometheus: menu **Status → Targets**. Find the `telemetry-gateway` targets: there are 2, one per pod.
That's the "pull" model: Prometheus goes and reads each page.

---

## Step 2: A series = a name + labels

Query:
```promql
sat_battery_volts
```
In the Table tab, count the rows. Look at the labels on each row (`sat_id`, `pod`, `instance`, `namespace`...).

**Question:** why 12 rows for 6 satellites?
<details><summary>answer</summary>
Prometheus adds the labels `pod` and `instance` to everything it scrapes. The same metric from 2 pods gives
2 different series per satellite: 6 × 2 = 12. A "series" is one unique combination of name + labels.
</details>

---

## Step 3: Filter with a label

```promql
sat_battery_volts{sat_id="sat-01"}
```
**Question:** how many rows? Are the 2 values equal?
<details><summary>answer</summary>
2 rows (one per pod), often with slightly different values: the same fact, seen by two witnesses.
</details>

Other filters to try:
```promql
sat_battery_volts{sat_id=~"sat-0[1-3]"}    # regex: sat-01, 02, 03
sat_battery_volts < 22                       # only satellites below 22 V (close to SAFE mode)
```

---

## Step 4: Aggregate: get back to one series per satellite

```promql
max by (sat_id) (sat_battery_volts)
```
**Question:** how many rows now? What did `by (sat_id)` do?
<details><summary>answer</summary>
6 rows. `max by (sat_id)` groups all series that share the same sat_id (here, the 2 pods) and keeps the max.
The `pod` label disappears. You now have one value per satellite.
</details>

Compare:
```promql
count(sat_battery_volts)                       # 12: counts series
count(max by (sat_id) (sat_battery_volts))     # 6: counts satellites
sum by (sat_id) (sat_battery_volts)            # ~55 V: nonsense! adding 2 copies of the same battery
```
**This is trap 1.** For a value that describes one shared thing (a battery), adding the copies is wrong.
Use `max`, `min` or `avg` grouped by the thing (`sat_id`).

---

## Step 5: Counters: numbers that only go up

```promql
gs_telemetry_frames_total{status="accepted"}
```
Look at the **Graph** tab: the lines only go up (or drop to 0 when a pod restarts). A counter's raw
value means little ("4,312 frames since this pod started"). What matters is **how fast** it grows:
```promql
rate(gs_telemetry_frames_total{status="accepted"}[1m])
```
`rate(...[1m])` = average increase **per second**, over the last minute.

**Question:** each satellite sends 1 frame every 2 s. What do you expect per satellite, and what do you see per pod?
<details><summary>answer</summary>
0.5 frames/s per satellite in total. Each pod sees about half: about 0.25 per pod.
</details>

Now add them up:
```promql
sum by (sat_id) (rate(gs_telemetry_frames_total{status="accepted"}[1m]))
```
About 0.5 per satellite. **Here `sum` is correct!** Each frame was counted once, by the pod that received it,
so adding the pods gives the real total.

**Rule to remember:**
| Kind of metric | Example | Across replicas |
|---|---|---|
| Counter (events) | frames received | `sum` (each event counted once) |
| Gauge of a shared fact | a satellite's battery | `max`/`avg` by the entity, never `sum` |

---

## Step 6: The empty result (trap 2)

```promql
gs_telemetry_frames_total{status="invalid"}
```
Prometheus says **"Empty query result"**. Not 0: **nothing**. The series doesn't exist, because
the Go code only creates it the first time an invalid frame arrives.

Now send a broken frame yourself, like a noisy radio link would:
```bash
kubectl -n mission-ops exec deploy/ops-console -- \
  curl -s -X POST -d 'this is not json' http://telemetry-gateway.ground-segment:8080/v1/telemetry
```
Run the query again: the series now **exists**, with value 1, on ONE pod only (the one that got it).

**Why it matters:** Prometheus can't compute with something that doesn't exist.
```promql
sum(rate(gs_telemetry_frames_total{status="error"}[5m]))                     # empty (no errors yet)
sum(rate(gs_telemetry_frames_total{status="error"}[5m])) or vector(0)         # 0
```
`or vector(0)` means: "if the left side is empty, use 0 instead". That's why the SLO panel showed "No data".

The worst case: if the gateway is completely down, it exposes **no metrics at all**. An alert like
"error rate > 5%" has nothing to compute on, so it **stays silent during the outage**. That's why you
always also need an alert on the target itself:
```promql
up{namespace="ground-segment"}      # 1 = Prometheus could read the pod, 0 = it couldn't
```

---

## Step 7: Your first Grafana panel

In Grafana: **Dashboards → New → New dashboard → Add visualization → Prometheus**.
1. Query: `max by (sat_id) (sat_battery_volts)`
2. Under the query, **Legend → Custom**: `{{sat_id}}` (shows "sat-01" instead of the full label set)
3. Right panel: Title "Battery", **Unit → Energy → Volt (V)**
4. Add a **Threshold** at 22 (red below) to see the SAFE-mode line.
5. Save the dashboard.

Then create a second panel with `sum(rate(gs_telemetry_frames_total[1m]))` (total frames/s) and a third with
`up{namespace="ground-segment"}`.

---

## Check yourself (without notes)
1. What's the difference between a metric and a series?
2. Why does `rate()` only make sense on counters?
3. Your dashboard shows 18 satellites after the HPA scaled the gateway to 3 pods. What happened, and how do you fix the query?
4. A panel says "No data" but the service works fine. Name one possible cause.

When you can answer these 4, go on to exercise 02.
