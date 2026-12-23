#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
SD_RECORDINGS=$(mktemp -d)
export SD_RECORDINGS
trap 'rm -rf -- "$SD_RECORDINGS"' EXIT
mkdir "$SD_RECORDINGS"/{cargo,border}
ffmpeg -loglevel error -i 'Desktop 2026.12.24 - 00.59.11.04.mp4' -vf fps=5 -q:v 1 "$SD_RECORDINGS/cargo/%02d.jpg"
ffmpeg -loglevel error -i 'Desktop 2026.12.24 - 01.04.38.06.mp4' -vf fps=5 -q:v 1 "$SD_RECORDINGS/border/%02d.jpg"
go test -tags replay -run '^TestReplay$' -v -count=1 .
