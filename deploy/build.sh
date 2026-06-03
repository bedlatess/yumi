#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
TMP_DIST="${DIST_DIR}.tmp"

clean_dir() {
  local dir="$1"
  rm -rf "$dir"
  mkdir -p "$dir"
}

if ! clean_dir "$DIST_DIR"; then
  find "$DIST_DIR" -mindepth 1 -type f -delete
  find "$DIST_DIR" -mindepth 1 -type d -empty -delete || true
fi
clean_dir "$TMP_DIST"
mkdir -p "$TMP_DIST/linux-amd64" "$TMP_DIST/windows-amd64"

build_go() {
  local name="$1"
  local pkg_dir="$2"
  local os="$3"
  local arch="$4"
  local output="$5"

  echo "==> Building $name for $os/$arch"
  (
    cd "$pkg_dir"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags="-s -w" -o "$output" .
  )
}

build_go "yumi-server" "$ROOT_DIR/backend/server" linux amd64 "$TMP_DIST/linux-amd64/yumi-server"
build_go "yumi-agent" "$ROOT_DIR/backend/agent" linux amd64 "$TMP_DIST/linux-amd64/yumi-agent"
build_go "yumi-server" "$ROOT_DIR/backend/server" windows amd64 "$TMP_DIST/windows-amd64/yumi-server.exe"
build_go "yumi-agent" "$ROOT_DIR/backend/agent" windows amd64 "$TMP_DIST/windows-amd64/yumi-agent.exe"

find "$DIST_DIR" -mindepth 1 -type f -delete
find "$DIST_DIR" -mindepth 1 -type d -empty -delete || true
cp -a "$TMP_DIST"/. "$DIST_DIR"/
rm -rf "$TMP_DIST"
find "$DIST_DIR" -type f -print

echo "==> Build complete: $DIST_DIR"
