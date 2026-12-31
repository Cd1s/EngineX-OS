#!/bin/sh
# Reproducible static helper builds for EngineX OS (armhf + arm64).
set -eu
DIR=$(cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$DIR/bin"
cd "$DIR/src"
go test -race ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o "$DIR/bin/enginex-remoted-armv7" .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o "$DIR/bin/enginex-remoted-arm64" .
chmod +x "$DIR/bin/enginex-remoted-armv7" "$DIR/bin/enginex-remoted-arm64" "$DIR/start.sh"
