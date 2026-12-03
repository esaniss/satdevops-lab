# 04: Hybrid: ClusterMesh between cloud and ground

**Goal:** a ground station is often on-prem, far from the cloud. Connect 2 clusters at the network level, with shared policies and service failover.

## Setup
```bash
./scripts/clustermesh.sh          # creates mesh-cloud + mesh-ground and connects them
```
(Stop the main `satdevops` cluster first if you're short on RAM.)

## Tasks
1. Deploy an `echo` service in both clusters with the annotation `service.cilium.io/global: "true"`
   (the same Service name and namespace in each cluster). Each pod returns its cluster name
   (for example `hashicorp/http-echo -text=$CLUSTER`).
2. From a client in `mesh-cloud`, call it in a loop: responses come from both clusters.
3. Add `service.cilium.io/affinity: "local"`: traffic now stays local and only goes remote when no local endpoint is left.
4. **Failover drill:** scale the local `echo` to 0 and measure the interruption in the loop.
5. Write a CiliumNetworkPolicy that allows `mesh-cloud` pods to reach the ground service **only** with
   `io.cilium.k8s.policy.cluster: mesh-cloud` in the selector.
6. `hubble observe --context kind-mesh-cloud` shows cross-cluster flows.

## Discuss
- Requirements: non-overlapping pod CIDRs, unique `cluster.id`, shared CA. Why each one?
- On real infrastructure, what carries the traffic between a GCP VPC and a ground station? (HA VPN/Interconnect + BGP via Cloud Router, see `terraform/gcp/network.tf`.)
- What happens to the ground station when the WAN link drops? Which services must keep working locally (autonomy)?
