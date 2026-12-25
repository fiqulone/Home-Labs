#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
(cd web && npm ci --no-audit --no-fund && npm run build)
go test -buildvcs=false ./...
mkdir -p build
for arch in amd64 arm64; do
  GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "build/homelabs-linux-$arch" ./cmd/homelabs
  (cd native/networkserver && GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "../../build/wgdash-linux-$arch" .)
  (cd native/vpnmanager && GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "../../build/rumah-vpn-linux-$arch" .)
done
