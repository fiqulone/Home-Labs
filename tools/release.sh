#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
VER=$(sed -n 's/.*panelVersion = \([0-9]*\).*/\1/p' internal/httpapi/version.go | head -1)
[ -n "$VER" ] || { echo "Versi panel tidak ditemukan di internal/httpapi/version.go" >&2; exit 1; }
for ARCH in amd64 arm64; do
  for BIN in "homelabs-linux-$ARCH" "wgdash-linux-$ARCH" "rumah-vpn-linux-$ARCH"; do
    [ -f "build/$BIN" ] || { echo "Biner build/$BIN tidak ada. Jalankan tools/build.sh terlebih dahulu." >&2; exit 1; }
  done
done
mkdir -p release
for ARCH in amd64 arm64; do
  python3 - "$VER" "$ARCH" <<'PY'
import sys, zipfile
ver, arch = sys.argv[1], sys.argv[2]
target = f"release/homelabs-v{ver}-linux-{arch}.zip"
files = ["install.sh", f"build/homelabs-linux-{arch}", f"build/wgdash-linux-{arch}", f"build/rumah-vpn-linux-{arch}"]
with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as z:
    for name in files:
        z.write(name, name)
print(target)
PY
done
(cd release && sha256sum homelabs-v"$VER"-linux-amd64.zip homelabs-v"$VER"-linux-arm64.zip > SHA256SUMS)
ls -la release
