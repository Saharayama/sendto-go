#!/usr/bin/env bash

set -euo pipefail

DIST_DIR="dist"
SRC_DIR="src"
APPS=("zed" "vscode" "paint" "2nd_sumatra" "insiders")
LDFLAGS="-s -w -H windowsgui"
COMMON_FLAGS="-trimpath -ldflags \"$LDFLAGS\""

mkdir -p "$DIST_DIR"

for APP in "${APPS[@]}"; do
  eval go build $COMMON_FLAGS -o "$DIST_DIR/${APP}.exe" "./${SRC_DIR}/${APP}"
done
