#!/usr/bin/env bash
# Replace the placeholder repo URL in every ArgoCD manifest.
set -euo pipefail
cd "$(dirname "$0")/.."
NEW="${1:?usage: set-repo.sh https://github.com/<you>/satdevops-lab.git}"
grep -rl 'https://github.com/YOUR_GH_USER/satdevops-lab.git' gitops/ | xargs -r sed -i "s#https://github.com/YOUR_GH_USER/satdevops-lab.git#${NEW}#g"
echo "repoURL set to ${NEW} — commit and push."
