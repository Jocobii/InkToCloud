#!/bin/sh
# Tests and builds the code in this folder, and installs it on the tablet.
# Options are passed on to install.sh.
set -eu

cd -- "$(dirname -- "$0")/.."

command -v go >/dev/null || {
  echo 'Go is missing. Install it from https://go.dev/dl/' >&2
  exit 1
}
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -trimpath -ldflags="-s -w -X main.version=development-$(git describe --always --dirty 2>/dev/null || echo unknown)" \
  -o dist/inktocloud ./cmd/inktocloud
exec ./scripts/install.sh --program dist/inktocloud "$@"
