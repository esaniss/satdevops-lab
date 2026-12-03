# 10: Interview prep

## AWS → GCP translation (lead with what you know)
| AWS (your experience) | GCP | Notable difference |
|---|---|---|
| VPC (regional), subnets per AZ | VPC (**global**), subnets per region | one VPC spans every region |
| Security Groups / NACLs | VPC firewall rules / policies (by tags or service accounts) | rules attach to the network, targeted by tag or SA |
| Transit Gateway / hub & spoke | Shared VPC, VPC peering, NCC | Shared VPC is the usual "landing zone" pattern |
| NAT Gateway | Cloud NAT (on Cloud Router) | software-defined, no NAT instance |
| Site-to-Site VPN / Direct Connect | HA VPN / Cloud Interconnect + BGP | |
| EKS | GKE (Standard / Autopilot) | release channels, Dataplane V2 (Cilium) |
| IRSA / Pod Identity | Workload Identity | KSA ↔ GSA binding |
| GitHub OIDC → IAM role | Workload Identity Federation | |
| ECR | Artifact Registry | cleanup policies |
| CloudWatch | Cloud Monitoring / Logging, Managed Prometheus | |
| Organizations / OUs / SCPs | Organization / Folders / Org Policies | |
| S3 | GCS | |

## Stories to prepare (STAR, 2 min each)
1. A reliability issue you investigated at Airbus and its long-term fix.
2. Infrastructure you automated with Terraform (spoke accounts, pipelines).
3. Network work: hub & spoke for ARO clusters on Azure (Terraform), which is your SDN bridge.
4. Architecture documentation (ARD/HLD): how you make complex systems understandable. A strong point for "cross-functional communication".
5. One incident from exercise 06 of this lab, to show recent hands-on Grafana, Cilium and ArgoCD.

## Likely questions
- Walk me through what happens when a pod sends a packet to a Service IP with Cilium (no kube-proxy).
- How would you design observability for 200 satellites with 10 metrics each, every second? (cardinality, recording rules, downsampling, Mimir/Thanos)
- A deploy went out during a satellite pass and commands failed. How do you prevent that? (deployment freeze windows tied to pass schedules, progressive delivery, Argo Rollouts with analysis)
- How do you size requests and limits, and should CPU limits be set at all?
- GitOps: how do you handle secrets and environment promotion?
- Design a hybrid architecture: ground stations on-prem plus GCP. Think about connectivity, failure of the WAN link, and where data is buffered.
- Your go-to FinOps quick wins on GKE?

## Questions to ask them
- How are ground stations connected to the cloud today, and what runs at the edge?
- What does "SatDevOps" look like in practice? Do infra engineers take part in passes or on-call for spacecraft?
- Grafana stack: self-hosted or Grafana Cloud? What's the biggest pain point in observability right now?
- What does the SDN scope cover: Kubernetes networking, the WAN, or RF/ground-station networks?
