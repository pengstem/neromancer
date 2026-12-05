#!/bin/sh
# Opt-in only: APK and AAB in dist/private include the local DeepSeek credential.
set -eu
umask 077
cd "$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
go run ./scripts/embed-private-android "$@"
trap 'rm -f internal/config/zz_local_android.go' EXIT
trap 'exit 1' HUP INT TERM
mkdir -p dist/private
chmod 700 dist/private
sh internal/homewidget/sync.sh
go tool mygo build -platform android -o dist/private
