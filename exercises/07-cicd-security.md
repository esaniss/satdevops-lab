# 07: CI/CD and supply-chain security

**Goal:** a pipeline you'd trust to ship flight-adjacent software.

Read `.github/workflows/ci.yaml` first and draw its DAG on paper.

## Tasks
1. Open a PR that breaks a Go test, then a PR with `terraform fmt` drift. Check that each one is blocked.
2. **Vulnerable base image:** change the sat-sim base to an old image (for example `python:3.8-slim`). Trivy fails the build. Read the report: what does `ignore-unfixed` change?
3. Flip the IaC scan (`scan-type: config`) to `exit-code: "1"`. Fix or justify (with `.trivyignore` plus a comment) each finding in `terraform/` and `deploy/`.
4. Download the SBOM artifact. Find the Go version and the prometheus client version in it.
5. **GitOps promotion:** after a merge, the `gitops-bump` job commits a new tag to `deploy/overlays/gke`. Why doesn't that commit retrigger the pipeline? (`paths-ignore`.)
6. Stretch:
   - Sign images with `cosign` (keyless, GitHub OIDC) and verify signatures at admission with Kyverno or the Sigstore policy-controller.
   - Add a Kyverno policy: reject Pods without resource limits or running as root. Test it with a bad manifest.
   - Branch protection: require the CI checks and one review.

## Talking points
Shift-left, keyless auth (OIDC/WIF instead of JSON keys), SBOMs, provenance (SLSA), why CI should never `kubectl apply`.
