# 08: Same platform on GKE

**Goal:** real GCP experience, done the infrastructure-as-code way. Budget about 3 hours of runtime, then **destroy**.

## Steps
```bash
gcloud auth application-default login
cd terraform/gcp && cp terraform.tfvars.example terraform.tfvars   # fill it in
make tf-plan     # read the plan line by line: what is created, and why?
make tf-apply
$(terraform output -raw get_credentials)
kubectl get nodes -L segment,cloud.google.com/gke-spot
```
Then:
1. Install ArgoCD (Helm, same command as in `bootstrap.sh`) and apply the root app, after changing
   `gitops/apps/ground-segment.yaml` → `path: deploy/overlays/gke` (use a branch, or an ApplicationSet from ex. 01).
2. Make the images available: set the GHCR packages to public, or switch CI to Artifact Registry with the WIF block
   (secrets `GCP_WIF_PROVIDER` and `GCP_CI_SA` come from `terraform output`).
3. Network policies: use `deploy/policies/k8s`. Turn on **network policy logging** for Dataplane V2 and find a denied flow in Cloud Logging.
4. Check that the nodes have no public IP, and that egress goes through Cloud NAT (`curl ifconfig.me` from a pod = the NAT IP).
5. Workload Identity: create a KSA → GSA binding and let a pod list a GCS bucket **without any key**.

## Questions to be able to answer
- Zonal vs regional cluster: what are the costs and what are the SLAs?
- Why a dedicated node service account instead of the Compute default SA?
- What does `master_authorized_networks_config` protect against, and what would a fully private endpoint need (bastion, IAP, Connect Gateway)?
- Spot VMs for the "cloud" pool but not the "ground" pool: why?

## Clean up
```bash
make tf-destroy
```
