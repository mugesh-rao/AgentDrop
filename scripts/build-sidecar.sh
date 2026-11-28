#!/usr/bin/env bash
set -euo pipefail

TARGET_TRIPLE="${1:-}"
if [[ -z "$TARGET_TRIPLE" ]]; then
  TARGET_TRIPLE="$(rustc -vV | awk '/^host:/ {print $2}')"
fi

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="$ROOT_DIR/apps/desktop/src-tauri/binaries"
mkdir -p "$OUT_DIR"

EXT=""
if [[ "$TARGET_TRIPLE" == *windows* ]]; then
  EXT=".exe"
fi

GOOS_VAL=""
GOARCH_VAL=""
case "$TARGET_TRIPLE" in
  x86_64-apple-darwin)
    GOOS_VAL="darwin"; GOARCH_VAL="amd64" ;;
  aarch64-apple-darwin)
    GOOS_VAL="darwin"; GOARCH_VAL="arm64" ;;
  x86_64-unknown-linux-gnu)
    GOOS_VAL="linux"; GOARCH_VAL="amd64" ;;
  aarch64-unknown-linux-gnu)
    GOOS_VAL="linux"; GOARCH_VAL="arm64" ;;
  x86_64-pc-windows-msvc|x86_64-pc-windows-gnu)
    GOOS_VAL="windows"; GOARCH_VAL="amd64" ;;
  aarch64-pc-windows-msvc)
    GOOS_VAL="windows"; GOARCH_VAL="arm64" ;;
esac

OUT_PATH="$OUT_DIR/agentdropd-${TARGET_TRIPLE}${EXT}"
pushd "$ROOT_DIR" >/dev/null
if [[ -n "$GOOS_VAL" ]]; then
  CGO_ENABLED=0 GOOS="$GOOS_VAL" GOARCH="$GOARCH_VAL" go build -trimpath -ldflags="-s -w" -o "$OUT_PATH" ./cmd/agentdropd
else
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$OUT_PATH" ./cmd/agentdropd
fi
popd >/dev/null

echo "Built sidecar: $OUT_PATH"
