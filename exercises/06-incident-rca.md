# 06: Incident response and RCA (repeat this one)

**Goal:** behave like an on-call engineer: detect, mitigate, find the root cause, write it up.

## Run
```bash
argocd app set ground-segment --self-heal=false   # or untick it in the UI
make chaos                                         # injects a random hidden incident
```
**Don't look** at what was injected. Start a timer.

## Method
1. **Detect:** which alert fired, or what moved on the dashboard? Note the time.
2. **Triage:** what is the customer impact (which satellites, telemetry or commands)? Is it getting worse?
3. **Mitigate first:** for example roll back, scale, or revert a config. Restoring service comes before understanding it.
4. **Investigate:** metrics → exemplar → trace → logs → Hubble → `kubectl describe` / events → ArgoCD diff
   (the ArgoCD **diff** often gives you "what changed" straight away).
5. **Root cause:** apply the "5 whys". Separate the trigger from the root cause.
6. **Long-term fix:** an alert that would have caught it earlier, a test, a policy, or a runbook.
7. Write `postmortems/<date>-<title>.md` from `docs/postmortem-template.md`, blameless.

Then: `cat /tmp/.satdevops-incident` to check, `make reset`, and turn self-heal back on.

## Scenario hints (only if you're stuck > 30 min)
<details><summary>show</summary>

| Symptom | Likely scenario |
|---|---|
| p95 latency up, no errors | `latency` |
| burn-rate alert, 503s in logs | `errors` |
| memory sawtooth, OOMKilled restarts | `leak` |
| `invalid` frames, "malformed frame" warnings | `link-noise` (the satellite side, not ours) |
| `LinkFrameLoss` alert, seq gaps | `link-loss` |
| all frames failing, `conn_error` in sat-sim, Hubble DROPPED | `netpol` |
| latency up and high CPU throttling | `cpu-starve` |
</details>

## Interview angle
Prepare to tell one of these incidents as a STAR story, and one real incident from your Airbus work in the same structure.
