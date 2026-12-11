#!/usr/bin/env bash
# Run the CraftRail gate for the CraftRail GitHub Action (action.yml).
#
# Fetches the base branch with enough history to reach the merge base, runs
# craftrail status --ci on the JUnit reports, keeps the verdict, the reports
# and their SHA-256 hashes in $RUNNER_TEMP/craftrail-verdict for upload, and
# writes the job summary. It never fails on the verdict itself: it records
# the exit code as an output, and the action's last step decides.
#
# Inputs (environment): INPUT_JUNIT (paths or globs, one per line),
# INPUT_BASE, BASE_REF (github.base_ref), RUNNER_TEMP, GITHUB_OUTPUT,
# GITHUB_STEP_SUMMARY.
set -euo pipefail
shopt -s nullglob
shopt -s globstar 2> /dev/null || true # bash 4+; ** then matches subfolders

out="$RUNNER_TEMP/craftrail-verdict"
rm -rf "$out"
mkdir -p "$out/reports"

base="${INPUT_BASE:-}"
if [[ -z "$base" && -n "${BASE_REF:-}" ]]; then
  base="origin/$BASE_REF"
fi

if [[ "$base" == origin/* ]]; then
  branch="${base#origin/}"
  refspec="+refs/heads/$branch:refs/remotes/origin/$branch"
  if [[ "$(git rev-parse --is-shallow-repository)" == true ]]; then
    echo "Fetching $base and the full history, so the merge base is reachable"
    git fetch --no-tags --quiet --unshallow origin "$refspec"
  else
    git fetch --no-tags --quiet origin "$refspec"
  fi
fi

reports=()
while IFS= read -r pattern; do
  pattern="${pattern#"${pattern%%[![:space:]]*}"}"
  pattern="${pattern%"${pattern##*[![:space:]]}"}"
  [[ -z "$pattern" ]] && continue
  # Unquoted on purpose: the pattern is a glob.
  # shellcheck disable=SC2206
  matches=($pattern)
  if [[ ${#matches[@]} -gt 0 ]]; then
    reports+=("${matches[@]}")
  fi
done <<< "${INPUT_JUNIT:-}"
if [[ ${#reports[@]} -eq 0 ]]; then
  echo "::error title=craftrail gate::no JUnit report matched the junit input" >&2
  echo "exit-code=2" >> "$GITHUB_OUTPUT"
  echo "acceptance-changes=false" >> "$GITHUB_OUTPUT"
  echo "verdict=" >> "$GITHUB_OUTPUT"
  exit 0
fi

args=(status --ci)
[[ -n "$base" ]] && args+=(--base "$base")
i=0
: > "$out/evidence.sha256"
for report in "${reports[@]}"; do
  args+=(--junit "$report")
  i=$((i + 1))
  kept="$out/reports/$i-$(basename "$report")"
  cp "$report" "$kept"
  if command -v sha256sum >/dev/null; then
    echo "$(sha256sum "$report" | cut -d' ' -f1)  $report" >> "$out/evidence.sha256"
  else
    echo "$(shasum -a 256 "$report" | cut -d' ' -f1)  $report" >> "$out/evidence.sha256"
  fi
done

set +e
craftrail "${args[@]}" --format json > "$out/verdict.json" 2> "$out/stderr.txt"
code=$?
craftrail "${args[@]}" > "$out/verdict.txt" 2> /dev/null
set -e

cat "$out/verdict.txt"
cat "$out/stderr.txt" >&2

changes=false
grep -q '^Acceptance changes for human review' "$out/verdict.txt" && changes=true

case "$code" in
  0) meaning="Every acceptance criterion is verified or waived." ;;
  1) meaning="At least one acceptance criterion is not verified or waived." ;;
  3) meaning="Acceptance changes need a human's review; nothing else is left." ;;
  *) meaning="Invalid input or configuration; see the log." ;;
esac
{
  echo "### CraftRail verdict: exit $code"
  echo
  echo "$meaning"
  echo
  echo '```text'
  cat "$out/verdict.txt" "$out/stderr.txt"
  echo '```'
} >> "$GITHUB_STEP_SUMMARY"

{
  echo "exit-code=$code"
  echo "acceptance-changes=$changes"
  echo "verdict=$out/verdict.json"
} >> "$GITHUB_OUTPUT"
