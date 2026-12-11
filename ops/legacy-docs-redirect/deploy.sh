#!/usr/bin/env bash
# Redeploys the archived documentation site (craft-rail-docs.vercel.app) as a
# redirect to the GitHub Pages site. Needs the Vercel CLI signed in to an
# account with access to the craft-rail-docs project.
#
#   ops/legacy-docs-redirect/deploy.sh            # production
#   ops/legacy-docs-redirect/deploy.sh --preview  # preview deployment only
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
project="${VERCEL_PROJECT:-craft-rail-docs}"
scope="${VERCEL_SCOPE:-golden-tide-retreat}"
target=(--prod)
if [[ "${1:-}" == "--preview" ]]; then target=(); fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# Link first: `vercel link` may rewrite .vercel/, so the output goes in after.
(cd "$work" && npx --yes vercel link --yes --project "$project" --scope "$scope")
mkdir -p "$work/.vercel/output"
cp -R "$here/output/." "$work/.vercel/output/"

# --prebuilt skips Vercel's build, so the project's dashboard build command
# (the archived Python build) never runs and the routes in config.json apply.
(cd "$work" && npx --yes vercel deploy --prebuilt "${target[@]}" --yes --scope "$scope")
