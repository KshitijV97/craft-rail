#!/usr/bin/env bash
# Build release archives and checksums for one version.
# Usage: scripts/build-release.sh vX.Y.Z [output-dir]
set -euo pipefail

version="${1:?usage: build-release.sh vX.Y.Z [output-dir]}"
out="${2:-dist}"

if ! [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "build-release: '$version' is not a semantic version tag like v0.1.0" >&2
  exit 2
fi

targets=(
  darwin/amd64 darwin/arm64
  linux/amd64 linux/arm64
  windows/amd64 windows/arm64
)

rm -rf "$out"
mkdir -p "$out"

for target in "${targets[@]}"; do
  goos="${target%/*}"
  goarch="${target#*/}"
  name="craftrail_${version#v}_${goos}_${goarch}"
  stage="$out/$name"
  bin="craftrail"
  [[ "$goos" == windows ]] && bin="craftrail.exe"

  mkdir -p "$stage"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build \
    -trimpath \
    -ldflags "-s -w -X main.version=${version}" \
    -o "$stage/$bin" ./cmd/craftrail
  cp LICENSE README.md "$stage/"

  if [[ "$goos" == windows ]]; then
    (cd "$out" && zip -qr "$name.zip" "$name")
  else
    tar -C "$out" -czf "$out/$name.tar.gz" "$name"
  fi
  rm -rf "$stage"
done

(
  cd "$out"
  if command -v sha256sum >/dev/null; then
    sha256sum ./*.tar.gz ./*.zip > checksums.txt
  else
    shasum -a 256 ./*.tar.gz ./*.zip > checksums.txt
  fi
)

echo "build-release: wrote $(ls "$out" | wc -l | tr -d ' ') files to $out"
