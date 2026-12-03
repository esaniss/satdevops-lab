#!/usr/bin/env bash
# Replace the placeholder repo URL in every ArgoCD manifest.
# Uses perl instead of `sed -i` so it works the same on macOS (BSD sed) and Linux (GNU sed).
set -euo pipefail
cd "$(dirname "$0")/.."
NEW="${1:?usage: set-repo.sh https://github.com/<you>/satdevops-lab.git}"
OLD='https://github.com/YOUR_GH_USER/satdevops-lab.git'
files=$(grep -rl "$OLD" gitops/ || true)
if [ -z "$files" ]; then echo "nothing to replace (already set?)"; exit 0; fi
for f in $files; do
  OLD="$OLD" NEW="$NEW" perl -pi -e 's/\Q$ENV{OLD}\E/$ENV{NEW}/g' "$f"
done
echo "repoURL set to ${NEW} in: $(echo $files | tr '\n' ' ')"
echo "Now commit and push."
