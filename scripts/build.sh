#!/usr/bin/env bash

set -euo pipefail

DIST_DIR="dist"
SRC_DIR="src"
APPS=("zed" "vscode" "paint" "insiders")
LDFLAGS="-s -w -H windowsgui"

mkdir -p "$DIST_DIR"

for APP in "${APPS[@]}"; do
  go build -trimpath -ldflags "$LDFLAGS" -o "$DIST_DIR/${APP}.exe" "./${SRC_DIR}/${APP}"
done

SUMATRA="sumatra"
SUMATRAS=("2_sumatra" "3_sumatra")

for APP in "${SUMATRAS[@]}"; do
  if [[ "$APP" == "2_sumatra" ]]; then
    DIR_NAME="SumatraPDF2"
  elif [[ "$APP" == "3_sumatra" ]]; then
    DIR_NAME="SumatraPDF3"
  fi
  SUMATRA_LDFLAGS="-s -w -H windowsgui -X main.appDataDirName=${DIR_NAME}"
  go build -trimpath -ldflags "$SUMATRA_LDFLAGS" -o "$DIST_DIR/${APP}.exe" "./${SRC_DIR}/${SUMATRA}"
done
