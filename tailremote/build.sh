#!/usr/bin/env sh
# Gera binários pequenos para cada sistema em ./dist
set -e
mkdir -p dist
for t in linux/amd64 linux/arm64 windows/amd64 darwin/arm64 darwin/amd64; do
  os=${t%/*}; arch=${t#*/}; ext=""; [ "$os" = windows ] && ext=".exe"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "dist/tailremote-$os-$arch$ext" .
done
ls -lh dist
