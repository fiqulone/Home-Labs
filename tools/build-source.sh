#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash tools/build.sh
tmp=$(mktemp ./SHA256SUMS.XXXXXX)
trap 'rm -f "$tmp"' EXIT
grep -vE '  \./build/homelabs-linux-(amd64|arm64)$' SHA256SUMS > "$tmp"
sha256sum ./build/homelabs-linux-{amd64,arm64} >> "$tmp"
mv "$tmp" SHA256SUMS
