#!/usr/bin/env bash
# Local/CI guardrail for the Hugo site. Mirrors the checks in .github/workflows/hugo.yaml.
# Usage:
#   scripts/check.sh            # placeholder check + hugo build (uses HUGO_BASEURL if set)
#   scripts/check.sh --params-only  # placeholder check only
set -euo pipefail

cd "$(dirname "$0")/.."

# Placeholder params check (must stay in sync with the deny-list here).
deny='you@example\.com|yourhandle|yourusername|Mock intro|changeme|lorem ipsum'
if grep -nE "$deny" hugo.toml; then
  echo "Placeholder params found in hugo.toml" >&2
  exit 1
fi

if [[ "${1:-}" == "--params-only" ]]; then
  exit 0
fi

# Build (CI passes HUGO_BASEURL from configure-pages).
if [[ -n "${HUGO_BASEURL:-}" ]]; then
  hugo --minify --baseURL "$HUGO_BASEURL"
else
  hugo --minify
fi