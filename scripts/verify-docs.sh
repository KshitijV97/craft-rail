#!/usr/bin/env bash
# Check the documentation: manifest paths, relative links, Mermaid blocks,
# open questions, and documents left behind by source changes.
#
# Usage: scripts/verify-docs.sh [--base REF]
#
# Needs only Python 3 and git. Exits 1 on a broken path, link or diagram.
# Open questions and documents left behind are reported but never fail.
# The checks and their tests are in tools/docs/.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
for python in python3 python; do
  if command -v "$python" > /dev/null && "$python" -c 'import sys; sys.exit(sys.version_info < (3, 9))' 2> /dev/null; then
    exec "$python" "$root/tools/docs/verify_docs.py" --root "$root" "$@"
  fi
done
echo "verify-docs: Python 3.9 or later is needed" >&2
exit 2
