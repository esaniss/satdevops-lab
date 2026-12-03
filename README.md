# SatDevOps Lab: a ground segment platform on Kubernetes

A hands-on lab built from the **Loft Orbital Cloud Infrastructure Engineer** job description.
You run a small "ground segment": simulated satellites downlink telemetry to a gateway that sits on
constrained ground-station nodes. Operators send telecommands that only work during a pass. All of it
is delivered through GitOps, observed with the Grafana stack, and secured with an SDN layer (Cilium).
Then you break it and fix it.

Everything runs locally on `kind` for free. A Terraform module brings the same design up on **GKE**
when you're ready (it costs money, so destroy it afterwards).

```
                        ┌──────────────────────── kind cluster "satdevops" (Cilium eBPF, no kube-proxy) ───────────────────────┐
                        │                                                                                                      │
  git push ──► GitHub ──┼──► ArgoCD (app-of-apps) ──► platform: Prometheus · Grafana · Loki · Tempo · Alloy                   │
       │       Actions  │                        └──► workloads: deploy/overlays/*                                             │
       │   (test, scan, │                                                                                                      │
       │    build, bump)│   segment=cloud nodes                         segment=ground node (tainted, quota, priority)         │
       │                │  ┌──────────────┐  POST /v1/telemetry  ┌────────────────────────┐                                    │
       └── GHCR / GAR   │  │ space-sim/   │ ───────────────────► │ ground-segment/        │──► OTLP traces ──► Alloy ──► Tempo │
                        │  │ sat-sim (x6) │   (L7 policy)        │ telemetry-gateway (Go) │──► /metrics ──► Prometheus         │
                        │  └──────────────┘                      │  pass-window commands  │──► JSON logs ──► Alloy ──► Loki    │
                        │  ┌──────────────┐  POST /v1/commands   └────────────────────────┘                                    │
                        │  │ mission-ops/ │ ───────────────────► (only from here)            Hubble: every flow, every drop    │
                        │  │ ops-console  │                                                                                    │
                        │  └──────────────┘                                                                                    │
                        └──────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

## How the lab maps to the job

| Job requirement | Where you practise it |
|---|---|
| Public cloud, ideally **GCP** | `terraform/gcp`: VPC-native private GKE, Dataplane V2, Cloud NAT, Workload Identity, Artifact Registry, WIF for CI · Ex 08 |
| **Kubernetes** architecture, ops, resource optimisation | node segments, taints, PriorityClass, ResourceQuota, HPA, PDB, topology spread, graceful shutdown · Ex 05, 09 |
| Scalable, **highly available** systems | rolling updates with `maxUnavailable: 0`, PDB, drain drills, multi-cluster failover · Ex 04, 05 |
| **SDN** concepts and tools | Cilium: eBPF datapath, kube-proxy replacement, L3-L7 policy, DNS-aware egress, Hubble, ClusterMesh · Ex 03, 04 |
| **Observability** (Grafana, Prometheus, Loki) | full LGTM-style stack, SLO and burn-rate alerts, exemplars (metrics → traces → logs) · Ex 02 |
| Backend language (**Go**, **Python**) | `apps/telemetry-gateway` (Go), `apps/sat-sim` (Python), with tests · Ex 02, 06 |
| **CI/CD, IaC**, automation | GitHub Actions, Terraform, Kustomize, Helm · Ex 07, 08 |
| Reliability, **RCA**, long-term fixes | `scripts/chaos.sh` blind incidents + postmortem template · Ex 06 |
| Nice to have: **GitOps** (ArgoCD) | app-of-apps, sync waves, drift, self-heal, rollback · Ex 01 |
| Nice to have: **FinOps** | Spot pools, right-sizing queries, AR cleanup policies, budget alerts, GKE cost allocation · Ex 09 |
| Nice to have: **resource-constrained** orchestration | the "ground" node: quota, QoS classes, preemption · Ex 09 |
| Nice to have: **security** | non-root distroless images, Trivy image and IaC scans, SBOM, zero-trust policies, keyless CI · Ex 03, 07 |
| "**SatDevOps**" culture | pass windows, SAFE mode, link loss: you operate satellites through the same tooling |

## Prerequisites

Docker (8 GB RAM for the Docker VM is comfortable), `kind`, `kubectl`, `helm`, `cilium` CLI, `hubble` CLI,
`go` ≥ 1.22, `python3`, `terraform` ≥ 1.6. For exercise 08 you also need `gcloud` and a GCP project.

## Quick start

```bash
# 1. Put this repo on your own GitHub (ArgoCD pulls from it)
git init && git add . && git commit -m "satdevops lab" && gh repo create satdevops-lab --public --source . --push

# 2. Resolve Go dependencies once
(cd apps/telemetry-gateway && go mod tidy) && git add -A && git commit -m "go.sum" && git push

# 3. Bring up the lab
REPO_URL=https://github.com/<you>/satdevops-lab.git make up
git commit -am "point gitops at my fork" && git push

# 4. Open the UIs
make ui-argocd     # watch everything go green
make ui-grafana    # dashboard "Ground Segment — SatDevOps"
make ui-hubble
```

## Lab path (about 25-30 h)

| # | Exercise | Time |
|---|---|---|
| 00 | [Setup and tour](exercises/00-setup.md) | 1 h |
| 01 | [GitOps with ArgoCD](exercises/01-gitops.md) | 2 h |
| 02 | [Observability: metrics, logs, traces, SLOs](exercises/02-observability.md) | 4 h |
| 03 | [SDN with Cilium: zero-trust and L7](exercises/03-sdn-cilium.md) | 3 h |
| 04 | [Hybrid: ClusterMesh between cloud and ground](exercises/04-hybrid-clustermesh.md) | 3 h |
| 05 | [Reliability and HA drills](exercises/05-reliability-ha.md) | 3 h |
| 06 | [Incident response and RCA](exercises/06-incident-rca.md) | 3 h (repeatable) |
| 07 | [CI/CD and supply-chain security](exercises/07-cicd-security.md) | 2 h |
| 08 | [Same platform on GKE](exercises/08-gke.md) | 3 h |
| 09 | [FinOps and constrained environments](exercises/09-finops-constrained.md) | 2 h |
| 10 | [Interview prep: AWS → GCP, stories, questions](exercises/10-interview-prep.md) | 2 h |

## Repo layout

```
apps/                 telemetry-gateway (Go) · sat-sim (Python)
deploy/base           K8s manifests: workloads, quotas, priorities, SLO rules
deploy/overlays       kind (local images) · gke (CI-published images)
deploy/policies       cilium (L3-L7) · k8s (portable NetworkPolicy)
gitops/               ArgoCD root app + child apps (gitops/disabled = unlocked during exercises)
platform/             Helm values for Cilium, kube-prometheus-stack, Loki, Tempo, Alloy + dashboards
terraform/gcp         VPC, private GKE (Dataplane V2), AR, WIF, budget
scripts/              bootstrap, clustermesh, chaos
docs/                 postmortem template
```

> Charts use `targetRevision: "*"` so the lab starts on the first try. Pinning versions is your first task in exercise 01.
