#!/usr/bin/env bash
# Builds oopsdex for every supported system into dist/.
# Usage: scripts/build-release.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${target%/*}
  arch=${target#*/}
  name=oopsdex_${os}_${arch}
  if [ "$os" = windows ]; then
    name=$name.exe
  fi
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$version" -o "dist/$name" .
done

cd dist
sha256sum oopsdex_* > checksums.txt
