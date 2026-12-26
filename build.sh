#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p dist
go mod download
go mod verify
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico icon.ico -o icon_windows_amd64.syso
EXPORT_PAGE="$PWD/dist/Simulator.html" go test -count=1 -v .
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go vet ./...
go build -trimpath -buildvcs=false -ldflags="-s -w -H=windowsgui" -o dist/SanDiegoHelper.exe .
makensis -V2 installer.nsi
