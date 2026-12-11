#!/usr/bin/env bash
# Install craftrail for the CraftRail GitHub Action (action.yml).
#
# Downloads the release archive for this runner, checks it against the
# release's checksums.txt before extracting anything, and puts craftrail on
# PATH. With INPUT_GO_SOURCE set, builds craftrail from that Go module
# instead; that is for testing CraftRail itself, not for a merge gate.
#
# Inputs (environment): INPUT_VERSION, INPUT_GO_SOURCE, ACTION_REF,
# RUNNER_OS, RUNNER_ARCH, RUNNER_TEMP, GITHUB_PATH. CRAFTRAIL_RELEASE_BASE_URL
# overrides where releases are downloaded from, for tests.
set -euo pipefail

fail() { echo "::error title=craftrail install::$1" >&2; exit "${2:-1}"; }

dest="$RUNNER_TEMP/craftrail-bin"
mkdir -p "$dest"
exe=""
[[ "${RUNNER_OS:-}" == Windows ]] && exe=".exe"

if [[ -n "${INPUT_GO_SOURCE:-}" ]]; then
  echo "Building craftrail from ${INPUT_GO_SOURCE} (for testing CraftRail itself; a merge gate should use a release)"
  (cd "$INPUT_GO_SOURCE" && go build -o "$dest/craftrail$exe" ./cmd/craftrail)
  "$dest/craftrail$exe" --version
  echo "$dest" >> "$GITHUB_PATH"
  exit 0
fi

version="${INPUT_VERSION:-${ACTION_REF:-}}"
if ! [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  fail "set the version input to a CraftRail release such as v0.3.0, or use the action at a release tag (got '${version}')" 2
fi

case "${RUNNER_OS:-}" in
  Linux) os=linux ;;
  macOS) os=darwin ;;
  Windows) os=windows ;;
  *) fail "unsupported runner OS '${RUNNER_OS:-}'" 2 ;;
esac
case "${RUNNER_ARCH:-}" in
  X64) arch=amd64 ;;
  ARM64) arch=arm64 ;;
  *) fail "unsupported runner architecture '${RUNNER_ARCH:-}'" 2 ;;
esac

name="craftrail_${version#v}_${os}_${arch}"
archive="$name.tar.gz"
[[ "$os" == windows ]] && archive="$name.zip"
base="${CRAFTRAIL_RELEASE_BASE_URL:-https://github.com/KshitijV97/craft-rail/releases/download}/$version"

work="$(mktemp -d "$RUNNER_TEMP/craftrail-install.XXXXXX")"
curl -fsSL --retry 3 -o "$work/checksums.txt" "$base/checksums.txt" || fail "cannot download $base/checksums.txt"
curl -fsSL --retry 3 -o "$work/$archive" "$base/$archive" || fail "cannot download $base/$archive"

# checksums.txt lines are "<sha256>  ./<archive>" or "<sha256>  <archive>".
expected="$(awk -v f="$archive" '{ p = $2; sub(/^\.\//, "", p); if (p == f) print $1 }' "$work/checksums.txt")"
[[ -n "$expected" ]] || fail "$archive is not listed in checksums.txt"
if command -v sha256sum >/dev/null; then
  actual="$(sha256sum "$work/$archive" | cut -d' ' -f1)"
else
  actual="$(shasum -a 256 "$work/$archive" | cut -d' ' -f1)"
fi
[[ "$actual" == "$expected" ]] || fail "checksum mismatch for $archive: expected $expected, got $actual"
echo "Verified $archive against checksums.txt ($actual)"

if [[ "$archive" == *.zip ]]; then
  if command -v unzip >/dev/null; then unzip -q "$work/$archive" -d "$work"; else tar -xf "$work/$archive" -C "$work"; fi
else
  tar -xzf "$work/$archive" -C "$work"
fi
mv "$work/$name/craftrail$exe" "$dest/craftrail$exe"
chmod +x "$dest/craftrail$exe"
rm -rf "$work"
"$dest/craftrail$exe" --version
echo "$dest" >> "$GITHUB_PATH"
