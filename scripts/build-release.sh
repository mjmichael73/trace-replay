#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${VERSION:-dev}"
DIST="${DIST:-dist}"
LDFLAGS="-s -w -X github.com/traffic-dev/trace-replay/internal/cli.Version=${VERSION}"

rm -rf "$DIST"
mkdir -p "$DIST"

build_one() {
  local goos="$1"
  local goarch="$2"
  local ext=""

  if [ "$goos" = "windows" ]; then
    ext=".exe"
  fi

  local name="trace-replay-${goos}-${goarch}"
  local out="${DIST}/${name}${ext}"

  echo "Building ${name} (${VERSION})..."
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 \
    go build -ldflags "$LDFLAGS" -o "$out" ./cmd/trace-replay

  if [ "$goos" = "windows" ] && command -v zip >/dev/null 2>&1; then
    (cd "$DIST" && zip -q "${name}.zip" "${name}${ext}")
  else
    (cd "$DIST" && tar -czf "${name}.tar.gz" "${name}${ext}")
  fi

  rm -f "$out"
}

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  IFS=/ read -r goos goarch <<<"$target"
  build_one "$goos" "$goarch"
done

checksum_files=()
for f in "$DIST"/*.tar.gz "$DIST"/*.zip; do
  [ -f "$f" ] && checksum_files+=("$f")
done
if [ "${#checksum_files[@]}" -gt 0 ]; then
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$DIST" && sha256sum *.tar.gz *.zip 2>/dev/null > checksums.txt || sha256sum *.tar.gz > checksums.txt)
  elif command -v shasum >/dev/null 2>&1; then
    (cd "$DIST" && shasum -a 256 *.tar.gz *.zip 2>/dev/null > checksums.txt || shasum -a 256 *.tar.gz > checksums.txt)
  fi
fi

echo "Release artifacts in ${DIST}:"
ls -la "$DIST"
